# 为什么有 `og` 分支（freefall-mgr 侧）

中文版。`og` 是让 freefall-mgr 在老 Intel Mac（macOS 13.7.8 / x86_64）上驱动 freefall
的分支，同时正常 Mac 仍用 installed Freefall.app、Windows 仍用 Windows 二进制。
freefall 侧的故事在 `~/projects/freefall/docs/og-branch-old-mac.md`；这里是 mgr 的一半。
英文版：[og-branch-old-mac.md](og-branch-old-mac.md)。

## mgr 需要改什么

- **client 名**：darwin 上 client 候选原是裸 `freefall`，`LookPath` 会撞上 venv 的
  *Python 大脑入口*。macOS client 是 Swift 产物 `freefall-client`。见 `find_bin.go`。
- **client CLI**：Swift client 要子命令和不同 flag（`connect`、`--target-app`、`--once`、
  `--drive-consent`），与 Windows 二进制（`--private`、`--seconds`、`--yes`）不同。
  `proc.go` 现按 OS 分支。
- **Drive**：freefall 的 Drive 门只认 config（`drive_allowed`）；档案字段 `drive` 写进
  profile TOML。
- **`.ffpatch` 引导**：原假设安装布局（`Dir(brain)/brain/python/…`）并对 dev 启动器触发；
  现加存在性守卫。

## 机器标识：`old-gangster`

- `compat.go` 的 `detectOldGangster()` = darwin + x86_64 + `sw_vers` 13.x。命中即默认开。
- header checkbox 镜像/翻转（`POST /api/old-gangster`），开→brain 换 `scripts/dev-brain.sh`。
- `-old-gangster` 强制开；`-freefall-repo <path>` 指 freefall 检出（启动器读
  `FREEFALL_VENV` → `FREEFALL_REPO` → `$HOME/projects/freefall`）。
- 该路径是全局设置（`Store.FreefallRepo`、`POST /api/freefall-repo`），old-gangster
  开启时 header 有输入框；`repoCheck` 标出非 freefall `og` 检出的路径。

## `og` 上的提交

`c71bf35` client 接线 · `a5f66b3` old-gangster 选择器 · `b6f92c0` checkbox + 检测 ·
`16ebe6b` 按 env 定位仓库 · `9cbb098` README。

## 正常 Mac 不取的部分

检测不命中（macOS 14+ 或 arm64），选择器保持关，FindBin 的 installDirs 路径照旧命中
installed Freefall.app。Windows 不受影响。