# 小黑云财务插件目录

- [插件源代码](https://cnb.cool/XiaoheiCloud/Plugins) · [独立安装包](https://cnb.cool/XiaoheiCloud/Plugins/-/releases) · [Go 模板](https://cnb.cool/XiaoheiCloud/Plugin-Template)
- [市场入口](https://cnb.cool/XiaoheiCloud/Registry/-/git/raw/main/v1/index.json) · [撤销入口](https://cnb.cool/XiaoheiCloud/Registry/-/git/raw/main/v1/revoke.json) · [站长说明](https://danvei233.github.io/xiaoheiFS/guide/plugins/market)
- 提交插件和版本变更时，请以 [XiaoheiCloud/xiaoheiFS-Registry 的 main 分支](https://github.com/XiaoheiCloud/xiaoheiFS-Registry) 为目标创建 PR。[官方插件](https://github.com/XiaoheiCloud/xiaoheiFS-Plugins) · [开发模板](https://github.com/XiaoheiCloud/xiaoheiFS-Plugin-Template) · [GitHub 签名目录](https://raw.githubusercontent.com/XiaoheiCloud/xiaoheiFS-Registry/main/v1/index.json)。站长读取目录和安装包无需登录。

## 收录与版本变更

1. 使用 Python 3.11+，在隔离环境运行 `pip install -r requirements.txt`。先查开发者和源码仓库的数字 ID、Git 历史、授权、可再分发范围及域名控制权。由维护者向作者核验公钥。不可借用官方命名空间。
2. 在 publishers.yaml 登记发布者，将模板生成的 YAML 提案放到 plugins。ID 为发布者加插件短名。更新仅追加版本。每版对应独立 commit、Tag、说明、完整 ZIP 摘要、入口摘要、能力和版本约束。只接受开源免费且有再分发权的包。第三方服务的费用必须注明。按 schema.json 验证。更换发布者、权限、密钥、许可、上游仓库或二进制需要重新人工审查，检查依赖和配置迁移。
3. 用可信基线代码运行 `python registry.py check` 和 `python registry.py verify`。后者下载全部资产，校验压缩包、路径、文件树、签名、入口格式、架构与说明。PR 使用基线下的 pipeline.py 和 registry.py 验证变化的资产。绝不在带密钥的工作机运行候选插件。discovery 只产出候选清单，在 denied.yaml 加仓库数字 ID 排除候选。拒绝收录请关闭 PR。下架将对应条目的 withdrawn 设为 true，保留历史。
4. 审核合并后先 `python pipeline.py` 输出静态说明，再 `python registry.py publish`。签发前已存在的索引必须验签成功。密钥仅注入签名进程。发布 v1 目录并匿名取回，核对摘要。失败时重试同一份产物，不把未完成的镜像加入 sources。不可强推旧目录。同序号须字节一致。
5. v1/index.json 和 revoke.json 格式是 Base64 payload、signature。签名对象为解码后的 UTF-8 JSON 原始字节，键排序，无多余空格。索引带 min_security，撤销清单序号不得更低。签名有效期 30 日，**每周先续签撤销清单再续签目录**，另设到期告警。v1/plugins 和 publishers.json 用于浏览，安装以已验签的主索引为准。

## 紧急处置

在 revocations.yaml 提交列表。填写 id、publisher、key_id、repo_id 或 sha256 至少一种限定条件，可组合 range（例如 `<1.2.1`）。必须附 reason、time（Unix 秒）和 advice。以下只作格式示例。

```yaml
- id: example.example_sms
  range: '<1.0.1'
  reason: 旧版凭据可能外泄
  time: 1798038000
  advice: 暂停使用并轮换短信凭据
```

执行 `python registry.py revoke`，单独提交 v1/revoke.json 并同步两个远端。撤销优先于锁版。核实受影响插件已停止，通知站长检查日志、更换供应商凭据，再审核新版本。误撤销需提交新的更高序号清单。根密钥更换必须通过已受信系统发布更新主控内置公钥，同时规划离线升级；当前不支持无感轮换。丢失凭据不能用跳过验证临时恢复。

## 仓库配置和社区

两个源使用相同的 Git 历史，推送只允许快进 main。限制直接推送、开启 CODEOWNERS 审核及 PR 必过检查。保护 registry-publish 环境，只允许已审核 main。INDEX_SIGNING_KEY 与 REVOKE_SIGNING_KEY 分别为独立 32 字节 Ed25519 seed 的标准 Base64，公钥在 keys 下。CNB_TOKEN 仅需 Registry 写权限。工作流使用 Actions 临时 GH_TOKEN。请给机器人只开所需写权限。禁止外部 PR 读取这些 Secrets。repair 仅补镜像，security 不等待常规校验。每周二自动续签，首次接入应先配置两个签名密钥和 CNB_TOKEN，再依次运行 security、catalog，复核两个源的文件。独立仓库签发后不能让旧仓库继续签发。

在独立 Registry 打开 Discussions，并由维护者给每个插件建固定主题，将编号填入对应 YAML 的 discussion。运行 reviews 任务或 `python community.py reviews`。需 gh 登录和只读讨论权限。只处理顶层 /rate 1 至 /rate 5，第二行可填 version: 1.0.0，后面写评价。相同用户以最新一条为准，删除或隐藏后保留水位防止旧评论恢复。使用 GitHub 原帖编辑和撤回，勿发敏感信息。没有配置讨论时返回空评价，不影响安装。未提供 Giscus 页面。回复当前最多取每条前 100 条。
