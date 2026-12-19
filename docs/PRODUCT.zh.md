# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

单人、本机操作者：自己坐在跑 freefall 的 Windows 或 Mac 机器前，边看日志边控脑、控任务。无远程/多用户场景。

## Product Purpose

freefall 的本地管理界面：启停多个 brain、切换 agent 配置档案、发一次性任务或连续队列，并把 brain/client 的输出收进网页。成功＝一条任务从设置到落盘产物全程可见、可重试、可停。

## Positioning

多脑并行 + 按脑日志/控制：一个界面同时管多个 brain（独立端口、独立日志、独立启停），这是直接跑 freefall CLI 或单脑 mgr 复制不了的机制。

## Operating Context

本机浏览器（默认 127.0.0.1:7878）；brain 是捆绑 python 的 serve 进程，client 是抓屏/注入的原生 exe；任务以 background 模式绑定单个 app 跑；日志与队列重试都在同一页观察。

## Capabilities and Constraints

- 单二进制 Go + embed 单文件 UI，无外部依赖。
- `.ffpatch` 遮蔽安装版 freefall 包；改完必须清 `__pycache__`。
- 只停自己起的进程（按 pid/端口）；硬杀 manager 由看门狗带走 brain。
- api key 只存内存、spawn 注入，重启重填。
- serve 端口与最大轮数是启动/运行参数，不是档案字段。
- decider 自动跟随 provider（structured:<vendor>），显式值不覆写。

## Evidence on Hand

真实跑通的队列与单任务日志（含 GATE/CMD/DENIED 轨迹）、桌面落盘产物、`.probe/` 回归（api 16 + ui 26 + browser 10）。无外部评测/宣传材料。

## Product Principles

- 状态可见：每个脑的端口、编号、日志、运行态都在同一屏。
- 参数归位：端口/轮数/绑定 app 跟启动或任务走，不塞进档案。
- 可重试可停：队列失败自动重试、任何脑任何 run 可单独停。
- 不动安装版：brain 侧修复走 .ffpatch，提权后可毕业。