# 实验记录

每条一个功能点，四段：编号 / 目的 / 方法 / 结果与结论。失败的也留档。

## F-0 私有仓基础设施

- **目的**：把实验线从公共仓剥离：建私有仓、定分支模型、立记录与同步规则。
- **方法**：建 `elvuel/freefall-mgr-private`；本地一树双 remote（origin 公共 / priv 私有）；
  分支模型 main（稳定）/ develop（实验）/ `F-<n>-<slug>`（功能点）；AGENTS.md 写死
  记录与同步规则；`skills/promote/SKILL.md` 做晋级指令；本文件做实验记录。
- **结果与结论**：已落地。私有仓 main/develop 已推；promote 经 F-1 验证可用；
  公共仓 develop 自 main 新建后承载晋级。

## F-1 顶部免责声明

- **目的**：页面顶部一条高亮、可关闭的免责声明，关闭记在 localStorage。
- **方法**：`#disclaim` 置于 body 首位，brass 底深字；× 关闭并写
  `localStorage.disclaim`；中英 i18n；560px 下 × 32px 靶区。
- **结果与结论**：已 promote 到 public develop（无冲突）；build 过；免责声明顶部高亮、可关闭、localStorage 记忆。