# freefall on an Intel Mac — session memory

Conversation memory for the 2026-12-18/19 session that made freefall 0.3.0 run on an
Intel Mac (macOS 13.7.8) and drove a real task through it. Excludes work unrelated to
freefall (shell/oh-my-zsh fixes, etc.).

## Snapshot

- Machine: Intel Mac, macOS 13.7.8 (Darwin 22.6.0), x86_64, Swift 5.8.1 / Xcode 14.3.1 / SDK 13.3.
- Repos: `~/projects/freefall` (upstream `walidboulanouar/freefall`, forked to `elvuel/freefall`, remote `fork`) and `~/projects/freefall-mgr`. Both on branch `og`.
- Brain runs from `~/projects/freefall/.venv` (Python 3.12.4, freefall 0.3.0 importable).
- Task driven to completion: "访问google.com" with chrome as the private app, in both `drive` and `background` modes.
- Provider: the basalt proxy at `http://192.168.71.155:8090` (model id `unbound`, key in env). `basalt` is the SERVER, not a vendor or model.

## Decisions that changed the path

- Capture on macOS 13 falls back to `mss` (brain side) and to CoreGraphics (client side); SCK is not usable because `SCShareableContent` enumeration hangs on 13.
- The Swift client's deployment target was lowered to macOS 13; the real blocker was the toolchain (package declared swift-tools 6.0, machine has 5.8.1), not the OS floor.
- Drive consent is config-only in freefall (`drive_allowed`); mgr exposes it as a profile field `drive` written into the profile TOML.
- The client base url must include `/v1`: openai_compatible builds `{base_url}/chat/completions`.
- Private mode keeps whole-window cropping on the CG fallback rather than restoring SCK window-share.

## Commits

freefall (`og`):
- `1ed2435` probe `SCScreenshotManager`, not the `ScreenCaptureKit` import, so macOS 13 falls back to mss
- `6dd6ee4` lower the macOS client floor to 13 and build with the installed toolchain
- `353e4df` `serve --drive`: a hand-started brain can allow Drive, and says why it refused
- `6c3d8d8` bound the macOS 13 enumeration hang and fall back to CoreGraphics
- `5e580ea` private mode: crop the CG fallback to the target app and bind it
- `0179ca5` `Apps.find`: accept a short name (chrome for Google Chrome)

freefall-mgr (`og`):
- `c71bf35` macOS client wiring: `freefall-client` name, connect-subcommand flags, drive via config, `.ffpatch` bootstrap guarded by existence

## Root causes found (each fixed above)

1. `backends.py:55` probed `import ScreenCaptureKit`, which succeeds on 13; the 14+ class is `SCScreenshotManager`. Wrong probe → infinite silent retry → misleading "no frames captured".
2. Swift package declared tools 6.0; machine has 5.8.1, so the package could not load at all.
3. Drive gate: `Hub.drive_consent` is false for a hand-started brain and `serve` had no flag; the client's ENOTCONN was a pending receive reporting a socket the brain had already closed with 1008.
4. `SCShareableContent.excludingDesktopWindows` never returns on this macOS 13 box (service wedged; restarting corecaptured did not help) → stream never built, silent zero frames.
5. CG fallback fed only the whole-screen path; private mode sent nothing. Also the fallback never set `bound`, so the app-mode mask held every frame.
6. `Apps.find` matched exact names only, so `--target-app chrome` found no window.

## mgr bugs fixed along the way

- darwin client candidate was a bare `freefall`, which `LookPath` resolved to the venv's Python brain entrypoint.
- The Swift client takes a subcommand and different flags (`connect`, `--target-app`, `--once`, `--drive-consent`) than the Windows binary (`--private`, `--seconds`, `--yes`).
- The `.ffpatch` bundled-python bootstrap assumed an install layout (`Dir(brain)/brain/python/…`) and fired for dev launchers.

## Verification

- Brain: `make_backend('auto')` → MSSBackend; a grab returns a real frame.
- Client whole-screen: frames flow, task done.
- Client private: frames flow (seq 20/40/60), task done.
- mgr end-to-end: drive and background both reach `task … done` with frames.

## Remaining risks / notes

- TCC grants (Screen Recording, Accessibility) are per-cdhash: every client rebuild drops them and they must be re-granted to the host app (Visual Studio Code - Insiders here).
- Display sleep makes `CGDisplayCreateImage`/`CGWindowListCreateImage` return nil; keep the display awake (`caffeinate -u`) for runs.
- The change gate drops static frames; the CG fallback forces them through (`force: true`).
- freefall is not installed system-wide; the brain is run via a dev launcher (`/tmp/freefall-brain.sh`, execs the venv python with `serve`).