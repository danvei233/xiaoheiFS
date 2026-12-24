<h1 align="center">小黑云财务 · xiaoheiFS</h1>

<p align="center">自托管的云服务器销售与管理系统。接入上游资源，设置套餐和售价，让用户自助下单、付款、开通和续费。</p>

<p align="center">
  <strong><a href="https://danvei233.github.io/xiaoheiFS/guide/">中文文档</a>　·　<a href="https://danvei233.github.io/xiaoheiFS/">在线演示</a>　·　<a href="https://github.com/danvei233/xiaoheiFS/releases">下载发行版</a>　·　<a href="https://danvei233.github.io/xiaoheiFS/guide/start/first.html">开通第一台云服务器</a></strong>
</p>

<p align="center">
  <a href="https://github.com/danvei233/xiaoheiFS/releases"><img alt="GitHub 发行版（含预发布）" src="https://img.shields.io/github/v/release/danvei233/xiaoheiFS?include_prereleases&amp;style=flat-square&amp;color=0052d9"></a>
  <a href="https://github.com/danvei233/xiaoheiFS/issues"><img alt="GitHub Issues" src="https://img.shields.io/github/issues/danvei233/xiaoheiFS?style=flat-square"></a>
  <a href="./LICENSE"><img alt="GPL-3.0NA-1.3" src="https://img.shields.io/badge/license-GPL--3.0NA--1.3-0052d9?style=flat-square"></a>
</p>

## 在线体验

| [用户控制台 ↗](https://danvei233.github.io/xiaoheiFS/#/console) | [管理后台 ↗](https://danvei233.github.io/xiaoheiFS/#/admin/console) |
| :---: | :---: |
| [![用户控制台总览](https://danvei233.github.io/xiaoheiFS/guide/images/dashboard.webp)](https://danvei233.github.io/xiaoheiFS/#/console) | [![管理后台运营总览](https://danvei233.github.io/xiaoheiFS/guide/images/admin-console.webp)](https://danvei233.github.io/xiaoheiFS/#/admin/console) |
| 查看云服务器、订单、余额和工单 | 查看收入、待审核订单和到期实例 |

想看一台机器怎么管？直接打开 [实例详情](https://danvei233.github.io/xiaoheiFS/#/console/vps/10021)。也可以从 [官网首页](https://danvei233.github.io/xiaoheiFS/) 浏览商品。

演示站使用浏览器标签页内的模拟数据，不会真实扣款或开通机器。请勿输入真实密码、支付信息或密钥。

## 从安装到第一笔订单

1. **安装主控**　从 [Releases](https://github.com/danvei233/xiaoheiFS/releases) 下载与系统和 CPU 架构匹配的主程序包。按 [Linux / Windows 安装教程](https://danvei233.github.io/xiaoheiFS/guide/start/install.html) 校验、解压并启动，打开本机的 `http://127.0.0.1:8080/install`。完成数据库和管理员初始化，保存后台地址。
2. **接入资源**　在 [插件中心](https://danvei233.github.io/xiaoheiFS/guide/plugins/market.html) 启用对应插件。打开 [售卖目录](https://danvei233.github.io/xiaoheiFS/guide/admin/catalog.html)，配置商品类型、地区、线路、镜像和套餐，核对月价后再上架。
3. **收款与交付**　配置 [支付渠道](https://danvei233.github.io/xiaoheiFS/guide/plugins/payment.html)，用普通用户账号下单。回到后台 [核对到账并审核](https://danvei233.github.io/xiaoheiFS/guide/admin/orders.html)，最后到用户控制台确认实例状态和连接信息。

> **首次试用**　建议先在隔离环境验证。真实开通需要有效的上游账号、可用资源和开通权限，可能扣除上游余额。演示和手册可能比你下载的版本更新，请以对应版本的发布说明为准。

## 选哪个插件？

| 手里的资源或账号 | 对接指南 | 主要用途 |
| --- | --- | --- |
| 轻舟、OpenQZ 或 OpenIDCS | [主控对接](https://danvei233.github.io/xiaoheiFS/guide/plugins/lightboat.html) | 同步线路与镜像，开通和管理实例 |
| 另一套小黑云财务的用户 API 密钥 | [小黑对接小黑](https://danvei233.github.io/xiaoheiFS/guide/plugins/proxy.html) | 代理上游套餐、采购和管理机器 |
| 魔方财务用户账号和商品 PID | [魔方财务](https://danvei233.github.io/xiaoheiFS/guide/plugins/mofang.html) | 匹配多级分类、商品选项和价格，使用上游余额采购 |
| 魔方云主控账号 | [魔方云](https://danvei233.github.io/xiaoheiFS/guide/plugins/cloud.html) | 直接分配云主机，在本地设置零售价 |
| 支付宝、微信支付或易支付商户 | [支付配置](https://danvei233.github.io/xiaoheiFS/guide/plugins/payment.html) | 订单付款、钱包充值与支付回调 |
| 短信或实名服务账号 | [短信与实名认证](https://danvei233.github.io/xiaoheiFS/guide/plugins/identity.html) | 发送验证码、提交和查询认证 |

**魔方财务退款默认关闭。** 上游取消产品可能直接释放机器，采购款未必退回。开启前请阅读 [退款风险说明](https://danvei233.github.io/xiaoheiFS/guide/plugins/mofang.html)，分别核实上游退款和本地钱包入账。

## 常用入口

| 想做什么 | 直接打开 |
| --- | --- |
| 管理站点 | [站点与登录安全](https://danvei233.github.io/xiaoheiFS/guide/admin/site.html) · [用户组与优惠码](https://danvei233.github.io/xiaoheiFS/guide/admin/users.html) · [邮件与消息](https://danvei233.github.io/xiaoheiFS/guide/admin/notify.html) |
| 管理机器 | [续费、到期与回收](https://danvei233.github.io/xiaoheiFS/guide/admin/vps.html) · [探针与日志](https://danvei233.github.io/xiaoheiFS/guide/admin/ops.html) · [用户操作手册](https://danvei233.github.io/xiaoheiFS/guide/user/vps.html) |
| 用手机访问 | [用户端下载](https://github.com/XiaoheiCloud/xiaoheiFS-User-App/releases) · [管理端下载](https://github.com/XiaoheiCloud/xiaoheiFS-Admin-App/releases) · [手机端使用说明](https://danvei233.github.io/xiaoheiFS/guide/user/mobile.html) |
| 部署与维护 | [Docker](./docker/README.md) · [部署与备份](https://danvei233.github.io/xiaoheiFS/guide/start/deploy.html) · [签名、更新与回滚](https://danvei233.github.io/xiaoheiFS/guide/admin/update.html) · [常见问题](https://danvei233.github.io/xiaoheiFS/guide/start/faq.html) |
| 开发插件 | [官方插件源码](https://github.com/XiaoheiCloud/xiaoheiFS-Plugins) · [插件模板](https://github.com/XiaoheiCloud/xiaoheiFS-Plugin-Template) · [开发教程](https://danvei233.github.io/xiaoheiFS/guide/dev/plugin.html) · [市场收录](https://github.com/XiaoheiCloud/xiaoheiFS-Registry) |
| 集成与反馈 | [开放 API](https://danvei233.github.io/xiaoheiFS/guide/dev/api.html) · [贡献指南](./CONTRIBUTING.md) · [提交问题](https://github.com/danvei233/xiaoheiFS/issues) |

## 本地开发

后端使用 Go、Gin 和 GORM，支持 MySQL、PostgreSQL 和 SQLite。Web 端使用 Vue 3 和 Vite，移动端使用 Flutter。插件通过 gRPC 与主控通信。

准备 Go 1.25、Node.js 22 和 npm。在仓库根目录打开两个终端，分别启动后端和前端。

```bash
# 终端 1
cd backend
go run ./cmd/server
```

```bash
# 终端 2
cd frontend
npm ci
npm run dev
```

打开 `http://localhost:5173`。开发服务器会把 API 请求转到本机 8080 端口。只开发主控和网页时无需构建手机 App。

<details>
<summary>项目目录与构建说明</summary>

- [backend](./backend/README.md) 包含 API、订单和实例管理逻辑。[frontend](./frontend/README.md) 包含官网、用户控制台与管理后台。
- [pingbot](./docs/probe-deploy.md) 是独立探针，负责上报节点状态。
- [App 部署教程](./docs/app-deploy.md) 说明如何构建移动端。使用子模块的版本先在仓库根目录运行 `git submodule update --init --recursive -- app`。
- [发布工作流](./.github/workflows/release-build.yml) 负责主程序打包。使用签名构建的版本请参阅 [维护者发布流程](https://danvei233.github.io/xiaoheiFS/guide/admin/update.html)，私钥须保存在仓库外。

</details>

## 许可

**许可说明**　本项目对有权授权的内容采用 [GPL-3.0NA-1.3](./LICENSE)（`LicenseRef-GPL-3.0NA-1.3`）。这是自定义的源码可用许可证，限制使用 Anthropic / Claude 系统访问或处理受许可内容。此前已授予的许可继续有效，第三方内容遵循各自的许可。

许可模板来自 Qxw 的 [all_license_na](https://github.com/48ytw4q7zg-sudo/all_license_na/blob/30790bd005e3cbc41d9ebf7f11a23c4282fc4d16/GPL-3.0na.md)，其附加条款源自 [MITNC-1.0](https://github.com/the-shop/mitnc)（© 2026 The Shop）。

## 特别鸣谢

- duncai：支付实名接口与关键设计灵感
- kaqi：安全测试与漏洞修复建议
- kingbatsoft：安全测试与漏洞反馈
- luochen：测试与设计建议
- xiaohei：测试与设计建议，项目命名灵感来源
- Caius：实名、财务统计与审计能力设计灵感
- Pika：OpenIDC 系统开发与自动化插件接入支持
- xmccln：App 亮色模式设计灵感
- danvei233：项目维护者

排名不分先后。
