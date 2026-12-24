# 管理员 App 接入操作确认

系统更新和插件中心共用一个 30 分钟的验证窗口。App 端需要在原有登录审批流程里增加一种用途。无需接入厂商推送，也不用新建长连接。

## 先看请求用途

打开管理 App 后，使用已完成登录验证的管理员凭证，连接 `wss://站点/admin/api/v1/auth/approval/ws`。握手请求头带 `Authorization: Bearer <access_token>`。使用后端的 API 路径，自定义的管理台网页入口不用拼进去。

保持 WebSocket 的自动 Pong，不发送业务消息。收到 `approval.sync` 时用最新的 `pending` 替换旧弹窗，按 `id` 去重。为空时关闭弹窗。网络断开时重连，凭证过期时先刷新。退到后台可断开，回到前台重新建立连接。不能用 WebSocket 时可调用 `POST /admin/api/v1/auth/approval/pending`，发送 `{"wait":true}`，返回 idle 后继续等待。

下面是操作授权消息的示例。时间为 Unix 秒。

```json
{
  "type": "approval.sync",
  "server_time": 1800000000,
  "pending": {
    "id": "0123456789abcdef0123456789abcdef",
    "method": "push",
    "purpose": "maintenance",
    "message": "授权当前网页管理插件和系统更新。每次成功操作后，30 分钟内可继续操作。",
    "number": "0362",
    "browser": "Chrome",
    "ip": "192.0.2.10",
    "expires_at": 1800000120
  }
}
```

- 没有 `purpose` 或值为 `login` 时，沿用登录弹窗。其他未知用途请拒绝处理。
- `maintenance` 时标题用「授权插件与系统更新」，显示 message、来源浏览器、IP 地址、四位核对码和剩余秒数。提示用户只确认自己刚发起的操作。数字保留前导零。
- 扫码沿用 `xiaoheifs://admin-login/<id>`。仅接受 32 位十六进制 ID，向当前已登录站点的 `POST /admin/api/v1/auth/approval/scan` 发送 `{"id":"…"}`。根据返回的用途显示弹窗。扫码不会自动同意。
- 按同意或拒绝后调用 `POST /admin/api/v1/auth/approval/decision`。操作授权必须带上原用途，防止旧客户端把操作授权当成登录处理。

```json
{"id":"0123456789abcdef0123456789abcdef","purpose":"maintenance","decision":"approve"}
```

拒绝用 `deny`。收到 `{"ok":true}` 后关闭弹窗，保留 App 原会话。请求只有 120 秒有效。遇到 403 时停止提交，按错误码提示账号不符、请求失效或已处理。不要记录凭证、轮询密钥或完整二维码。

## App 内直接管理

管理员 App 使用现有登录接口并传 `client: "admin_app"`，按站点要求完成登录时的二次验证。后续使用服务器签发的同一账号 App 访问凭证。主管理员直接调用 `/admin/api/v1/plugin-market/action` 或 `/admin/api/v1/system-update/action` 时省略 `code`。保留安装计划、风险文本和操作确认。普通管理员、手机浏览器不会获得此豁免。

## 网页侧接口

以下路径相对于 `/admin/api/v1/operation-auth/`，均要求主管理员会话。

| 请求 | 用法 |
| --- | --- |
| GET status | 返回 verified、native 和 expires_at。查询不续期 |
| POST start | 发送 `{"method":"push"}` 或 `{"method":"qr"}`。只在网页保存 poll_token |
| POST result | 发送 id 和 poll_token。等待 pending 或 scanned 结束，关闭弹窗时加 cancel 为 true |

approved 只授予发起网页一次操作窗口，不返回登录令牌。denied、expired、cancelled 为终止状态。网页可直接在操作请求中填写 6 位动态码，成功后获得同样的授权。只有受理成功的敏感操作才续期，切换登录凭证、更改密码、重置验证器或服务重启后需要重新验证。
