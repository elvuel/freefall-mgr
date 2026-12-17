# freefall-mgr

Freefall 的本地管理界面：启停 brain、切换 agent 配置档案、发一次性任务。

```
go build -o freefall-mgr.exe .
./freefall-mgr.exe            # 打开 http://127.0.0.1:7878
```

参数：`-addr` 监听地址，`-brain` / `-client` 指定两个可执行文件，`-open=false` 不开浏览器。

## 两个可执行文件，不是一个

Freefall 在 Windows 上装的是两个程序，容易当成一个：

| | 路径 | 是什么 |
|---|---|---|
| 大脑 | `<安装目录>/freefall-brain.cmd` | 捆绑的 python 跑 `-m freefall.cli serve`，监听 ws |
| 客户端 | `<安装目录>/bin/freefall-windows.exe` | 抓屏、读无障碍、注入输入 |

`freefall-brain.cmd` 自己已经带了 `serve`，所以传参时不要再写 `serve`。客户端不是大脑：它要连一个正在跑的 brain，所以**一次性任务前得先启动 brain**。

两个路径都自动寻找，找不到才回退到 PATH。

## 配置分两半

- **档案**（provider / decider / stt / 端口 / base url 覆盖）存在
  `<配置目录>/freefall-mgr/profiles.json`，启动时写成 per-profile TOML 用 `--config` 传给 freefall。
- **api key 不进这个文件**。freefall 的设计是 key 只在调用时从环境变量读、永不落盘，所以本程序也只在内存里存，spawn 子进程时注入环境。**重启 freefall-mgr 就要重填**，切换档案同理。

常见变量名：`OPENAI_API_KEY`、`ANTHROPIC_API_KEY`、`GEMINI_API_KEY`、`OPENROUTER_API_KEY`、`DEEPSEEK_API_KEY`。

## 就绪判定

不用「进程还活着」当就绪，而是等 brain 自己打印
`brain listening on ws://...`。启动慢时这点区别很重要。

## API

`GET /api/state`、`POST /api/profiles`、`DELETE /api/profiles?name=`、`POST /api/activate?name=`、
`POST /api/keys`、`POST /api/serve/start`、`POST /api/serve/stop`、`POST /api/run`。

## 绑定模型：brain 与 run

- brain = 一个规划服务，不绑 app。
- run（task） = 一个客户端进程，带一个 `--private`（或 none）。
- 一个 brain 可以同时挂多个 run，各绑各的 app。

一个旁支机制别混淆：[server/__init__.py:129](../freefall/src/freefall/server/__init__.py#L129) 的 owner token——由某个 app 启动的 brain 只服务那个 app。那是 brain 级的绑定，和 `--private` 的 run 级绑定是两条路；我们管理器走的是后者（手动起 brain + 每 run 带 private）。

## 关闭时带走子进程

管理器退出时，它起过的 brain 和 run 跟着走，四条路径：

1. 信号（Ctrl-C / SIGTERM）→ `Shutdown`。
2. 控制台关闭（CTRL_CLOSE_EVENT）→ [ctrl_windows.go](ctrl_windows.go) 注册的 `SetConsoleCtrlHandler`；os/signal 不收这个事件。
3. main 任何正常返回 → `defer shutdown()`。
4. **硬杀**（任务管理器结束进程，不发任何事件）→ 看门狗：每次起 brain 时 spawn 一个自己（`-watchdog <管理器pid> <端口>`），它等管理器进程句柄关闭后按端口 `taskkill /F` 掉 LISTENING 的 pid。

第 4 条不用 Job Object：`SetInformationJobObject` 对 class 2/9 都报 `ERROR_BAD_LENGTH`，长度对不上，故弃。

## decider：决策门，不是规划器

brain 跑一条任务时，会对每个步骤/命令提一些有界、类型化的问题（要不要确认、选哪个选项、风险打分），交给 decider 回答（freefall `decide/base.py`：「bounded, typed judgments answered by a fast backend」）。命令本身由 brain 循环 + provider 规划；decider 只决定这些判断点。

- **local**（`decide/local.py`）：离线正则启发式，无网络、即时、刻意保守。一张风险词表（send/delete/pay/password…）加一张命令词表（open/type/write/click…），命中就要确认或拒；也是「没配 decider key」和「远程 decider 超时」时的 fallback。
- **openai**（`decide/openai_decisions.py`）：每轮观察调一次 provider 的 Decisions API，由模型回答这些门问题。

实测差异的根源：local 的保守正则把「打开/写入/保存」这类普通命令词也当成要确认/拒绝的对象，于是任务在第一条命令处就被 denied/停掉；openai 让模型答门，多步序列才能推进（local 首条即停 vs openai 跑通 8 条命令）。

所以：local = 保守、快、离线但易误杀；openai/structured = 模型答门、多步能跑通、但依赖 provider 且每轮多一次调用。默认档案与新建档案的 decider 都是 `openai:gpt-6-luna`。

**留空的 fallback**：档案 decider 留空时，StartServe 自动落回 `structured:<该档案的 provider>`（freefall `decide/structured.py` 用第一个冒号后的整串去实例化 provider），门问题就走自家 provider，不用另配 key。显式填了 decider 则以填的为准。

## 排障链与补丁机制

一次「打开/写入/保存」跑不通的完整追因，按顺序：

1. **stale pyc**：把安装版 freefall 拷到 exe 旁的 `.ffpatch/` 并用 `PYTHONPATH` 注入时，拷贝带来的旧 `__pycache__` 会被 python 信任，补丁静默不生效。改完 .ffpatch 必须删掉其下所有 `__pycache__`。管理器 Env 自动注入 `.ffpatch`（存在时）。
2. **gate floor**：background(mutating) 下 `type` 被 floor「the focused element is unknown」判 confirm，headless 客户端默认 Deny 所有确认 → brain 侧停、type 没发到客户端。补丁：mutating 模式跳过该 floor（绑定 app 即焦点）。
3. **max_turns**：背景模式默认 6 轮，保存序列走不完。Env 加 `FREEFALL_MAX_TURNS=20`。
4. **编码**：brain 是 python，stdout 跟控制台代码页（zh Windows = GBK），日志混非法 UTF-8。Env 加 `PYTHONIOENCODING=utf-8`；pump 入库前 `strings.ToValidUTF8` 净化，保证 state 是合法 JSON。
5. **客户端 `--yes`**：源码已加（确认自动批准），但安装版二进制早于它、且 rustc 在本机连崩（STATUS_ACCESS_VIOLATION），故未启用；管理器不带该旗。

诊断手段：.ffpatch 的 dispatch/gate 打了 `CMD`/`GATE`/`DENIED` 到 stderr，brain 日志可见每条命令与判定。

## 已知边界

- 一次性任务的 `live` 复选框映射到客户端的 `background` 模式，不是 `drive`——客户端的 `--mode` 只收 dry-run / background / guide。
- `background` 只作用于一个绑定的 app：`POST /api/run` 的 `private` 字段映射到客户端的 `--private`。不传时每条 acting 行都回 `no_target_app`。绑定的 app 必须在任务开始前**已经开着**（客户端按窗口枚举，打包版 Notepad 建窗口慢，刚 `Start-Process` 完立刻跑会报 "no visible window"）；管理器现在会在 live+private 时先把它拉起来。
- `background` 在 Windows 上拒绝**带修饰键的快捷键**（`bad_command: shortcuts with modifiers need drive mode on Windows`）。模型若给「打开记事本」选了 Ctrl/Win 组合键，任务就收不了尾；这类任务走 dry-run 或 drive，或把任务文本写得更具体。
- brain 崩溃后 `serve` 字段变 null，不会自动重启。
- 只绑定 127.0.0.1，没有鉴权；不要暴露到局域网。