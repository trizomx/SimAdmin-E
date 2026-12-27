# 温度面板显示「暂无数据」

[返回首页](../README.md) · [原版采集代码](../upstream/SimAdmin/backend/src/handlers.rs)

SimAdmin 从系统的 thermal 和 hwmon 读取温度。若这两处都没有温度节点，网页无法给出实际温度。没有读数不代表温度为零，也不能据此判断设备是否过热。

## 在设备上检查

以下为只读命令。先通过 USB 或 SSH 进入设备。

```sh
ls -l /sys/class/thermal /sys/class/hwmon
for f in /sys/class/thermal/thermal_zone*/temp /sys/class/hwmon/hwmon*/temp*_input; do
  if test -r "$f"; then echo "$f"; cat "$f"; fi
done
ls -ld /sys/bus/platform/devices/*thermal-sensor*/driver
zcat /proc/config.gz | grep -Ei 'TSENS|QCOM.*THERM|THERM.*QCOM'
```

本次 MSM8916、Debian 12、6.4.0-rc4 定制内核的实测结果如下。

| 检查项 | 结果 |
| --- | --- |
| 设备树 | 描述了 CPU、GPU、基带等温区，传感器兼容项含 qcom,msm8916-tsens |
| 平台设备 | 4a9000.thermal-sensor 存在，未发现绑定的 driver 链接 |
| thermal | 仅 cooling_device0，类型为 cpufreq-cpu0，表示调频散热设备 |
| hwmon | 未发现 temp 输入 |
| 结论 | 原版界面有温度功能，当前内核没有向它提供读数 |

如需启用，应先取得与当前内核和硬件匹配的驱动、设备树及可恢复的原始镜像，验证传感器绑定和原始值，再检查网页。其他固件的结果可能不同。本扩展不更改内核或温控策略，也不会用 CPU 占用率估算温度。
