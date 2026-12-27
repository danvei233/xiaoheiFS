云寻互联 · xiaoheiFS 公开演示
管理端页面及相关组件来自 https://github.com/danvei233/xiaoheiFS 的 frontend/src ，保留[上游 GPLv3 许可证](https://github.com/danvei233/xiaoheiFS/blob/55e7395e7874191cfb896f4457bc8070ec1d800a/LICENSE)。2026-12-18 修改版集成了站点路由、管理页面移动布局和本地预览适配器。已发布的第 14 版源码包按 GPLv3 提供，第三方依赖依各自许可。本分支中新授权内容的许可见 [GPL-3.0NA-1.3](./LICENSE)。
使用 Node.js 24 运行 npm ci 后可使用 npm run dev 或 npm run build。管理端入口为 /#/admin/console。原始 API 定义在 src/original/services/admin.ts，本版本的 http.js 仅处理演示会话。不能将此演示站作为真实鉴权入口。
2026-12-18 管理界面迁移至 TDesign Vue Next。重做导航、运营总览、工单时间线与移动端交互，并保留 xiaoheiFS 的业务页面、服务定义和本地演示数据。未连接生产后台。
2026-12-18 首页首屏更新为玻璃云模型。建模脚本和资源生成说明见 tools/hero.py 与 tools/hero.md。
2026-12-18 统一两端 TDesign 布局，改进插件实例管理、导航和页面模块预览，引入 Tiptap 文章编辑器与 DOMPurify。草稿和发布内容仅保存在当前标签页。
2026-12-18 首页增加分层芯片模型与实时投影地球。海陆轮廓来自 Natural Earth，经 world-atlas 2.0.2 提供，许可见 public/hero/world-atlas-LICENSE.txt。建模及复现步骤见 tools/hero.md。
2026-12-18 实例详情沿用 xiaoheiFS 的 VPS 业务结构，重做 TDesign 概览、监控、网络规则、快照和备份交互。凭据、计费和监控均为本地模拟，退款申请转演示工单，VNC 与外部面板不发起远程连接。

2026-12-28 第 15 版演示在第 14 版的基础上适配了主仓库的插件中心、系统更新、支付渠道、自动化任务和云服务器选购页面。演示的本地请求、评论和版本状态存储只供体验。旧版 GPLv3 许可正文保存在源码包的 LICENSE-GPLv3 中。插件名称、图标、截图、说明和版本信息归相应作者所有，沿用各自许可。

- 页面来源 [danvei233/xiaoheiFS](https://github.com/danvei233/xiaoheiFS/tree/175c0a8674b7f05c4c3dea4b1d984d4e6c7da91b/frontend/src)
- 插件目录 [XiaoheiCloud/xiaoheiFS-Registry](https://github.com/XiaoheiCloud/xiaoheiFS-Registry/tree/b83248a5a3e693d7393732e27808855aa8162543)
- 插件截图 [XiaoheiCloud/xiaoheiFS-Plugins](https://github.com/XiaoheiCloud/xiaoheiFS-Plugins/tree/6283ae8e068e73c387a8d26b6d17b291cb393fd2)
