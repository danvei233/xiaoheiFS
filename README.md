# xiaoheiFS（小黑云财务）

> 一个面向云服务业务的自托管财务与运营系统，包含用户端、管理端、插件扩展和探针能力。

![status](https://img.shields.io/badge/status-alpha-orange)
![go](https://img.shields.io/badge/go-1.25.0-00ADD8?logo=go)
![vue](https://img.shields.io/badge/vue-3.x-42b883?logo=vue.js)
[![GPL-3.0NA-1.3](https://img.shields.io/badge/license-GPL--3.0NA--1.3-blue)](./LICENSE)

**许可说明**　本项目对有权授权的内容采用 [GPL-3.0NA-1.3](./LICENSE)（`LicenseRef-GPL-3.0NA-1.3`）。这是自定义的源码可用许可证，限制使用 Anthropic / Claude 系统访问或处理受许可内容。此前已授予的许可继续有效，第三方内容遵循各自的许可。

许可模板来自 Qxw 的 [all_license_na](https://github.com/48ytw4q7zg-sudo/all_license_na/blob/30790bd005e3cbc41d9ebf7f11a23c4282fc4d16/GPL-3.0na.md)，其附加条款源自 [MITNC-1.0](https://github.com/the-shop/mitnc)（© 2026 The Shop）。

[中文使用手册](https://danvei233.github.io/xiaoheiFS/guide/) · [开通第一台云服务器](https://danvei233.github.io/xiaoheiFS/guide/start/first.html) · [支付插件配置](https://danvei233.github.io/xiaoheiFS/guide/plugins/payment.html) · [插件开发](https://danvei233.github.io/xiaoheiFS/guide/dev/plugin.html)

## 为什么是 xiaoheiFS

- 一体化：用户下单、订单管理、VPS 生命周期、审计运维在同一套系统内完成
- 可扩展：支付、短信、实名、自动化等能力通过插件接入
- 可落地：提供 Web 前后端、Flutter 客户端、独立探针与 CI 构建流程

## 当前状态

- 阶段：`Alpha`
- 现状：核心链路（注册/登录、商品、下单、后台管理）可跑通
- 建议：适合测试、灰度与低风险试运行环境

## 功能概览

### 用户端

- 注册、登录、找回密码
- 商品浏览、购物车、下单、订单查看
- VPS 管理页（按后端能力启用）
- 钱包、工单、通知相关页面

### 管理端

- 用户与订单管理
- 商品类型、套餐、计费周期配置
- 系统参数、模板、审计日志与运维页面
- 插件管理与自动化对接

### 插件与探针

- 后端插件目录：`backend/plugins`
- 可通过后台启用、禁用和配置插件
- 探针项目：`pingbot`（独立 Go 服务）

## 技术栈

- 后端：Go 1.25.0 + Gin + GORM + validator
- Web：Vue 3 + Vite（`frontend` 使用 Pinia + Ant Design Vue，`adminweb` 使用 Element Plus）
- 客户端：Flutter（管理员端/用户端）
- 数据库：MySQL / PostgreSQL / SQLite（通过 GORM）
- 插件机制：go-plugin + gRPC + protobuf

## 仓库结构

- `.github/workflows/`：发布与构建流水线
- `backend/`：后端主服务（API、业务、插件管理、内置插件）
- `frontend/`：默认 Web 前端（用户端 + 现有后台页），当前构建脚本与发布流水线默认使用它
- `adminweb/`：独立管理端 Web 工程（Vue 3 + Vite + Element Plus）
- `app/` 通过 Git 子模块固定两个客户端版本。需要构建 App 时运行 `git submodule update --init --recursive -- app`，主系统构建无需拉取客户端。
- `pingbot/`：探针服务
- `docs/`：部署与能力文档
- `docker/`：镜像与 Compose 部署配置
- `script/`：构建脚本

## 快速开始（本地开发）

### 前置环境

- Go `1.25.0`
- Node.js `18+`（建议 20+）
- npm
- MySQL（推荐）或 SQLite（开发可用）

### 1) 启动后端

```bash
cd backend
go run ./cmd/server
```

说明：后端支持 `app.config.yaml` / `app.config.yml` / `app.config.json` 配置加载（详见 `backend/README.md`）。

### 2) 启动默认 Web 前端（frontend）

```bash
cd frontend
npm i
npm run dev
```

默认开发代理：

- `/api` -> `http://localhost:8080`
- `/admin/api` -> `http://localhost:8080`
- `/sdk` -> `http://localhost:8080`

说明：`script/build-linux.sh`、`script/build-win.bat` 和 `.github/workflows/release-build.yml` 当前默认构建的是 `frontend/` 静态资源。

### 3) 启动独立管理端（adminweb，可选）

```bash
cd adminweb
pnpm install
pnpm dev
```

说明：`adminweb` 是单独的 Vite 工程，默认也会代理 `/api` 和 `/admin/api` 到后端；生产构建默认输出到仓库根目录下的 `static-admin/`。

### 4) 完成初始化安装

1. 访问 `http://localhost:8080/` 进入安装页
2. 填写数据库连接并初始化管理员账号
3. 访问 `http://localhost:8080/admin/login` 登录后台

## 构建与发布

### 本地签名构建

准备 Go 1.25、Node.js 22、Python 3.9 以上版本，以及与 `script/release/publisher.pub` 配对的签名私钥。将私钥文件路径放在 `UPDATE_SIGNING_KEY_FILE` 环境变量中，或使用受保护的 `backend/xh-signing-seed`。正式版本和 Beta 均需指定标签，下例仅演示格式。

```bash
./script/build-linux.sh v1.5.0
```

```bat
script\build-win.bat v1.6.0-beta.1
```

脚本构建主程序、内置网页和插件，核对平台、架构、版本与公钥后签名，验签通过才输出到 `dist/<标签>/<系统>_<架构>/`。请同时分发 ZIP、同名 `.sha256` 与 `.sig`，不要改文件名。详见[系统更新手册](guide/admin/update.md)。日常调试可继续使用 `go run ./cmd/server`。

### Docker 快速启动（后端）

```bash
# 构建后端镜像（含前端静态资源）
./docker/build/build-docker-image.sh

# 使用 MySQL 启动（默认）⭐⭐⭐⭐⭐
docker compose -f docker/docker-compose/docker-compose.mysql.yaml up -d --build

# 使用 PostgreSQL 启动 ⭐⭐⭐
docker compose -f docker/docker-compose/docker-compose.postgres.yaml up -d --build

# 使用 SQLite 启动（仅开发/测试）⭐
docker compose -f docker/docker-compose/docker-compose.sqlite.yaml up -d --build

# 查看服务日志
docker compose -f docker/docker-compose/docker-compose.mysql.yaml logs -f xiaoheifs
```

说明：SQLite 不建议用于生产环境。

更多说明见：`docker/README.md`

### CI 工作流

- `release-build.yml`：主系统构建与发布
- `release-pingbot-probe.yml`：探针发布
- [管理端](https://github.com/XiaoheiCloud/xiaoheiFS-Admin-App) 和 [用户端](https://github.com/XiaoheiCloud/xiaoheiFS-User-App) 在各自仓库构建与发布。参见 [App 部署教程](docs/app-deploy.md)。

## 子项目入口

- 后端说明：`backend/README.md`
- 前端说明：`frontend/README.md`
- 独立管理端说明：`adminweb/README.md`
- 探针部署：`docs/probe-deploy.md`
- App 部署：`docs/app-deploy.md`
- [魔方财务代理指南 · 多级商品、参数、余额支付、面板与退款风险](backend/plugins/automation/mofang_openapi/README.md)
- 自动化插件开发：`docs/automation-plugin-development.md`

## 已知限制

- 仍有部分边界场景的异常处理和审计闭环待完善
- 处于 Alpha 阶段，不建议直接承载高风险生产流量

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
