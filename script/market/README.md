# 插件发布和恢复

[公开源码](https://cnb.cool/XiaoheiCloud/Plugins) · [收录规则与撤销](https://cnb.cool/XiaoheiCloud/Registry) · [开发模板](https://cnb.cool/XiaoheiCloud/Plugin-Template)

## 核对、发布、升级

- 用 Go 1.25.14、Python 3.11+、cryptography。运行 `python3 script/market/package.py /tmp/plugin-pack --target linux_amd64`。缺少有效签名或文件与签名不一致时失败。proofs.json 只保存公开签名。普通主程序打包不需要读取任何插件签名密钥。系统发布参照仓库的正式构建说明。
- 更新官方插件时在 manifest 与 Go GetManifest 同步增加版本，更新每个包的 README、market.json 和配置。图标源见 icons.cjs，使用 sharp 渲染纯色 PNG。审核对应 commit 后，在隔离的发布环境注入 PLUGIN_SIGNING_KEY，执行 `python3 script/market/package.py /tmp/plugin-new --sign`。完整五平台签名生成后核对输出 proofs.json，把已审核的签名同步到此目录。只签一个插件时只合并该插件的五条签名，不要删除其他记录。
- 供独立分发的原始 commit 应同步到官方插件仓库。安装 requests 后，向发布子进程提供 CNB_TOKEN，执行 `python3 script/market/cnb_publish.py 该仓库的完整提交号 /tmp/plugin-new/ezpay-v1.1.1-*.zip`。每次只传同标签的五个文件。脚本不覆盖已有同名文件，最终检查匿名访问。将每个包的摘要、入口摘要、签名 ID、已公开的镜像 URL 及文档提交 Registry 审核。先验收再发索引。
- 系统签名使用原 UPDATE_SIGNING_KEY 和 UPDATE_PUBLIC_KEY。官方插件、目录和紧急撤销使用三把不同的 Ed25519 密钥。私钥是标准 Base64 编码的 32 字节 seed。每个角色的公钥在 backend/internal/pkg/plugintrust 下，可公开。不要把令牌放进配置示例、命令行参数或仓库。目录主分支和签名标签必须受保护。插件发布密钥不授予第三方贡献者。

| 私有文件 | Actions Secret | 范围 |
| --- | --- | --- |
| author.seed | PLUGIN_SIGNING_KEY | 官方插件库的 plugin-release 环境 |
| index.seed | INDEX_SIGNING_KEY | 目录签发 |
| revoke.seed | REVOKE_SIGNING_KEY | 仅撤销清单签发 |
| 单独申请 | CNB_TOKEN | 仅对应镜像项目的写权限 |

首次移交离线备份时运行 `python3 script/market/restore_keys.py ../market-owner`。输入旧系统发布 seed 和单独交付的加密恢复文本。工具不联网，校验全部公钥后仅向仓库外新目录写入三个文件。请在可信离线机执行，勿上传恢复文本或密钥。既有系统密钥只用于解开交接备份，日常更新不依赖它。

## 主控构建时复用插件签名

主控内置的轻舟 0.1.1、魔方财务 0.2.1 和小黑代理 0.2.1 会引用财务公共代码。打包时仅这三个版本用 Go 的 `-overlay` 读取发布时的 `internal/domain` 和 `internal/app/shared`，主控用当前分支的代码。这样改动财务错误提示或数据库字段时不会改变已签名插件的二进制。每个插件仍须通过原有的作者签名校验。

请用完整 Git 工作副本构建。浅克隆可先运行 `git fetch origin 0c7f1c512643c8910ba020e85323e93f7b29b895`。缺少固定提交或签名不一致时构建会中止。插件需要使用新版公共代码时，先升插件版本，再重新生成并核对五个平台的签名。

## 可重复验证

- `cd backend`，运行 `go test ./internal/app/market ./internal/pkg/plugintrust ./internal/adapter/plugins/core ./internal/adapter/http ./cmd/server`。
- 仅在包含索引全部历史附件的目录使用 MARKET_ASSETS。运行 `MARKET_ASSETS=/tmp/all-versions go test -count=1 ./internal/app/market ./internal/adapter/plugins/core`。只执行当前系统的官方包。
- `MARKET_LIVE=1 go test -run TestLiveInstall -count=1 ./internal/app/market` 在临时 SQLite 里分别严格指定 CNB 和 GitHub 下载易支付并进行安装、升级、重装和回滚。不会发起交易。
- Linux amd64 下将[插件模板](https://github.com/XiaoheiCloud/xiaoheiFS-Plugin-Template)的已审核提交单独检出到 ../template，从主仓库根运行 `bash script/market/rehearse.sh ../template`。使用临时密钥构建三个版本，验证多实例、加密配置、失败恢复、锁定、撤销和恢复。禁止对来源不明的代码运行该脚本。

## 主控接口

主管理员使用现有管理会话访问 `/admin/api/v1/plugin-market/`。GET status 读取缓存目录、已安装状态和源设置，GET summary 读取更新和撤销数量，GET jobs 查看任务，GET reviews 读取独立评论快照。POST check 手动刷新。POST plan 传 id、version，可选 backup 或 mode、source。不接收平台、安装路径或 URL。POST action 必须有 code 和 action。install 与 cancel 用 token，settings 用完整 settings，trust 用 id、hash 和 confirmation。安装令牌同时作为幂等任务 ID。无令牌的匿名请求不可读取目录管理接口。

## 交接到 XiaoheiCloud

[插件源码](https://github.com/XiaoheiCloud/xiaoheiFS-Plugins) · [市场目录](https://github.com/XiaoheiCloud/xiaoheiFS-Registry) · [开发模板](https://github.com/XiaoheiCloud/xiaoheiFS-Plugin-Template)

独立市场由组织仓库发布。主程序仓库继续管理系统发布，保留原有 UPDATE_SIGNING_KEY 和系统专用 CNB_TOKEN。不要把系统私钥复制到插件仓库。旧的主仓库目录续签工作流已退出发布流程，以免两个仓库签发冲突的目录。

1. 打开[插件仓库的环境设置](https://github.com/XiaoheiCloud/xiaoheiFS-Plugins/settings/environments)，新建 `plugin-release`。限制为审核过的插件标签。分别添加 PLUGIN_SIGNING_KEY 和仅允许写入 CNB Plugins 的 CNB_TOKEN。
2. 打开[目录仓库的环境设置](https://github.com/XiaoheiCloud/xiaoheiFS-Registry/settings/environments)，新建 `registry-publish`。限制为受保护的 main 分支。分别添加 INDEX_SIGNING_KEY、REVOKE_SIGNING_KEY 和仅允许写入 CNB Registry 的 CNB_TOKEN。两个令牌可以使用同一个变量名，但要分别申请并限制权限。私钥值为上表所列文件的单行内容。不要把加密恢复码直接填在 Secrets 里。
3. [在目录仓库运行 Publish registry](https://github.com/XiaoheiCloud/xiaoheiFS-Registry/actions/workflows/publish.yml)。首次配置后按顺序执行 security 和 catalog，核对两个源的签名、时间、序号。之后每周二自动刷新。设置了环境审批时需及时批准。紧急撤销单独跑 security。
4. 开启分支、标签、环境保护和审批，允许受控发布流程将签名结果快进到 main，关注失败通知。配置完成前至少每周检查两份快照的 expires，预留一周处理故障。使用插件中心的普通站长无需配置任何签名密钥。
5. 如某端推送失败，先核对历史和签名。确认领先的提交来自已审核发布，只对落后端快进。不要强推。用 repair 补发缺失的镜像。两份已签名数据均未过期时，可以在隔离的主程序源码目录向子进程传入对应的两把签名密钥，运行 `python3 -I script/market/renew.py ../Registry/v1` 后提交相同快照到两个 main。过期或被篡改的快照需人工复审，按目录维护手册重新签发。

### 用手机接收已核对的三把签名密钥

仅适用于这三把密钥的共同所有者。请先限制两个发布环境可用的分支和标签。整个过程不需要把系统密钥输入网页。

1. 在自己可信的浏览器打开[手机接收页](https://danvei233.github.io/xiaoheiFS/guide/plugin-handoff.html)，点「生成并复制临时公钥」，保持原标签页打开。用已认证的私密渠道交给密钥保管人以 `XH-PUB1.` 开头的整段公钥，并核对页面编号。
2. 保管人确认接收者身份和权限后，在可信离线电脑的项目根目录运行 `python3 -I script/market/wrap_mobile.py /path/to/private-keys < phone-public.txt`。输入目录应在仓库外，含恢复工具生成的三份 .seed 文件，限本人读取。脚本先匹配内置公钥，只输出针对这台手机的加密包。仅把与页面编号一致的 `XH-BOX1.` 加密包交还原接收者。
3. 在原页面粘贴加密包，点「在本机解密」。按卡片分开复制名称、密钥到对应的 GitHub 环境。用完点清除并清理输入法和系统剪贴板历史。避免使用云剪贴板、共享设备或带不可信扩展的浏览器。页面刷新、被回收或超过 30 分钟后要重新生成公钥并重新加密。
