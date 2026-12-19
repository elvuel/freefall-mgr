# freefall-mgr HTTP API

中文版：[API.zh.md](API.zh.md)。

All routes live under `/api` on the manager's listen address (default
`http://127.0.0.1:7878`). There is **no auth**: anyone who can reach the port
can drive it, which is why the default bind is loopback. Errors are
`{"error":"<message>"}` with a 4xx/5xx status; successes are JSON objects.

Conventions used below:

- `bn-N` — a brain handle, assigned when a brain starts.
- `run-N` — a run handle, assigned when a run starts.
- profile names are UTF-8 strings; send them percent-encoded in queries.
- every mutation returns the full state object unless noted.

## GET /api/state

Purpose: the whole world in one call — binaries found, store path, profiles,
active profile, per-profile key vendor lists, running/exited brains keyed by
handle, and the last 20 runs. The UI polls this every 2s.

```
curl http://127.0.0.1:7878/api/state
```

Response (abridged):

```json
{
  "bins": {"Brain": "C:/…/freefall-brain.cmd", "Client": "C:/…/freefall-windows.exe"},
  "storePath": "…/freefall-mgr/profiles.json",
  "profiles": [{"name": "默认", "provider": "openai-compatible:unbound", "decider": "", "port": 8765, "base_url": "…", "key": "…"}],
  "active": "默认",
  "keys": {"默认": ["openai-compatible"]},
  "brains": {"bn-1": {"kind": "serve", "id": "bn-1", "name": "zany-mink", "port": 8765, "label": "serve :8765 …", "pid": 123, "running": true, "code": 0, "lines": ["…"]}},
  "runs": [{"kind": "run", "id": "run-1", "label": "run[background] \"…\"", "pid": 456, "running": false, "code": 0, "lines": ["…"]}]
}
```

Constraints: `brains` is keyed by handle, not profile name — one profile may
own several brains. `keys` lists vendor aliases only, never the key values.
`lines` is the captured stdout/stderr, purified to valid UTF-8.

## POST /api/profiles

Purpose: create **or update** a profile (upsert by name). This is also how an
imported candidate becomes a profile.

```
curl -X POST http://127.0.0.1:7878/api/profiles \
  -H 'Content-Type: application/json' \
  -d '{"name":"默认","provider":"openai-compatible:unbound","decider":"","port":8765,"base_url":"http://proxy/v1","key":"sk-…"}'
```

Body fields: `name` (required), `provider` (`vendor:model`), `decider`
(blank falls back to `structured:<vendor>` at start), `stt`, `port` (the
brain's serve port), `base_url` (override for the provider's vendor), `key`
(mirrored into the key store under the provider's vendor), `env` (extra env),
`key_vendors`.

Constraints: an empty name is a 400. The key is held in memory and injected at
spawn; it is written to the store file (0600) but never to the per-profile
TOML. Updating an existing name replaces those fields; it does not rename.

## DELETE /api/profiles?name=

Purpose: remove a profile and its keys.

```
curl -X POST -X DELETE "http://127.0.0.1:7878/api/profiles?name=%E9%BB%98%E8%AE%A4"
```

Constraints: 404-shaped error when the name is unknown; running brains started
from it are **not** killed — stop them first via `/api/serve/stop`.

## POST /api/activate?name=

Purpose: make a profile the active one; `/api/serve/start` and `/api/serve/stop`
with a blank name act on it.

```
curl -X POST "http://127.0.0.1:7878/api/activate?name=%E9%BB%98%E8%AE%A4"
```

Constraints: unknown name → 400 没有档案.

## POST /api/keys

Purpose: set or clear a profile's key vendors' keys without rewriting the
whole profile.

```
curl -X POST http://127.0.0.1:7878/api/keys \
  -H 'Content-Type: application/json' \
  -d '{"profile":"默认","values":{"openai-compatible":"sk-…"}}'
curl -X POST http://127.0.0.1:7878/api/keys \
  -H 'Content-Type: application/json' \
  -d '{"profile":"默认","clear":true}'
```

Body: `profile`, `values` (vendor → key, merged), `clear` (drop all keys of
that profile). Constraints: keys live in memory and the 0600 store only; a
manager restart forgets them.

## GET /api/import

Purpose: scan other agents' configs (codex etc.) for provider candidates.

```
curl http://127.0.0.1:7878/api/import
```

Response: `{"imported":[{"source":"…","vendor":"…","model":"…","base_url":"…","key":"…"}]}`.
Constraints: read-only; turning a candidate into a profile is a
`POST /api/profiles`.

## POST /api/serve/start?name=&port=

Purpose: launch one brain for a profile (or the active one) on a port.

```
curl -X POST "http://127.0.0.1:7878/api/serve/start?name=%E9%BB%98%E8%AE%A4&port=8765"
```

Response: `{"ok":true,"ready":true,"why":"","proc":{…procView…}}`.

Constraints:
- the port is a **start argument**, not a profile field; blank port falls back
  to the profile's port, then 8765.
- if the port is already LISTENING the call fails 400 with
  `端口 N 已被 pid M 占用` before spawning anything.
- `ready` waits for the brain's own `brain listening on ws://…` line (up to
  20s), not for process liveness; when false, `why` carries the last `error:`
  line from the brain log.
- one profile may start several brains; each gets its own `bn-N` and port.

## POST /api/serve/stop?name=

Purpose: kill one brain by handle; a bare profile name stops the first brain
of that profile.

```
curl -X POST "http://127.0.0.1:7878/api/serve/stop?name=bn-1"
```

Constraints: killing removes the brain from `brains`; its log goes with it.

## POST /api/run

Purpose: start one client run against a brain (or the active profile).

```
curl -X POST http://127.0.0.1:7878/api/run \
  -H 'Content-Type: application/json' \
  -d '{"text":"新开一个tab访问X.com","mode":"background","private":"brave","brain":"bn-1","max_turns":0,"seconds":300}'
```

Body fields:
- `text` — the task, required in practice (empty is a 400 from the UI layer).
- `mode` — `dry-run` | `background` | `guide` | `drive`. Blank maps to
  dry-run. `guide` shows the plan without typing. `drive` fails on the
  headless client ("needs the app's consent flow").
- `private` — the app background/drive binds to; maps to the client's
  `--private`. Ignored in dry-run. The app must be open; the manager launches
  and foregrounds it first.
- `brain` — a `bn-N` handle or a profile name; blank uses the active profile.
  Unknown handle → 400 没有这个 brain.
- `max_turns` — per-task turn cap; 0 means the manager default (100).
- `seconds` — the client's wait budget; 0 means 90. A timeout prints
  `error: timed out before the task ended` while the task keeps running in the
  brain.

Response: `{"ok":true,"proc":{…procView with id run-N…}}`.

Constraints: background mode appends a planner constraint (no modifier
shortcuts, focus the bound window first, only touch the yellow-bordered
private window); background refuses modifier shortcuts on Windows
(`bad_command`).

## POST /api/run/stop?name=

Purpose: kill an in-flight run by its `run-N` handle.

```
curl -X POST "http://127.0.0.1:7878/api/run/stop?name=run-1"
```

Constraints: 404 when the handle is unknown or already finished; the run's
lines stay in state until `/api/log/clear`.

## POST /api/log/clear

Purpose: wipe captured output of every brain and run without restarting
anything.

```
curl -X POST http://127.0.0.1:7878/api/log/clear
```

Constraints: processes keep running; only the buffered lines are dropped.