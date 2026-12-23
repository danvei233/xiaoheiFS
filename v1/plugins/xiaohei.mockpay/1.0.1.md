# 模拟支付

仅用于隔离环境的收银台联调。模拟付款不代表真实入账，生产环境禁止启用。

## 快速使用

1. 在管理台的插件市场安装 `mockpay`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在支付设置中核对渠道总开关、订单支付和钱包充值，先在隔离环境检查支付状态与回调。

插件免费，GPL-3.0-only。仅测试，无真实支付。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/payment.html)

## MockPay Disk Plugin

Test-only payment plugin for local/debug use.

Required config:
- `confirm_text`: `我已确认我在进行测试而非生产环境`
- `public_base_url`: public URL of your backend (ngrok/cloudflared)
- `sign_key`: any non-empty secret

Method exposed:
- `mock` (provider key in system: `mockpay.mock`)
