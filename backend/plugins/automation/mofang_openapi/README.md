# 魔方财务（mofang_openapi）

本插件作为下游代理购买上游商品。新建实例在商品类型页选择 `zjmf`。已有配置未指定模式时沿用 `v1`，使用 `/v1/login_api` 和 JWT。两种模式不会自动切换。

**使用专用的 API 账号和独立插件实例。** 默认新购流程会清空该账号的购物车并用上游余额支付。开启下方限额后，只接受空购物车。不同的小黑实例不要共用同一购物车，避免串单。对接前请在上游设置 API 密码、来源 IP 白名单和测试余额。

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
  "timeout_sec": 30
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

## 3.7.6 账号校验与新购限额

- 选择 `api_mode=zjmf` 和 `zjmf_profile=module_v1`，填写 API 管理页指定的登录账号和独立密钥。先关闭 `enable_create_host`。设置 `expected_client_id` 后，每次取得 JWT 都先用 `/user_info` 校验客户编号，连接检查再通过 `/cart/credit` 查询余额。接口不可用或编号不符时停止。不要把含密钥的配置或用户资料放进仓库。
- 指定 `product_id` 后可设置 `max_order_cents`，例如 5800 表示人民币 58.00 元。正数启用受限新购，0 保留原购买流程。上限按单计算，不限制累计消费、续费或升降配。
- 受限新购会用 `/cart/get_total` 按实际选项核价，核对余额、币种、购物车及待付账单。加购后复查唯一商品和周期。结算后核对账单号、金额、财务主机编号及商品，再调用 `/apply_credit` 全额余额支付。缺少必需字段或任一检查失败时停止，可能需人工处理未付款账单。不会转外部支付。
- 结算或支付响应不确定时，插件只读回查账单，不会重发请求。受限模式会阻止当前插件会话再次新购。该保护不跨插件重启或配置重载。先在上游核对账单、主机和余额，再决定是否恢复下单。
- `dcimcloud` 单选配置按子项编号提交。区域有多项时须在模板指定，CPU 和内存根据请求规格匹配。镜像使用本商品的操作系统子项 ID。带宽、数据盘、独立 IP 属于数量配置时按数量提交，数据盘和 IP 默认使用上游最小值。独立数据盘不计入系统盘。网络类型、下行限速、NAT 配额、快照和备份等未暴露的参数需在上游核实。商品规格中的系统盘若仅从描述识别，上架前请核实。

## 独立只读检查

从源码的 `backend` 目录运行以下命令，并将示例域名和编号换成待验证的上游。仅适用于同时开放两条商品详情接口、单一区域、固定 CPU 与内存的 `dcimcloud` 商品。滑动配置取最小值。

```sh
ZJMF_READ_ONLY=1 ZJMF_ORIGIN=https://finance.example.com \
  ZJMF_PID=35 ZJMF_IMAGE=1542 ZJMF_PRICE_CENTS=5800 \
  go test -count=1 -v -run '^TestFinanceReadOnly$' ./plugin-demo/pluginv1/automation_mofang_openapi
```

默认只核对两种商品详情响应、镜像子项、配置参数和月付报价。需要同时验证登录和余额时，将 `ZJMF_PRIVATE_CONFIG` 指向仓库外仅本人可读的 JSON 文件，使用上述插件配置，设置同一站点的 `base_url`、`product_id`、`expected_client_id`，关闭 `enable_create_host`。检查程序在 HTTP 层只放行登录、账号、余额、商品详情和报价接口。它不会清购物车、购买、续费或操作实例。

## 运维边界

- `zjmf` 支持实例信息、开关机、重启、重装、重置密码、VNC、续费和申请取消。面板入口复用 VNC。自助退款、锁定、快照、备份和防火墙不在统一协议范围内。
- 魔方财务 3.7.6 的 `dcimcloud` 实例可从 `dcimcloud.nat_acl` 读取公网连接地址。对提供 `nat_acl` 的在用实例，使用 `module` 或 `module_v1` 并设置 `enable_dcimcloud_nat=true` 后，可查询、创建 TCP 转发和删除本机已有映射。外部端口可留空自动分配。插件只解析用户模块返回的表格，不执行脚本。表格无法识别时停止，写入超时请先刷新列表核实。
- `zjmf` 单次 HTTP 请求默认超时 30 秒。旧配置明确填写的值仍然有效。若模块处理较慢，建议将旧的 12 秒调至 30 秒。
- 启用 `enable_create_host` 后，结算生成待付账单时插件自动调用 `/apply_credit` 以余额全额支付。已经付清的账单不会再次扣款。建议配置 `expected_client_id` 和 `max_order_cents` 以开启下单前后校验。
- 配置升降级要求上游返回当前资源值、支持配置升级接口，且模板覆盖每一个变动维度。小黑会核对实际规格。若缺失映射或当前值，停止提交。旧 `v1`、通用 `module` 和未配置资源模板的实例隐藏升降配。
- `zjmf` 的 `Immediate` 和 `Endofbilling` 都提交取消申请。通过任务回执持续核对相同主机，只有详情明确显示 Deleted 或 Terminated 才确认销毁。到期取消可能超过本地核对窗口，任务转为未知时请人工核对，勿重复提交。
- 插件未开放自助退款。财务后台有“退款前删除实例”要求的订单收到异步回执后，在销毁未确认时保持待审核。管理员再次审核会查询原任务，确认后才退回钱包。变更绑定后需人工核对。
- 参见[3.5.8 离线联调与 TuraIDC 对照](../../../plugin-demo/compat/zjmf358/README.md)。
- 参考 [TuraIDC 的魔方兼容协议](https://github.com/25Cloud/TuraIDC/blob/main/docs/develop/integrations/zjmf-upstream-api.md) 独立实现。不同版本或上游模块的业务状态码、配置选项和主机字段可能不同。
