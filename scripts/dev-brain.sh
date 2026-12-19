#!/bin/sh
# old-gangster brain launcher: runs a freefall checkout's venv instead of an
# installed Freefall.app. The checkout can live anywhere, so the interpreter is
# resolved in this order:
#   FREEFALL_VENV  an explicit python binary
#   FREEFALL_REPO  a freefall checkout; its .venv is used
#   $HOME/projects/freefall  the default clone location
exec "${FREEFALL_VENV:-${FREEFALL_REPO:-$HOME/projects/freefall}/.venv/bin/python}" -m freefall.cli serve "$@"