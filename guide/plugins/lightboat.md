# 轻舟与 OpenIDCS

这两种接法都直接连接管理服务器的系统。先向上游确认 API 地址、授权范围、可用镜像和测试资源，再进入「交易与资源 → 售卖目录 → 商品类型」。

## 轻舟 lightboat

选择 `lightboat/default` 或自己创建的实例。下图是这组字段在商品类型里的位置。

![轻舟自动化实例的地址、密钥、超时与演练开关](/images/goods.webp)

| 字段 | 示例和含义 |
| --- | --- |
| Base URL | `https://panel.example.com/index.php/api/cloud`，保留实际 API 路径 |
| API Key | 由轻舟提供的 API 密钥，单独保存，不使用面板登录密码 |
| Timeout | 单次请求超时秒数，默认 12，可设 1 至 60 |
| Retry | 可重试请求的额外次数，首次排查可设 0 |
| Dry Run | 联调时模拟部分写入，仍可能请求上游。要验收真机需关闭 |

保存后选择该商品类型，点「同步当前类型」，保留默认勾选的地区、线路和系统镜像。自己定价时，在本地建立套餐。上游返回的零价“默认开通模板”会自动跳过。需要代理上游正价商品时，再勾选「套餐」。详见[同步选项和零价规则](../admin/catalog#选择同步内容)。

用一台测试机验证开通、获取连接信息、查看面板和 VNC。再按实际权限测试端口、防火墙、快照和备份。重装、恢复、销毁留给可丢弃的测试机。

如果提示路径不存在，先确认地址是否缺少 `/index.php/api/cloud` 或重复拼接。镜像空白时核对线路编号与上游镜像关联。操作超时转到 [自动化任务](../admin/vps) 查原任务。

## OpenIDCS-Client

源码提供 `openidc_default`，发布包不一定包含二进制。在 Linux AMD64 的源码 `backend` 目录构建，随后把整个插件目录复制到运行目录下的相同位置，按 [导入步骤](./overview) 操作。

```bash
mkdir -p plugins/automation/openidc_default/bin/linux_amd64
CGO_ENABLED=0 go build -o plugins/automation/openidc_default/bin/linux_amd64/plugin \
  ./plugin-demo/pluginv1/automation_openidc
```

- `base_url` 填 OpenIDCS-Client 服务地址，`api_key` 填该服务的 Bearer Token。
- `hs_name` 填指定主机名以限定镜像同步范围，留空会使用所有主机。
- `default_nic_type` 决定开通时下发的网卡。`nat` 分配内网 NAT，`pub` 需要可用公网地址池，`none` 留给运维自行配置。

同步后核对主机与线路的对应关系，再确认新机器网卡、地址和端口。部分套餐修改会回写 HostAgent，在测试环境确认影响范围后再编辑或删除。
