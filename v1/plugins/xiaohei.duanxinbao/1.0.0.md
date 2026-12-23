# 短信宝

使用短信宝账号发送模板短信。先确认密码格式和短信内容签名。

## 快速使用

1. 在管理台的插件市场安装 `duanxinbao`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在短信设置中绑定实例，配置模板变量和签名，经授权后向测试号码试发。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/identity.html)

## Duanxinbao SMS Plugin

- Plugin ID: `duanxinbao`
- Category: `sms`

## Config

- `username`: 短信宝用户名（必填）
- `passwd`: 密码或 32 位 MD5（必填）
- `passwd_is_md5`: `true` 表示 `passwd` 已是 MD5，`false` 表示插件内自动转 MD5
- `goods_id`: 专用通道产品 ID（可选）
- `endpoint`: 发送接口地址，默认 `https://api.smsbao.com/sms`
- `timeout_sec`: 请求超时秒数

## Send behavior

- 使用 `SendSmsRequest.content` 作为短信内容（必填）
- `SendSmsRequest.phones` 支持单发/逗号拼接群发
- 当 `SendSmsRequest.template_id` 非空时，作为 `g` 参数覆盖 `goods_id`
- 返回 `0` 视为成功
