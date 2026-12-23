# 小黑云财务官方插件

以下代码另按 **GPL-3.0-only** 授权，完整条款见 [LICENSE](LICENSE)。本授权覆盖本目录 15 个插件的清单与资源、`backend/plugin-demo/pluginv1`、`backend/plugin-demo/upstream`、`backend/plugin/v1`、`backend/pkg/pluginsdk`、`backend/pkg/paymentstatus`、`backend/internal/domain`、`backend/internal/app/shared` 和 `backend/internal/pkg/money` 中编译这些插件所需的项目代码。第三方依赖适用其各自许可。主程序的根许可不变。

在插件市场选择目标插件，查看支持平台、版本与配置说明，安装后到「已安装」配置并启用。由主控自动匹配系统和架构。插件以原生程序运行，请审阅来源和权限。安装免费，调用外部商户或云服务可能收费。MockPay 是模拟工具，禁止在生产环境启用。

| 插件 | 适用场景 |
| --- | --- |
| [轻舟与OpenQZ](plugins/automation/lightboat/) | 同步地区、线路和镜像，提交云主机任务并查询结果。首次使用先核对上游机器编号。 |
| [魔方云](plugins/automation/mofang_cloud/) | 对接魔方云主控，按可用区域与镜像创建、管理实例。不要使用财务用户端密钥。 |
| [魔方财务](plugins/automation/mofang_openapi/) | 按上游商品编号代理多级分类商品，处理下单、余额支付和续费。退款默认关闭。 |
| [OpenIDCS](plugins/automation/openidc_default/) | 连接 OpenIDCS 客户端，同步镜像并执行实例操作。可限制到指定宿主机。 |
| [小黑财务上游](plugins/automation/xiaohei_proxy/) | 将另一套小黑财务作为供应商，使用上游用户密钥同步商品并打开实例面板。 |
| [阿里云实人认证](plugins/kyc/aliyun_kyc/) | 在阿里云已审核场景发起认证，按交易编号获取结果。请先确认隐私告知与服务费。 |
| [芒竹云实名认证](plugins/kyc/mangzhu_realname/) | 对接芒竹云实名服务，配置应用接口后核对核验结果及计费。 |
| [腾讯云人脸核身](plugins/kyc/tencent_kyc/) | 通过腾讯云 FaceID 创建核身流程，查询用户完成状态。需开通核身服务。 |
| [支付宝开放平台](plugins/payment/alipay_open/) | 电脑网站、手机网站与扫码支付，支持商户回调和主动查单。请核对应用与收款方。 |
| [易支付](plugins/payment/ezpay/) | 接入支付宝、微信和 QQ 钱包，分别控制订单与充值渠道。按商户能力配置退款。 |
| [模拟支付](plugins/payment/mockpay/) | 仅用于隔离环境的收银台联调。模拟付款不代表真实入账，生产环境禁止启用。 |
| [微信支付V3](plugins/payment/wechatpay_v3/) | 支持 Native、JSAPI 和 H5 收款。配置商户证书、回调和订单查询。 |
| [阿里云短信](plugins/sms/alisms/) | 将验证码和业务通知发往已审核的阿里云短信模板，按实际发送计费。 |
| [短信宝](plugins/sms/duanxinbao/) | 使用短信宝账号发送模板短信。先确认密码格式和短信内容签名。 |
| [腾讯云短信](plugins/sms/tencent_sms/) | 通过腾讯云应用和签名发送短信，核对模板编号和参数顺序。 |

## 独立编译与验证

安装 Go 1.25.14、Python 3.12 和 cryptography。进入本仓库根目录，运行以下命令。编译不会运行插件，也不需要生产凭据。

```sh
go test ./plugin-demo/pluginv1/...
CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags='-s -w' -o plugin ./plugin-demo/pluginv1/payment_ezpay
```

在已发布版本的签名凭据文件就位后可执行 `python script/market/package.py dist --plugin ezpay --target linux_amd64` 复现并核对签名。构建输出不同会拒绝打包。官方发布者通过受保护环境提供 PLUGIN_SIGNING_KEY，使用 --sign 生成新凭据。不要给修改后的包套用旧版签名。Windows、Linux 支持 amd64 和 arm64，FreeBSD 支持 amd64。宿主程序与插件使用 gRPC v1，安装时将 ZIP 交给管理台，不要直接暴露插件端口。
需要完整主程序的协议回放和用户接口测试保留在原项目中，在独立仓库用 host_integration 标签隔离。

## 已发布的安装包

[GitHub Releases](https://github.com/XiaoheiCloud/xiaoheiFS-Plugins/releases) · [CNB 独立下载](https://cnb.cool/XiaoheiCloud/Plugins/-/releases) · [签名目录](https://github.com/XiaoheiCloud/xiaoheiFS-Registry) · [插件模板](https://github.com/XiaoheiCloud/xiaoheiFS-Plugin-Template) · [管理台使用教程](https://danvei233.github.io/xiaoheiFS/guide/plugins/market)

每个插件单独使用「短名-v版本」标签。请按后端系统选择文件。先核对签名目录中的 SHA256，再验证包内签名，建议直接用插件中心安装。安装包的 README、图标和 JSON 同样受签名保护。旧包保留用于恢复。最新补丁采用无渐变图标。

原生构建使用 Go 1.25.14 和 Python 3.11 以上版本，安装 cryptography。运行 `python script/market/package.py out --target linux_amd64` 从源码重新编译并复核已提交的签名凭据，不需要私钥。修改任何包文件后旧签名会失效。自行修改请注册自己的发布者和密钥。

独立 GitHub 仓库启用 plugin-release 受保护环境、限制标签创建、配置 PLUGIN_SIGNING_KEY 与 CNB_TOKEN，并先将对应 commit 同步到 CNB main。工作流从受保护标签构建五份单平台文件，签名后生成审核提案。GitHub 副本通过匿名校验后再发 CNB。历史版本沿用原始标签、提交和安装包签名。发布任务只允许在本组织的官方仓库执行。

### 两个发布源

提交插件版本时，将审核通过的源码提交同步到 GitHub 和 CNB，再从该提交创建标签。例如易支付的标签格式为 `ezpay-v1.1.1`，已发布标签不可复用。每次只打包该插件的五种系统架构。自动生成的候选 YAML 指向 CNB 和 GitHub，同一架构的两个文件具有相同的摘要和作者签名。两边都验证完毕再向[目录仓库](https://github.com/XiaoheiCloud/xiaoheiFS-Registry)提交 PR。更新时保留原版本条目。

历史镜像工作流只处理迁仓时已核实的 30 个插件标签，按原始提交、文件名、长度和 SHA256 从 CNB 逐个核对。已公开的文件只检查，不覆盖。中断时可通过 Actions 中的 Verify and mirror original signed releases 手动重跑。迁仓无需重签旧包，也无需把作者密钥交给历史镜像任务。
