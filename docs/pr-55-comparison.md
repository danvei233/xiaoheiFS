# PR 文档：全站主题重构与 OpenIDC 能力扩展（对比 danvei233/xiaoheiFS#55）

> 用途：本文既是**对比说明**，也可直接作为向 `danvei233/xiaoheiFS` 提交 PR 时的描述正文，用于替代 #55 目前只有一行「还是草稿，不要合并」的说明。

## 1. 对比结论

| 项目 | 本地仓库 `OpenIDCSTeam/XiaoheiFS` | PR #55 `QuickIDC/XiaoheiFS → danvei233/xiaoheiFS` |
|---|---|---|
| 分支 | `main` | head `main` / base `main` |
| HEAD SHA | `a7606c79f33ff96cf6b70983c32b15c67619f961` | `a7606c79f33ff96cf6b70983c32b15c67619f961` |
| Base SHA | `3d1a739c1fa671b4711f79d6a40b178a852c3a68`（在仓库历史中） | `3d1a739c1fa671b4711f79d6a40b178a852c3a68` |
| 提交范围 | base 之后 32 个提交 | 32 个提交 |
| 代码差异 | 工作区干净，HEAD 与 PR head **为同一 commit** | — |

**结论：本地项目就是 PR #55 的源分支本身，两者代码零差异。** 相对 base `3d1a739` 的完整变更为：

- 130 个文件变动，19,323 行新增、2,877 行删除
- PR #55 当前状态：`open`（草稿，作者标注「还是草稿，不要合并」），无 review 评论，创建于 2026-11-23

因此本文不描述「两个不同实现的优劣」，而是把 #55 已有改动整理成一份可评审、可复用的 PR 文档。

## 2. 变更规模

| 目录 | 文件数 | 新增 | 删除 | 主要内容 |
|---|---:|---:|---:|---|
| `backend/` | 42 | 9,578 | 656 | OpenIDC 能力扩展、功能开关、配置修复、开通重试、proto |
| `frontend/` | 61 | 7,199 | 1,932 | 主题系统、多语言、实例详情、财务页 |
| `adminweb/` | 22 | 2,534 | 262 | 管理端主题、侧栏/顶栏、语言注册表 |
| `app/` | 2 | 4 | 3 | 客户端文案同步 |
| `.run/` | 2 | 0 | 24 | 移除失效 IDE 运行配置 |
| `.gitignore` | 1 | 8 | 0 | 忽略本地运行产物与 IDE 数据 |

新增的关键文件包括 `frontend/src/theme.ts`、`frontend/src/theme.css`、`frontend/src/components/AppearanceSettings.vue`、`frontend/src/locales/dict/*`、`adminweb/src/config/appearance.ts`、`adminweb/src/locales/registry.ts`、`backend/internal/adapter/http/plan_group_features.go`、`backend/internal/adapter/http/handlers_site_vps_infra.go` 等。

## 3. 主要变更

### 3.1 全站主题系统（frontend + adminweb）

- 新增 6 套主题预设：`minimal`（简约纯白）、`executive`（沉稳大气，默认）、`tech`（科技简约）、`gold`（黑金质感）、`cute`（可爱清爽）、`glass`（透明炫酷）。预设区分的不仅是色相，还包括形状、描边、层级、间距与材质等「组件语言」。
- `theme.ts` / `theme.css` 统一输出 `--theme-*` CSS 变量，外观面板提供主题、明暗、透明、圆角、字体开关；前后台共用同一套变量。
- 多语言：语言面板收窄至 356px、主题面板 460px 两列三行；只保留 12 个具体语言，删除「跟随浏览器」项；网格强制 LTR，阿拉伯语保持左对齐；新增 `locales/dict/*` 与 `registry.ts` 统一文案。
- 导航：顶栏改为 fixed 通栏（z-index 110），品牌移入顶栏；侧栏位于顶栏之下；侧栏底色由主题调色板推导；折叠宽度 48→52px、展开宽度 208→188px，折叠状态写入 `localStorage`；折叠图标下显示两字简称，按语义映射（如「云服务器/VPS 管理 → 实例」）。
- 深色顶栏控件改为半透明白底白字；管理员顶栏删除重复的 Admin 标签与无响应的消息铃铛。
- 财务页重做：余额渐变主卡、分段指标卡、交易类型/状态筛选、空状态插画；`ProTable` 增加 `plain` 模式，嵌入页面卡片时不再套第二层边框。

### 3.2 OpenIDC 能力扩展（backend + frontend + plugin）

- 防火墙改接 `/api/client/firewall/*`：透传方向、动作、协议、来源、目的、端口、备注，新增总开关与默认策略接口，不再复用端口映射。
- 快照改接 `/api/client/snapshot/*`：支持自定义名称与说明、当前快照标识，与备份彻底解耦。
- 新增 7 类能力：网卡、数据盘、光盘、反向代理、启动顺序、PCI 直通、USB 直通。全链路打通：`automation.proto` → 插件 HTTP 客户端 → gRPC 服务端 → 宿主客户端 → service 与 HTTP handler。
- 实例详情页页签增至 11 个（概览/实时监控/防火墙/端口映射/快照/备份/网卡/数据盘/光盘/反向代理/启动顺序）。收紧 `tab-bar-gutter=6`、页签 padding 12px 10px、字号 13.5px、导航左右 padding 12px，使 11 个页签在约 1175px 导航宽度内完整显示；移除误导性的「部分功能已自动隐藏」提示。
- `manifest.json` 与插件 `GetManifest` 的 `plugin_id/name/version` 对齐到 `0.2.0`，修复 `manifest mismatch: version` 导致插件无法拉起的问题，并重建 4 个平台二进制。
- proto 重新生成后，把无关生成文件头部注释统一还原为 `protoc v6.33.0`，保持 core/kyc/payment/sms/types 等协议零改动。
- `ListBackups` 状态由硬编码 `1`（创建中）改为 `2`（创建成功），前端提示改为「任务已提交，完成后点击刷新即可看到」。

### 3.3 线路级功能开关：两态升级为三态

- 存储从 `map[string]bool` 迁移为 `map[string]string`：`off`（关闭，能力移除且不渲染 tab）、`read`（只读，tab 可见但隐藏写入口、写接口 403）、`write`（完全可用）。历史布尔值兼容解析（`true→write`、`false→off`），无需数据迁移。
- 内置默认策略：PCI/USB 默认 `off`；网卡/数据盘/光盘/快照默认 `read`；防火墙/端口映射/备份/反向代理/启动顺序默认 `write`。`applyPlanGroupFeatureFlags` 无条件调用，默认策略只降级插件已声明的能力，显式配置可强制开启。
- 能力 DTO 新增 `readonly_features`；新增 `denyIfFeatureReadonly` / `loadVPSForFeatureWrite` 覆盖全部写操作；管理端线路抽屉改为四态选择并标注默认策略。
- 新增 `automation_feature_mode_test.go` 覆盖模式解析与权限行为。

### 3.4 稳定性与缺陷修复

- **配置密钥写回**：`config.Load()` 把解析到的 `configPath` 传给回写逻辑，`jwt_secret` 与 `plugin_master_key` 合并写回实际加载的配置文件；修复工作目录与配置目录不一致时每次重启生成新密钥、导致 JWT 全部验签失败的问题；写入失败改为打印日志。新增回归测试并用真实二进制连续启动两次验证。
- **开通流程**：RPC 超时/查询失败不再直接判失败，交给 provision worker 继续轮询；`CreateHost` 超时按主机名回查并复用已有主机；重试时刷新 job 创建时间恢复 watchdog 时间窗；端口映射与首次开机移到后台，不再阻塞 `GetInstance`；实例解析缓存重建脱离主控 RPC 取消；监控请求补 `limit`，无采样时返回 `monitor_available=false` 并展示占位。新增 `provision_transient_test.go`、`retry_provision_test.go` 等。
- **插件与客户机**：RPC 连接失效时自动重启插件实例并重试；写操作补 CSRF Token 修复开通 403；开通时下发 `image_id` 并按显示名解析镜像文件；按操作系统自动映射 22/3389/5900 端口；自动开机延后到实例就绪；偶发 `context canceled` 自动重试；回查上游创建任务并在失败时上报 `state=11`。
- **工程清理**：frontend dev server 端口 5173→5178；移除失效 `.run` 配置；忽略本地运行产物。

## 4. 提交清单（32 个）

| 日期 | 提交 | 说明 |
|---|---|---|
| 11-06 | `54dc0c4` | chore(ide): 移除失效的 .run 运行配置 |
| 11-06 | `930f09a` | fix(openidc): 写操作补 CSRF Token，修复开通 403 |
| 11-06 | `19192b5` | fix(openidc): 回查上游创建任务，失败上报 state=11 |
| 11-06 | `ff4b07a` | fix(openidc): 下发 image_id，按显示名解析镜像文件名 |
| 11-06 | `1c00641` | chore(frontend): dev server 5173→5178 |
| 11-06 | `a461cff` | fix(openidc): 自动开机延后到实例就绪 |
| 11-06 | `60a6b3c` | fix(openidc): 创建失败偶发错误自动重试 |
| 11-06 | `2594298` | fix(openidc): 按操作系统映射 22/3389/5900 |
| 11-06 | `8cc202f` | feat(plugins): RPC 连接失效自动重启插件并重试 |
| 11-10 | `2dadede` | feat(openidc): 防火墙/快照对接真实实现，新增 7 类能力 |
| 11-12 | `70df90a` | fix(openidc): manifest 版本对齐 0.2.0 |
| 11-12 | `d5859e3` | fix(auth): jwt_secret 写回实际加载的配置文件 |
| 11-12 | `aaa36dc` | feat(openidc): 功能开关支持只读态，默认策略落地 |
| 11-12 | `ab4da65` | style(console): 11 个页签一屏完整展示 |
| 11-12 | `b758240` | chore(proto): 还原无关生成文件 |
| 11-12 | `a2a2022` | feat(console): 移除「部分功能已自动隐藏」提示 |
| 11-12 | `cd55dae` | fix(openidc): 备份列表状态改为创建成功 |
| 11-19 | `089ce64` | feat(theme): 统一前后台主题、语言与暗色顶栏 |
| 11-19 | `c949b79` | feat(console): 侧栏配色跟随主题、折叠记忆、待购清单 |
| 11-19 | `b9993dd` | fix(console): 侧栏品牌标题收窄后单行省略 |
| 11-19 | `75dff84` | fix(console): 折叠简称不被菜单尺寸规则挤成竖排 |
| 11-19 | `8619897` | feat(admin): 折叠侧栏与前台一致 |
| 11-19 | `45b8c45` | fix(appearance): 删除「跟随浏览器」，阿拉伯语左对齐 |
| 11-19 | `06daff2` | feat(console): 顶栏通栏，侧栏落在顶栏之下 |
| 11-19 | `687cf90` | feat(theme): 管理员顶栏清理与主题化控件材质 |
| 11-19 | `d05ab37` | feat(nav): 总览统一更名为系统总览 |
| 11-19 | `fde64ff` | feat(nav): 后台侧栏折叠显示语义简称 |
| 11-19 | `e874d34` | feat(console): 重新设计财务页 |
| 11-19 | `3111c21` | chore(frontend): 认证页与控制台多语言文案改造 |
| 11-19 | `2388590` | fix(openidc): 开通超时转异步轮询，修复端口映射与监控 |
| 11-20 | `e9a9156` | chore(gitignore): 忽略本地运行产物与 IDE 数据 |
| 11-23 | `a7606c7` | fix(frontend): ProTable 支持 plain 模式 |

## 5. 验证建议

自动化（建议在 `backend/` 与 `frontend/` 分别执行）：

```bash
cd backend && go test ./...
cd frontend && npm test && npm run lint
```

本次新增/修改的测试集中在 `config_test.go`、`automation_feature_mode_test.go`、`client_errors_test.go`、`sqlite_repo_automation_test.go`、`service_test.go`、`service_more_test.go`、`provision_transient_test.go`、`retry_provision_test.go`、`regression_lifecycle_test.go`、`regression_resize_test.go`。

人工回归重点：

1. 6 套主题 × 明暗 × 透明/圆角切换，前后台页面一致性；折叠侧栏刷新后状态保持。
2. 实例详情 11 个页签在常见分辨率下一屏显示；窄屏由 antd 折叠兜底。
3. 线路功能开关 `off` / `read` / `write` 三态：tab 渲染、写入口隐藏、后端 403 是否符合预期；历史布尔配置兼容。
4. 防火墙、快照、网卡、数据盘、光盘、反代、启动顺序、PCI/USB 的增删改查；备份列表状态与异步创建提示。
5. 插件以 `0.2.0` 正常拉起；4 个平台二进制版本一致。
6. 从非配置目录启动二进制两次，`jwt_secret` / `plugin_master_key` 写回同一文件且不重复登录。
7. 开通超时、重试、监控无采样、端口映射与首次开机后台化等路径。

> 上述命令与场景为评审清单；写本文时尚未在本机执行完整测试，不声明其已通过。

## 6. 风险与合并建议

- PR #55 作者明确标注「还是草稿，不要合并」，合并前需与作者确认状态。
- 单 PR 含 32 个提交、130 个文件，建议按「主题/前端」「OpenIDC 能力」「稳定性修复」分块评审。
- base `3d1a739` 停留在 2026-10-21，若上游 `danvei233/main` 已推进，需先 rebase 再评估冲突。
- 功能开关由布尔迁移为字符串，虽已兼容历史值，仍建议灰度核对线上线路配置。
- 主题预设改变的是组件结构语言而非仅色相，需覆盖所有页面做视觉走查。
- 插件二进制重建产物与 `manifest.json` 版本需一并核对，避免再次出现 manifest mismatch。

## 7. 可选后续动作

1. 将本文作为 PR #55 的描述正文补充进去，保留草稿标记直到评审完成。
2. 若改由 `OpenIDCSTeam/XiaoheiFS` 发起新 PR：因与 #55 head 为同一 commit，无需改代码；新 PR 应引用 #55 并说明两者关系，避免重复合并。
3. 若上游已变化：先在 `OpenIDCSTeam/XiaoheiFS` 上 rebase 到最新 `danvei233/main`，再重新生成对比统计。

## 8. Codex Review 意见处理（2026-12-19）

Codex 针对 `a7606c7` 给出 5 条意见（3×P1、2×P2），处理状态如下：

| 级别 | 位置 | 意见 | 处理 |
|---|---|---|---|
| P1 | `backend/internal/adapter/http/handlers_site_vps_infra.go` | 能力列表为空时 `packageFeatureAllowed(..., true)` 仍放行 `off` 模式，PCI/USB 写请求会下发到内置插件 | **已修**：`denyIfFeatureDisabled` 先按线路生效模式显式拒绝 `off`，读写两侧同时生效；新增 `TestDenyIfFeatureDisabled_OffModeWithoutCapabilityList` |
| P1 | `backend/internal/adapter/http/router_routes_user.go` | UI 重构与自动化/运行时/密钥变更混在同一 PR，违反 `AGENTS.md` 的禁止巨型 PR 规则 | **待处理（流程项）**：需维护者确认是否拆 PR，建议见下 |
| P1 | `backend/internal/adapter/http/handlers_site_vps_ticket.go` | 防火墙总开关在 handler 里手写判空，违反「校验走 validator」约定 | **已修**：`Enable *bool` 加 `validate:"required"`，由 `bindJSON` 统一拒绝缺失/null；保留指针以支持显式 `false` |
| P2 | `backend/internal/app/vps/service.go` | 原生防火墙位序 `pos: 0` 被 `ruleID <= 0` 与 `required,gt=0` 拒绝 | **已修**：URI 绑定改 `min=0`，service 守卫改 `ruleID < 0`；前端删除规则不再用 `!ruleId` 判空 |
| P2 | `frontend/src/pages/console/VpsDetail.vue` | 编辑网卡时 `mac_addr` / `ip6_addr` / `ip6_prefix` 不在表单中，全量 PUT 会把它们清零 | **已修**：打开弹窗时保存原始记录，提交编辑时回填这三个字段 |

### PR 拆分建议（对应剩余 P1 流程意见）

按可独立回退的边界拆为 4 个 PR：

1. **主题与多语言**：`frontend/` 主题变量/外观面板/语言字典、`adminweb/` 主题与布局、`app/` 文案；纯前端，无后端行为变更。
2. **OpenIDC 能力与线路开关**：`automation.proto`、插件客户端、`backend/internal/app/vps/service_infra.go`、`plan_group_features.go`、实例详情新页签。
3. **稳定性修复**：`config.go` 密钥写回、`order` 开通重试、`plugins/core` 重连、`manifest` 版本对齐。
4. **工程清理**：`.gitignore`、`.run`、dev server 端口。

其中第 2、3 类在个别提交里互相交织（如 `2dadede`、`2388590`），需要按 hunk 拆分而不仅是 cherry-pick。拆分涉及远端 PR 操作与历史重写，需维护者确认后执行；在此之前代码修复以工作区改动形式保留在本地 `main` 之上。
