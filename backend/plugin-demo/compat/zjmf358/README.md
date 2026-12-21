# 魔方财务 3.5.8 离线对照

测试用同一套模拟接口分别运行小黑 Go 插件和 [TuraIDC 8ec0399 财务客户端](https://github.com/25Cloud/TuraIDC/tree/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/zjmf_finance/lib)。接口字段参考[第三方 3.5.8 项目 58532ea 的路由](https://github.com/aazooo/zjmf-manger-decoded/blob/58532ead9cd01515b0794dabe744e186eea6eea2/data/route/home.php)。模拟器由 Go 独立实现，没有执行或打包该项目的 PHP 服务端。以下结果仅适用于这组协议样例。

## 对照结果

两个客户端分别从空购物车、相同初始余额开始。测试商品 81 的月费为 10.50 元。新购生成账单 99 和主机 42，续费生成账单 100。

| 初始模拟余额 | 小黑续费 | TuraIDC 续费判断 | 模拟账单和到期日 |
|---|---|---|---|
| 21.00 元 | 成功 | 已付 | 账单已付，延长一个月 |
| 10.50 元 | 失败 | 已付 | 账单未付，到期日不变 |

每个场景小黑发出 25 次请求，TuraIDC 发出 27 次。共同的 24 次请求按先后顺序逐条比较 HTTP 方法、路径、查询参数、表单字段和值、Authorization。覆盖登录、清空购物车、商品详情、加购、结算、新购付款、主机详情、电源状态、关机、开机、重启、改密、重装、获取 VNC 链接、生成续费账单和申请取消。请求次数包含重复读取。

- 续费付款存在差异。小黑调用一次 `/apply_credit`。TuraIDC 调用 `/pay`、`/check_order` 并多读一次主机详情。模拟器简化了网页支付响应，客户端只使用随后查询的账单状态。没有测试真实网关。
- 3.5.8 的 [apply_credit](https://github.com/aazooo/zjmf-manger-decoded/blob/58532ead9cd01515b0794dabe744e186eea6eea2/app/home/controller/PayController.php#L386-L411) 中 `1001` 表示余额付清。[check_order](https://github.com/aazooo/zjmf-manger-decoded/blob/58532ead9cd01515b0794dabe744e186eea6eea2/app/home/controller/OrderController.php#L137-L153) 中 `1000` 表示已付，`1001` 表示未付。在没有账单状态字符串的样例中，[TuraIDC 的续费判断](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/zjmf_finance/lib/ZjmfRenewService.php#L369-L382) 接受两个值，因此第二组出现误判。对照测试会标记参考行为的变化。
- 小黑对支付结果另有独立的异常回包测试。账单号冲突、多个账单、已付与未付同时出现时都停止确认。若结算明确返回账单已经支付，跳过余额扣款。只收到业务码 `200` 和账单号时，不能凭此确认扣款成功。
- [3.5.8 主机列表](https://github.com/aazooo/zjmf-manger-decoded/blob/58532ead9cd01515b0794dabe744e186eea6eea2/app/home/controller/HostController.php#L88-L165) 读取 `search` 和 `type`。小黑同时保留兼容字段，依据 `sum` 和已读取的不同主机数判断是否查完，最多查询 100 页。分页重复、总数变化、同一账单匹配多个 ID 时中止绑定。[TuraIDC 支持主机名兜底](https://github.com/25Cloud/TuraIDC/blob/8ec039937e55df876b46672e8d116f9c9aed8960/backend/plugins/servers/zjmf_finance/lib/ZjmfProvisionService.php#L941-L980)，小黑按原始账单精确匹配。
- [取消申请](https://github.com/aazooo/zjmf-manger-decoded/blob/58532ead9cd01515b0794dabe744e186eea6eea2/app/home/controller/HostController.php#L2758-L2804) 返回成功时，插件交回 `zjmf-cancel:<主机 ID>` 供小黑查询。只接受对应主机详情的 `domainstatus=Deleted` 或 `Terminated` 作为销毁凭据。主机查不到、仍在运行或只有取消申请时不清除本地绑定。独立进程测试覆盖回执从待确认变为已销毁。

## 复测

在小黑仓库的 `backend` 目录执行。常规测试不需要 PHP。第三条命令编译并启动临时插件进程，经 gRPC 测试带编号空间的线路、套餐、镜像和实例生命周期。

```sh
go test -count=1 ./plugin-demo/compat/zjmf358 ./internal/app/walletorder
go test -count=1 -run 'TestTura358|TestFinance358' -v ./plugin-demo/pluginv1/automation_mofang_openapi
go test -count=1 -run '^TestUpstreamPluginProcesses$/^mofang_openapi$' -v ./internal/adapter/plugins/core
```

同时运行两个客户端需要 PHP 8.4 和可信的 TuraIDC 源码。将环境变量 `TURA_REPO` 指向该仓库，确保本地有以下提交。显式指定 `-tura358` 才会加载其中的客户端代码。测试只为本机临时 HTTP 服务分配端口，两个场景各自重置状态。

```sh
set -eu
dir=$(mktemp -d)
git -C "$TURA_REPO" archive 8ec039937e55df876b46672e8d116f9c9aed8960 \
  backend/app/Constants/BillingCycle.php backend/plugins/servers/zjmf_finance/lib > "$dir/source.tar"
tar -xf "$dir/source.tar" -C "$dir"
go test -count=1 -v -run '^TestTura358$' ./plugin-demo/pluginv1/automation_mofang_openapi -args -tura358="$dir"
```

## 手动调试

```sh
go run ./plugin-demo/compat/cmd/zjmf358 -port 18081 -credit-cents 2100
```

模拟服务只监听 `127.0.0.1`。在同机隔离测试环境创建独立插件实例，使用以下虚构配置。不要用于正式站点或填入真实凭据。将金额改为 1050 可复现只够新购的场景。

```json
{
  "base_url": "http://127.0.0.1:18081",
  "api_mode": "zjmf",
  "zjmf_profile": "module",
  "account": "agent",
  "api_password": "sample+&~",
  "product_id": 81,
  "enable_catalog_sync": true,
  "enable_create_host": true,
  "billing_cycle": "monthly",
  "cancel_type": "Immediate"
}
```

每次启动支持一个账号、一台月付主机、镜像 14。重启清空全部模拟状态。立即取消后的第一次详情读取仍为 Active，第二次变为 Deleted，用于测试异步确认。到期取消一直待确认。改密、重装仅校验请求参数，VNC 返回虚构地址。真实鉴权、装机、资源、支付通道、回收时序及其他版本的模块能力待独立实例联调。
