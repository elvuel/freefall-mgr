# 实验记录

每条一个功能点，四段：编号 / 目的 / 方法 / 结果与结论。失败的也留档。

## F-0 私有仓基础设施

- **目的**：把实验线从公共仓剥离：建私有仓、定分支模型、立记录与同步规则。
- **方法**：建 `elvuel/freefall-mgr-private`；两个独立 clone（私有树 origin 指私有仓、
  公共树 origin 只指公共仓，不是一树双 remote）；分支模型 main 单线 +
  `F-<n>-<slug>` 功能点分支；AGENTS.md 写死记录与同步规则；
  `skills/promote/SKILL.md` 做晋级指令；本文件做实验记录。
- **结果与结论**：已落地。私有仓 main 已推；promote 经 F-1 验证可用；
  晋级路径为私有 main → 公共 main，develop 线已废（见 AGENTS.md 晋级规则 5）。

## F-1 顶部免责声明

- **目的**：页面顶部一条高亮、可关闭的免责声明，关闭记在 localStorage。
- **方法**：`#disclaim` 置于 body 首位，brass 底深字；× 关闭并写
  `localStorage.disclaim`；中英 i18n；560px 下 × 32px 靶区。
- **结果与结论**：已晋级到公共 main（无冲突）；build 过；免责声明顶部高亮、可关闭、localStorage 记忆。

## F-2 绑定 app 选择器

- **目的**：不让用户盲猜绑定名；给活窗口候选 + 自由文本兜底。
- **方法**：mgr 加 `GET /api/apps`（windows 走 PowerShell 取有窗进程名，其余走
  `ps -axo comm=` 取 basename 去重）；`#priv` 加 `list="applist"` datalist，加载时填充；
  取不到候选时退化为自由文本。仅改 freefall-mgr，不动 freefall 任何仓库。
- **结果与结论**：已晋级到公共 main（无冲突）；mac 442 候选、datalist 生效；Windows 显示名映射待验。
  Windows 复测两处缺陷已修：一是 `filepath.Base("")` 返回 `.` 而非空串，输出末尾换行的空行
  变成垃圾候选，改为先 trim、空行跳过再 Base；二是页面上看不到候选，根因是 :7878 跑的是
  F-2 之前的旧二进制（`/api/apps` 返 404、embed 的 HTML 无 datalist），不是代码没生效。
  构建产物统一为 `freefall-mgr.exe`，仓内不再留 `ffmgr.exe`。
