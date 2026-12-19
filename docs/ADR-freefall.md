# ADR: Freefall's four halves and the cross-language contract

- Status: accepted (records an existing fact, not a new decision)
- Date: 2026-12-17
- Target repo: freefall (v0.2.0, MIT)
- Index: codebase-memory project `freefall`, 13,886 nodes / 70,149 edges
- 中文版：[ADR-freefall.zh.md](ADR-freefall.zh.md)

## Background

Freefall is a model-agnostic "voice + screen" computer-use agent: one brain plans, one
client per OS executes. The code spans Python, Swift and Rust across four directory
trees, and one of the Rust trees **looks like a client but is not**. New readers (and
later sessions) misjudge this most easily, so it is recorded here.

## Decision: the repo is four halves, not three

| part | location | language | responsibility |
|---|---|---|---|
| brain | `src/freefall/` | Python | planning, deciding, safety gate, tasks, MCP, brain server |
| macOS client | `app/` | Swift | menu-bar app, headless CLI, FixtureApp test target |
| Win/Linux client | `clients/{protocol,core,windows,linux}` | Rust | capture, accessibility, injection |
| **Rust brain (in progress)** | `clients/brain/{pycompat,lines,gate}` | Rust | a rewrite of the Python brain, **wired to no binary** |

The fourth half is the key misread: `clients/brain/` sits in the workspace members
beside the client crates, but it is not a client. All three crates are pinned to the
Python original by **parity tests**, not by callers — `clients/brain/lines/src/lib.rs:6-8`
states the Python parser is the baseline and `tests/parity.rs` runs every line the
Python suite parsed and requires identical results. Nothing under `src/freefall`
references `clients/`.

Per-part notes:

- **Brain**: `brain/loop.py` (2,466 lines) is the heart; `Brain.run` fans out to 27
  callees. `safety/gate.py` (1,773 lines) is almost all regex: deny rules for shell /
  interpreters / remote scripts / PowerShell encoded args. The 14 adapters in
  `providers/` are bare httpx, no vendor SDK.
- **macOS client**: `FreefallCore` is the pure-Foundation protocol and parse layer;
  `FreefallClient` is where Apple frameworks are touched; `FreefallApp`'s state machine
  is `AppState.swift` (1,341 lines). `app/scripts/test.sh` exists because with only
  Command Line Tools, `swift test` builds but runs zero tests.
- **Rust clients**: `core` offers an OS-neutral backend trait (Capture / Accessibility /
  Input); `windows` and `linux` implement it. Linux additionally supports X11 and Wayland.
- **Rust brain**: `pycompat` reads Rust `str`/`regex` the way CPython does (even U+0130 /
  U+0131 IGNORECASE expanded by hand); `lines` is the command grammar; `gate` is the
  pure-rules half of the safety rules.

## Contract

One WebSocket: `ws://127.0.0.1:8765/v1/session` (Swift `Protocol.swift:700`, Rust
`protocol/src/lib.rs:17`). Text frames are JSON envelopes `{type,id,session,ts,data}`;
binary frames are media with a 13-byte header. The single source of truth is
`protocol/freefall-protocol.v1.json`, and all four implementations are checked against
it by `make test-protocol`.

Up: the client captures (ScreenCaptureKit / Windows.Graphics.Capture / X11-Damage /
PipeWire portal), downsamples to 1280, JPEG 0.7, <=4fps, sends `media.frame.meta` +
JPEG, plus `session.create`, `ax.elements`, audio PCM.
Down: the brain sends `computer.commands` — one line per command, streamed as written —
plus `confirm.request`, `ink.draw`, `task.updated`.

## Invariants

1. **The client re-parses every line locally** (Swift `FreefallCore/Commands.swift`,
   Rust `core/src/lines.rs`) and then applies the mode gate. The four modes' safety
   constraints are carried by the client, not trusted to the brain.
2. **Four modes**: dry-run (plan only), background (default; AX/UIA/AT-SPI, pointer
   still), drive (real mouse and keyboard, explicit consent), guide (explain only; the
   client refuses every executing line).
3. **Protocol first**: a wire-contract change edits the schema before brain and client.
4. From `CONTRIBUTING.md:60-67`: tests stay offline; dry-run is always the default; no
   vendor SDK; never remote telemetry; dependencies pinned exactly.

## Consequences

- Read code by first deciding which half you are in; do not read `clients/brain/` as a client.
- A command-grammar change touches four places: `commands.py`,
  `FreefallCore/Commands.swift`, `core/src/lines.rs`, `clients/brain/lines/`; the last
  two align via parity tests.
- Index gaps: `Makefile`, `app/Sources/FreefallCore/Draw.swift:343` and
  `clients/linux/packaging/AppRun` parse only partially, so the graph may miss symbols;
  grep those files instead.