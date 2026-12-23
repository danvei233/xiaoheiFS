# 阿里云短信

将验证码和业务通知发往已审核的阿里云短信模板，按实际发送计费。

## 快速使用

1. 在管理台的插件市场安装 `alisms`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在短信设置中绑定实例，配置模板变量和签名，经授权后向测试号码试发。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/identity.html)

## alisms（阿里云短信）

## 能力

- `Send`：模板短信（TemplateCode + TemplateParam）

## 配置项（插件管理页 -> 配置）

来自 `schemas/config.schema.json`：

- `access_key_id`
- `access_key_secret`（secret）
- `sign_name`：短信签名

## Send 约定

本插件按阿里云短信产品能力发送“模板短信”。如果宿主传入 `content` 但未传 `template_id`，插件会返回参数错误（InvalidArgument），不会静默忽略。
