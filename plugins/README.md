# 小黑云财务官方插件

以下代码另按 **GPL-3.0-only** 授权，完整条款见 [LICENSE](LICENSE)。本授权覆盖本目录 15 个插件的清单与资源、`backend/plugin-demo/pluginv1`、`backend/plugin-demo/upstream`、`backend/plugin/v1`、`backend/pkg/pluginsdk`、`backend/pkg/paymentstatus`、`backend/internal/domain`、`backend/internal/app/shared` 和 `backend/internal/pkg/money` 中编译这些插件所需的项目代码。第三方依赖适用其各自许可。主程序的根许可不变。

在插件市场选择目标插件，查看支持平台、版本与配置说明，安装后到「已安装」配置并启用。由主控自动匹配系统和架构。插件以原生程序运行，请审阅来源和权限。安装免费，调用外部商户或云服务可能收费。MockPay 是模拟工具，禁止在生产环境启用。

| 插件 | 适用场景 |
| --- | --- |
| [轻舟与OpenQZ](automation/lightboat/) | 同步地区、线路和镜像，提交云主机任务并查询结果。首次使用先核对上游机器编号。 |
| [魔方云](automation/mofang_cloud/) | 对接魔方云主控，按可用区域与镜像创建、管理实例。不要使用财务用户端密钥。 |
| [魔方财务](automation/mofang_openapi/) | 按上游商品编号代理多级分类商品，处理下单、余额支付和续费。退款默认关闭。 |
| [OpenIDCS](automation/openidc_default/) | 连接 OpenIDCS 客户端，同步镜像并执行实例操作。可限制到指定宿主机。 |
| [小黑财务上游](automation/xiaohei_proxy/) | 将另一套小黑财务作为供应商，使用上游用户密钥同步商品并打开实例面板。 |
| [阿里云实人认证](kyc/aliyun_kyc/) | 在阿里云已审核场景发起认证，按交易编号获取结果。请先确认隐私告知与服务费。 |
| [芒竹云实名认证](kyc/mangzhu_realname/) | 对接芒竹云实名服务，配置应用接口后核对核验结果及计费。 |
| [腾讯云人脸核身](kyc/tencent_kyc/) | 通过腾讯云 FaceID 创建核身流程，查询用户完成状态。需开通核身服务。 |
| [支付宝开放平台](payment/alipay_open/) | 电脑网站、手机网站与扫码支付，支持商户回调和主动查单。请核对应用与收款方。 |
| [易支付](payment/ezpay/) | 接入支付宝、微信和 QQ 钱包，分别控制订单与充值渠道。按商户能力配置退款。 |
| [模拟支付](payment/mockpay/) | 仅用于隔离环境的收银台联调。模拟付款不代表真实入账，生产环境禁止启用。 |
| [微信支付V3](payment/wechatpay_v3/) | 支持 Native、JSAPI 和 H5 收款。配置商户证书、回调和订单查询。 |
| [阿里云短信](sms/alisms/) | 将验证码和业务通知发往已审核的阿里云短信模板，按实际发送计费。 |
| [短信宝](sms/duanxinbao/) | 使用短信宝账号发送模板短信。先确认密码格式和短信内容签名。 |
| [腾讯云短信](sms/tencent_sms/) | 通过腾讯云应用和签名发送短信，核对模板编号和参数顺序。 |
