# 魔方云双协议联调

本地运行，不访问用户主控。以下命令从 backend 执行。

```sh
go test -count=1 ./plugin-demo/pluginv1/automation_mofang_cloud
go test -count=1 ./internal/adapter/plugins/core -run '^TestUpstreamPluginProcesses$'
go run ./plugin-demo/compat/cmd/mofangcloud -mode legacy -port 18089
```

模拟服务只监听 127.0.0.1。只用测试数据，单次进程允许分配一台虚拟记录，重启可清空。选择 legacy 或 dcims，地址填 http://127.0.0.1:18089。合成账号为 agent，测试密钥为 `sample+&~`。客户 31，分组或区域 8，镜像 14，主机 42。模拟 VNC 链接使用 .invalid 域名，仅验证返回值。

## 和 TuraIDC 同场运行

参考 [TuraIDC 的魔方云客户端](https://github.com/25Cloud/TuraIDC/tree/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/mofang_cloud/lib)。在可信副本上用 PHP 8.2+ 执行。无此参数时不会执行外部 PHP。

```sh
go test -count=1 -v ./plugin-demo/pluginv1/automation_mofang_cloud -run '^TestCloudSimulator$' -args -tura-cloud=/absolute/path/to/TuraIDC
```

PHP 实际调用两个 CloudOperations 和对应客户端，用测试替身替换 Laravel 传输、缓存和时钟。PHP 和 Go 各自使用全新的模拟服务。逐项比较方法、路径、查询参数、请求体和最终状态。服务校验认证，记录对比数据前抹去密码。另有静态 trace.json 覆盖特殊字符、字段类型和签名。DCIMS 有 17 次参考请求，Legacy 有 22 次（原始回放 18 次，另加仅改 CPU 和内存的 4 次读取及写入），Go 各多查两次镜像，分别在开通、重装之前。两组都涵盖开通、电源、密码、重装、VNC、暂停与解除、详情、带宽、销毁和业务拒绝。独立负例验证停用镜像不提交、双向带宽不一致、第二步失败不报成功。插件进程测试另经 gRPC 验证加前缀的目录 ID 和真实主机 ID 分离。

## 核对范围

[官方 API 说明](https://docs.idcsmart.com/docs/魔方云/10.%20网站管理与升级/魔方云API文档) 将版本化 REST 规范放在已安装主控的「系统设置 → API 文档」。[官方财务对接说明](https://docs.idcsmart.com/docs/魔方云/11.%20关于三方对接/魔方云对接魔方财务) 和 [镜像启停说明](https://docs.idcsmart.com/docs/魔方云/6.%20关于镜像/停用／启用镜像) 可验证部分配置项与业务含义。接口路径与请求细节以指定 PHP 客户端为对照，未获得实例的完整官方接口表。两种模式是参考项目的命名，不推断不同厂商版本互换兼容。

| 项目 | Legacy | DCIMS |
| --- | --- | --- |
| 资源选择 | area、client、os，CPU 核数，内存从 GB 换成 MB，系统盘按 GB | server_group_id、mirror_os_id，先分配再重装，未按套餐下发 CPU、内存、磁盘 |
| 网络 | in_bw、out_bw、ip_num、port、可选 ip_group | in_bw、out_bw、ip 数组，重装时传 remote_port |
| 改配 | CPU、内存、双向带宽。单改 CPU 和内存仍需向主机及 /bw 两个端点发送同一份参数 | 双向带宽。无单独 CPU、内存改配 |
| 面板 | VNC 链接 | VNC 链接 |
| 费用 | 无零售报价，本地定价 | 无零售报价，本地定价 |

Legacy 的 TuraIDC 客户端另有快照、NAT、安全组、ISO 等操作，小黑尚未映射。DCIMS 参考客户端部分同名方法会直接返回不支持。未覆盖高级存储、分节点可用性、任务最终落地和真实 VNC 会话。local_billing 只控制本地到期策略，不能据此认定上游已经续费。上线前应核对主控具体版本、镜像和分组资源，并确认上游是否自行到期。

## 官方商品配置逐项对照

公开说明面向魔方财务的商品配置，不能把配置名直接拼成主控请求。下表按 [官方配置选项](https://docs.idcsmart.com/docs/魔方云/11.%20关于三方对接/魔方云对接魔方财务)、[Legacy 开通报文](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/mofang_cloud/lib/LegacyCloudOperations.php#L1040) 和 [DCIMS 分配报文](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/mofang_cloud/lib/DcimsCloudOperations.php#L850) 核对。部分字段只比较了源码。

| 官方配置 | 小黑发出的实际参数 | 范围与差异 |
| --- | --- | --- |
| area、node | Legacy 传 area，DCIMS 传 server_group_id | Legacy 使用数据中心，未实现直接选节点。DCIMS 固定分组 |
| os | Legacy 传 os，DCIMS 传 mirror_os_id | 来自启用镜像清单。没有凭显示顺序推断编号。未保证特定节点已下载 |
| cpu、memory | Legacy 传 cpu 与 memory，2 GB 对应 2048 | DCIMS 分配时不传这两项 |
| system_disk_size | Legacy 传整数 GB | 未映射存储 ID、Linux / Windows 分别设置容量、数据盘及 IO 限制 |
| bw、in_bw | 两种模式均按 in_bw 和 out_bw 下发 | 单个小黑带宽目标同时覆盖两个方向，不能独立售卖上下行带宽 |
| ip_num、ip_group | Legacy 使用独立参数，DCIMS 使用 ip 数组中的 num、ip_group_id | 可配置数量与单个分组，未覆盖多组分配 |
| port | Legacy 传 port，DCIMS 装机传 remote_port | 固定连接端口。未支持按订单指定随机端口。与 NAT 配额不同 |
| flow_limit、flow_way、traffic_bill_type | 未映射 | 不能把套餐带宽当作流量配额 |
| node_group、node_priority、network_type、niccard、gpu_num | 未映射 | 需要指定调度、网络、网卡或 GPU 的商品应先核对实际资源 |
| snap_num、backup_num、nat_acl_limit、nat_web_limit | 未映射 | 不应按这些配额承诺交付 |
| format_data_disk | 未开放买家选择 | 重装数据保留行为需按主控版本实机确认，测试只能证明请求被模拟端接收 |

## 参考客户端中尚未接入的操作

以下按参考项目的方法体核对，未把空返回和主动拒绝统计为可用能力。小黑插件的声明对两种模式通用。

| 能力 | TuraIDC Legacy | TuraIDC DCIMS | 小黑魔方云 |
| --- | --- | --- | --- |
| 救援、流量统计、流量包 | 有对应调用 | 有对应调用 | 未接入 |
| 任务进度和取消 | 读主机状态，取消会报不支持 | 任务列表及取消接口 | 仅在查询状态时识别忙碌，未按上游任务追踪最终完成 |
| 快照及恢复 | 按磁盘创建，按快照 ID 操作 | 明确拒绝 | 未接入 |
| 安全组、NAT、ISO、启动顺序 | 有对应调用 | 明确拒绝 | 未接入 |
| 增加 IP、修改流量额度 | 有对应调用 | 有对应调用 | 未接入 |
| 独立 VPS 用户面板单点登录 | 此客户端只提供 VNC | 此客户端只提供 VNC | 只显示 VNC |

[Legacy 的任务与救援](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/mofang_cloud/lib/LegacyCloudOperations.php#L209) · [Legacy 的快照](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/mofang_cloud/lib/LegacyCloudOperations.php#L569) · [DCIMS 的任务](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/mofang_cloud/lib/DcimsCloudOperations.php#L288) · [DCIMS 未实现接口](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/mofang_cloud/lib/DcimsCloudOperations.php#L472)
