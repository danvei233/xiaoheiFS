# 易支付（EZPay）

订单和钱包充值可选 `ezpay.alipay`、`ezpay.wxpay` 或 `ezpay.qqpay`。请只启用网关实际开通的支付方式。升级时同步更新插件二进制、清单和配置表单。

## 配置

```json
{
  "gateway_base_url": "https://pay.example.com",
  "submit_path": "mapi.php",
  "pid": "1001",
  "merchant_key": "<商户密钥>",
  "sign_key_mode": "plain",
  "refund_enabled": false
}
```

- 将示例域名换成商户确认的 HTTPS 网关。仅本机回环地址允许 HTTP 测试。可用 `submit_url` 指定完整提交地址。
- 默认使用 `mapi.php`。宿主传入客户 IP，未填设备时使用 `pc`。接口返回跳转链接、二维码或微信小程序链接。选择 `submit.php` 时使用表单跳转。
- 签名算法为 MD5。默认 `plain` 在排序后的非空参数串后追加密钥，`amp_key` 在密钥前加 `&key=`。下单与通知使用同一配置。密钥只保存在服务端。
- `timeout_sec` 默认 10 秒。`order_expire_minutes` 默认 5 分钟，仅控制插件进程内的下单结果缓存。支付尝试的有效期由宿主保存。

## 下单与通知

宿主生成并持久化每次支付的 `out_trade_no`，插件原样用于下单、回调和查询。渠道返回的 `trade_no` 单独保存。旧版本已在渠道生成带后缀的单号，迁移时需保留完整原号。缺失原号时先对账，不能按当前时间推算。

宿主按场景提供 `notify_url` 和 `return_url`。以微信为例，订单通知地址为 `/api/v1/payments/notify/ezpay.wxpay`，钱包通知地址为 `/api/v1/wallet/payments/notify/ezpay.wxpay`。支持 GET 和 POST 表单。插件核验签名、商户、支付方式、订单号、渠道单号和正数金额。仅 `TRADE_SUCCESS` 视为已付款。宿主再比对已保存的金额及订单信息，完成幂等处理后返回纯文本 `success`。浏览器返回页面不触发入账。

## 查询与退款

- 默认在提交地址同目录请求 `GET api.php?act=order`。可用 `query_api_url` 覆盖。查询请求按网关协议含商户密钥，代理和网关日志须屏蔽查询参数。成功码为 `1`，状态 `1` 表示已付，`0` 表示未付。兼容 `POST /api/findorder`，要求返回唯一记录，字段必须包含匹配的商户、支付方式、商户单号、渠道单号、金额和明确的支付状态。
- 网关未提供关单接口。付款码过期后先查单，未确认原单失效时不得另开一单或切换渠道。必要时联系网关核对。
- 原路退款默认关闭。商户后台开启退款 API 后再设置 `refund_enabled=true`。插件向提交地址同目录的 `api.php?act=refund` 发送 POST 表单，仅明确返回 `code=0` 才确认成功。部分通道只接受全额退款。此接口不支持商户退款幂等号，超时、断线或响应异常时须人工核对渠道记录，避免重复退款。
