# freefall-mgr 0.3.0 operations manual

For three kinds of machine: Windows, a normal Mac (macOS 14+ / arm64), and the old
Mac (old-gangster: macOS 13 / x86_64 / Swift 5.8). Concepts, quick start, prepare
scripts, detailed notes and troubleshooting are all in this one file.
中文版：[OPERATIONS.zh.md](OPERATIONS.zh.md).

---

## 1. Two executables, do not confuse them

freefall installs two programs and freefall-mgr manages them:

| role | Windows | macOS | what it does |
|---|---|---|---|
| brain | `freefall-brain.cmd` | installed app or venv launcher | Python, `-m freefall.cli serve`, listens on ws, plans |
| client | `freefall-windows.exe` | `freefall-client` (Swift) | native; captures screen, injects input, connects to a brain |

The brain must be up before a client can connect and execute. Not the reverse.

---

## 2. Quick start

### 2.1 Windows

```powershell
.\scripts\prepare-windows.ps1
go build -o freefall-mgr.exe .
.\freefall-mgr.exe
```

The browser opens `http://127.0.0.1:7878`.

### 2.2 Normal Mac (macOS 14+)

```sh
./scripts/prepare-mac.sh
go build -o freefall-mgr .
./freefall-mgr
```

Without `-old-gangster` the brain comes from the installed Freefall.app (installDirs win).

### 2.3 Old Mac (old-gangster)

```sh
./scripts/prepare-mac.sh --old
go build -o freefall-mgr .
./freefall-mgr -old-gangster -freefall-repo ~/my/freefall
```

`-old-gangster` may be omitted: environment detection (darwin + x86_64 + macOS 13)
turns it on by default. `-freefall-repo` points at any clone of `elvuel/freefall`
(branch `og`); unset uses `$HOME/projects/freefall`.

---

## 3. Prepare scripts

| script | platform | does |
|---|---|---|
| `scripts/prepare-mac.sh` | macOS | checks arch / macOS / swift / go; with `--old` builds a freefall checkout + venv |
| `scripts/prepare-windows.ps1` | Windows | checks go / python; confirms a freefall install or checkout |

Both are idempotent.

---

## 4. Build

```sh
go build -o freefall-mgr .        # macOS / Linux
go build -o freefall-mgr.exe .    # Windows
```

`web/` is go:embed: **changing index.html requires a rebuild**, a restart is not enough.

The old Mac additionally needs a Swift 5.8+ toolchain (Xcode 14.3 is enough) and a
freefall checkout whose `app/` builds `freefall-client` with `swift build -c release`.

---

## 5. Running and flags

```
-addr            listen address, default 127.0.0.1:7878
-brain           brain launcher path (auto-found if empty)
-client          native client path (auto-found if empty)
-open=false      do not open the browser
-old-gangster    old-Mac special case: brain from the repo venv launcher
-freefall-repo   where that checkout lives (venv source for old-gangster)
-watchdog <pid>  watchdog: when that pid dies, kill the brain on the port
```

Binding `0.0.0.0` logs a no-auth warning; the browser still opens on loopback.

---

## 6. Profiles / keys / provider

The left column holds profiles: name, provider (`vendor:model`), decider, port,
base_url, key, drive.

- The provider's vendor picks the implementation; base_url is a single override
  attached to the vendor named by the provider string.
- openai-compatible builds `{base_url}/chat/completions`, so base_url **must include `/v1`**.
- The key is mirrored under the vendor in Store.Keys and injected by Env.
- An empty decider falls back to the profile's own provider via the structured decider.
- `drive: true` writes `drive_allowed = true`, letting clients other than the starting
  app ask for Drive.

---

## 7. Run modes

| mode | behaviour |
|---|---|
| dry-run | plans but injects nothing |
| background | one bound app, no modifier-key shortcuts, coordinate clicks |
| drive | real mouse and keyboard; needs drive consent |

With a bound app (private) the client captures only that app's windows.

---

## 8. The old-gangster special case

- Detection: darwin + x86_64 + `sw_vers` 13.x defaults the selector on.
- The header checkbox mirrors and flips it (`POST /api/old-gangster`), swapping the
  brain launcher with it.
- Launcher resolution: `FREEFALL_VENV` then `FREEFALL_REPO` then `$HOME/projects/freefall`.
- The path is a **global** setting (`Store.FreefallRepo`, `POST /api/freefall-repo`); the
  header shows an input for it while old-gangster is on, plus a why-banner when the path
  does not hold a freefall `og` checkout (`.git` + a freefall remote + `og` + `src/freefall`).
  State also carries `repoFromFlag`, true only while the current value came from
  `-freefall-repo`; a UI save clears it.
- Capture: on macOS 13 the SCK enumeration hangs, so it falls back to mss (brain) and
  CoreGraphics (client).
- TCC: Screen Recording + Accessibility go to the **host app**; they are per-cdhash, so
  a client rebuild drops them and they must be re-granted.
- Display sleep makes CG return nil; run `caffeinate -u` first.

See [og-branch-old-mac.md](og-branch-old-mac.md).

---

## 9. Permissions (TCC)

macOS needs two grants to the app that runs mgr: Screen Recording and Accessibility.
Windows has no such gate. **Restart mgr after granting** (TCC caches per process).

---

## 10. Troubleshooting

| symptom | cause / fix |
|---|---|
| `no frames captured` | TCC or the enumeration hang; on the old Mac the CG fallback needs an awake display |
| `Socket is not connected` | the brain closed with 1008; read the refusal reason in the brain log (drive not consented) |
| client prints usage | wrong args: the Swift client wants the `connect` subcommand first |
| brain not found | no installed app in installDirs; give `-brain` or enable old-gangster |
| UI change not visible | go:embed; rebuild |

---

## 11. API reference

```
GET  /api/state
POST /api/profiles            body = Profile (flat)
DELETE /api/profiles
POST /api/activate?name=
POST /api/keys                {profile, values, clear}
GET  /api/import
POST /api/serve/start         {name}
POST /api/serve/stop
POST /api/run                 {text, live, private, brain, max_turns, seconds, mode}
POST /api/run/stop
POST /api/log/clear
POST /api/old-gangster        {on}
POST /api/freefall-repo       {path}
```

---

## 12. Storage

Profiles live at `os.UserConfigDir()/freefall-mgr/profiles.json`
(macOS: `~/Library/Application Support/…`; Windows: `%APPDATA%`).
Each brain's profile TOML is written beside the process and pointed at by `--config`.