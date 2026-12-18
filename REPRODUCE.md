# freefall-mgr reproduction guide

For someone rebuilding this tool from scratch. It records how the thing was
built, not the debug detours along the way. 中文版：[REPRODUCE.zh.md](REPRODUCE.zh.md).

## 0. What it is

A single-binary Go manager (module `ffmgr`, no external deps) serving a web
page on 127.0.0.1: start and stop multiple freefall brains, switch agent config
profiles, fire one-shot tasks or a sequential queue. It ships no brain/client
of its own; it launches the installed freefall's `freefall-brain.cmd` and
`bin/freefall-windows.exe` and folds their stdout/stderr into the web log.

## 1. Skeleton (in build order)

1. `go.mod` + `main.go`: HTTP server, flags `-addr` (default 127.0.0.1:7878),
   `-open`, `-client` (override the client binary), `-watchdog <pid> <port>`
   (see §3).
2. `store.go`: `Profile{Name,Provider,Decider,STT,Port,BaseURL,Key,Env,KeyVendors,MaxTurns}`
   stored at `<config dir>/freefall-mgr/profiles.json` (0600); `Env(p)` builds
   the brain env: profile key injected per vendor, `PYTHONIOENCODING=utf-8`,
   `FREEFALL_MAX_TURNS` (profile value, default 100), plus the §2 `.ffpatch`
   injection.
3. `proc.go`: `Proc` carries `id` (bn-N), `display` (random adjective+animal,
   `names.go`), `port`, `label`; `StartServe` spawns one brain per call and a
   watchdog; `StartRun` appends constraint suffixes to live tasks (no modifier
   shortcuts, must click confirm/save), and falls back to
   `structured:<provider>` when the decider is blank.
4. `api.go`: `/api/state`, `/api/profiles`, `/api/run`,
   `/api/serve/start?name=&port=`, `/api/serve/stop`, `/api/activate`,
   `/api/import`, `/api/keys`, `/api/log/clear`. **The port is a start
   argument, not a profile field.**
5. `watchdog.go`: a second instance waits on the manager process handle, then
   netstats the port for the LISTENING pid and taskkills it, so a hard-killed
   manager takes its brains with it.
6. `web/index.html`: single-file vanilla JS. Left column = profiles + brain
   list (running brains only, with id/name/port/stop); main column = import,
   agent config, launch pad, log (sectioned per brain), queue. UI carries a
   zh/en dictionary and a dark/light theme, both persisted.
7. `import.go` / `find_bin.go` / `open_browser.go` / `ctrl_*.go`: codex config
   import, binary location, browser open, console-close hook.

## 2. Where .ffpatch comes from (the point)

The brain is an installed python package under
`<install>/…/site-packages/freefall`, **not writable without elevation**; we
must change it (gate fast path, floor logic) without waiting for admin. So:

- copy the whole package to `.ffpatch/freefall/` next to the exe (~2.5M);
- `Env(p)` appends `PYTHONPATH=<exeDir>/.ffpatch` when the dir exists, so
  python imports it first and the install stays untouched;
- every brain-side patch lives only in .ffpatch; after elevation the copy can
  be promoted over site-packages and the patch retires.

**Trap**: the copy carries old `__pycache__`, python trusts the stale pyc and
the patch silently does nothing. After editing .ffpatch run
`find .ffpatch -name __pycache__ -exec rm -rf {} +`.

Patches currently carried: `safety/gate.py` skips the "focused element is
unknown" floor in mutating mode and `FAST_VERBS` includes `type`; `PATCHED *`
markers in `__init__/cli/dispatch`; `GATE/CMD/DENIED` stderr traces in
gate/dispatch (diagnostics).

## 3. Reproduction steps

1. `go build -o freefall-mgr .` (on Windows: `-o freefall-mgr.exe`).
2. `./freefall-mgr` (opens the browser; or `-open=false`).
3. In the web UI create a profile: Provider `openai-compatible:unbound`,
   Decider blank, Base URL and key your own proxy, turns blank (default 100);
   save.
4. Launch pad: pick mode background, bind app, set the seconds budget if the
   task is slow → start a brain from the profile row → bn-N appears on the wall.
5. Run row: type the task → Run; or fill the queue (one task per line) and
   press Run queue.
6. Verify the artifact on disk (e.g. a desktop txt) to close the loop.

Test entry points: `.probe/run-all.sh` (probe.py 16 + ui-harness 26),
`node browser.mjs` (10), `node demo.mjs` (clicks the web UI step by step),
`node queue.mjs` (queue), `node shots.mjs` (screenshots into a GIF).

## 4. PRD rules (distilled)

These are the requirements behind every structural decision above; verify
against them when reproducing:

- **R1 many brains at once**: any number of brains concurrently, each with its
  own process, port and log; no preemption between them.
- **R2 brain identity**: every brain shows a unique `bn-N` handle + a random
  human-friendly name (adjective+animal) + its port, all three together.
- **R3 left-column semantics**: the brain list shows **running** brains only,
  not every profile; profiles live in the profiles panel.
- **R4 layout contract**: profiles + brain list in the left column; agent
  config / launch / log stay in the main column.
- **R5 per-brain log**: output sectioned per brain, labelled id/name/port.
- **R6 control and hard kill**: per-brain start/stop; when the manager is hard
  killed the watchdog takes the brains by port, no orphans.
- **R7 port ownership**: the serve port is a brain start argument (launch
  panel), not a profile field.
- **R8 task shapes**: one-shot task + sequential queue (one task per line,
  failed lines retry up to 3 times).
- **R9 decider semantics**: the judgment gate (confirm/choice/score), not the
  planner; blank falls back to `structured:<provider>`.
- **R10 adjustable turns**: per-task max turns, default 100 (background
  natively allows 6).
- **R11 patch mechanism**: brain-side changes go through `.ffpatch` shadowing
  the install, promotable after elevation; purge `__pycache__` after edits.
- **R12 encoding contract**: brain stdout forced to utf-8, invalid UTF-8
  purified before storage, state must stay valid JSON.
- **R13 safety edges**: default bind 127.0.0.1; `-addr 0.0.0.0:` binds every
  NIC but with no auth (warning at start); only processes we started are
  stopped (by pid/port); keys stored 0600.
- **R14 task constraint injection**: live tasks get an automatic suffix
  ("no modifier shortcuts / must click confirm-save"), else the planner picks
  modifiers and gets denied.
- **R15 run budget and mode**: the client's wait budget (`--seconds`, default
  90) and mode (dry-run/background/drive) are per-run, not fixed.