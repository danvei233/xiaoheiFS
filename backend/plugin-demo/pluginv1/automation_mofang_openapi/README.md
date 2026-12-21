# 魔方财务（mofang_openapi）

本插件作为下游代理购买上游商品。新建实例在商品类型页选择 `zjmf`。已有配置未指定模式时沿用 `v1`，使用 `/v1/login_api` 和 JWT。两种模式不会自动切换。

**使用专用的 API 账号和独立插件实例。** 每次新购会清空该账号的购物车并用上游余额支付。不同的小黑实例不要共用同一购物车，避免串单。对接前请在上游设置 API 密码、来源 IP 白名单和测试余额。

```json
{
  "api_mode": "zjmf",
  "zjmf_profile": "module",
  "base_url": "https://finance.example.com",
  "account": "<上游 API 账号>",
  "api_password": "<上游 API 密码>",
  "catalog_namespace": 2,
  "product_id": 0,
  "enable_catalog_sync": true,
  "enable_create_host": false,
  "billing_cycle": "monthly",
  "cancel_type": "Immediate",
  "timeout_sec": 15
}
```

## 选择接口

| zjmf_profile | 使用场景 | 实例控制与升降配 |
|---|---|---|
| module | 通用模块，新建商品类型时的默认选择 | /provision/default，未声明支持配置升级 |
| module_v1 | 有 /v1/hosts/{id}/actions/upgradeconfig 的老站 | 通用模块，支持按模板预览与结算升级 |
| dcim | 已按机房接口接入的站点，旧配置沿用此项 | /dcim/*，按 /upgrade/* 接口升级 |

这里的 module_v1 仍使用 zjmf 登录。单独的 api_mode=v1 沿用旧版登录方式。各版本的写操作不会在失败后自动换接口重发。module 先读 /api/product/prodetail，另两种先读 /cart/get_product_config。商品详情接口缺失时会尝试另一条只读路径。商品编号不匹配会中止。

## 同步与下单

1. 地址填接口根路径，使 `base_url + /zjmf_api_login` 指向实际登录接口。兼容站点如有前缀应保留，例如 `https://example.com/api/v2/zjmf`。不要填后台登录页。
2. 保存并同步。商品分组对应地区，商品 PID 对应线路和套餐，`product_id=0` 表示不限商品。同步月付基础价、库存和操作系统选项。缺少 CPU、内存、系统盘或带宽的商品首次同步会隐藏，补齐规格并核对售价和上游资源单位后再上架。附加选项的计费、折扣和汇率需自行核对。
3. 按上游商品详情中的实际选项编号填写模板。举例，若选项 101 是核数，102 是内存 GB，则 `configoption_template` 填 `{"101":"{{cpu}}","102":"{{memory_gb}}"}`。下拉选项应填上游子项 ID。可用占位符还包括 `{{disk_gb}}`、`{{bandwidth}}`、`{{image_id}}`、`{{os}}`、`{{host_name}}`、`{{sys_pwd}}`。不同商品使用不同选项时分开配置实例。每个实例使用独立目录编号空间，已有目录保留 0。
4. 核实后再打开 `enable_create_host`。新购以同一会话完成清理、加购、结算和支付。上游已经返回支付完成时跳过余额扣款。只返回账单号时按账单号查找唯一主机。若出现未确认、主机编号冲突或余额不足，先查上游账单和任务，避免重复结算。

## 运维边界

- `zjmf` 支持实例信息、开关机、重启、重装、重置密码、VNC、续费和申请取消。面板入口复用 VNC。自助退款、锁定、快照、备份、防火墙和 NAT 不在统一协议范围内。
- 配置升降级要求上游返回当前资源值、支持配置升级接口，且模板覆盖每一个变动维度。小黑会核对实际规格。若缺失映射或当前值，停止提交。旧 `v1`、通用 `module` 和未配置资源模板的实例隐藏升降配。
- `zjmf` 的 `Immediate` 和 `Endofbilling` 都提交取消申请。通过任务回执持续核对相同主机，只有详情明确显示 Deleted 或 Terminated 才确认销毁。到期取消可能超过本地核对窗口，任务转为未知时请人工核对，勿重复提交。
- 插件未开放自助退款。财务后台有“退款前删除实例”要求的订单收到异步回执后，在销毁未确认时保持待审核。管理员再次审核会查询原任务，确认后才退回钱包。变更绑定后需人工核对。
- 参见[3.5.8 离线联调与 TuraIDC 对照](../../compat/zjmf358/README.md)。
- 参考 [TuraIDC 的魔方兼容协议](https://github.com/25Cloud/TuraIDC/blob/main/docs/develop/integrations/zjmf-upstream-api.md) 独立实现。不同版本或上游模块的业务状态码、配置选项和主机字段可能不同。
