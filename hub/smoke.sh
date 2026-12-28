#!/bin/bash
set -euo pipefail
binary=$(realpath "$1")
shift
testdir=$(mktemp -d)
pid=
cleanup(){ if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi; rm -rf "$testdir"; }
trap cleanup EXIT
# Run the actual binary, optionally through ARMv6 CPU emulation.
ITZSTATS_HUB=true ITZSTATS_PASSWORD=SmokeTestPassword1234 ITZSTATS_DATA="$testdir/data" ITZSTATS_LISTEN=127.0.0.1:18765 GOMEMLIMIT=240MiB "$@" "$binary" >"$testdir/log" 2>&1 &
pid=$!
for i in {1..45}; do
 if curl --noproxy '*' -kfsS -u itzstats:SmokeTestPassword1234 https://127.0.0.1:18765/ >"$testdir/page"; then break; fi
 if ! kill -0 "$pid" 2>/dev/null; then cat "$testdir/log"; exit 1; fi
 sleep 1
done
grep -q 'Hub-Beta' "$testdir/page"
# Password protection, HTTPS, and existing session-protected write API.
[[ $(curl --noproxy '*' -ks -o /dev/null -w '%{http_code}' https://127.0.0.1:18765/) == 401 ]]
token=$(python3 - "$testdir/page" <<'PY'
import re,sys
s=open(sys.argv[1]).read()
# PAGE substitution embeds a 64-digit CSRF token in the X-ItzStats-Token header.
m=re.search(r"['\"]X-ItzStats-Token['\"]\s*:\s*['\"]([a-f0-9]{64})['\"]",s)
if not m:
 m=re.search(r"(?:const|let|var)\s+\w+\s*=\s*['\"]([a-f0-9]{64})['\"]",s)
assert m, "No session token found"
print(m.group(1))
PY
)
call(){ curl --noproxy '*' -kfsS -u itzstats:SmokeTestPassword1234 -H "X-ItzStats-Token: $token" -H 'Content-Type: application/json' --data "$1" https://127.0.0.1:18765/api; }
call '{"Op":"status"}' > "$testdir/status"
python3 -c 'import json,sys;r=json.load(open(sys.argv[1]));assert r["value"]["platform"]=="Hub" and not r.get("error")' "$testdir/status"
call '{"Op":"syncCode"}' | python3 -c 'import json,re,sys; assert re.fullmatch(r"itz1\.[a-f0-9]{64}\.[a-f0-9]{64}", json.load(sys.stdin)["value"])'
# Verify a real write, followed by a read, not only the screen.
call '{"Op":"uiSettingsSave","Data":{"Secret":"{\"Theme\":\"dark\",\"Expanded\":true}"}}' | python3 -c 'import json,sys;r=json.load(sys.stdin);assert not r.get("error"),r'
call '{"Op":"uiSettings"}' | python3 -c 'import json,sys;assert json.load(sys.stdin)["value"]["Theme"]=="dark"'
grep -q 'itzStats Hub Zertifikat SHA256:' "$testdir/log"
echo 'Hub HTTPS login, statistics, Windows pairing and persistent settings verified.'
