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

## 可重复验证

- `cd backend`，运行 `go test ./internal/app/market ./internal/pkg/plugintrust ./internal/adapter/plugins/core ./internal/adapter/http ./cmd/server`。
- 仅在包含索引全部历史附件的目录使用 MARKET_ASSETS。运行 `MARKET_ASSETS=/tmp/all-versions go test -count=1 ./internal/app/market ./internal/adapter/plugins/core`。只执行当前系统的官方包。
- `MARKET_LIVE=1 go test -run TestLiveInstall -count=1 ./internal/app/market` 在临时 SQLite 里真实下载易支付并进行安装、升级、重装和回滚。不会发起交易。
- Linux amd64 下将受审核的 plugin-template 分支单独检出到 ../template，从主仓库根运行 `bash script/market/rehearse.sh ../template`。使用临时密钥构建三个版本，验证多实例、加密配置、失败恢复、锁定、撤销和恢复。禁止对来源不明的代码运行该脚本。

## 主控接口

主管理员使用现有管理会话访问 `/admin/api/v1/plugin-market/`。GET status 读取缓存目录、已安装状态和源设置，GET summary 读取更新和撤销数量，GET jobs 查看任务，GET reviews 读取独立评论快照。POST check 手动刷新。POST plan 传 id、version，可选 backup 或 mode、source。不接收平台、安装路径或 URL。POST action 必须有 code 和 action。install 与 cancel 用 token，settings 用完整 settings，trust 用 id、hash 和 confirmation。安装令牌同时作为幂等任务 ID。无令牌的匿名请求不可读取目录管理接口。

## 当前分支如何保持有效

在主仓库为 `registry-publish` 环境限制仅受保护的 main，配置 INDEX_SIGNING_KEY、REVOKE_SIGNING_KEY 和仅限 Registry 的 CNB_TOKEN，保护 plugin-registry 分支。合并到 main 后手动运行一次 **Renew verified plugin catalog**，核对两端提交号和有效时间。之后每周一自动运行。GitHub 环境如设有人工审批，需要及时批准。这个兼容流程只延长两份已签名数据的有效期，不读取新的 YAML，不执行插件或目录分支代码。新增插件和紧急撤销仍按 Registry 维护说明签发，撤销不能等到周一。迁入独立仓库前先停掉这里的定时任务，避免双签发。

- 如某端推送失败，先核实两端提交历史，确认领先的提交由本次受信发布产生，分别复核公钥、版本和撤销规则。只对落后端做快进同步，再运行工作流。不得强推。
- 离线续签时在干净、同版本的目录副本提供上述两把签名密钥作为环境变量，执行 `python3 -I script/market/renew.py ../Registry/v1`，核对变动仅为签名、时间、序号和安全版本后，提交这两个文件并把同一提交推到 GitHub plugin-registry 和 CNB main。
- 已过期、内容被改动或时钟异常会阻止自动续签。先核对时间与两端历史，经人工复审后通过 Registry 正常的撤销签发和完整目录签发流程恢复。监控工作流失败通知和两份快照的 expires 字段，至少提前一周处理。
