# 轻舟与OpenQZ

同步地区、线路和镜像，提交云主机任务并查询结果。首次使用先核对上游机器编号。

## 快速使用

1. 在管理台的插件市场安装 `lightboat`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在售卖目录绑定实例，先预览同步内容，确认套餐、库存和价格后再开放购买。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/lightboat.html)

## lightboat（轻舟自动化 / 面板对接）

## 能力

manifest 中 `capabilities.automation.features` 声明支持的模块（当前内置 lightboat 默认支持完整实例能力：catalog_sync / lifecycle / panel_login / vnc / reinstall / reset_password / resize / refund / port_mapping / backup / snapshot / firewall）。

## 配置项（插件管理页 -> 配置）

来自 `schemas/config.schema.json`：

- `base_url`：轻舟 API Base URL（示例：`https://panel.example.com/index.php/api/cloud`）
- `api_key`（secret）：API Key
- `timeout_sec`：请求超时（秒）
- `retry`：重试次数（仅对幂等请求生效）
- `dry_run`：仅调试用，开启后不会执行破坏性操作

## 多实例（多套轻舟）

同一个 `plugin_id=lightboat` 可以创建多个 `instance_id`（例如 `qz_a`、`qz_b`），每个实例独立配置/启停。
