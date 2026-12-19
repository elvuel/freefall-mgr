#!/bin/sh
# Prepare a Mac for freefall-mgr. Idempotent; safe to re-run.
#   ./prepare-mac.sh        normal Mac (macOS 14+, installed app path)
#   ./prepare-mac.sh --old  old-gangster Mac: also build a freefall checkout + venv
set -e
OLD=0
[ "$1" = "--old" ] && OLD=1

echo "arch:    $(uname -m)"
echo "macOS:   $(sw_vers -productVersion)"
command -v go >/dev/null 2>&1 || { echo "缺 go：先装 Go 工具链"; exit 1; }
echo "go:      $(go version | awk '{print $3}')"
if command -v swift >/dev/null 2>&1; then
  echo "swift:   $(swift --version 2>/dev/null | head -1)"
else
  echo "swift:   缺（仅老 Mac 自-build client 需要）"
fi

if [ "$OLD" = 1 ]; then
  REPO=${FREEFALL_REPO:-$HOME/projects/freefall}
  if [ ! -d "$REPO/.git" ]; then
    echo "clone elvuel/freefall (og) -> $REPO"
    git clone -b og https://github.com/elvuel/freefall.git "$REPO"
  fi
  if [ ! -x "$REPO/.venv/bin/python" ]; then
    echo "create venv + install freefall"
    python3 -m venv "$REPO/.venv"
    "$REPO/.venv/bin/pip" install -e "$REPO"
  fi
  echo "venv:    $REPO/.venv"
  echo "提醒：跑前 caffeinate -u；TCC 授 Screen Recording + Accessibility 给宿主 app"
fi
echo "OK"