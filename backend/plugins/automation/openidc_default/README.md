# OpenIDCS

版本 v0.1.3 · GPL-3.0 · 官方签名

连接 OpenIDCS 客户端，同步镜像并执行实例操作。可限制到指定宿主机。

在 OpenIDCS 客户端确认目标宿主机有可用镜像。首次同步先核对主机名和模板。实例对应宿主机名及虚拟机 UUID，迁移前请保留原映射。

## 首次配置

在「插件中心 → 已安装」启用 OpenIDCS，在「售卖目录 → 商品类型」选择插件并填写连接参数。新版主控为每个商品类型单独加密保存配置。更换地址时需要重新填写密钥。先预览同步内容，确认库存和售价后再开放购买。

从旧版升级后请检查服务工作目录中的历史 `plugin.log`。如包含连接凭据，请限制文件访问并轮换密钥。此版本停止向该文件追加配置。

![OpenIDCS配置表单示例](https://raw.githubusercontent.com/XiaoheiCloud/xiaoheiFS-Plugins/openidc_default-v0.1.2/plugins/automation/openidc_default/images/settings.png)

截图取自小黑云财务 v0.4.2-beta.11 隔离环境，使用演示数据。密钥请在本机填写，勿发到评论或工单。

## 参数怎么填

| 参数 | 选择或建议值 | 填写说明 |
| --- | --- | --- |
| `base_url` | 必填 | 填 OpenIDCS-Client 服务地址，如 https://client.example.com:1880，不带接口路径。 |
| `api_key` | 必填 | 客户端签发的令牌本身，不重复加 Bearer 前缀。 |
| `timeout_sec` | 建议 180 | 导入磁盘、扩容和启动耗时较长，应显式填写秒数，最大 600。主控也可能另有限时。 |
| `retry` | 建议 1 | 额外尝试 0–5 次。超时先到宿主机检查是否已经创建。 |
| `dry_run` | 正式关闭 | 演练用于隔离排查。上线前关闭并检查真实实例状态。 |
| `hs_name` | 扩展项 | 填写客户端记录的宿主机名以过滤镜像，留空查询全部。当前主控通用表单未提供此项。 |
| `default_nic_type` | 扩展项 | 默认 nat 分配 NAT 网卡，pub 使用公网，none 不分配。当前通用表单未提供此项，不要将其写进地址栏。 |

## 使用前核对

**有主机却没有镜像？**

确认镜像实际存在于目标主机，核对令牌权限和主机名。上游不提供套餐时需要在本地维护。

![OpenIDCS已安装实例的功能与状态](https://raw.githubusercontent.com/XiaoheiCloud/xiaoheiFS-Plugins/openidc_default-v0.1.2/plugins/automation/openidc_default/images/capabilities.png)

图中是更新前安装的实例，当前发布版本见页首。插件声明的能力还受服务商权限和实际配置限制。

## 相关资料

插件免费，采用 GPL-3.0-only 许可。第三方服务的费用以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/overview.html)
