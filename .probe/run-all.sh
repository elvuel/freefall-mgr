#!/usr/bin/env bash
# Clean-state runner: restart the server, clear the store, run both suites.
cd "$(dirname "$0")/.." || exit 1
taskkill //F //IM freefall-mgr.exe >/dev/null 2>&1
rm -f "$APPDATA/freefall-mgr/profiles.json" "$APPDATA/freefall-mgr"/profile-*.toml
sleep 1
./freefall-mgr.exe -addr 127.0.0.1:17878 -open=false >/dev/null 2>&1 &
for i in $(seq 1 15); do curl -s -o /dev/null http://127.0.0.1:17878/api/state && break; sleep 1; done
echo "########## API suite ##########"
python -I .probe/probe.py; api=$?
echo
echo "########## UI harness ##########"
taskkill //F //IM freefall-mgr.exe >/dev/null 2>&1
rm -f "$APPDATA/freefall-mgr/profiles.json" "$APPDATA/freefall-mgr"/profile-*.toml
sleep 1
./freefall-mgr.exe -addr 127.0.0.1:17878 -open=false >/dev/null 2>&1 &
for i in $(seq 1 15); do curl -s -o /dev/null http://127.0.0.1:17878/api/state && break; sleep 1; done
node .probe/ui-harness.mjs; ui=$?
echo
echo "api exit=$api  ui exit=$ui"
exit $((api + ui))