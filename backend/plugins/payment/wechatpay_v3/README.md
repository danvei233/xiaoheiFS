# 微信支付V3

支持 Native、JSAPI 和 H5 收款。配置商户证书、回调和订单查询。

## 快速使用

1. 在管理台的插件市场安装 `wechatpay_v3`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在支付设置中核对渠道总开关、订单支付和钱包充值，先在隔离环境检查支付状态与回调。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/payment.html)

## 微信支付 API v3（wechatpay_v3）

插件通过 GoPay 接入微信支付直连商户 API v3。订单支付与钱包充值均可使用已开通的支付方式。商户号、AppID 和支付产品权限须匹配。

| 支付方式 | 适用场景 | 下单参数和返回值 |
| --- | --- | --- |
| `wechatpay_v3.wechat_native` | 桌面浏览器扫码 | 返回 `pay_type=qr`、`qr_code` 和 `pay_url`，请将链接生成二维码。 |
| `wechatpay_v3.wechat_jsapi` | 微信内置浏览器或小程序 | 传入当前 AppID 对应的用户 `extra.openid`，返回 `pay_type=jsapi` 和已签名的 JSON 字符串 `extra.jsapi`。 |
| `wechatpay_v3.wechat_h5` | 微信以外的手机浏览器 | 宿主从可信请求来源取得 `extra.client_ip`。返回 `pay_type=redirect` 和 `pay_url`，应在已登记域名的浏览器内及时打开。 |

`pay_type`、`qr_code` 和 `expires_at` 位于返回值的 `extra` 中。为兼容已有收银台，插件保留 `extra.pay_kind`、`extra.code_url` 和 `extra.jsapi_params_json`。

## 配置步骤

1. 在微信支付商户平台确认已绑定 AppID，开通所需产品。JSAPI 需要设置支付授权目录并取得用户 OpenID。H5 需要登记支付域名，反向代理应保留真实客户端 IP。只启用已满足条件的方式。
2. 在插件配置填写商户号 `mch_id`、`app_id`、商户 API 证书序列号 `merchant_serial_no` 和对应的商户私钥 `merchant_private_key_pem`。私钥可使用 `apiclient_key.pem` 全文或其 Base64 正文。另填 32 字节的 `api_v3_key`，用于解密通知。请勿把私钥或 API v3 密钥放入前端、日志或工单。
3. 使用微信支付公钥时，填写带 `PUB_KEY_ID_` 前缀的 `wechat_public_key_id` 和对应的 `wechat_public_key_pem`。使用平台证书的存量商户可同时留空这两项。插件会在初始化时下载平台证书，每隔 10 小时在下次使用时刷新。请允许服务器访问 `api.mch.weixin.qq.com`，保持系统时间同步。
4. 将站点地址设为公网可访问的 HTTPS 域名。通常留空 `default_notify_url` 和 `default_return_url`，插件优先采用宿主按业务生成的地址。请求超时 `timeout_sec` 默认 10 秒，可设为 1 到 60 秒。

## 通知和入账

订单与充值分别使用以下地址。将 `{provider}` 替换成表中完整的支付方式标识。

- 订单使用 `POST /api/v1/payments/notify/{provider}`
- 充值使用 `POST /api/v1/wallet/payments/notify/{provider}`

反向代理应原样转发请求体和 `Wechatpay-*` 请求头。插件验证时间戳（允许前后 5 分钟）、平台签名和密文，核对商户号、AppID、交易类型、币种及交易状态。支付成功时返回商户支付单号 `order_no`、微信交易号 `trade_no` 和订单总金额（整数分）。宿主应核对本地支付记录和金额，幂等入账后再响应 `{"code":"SUCCESS","message":"SUCCESS"}`。页面跳转和 JSAPI 调起结果均不能作为到账依据。

## 有效期、查单和原路退款

- 宿主在下单前保存唯一的 `order_no`，插件将它原样用作 `out_trade_no`。新单号为 6 至 32 位，允许数字、英文字母、下划线、短横线和星号。下单时 `trade_no` 为空，成功回调或查单后再取得微信交易号。
- `extra.expires_at` 为 Unix 秒数字符串，缺省有效期 15 分钟。H5 跳转链接仅在 5 分钟内有效，因此 H5 订单的有效期最多为 5 分钟。重新发起支付前请先查原单，避免重复支付。
- `QueryPayment` 和 `ClosePayment` 均以商户支付单号请求微信。查无此单、超时、验签失败或关单失败时不能推定订单已关闭。关单与付款同时发生时，须重新查单确认。
- `Refund` 优先使用微信交易号，缺少交易号时以商户支付单号申请原路退款。`total_amount` 为原支付总额，`amount` 为本次退款额，均为人民币整数分。每笔退款使用唯一且固定的 `refund_no`。
- 微信返回 `SUCCESS` 时退款成功，`PROCESSING` 表示仍在处理。支付查单的 `REFUND` 也不能证明退款到账。本版本不自动重试或轮询退款。处理超时、结果不明或状态异常时，请在微信支付商户平台按原退款单号核实，避免以新单号重复退款。

## 本地验证

在 `backend` 目录执行 `go test ./plugin-demo/pluginv1/payment_wechatpay_v3`。测试使用本地模拟网关和临时密钥，不需要真实商户凭据。

如需与独立网关联调，可在 `backend` 目录运行以下命令。需要 Go 1.24 或更高版本构建 [wxpay-sim](https://github.com/puppyhe/wxpay-sim/tree/29d9a3e94ac5e149f814f11e45b0d888fbbac9fb)。

```sh
simdir=$(mktemp -d)
git clone https://github.com/puppyhe/wxpay-sim.git "$simdir/src"
git -C "$simdir/src" checkout --detach 29d9a3e94ac5e149f814f11e45b0d888fbbac9fb
go -C "$simdir/src" build -o "$simdir/wxpay-sim" .
WXPAY_SIM_BIN="$simdir/wxpay-sim" go test -count=1 -v -run '^TestWXPaySim$' ./plugin-demo/pluginv1/payment_wechatpay_v3
```

测试自动创建临时商户和密钥，启动本机回调服务并开启严格验签。平台证书和微信支付公钥各跑一遍扫码、H5 和 JSAPI，检查查单、重复通知、错误签名、关单和退款。过期用例需要实际等待约 64 秒，添加 `-short` 可跳过等待。测试结束后会关闭服务并删除临时商户，下载的模拟器保留在 `$simdir`。

模拟器可以验证接口行为。正式上线前还需要用真实商户检查支付产品权限、H5 授权域名、微信内调起与公网回调。
