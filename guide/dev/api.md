# 开放 API 与鉴权

对接另一套小黑财务时可直接用 [小黑代理插件](../plugins/proxy)。需要自行开发时，先在普通用户控制台创建 AKID 和 Key，用下面的只读目录请求验证连接。

## 三种凭据不要混用

| 场景 | 入口和认证 |
| --- | --- |
| 用户管理自己的密钥 | 登录后访问 `/console/api-keys`。`/api/v1/open/me/api-keys` 这组接口要求用户登录令牌 |
| 程序调用用户资源 | `/api/v1/open/*` 业务接口使用 AKID、Key 请求签名 |
| 后台服务间调用 | 「安全与审计 → API Keys」创建，按权限组访问允许的管理接口，请求头为 `X-API-Key` |

![普通用户 API 密钥管理的创建与签名示例入口](/images/keys.webp)

## 一个只读的 Node.js 示例

在服务端设置环境变量 `OPEN_ORIGIN`、`OPEN_AKID` 和 `OPEN_KEY`。前者为上游根地址，例如 `https://cloud.example.com`。Key 使用创建时复制的原值。不要把 Key 放进网页脚本、App 或公开仓库。

```js
import { createHash, createHmac, randomUUID } from 'node:crypto'

const { OPEN_ORIGIN, OPEN_AKID, OPEN_KEY } = process.env
if (!OPEN_ORIGIN || !OPEN_AKID || !OPEN_KEY) throw new Error('缺少上游地址或密钥')
const url = new URL('/api/v1/open/catalog', OPEN_ORIGIN)
const method = 'GET'
const ts = new Date().toISOString()
const nonce = randomUUID().replaceAll('-', '')
const hash = createHash('sha256').update('').digest('hex')
const text = [method, url.pathname, url.search.slice(1), ts, nonce, hash].join('\n')
const signature = createHmac('sha256', OPEN_KEY).update(text).digest('hex')
const response = await fetch(url, {
  method, redirect: 'error',
  headers: {
    'X-AKID': OPEN_AKID, 'X-Timestamp': ts,
    'X-Nonce': nonce, 'X-Signature': signature
  }
})
if (!response.ok) throw new Error('HTTP ' + response.status)
const result = await response.json()
console.log('可见商品类型数', result.goods_types?.length ?? 0)
```

保存为 `catalog.mjs` 并执行 `node catalog.mjs`。请求时间用 RFC3339，允许前后 300 秒偏差。每次请求使用新的随机值。参与签名的查询串不含 `?`，保留原顺序和编码。POST 请求先序列化一次，再用同一份正文计算摘要并发送。

## 常用接口

下表路径均接在 `/api/v1/open` 后。

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| GET | `/catalog`、`/system-images` | 读取用户可买商品和镜像 |
| GET | `/orders/:id` | 查询当前用户的订单结果 |
| POST | `/orders/instant/create` | 即时新购，可能直接扣余额。为同一业务请求保留同一 `Idempotency-Key` |
| POST | `/orders/instant/renew`、`/orders/instant/resize`、`/orders/instant/refund` | 续费、变配、申请退款，先确认权限和金额 |
| GET | `/vps`、`/vps/:id`、`/vps/:id/monitor` | 列表、详情、监控 |
| GET | `/vps/:id/panel?format=json`、`/vps/:id/vnc` | 申请临时面板或远程屏幕地址。面板受限密钥要求 `vps:panel` |
| POST | `/vps/:id/refresh` | 请求刷新当前实例 |

所有可用路由见 `backend/internal/adapter/http/router_routes_open.go`。401 先核对时钟、路径、查询串和请求体，403 检查密钥状态、归属和授权。写请求超时先查询原业务结果。密钥泄露时立即停用、换新并审计近期操作。
