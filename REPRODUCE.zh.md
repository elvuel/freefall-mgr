# freefall-mgr 复现指南

English: [REPRODUCE.md](REPRODUCE.md).

面向要照着重建这套工具的人。只记"怎么搭起来的"，不记中途的调试往返。

## 0. 它是什么

一个单二进制 Go 管理器（模块名 `ffmgr`，无外部依赖），在本机 127.0.0.1 上开一个网页：
启停多个 freefall brain、切换 agent 配置档案、发一次性任务或连续队列。
它自己不含 brain/client，只负责拉起安装版 freefall 的 `freefall-brain.cmd` 与
`bin/freefall-windows.exe`，并把两者的 stdout/stderr 收进网页日志。

## 1. 骨架（按建立顺序）

1. `go.mod` + `main.go`：HTTP 服务、flag `-addr`（默认 127.0.0.1:7878）、`-open`、
   `-client`（覆盖 client 二进制）、`-watchdog <pid> <port>`（见 §3）。
2. `store.go`：`Profile{Name,Provider,Decider,STT,Port,BaseURL,Key,Env,KeyVendors,MaxTurns}`，
   存 `<配置目录>/freefall-mgr/profiles.json`（0600）；`Env(p)` 拼 brain 环境变量：
   档案 key 按 vendor 注入、`PYTHONIOENCODING=utf-8`、`FREEFALL_MAX_TURNS`（档案值，默认 100）、
   以及 §2 的 `.ffpatch` 注入。
3. `proc.go`：`Proc` 带 `id`（bn-N）、`display`（随机形容词+动物，`names.go`）、`port`、`label`；
   `StartServe` 每档案唯一、起看门狗；`StartRun` 给 live 任务追加约束后缀（组合键不支持、
   必须点确认/保存），decider 留空时 fallback `structured:<provider>`。
4. `api.go`：`/api/state`、`/api/profiles`、`/api/run`、`/api/serve/start?name=&port=`、
   `/api/serve/stop`、`/api/activate`、`/api/import`、`/api/keys`。**端口是启动参数不是档案字段**。
5. `watchdog.go`：第二实例等 manager 进程句柄，醒后按端口 netstat 找 LISTENING pid 并 taskkill，
   保证硬杀 manager 时带走 brain。
6. `web/index.html`：单文件 vanilla JS。左列＝档案+「Brain列表」（只列在跑的脑，带 id/名/端口/停止）；
   主列＝导入、Agent 配置、控制（serve 端口输入 + 启动/停止）、输出（按脑分节）、队列。
7. `import.go`/`find_bin.go`/`open_browser.go`/`ctrl_*.go`：导入 codex 配置、定位二进制、开浏览器、控制台关闭钩子。

## 2. .ffpatch 的来历（重点）

brain 是安装版 python 包，落在 `<安装目录>/…/site-packages/freefall`，
**非管理员不可写**；而我们要改它（gate 快路径、floor 逻辑）又不能等提权。于是：

- 把整个包 `cp -r` 到 exe 旁的 `.ffpatch/freefall/`（约 2.5M）；
- `Env(p)` 检测到该目录存在就追加 `PYTHONPATH=<exeDir>/.ffpatch`，python 优先导入它，
  安装版保持原样；
- 所有 brain 侧补丁只改 .ffpatch，提权后可整份覆盖回 site-packages 即毕业。

**坑**：拷贝会带上旧 `__pycache__`，python 信 stale pyc，补丁静默不生效。改完 .ffpatch
必须 `find .ffpatch -name __pycache__ -exec rm -rf {} +`。

当前承载的补丁：`safety/gate.py` 在 mutating 模式跳过 "focused element is unknown" floor、
`FAST_VERBS` 加 `type`；`__init__/cli/dispatch` 的 `PATCHED *` 标记；gate/dispatch 的
`GATE/CMD/DENIED` stderr 轨迹（诊断用）。

## 3. 复现步骤

1. `go build -o freefall-mgr .`（Windows 上改成 `-o freefall-mgr.exe`）。
2. `./freefall-mgr`（自动开浏览器；或 `-open=false`）。
3. 网页新建档案：Provider `openai-compatible:unbound`、Decider 留空、Base URL 与 key 填自家代理、
   最大轮数留空（默认 100）；保存。
4. 「控制」里填 serve 端口（默认 8765）→ 启动 brain → Brain列表出现 bn-N。
5. 运行行：勾 background、绑定 app、填任务 → 运行；或三行填队列点连续运行。
6. 验证落盘产物（如桌面 txt）即闭环。

测试入口：`.probe/run-all.sh`（probe.py 16 + ui-harness 26）、`node browser.mjs`（10）、
`node demo.mjs`（网页逐步点）、`node queue.mjs`（队列）、`node shots.mjs`（截图拼 GIF）。

## 4. PRD 需求规则（精炼）

这些是驱动上面每个结构决策的需求，复现时按此验收：

- **R1 多脑并行**：同时跑任意多个 brain，各自独立进程、端口、日志；互不抢占。
- **R2 脑身份**：每脑唯一编号 `bn-N` + 随机人类友好名（形容词+动物）+ 占用端口，三者在列表同时可见。
- **R3 左列语义**：「Brain列表」只列**在跑**的脑，不列全部档案；档案在档案区。
- **R4 布局契约**：档案+脑列表在左列；Agent 配置/控制/输出留在主体列，不得被挤去左边。
- **R5 日志分脑**：输出按脑分节，标 id/名/端口。
- **R6 控制与硬杀**：可单脑启停；manager 被硬杀时看门狗按端口带走 brain，不留孤儿。
- **R7 端口归属**：serve 端口是 brain 启动参数（控制面板），不是档案字段。
- **R8 任务形态**：单条任务 + 连续运行队列（一行一任务，失败行重试至多 3 次）。
- **R9 decider 语义**：决策门（confirm/choice/score），不是规划器；留空 fallback `structured:<provider>`。
- **R10 轮数可调**：每任务最大轮数可设，默认 100（背景模式原生只有 6）。
- **R11 补丁机制**：brain 侧改动走 `.ffpatch` 遮蔽安装版，提权后可毕业；改完清 `__pycache__`。
- **R12 编码契约**：brain stdout 强制 utf-8，入库前净化非法 UTF-8，state 必须是合法 JSON。
- **R13 安全边界**：默认绑 127.0.0.1、可 `-addr 0.0.0.0:` 绑全网卡但无鉴权（启动打警告）；只停自己起的进程（按 pid/端口）；key 存盘 0600。
- **R14 任务约束注入**：live 任务自动追加"组合键不支持/必须点确认保存"后缀，否则模型自选组合键被拒。