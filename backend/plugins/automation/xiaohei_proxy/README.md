# xiaohei_proxy（代理对接自动化）

该内置插件用于把另一个 xiaohei 财务系统作为上游自动化节点进行对接。

## 实例操作

支持控制面板、VNC、重装系统、重置密码和升降配。上游节点需要开放对应操作。释放实例需要上游管理 API 的删除权限，插件默认不声明自助退款能力。

## 配置项

- `base_url`: 上游地址，例如 `https://upstream.example.com`
- `open_akid`: 上游开放接口 `AKID`
- `open_secret`: 上游开放接口 `Secret`
- `admin_api_key`: 上游管理 API Key（用于目录/管理动作）
- `price_rate`: 价格倍率（同步套餐价格时使用）
- `goods_type_id`: 上游商品类型 ID（`0` 表示不过滤）
- `timeout_sec`: 请求超时秒数
- `retry`: 重试次数
- `dry_run`: 调试模式

