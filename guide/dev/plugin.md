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
