# 支付宝开放平台

电脑网站、手机网站与扫码支付，支持商户回调和主动查单。请核对应用与收款方。

## 快速使用

1. 在管理台的插件市场安装 `alipay_open`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在支付设置中核对渠道总开关、订单支付和钱包充值，先在隔离环境检查支付状态与回调。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/payment.html)

## 支付宝开放平台（alipay_open）

支持订单付款和钱包充值。插件使用 GoPay v1.5.115 和 RSA2 公钥模式。请在支付宝开放平台为应用签约所需产品，并在管理后台只启用已开通的支付方式。

| 后台支付方式 | 对应产品 | 用户操作 |
| --- | --- | --- |
| `alipay_open.alipay_wap` | 手机网站支付 | 在手机浏览器跳转到支付宝 |
| `alipay_open.alipay_page` | 电脑网站支付 | 在浏览器打开支付宝收银台 |
| `alipay_open.alipay_precreate` | 当面付 | 使用支付宝扫描收款码 |

## 配置

1. 在支付宝开放平台创建或选定应用，选择公钥加签模式，上传**应用公钥**。将应用 ID 填入 `app_id`，将对应的**应用私钥**填入 `app_private_key`。私钥支持 PKCS#1 和 PKCS#8。
2. 将平台提供的**支付宝公钥**填入 `alipay_public_key`，用于验证异步通知和网关响应。公钥使用 PKIX 格式。两种密钥均支持完整 PEM 或 Base64 内容。请妥善保管私钥。
3. 建议填写 `seller_id`（收款方 PID）。填写后，下单指定收款方，回调也必须带有一致的卖家 ID。
4. `is_prod` 默认关闭，使用新版沙箱。上线时换成正式应用的 ID 和密钥，核对 PID，开启生产环境。沙箱和生产环境的配置需分别匹配。
5. `timeout_sec` 是单次网关请求超时，默认 10 秒，范围 1 至 60 秒。宿主传入的支付过期时间独立生效。
6. 一般留空 `default_notify_url` 和 `default_return_url`。插件优先使用宿主为当前业务生成的异步通知和浏览器返回地址。异步通知地址必须可从公网访问，生产环境建议使用 HTTPS。

## 通知与入账

下表的 `{provider}` 使用完整支付方式，例如 `alipay_open.alipay_wap`。

| 业务 | 支付宝通知路径 |
| --- | --- |
| 订单 | `POST /api/v1/payments/notify/{provider}` |
| 钱包充值 | `POST /api/v1/wallet/payments/notify/{provider}` |

请保留原始表单。插件按 RSA2 验签，校验应用 ID、已配置的卖家 ID、商户单号、支付宝交易号、金额和交易状态。宿主还需将订单、渠道及金额与本地支付记录核对，幂等处理后回复纯文本 `success`。浏览器返回页面只展示结果，不能单独触发入账。

## 交易处理

- 宿主持久化的支付单号 `order_no` 原样传给 `out_trade_no`。支付宝交易流水号 `trade_no` 在通知或查单结果中取得。人民币金额使用整数分，网关请求精确转换为元。
- `extra.expires_at` 使用 Unix 秒数字符串，未指定时默认 15 分钟。网页支付返回 `pay_url` 和 `extra.pay_type=redirect`。当面付返回 `extra.pay_type=qr`，使用 `extra.qr_code` 的内容生成二维码。
- `QueryPayment` 通过 `alipay.trade.query` 查询。仅 `TRADE_SUCCESS` 和 `TRADE_FINISHED` 表示已支付。`WAIT_BUYER_PAY` 表示待支付，`TRADE_CLOSED` 表示已关闭。网页链接打开前，支付宝可能尚未建单。查无交易或请求超时时，不能推断交易已关闭。
- `ClosePayment` 使用 `alipay.trade.close` 关闭未付款交易。关单结果不明时应重新查单。
- `Refund` 使用 `alipay.trade.refund` 原路退款，退款单号 `refund_no` 作为 `out_request_no`。同笔退款重试必须复用原退款单号和金额。遇到重复请求或累计退款金额时，插件通过 `alipay.trade.fastpay.refund.query` 核对单笔结果。

## 本地验证

从 `backend` 运行 `go test ./plugin-demo/pluginv1/payment_alipay_open`。测试临时生成 RSA 密钥，使用内存中的模拟网关检查签名、回调、查单、关单和退款。商户签约状态与回调公网连通性需在实际环境中验证。
