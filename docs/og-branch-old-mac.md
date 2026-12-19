# Why the `og` branch exists (freefall-mgr side)

`og` is the branch that makes freefall-mgr drive freefall on an old Intel Mac —
macOS 13.7.8, x86_64 — while a normal Mac keeps using the installed Freefall.app and
Windows keeps using the Windows binaries. The freefall-side story lives in
`~/projects/freefall/docs/og-branch-old-mac.md`; this is the manager's half.

## What the manager had to change

- **Client name.** On darwin the client candidate was a bare `freefall`, which
  `LookPath` resolved to the venv's *Python brain entrypoint*. The macOS client is the
  Swift product `freefall-client`. Fixed in `find_bin.go`.
- **Client CLI.** The Swift client takes a subcommand and different flags
  (`connect`, `--target-app`, `--once`, `--drive-consent`) than the Windows binary
  (`--private`, `--seconds`, `--yes`). `proc.go` now branches on the OS.
- **Drive.** freefall's Drive gate is config-only (`drive_allowed`); a profile field
  `drive` writes it into the profile TOML.
- **`.ffpatch` bootstrap.** It assumed an install layout (`Dir(brain)/brain/python/…`)
  and fired for dev launchers; now guarded by existence.

## The machine identity: `old-gangster`

- `compat.go` `detectOldGangster()` = darwin + x86_64 + `sw_vers` 13.x. When it hits,
  the selector defaults on, so an old Mac starts in the compat stack with no flag.
- The header checkbox mirrors and flips it (`POST /api/old-gangster`), swapping the
  brain launcher with it.
- `-old-gangster` forces it on; `-freefall-repo <path>` says where the freefall
  checkout lives (the launcher reads `FREEFALL_VENV`, then `FREEFALL_REPO`, then
  `$HOME/projects/freefall`).
- The path is a global setting (`Store.FreefallRepo`, `POST /api/freefall-repo`) with a
  header input while old-gangster is on; `repoCheck` flags a path that is not a freefall
  `og` checkout.

## Commits on `og`

`c71bf35` client wiring · `a5f66b3` old-gangster selector · `b6f92c0` checkbox +
detection · `16ebe6b` repo-by-env · `9cbb098` README.

## What a normal Mac does NOT take

Detection misses (macOS 14+ or arm64), so the selector stays off and FindBin's
installDirs path picks up the installed Freefall.app as before. Windows is untouched.