#!/bin/sh
set -eu
if [ "$(readlink /proc/self/ns/net)" = "$(readlink /proc/1/ns/net)" ]; then
  echo 'Refusing to run on the host network. Use unshare -n sh /opt/flow410/test-net.sh' >&2
  exit 1
fi
cd "$(mktemp -d)"
export FLOW_SOCKET="$PWD/check.sock"
ip link set lo name wwanTest
ip link set wwanTest up
/opt/flow410/meter & pid=$!
trap 'kill "$pid" 2>/dev/null || :; wait "$pid" || :; rm -f usage.json check.sock; rmdir "$PWD"' EXIT
sleep 1
post(){ curl -fsS --unix-socket "$FLOW_SOCKET" -d '{"Limit":100,"Offset":0,"Enabled":'$1',"Day":1,"Warn":80}' http://localhost/; }
post true
ping -c1 -W1 127.0.0.1 >/dev/null
ping -6 -c1 -W1 ::1 >/dev/null
sleep 4
curl -fsS --unix-socket "$FLOW_SOCKET" http://localhost/ | grep '"Blocked":true'
if ping -c1 -W1 127.0.0.1 >/dev/null || ping -6 -c1 -W1 ::1 >/dev/null; then exit 1; fi
post false
ping -c1 -W1 127.0.0.1 >/dev/null
ping -6 -c1 -W1 ::1 >/dev/null
echo 'IPv4 + IPv6 block and release passed'
