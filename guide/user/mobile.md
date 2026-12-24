# 手机访问与客户端

## 用手机浏览器

打开站点根地址并登录，进入 `/console`。底部可以切换「总览」「云服务器」「工单」「费用」「我的」。在总览常用服务中进入订单或购物车。付款后回到原浏览器的订单详情检查状态。

![手机浏览器上的控制台和底部菜单](/images/mobile.webp)

管理员在手机浏览器打开安装时保存的后台网址，展开菜单进入订单、工单或实例。页面过窄时部分列表会切换成卡片，其他表格可左右滑动。

## 使用 Flutter 客户端

分别从 [用户端发布页](https://github.com/XiaoheiCloud/xiaoheiFS-User-App/releases) 和 [管理端发布页](https://github.com/XiaoheiCloud/xiaoheiFS-Admin-App/releases) 获取匹配版本。核对包名和校验信息，注意区分管理员端与用户端。

| 客户端 | 登录方法 | 主要用途 |
| --- | --- | --- |
| 用户端 `xiaoheifs_userapp` | 在登录页打开「API 地址设置」，保存后按站点要求用账号或手机号登录 | 查看通知、选购、订单、钱包、实例、工单和安全设置 |
| 管理端 `xiaoheifs_app` | 在登录页右上角设置 API 地址，用管理员账号登录 | 处理订单与钱包审核、用户、工单、探针、统计和设置 |

两端都填能从手机访问的服务地址，例如 `https://cloud.example.com`。不要附加 `/console`、后台登录路径或 `/api/v1`。手机上的 `127.0.0.1` 指向手机本身。连接失败时先用手机浏览器打开站点的 `/api/v1/install/status` 检查证书、DNS 和网络。

管理员可以用 App [扫码登录或确认网页登录](../admin/site#在管理员-app-里确认网页登录)。管理路径单独填写。只有打开 App 才会接收待确认的请求，离开 App 后不会弹出系统通知。

## Android 应用更新

用户端打开「我的 → 关于与更新」，管理端打开「管理设置 → 关于与更新」。正式版默认检查 Release，首次安装 Beta 则跟随 Beta 通道。应用每六小时在启动或回到前台时检查一次。可以手动切换至 Beta，选择优先下载源或启用 Wi-Fi 自动下载。安装前需要通过 Android 系统确认。

旧测试包和正式包签名不同，无法直接覆盖。请先备份本机数据、服务器地址及登录恢复方式。如果设备是唯一的管理员登录确认方式，先确保有备用验证方式。

## 自行打包 Android

准备 Flutter SDK、JDK 17 和 Android SDK。运行 `flutter doctor -v` 检查环境。以下以用户端为例，管理员端将目录换为 `app/xiaoheifs_app`。

```bash
git submodule update --init --recursive -- app
cd app/xiaoheifs_userapp
flutter pub get
flutter build apk --release
```

安装包通常位于 `build/app/outputs/flutter-apk/app-release.apk`。发布前核对应用签名、API 地址和更新源，禁止把管理员密钥打入安装包。
