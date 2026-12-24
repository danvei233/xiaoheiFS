# 业务接口与联调

以当前分支 `backend/plugin/v1` 的协议为准。修改协议时同步生成客户端和服务端代码。前后端、宿主和插件必须使用互相兼容的版本。

## 自动化插件

参考 `backend/plugin-demo/pluginv1/automation_lightboat`。注册 `PluginKeyAutomation`，由商品类型的 `automation_plugin_id` 和 `automation_instance_id` 找到对应客户端。先支持目录读取，再实现开通和控制。

| 阶段 | 主要 RPC | 结果要求 |
| --- | --- | --- |
| 读目录 | `ListAreas`、`ListLines`、`ListPackages`、`ListImages` | 来源编号稳定，线路关联地区，套餐和镜像按线路读取。套餐月费使用分 |
| 写目录 | `UpsertPackage`、`DeletePackage` | 只读上游不要开放写回，按实际能力设置 `catalog_readonly` |
| 新购 | `CreateInstance` | 核对 `line_id`、`package_id`、`image_id`、配置和到期时间，返回实例编号或可跟踪的任务信息 |
| 详情 | `GetInstance`、`ListInstancesSimple`、`GetMonitor` | 区分本地 ID、上游实例 ID、任务号和订单号 |
| 生命周期 | `Start`、`Shutdown`、`Reboot`、`Rebuild`、`ResetPassword`、`ElasticUpdate`、`Renew`、`Lock`、`Unlock`、`Destroy` | 成功、失败、受理但未完成要区分。重装和销毁需额外核对目标 |
| 临时登录 | `GetPanelURL`、`GetVNCURL` | 按需签发短期地址，核对主机归属，避免在日志记录链接 |
| 扩展 | 端口、备份、快照、防火墙 | 只声明确实实现的操作，缺能力时返回清晰原因 |

### 异步任务

上游返回任务号后保留 `task_id` 和 `task_status`。`OperationResult` 可表达 `pending`、`running`、`succeeded`、`failed` 和 `unknown`。收到任务号仅代表受理。实现 `QueryTask` 时按原任务号查询，不能再次提交开通或重装。校验返回的主机、动作、实际配置和销毁结果后再结束任务。

在 [自动化任务](../admin/vps) 验证一次异步成功、一次失败和一次超时后重新核对。同步插件应明确返回业务结果，未实现能力可用 gRPC `Unimplemented`。

## 支付插件

实现 `PaymentService`，参考 `payment_alipay_open`、`payment_wechatpay_v3`、`payment_ezpay`。清单的 `methods`、`query`、`close`、`refund` 与 `GetManifest` 一致，方法列表由 `ListMethods` 返回。

1. `CreatePayment` 接收渠道方法和订单信息。金额为分，30 元传 3000。保留商户单号、币种、通知地址、返回地址。按协议返回 `trade_no`、`pay_url` 或 `extra` 中的二维码、跳转或 JSAPI 信息。
2. `VerifyNotify` 使用 `RawHttpRequest` 的原始字节、查询串及请求头，按渠道官方 SDK 验签并校验商户、应用、金额和交易状态。返回订单号、交易号、金额、状态、支付时间以及渠道要求的 `ack_body`。验签失败或信息不符不得标记已付。
3. `QueryPayment` 按商户单号或交易号查单。保留待付、已付、失败、退款中、已退款、关闭的区别。`ClosePayment` 只在渠道支持时实现。
4. `Refund` 使用稳定的 `refund_no`，传退款金额、原交易总额和原订单或交易号。回包丢失时先查原退款结果，禁止换新退款单号盲重试。

测试覆盖订单和钱包两个场景、重复回调、金额不符、过期后到账以及查单与回调同时成功。无论通知几次，同一笔钱只允许入账一次。参见 [支付验收和异常处理](../plugins/payment)。

## 短信与实名插件

短信 `SmsService.Send` 接收 `template_id`、`vars`、`phones` 和 `content`。按供应商要求处理模板和号码，返回消息 ID 或稳定错误码。供应商受理与用户收到短信需分别检查。

实名 `KycService.Start` 接收 `user_id` 和认证参数，返回 `token`、必要的跳转地址和下一步。`QueryResult` 用原令牌查询状态。检查取消、超时和重复查询场景，禁止把证件号码、人脸信息和原始回包写入通用日志。

## 发布前验证

从 `backend` 执行下面的示例测试。自研插件在相应目录添加使用本地模拟服务的测试，避免连接真实支付和开通接口。

```bash
go test ./internal/adapter/plugins/core ./internal/adapter/plugins/automation
go test ./plugin-demo/pluginv1/automation_lightboat
```

再按 [安装流程](./plugin) 检查新装、升级、热更新配置、多个实例隔离、网络故障和恢复。更改能力清单后，记得验证后台配置表单和用户端按钮是否与实际效果一致。
