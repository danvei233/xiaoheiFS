# 魔方云主控

v0.1.8 · GPL-3.0 · 官方插件

直连魔方云管理端。若对方给的是财务系统的用户账号和商品 PID，请使用魔方财务插件。

**[打开魔方云配置手册](https://danvei233.github.io/xiaoheiFS/guide/plugins/cloud.html)**

按开通方式查看具体步骤与示例参数

- [共享公网的 NAT 服务器，含 SSH 和远程桌面映射](https://danvei233.github.io/xiaoheiFS/guide/plugins/cloud.html#nat)
- [独立 IPv4 云服务器，含 IP 分组](https://danvei233.github.io/xiaoheiFS/guide/plugins/cloud.html#public-ip)
- [DCIMS 服务器分组与装机配置](https://danvei233.github.io/xiaoheiFS/guide/plugins/cloud.html#dcims)
- [线路或镜像编号报错、拿不到远程地址](https://danvei233.github.io/xiaoheiFS/guide/plugins/cloud.html#troubleshooting)

## NAT 端口协议

魔方云插件从 0.1.8 起支持选择协议。主控也要支持协议选择，旧主控仍按 TCP 创建。此功能用于旧版接口（legacy）的 VPC / NAT 实例，DCIMS 不支持。

在「云服务器 → 实例详情 → 端口映射 → 添加」选择 TCP、UDP 或 TCP + UDP。SSH 选 TCP，纯 UDP 服务选 UDP。两种协议共用同一外网端口时选 TCP + UDP，提交一条规则即可。外网端口可留空自动分配，内网端口填写服务实际监听的端口。还需在防火墙放行对应协议。

已有映射不会自动改变。列表中的「未上报」表示上游没有返回协议，不能据此认定为 TCP。

## 升级时出现「未恢复运行」

从 0.1.5 起，已启用的默认实例在没有连接参数时也能通过进程健康检查。上游连接仍须在商品类型里设置。请检查更新后选择 0.1.5 或更高版本，完成后确认插件已加载。网络模式升级后保持原设置。共享公网需要在对应商品类型选择 VPC / NAT，单独把 IPv4 数量填成 0 不会启用 NAT。

## 网络模式怎么选

在「插件中心 → 已安装」启用魔方云，再打开「交易与资源 → 售卖目录 → 商品类型 → 编辑」，选择魔方云，填写该类型的连接参数并保存。每个商品类型独立保存，不要去改插件的 default。两类网络同时卖时，分别创建商品类型。

| 网络模式 | 适用场景 | 开通结果 |
| --- | --- | --- |
| 沿用原设置 | 升级前已有商品 | 沿用 IPv4 数量和 IP 分组，不追加 VPC 参数 |
| 独立 IPv4 | 有独立地址库存 | IPv4 数量至少填 1，按需指定 IP 分组 |
| VPC / NAT | 旧版主控、共享公网地址 | 每台新机申请独立 VPC，独立 IPv4 为 0，忽略 IP 分组。端口额度使用套餐的端口数量 |

NAT 需要所选节点已经支持并开启转发。远程端口填写系统内的端口，例如 Linux 的 22。插件会读取主控生成的 TCP 映射，把公网地址和外部端口显示在实例详情。新增转发可选择 TCP、UDP 或 TCP + UDP，外部端口留空时由主控分配。未分配时请先检查主控的转发规则。网络模式只影响新开通的机器。

## 首次配置

例子中管理入口为 `https://cloud.example.com/console/`，网页实际请求 `/console/v1/areas`，则主控地址填 `https://cloud.example.com/console`。保留安全入口，不带 `/v1`、`/api/v1` 或登录页后缀。优先使用 HTTPS。请使用专用账号，不要将密码或令牌写入截图和工单。

先预览同步地区、线路和镜像。主控不提供零售价，套餐规格、库存和价格在小黑设置。只有在核对库存和实际可用镜像后再开放销售。

![配置表单示例](https://raw.githubusercontent.com/XiaoheiCloud/xiaoheiFS-Plugins/mofang_cloud-v0.1.2/plugins/automation/mofang_cloud/images/settings.png)

上图来自旧版演示环境，网络模式请以新版商品类型表单为准。

## 编号与镜像排查

目录编号空间只在首次接入时选择。比如编号空间 1 的原始线路 4 同步后是 10000000004。开通时自动还原，套餐和主机编号不加前缀。不要按本地数据行号填写上游编号。

旧版主控开通遇到未加前缀的历史编号时会先核对上游线路，原始镜像编号还须与启用镜像名称一致。其他编号空间仍会拒绝。主控提供节点存储明细时，只显示该地区已就绪的镜像。同步不会替你清理历史关联，请在预览中逐条核对。失败或超时后先按机器名检查是否已创建，切勿盲目重试。

## 参数怎么填

| 参数 | 选择或建议值 | 填写说明 |
| --- | --- | --- |
| `api_mode` | 必选 | 新版接口用 dcims。对方文档明确使用 /v1/areas 等老接口时选 legacy。 |
| `catalog_namespace` | 按来源 | 新上游分配独立编号空间，例如 1。已同步的旧目录原来是 0 就保留 0。 |
| `base_url` | 必填 | 保留实际 API 前面的安全入口，参见上方示例。 |
| `account` | 必填 | DCIMS 用 AppID，旧版用登录账号。 |
| `secret` | 必填 | 与上项配套的 AppSecret 或旧版登录密码。 |
| `server_group_id` | DCIMS | 主控实际服务器分组编号，如 8。每个分组单独建一个商品类型。 |
| `line_name` | DCIMS | 对应的线路展示名，例如华东计算组。 |
| `client_id` | 旧版 | 主控上已经存在的客户编号。 |
| `agent_account` | 旧版 | 仅代理账号开启，普通客户保持关闭。 |
| `network_mode` | 默认 auto | 独立地址选 public，旧版共享地址选 nat。 |
| `ip_group` | 按需 | IP 地址池分组编号，未指定时先保留 0 并核对主控策略。 |
| `ip_num` | 默认 1 | 申请的 IPv4 数量，先核对余量和附加费用。 |
| `image_nodes` | 留空 | 仅旧版接口。按上游原始编号填区域和节点，例 `4=7,9;5=8`。区域 4 只展示节点 7、9 都可用的镜像，区域 5 只展示节点 8 的镜像。保存后预览同步镜像，确认要解除的旧关联。未设置的区域维持原样。此条件不改变开机调度。 |
| `remote_port` | 默认 22 | 远程服务端口 1–65535，按实际系统修改。 |
| `local_billing` | 默认关闭 | 只有上游不自行到期、完全由小黑计费时才开启。开启后本地延长有效期不代替上游续费。 |
| `timeout_sec` | 默认 15 | 单次请求等待秒数，范围 1–90。 |

## 使用前核对

**分配后装机报错怎么办？**

按返回的主机编号核对分配记录，再解决装机问题。重复分配可能占用另一台机器。调带宽时分别核对两个方向。

![魔方云已安装实例的功能与状态](https://raw.githubusercontent.com/XiaoheiCloud/xiaoheiFS-Plugins/mofang_cloud-v0.1.2/plugins/automation/mofang_cloud/images/capabilities.png)

图中是更新前安装的实例，当前发布版本见页首。插件声明的能力还受服务商权限和实际配置限制。

## DCIMS

```json
{
  "api_mode": "dcims",
  "base_url": "https://cloud.example.com",
  "account": "<AppID>",
  "secret": "<AppSecret>",
  "server_group_id": 8,
  "line_name": "华东计算组",
  "catalog_namespace": 1,
  "remote_port": 22,
  "ip_num": 1,
  "ip_group": 0,
  "local_billing": false
}
```

- 一个商品类型对应一个服务器分组。CPU、内存和磁盘由分组决定，请让本地套餐与分组一致。开通使用 `server/auto_assign` 分配机器，再按选中的镜像安装系统。若分配后装机报错，请按错误内的主机编号到主控核对，避免再次分配。
- 带宽分入方向、出方向两次修改。部分成功会提示核对。该接口无法在线修改 CPU、内存、磁盘或 NAT 端口配额。
- 若上游有独立到期策略，保留 `local_billing=false`，开通时传入到期时间，续费需由主控处理。仅在上游不自行到期且小黑独立计费时设为 `true`，此时续费会检查主机存在并由小黑记录有效期。

## 旧版

选择 `legacy`，填普通账号、密码和上游已有的 `client_id`。代理账号开启 `agent_account`。通过 `/v1/areas` 和 `/v1/image` 获取地区及镜像，按地区开通，内存从 GB 换算成 MB。仅展示启用镜像，重装密码由上游生成。支持 CPU、内存和带宽调整。旧接口没有统一的到期日更新端点，续费策略与上面相同。

两种模式都提供开关机、重启、锁定与解锁、重装、重置密码、VNC 和销毁。仅使用测试机验证破坏性操作。每个上游使用独立的目录编号空间，已有目录保留 0，同步后不要调整。主机编号始终使用上游原值。

## 相关资料

插件免费，采用 GPL-3.0-only 许可。第三方服务的费用以签约价格为准。 [操作指南](https://danvei233.github.io/xiaoheiFS/guide/plugins/cloud.html)

### 实时监控与开通状态

旧版接口使用主控的实时采样，显示 CPU、内存和网络收发速率。没有上报的指标显示为不可用。磁盘读写速率不能表示磁盘占用率。DCIMS 不使用此接口。若提示主机不存在或在回收站，请先核对上游编号和状态，避免重复开通。
