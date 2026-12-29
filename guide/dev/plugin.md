# 编写第一个插件

从一个不连接供应商的 Go 短信插件开始。目标是让后台发现它、校验清单、完成启动并看到健康状态。演示插件会明确拒绝发送，不能用于真实注册或找回密码。

## 目录与协议

主服务通过 HashiCorp go-plugin 启动独立进程，双方使用 gRPC 通信。协议在 `backend/plugin/v1/*.proto`，Go SDK 在 `backend/pkg/pluginsdk`。入口统一调用 `pluginsdk.Serve`，使用 SDK 内置握手配置。启动时保留标准输出供握手使用，业务日志写入标准错误流并脱敏。

以下示例以 Linux AMD64 为目标，仓库内已有两份完整源文件。想自己重写时，可在其他目录照以下内容保存。

### 声明清单

`guide/examples/manifest.json` 表示这个包提供短信发送接口。目录名、清单和运行时返回的插件 ID 要一致。

<<< @/examples/manifest.json

### 注册两个服务

`guide/examples/main.go` 同时注册必需的 `core` 和业务服务 `sms`。这个例子没有可配置参数，实际接服务商时需增加配置检查、凭证管理和发送逻辑。

<<< @/examples/main.go

## 构建与打包

从仓库根目录进入 `backend`，使用 Go 1.25 编译。输出到一个独立的打包目录。

```bash
cd backend
dest=../build/demo/sms/demo_sms
mkdir -p "$dest/bin/linux_amd64"
cp ../guide/examples/manifest.json "$dest/"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -o "$dest/bin/linux_amd64/plugin" ../guide/examples/main.go
tar -C ../build/demo -czf ../build/demo-sms.tar.gz sms/demo_sms
tar -tzf ../build/demo-sms.tar.gz
```

压缩包应包含 `sms/demo_sms/manifest.json` 和 `sms/demo_sms/bin/linux_amd64/plugin`。安装器支持 ZIP、tar.gz 和 tgz，可多一层 `plugins/`，包内只能有一个清单。Windows 平台需要在清单增加 `windows_amd64`，入口为 `bin/windows_amd64/plugin.exe`，并为对应平台重新编译。

## 到后台联调

1. 在隔离站点打开「平台配置 → 插件管理 → 安装插件」。选择刚才生成的包，核对来源。自建包可能提示未通过官方签名，只有确认是自己刚构建的包才继续。
2. 选择短信分类，查看 `demo_sms/default`。确认其声明发送能力，启用并等待健康检查。若已经从磁盘导入同名插件，不要重复安装。
3. 用测试实例检查发送请求。预期返回 `DEMO_ONLY`，手机不会收到短信。测试完停用插件，恢复原先的短信配置。

## 真正的插件还要做什么

| 核心接口 | 实现要求 |
| --- | --- |
| `GetManifest` | 返回 ID、名称、版本和真实能力，和磁盘清单一致 |
| `GetConfigSchema` | 返回对象类型 JSON Schema 和 UI Schema，密钥字段声明 password、`x-secret` |
| `ValidateConfig` | 检查必填项、范围和参数组合，明确返回缺少哪个字段，禁止回显密钥 |
| `Init` | 读取 `instance_id` 与 `config_json`，按实例初始化外部客户端 |
| `ReloadConfig` | 新配置校验成功后再替换客户端，避免并发请求读到半套配置 |
| `Health` | 快速返回状态、简短信息和毫秒时间戳，避免每次心跳都产生计费请求 |

宿主实现可查 `backend/internal/adapter/plugins/core/` 下的 `install.go`、`runtime.go` 和 `manager.go`。涉及业务操作时继续看 [业务接口与联调](./rpc)。

## 声明 NAT 端口协议

支持用户选择协议时，在插件的 `manifest.json` 中列出实际支持的选项。例如：

```json
{
  "capabilities": {
    "automation": {
      "features": ["port_mapping"],
      "port_mapping_protocols": ["tcp", "udp", "tcp+udp"]
    }
  }
}
```

在 `GetManifest` 返回的 `AutomationCapability.port_mapping_protocols` 中按相同顺序声明相同的值。只支持其中一部分就只列这一部分。`tcp+udp` 代表一次请求创建一条双协议规则，必须单独声明。主控不会根据 TCP 和 UDP 两项推断双协议可用。

- 创建端口时读取 `AddPortMappingRequest.protocol`。空字符串沿用原默认行为。收到不支持的非空值应拒绝请求，不能替用户切换协议。
- 查询时在每条 `AutomationPortMapping.protocol` 返回同样的小写值。查不到时留空，保留原始服务名称。
- 旧插件不声明此字段时，页面保留原表单，不发送协议参数。需要支持协议选择时，请同时更新主控、插件及客户端。旧主控可能忽略新增字段。

## 自动化插件的套餐参数

从主程序 v1.0.2-beta.5 起，自动化插件可在签名清单的 `capabilities.automation.features` 中声明 `provider_schema`。商品类型保存连接配置，套餐保存界面填写的值，实例保存开通时的快照。不要把密钥、密码或其他敏感信息放入套餐参数。

在插件启动或加载配置时注册字段。下例使用 `xiaoheiplay/pkg/provider`，完整例子见 `backend/plugin-demo/pluginv1/automation_mofang_cloud/provider.go`。

```go
var registry provider.Registry

func register() error {
    return registry.Replace(provider.Schema{
        Fields: []provider.Field{{
            Key: "system_disk_size", Group: "存储", Type: "integer",
            Name: "系统盘 (GB)", Description: "不能超过总磁盘",
            Default: 30, Change: "increase_only",
        }},
    })
}
```

在 `Core.GetConfigSchema` 中用 `registry.Snapshot().Attach(rawSchema)` 把声明附到原配置 JSON 的 `x-provider`，检查错误后返回。主程序按商品类型向对应的插件进程读取。运行中可用 `Put` 新增或替换同名字段，`Remove` 删除字段，`Snapshot` 读取副本，`Replace` 整体更新字段和动态限制。注册表在内存中，重启时需重新注册。

- 使用稳定的英文键名，如 `system_disk_size`、`data_disk_size`（GB）、`port_count`、`inbound_mbps`、`outbound_mbps`。更改显示名称不用改键名。
- 类型可选 integer、number、boolean、string、select。数值支持 min 和 max，单选用 options 提供选项。可省略 default，插件应区分未提供、0 和 false。
- 变更规则 fixed、increase_only、decrease_only、free 分别表示固定、只增、只减和自由增减。单向规则仅用于数字。总磁盘默认只增，明确支持缩盘的插件还须在签名清单声明 `disk_shrink`。若任何在线磁盘调整都不支持，返回 `disk_fixed: true`。
- 先在清单声明功能及 `port_mapping_protocols`。运行时的 `disabled` 和 `disabled_protocols` 以及管理员的商品类型开关只能缩小可用范围。不要用运行时声明扩大权限。
- 开通和升降配请求通过 `provider_values_json` 传递生效参数，未接入的插件可忽略新增字段。参数从套餐、订单和实例记录中取值。未声明或不再符合类型和范围的旧值保留在本地，不会发往插件。
