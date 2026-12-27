#!/bin/zsh
set -eu
adb="${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/adb"
[[ -x "$adb" ]] || adb="$(command -v adb)"
"$adb" -d shell 'test -x /opt/flow410/center' || { echo '请连接已部署管理中心的棒子'; exit 1; }
if ! "$adb" forward --list | grep -q ' tcp:18080 tcp:13080'; then
 "$adb" -d forward --no-rebind tcp:18080 tcp:13080
fi
open 'http://127.0.0.1:18080/'
