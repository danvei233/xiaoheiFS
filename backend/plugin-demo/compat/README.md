# 魔方接口离线对照

小黑的 Go 客户端用同一组虚构账号、商品、主机和响应，重放 [TuraIDC 8ec0399](https://github.com/25Cloud/TuraIDC/tree/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers) 的 PHP 客户端发出的请求。5 组共 60 条请求通过对照。每条请求是一次协议交互，一次业务操作可能包含多条请求。

| 用例 | 请求数 | 核对内容 |
|---|---:|---|
| dcims | 17 | 可用镜像、分配和装机、开关机及重启、改密、重装、VNC、锁定与解锁、读取实例与电源、双向带宽、销毁、拒绝关机 |
| legacy | 18 | 普通账号登录、区域、过滤已停用镜像、开通、实例操作、双向带宽、销毁和拒绝关机 |
| zjmf | 13 | 登录、主机详情、真实电源查询、开关机及重启、重置密码、重装、VNC、商品详情、月付续费 |
| checkout | 7 | 已登录账号清购物车、查商品、携镜像与币种加购、结算、余额支付、核对实例和清理购物车 |
| module_v1 | 5 | 已登录账号核对主机及状态、配置升级预览、结算和立即取消申请 |

另有[魔方财务 3.5.8 模拟器与双客户端对照](zjmf358/README.md)，可同时运行 TuraIDC 的 PHP 客户端和小黑 Go 插件，比较新购、续费余额不足和取消申请等场景。与上表存在重叠，单独统计。

## 如何复查

从小黑仓库的 backend 目录运行。普通回归测试读取已提交的 trace.json，无需 PHP 和第三方账号。

```sh
go test -count=1 -run TestTura -v ./plugin-demo/pluginv1/automation_mofang_cloud ./plugin-demo/pluginv1/automation_mofang_openapi
go test -count=1 ./plugin-demo/pluginv1/automation_xiaohei_proxy ./internal/adapter/plugins/core
```

如需重新采集，准备 PHP 8.4 和可信的 TuraIDC 源码副本。采集会执行指定副本中的 PHP 类，请先核对版本。命令在临时目录导出所需文件，不修改参考项目工作区。

```sh
set -eu
ref=8ec039937e55df876b46672e8d116f9c9aed8960
dir=$(mktemp -d)
git -C "$TURA_REPO" archive "$ref" backend/app/Constants/BillingCycle.php \
    backend/plugins/servers/mofang_cloud/lib backend/plugins/servers/zjmf_finance/lib > "$dir/source.tar"
tar -xf "$dir/source.tar" -C "$dir"
php -n plugin-demo/compat/capture.php "$dir" > "$dir/trace.json"
diff -u plugin-demo/compat/trace.json "$dir/trace.json"
```

切换参考版本后先审核差异。新增的敏感字段应只使用虚构值。不要将实站的验证码、令牌、密码、订单或 VNC 链接录入样例。

## 覆盖范围

- [采集器](capture.php) 调用参考项目的魔方云新旧客户端、魔方财务鉴权、商品配置、控制台、开通、续费和网络服务。用本地对象替代 Laravel HTTP、缓存、模型和供应商传输层。魔方云记录客户端实际组装的请求，魔方财务在底层通用传输器入口记录方法、路由、表单和授权参数。测试没有启动 Laravel、连接第三方网络或使用真实资金。
- [回放器](replay.go) 启动回环 HTTP 服务，检查顺序、方法、路径、查询参数、字段值、认证和请求总数。表单按解码后的键值比较。DCIMS 固定参考时间和随机数核对 PHP 签名，并对 Go 请求实际使用的随机数和时间另行验签。两个插件的 contract_test.go 同时断言部分返回结果，包括主机 ID、镜像、VNC、价格和失败状态。
- 模块与机房接口分开配置。旧版财务的 /v1 升级接口只在明确选用 module_v1 时使用。财务新购、续费、升降配、取消和重装均不会因鉴权错误自动换路径重发。仅查询类请求在凭证失效后可自动重试。
- 有意保留更保守的处理。参考项目的部分余额支付流程接受业务码 200。小黑需要 1001 或明确的已付标志，无法确认时要求核对上游账单。DCIMS 分配成功而装机失败时，小黑报告结果待核对。主机匹配存在歧义时不自动绑定。
- 应用级差异仍有未覆盖部分，包括不同版本鉴权、代理子账号、币种汇率、折扣、上游异步执行、失败恢复和真实资源到账。旧版魔方云的快照、NAT、安全组等扩展能力也不能从本次结果推断为已支持。
- 小黑对接小黑使用仓库内的测试服务器、签名中间件、测试数据库、钱包和模拟资源控制器验证，单独统计。测试包含跨账号隔离、订单绑定和重复请求，不计入上面的 60 条。

[智简魔方官方说明](https://docs.idcsmart.com/docs/魔方云/10.%20网站管理与升级/魔方云API文档) 指出，已安装的魔方云后台在「系统设置 → API 文档」提供该版本的具体接口。后续现场验证应先核对接口代际和只读数据，再用独立账号、限额和可销毁测试资源核对上游账单、主机归属、状态及清理结果。
