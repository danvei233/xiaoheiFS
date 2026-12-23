# 芒竹云实名认证

对接芒竹云实名服务，配置应用接口后核对核验结果及计费。

## 快速使用

1. 在管理台的插件市场安装 `mangzhu_realname`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在实名认证配置中选择实例，核对回跳地址和结果查询，使用已获授权的测试身份。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/identity.html)

## mangzhu_realname（芒竹云实名认证）

## 能力

- `Start`：发起实名认证
- `QueryResult`：查询实名认证结果

## 配置项

- `base_url`：默认 `https://e.mangzhuyun.cn`
- `api_key`：芒竹云分配密钥（必填）
- `auth_mode`：`two_factor` / `three_factor` / `face`
- `face_provider`：`baidu` / `wechat`（`auth_mode=face` 时使用）
- `callback_url`：面容流程回调地址（可由 Start 参数覆盖）
- `timeout_sec`：HTTP 超时秒数

## Start 参数约定

- 通用必填：`params.name`、`params.id_number`
- 三要素：额外传 `params.mobile`（兼容 `params.phone`）
- 面容流程：可传 `params.callback_url`

## 状态说明

- 同步模式（二要素/三要素）：
  - `Start` 会调用上游并缓存结果，返回 `next_step=query_result`
  - `QueryResult` 返回 `VERIFIED` 或 `FAILED`
- 面容模式（百度/微信）：
  - `Start` 返回 `url` 与 `token`，`next_step=redirect`
  - `QueryResult` 返回 `PENDING`/`VERIFIED`/`FAILED`
