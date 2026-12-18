#!/usr/bin/env bash
# Clean-state runner: restart the server, clear the store, run both suites.
# Portable across Windows (Git-bash/MSYS), macOS and Linux.
set -u
cd "$(dirname "$0")/.." || exit 1

# --- per-OS resolution, mirroring store.go defaultStorePath (os.UserConfigDir) --
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*|Windows_NT) WIN=1; EXT=.exe; CFG="${APPDATA:-$HOME/AppData/Roaming}" ;;
  Darwin)                          WIN=0; EXT=;     CFG="$HOME/Library/Application Support" ;;
  *)                               WIN=0; EXT=;     CFG="${XDG_CONFIG_HOME:-$HOME/.config}" ;;
esac
STOREDIR="$CFG/freefall-mgr"
# The binary is freefall-mgr.exe on Windows and freefall-mgr elsewhere; $MGR overrides.
MGR=${MGR:-./freefall-mgr$EXT}
PORT=${PORT:-17878}
URL="http://127.0.0.1:$PORT"

# macOS/Linux ship python3 and no bare python; Windows ships python. Probe for one.
if [ -z "${PY:-}" ]; then
  if command -v python3 >/dev/null 2>&1; then PY=python3
  elif command -v python >/dev/null 2>&1; then PY=python
  else echo "run-all: no python3 or python on PATH" >&2; exit 1; fi
fi

# Kill whatever already holds the port, then track our own pid so the trap can
# never leak the server this script started.
kill_stale(){
  if [ "$WIN" = 1 ]; then taskkill //F //IM "freefall-mgr$EXT" >/dev/null 2>&1
  else pkill -f "freefall-mgr$EXT" >/dev/null 2>&1; fi
}
SRV=
stop_srv(){ [ -n "$SRV" ] && kill "$SRV" 2>/dev/null; SRV=; }
trap 'stop_srv' EXIT
trap 'stop_srv; exit 130' INT TERM
trap 'stop_srv; exit 143' HUP

clear_store(){ rm -f "$STOREDIR/profiles.json" "$STOREDIR"/profile-*.toml; }

start_srv(){
  kill_stale; sleep 1; clear_store
  "$MGR" -addr "127.0.0.1:$PORT" -open=false >/dev/null 2>&1 &
  SRV=$!
  # Readiness must prove OUR process is answering, not a stale one on the port:
  # the spawned pid has to still be around and the body has to be this app's
  # /api/state (only freefall-mgr returns storePath).
  for _ in $(seq 1 15); do
    kill -0 "$SRV" 2>/dev/null || { echo "run-all: server pid $SRV exited early" >&2; return 1; }
    body=$(curl -s -m 2 "$URL/api/state" 2>/dev/null)
    case "$body" in *'"storePath"'*) return 0 ;; esac
    sleep 1
  done
  echo "run-all: server never became ready on $URL" >&2
  return 1
}

echo "########## API suite ##########"
start_srv || exit 1
"$PY" -I .probe/probe.py; api=$?
stop_srv
echo
echo "########## UI harness ##########"
start_srv || exit 1
node .probe/ui-harness.mjs; ui=$?
stop_srv
echo
echo "api exit=$api  ui exit=$ui"
exit $((api + ui))