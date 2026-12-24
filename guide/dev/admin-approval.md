# 管理员 App 登录确认接口

当管理员打开 App 时，连接本站。网页发起登录后，App 弹出确认框。退到后台、退出或切换站点时关闭连接，回到前台重新连接。无需 Firebase 或系统通知权限。

## 1. 获取手机登录凭证

以下 HTTP 路径以 `https://站点域名/admin/api/v1/auth/` 为前缀。自定义管理路径只填进 `admin_path`，不要替换接口地址里的 `admin`。

1. `POST login`，发送 JSON 字段 `username`、`password`、`admin_path`、`client`。管理端 App 的 `client` 必须是 `admin_app`，不要传 `app_approval: true`，那个开关给网页用。
2. 若返回 `mfa_bind_required`，先完成原有绑定流程。若需二次验证，用登录返回的访问令牌调用 `POST 2fa/unlock`，提交 `{"totp_code":"六位动态码"}`。保存解锁后返回的两枚新令牌，覆盖解锁前的令牌。
3. 后续请求和 WebSocket 握手都带 `Authorization: Bearer <access_token>`。禁止把令牌放进 URL、二维码、日志或报错截图。浏览器登录令牌和 API 密钥不能审批。

## 2. 前台保持一条 WebSocket 连接

```dart
final socket = await WebSocket.connect(
  'wss://$host/admin/api/v1/auth/approval/ws',
  headers: {'Authorization': 'Bearer $accessToken'},
);
```

这是只读订阅。服务端每 20 秒发送一次 WebSocket Ping，60 秒未收到 Pong 就断开。Dart 的 `dart:io` 自动响应，不要发送文本心跳。连接成功立即同步一次，此后仅在当前管理员待审批的网页登录发生变化时发送完整状态。

```json
{
  "type": "approval.sync",
  "server_time": 1800000000,
  "pending": {
    "id": "0123456789abcdef0123456789abcdef",
    "number": "0371",
    "method": "push",
    "ip": "192.0.2.10",
    "browser": "Chrome",
    "expires_at": 1800000120
  }
}
```

- 收到非空 `pending` 时，用全局导航器在当前页面上弹窗。展示本站域名、当前管理员、浏览器、IP、四位核对数字和剩余时间。数字是字符串，需要保留开头的零。倒计时使用 `expires_at - server_time` 秒。
- 按站点、账号、请求 ID 去重。重连时可能再次收到同一条。收到新 ID 时替换旧弹窗，收到 `{"type":"approval.sync","server_time":1800000010,"pending":null}` 时关闭对应的推送弹窗。不要关掉独立的扫码确认框。
- 用户点击同意或拒绝后才提交决定。审批后、网页取消、超时或其他手机已处理，都会同步最新状态。请求有效期 120 秒。同一账号发起推送需间隔 30 秒。
- 网络中断时按 1、2、4、8、16、30 秒退避重连，最多间隔 30 秒。切换账号或退后台时取消重连并忽略旧连接回调。

## 3. 扫码和提交决定

扫码仅接受 `xiaoheifs://admin-login/<32位小写十六进制ID>`。取出 ID 后，在当前已登录站点调用 `POST approval/scan`，发送 `{"id":"请求ID"}`。返回值直接是上面的 pending 对象。弹出同一个确认框，等待用户核对。扫码请求不会通过 WebSocket 广播。同账号可在有效期内重扫，扫码本身不会批准。

同意时调用 `POST approval/decision`，发送 `{"id":"请求ID","decision":"approve"}`。拒绝时将 `decision` 改为 `deny`。成功返回 `{"ok":true}`。浏览器自行领取结果，App 不需要 `poll_token`。手机同意扫码登录后，网页无需再次输入动态验证码。

## 4. 断线和错误处理

WebSocket 握手失败时，部分手机无法读取 HTTP 错误正文。调用 `POST approval/pending`，发送 `{"wait":false}` 取得明确错误。返回 `{"status":"idle"}` 表示没有请求，否则成功响应直接是请求对象。网关不支持 WebSocket 时，可用 `{"wait":true}` 持续长轮询，每次最长等待 18 秒，客户端超时设为 25 秒。收到请求先暂停轮询，处理完再继续。不要同时运行两套监听。

| 返回结果 | App 应该做什么 |
| --- | --- |
| HTTP 401 或连接关闭码 4401 | 只刷新一次。向 `POST refresh` 发送 `{"refresh_token":"当前刷新令牌"}`，保存两枚新令牌，再重试原请求或重连。并发请求共用一次刷新 |
| HTTP 403，`admin_app_login_required` 或 `admin_session_required` | 提示使用管理员账号密码重新登录 App，停止循环重试 |
| HTTP 403，`admin_app_mfa_required` | 完成手机二次验证，使用解锁后的新令牌 |
| 连接关闭码 4403 | 暂停重连，按关闭原因或 pending 接口返回的 code 引导重新认证 |
| HTTP 403，`approval_inactive` 或 `approval_resolved` | 关闭该请求，提示已过期、已取消或已处理。保留手机登录状态 |
| HTTP 403，`approval_mismatch` | 检查账号和扫码步骤，不要替其他账号提交 |
| HTTP 429 | 稍后再发起，避免连点 |

旧版手机会话可能收到 `401 approval_refresh_required`。刷新时只有旧版签发的、已完成二次验证、账号安全信息未变更的 120 天管理员刷新令牌可以自动迁移。其余情况请重新登录。错误正文包含 `code` 与可展示的 `error`。

请求保存在后端进程内。重启后需重新发起，多个进程部署时网页与手机的认证请求必须路由至同一进程。反向代理需要转发 Upgrade、Connection 和 Authorization，请将读取超时设置为 60 秒以上。
