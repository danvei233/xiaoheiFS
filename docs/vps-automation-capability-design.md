# VPS 自动化能力动态化基础设计

## 目标
- 前端按能力动态隐藏功能页（防火墙、端口映射、快照、备份）。
- 兼容已有静态插件能力声明（manifest.features）。
- 支持实例级动态能力覆盖：可新增能力、可否定能力。

## 当前能力来源
1. 静态能力（基线）
- 来源：自动化插件 manifest 的 `capabilities.automation.features`。
- 作用：作为默认能力集合。

2. 动态能力（实例覆盖）
- 来源：实例 `access_info` 中的能力覆盖数据（由插件在实例信息里回传）。
- 作用：对静态能力进行实例级增删改，适配同插件下不同产品能力差异。

## 动态能力字段规范（access_info）
建议插件在 `access_info` 中提供以下结构：

```json
{
  "capabilities": {
    "automation": {
      "features": ["firewall", "snapshot"],
      "add_features": ["backup"],
      "remove_features": ["port_mapping"],
      "not_supported_reasons": {
        "port_mapping": "当前机型不支持端口映射"
      }
    }
  }
}
```

兼容字段：
- `disabled_features`
- `deny_features`

说明：
- `features`：可选，若存在表示动态给出的完整能力基线。
- `add_features`：在当前集合上新增能力。
- `remove_features` / `disabled_features` / `deny_features`：在当前集合上移除能力。
- `not_supported_reasons`：返回被禁用能力原因，前端可用于提示。

## 能力合并规则
1. 初始化能力集合 = 静态 `manifest.features`。
2. 若动态 `features` 存在且非空：能力集合替换为动态 `features`。
3. 应用 `add_features`。
4. 应用 `remove_features`（含兼容字段）。
5. 输出最终能力集合 + `not_supported_reasons`。

## 前端行为
- 详情页 Tab 显示规则：
  - `firewall` -> 防火墙 Tab
  - `port_mapping` -> 端口映射 Tab
  - `snapshot` -> 快照 Tab
  - `backup` -> 备份 Tab
- 若后端未返回能力字段：保持兼容，默认全部显示（不改变旧行为）。
- 若当前激活 Tab 被隐藏：自动回退到第一个可用 Tab。

## 已落地接口影响
- `GET /api/v1/vps/:id` 增加 `capabilities` 字段。
- 字段示例：

```json
{
  "capabilities": {
    "automation": {
      "features": ["catalog_sync", "lifecycle", "snapshot"],
      "not_supported_reasons": {
        "port_mapping": "Not supported by upstream"
      }
    }
  }
}
```

## 后续建议
- 在插件开发文档中补充 `access_info.capabilities` 回传约定。
- 为动态能力合并逻辑补充单元测试（静态-only、动态覆盖、冲突字段、空值容错）。

## 魔方系统对齐冲突矩阵（基础版）
1. 商品模型映射
- 对齐项：两边都可抽象为 `商品类型 -> 地区 -> 线路 -> 套餐`。
- 冲突点：上游字段名和层级深度可能不一致（如 area/region、line/node）。
- 方案：统一走内部模型（GoodsType/Region/PlanGroup/Package），插件负责字段映射。

2. 生命周期动作
- 对齐项：开通、销毁、续费、开关机、重装、重置密码、面板登录、信息获取均可抽象为标准能力。
- 冲突点：部分产品不支持端口映射/快照/备份/升降配/退款。
- 方案：按实例能力动态否定，不支持即隐藏前端入口并在后端拒绝执行。

3. 升降配与退款开关归属
- 目标：开关从“全局设置”下沉到“商品/实例能力”。
- 当前实现：支持通过实例动态能力控制 `resize/refund`；全局开关保留为默认值（兜底）。
- 后续可选：增加“套餐级能力策略”管理页，覆盖默认值。

4. 库存同步任务范式
- 结论：已是范式任务（`integration_inventory_sync`），可配置启停与调度策略。
- 建议：生产默认关闭，按商品类型逐步启用，并结合同步日志观测。

## 套餐级开关落地（已实现）
- 配置存储：`setting.key = package_capabilities_json`。
- 数据结构示例：
```json
{
  "1001": { "resize_enabled": true, "refund_enabled": false },
  "1002": { "resize_enabled": false }
}
```
- 管理接口：
  - `GET /admin/api/v1/packages/:id/capabilities`
  - `PATCH /admin/api/v1/packages/:id/capabilities`
- 生效优先级：
  1. 套餐级开关（若配置）
  2. 全局默认开关（`resize_enabled` / `refund_enabled`）
  3. 实例动态能力覆盖（可继续否定/新增）

## 轻舟插件配置动态候选（已实现）
- 目的：商品类型绑定自动化实例后，为插件配置中的 `product_type_id/line_id/package_id` 提供自动候选列表，减少手填错误。
- 后端接口：
  - `GET /admin/api/v1/goods-types/:id/automation-options`
- 返回数据：
  - `line_items`：上游线路列表
  - `product_type_items`：默认复用线路列表作为“产品类型候选”
  - `package_items`：按线路展开的上游套餐列表
- 前端行为：
  - 商品类型页加载插件 schema 后，若存在上述字段，则自动注入 `enum + enumNames` 下拉选项。
  - 拉取失败时保持手填，不阻断保存流程（兼容静态配置）。

## 上游自动化插件

| 上游 | 插件 | 首次配置 |
| --- | --- | --- |
| 魔方云主控 | [mofang_cloud](../backend/plugins/automation/mofang_cloud/README.md) | DCIMS 服务器分组或旧版客户，零售套餐在本地配置 |
| 魔方财务 | [mofang_openapi](../backend/plugins/automation/mofang_openapi/README.md) | 专用账号、API 密码和商品配置模板，兼容旧 v1 模式 |
| 小黑财务 | [xiaohei_proxy](../backend/plugins/automation/xiaohei_proxy/README.md) | 上游普通用户 AKID、Key 和商品类型 ID |

在后台插件管理中启用对应实例，在售卖目录编辑商品类型，绑定并保存上游配置后再同步。切换上游地址时需要重新填写密钥。旧配置默认保留原始编号。新建实例应使用互不相同的 `catalog_namespace`，商品类型页为三种连接默认提供 1、2、3，多实例时需另选未使用的值。该值只隔离地区、线路和镜像编号。商品编号已按线路区分，主机、订单和账单编号不做转换。

[魔方接口对照报告与离线回放方法](../backend/plugin-demo/compat/README.md) 覆盖新旧主控、通用模块、下单和配置升级。已有魔方财务站点沿用原机房接口，切换前请按上游实际版本核对。

### 构建与核对

前后端及插件应从同一提交构建。先备份旧二进制、插件目录、配置、数据库和上传文件。仅替换本次编译的后端、前端静态文件和对应插件的程序、清单、配置表单，不覆盖数据库、密钥或自定义插件。小黑作为上游也要更新服务端才能提供用户签名目录和订单详情。

从仓库根目录构建 Linux amd64 插件并验证真实 gRPC 进程可加载。

```bash
cd backend
for id in mofang_cloud mofang_openapi xiaohei_proxy; do
  path="plugins/automation/$id/bin/linux_amd64"
  mkdir -p "$path"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$path/plugin" "./plugin-demo/pluginv1/automation_$id"
done
go test ./plugin-demo/upstream ./plugin-demo/pluginv1/automation_* ./internal/adapter/plugins/core ./internal/app/integration
```

测试使用本地 HTTP 服务与测试数据库。第三方联调应从只读目录、镜像和库存开始，使用专属测试账号验证一笔最低规格订单的上游账单、主机 ID、实际资源和续费日期。不要对在用主机执行销毁、重装或重置密码测试。
