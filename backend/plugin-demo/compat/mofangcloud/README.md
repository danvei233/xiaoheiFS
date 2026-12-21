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
