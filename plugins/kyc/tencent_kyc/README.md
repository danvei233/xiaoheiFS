# 腾讯云人脸核身

通过腾讯云 FaceID 创建核身流程，查询用户完成状态。需开通核身服务。

## 快速使用

1. 在管理台的插件市场安装 `tencent_kyc`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在实名认证配置中选择实例，核对回跳地址和结果查询，使用已获授权的测试身份。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/identity.html)

## tencent_kyc（腾讯云 FaceID 实名/eKYC）

## 能力

- `Start`：发起认证（DetectAuth）
- `QueryResult`：查询结果（GetDetectInfo）

## 配置项（插件管理页 -> 配置）

此插件的 schema 由插件进程 `CoreService.GetConfigSchema()` 返回（目录下不提供静态 schema 文件）。主要字段：

- `secret_id`
- `secret_key`（secret）
- `rule_id`
- `region`（默认 `ap-guangzhou`）
- `timeout_sec`（默认 10）

## Start / QueryResult 约定

- `Start` 需要 `params.name` 与 `params.id_number`，可选：
  - `redirect_url`：完成后跳转 URL
  - `extra`：回传透传字段
  - `image_base64`：可选（具体能力取决于 RuleId 配置）
- `Start` 返回 token 为 `BizToken`，并返回 `url`（H5 认证地址）。
