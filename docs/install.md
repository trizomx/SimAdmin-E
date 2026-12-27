# 从 Debian 到可登录的管理中心

[返回首页](../README.md) · [使用流量保护](usage.md) · [恢复与卸载](recovery.md)

下面以一根能用 ADB root 登录的 ARM64 棒子为例。只安装扩展，不写入基带、不刷系统、不更换无线驱动。电脑负责交叉编译，棒子不需要安装 Go 或 Node.js。

## 设备检查

先连接 USB。在电脑执行以下命令，确认只有一台目标设备。若接了多台，请将后文的 `adb -d` 换成 `adb -s 目标序列号`。

```sh
adb devices
adb -d shell 'id; uname -m; cat /proc/1/comm; ip -br -4 addr; ip route show default'
adb -d shell 'command -v iptables ip6tables iptables-save ip6tables-save curl useradd; ls /lib/systemd/systemd-socket-proxyd'
adb -d shell 'iptables-save -t mangle; ip6tables-save -t mangle; ss -lnt'
```

核对以下项目后再继续。

| 检查项 | 本项目采用的默认值 |
| --- | --- |
| 权限和架构 | 设备 shell 为 root，架构 aarch64，PID 1 为 systemd |
| 数据接口 | 以 wwan 开头，例如 wwan0。若显示 rmnet 或其他名称，需要修改计数规则和解析器 |
| 热点 | wlan0 上的 192.168.69.1/24，80 端口未占用 |
| 计数 | 两套 mangle 表都可用，初次安装前没有其他应用占用 FLOW410 链 |
| 扩展服务 | 127.0.0.1 的 13080 端口可用，系统没有同名但无关的 flow410 用户或服务 |

若热点地址或网卡名不同，先改 [center410-wifi.socket](../deploy/center410-wifi.socket) 的 ListenStream 和 BindToDevice，并使用对应的访问地址。不要把监听地址改成所有接口。只想用 USB 时，安装后执行 `systemctl disable --now center410-wifi.socket`。

## 准备原版 SimAdmin

已有原版时跳过安装。新设备请阅读[运行要求](../upstream/SimAdmin/docs/environment.md)和[作者安装说明](../upstream/SimAdmin/docs/install.md)。本次基准是 [v1.2.5 标准 ARM64 版](https://github.com/3899/SimAdmin/releases/tag/v1.2.5)，上游最新安装脚本可能安装其他版本。仓库中的源码快照不等于可执行安装包。

在开放热点入口前，先通过 USB 配置管理员密码。可在设备上执行 `systemctl edit simadmin`，保存以下覆盖配置，使原版只在本机监听。原先依赖直连 3000 的设备会受影响，请先保留 USB 通道。

```ini
[Service]
Environment=HOST=127.0.0.1
```

在设备上重启原版后核实监听地址。若服务命令行显式传入了其他地址，以实际监听结果为准。

```sh
adb -d shell 'systemctl restart simadmin; systemctl is-active simadmin'
# 等原版启动完成后再查
adb -d shell 'ss -lnt | grep 3000; curl -fsS http://127.0.0.1:3000/api/auth/status'
adb -d forward --no-rebind tcp:13000 tcp:3000
```

打开 [USB 原版页面](http://127.0.0.1:13000/)，设置独立管理员密码并启用密码保护。重新检查接口响应，确认 configured 和 password_protection_enabled 均为 true。检查原版「移动数据」开关，首次运行可能改变拨号状态。上游有短信入库后清理基带记录的机制，重要短信请事先备份。

## 构建和部署

电脑准备 Git、Go 1.23 或更新版及 Android platform-tools。项目没有第三方 Go 模块依赖。

```sh
git clone https://github.com/trizomx/SimAdmin-E.git
cd SimAdmin-E
go test ./cmd/...
sh build.sh
file .build/center .build/meter
```

确认两个文件均为 Linux ARM64 可执行程序。以下命令仅用于首次安装。文件写入设备的 /opt/flow410，systemd 单元写入 /etc/systemd/system。已有部署请使用[更新步骤](recovery.md#更新扩展)。

```sh
adb -d shell 'install -d -m 0755 /opt/flow410'
adb -d push .build/center .build/meter deploy/*.service deploy/*.socket deploy/*.sh /opt/flow410/
adb -d shell 'cd /opt/flow410 && chown root:root . ./* && chmod 755 . && chmod 644 ./* && sh install.sh'
adb -d forward --no-rebind tcp:18080 tcp:13080
```

脚本创建 flow410 系统用户，启用两个服务和一个热点 socket。部署过程中不要复制开发目录、密码文件、上游源码或其他设备的数据库。若 ADB 提示端口已占用，请查看 `adb forward --list`，确认指向本机设备后再使用已有转发。

## 验收

1. 打开 [USB 管理中心](http://127.0.0.1:18080/)，用原版密码登录，首页状态栏下方应出现「流量管理」。
2. 手机连棒子热点，访问 [热点入口](http://192.168.69.1/)。在新浏览器中需要重新登录，两个入口的密码相同。
3. 先保留「仅统计」。用手机通过棒子访问少量外网数据，等待约 10 秒，检查下载、上传是否增长。只访问管理页面不会消耗对应的 4G 用量。
4. 用下面的检查命令确认服务已启用。未带登录凭据访问用量接口应返回 401。

```sh
adb -d shell 'systemctl is-enabled center410 flow410 center410-wifi.socket'
adb -d shell 'systemctl is-active center410 flow410 center410-wifi.socket'
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:18080/_410/usage
```

USB 拔插或设备重启后，重新执行端口转发。Mac 可以双击[连接脚本](../连接管理中心.command)。热点管理入口与 USB 转发互相独立。
