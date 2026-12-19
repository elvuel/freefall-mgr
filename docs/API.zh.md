# freefall-mgr HTTP API

中文版：本文是 [API.md](API.md) 的中文对照。所有路由都在管理器监听地址
（默认 `http://127.0.0.1:7878`）的 `/api` 下。**没有鉴权**：能碰到端口的
人都能驱动它，所以默认只绑 loopback。错误是 4xx/5xx 加
`{"error":"<消息>"}`；成功是 JSON 对象。

下文约定：

- `bn-N` —— brain 句柄，brain 启动时分配。
- `run-N` —— run 句柄，run 启动时分配。
- 档案名是 UTF-8 串；查询串里要 percent-encode。
- 除特别注明，每个写操作都返回完整 state 对象。

## GET /api/state

用途：一次调用拿到全部世界——找到的二进制、store 路径、档案、当前档案、
每档案的 key vendor 列表、按句柄键的 brain（在跑/已退）、以及最近 20 个
run。UI 每 2 秒轮询它。

```
curl http://127.0.0.1:7878/api/state
```

响应（节选）：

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

约束：`brains` 按键而非档案名键——一个档案可以有多个脑。`keys` 只列
vendor 别名，绝不列 key 值。`lines` 是捕获的 stdout/stderr，入库前净化成
合法 UTF-8。

## POST /api/profiles

用途：创建**或更新**档案（按名 upsert）。导入候选转档案也走它。

```
curl -X POST http://127.0.0.1:7878/api/profiles \
  -H 'Content-Type: application/json' \
  -d '{"name":"默认","provider":"openai-compatible:unbound","decider":"","port":8765,"base_url":"http://proxy/v1","key":"sk-…"}'
```

Body 字段：`name`（必填）、`provider`（`vendor:model`）、`decider`（留空在
启动时 fallback 到 `structured:<vendor>`）、`stt`、`port`（该脑的 serve
端口）、`base_url`（覆盖该 provider 的 vendor 地址）、`key`（镜像进 key
store，归到 provider 的 vendor 下）、`env`（额外环境）、`key_vendors`。

约束：空名 400。key 只存内存与 0600 store，spawn 时注入；不进 per-profile
TOML。更新已有名是替换这些字段，不改名。

## DELETE /api/profiles?name=

用途：删档案及其 key。

```
curl -X DELETE "http://127.0.0.1:7878/api/profiles?name=%E9%BB%98%E8%AE%A4"
```

约束：名不存在报 404 语义错误；由它起的 brain **不会**被杀——先
`/api/serve/stop`。

## POST /api/activate?name=

用途：把某档案设为当前；name 留空的 `/api/serve/start` /
`/api/serve/stop` 作用于它。

```
curl -X POST "http://127.0.0.1:7878/api/activate?name=%E9%BB%98%E8%AE%A4"
```

约束：无名报 400 没有档案。

## POST /api/keys

用途：不重写整档案的前提下设置/清空某档案各 vendor 的 key。

```
curl -X POST http://127.0.0.1:7878/api/keys \
  -H 'Content-Type: application/json' \
  -d '{"profile":"默认","values":{"openai-compatible":"sk-…"}}'
curl -X POST http://127.0.0.1:7878/api/keys \
  -H 'Content-Type: application/json' \
  -d '{"profile":"默认","clear":true}'
```

Body：`profile`、`values`（vendor → key，合并写入）、`clear`（清该档案全部
key）。约束：key 只在内存与 0600 store；重启管理器即忘。

## GET /api/import

用途：扫别家 agent 配置（codex 等）找 provider 候选。

```
curl http://127.0.0.1:7878/api/import
```

响应：`{"imported":[{"source":"…","vendor":"…","model":"…","base_url":"…","key":"…"}]}`。
约束：只读；候选转档案是 `POST /api/profiles`。

## POST /api/serve/start?name=&port=

用途：为某档案（或当前档案）在一个端口上起一个 brain。

```
curl -X POST "http://127.0.0.1:7878/api/serve/start?name=%E9%BB%98%E8%AE%A4&port=8765"
```

响应：`{"ok":true,"ready":true,"why":"","proc":{…procView…}}`。

约束：
- 端口是**启动参数**不是档案字段；留空回档案 port，再回 8765。
- 端口已被 LISTEN 时，spawn 前就 400：`端口 N 已被 pid M 占用`。
- `ready` 等 brain 自己打印 `brain listening on ws://…`（至多 20 秒），不是
  进程活着；为 false 时 `why` 带脑日志尾的 `error:` 行。
- 一档案可起多脑；各得自己的 `bn-N` 与端口。

## POST /api/serve/stop?name=

用途：按句柄杀一个 brain；裸档案名停该档案第一个脑。

```
curl -X POST "http://127.0.0.1:7878/api/serve/stop?name=bn-1"
```

约束：杀完该脑从 `brains` 移除，日志随之消失。

## POST /api/run

用途：对一个 brain（或当前档案）起一个客户端 run。

```
curl -X POST http://127.0.0.1:7878/api/run \
  -H 'Content-Type: application/json' \
  -d '{"text":"新开一个tab访问X.com","mode":"background","private":"brave","brain":"bn-1","max_turns":0,"seconds":300}'
```

Body 字段：
- `text` —— 任务；实践上必填（空在 UI 层 400）。
- `mode` —— `dry-run` | `background` | `guide` | `drive`。留空当 dry-run。
  `guide` 只展示不输入。`drive` 在 headless 客户端上失败（"needs the app's
  consent flow"）。
- `private` —— background/drive 绑的 app；映射客户端 `--private`。dry-run
  忽略。app 必须已开；管理器会先拉起并顶到前台。
- `brain` —— `bn-N` 句柄或档案名；留空用当前档案。未知句柄 400 没有这个 brain。
- `max_turns` —— 每任务轮数上限；0 用管理器默认（100）。
- `seconds` —— 客户端等待预算；0 用 90。超时打印
  `error: timed out before the task ended`，而任务还在 brain 里继续。

响应：`{"ok":true,"proc":{…procView 带 id run-N…}}`。

约束：background 模式会给规划器追加约束（禁修饰键、先 focus 绑定窗口、只
碰带黄边框的 private 窗口）；background 在 Windows 拒绝修饰键
（`bad_command`）。

## POST /api/run/stop?name=

用途：按 `run-N` 句柄杀一个在跑的 run。

```
curl -X POST "http://127.0.0.1:7878/api/run/stop?name=run-1"
```

约束：句柄未知或已结束报 404；该 run 的 lines 留在 state 里直到
`/api/log/clear`。

## POST /api/log/clear

用途：清掉所有 brain 与 run 的捕获输出，不重启任何进程。

```
curl -X POST http://127.0.0.1:7878/api/log/clear
```

约束：进程继续跑；只丢缓冲行。