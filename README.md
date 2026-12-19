# freefall-mgr

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go)
![deps](https://img.shields.io/badge/deps-none-555?style=flat)
![freefall](https://img.shields.io/badge/freefall-0.2.0%20~%200.3.0-4A90D9?style=flat)
![license](https://img.shields.io/badge/license-MIT-green?style=flat)
![stars](https://img.shields.io/github/stars/elvuel/freefall-mgr?style=flat)
![last commit](https://img.shields.io/github/last-commit/elvuel/freefall-mgr?style=flat)

> Built on **freefall 0.2.0 ~ 0.3.0 (Windows / macOS)**. This is a toy: a way to feel out
> freefall, not a product. May freefall keep getting better.
> 基于 **freefall 0.2.0 ~ 0.3.0（Windows）**。纯粹是体验 freefall 的玩具工程，不是产品；希望 freefall 越来越好。

Local control panel for Freefall: start and stop multiple brains, switch agent
config profiles, fire one-shot tasks or a sequential queue. Single binary, no
external dependencies, binds 127.0.0.1 by default.

```
go build -o freefall-mgr .    # on Windows: -o freefall-mgr.exe
./freefall-mgr                # opens http://127.0.0.1:7878
```

Flags: `-addr` listen address, `-brain` / `-client` to point at the two
executables, `-open=false` to skip the browser. Reproduction and structure:
[docs/REPRODUCE.md](docs/REPRODUCE.md). 中文版：[README.zh.md](README.zh.md).

`-old-gangster` is the old-Mac special case (macOS 13 / x86_64 / Swift 5.8): the
brain becomes [scripts/dev-brain.sh](scripts/dev-brain.sh), which runs the
freefall repo's venv, instead of an installed Freefall.app. A normal Mac leaves
the flag off and picks up the installed app as usual; Windows is unaffected.

`-freefall-repo <path>` says where that checkout lives; the launcher reads
`FREEFALL_VENV`, then `FREEFALL_REPO`, then `$HOME/projects/freefall`. Point it
at any clone of `elvuel/freefall` (branch `og`) when it is not in the default
place. Why the branch and the whole old-Mac effort exists:
[docs/og-branch-old-mac.md](docs/og-branch-old-mac.md).

Full per-OS operations manual (quick start, prepare scripts, flags, modes, TCC,
troubleshooting): [docs/OPERATIONS.md](docs/OPERATIONS.md).
中文版：[docs/OPERATIONS.zh.md](docs/OPERATIONS.zh.md).

## Two executables, not one

Freefall installs two programs per platform and they are easy to confuse:

| | Windows | macOS | what it is |
|---|---|---|---|
| brain | `<install>/freefall-brain.cmd` | installed Freefall.app, or the repo venv on old-gangster | bundled python runs `-m freefall.cli serve`, listens on ws |
| client | `<install>/bin/freefall-windows.exe` | `freefall-client` (swift build product) | captures screens, reads accessibility, injects input |

`freefall-brain.cmd` already appends `serve`, so never pass `serve` yourself.
The client is not the brain: it connects to a running brain, so **a brain must
be up before a one-shot task**. Both paths are auto-detected, PATH is the
fallback.

## The UI

- **Left column**: profiles + the brain list. The list shows only **running**
  brains, each row with its `bn-N` handle, random display name, port and stop.
- **Body**: import, agent config (profile form), launch pad, log (sectioned per
  brain), run queue.
- **Launch row**: mode (dry-run / background / drive), bind app, turns, seconds
  budget, brain picker — each with a label and a tip icon.
- **Queue**: one task per line, run in order; failed lines (task stopped /
  ok=false / bad_command) retry up to 3 times.
- **Log**: copy and clear buttons sit above the log box.

## Config splits in two

- **Profiles** (provider / decider / stt / base url override) live in
  `<config dir>/freefall-mgr/profiles.json`; at start each is written to a
  per-profile TOML passed to freefall via `--config`.
- **API keys never enter that file.** Freefall's design reads keys from env at
  call time and never stores them, so this program keeps them in memory only
  and injects them into the child env at spawn. **Restarting freefall-mgr
  means refilling**, switching profiles likewise.

Common variable names: `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`,
`GEMINI_API_KEY`, `OPENROUTER_API_KEY`, `DEEPSEEK_API_KEY`.

Brain env is assembled by `Env(p)`: the profile's key injected per vendor,
`PYTHONIOENCODING=utf-8`, `FREEFALL_MAX_TURNS` (profile value, default 100;
background mode natively allows only 6), and `.ffpatch` when present.

## Readiness

Readiness is not "the process is alive": we wait for the brain to print
`brain listening on ws://...`. The difference matters when start is slow.

## API

`GET /api/state`, `POST /api/profiles`, `DELETE /api/profiles?name=`,
`POST /api/activate?name=`, `POST /api/keys`, `POST /api/serve/start?name=&port=`,
`POST /api/serve/stop`, `POST /api/run`, `POST /api/run/stop`,
`POST /api/log/clear`, `GET /api/import`. Full documentation with examples,
parameters and constraints: [docs/API.md](docs/API.md).

## Binding model: brain vs run

- brain = a planning service, bound to no app.
- run (task) = one client process with one `--private` (or none).
- one brain can carry many runs, each bound to its own app.

A side mechanism not to confuse: the owner token at
[server/__init__.py:129](../freefall/src/freefall/server/__init__.py#L129) — a
brain started by an app serves only that app. That is brain-level binding;
`--private` is run-level. This manager uses the latter (manual brains + per-run
private).

## Children die with the manager

On exit the manager takes its brains and runs with it, four paths:

1. signal (Ctrl-C / SIGTERM) → `Shutdown`.
2. console close (CTRL_CLOSE_EVENT) → the `SetConsoleCtrlHandler` registered in
   [ctrl_windows.go](ctrl_windows.go); os/signal does not deliver this.
3. any normal return from main → `defer shutdown()`.
4. **hard kill** (Task Manager, no event) → watchdog: each brain start spawns a
   copy of self (`-watchdog <manager pid> <port>`) which waits for the manager
   handle to close, then `taskkill /F` the LISTENING pid on that port.

Path 4 avoids Job Objects: `SetInformationJobObject` returns
`ERROR_BAD_LENGTH` for classes 2 and 9 here, so it was dropped.

## Decider: the judgment gate, not the planner

While a task runs, the brain asks bounded, typed questions per step (confirm?
which option? risk score) and the decider answers them (freefall
`decide/base.py`: "bounded, typed judgments answered by a fast backend"). The
commands themselves come from the brain loop + provider; the decider only owns
the judgment points.

- **local** (`decide/local.py`): offline regex heuristics, no network, instant,
  deliberately conservative. A risk word list (send/delete/pay/password…) plus
  a command word list (open/type/write/click…); a hit means confirm or deny.
  Also the fallback when no decider key is set or a remote decider times out.
- **openai** (`decide/openai_decisions.py`): one provider Decisions API call per
  observation, the model answers the gate.
- **structured:<vendor>**: any provider's structured output answers the gate.

Why they differ in practice: local's conservative regex treats ordinary verbs
like open/write/save as confirm-or-deny targets, so a task dies at its first
command; a model gate lets multi-step sequences finish (local stops at command
1 vs openai runs 8). So local = conservative, fast, offline, easy to
over-kill; model gate = multi-step works, but needs a provider and one extra
call per round.

**Blank fallback**: with an empty profile decider, StartServe falls back to
`structured:<that profile's provider>` (freefall `decide/structured.py`
instantiates the provider from the whole string after the first colon), so gate
questions go to your own provider with no extra key. An explicit decider wins.

## Patch mechanism and the troubleshooting chain

Brain-side fixes live in `.ffpatch/` next to the exe (a writable copy of the
installed package). Since 0.3.0 the bundled python ships a `python313._pth`,
which puts the interpreter in isolated mode and ignores `PYTHONPATH`, so the
manager no longer relies on it: when `.ffpatch` exists it spawns the bundled
`brain/python/python.exe` with a `-c` bootstrap that inserts `.ffpatch` at the
front of `sys.path` and runs `freefall.cli` with `serve` appended explicitly.
After elevation the copy can be promoted over site-packages and the patch
retires. **After editing .ffpatch delete every `__pycache__` under it**,
or stale pyc silently wins. Currently carried: the gate skips the "focused
element is unknown" floor in mutating mode, and `FAST_VERBS` includes `type`;
the `CMD`/`GATE`/`DENIED` stderr traces in dispatch/gate are diagnostics.

The full chase for a failing open/write/save run, in order:

1. **stale pyc**: see above, first suspect when a patch does not take.
2. **gate floor**: in background (mutating) `type` was floored to confirm and
   the headless client denies every confirm → brain stops, type never reaches
   the client. Patched as above.
3. **max_turns**: background allows 6 turns by default, too few for a save
   sequence; now per-profile, default 100.
4. **encoding**: brain is python and stdout follows the console code page
   (zh Windows = GBK), mixing invalid UTF-8 into logs. Env adds
   `PYTHONIOENCODING=utf-8`; the pump runs `strings.ToValidUTF8` before storing
   so state stays valid JSON.
5. **client `--yes`**: present in source (auto-approve confirms) but the
   installed binary predates it and rustc crashes on this box
   (STATUS_ACCESS_VIOLATION), so it is not enabled; the manager does not pass
   it.

## Known edges

- The run mode select maps to the client's `--mode`: dry-run / background /
  drive. Drive needs the app's consent flow, which the headless client lacks,
  so drive fails here with "drive mode needs the app's consent flow".
- `background` acts on one bound app: the run's `private` field maps to the
  client's `--private`. Without it every acting line returns `no_target_app`.
  The bound app must be **already open** before the task (the client enumerates
  windows; packaged Notepad creates its window slowly, so running right after
  `Start-Process` reports "no visible window"); the manager now launches it and
  brings it to the front first.
- `background` on Windows refuses **modifier shortcuts** (`bad_command:
  shortcuts with modifiers need drive mode on Windows`). If the planner picks
  Ctrl/Win combos the task cannot finish; use dry-run, or write the task text
  more concretely (the manager's background constraint already forbids them).
- A crashed brain leaves its serve field null; nothing restarts it.
- Default bind is 127.0.0.1; `-addr 0.0.0.0:7878` binds every NIC but has
  **no auth** — a warning prints at start and the browser still opens on
  loopback. Do not expose it to an untrusted network.