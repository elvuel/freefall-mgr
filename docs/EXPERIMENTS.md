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

## F-5 按需启动绑定 app

- **目的**：background 模式要求绑定 app 已经开着，operator 得先自己去 Finder 里找、
  去开、再回来填名字。把「找到应用、起起来、等它开窗、给它个短名」收进发射台一行。
  其二，serve 端口不得越界进档：99999 不是端口，存进去后「控制」面板预填出来像默认值，
  故 `POST /api/profiles` 须校验 1–65535。
  其三，`mode drive` 须真能连上 brain：客户端那句「Socket is not connected」是 brain
  关会话的结果不是原因，四层门（brain 的 `--drive`、影子副本缺参数与接线、`modes`
  门控、run 拨错端口）都要打通。此条原记在 F-6，但 F-6 编号尚未到，并入本条。
- **方法**：新增 `apps.go`：`ScanApps()` 按平台扫源（mac `/Applications`、
  `/System/Applications`、`~/Applications` 读 Info.plist 取 localizedName 与
  CFBundleExecutable；win App Paths HKLM+HKCU 加开始菜单 `.lnk`，等级读 PE
  IMAGE_SUBSYSTEM；linux `/usr/share/applications` 与 `~/.local/share/applications`
  读 `.desktop`，NoDisplay 或无 Exec 记 none），产出 `AppEntry{Display,Exec,Path,Tier}`，
  Display 是绑定键、Exec 只做交叉核对，Tier 为 none/ax-only/ui-only。
  `Store.Aliases map[string]string` 随 profiles.json 存盘（0600）。路由五条：
  `GET /api/apps/table`、`GET /api/apps/resolve?name=`（查无此 app 返 404）、
  `POST /api/apps/launch`（spawn 后轮询该 pid 是否拥有窗口，8 秒超时则把 tier 降级
  并给出理由）、`POST /api/apps/alias`、`DELETE /api/apps/alias?alias=`；
  `handleApps` 原样保留。mac 的 `open` 是启动器不是 app，故 pid 另由 `pgrep -x` 解析。
  前端在 `#priv .lgrow` 后加一条 `.bindrow`（`flex:1 1 100%`，gap 8），顺序为
  等级徽章 → 别名 → 启动 → 记住的药丸；徽章复用 `.tag`、tier 为 none 时隐藏、
  自带 tip 且是 label 的兄弟而非其子；启动键默认几何加 min-width 防抖宽，四态
  idle/launching(aria-busy)/launched(ok-green)/timeout(err-clay + danger 边)，点击重arming；
  别名写 localStorage（按 display 键）并以真名为 value 注入 `#applist`；药丸为最近三次
  启动、倒序、各填 `#priv`，空则整行不出现。`.bindrow` 是 div 兄弟，故其后三列的
  `nth-of-type` 由 4/5/6 改为 5/6/7。560px 下别名独占一行、启动键 32px、药丸换行 32px。
  文案中英各一条：applnone/applfail/applslow/applaempt/aliasdup；toast 是唯一错误面，
  成功不响。
  drive 连通四层：`proc.go` StartServe 传 `--drive`；`.ffpatch/freefall/cli.py` 补
  `--drive` 参数与 `cfg.drive_allowed = True` 接线（影子副本两者皆无，传了也 exit 2）；
  `.ffpatch/freefall/server/session.py` 的 `validate_mode` 只在客户端真发了 `modes`
  时才按 modes 门控（空列表＝未声明），drive 的真正门是 consent；`handleRun` 从 brain
  handle 取到档案后改拨 `pr.port` 而非档案的 port。
- **结果与结论**：已落地。三平台扫描出表、五端点通、绑定行四态按钮与别名/记住 pills 生效；
  probe 29/29。验收揪出三处已修：ax-only 不再空等 8s 报未响应（进程活即 ready）、
  别名 localStorage 死写删除、windows tasklist 滤镜加引号。
  三专家会诊后绑定人群改对：`handleApps` 不再是「有窗进程名」，改为 ScanApps 的
  Display 全集 ∪ 运行中有窗的（运行只作标注，进 option label），滤掉系统宿主，
  mac 只认 `.app/` 捆绑可执行，所有 exec 加 5s deadline；按钮旁 `#appcount` 报
  「N · HH:MM」，tip 文案改说人群；删 stray `ffmgr.exe`。focus 到输入框不打开
  datalist 弹层，故不靠它给反馈。probe 补不了这个控件的断言：harness 里
  `loadApps` 的 await 不 settle，原因未明，记为已知缺口。
  「没启动的 app 由 mgr 起起来」这条目标另修一处：`open` 在 app 出现前就返回，
  单次 `pgrep -x` 抢跑落空，fallback 到已死的启动器 pid，就绪轮询于是等一个
  没有窗的 pid，每次启动都报迟。`appPid` 改为按名轮询至多 2s 再 fallback；
  Calculator 实测 `ready:true`、tier ui-only、pid 为真 pid。
  另：D11e 自 D10c 不再复位 `#sport` 起就是红的（遗留 99999 存进档），与 F-5 无关，
  复位一行修绿。
  端口校验一度不在 F-5 上，F-5 的 gate 跑一遍就把 99999 写回真实 store，故又看见；
  校验现随 F-5 落地，不再靠别处兜着。
  drive 连通：裸 ws 探针带 `modes`+`drive_consent`+`capture:"app"` 得 `session.created`；
  真客户端打 patched brain 亦通；mgr 全流程 run 起初仍 ENOTCONN，查因不在客户端
  （build 于 12-19，晚于 12-15 的 modes 提交）而在 `handleRun` 拨错端口，改拨
  `pr.port` 后达 `session.created`。余 `missing_key`（未 export OPENROUTER_API_KEY）
  属环境非代码。
