# ADR: Freefall 的四半架构与跨语言契约

- 状态：已接受（记录既有事实，非新决策）
- 日期：2026-12-17
- 对象仓库：freefall（v0.2.0，MIT）
- 索引：codebase-memory 项目 `freefall`，13,886 节点 / 70,149 边

## 背景

Freefall 是模型无关的「语音 + 屏幕」computer-use agent：一个大脑规划，各操作系统一个客户端执行。代码横跨 Python、Swift、Rust 三种语言、四个目录树，且其中一套 Rust 代码**看起来像客户端其实不是**。新人（和后续会话）最容易在这里判断错，故记录下来。

## 决策：仓库是四半，不是三半

| 部分 | 位置 | 语言 | 职责 |
|---|---|---|---|
| 大脑 | `src/freefall/` | Python | 规划、决策、安全门、任务、MCP、brain server |
| macOS 客户端 | `app/` | Swift | 菜单栏 App、无头 CLI、FixtureApp 测试靶 |
| Win/Linux 客户端 | `clients/{protocol,core,windows,linux}` | Rust | 抓屏、无障碍、注入 |
| **Rust 大脑（进行中）** | `clients/brain/{pycompat,lines,gate}` | Rust | Python 大脑的重写，**未接任何二进制** |

第四半是关键误判点：`clients/brain/` 在 workspace members 里，和客户端 crate 平级，但它不是客户端。三个 crate 都不靠调用方验证，靠 **parity 测试**钉在 Python 原版上——`clients/brain/lines/src/lib.rs:6-8` 写明「Python 解析器是基准，`tests/parity.rs` 跑 Python 测试套件解析过的每一行，要求结果相同」。`src/freefall` 下没有任何文件引用 `clients/`。

各部分要点：

- **大脑**：`brain/loop.py`（2,466 行）是心脏，`Brain.run` 扇出 27 个被调方。`safety/gate.py`（1,773 行）几乎全是正则：shell / 解释器 / 远程脚本 / PowerShell 编码参数的 deny 规则。`providers/` 14 个适配器全是裸 httpx，无 vendor SDK。
- **macOS 客户端**：`FreefallCore` 是纯 Foundation 的协议与解析层，`FreefallClient` 才碰 Apple 框架，`FreefallApp` 的状态机在 `AppState.swift`（1,341 行）。`app/scripts/test.sh` 存在是因为只有 Command Line Tools 时 `swift test` 会构建成功但跑零个测试。
- **Rust 客户端**：`core` 提供 OS 中立的 backend trait（Capture / Accessibility / Input），`windows` 与 `linux` 各自实现。Linux 额外支持 X11 与 Wayland 两套显示服务器。
- **Rust 大脑**：`pycompat` 把 Rust 的 `str`/`regex` 调成 CPython 的读法（连 U+0130/U+0131 的 IGNORECASE 都单独展开）；`lines` 是命令语法；`gate` 是安全规则的纯规则半。

## 契约

一条 WebSocket：`ws://127.0.0.1:8765/v1/session`（Swift `Protocol.swift:700`，Rust `protocol/src/lib.rs:17`）。文本帧是 JSON envelope `{type,id,session,ts,data}`，二进制帧是带 13 字节头的媒体。唯一真源是 `protocol/freefall-protocol.v1.json`，四套实现都被 `make test-protocol` 对着它验。

上行：客户端抓屏（ScreenCaptureKit / Windows.Graphics.Capture / X11-Damage / PipeWire portal），降采样到 1280、JPEG 0.7、≤4fps，发 `media.frame.meta` + JPEG，另发 `session.create`、`ax.elements`、音频 PCM。
下行：大脑发 `computer.commands`——一行一条命令，边写边发；还有 `confirm.request`、`ink.draw`、`task.updated`。

## 不变量

1. **客户端本地重新解析每一行**（Swift `FreefallCore/Commands.swift`、Rust `core/src/lines.rs`），再过模式门。四种模式的安全约束由客户端自己扛，不只信大脑。
2. **四种模式**：dry-run（只规划不注入）、background（默认，走 AX/UIA/AT-SPI，指针不动）、drive（真键鼠，需显式授权）、guide（只解释不执行，客户端直接拒绝所有执行行）。
3. **协议先改**：改 wire 契约要先改 schema，再改大脑和客户端。
4. 来自 `CONTRIBUTING.md:60-67`：测试全程离线；dry-run 永远是默认；不用 vendor SDK；绝不做远程遥测；依赖精确钉版。

## 影响

- 读代码时先判断在哪一半，`clients/brain/` 不要当客户端读。
- 改命令语法要同时动四处：`commands.py`、`FreefallCore/Commands.swift`、`core/src/lines.rs`、`clients/brain/lines/`，后两者靠 parity 测试对齐。
- 索引缺口：`Makefile`、`app/Sources/FreefallCore/Draw.swift:343`、`clients/linux/packaging/AppRun` 有局部解析失败，图里可能漏符号，这些文件改用 grep。