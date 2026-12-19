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

## F-3 UI harness 修绿

- **目的**：`.probe` 的 UI harness 自 `b095782` 起就是红的，promote 的 gate 因此形同作废；
  把它修绿，并顺手堵掉绿里藏的死断言。
- **方法**：VM 上下文补 `AbortController`（缺它则每次 `api()` 都 ReferenceError，被
  refresh 的 catch 吞掉，`S` 恒为 null）；`setInterval` 改为收集数组（页面注册了
  refresh + checkStale 两个，旧桩只留最后一个）；元素桩补 `setAttribute`/`getAttribute`、
  `scrollHeight`/`clientHeight`、`scrollIntoView`；D8 改为触发页面自己的 scroll 处理器
  来解除 pin；D17b 先设 `mode=dry-run`（否则 runTask 在 `act()` 前就 return）；D7 删除档案
  改调 `confirmYes()`；D10 三条改读小写 `port` 且设 `#sport`（原来读 `.Port`、设 `#port`，
  三条恒真）；补 D18 三条覆盖 `syncRunGate`。产品侧只有一处：`confirmYes` 改为
  `return act(...)`，让 harness 能 await。
- **结果与结论**：gate 绿，API 16/16、UI 29/29，exit 0。D10 的值从 undefined 变成
  9401/9401/99999，断言重新 capable of failing。两个专家会诊过：Frontend Developer
  判 ship it（`confirmYes` 仅两个调用点，无人依赖返回值）；验收判 ACCEPT 并揪出
  D10 三条死断言，已修。遗留未修：`refresh` 的 catch 把「服务挂了」和「前端自己报错」
  混为一谈，超时也只显示「连不上管理程序」。

## F-4 主动刷新 APP 列表

- **目的**：候选是加载时的快照，新开的 app 不会出现；给一个手动重读的入口，
  不让 operator 靠重载整页或盲猜。
- **方法**：绑定 app 那行加 `#apprefresh` 按钮（`.launchrow` 的行级兄弟，
  `flex:0 0 auto`，带 `.tip`）；`loadApps(manual)` 加 in-flight flag `appsBusy`、
  失败时 toast（网络失败映射到 `t('unreachable')`）、加载失败也说话；成功不 toast
  （toast 是错误面）；空候选 toast 带下一步；`render()` 的 disabled 表加
  `apprefresh`；中英 i18n `appr`/`apprt`/`aprempty`/`apprload`。
- **结果与结论**：gate 绿，API 16/16、UI 29/29。四专家会诊：UI Designer 指出按钮
  原在 `.lgrow` 的 column flex 里被 stretch 成 150px 全宽并把标签顶高约 38px，已挪出；
  Frontend Developer 指出 `:1002` 未 guard 会整页死、网络失败漏英文、disable 丢焦点，
  已修；PM 判成功 toast 用 clay 是失败色、缺 `.tip`、空候选缺下一步，已修。
  遗留：候选快照的「年龄」没有可见信号，PM 建议另开功能点。
