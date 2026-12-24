# 系统更新

主管理员登录后，点击左上角的版本号，或进入「平台配置 → 系统更新」。发现新版时，版本号会变成带红点的「发现新版本」。切换其他页面会共用检查结果。

## 第一次使用

旧版需要先手动安装一份带版本号和可信公钥的发行版。开发构建会显示 `dev`，无法直接安装更新。请先[备份现有站点](../start/deploy)，保留原数据库、配置、插件和上传目录。新发行版已把网页打包进主程序，反向代理要把网页请求转到主程序，避免继续显示旧静态目录中的页面。

**仅第一位管理员能操作。** 保存设置、立即更新、回滚时可输入 6 位动态验证码，也可用管理员 App 点确认或扫码。插件与系统更新共用 30 分钟验证窗口，每次操作受理成功后重新计时。详见 [管理员 App 操作确认](../plugins/app-operations)。网页上的操作不会让你输入 CNB 令牌或签名密钥。

## 选择更新源和渠道

| 选择 | 实际效果 |
| --- | --- |
| 自动（默认） | 同时查腾讯 CNB 和 GitHub，按版本号合并。下载同一版本时优先 CNB，连接失败、超时或验签不通过会尝试另一份同版安装包 |
| 腾讯 CNB 或 GitHub | 仅使用选中的平台，适合排查网络问题 |
| Release（默认） | 仅看正式版，例如 `v1.5.0` |
| Beta | 同时看正式版和测试版，例如 `v1.6.0-beta.2`。不会收到 Alpha、RC 或 Nightly |

默认启动时检查一次，此后每 6 小时检查。关掉自动检查后仍可点「检查更新」。保存设置会按新选择检查一次。检查只读取版本信息，安装需要手动确认。切回 Release 后，如果当前测试版比正式版新，等下一个更高的正式版即可。

## 执行更新

1. 先看更新日志和发布日期，核对操作系统、架构和安装包大小。下方会列出各源的连接结果、耗时和可下载来源。能连到更新源的站点也可能没有适合本机的签名包。
2. 在低峰期备份数据库、配置、插件和用户上传文件。确认有空间保存旧程序和临时文件，确保安装目录仅服务账号及可信管理员可写。
3. 点「立即更新」，核对目标版本并输入验证码。系统会显示下载来源、进度、校验、解压和备份状态。同一时间只能执行一个任务。
4. 重启会短暂断开网页，保持页面打开，恢复后会自动刷新。独立看护程序检查新进程的版本号和数据库连通性，等待约 75 秒仍未就绪时尝试恢复原程序。查看更新历史确认最终结果。

更新仅替换主程序和内置网页。安装包里附带的插件供首次安装或单独升级使用，更新不会覆盖现有插件。配置和最近 30 条任务记录可在主程序同级的 `.xh-updates` 中查阅。界面列出仍有备份且数据库兼容的回滚目标，通常保留最近 3 次成功操作的旧程序。

::: warning 回滚范围
回滚会恢复程序和网页。数据库可能已在启动时执行迁移，恢复程序不会撤销数据库变更。若版本说明要求人工迁移，请停机备份后手动升级。恢复失败时，请先停服务并检查日志及 `.xh-updates/task-*/previous`，再根据备份恢复，切勿反复点击安装。
:::

## 不同部署方式

服务须能通过本机 `127.0.0.1` 和应用监听端口访问。安装目录与更新目录须在同一文件系统，具备执行、写入和重命名权限。后台不能指定任意下载地址或重启命令。

| 运行方式 | 设置方法 |
| --- | --- |
| Linux 或 Windows 直接运行 | 从安装目录启动 `server` 或 `server.exe`。独立看护进程负责重启，外部守护脚本请勿同时拉起进程 |
| Linux systemd | 在单元的 `[Service]` 中设置 `WorkingDirectory` 和 `Environment=XH_SYSTEMD_UNIT=xiaoheifs.service`，换成真实单元名。应用账号须能通过 `systemd-run` 启动临时看护单元，并用 `systemctl` 控制自己的服务。权限不足时使用手动升级 |
| Windows 原生服务 | 为服务进程设置 `XH_WINDOWS_SERVICE` 为服务名，使用服务名而非显示名。程序在自身目录启动，账号须有停止、启动该服务的权限 |
| NSSM | 设置应用工作目录及 `XH_WINDOWS_SERVICE`，另设 `XH_WINDOWS_WRAPPER=nssm`。通过 `nssm set 服务名 AppKillProcessTree 0` 避免重启时一并终止看护进程。先在测试机验证服务和插件的退出行为 |
| Docker 或容器平台 | 后台不替换容器内的文件。保留数据库与数据卷，按原部署方式拉取新版镜像并重新创建容器 |

## 本地签名构建

本地正式包和 GitHub 正式包共用 `script/release/publisher.pub` 中的 Ed25519 公钥。已有站点请保留原来配对的私钥，重新生成会导致老版本无法信任后续更新。没有发布私钥时可以运行开发版本。

1. 在可信电脑上准备 Go 1.25、Node.js 22、Python 3.9 或更高版本。从仓库根目录执行脚本。
2. 推荐用 `UPDATE_SIGNING_KEY_FILE` 指定仓库外的私钥文件。也支持默认位置 `backend/xh-signing-seed`。Linux 下将权限设为 `600`。若已设置 `UPDATE_SIGNING_KEY`，脚本优先读取它的值。
3. 选择要发布的真实标签。以下示例为不同平台的调用方式。

```bash
export UPDATE_SIGNING_KEY_FILE=/安全目录/xh-signing-seed
./script/build-linux.sh v1.5.0
GOARCH=arm64 ./script/build-linux.sh v1.6.0-beta.1
```

```bat
set "UPDATE_SIGNING_KEY_FILE=D:\secure\xh-signing-seed"
script\build-win.bat v1.5.0
```

脚本先核对签名身份，再构建网页、主程序和内置插件。签名前检查主程序的系统、架构、版本、公钥和网页构建标记。脚本会对签名结果重新验签，成功后才能在 `dist/<标签>/<系统>_<架构>/` 取到 ZIP、同名 `.sha256` 和 `.sig`。已有目录会阻止重复覆盖，请使用新版本号。对外分发时保留这三个原文件名。

本地构建不自动上传。原始 `go build` 仅适合开发测试。请勿上传私钥、整个源码工作目录或构建中间目录。

## 维护者发布流程

GitHub Release 发布时自动运行 `.github/workflows/release-build.yml`。也可在 Actions 中用已有 Release 标签手动运行。分支测试只使用临时密钥，不发布测试包。

如需为自己独立维护的新项目建立签名身份，只在首次发行前执行以下命令，并将打印出的公钥写入该项目的 `script/release/publisher.pub`。

```bash
cd backend
go run ./cmd/release-sign generate /安全目录/xh-signing-seed
```

在 GitHub 仓库「Settings → Secrets and variables → Actions」中配置发布凭据。

| 类型 | 名称 | 内容 |
| --- | --- | --- |
| Secret | `CNB_TOKEN` | 对 XiaoheiCloud/XiaoheiFS 有发布版本及上传附件权限的令牌 |
| Secret | `UPDATE_SIGNING_KEY` | 与仓库公钥配对的私钥文件中的一行 Base64 文本 |
| 可选 Variable | `UPDATE_PUBLIC_KEY` | 留空即使用仓库公钥。如已配置，必须和仓库公钥相同 |

仅允许可信维护者创建发布标签及修改工作流。公钥应另行公开供首次安装者核对。换公钥前需先安排信任迁移，否则旧版会拒绝新签名。涉及不向后兼容的数据库变更时，发布前必须更改 `backend/internal/pkg/release/verify.go` 中的兼容标识 `Epoch`，另行提供人工迁移说明。

发布时使用 `v1.5.0` 或 `v1.6.0-beta.1` 格式。工作流从标签检出代码，构建一次网页，每个平台生成一个 ZIP，并将同一套 ZIP、SHA256 文件、签名及说明发到 [GitHub](https://github.com/danvei233/xiaoheiFS/releases) 和 [CNB](https://cnb.cool/XiaoheiCloud/XiaoheiFS/-/releases)。镜像发布后还会匿名下载并对比内容。首次安装时可在可信版本源码的 backend 目录核对签名，安装包旁需有同名的 `.sha256` 和 `.sig` 文件。

```bash
export UPDATE_PUBLIC_KEY='从可信渠道取得的发布公钥'
go run ./cmd/release-sign verify /下载目录/xiaoheifs-v1.5.0-linux-amd64.zip
```

出现 `Verified` 后再解压。验签失败时检查文件名、版本、公钥和三份文件是否对应，禁止跳过验证。
