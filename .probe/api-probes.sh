#!/usr/bin/env bash
# API-observable probe suite for freefall-mgr. Run against a live server on $B.
# All assertions print PASS/FAIL with the observed value.
B=${B:-http://127.0.0.1:17878}
D="$(dirname "$0")"
# Per-OS store dir, mirroring store.go defaultStorePath (os.UserConfigDir).
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*|Windows_NT) CFG="${APPDATA:-$HOME/AppData/Roaming}" ;;
  Darwin)                          CFG="$HOME/Library/Application Support" ;;
  *)                               CFG="${XDG_CONFIG_HOME:-$HOME/.config}" ;;
esac
STOREDIR="$CFG/freefall-mgr"
STORE="$STOREDIR/profiles.json"
pass=0; failn=0
ok(){ pass=$((pass+1)); printf 'PASS  %s\n' "$1"; }
no(){ failn=$((failn+1)); printf 'FAIL  %s\n      observed: %s\n' "$1" "$2"; }
# python3 on macOS/Linux, bare python on Windows; probe for whichever exists.
if [ -z "${PY:-}" ]; then
  if command -v python3 >/dev/null 2>&1; then PY=python3
  elif command -v python >/dev/null 2>&1; then PY=python
  else echo "api-probes: no python3 or python on PATH" >&2; PY=python3; fi
fi
# py reads stdin as utf-8 and prints ascii-safe
py(){ "$PY" -c "$1" 2>&1 | sed 's/[^ -~]/?/g'; }

st(){ curl -s "$B/api/state"; }
code(){ curl -s -o /dev/null -w '%{http_code}' "$@"; }

echo "=== B1  duplicate port: two profiles on the same port ==="
curl -s -o /dev/null -X POST $B/api/profiles --data-binary @"$D/p-unicode.json"   # port 9001
curl -s -o /dev/null -X POST $B/api/profiles --data-binary @"$D/p-dupport.json"   # port 9001
r=$(st | py "
import sys,json;d=json.loads(sys.stdin.buffer.read().decode('utf-8'))
ps=[p['port'] for p in d['profiles']]
print('ports=%s dup=%s' % (ps, ps.count(9001)>1))")
[ "${r#*dup=True}" != "$r" ] && ok "B1 backend accepts duplicate port silently (no rejection, no warning field)" || no "B1" "$r"

echo "=== B2  empty / zero port ==="
curl -s -o /dev/null -X POST $B/api/profiles --data-binary @"$D/p-emptyport.json"
r=$(st | py "
import sys,json;d=json.loads(sys.stdin.buffer.read().decode('utf-8'))
print([p['port'] for p in d['profiles'] if p['port']!=9001])")
[ "$r" = "[8765]" ] && ok "B2 Port:0 is coerced to 8765 by Upsert" || no "B2" "$r"

echo "=== B3  fail() discards its HTTP code (defect 16) ==="
c=$(code -X POST $B/api/profiles --data-binary @"$D/p-emptyname.json")
b=$(curl -s -X POST $B/api/profiles --data-binary @"$D/p-emptyname.json")
[ "$c" = "200" ] && ok "B3 blank-name error returns HTTP $c with body $b" || no "B3 expected 200" "got $c / $b"

echo "=== B4  wrong method on POST-only route ==="
c=$(code $B/api/profiles); b=$(curl -s $B/api/profiles)
[ "$c" = "200" ] && ok "B4 GET /api/profiles returns HTTP $c with body $b" || no "B4 expected 200" "got $c"

echo "=== B5  keys written against the phantom profile '' (defect 6) ==="
printf '%s' '{"profile":"","values":{"OPENAI_API_KEY":"sk-phantom"}}' > "$D/p-phantomkey.json"
curl -s -o /dev/null -X POST $B/api/keys --data-binary @"$D/p-phantomkey.json"
r=$(st | py "
import sys,json;d=json.loads(sys.stdin.buffer.read().decode('utf-8'))
print('empty_key_present=%s keys=%s' % ('' in d['keys'], sorted(d['keys'])))")
[ "${r#*empty_key_present=False}" != "$r" ] && ok "B5 keys[''] is accepted then invisible in state ($r)" || no "B5" "$r"

echo "=== B6  keys on a real profile are name-only ==="
printf '%s' '{"profile":"O'"'"'Brien","values":{"OPENAI_API_KEY":"sk-real"}}' > "$D/p-realkey.json"
curl -s -o /dev/null -X POST $B/api/keys --data-binary @"$D/p-realkey.json"
r=$(st | py "
import sys,json;d=json.loads(sys.stdin.buffer.read().decode('utf-8'))
print(d['keys'].get(\"O'Brien\"))")
[ "$r" = "['OPENAI_API_KEY']" ] && ok "B6 key values never leave the server; only the name is returned" || no "B6" "$r"

echo "=== B7  activate changes S.active (the endpoint the frontend never calls) ==="
curl -s -o /dev/null -X POST "$B/api/activate?name=O'Brien"
r=$(st | py "
import sys,json;d=json.loads(sys.stdin.buffer.read().decode('utf-8'));print(d['active'])")
[ "$r" = "O'Brien" ] && ok "B7 POST /api/activate sets active=O'Brien" || no "B7" "$r"

echo "=== B8  Env is wiped by a save that omits it (defect 5) ==="
printf '%s' '{"Name":"envtest","Provider":"p","Port":9100,"Env":{"FOO":"bar"}}' > "$D/p-env.json"
curl -s -o /dev/null -X POST $B/api/profiles --data-binary @"$D/p-env.json"
before=$(py "print('Env' in open(r'$STORE',encoding='utf-8').read())")
curl -s -o /dev/null -X POST $B/api/profiles --data-binary '{"Name":"envtest","Provider":"p","Port":9100}'
after=$(py "print('Env' in open(r'$STORE',encoding='utf-8').read())")
[ "$before" = "True" ] && [ "$after" = "False" ] && ok "B8 Env present after 1st save, gone after 2nd save that omits it" || no "B8" "before=$before after=$after"

echo "=== B9  base-URL line with an empty key emits invalid TOML (defect 11) ==="
printf '%s' '{"Name":"tomltest","Provider":"p","Port":9101,"BaseURLs":{"":"https://x"}}' > "$D/p-toml.json"
curl -s -o /dev/null -X POST $B/api/profiles --data-binary @"$D/p-toml.json"
curl -s -o /dev/null -X POST $B/api/serve/start
t="$STOREDIR/profile-tomltest.toml"
if [ -f "$t" ]; then
  line=$(py "
import io
ls=[l for l in io.open(r'$t',encoding='utf-8').read().splitlines() if l.startswith(' ')]
print(repr(ls))")
  [ "$line" = "[' = \"https://x\"']" ] && ok "B9 ConfigTOML emits '$line' — a bare-space key, invalid TOML" || no "B9" "$line"
else
  no "B9" "toml file not written"
fi

echo "=== B10 serve/start and run with no profiles ==="
curl -s -o /dev/null -X DELETE "$B/api/profiles?name=O'Brien"
curl -s -o /dev/null -X DELETE "$B/api/profiles?name=envtest"
curl -s -o /dev/null -X DELETE "$B/api/profiles?name=tomltest"
curl -s -o /dev/null -X DELETE "$B/api/profiles?name=重复端口"
curl -s -o /dev/null -X DELETE "$B/api/profiles?name=空端口"
curl -s -o /dev/null -X DELETE "$B/api/profiles?name=x', alert(1), '"
r=$(st | py "
import sys,json;d=json.loads(sys.stdin.buffer.read().decode('utf-8'))
print('profiles=%s active=%r' % (d['profiles'], d['active']))")
[ "$r" = "profiles=[] active=''" ] && ok "B10 deleting the last profile leaves profiles=[] and active=''" || no "B10" "$r"
c=$(code -X POST $B/api/serve/start --data-binary '{}')
b=$(curl -s -X POST $B/api/serve/start --data-binary '{}')
[ "$c" = "200" ] && ok "B11 serve/start with no profiles -> HTTP $c body $b" || no "B11" "$c"
c=$(code -X POST $B/api/run --data-binary '{"text":"  ","live":false}')
b=$(curl -s -X POST $B/api/run --data-binary '{"text":"  ","live":false}')
[ "$c" = "200" ] && ok "B12 run with blank text -> HTTP $c body $b" || no "B12" "$c"

echo
echo "=== TOTAL: $pass passed, $failn failed ==="