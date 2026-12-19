#!/bin/sh
# old-gangster brain launcher: runs the freefall repo's venv instead of an
# installed Freefall.app. Use with freefall-mgr -old-gangster (or -brain here).
exec "$HOME/projects/freefall/.venv/bin/python" -m freefall.cli serve "$@"