# 故障恢复、升级与卸载

[返回首页](../README.md) · [安装与验收](install.md)

下文用「电脑」和「棒子」区分命令运行位置。需要在棒子上操作时，可先在电脑执行 `adb -d shell` 并确认 `id -u` 返回 0。不要公开粘贴含手机号、短信、令牌或标识符的日志。

## 先恢复网络

正常情况下，打开管理中心，取消「达到额度时拦截 4G 流量」并保存。若热点不可用，改用 USB。若页面也打不开，在棒子上执行以下命令。它只清理本扩展拥有的链，保留其他防火墙配置。

```sh
systemctl stop flow410
iptables -t mangle -F FLOW410
ip6tables -t mangle -F FLOW410
```

停止服务本身不会撤销已有规则。若重启服务时仍然超额，会重新拦截。以下可选步骤在停止服务的状态下备份本机状态并关闭保护，保留用量。仅适用于此版本写出的 JSON。

```sh
cd /var/lib/flow410
cp -p usage.json usage.before-recovery.json
sed -i 's/"Enabled":true/"Enabled":false/' usage.json
grep -o '"Enabled":false' usage.json
```

确认看到 `"Enabled":false` 后执行 `systemctl start flow410`。若 JSON 损坏，先从有效备份恢复，避免直接删除用量记录。

## 常见问题

| 现象 | 核查和处理 |
| --- | --- |
| 首页没有流量卡片 | 确认使用热点 80 或 USB 18080 入口。原版 3000 和转发 13000 不含扩展。强制刷新浏览器 |
| 页面提示暂不可用 | 重新登录并确认原版已启用管理员密码保护。检查下方服务状态和日志 |
| 返回 502 | 检查 simadmin 是否在 127.0.0.1:3000 监听，以及 /run/flow410/api.sock 是否存在 |
| 手机无法连接 | 核对 wlan0 地址、热点连接和 80 端口。Mac 的 127.0.0.1 地址不能直接用于手机 |
| 用量为零 | 用 ip route 查看出口是否为 wwan 开头的接口。检查两套 mangle 表的计数、硬件卸载及转发路径 |
| USB 拔插后失效 | 在电脑重新运行连接脚本或 ADB 转发。用 adb forward --list 查看映射 |
| 忘记管理员密码 | 通过可信的本机终端在棒子上运行下方原版重置命令，重置后旧会话失效 |

在棒子上检查状态。

```sh
systemctl is-active simadmin flow410 center410 center410-wifi.socket
journalctl -u flow410 -u center410 -n 30 --no-pager
ss -lnt
ip route show default
iptables-save -c -t mangle | grep FLOW410
ip6tables-save -c -t mangle | grep FLOW410
curl -fsS --unix-socket /run/flow410/api.sock http://localhost/
```

仅忘记密码时使用交互式重置命令。

```sh
cd /opt/simadmin
./simadmin auth reset-password
```

## 更新扩展

原版 OTA 独立进行，不更新本扩展。升级原版前备份原版数据和配置，升级后复查登录状态、流量卡片、保存设置、短信入口和蜂窝拨号。原版页面布局或认证字段改变后，原版入口仍可用于排障。

[无线诊断](wireless.md)需要同时升级两个程序和重启脚本。旧版 usage.json 会被新版自动读取。升级前先备份，回退旧程序会忽略新字段，切勿在多版本间反复切换。升级后请刷新页面并核对月额度、期初用量、重置日和保护开关。测试脚本必须与流量服务版本一致。

仅替换扩展程序时，在电脑仓库根目录执行以下操作。先通过页面关闭拦截。保留上一版文件和本机状态。若新版本涉及 systemd 单元变化，请另外对比部署文件再更新。

```sh
go test ./cmd/...
sh build.sh
adb -d shell 'cp -p /var/lib/flow410/usage.json /var/lib/flow410/usage.before-update.json'
adb -d push deploy/test-net.sh deploy/restart-wifi.sh /opt/flow410/
adb -d shell 'cd /opt/flow410 && chown root:root restart-wifi.sh && chmod 644 restart-wifi.sh'
adb -d push .build/center /opt/flow410/center.new
adb -d push .build/meter /opt/flow410/meter.new
adb -d shell 'set -e; cd /opt/flow410; chmod 755 *.new; cp -p center center.old; cp -p meter meter.old; mv center.new center; mv meter.new meter; systemctl restart flow410 center410; if systemctl is-enabled --quiet center410-wifi.socket; then systemctl start center410-wifi.socket; fi'
```

若沿用默认热点配置，首次升级无线诊断时还要更新下面两个单元，让 wlan0 重建后能重新绑定管理入口。自定义地址请先合并本机修改。仅使用 USB 时跳过这一步。

```sh
adb -d push deploy/center410-wifi.service deploy/center410-wifi.socket /opt/flow410/
adb -d shell 'set -e; cd /opt/flow410; cp center410-wifi.service center410-wifi.socket /etc/systemd/system/; systemctl daemon-reload; systemctl enable center410-wifi.socket; systemctl restart center410-wifi.socket'
```

在棒子上回退程序版本。

```sh
cd /opt/flow410
test -x center.old && test -x meter.old && mv center.old center && mv meter.old meter && systemctl restart flow410 center410
systemctl start center410-wifi.socket
```

## 停用和卸载

先在页面关闭拦截并保存。以下在棒子上执行，仅适用于本项目创建且独占 FLOW410 链的设备。不要在其他程序复用此链时执行。

```sh
systemctl disable --now center410-wifi.socket
systemctl stop center410-wifi.service
systemctl disable --now center410.service flow410.service
for bin in iptables ip6tables; do
  "$bin" -t mangle -D PREROUTING -i wwan+ -j FLOW410
  "$bin" -t mangle -D POSTROUTING -o wwan+ -j FLOW410
  "$bin" -t mangle -F FLOW410
  "$bin" -t mangle -X FLOW410
done
rm -f /etc/systemd/system/center410-wifi.socket /etc/systemd/system/center410-wifi.service
rm -f /etc/systemd/system/center410.service /etc/systemd/system/flow410.service
systemctl daemon-reload
```

上述操作保留原版 SimAdmin、系统账户、/opt/flow410 程序文件与 /var/lib/flow410 状态，便于重新部署。电脑端仅在确认映射属于本设备后执行 `adb -d forward --remove tcp:18080`。
