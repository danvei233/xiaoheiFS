# 云寻互联 · xiaoheiFS 界面演示

[![GPL-3.0NA-1.3](https://img.shields.io/badge/license-GPL--3.0NA--1.3-blue)](./LICENSE)

**许可说明**　本项目对有权授权的内容采用 [GPL-3.0NA-1.3](./LICENSE)（`LicenseRef-GPL-3.0NA-1.3`）。这是自定义的源码可用许可证，限制使用 Anthropic / Claude 系统访问或处理受许可内容。此前已授予的许可继续有效，第三方内容遵循各自的许可。

许可模板来自 Qxw 的 [all_license_na](https://github.com/48ytw4q7zg-sudo/all_license_na/blob/30790bd005e3cbc41d9ebf7f11a23c4282fc4d16/GPL-3.0na.md)，其附加条款源自 [MITNC-1.0](https://github.com/the-shop/mitnc)（© 2026 The Shop）。

[打开演示](https://danvei233.github.io/xiaoheiFS/) · [弹性计算](https://danvei233.github.io/xiaoheiFS/#/?scene=chip) · [多地域云部署](https://danvei233.github.io/xiaoheiFS/#/?scene=earth) · [用户控制台](https://danvei233.github.io/xiaoheiFS/#/console) · [实例控制台](https://danvei233.github.io/xiaoheiFS/#/console/vps/10021) · [管理后台](https://danvei233.github.io/xiaoheiFS/#/admin/console)

本分支托管第 15 版网页演示和 `/guide/` 文档。演示只使用当前标签页的模拟数据，刷新后仍可继续体验。请勿填入真实密码、支付信息或密钥。

### 体验新版功能

- [插件市场](https://danvei233.github.io/xiaoheiFS/#/admin/settings/plugins)收录 15 个官方插件的 45 条版本记录。插件介绍、图标和版本说明来自官方仓库，评分、评论、安装状态及延迟为示例数据。
- 打开[支付宝开放平台的版本管理](https://danvei233.github.io/xiaoheiFS/#/admin/settings/plugins?plugin=xiaohei.alipay_open&panel=versions)，从 v1.1.1 切换到 v1.1.2，确认模拟操作后可查看任务、回滚到本地备份或锁定版本。
- 通过[系统更新](https://danvei233.github.io/xiaoheiFS/#/admin/settings/update)体验从 v0.4.2-alpha2 到 v1.0.0 的升级和回滚。演示不会下载安装包、执行签名验证、重启服务或发布 GitHub 评论。
- [支付渠道](https://danvei233.github.io/xiaoheiFS/#/admin/settings/payments)和[自动化任务](https://danvei233.github.io/xiaoheiFS/#/admin/automation-tasks)支持本地操作。[云服务器选购](https://danvei233.github.io/xiaoheiFS/#/console/buy?plan=performance&count=2&months=3)可以用 `CLOUD90` 体验九折下单。

### 复现构建

下载并解压[演示源码及建模脚本](https://github.com/danvei233/xiaoheiFS/raw/gh-pages/xiaoheiFS-preview.tar.gz)，使用 Node.js 24 执行 `npm ci`、`npm test` 和 `npm run build`。将 `dist/` 的内容发布到 Pages 根目录，保留文档、源码包、许可和声明。压缩包已包含插件目录快照和图片，重新生成时可执行 `python tools/snapshot.py <Registry 仓库目录> <Plugins 仓库目录>`。

来源及版本见 [NOTICE.md](./NOTICE.md)。此前的[第 14 版源码](https://github.com/danvei233/xiaoheiFS/blob/a371ea49eb0ffff21aa4d3a12deee986dba71fda/xiaoheiFS-preview.tar.gz) 仍依原 GPLv3 许可提供。
