# 部署、备份与升级

完整发布包通常已经包含前端、后端和一组编译好的插件。如果要部署当前分支的新功能，使用同一份源码构建三个部分，避免页面有按钮而后端缺接口。

## 正式发布包

需要支持自更新时，使用[签名构建](../admin/update#本地签名构建)，或下载已经签名的发布包。网页内置于主程序。先将 ZIP 解压到空目录，再按文档部署。请勿把整个发布包直接解压覆盖现有站点。

## 本地开发与容器测试

下面按 Linux AMD64、Go 1.25 和 Node.js 22 编写，在仓库根目录执行。使用新的输出目录，已有同名目录时先换路径。

```bash
set -e
out="$PWD/build/xiaohei-local"
mkdir -p "$out/static"
(cd frontend && npm ci && npm run build)
cp -a frontend/dist/. "$out/static/"
(
  cd backend
  CGO_ENABLED=0 go build -o "$out/server" ./cmd/server
  for id in automation/lightboat payment/alipay_open payment/wechatpay_v3; do
    dest="$out/plugins/$id"
    mkdir -p "$dest/bin/linux_amd64"
    cp -a "plugins/$id/." "$dest/"
    CGO_ENABLED=0 go build -o "$dest/bin/linux_amd64/plugin" \
      "./plugin-demo/pluginv1/${id//\//_}"
  done
)
cd "$out"
APP_ADDR=127.0.0.1:8080 ./server
```

示例编译轻舟、支付宝、微信支付。其他插件的目录名见 [内置插件清单](../plugins/overview)。这里直接用 Go 编译的开发程序不能用于自更新发布。默认后台与用户端均在 `frontend`，不必单独部署 `adminweb`。

## 使用 Docker

仓库的 `docker/docker-compose.yml` 提供 MySQL 与 Debian 应用示例。先复制一份到同目录，例如 `docker/local.yml`，不要提交个人配置。启动前做以下调整。

1. 替换示例密码，数据库只需在容器网络中可达，可去掉对宿主机发布的 3306 端口。应用端口可绑定为 `127.0.0.1:8080:8080`。
2. 若走安装向导，移除应用的 `APP_DB_TYPE` 和 `APP_DB_DSN` 覆盖，在向导中用服务名 `mysql`、端口 3306 和创建的库账号。
3. 默认 Dockerfile 没有把整套可执行插件打包到 `/app/plugins`。建议将上一节构建的完整运行目录挂到 `/app`，容器架构需一致。目录应包含 `server`、`static`、`plugins` 并可写，这样重建容器时仍保留站点配置、安装锁和上传内容。

在 `xiaohei-debian` 服务下添加以下配置，路径相对 `docker/local.yml`。

```yaml
volumes:
  - ../build/xiaohei-local:/app
```

```bash
docker compose -f docker/local.yml up -d --build
docker compose -f docker/local.yml logs -f xiaohei-debian
```

按 [安装向导](./install) 完成初始化。重建前备份 MySQL 数据卷和挂载目录，避免使用删除数据卷的选项。

## 让服务随系统启动

以 Linux systemd 为例。假定已有专用用户 `xiaohei`，完整安装目录位于 `/opt/xiaohei`，该用户能读写配置和数据、执行插件。将以下内容保存到 `/etc/systemd/system/xiaohei.service`。

```ini
[Unit]
Description=xiaoheiFS
After=network-online.target

[Service]
User=xiaohei
WorkingDirectory=/opt/xiaohei
Environment=APP_ADDR=127.0.0.1:8080
ExecStart=/opt/xiaohei/server
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

停止之前的前台进程，再执行 `sudo systemctl daemon-reload` 和 `sudo systemctl enable --now xiaohei`。用 `sudo journalctl -u xiaohei -f` 查看日志。遇到端口占用时先确认旧进程已退出。

## 反向代理与 HTTPS

给域名配置证书，再把站点根路径转发到本地服务。以下是 Nginx HTTPS 站点里的示例片段，支持探针 WebSocket。若前面还有 CDN，需按实际可信代理范围处理来源 IP。

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $remote_addr;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 300s;
}
```

配置生效后分别刷新官网、用户深层链接、后台登录页和安装状态接口。支付回调不能被登录页、验证码或页面缓存拦截。探针在线一段时间后还应能收到心跳。

## 备份和恢复

- **数据库**。MySQL、PostgreSQL 用一致性备份。SQLite 建议停服后备份数据库及同目录相关文件。
- **配置与文件**。一起保存 `app.config.*`、`install.lock`、插件目录、上传目录和实际运行版本。环境变量可覆盖文件，额外备份密钥管理系统里的 `APP_PLUGIN_MASTER_KEY` 等设置。丢失原密钥可能无法读取插件配置。
- **升级顺序**。暂停新交易，核对未完订单，做快照并在副本验证。停服务，替换同版本 `server`、`static` 和所需插件，保留配置与数据。重启后检查安装状态、登录、插件心跳、历史订单和测试支付。
- **回退**。若数据库已迁移，先核对升级后新增交易，再按同一时间点恢复程序、数据库和配置。恢复演练时隔离真实支付与自动化上游，避免重复扣款。
