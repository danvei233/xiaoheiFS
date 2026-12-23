# OpenIDCS

连接 OpenIDCS 客户端，同步镜像并执行实例操作。可限制到指定宿主机。

## 快速使用

1. 在管理台的插件市场安装 `openidc_default`，新安装默认停用。
2. 打开「已安装」，选择实例配置。使用独立的最小权限凭据，不要将密钥粘贴到讨论或日志。
3. 在售卖目录绑定实例，先预览同步内容，确认套餐、库存和价格后再开放购买。

插件免费，GPL-3.0-only。外部服务可能收费，请以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/overview.html)

### 配置

- `base_url` 填 OpenIDCS-Client 地址，推荐内网 HTTPS。不要带 API 路径。
- `api_key` 填客户端签发的 Bearer 令牌本身。
- `hs_name` 填宿主机名称过滤镜像，留空查询全部。
- `timeout_sec` 默认 15 秒，`retry` 默认 1。长任务先核对上游状态再决定是否重试。

保存后在售卖目录绑定实例，同步前查看差异并核对镜像。若镜像为空，检查宿主机名称、令牌和网络。
