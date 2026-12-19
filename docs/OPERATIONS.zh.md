# freefall-mgr 0.3.0 运行操作手册

面向三类机器：Windows、正常 Mac（macOS 14+ / arm64）、老 Mac（old-gangster：macOS 13 / x86_64 / Swift 5.8）。
概念、快速上手、准备脚本、详尽说明与故障排查都在这一份里。

---

## 1. 两个可执行程序，别混

freefall 装两个东西，freefall-mgr 管理它们：

| 角色 | Windows | macOS | 作用 |
|---|---|---|---|
| brain | `freefall-brain.cmd` | installed app 或 venv 启动器 | Python，`-m freefall.cli serve`，监听 ws，做规划 |
| client | `freefall-windows.exe` | `freefall-client`（Swift） | 原生，抓屏 / 注入输入 / 连 brain 执行 |

brain 必须先跑起来，client 才能连上去执行。反过来不成立。

---

## 2. 快速上手

### 2.1 Windows

```powershell
# 准备（见 scripts/prepare-windows.ps1）
.\scripts\prepare-windows.ps1
go build -o freefall-mgr.exe .
.\freefall-mgr.exe
```

浏览器自动开 `http://127.0.0.1:7878`。

### 2.2 正常 Mac（macOS 14+）

```sh
./scripts/prepare-mac.sh          # 检测环境、装/验 freefall
go build -o freefall-mgr .
./freefall-mgr
```

不设 `-old-gangster` 时，brain 走 installed Freefall.app（installDirs 优先）。

### 2.3 老 Mac（old-gangster）

```sh
./scripts/prepare-mac.sh --old    # 建 freefall 检出 + venv
go build -o freefall-mgr .
./freefall-mgr -old-gangster -freefall-repo ~/my/freefall
```

`-old-gangster` 也可省略：环境检测（darwin + x86_64 + macOS 13）会默认打开。
`-freefall-repo` 指任意 `elvuel/freefall`（`og` 分支）检出；不指则用 `$HOME/projects/freefall`。

---

## 3. 准备脚本

| 脚本 | 平台 | 做什么 |
|---|---|---|
| `scripts/prepare-mac.sh` | macOS | 检 arch / macOS 版本 / swift / go；`--old` 时建 freefall 检出 + venv 并装依赖 |
| `scripts/prepare-windows.ps1` | Windows | 检 go / python；确认 freefall 安装或检出 |

两个脚本都幂等，可重复跑。

---

## 4. 构建

```sh
go build -o freefall-mgr .        # macOS / Linux
go build -o freefall-mgr.exe .    # Windows
```

`web/` 是 go:embed：**改 index.html 必须重新 build**，只重启不生效。

老 Mac 额外需要：Swift 5.8+ 工具链（Xcode 14.3 即可），freefall 检出里的 `app/` 能
`swift build -c release` 出 `freefall-client`。

---

## 5. 运行与 flags

```
-addr            监听地址，默认 127.0.0.1:7878
-brain           大脑启动器路径（留空自动寻找）
-client          原生客户端路径（留空自动寻找）
-open=false      不自动开浏览器
-old-gangster    老 Mac 特例：大脑用仓库 venv 启动器
-freefall-repo   freefall 检出路径（old-gangster 的 venv 来源）
-watchdog <pid>  看门狗模式：等该 pid 死，杀掉端口上的 brain
```

绑定 `0.0.0.0` 时日志会警告无鉴权；浏览器仍开 loopback。

---

## 6. 档案 / keys / provider

左栏是档案（profile）：name、provider（`vendor:model`）、decider、port、base_url、key、drive。

- provider 的 vendor 决定实现；base_url 是单覆盖，挂在 provider 串自带的 vendor 上。
- openai-compatible 拼 `{base_url}/chat/completions`，所以 base_url **要带 `/v1`**。
- key 镜像到 Store.Keys 的 vendor 下，由 Env 注入。
- decider 留空 = 用档案自己的 provider 走 structured decider。
- `drive: true` 写 `drive_allowed = true`，允许非启动 app 的 client 要 Drive。

---

## 7. 运行模式

| 模式 | 行为 |
|---|---|
| dry-run | 不真动鼠标键盘 |
| background | 单绑定 app，禁修饰键快捷键，坐标点击 |
| drive | 真鼠标键盘，需 drive 许可 |

绑定 app（private）时 client 只抓该 app 的窗口。

---

## 8. old-gangster 特例

- 检测：darwin + x86_64 + `sw_vers` 13.x → 默认开。
- header checkbox 镜像/翻转（`POST /api/old-gangster`），开→brain 换 `scripts/dev-brain.sh`。
- 启动器解析：`FREEFALL_VENV` → `FREEFALL_REPO` → `$HOME/projects/freefall`。
- 该路径是**全局**设置（`Store.FreefallRepo`、`POST /api/freefall-repo`）；old-gangster
  开启时 header 出现输入框，路径不含 freefall `og` 检出（`.git` + freefall remote +
  `og` + `src/freefall`）时旁边显示原因。state 另带 `repoFromFlag`，仅当当前值来自
  `-freefall-repo` 时为真；UI 保存即清除。
- 抓屏：macOS 13 上 SCK 枚举 hang，回退 mss（brain）/ CoreGraphics（client）。
- TCC：Screen Recording + Accessibility 授给**宿主 app**；按 cdhash 记，client 重建后需重授。
- 显示器睡眠时 CG 返回 nil，跑前 `caffeinate -u`。

详见 [docs/og-branch-old-mac.md](og-branch-old-mac.md)。

---

## 9. 权限（TCC）

macOS 需授两项给跑 mgr 的宿主 app：屏幕录制、辅助功能。Windows 无此门槛。
授权后**重启 mgr** 才生效（TCC 按进程缓存）。

---

## 10. 故障排查

| 现象 | 原因 / 处置 |
|---|---|
| `no frames captured` | 看是 TCC 还是枚举 hang；老 Mac 走 CG 回退，确认显示器醒着 |
| `Socket is not connected` | brain 以 1008 拒了 session；看 brain 日志的 refusal 原因（drive 未许可） |
| client 打印 usage | 参数拼错：Swift client 要子命令 `connect` 在前 |
| brain 找不到 | installDirs 无 installed app 时给 `-brain` 或开 old-gangster |
| 改了 UI 不生效 | go:embed，必须 rebuild |
| 补全/终端异常 | 与 freefall 无关，见各自 shell |

---

## 11. API 参考

```
GET  /api/state
POST /api/profiles            body = Profile（扁平）
DELETE /api/profiles
POST /api/activate?name=
POST /api/keys                {profile, values, clear}
GET  /api/import
POST /api/serve/start         {name}
POST /api/serve/stop
POST /api/run                 {text, live, private, brain, max_turns, seconds, mode}
POST /api/run/stop
POST /api/log/clear
POST /api/old-gangster        {on}
POST /api/freefall-repo       {path}
```

---

## 12. 存储

档案在 `os.UserConfigDir()/freefall-mgr/profiles.json`
（macOS: `~/Library/Application Support/…`；Windows: `%APPDATA%`）。
每个 brain 的 profile TOML 写在进程旁，`--config` 指向它。