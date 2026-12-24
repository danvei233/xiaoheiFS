# 腾讯云短信

通过腾讯云应用和签名发送短信，核对模板编号和参数顺序。

## 快速使用

1. 在管理台的插件市场安装 `tencent_sms`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在短信设置中绑定实例，配置模板变量和签名，经授权后向测试号码试发。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/identity.html)

## tencent_sms（腾讯云短信）

## 能力

- `Send`：模板短信（TemplateId + TemplateParam）

## 配置项（插件管理页 -> 配置）

来自 `schemas/config.schema.json`：

- `secret_id`
- `secret_key`（secret）
- `sdk_app_id`
- `sign_name`

## Send 约定

- 按腾讯云短信 SendSms 接口发送模板短信。
- 变量参数需要按模板参数顺序传入；本插件会把 `vars` 视为有序参数（建议用 `"1".."n"` 作为 key）。
