# 安装财务系统

初次试用建议用完整发布包。上线前先准备站点域名、HTTPS 证书、可写的独立目录和空数据库。当前项目处于 Alpha 阶段，建议先在隔离环境验收。

## 下载与启动

到 [GitHub Releases](https://github.com/danvei233/xiaoheiFS/releases) 找主系统版本，新版下载 `xiaoheifs-版本-linux-amd64.zip` 或 `xiaoheifs-版本-windows-amd64.zip`，同时下载同名 `.sha256` 和 `.sig` 文件并[验证签名](../admin/update#维护者发布流程)。ARM64 机器选择 arm64 包。旧版 Linux 可能仍提供 tar.gz。不要误选探针、手机 App 或源码压缩包。发布版本可能早于本手册，缺功能时先核对版本。

### Linux x86_64

在只放这一份包和校验文件的目录，用独立的普通用户执行。安装目录应为空，避免覆盖老站文件。

```bash
uname -m
sha256sum -c xiaoheifs-*-linux-amd64.zip.sha256
mkdir xiaohei
unzip xiaoheifs-*-linux-amd64.zip -d xiaohei
cd xiaohei
chmod +x server
APP_ADDR=127.0.0.1:8080 ./server
```

校验失败先重新下载。服务启动后保留终端。远程服务器可以在自己电脑的另一个终端运行 `ssh -N -L 8080:127.0.0.1:8080 用户名@服务器地址`，再打开 `http://127.0.0.1:8080/install`。完成前避免把安装入口暴露给其他人。

### Windows x64

在 PowerShell 用 `Get-FileHash .\实际文件名.zip -Algorithm SHA256` 核对校验值。解压到可写文件夹，在该目录打开 PowerShell 运行以下命令。

```powershell
$env:APP_ADDR = "127.0.0.1:8080"
.\server.exe
```

打开 `http://127.0.0.1:8080/install`。新发行包已内置网页。若旧版首页空白，确认 `static/index.html` 与 `server.exe` 的相对位置没有变。

## 第一步，连接数据库

![MySQL 安装表单包含主机地址、端口、账号、数据库名和连接参数](/images/install.webp)

| 选项 | 适合 | 需要填写 |
| --- | --- | --- |
| SQLite | 单机试用 | 可写文件路径，例如 `./data/app.db`。相对位置从配置文件所在目录算起 |
| MySQL | 常规部署 | 主机、端口（通常 3306）、数据库账号、密码、空库名及连接参数 |
| PostgreSQL | 已有 PostgreSQL 服务 | 主机、端口（通常 5432）、数据库账号、密码、空库名及连接参数 |

在数据库管理工具中新建空库，例如 `xiaohei`，为专用账号授予该库建表、建索引、迁移和日常读写权限。不要用线上其他业务库试装。点「检测连接并继续」。遇到报错，从财务服务所在机器确认数据库可达、允许该来源连接，且账号有权限。

## 第二步，填写站点信息

![站点信息中填写对外使用的完整地址](/images/site.webp)

站点名称会出现在官网和控制台。仅本机试用可填 `http://127.0.0.1:8080`。正式站填用户能访问的完整地址，例如 `https://cloud.example.com`，不加后台路径、参数或锚点。地址会影响邮件链接和支付回调。

## 第三步，创建管理员

![设置管理员账号、密码和随机生成的后台路径](/images/admin.webp)

填管理员账号和独立强密码，密码至少 6 个字符，最多 72 字节。路径仅支持字母和数字，可点「随机生成」。把显示的 `https://站点/自定义路径/login` 保存到密码管理器。文档截图使用演示路径，请使用自己生成的地址。

## 第四步，确认安装结果

点「开始安装」，等待系统初始化数据库并写入 `app.config.yaml` 和 `install.lock`。浏览器打开 `/api/v1/install/status`，确认 `installed` 和 `ready` 都为 `true`，再用上一步的网址登录后台。已完成安装后再次打开 `/install` 显示找不到页面属于正常保护。

::: tip 安装后
先保留配置文件、安装锁和数据库备份。需要长期运行或换成源码版，请看 [部署、备份与升级](./deploy)。下一步可以 [接入上游并开通首台机器](./first)。
:::
