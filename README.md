# SimAdmin-E

在 [3899/SimAdmin](https://github.com/3899/SimAdmin) 首页查看 4G 用量、补录月初流量、设置预警和超额拦截。沿用原有管理员账户和短信、SIM 卡、网络、OTA 页面，只需登录一次。

这是面向 Debian 随身 Wi-Fi 的独立扩展。已在一台高通 MSM8916、Debian 12 ARM64、SimAdmin v1.2.5 设备上验证。未测试原生 OpenWrt，也不提供整机刷机镜像。

![桌面端流量卡片，默认仅统计](docs/images/card.png)

[安装与验收](docs/install.md) · [套餐设置](docs/usage.md) · [故障恢复与卸载](docs/recovery.md) · [原理与测试](docs/development.md) · [上游来源与许可](UPSTREAM.md)

## 从哪里开始

| 当前情况 | 下一步 |
| --- | --- |
| 已经装好本扩展 | 手机连设备热点，打开 [管理中心](http://192.168.69.1/)，在首页点「套餐设置」 |
| 已有 SimAdmin | 确认原版在设备本机 3000 端口运行，并已启用密码保护，再按[部署步骤](docs/install.md#构建和部署)安装 |
| 只有 Debian | 先读[原版安装说明](upstream/SimAdmin/docs/install.md)，确认架构、基带、网络管理和登录正常 |
| 正在维护固件 | 查看[扩展与原版的边界](docs/development.md)及[上游源码快照](upstream/SimAdmin/) |

## 手机上能看到什么

<p>
  <img src="docs/images/mobile.png" width="320" alt="手机端首页实测流量">
  <img src="docs/images/dialog.png" width="320" alt="设置额度、历史用量、重置日和拦截开关">
</p>

默认只统计。计数从扩展开始运行时算起，换卡继续累计。套餐按北京时间每月重置，预警显示在页面上。拦截只作用于匹配的蜂窝接口，手机仍可通过热点打开管理页解除限制。

**请给套餐留出余量。** 每约 3 秒检查一次，流量包括上下行和被拦截的尝试。运营商计费可能不同，不能保证零超额。设备时钟错误、断电或防火墙重载也会影响计数。当前没有独立的每卡账本、双 WAN 分流或 LED 控制。

## 访问入口

| 入口 | 用途 |
| --- | --- |
| [热点管理中心](http://192.168.69.1/) | 连接棒子热点后使用，默认要求 wlan0 地址为 192.168.69.1 |
| [USB 管理中心](http://127.0.0.1:18080/) | 在电脑建立 ADB 转发后使用，Mac 可双击仓库中的「连接管理中心.command」 |
| [原版 SimAdmin](http://127.0.0.1:13000/) | 排障时单独转发至设备 3000 端口，不加载扩展 |

仅在可信热点或本地 USB 上使用。管理入口为 HTTP，请修改公开默认密码，勿映射到公网。仓库不含设备登录凭据、短信或运行数据库。

## 代码与授权

- [管理中心](cmd/center/)负责代理 SimAdmin 和展示首页卡片，[流量服务](cmd/meter/)负责计数和拦截。两者与原版分别运行。
- [部署文件](deploy/)提供 systemd 单元和隔离测试脚本。安装扩展不会重写原版安装目录。
- 感谢 [3899 与 SimAdmin 贡献者](https://github.com/3899/SimAdmin/graphs/contributors)。本仓库按 [GPL v3](LICENSE) 分发，包含未改动的上游 v1.2.5 源码及原作者文档。版本、校验和扩展变更见 [UPSTREAM.md](UPSTREAM.md)。
