#!/bin/sh
# Only touch the preconfigured hotspot. Do not reset the modem or network manager.
set -eu
export LC_ALL=C
[ "$(nmcli -g GENERAL.CONNECTION dev show wlan0)" = wifi ]
[ "$(nmcli -g 802-11-wireless.mode con show wifi)" = ap ]
[ -d /sys/module/wcn36xx ]
for attempt in 1 2 3 4 5; do
  case "$(systemctl is-active wcn-watchdog.service || true)" in
    activating|active) sleep 1 ;;
    *) break ;;
  esac
done
case "$(systemctl is-active wcn-watchdog.service || true)" in
  activating|active) echo 'watchdog busy' >&2; exit 1 ;;
esac
recover(){
  modprobe wcn36xx || :
  nmcli -w 15 con up wifi ifname wlan0 || :
}
trap recover EXIT
nmcli -w 8 con down wifi
sleep 2
modprobe -r wcn36xx
sleep 3
modprobe wcn36xx
sleep 8
nmcli -w 18 con up wifi ifname wlan0
trap - EXIT
sleep 2
iw dev wlan0 info | grep -q 'type AP'
iw dev wlan0 set txpower fixed 1600 || :
if systemctl is-enabled --quiet center410-wifi.socket; then systemctl restart center410-wifi.socket; fi
if systemctl is-enabled --quiet simadmin-wifi.socket; then systemctl restart simadmin-wifi.socket; fi
