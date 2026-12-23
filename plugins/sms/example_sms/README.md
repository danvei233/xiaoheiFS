# 小黑云财务 Go 插件模板

这里提供一个可编译的 v1 短信插件。启用演练后可以初始化、读取配置、检查健康状态。发送操作会明确拒绝，不会把验证码发给任何人。请勿直接接入生产。

1. 从此目录新建独立公开 GitHub 仓库。保留 LICENSE，替换插件目录名、入口、代码中名称和版本、两个 JSON、图标与插件 README。目录遵守 `plugins/分类/短名`、`plugin-demo/pluginv1/分类_短名`。市场 ID 为发布者短名加点加插件短名。禁止使用 xiaohei 身份。
2. 使用 Go 1.25.14，运行 `go test ./...`。安装 Python 3.11+ 与 cryptography、PyYAML。运行 `python keygen.py ../my-plugin.seed`，备份仓库外的文件。将文件内容保存为 GitHub 受保护环境 plugin-release 的 PLUGIN_SIGNING_KEY。只提交生成的 internal/pkg/plugintrust/author.pub。模板不附带任何预授权密钥。
3. 本机在隔离目录运行 `PLUGIN_SIGNING_KEY="$(cat ../my-plugin.seed)" python script/market/package.py out --sign`。需要单个目标可以加 `--target linux_amd64`。签名覆盖完整文件树。不可修改发布过的同一版本。
4. 设置分支和标签保护、签名环境审批。把 .github/workflows 下工作流放在独立仓库。推送 `example_sms-v1.0.0` 格式的标签。成功后检查五个 ZIP 和候选 YAML。重新发布先更新 manifest、gRPC 版本和使用说明。若发布中断，只允许补传缺少的同摘要文件。
5. 在 [Registry](https://github.com/danvei233/xiaoheiFS/tree/plugin-registry) 提交审核。将候选文件放在 plugins 下，更新时追加版本，保留历史。首次登记在 publishers.yaml 添加发布者、GitHub 用户和仓库数字 ID、公钥、许可及再分发依据。附上源码 commit、配置迁移和测试说明。审核完成前不会进入官方目录。Topic 只用于发现。
6. 若需要真发短信，请自行接入供应商，密钥必须由实例配置注入。失败和超时需区分，不记录手机号、正文和密钥。

本项目包含通用 SDK、协议生成文件和演练插件，按 GPL-3.0-only 分发，见 LICENSE。第三方依赖保留各自许可。
