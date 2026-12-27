# 实现原理和验证记录

[返回首页](../README.md) · [上游版本](../UPSTREAM.md)

## 请求路径

```mermaid
flowchart TD
    A[热点浏览器] --> B[设备 wlan0 端口 80]
    B --> C[center410 本机 13080]
    D[电脑端口 18080] -->|ADB| C
    C -->|原版网页与登录状态| S[SimAdmin 本机 3000]
    C -->|认证后经 Unix socket| M[flow410]
    M --> F[IPv4 与 IPv6 的 mangle 表]
    M --> J[本机 usage.json]
```

[center410](../cmd/center/main.go) 使用低权限账户。代理返回 HTML 时加载 [meter.js](../cmd/center/meter.js)，脚本在首页状态栏和原有网格之间挂载卡片。脚本使用 Shadow DOM 隔离样式。原版文件、数据库、登录处理和 OTA 仍由 SimAdmin 管理。

扩展接口为 `/_410/usage`。GET 返回当前采样，POST 保存套餐。代理使用当前浏览器的 simadmin_session 向原版 /api/auth/status 核验登录与密码保护。POST 还需同源 Origin 和 X-Flow 值 1。流量服务通过 /run/flow410/api.sock 提供接口，没有开放独立 TCP 端口。新增 HTTP 管理入口只绑定热点与本机，原版若有额外监听需单独检查。

## 计量和状态

[flow410](../cmd/meter/main.go) 以 root 运行，在两套 mangle 表的 PREROUTING 和 POSTROUTING 上匹配 wwan+，读取跳转到 FLOW410 的字节计数。统计覆盖本机和经热点转发的数据。无拦截时自定义链为空，启用保护且所有有效余额耗尽时加入 DROP。检查周期约 3 秒，没有逐包硬额度保证。

| 字段 | 含义 |
| --- | --- |
| RX、TX | 本期下行和上行字节数 |
| Limit、Offset | 限额和期初补录字节数 |
| Day、Warn、Enabled | 重置日、页面提醒百分比和拦截开关 |
| Since、Period、Next | 计量开始时间、本期起始日、下期重置日 |
| Blocked、Error | 当前拦截标记和最近错误 |
| Boot、Raw | 启动标识与四个原始计数，按 IPv4 收发、IPv6 收发排序 |

[账本代码](../cmd/meter/ledger.go)按新增用量分配扣减，拦截期间只推进原始计数，避免被拦截的重试耗尽新包。Balance 提供 BaseLeft、CarryLeft、PackLeft、Left 和预计结转 CarryOut，均以字节为单位。Packs 中 Used 是累计已用，ThisPeriod 是本期已用。History 记录最近 12 期。

POST 先读取 GET 返回的 Revision，每次修改都带上该值。修改成功或跨期后 Revision 增加，过期请求返回 409，请先重新读取。Action 为 plan 时提交完整设置（Limit、Offset、Day、Warn、Enabled、Rollover、Cap、Priority）。Priority 可选 expiry、base 或 packs。add 传 Name、Amount、Expiry（YYYY-MM-DD），close 传 ID，carry 传需要替换的剩余 Amount。旧版账本无需手工迁移，缺失字段按关闭结转、无加油包处理。

每轮计算增量。启动标识变化或计数回退时，按当前计数重新累计。状态写到临时文件后重命名。重启与保存设置时会尝试落盘，突然断电可能损失最近的增量。流量服务停止后已下发的防火墙规则仍在，见[紧急恢复](recovery.md)。

## 如何复测

电脑端在项目根目录执行。

```sh
go test ./cmd/...
go vet ./cmd/...
sh build.sh
```

[单元测试](../cmd/meter/main_test.go)模拟计数、额度边界、启动标识变化和跨月重置。页面兼容性需通过已经部署的设备另行检查。

以下命令在设备的独立网络命名空间中验证限额。需要 root、unshare、ip、ping、curl，且内核启用网络命名空间。脚本会重命名测试空间的回环接口，**不能在宿主网络空间直接运行**。若创建隔离空间失败，请停止测试。

```sh
adb -d shell 'unshare -n sh /opt/flow410/test-net.sh'
```

预期输出含 Blocked 为 true，以及 `IPv4 + IPv6 block and release passed`。测试使用临时状态和 100 字节的模拟额度，无需用真实套餐耗尽流量。

## 已完成的验证

2026-12-27，Debian 12 ARM64、MSM8916、内核 6.4.0-rc4 定制版、iptables 1.8.9 legacy、SimAdmin v1.2.5。

| 场景 | 结果与边界 |
| --- | --- |
| 实机蜂窝网络 | wwan0 网卡统计为零时，mangle 规则仍能记录 IPv4、IPv6 字节 |
| 隔离网络 | 两种协议均可在超额后拦截，登记加油包后恢复，停用后再次拦截，取消保护后恢复。没有在实际套餐上耗尽额度 |
| 浏览器 | 未登录读取用量返回 401，登录后 200。验证保存设置、页面刷新及 390 像素宽布局 |
| 热点入口 | 在设备上绑定 wlan0 请求首页及未认证接口，分别成功返回页面与 401。未覆盖所有手机浏览器 |
| 持久化 | 重启流量服务前后上传和下载均保持 452 字节。已启用 systemd 自启动，未进行整机断电恢复测试 |
| 资源 | 一次空闲采样，两个主服务 MemoryCurrent 合计约 7 MiB。随负载变化 |

当前依赖原版的认证字段、HTML 和首页布局。更新上游后应重跑上述验证。计量对象为本机所有匹配接口的合计，尚未提供每卡分账或策略分流。
