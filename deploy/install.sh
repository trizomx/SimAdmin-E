#!/bin/sh
set -eu
cd /opt/flow410
id flow410 >/dev/null 2>&1 || useradd -r -U -M -s /usr/sbin/nologin flow410
chmod 755 . center meter
chown root:root . center meter restart-wifi.sh
chmod 644 *.service *.socket restart-wifi.sh
cp *.service *.socket /etc/systemd/system/
systemctl daemon-reload
systemctl enable flow410.service center410.service center410-wifi.socket
systemctl restart flow410 center410 center410-wifi.socket
sleep 2
systemctl is-active flow410 center410 center410-wifi.socket
curl -fsS --unix-socket /run/flow410/api.sock http://localhost/
