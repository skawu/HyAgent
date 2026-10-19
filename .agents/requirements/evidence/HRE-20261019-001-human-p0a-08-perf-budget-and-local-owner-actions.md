# HRE-20261019-001 — Human 裁定 P0A-08 性能预算不拆分、判 PERF FAIL；并授权本地 Owner 执行本地动作

- Evidence ID: `HRE-20261019-001`
- Date: 2026-10-19
- Type: Human Performance Gate Decision + Local Execution Authorization
- Status: ACTIVE / BINDING
- Source: Human 在本地 Owner 接手会话中对结构化问题的直接选择（IDE 会话，非 GitHub 评论）
- Scope: #91 P0A-08 / TP-02 / TP-24；PR #137、PR #142；Technology Selection V3 客户端绑定；#126 D1/D2 执行优先级

## Raw Human input (verbatim)

问题一「性能预算口径如何裁定？」的 Human 选择：

> 维持硬指标并判 PERF FAIL(#91 记为性能未达标，转为 REWORK / 重新技术选型，不进入验收)

问题二「在口径未定的这段时间，允许我执行哪些本地动作？」的 Human 选择（多选，全部选中）：

> 安装 Go 1.27.1 并复验(恢复本机 Go 工具链，对 4bea7d1 / c62d518 重跑 build/vet/test/LF 格式门，产出真实机器证据), 发布 #91 接管记录(把本轮接手事实、环境边界与门禁写入 #91 评论（外部发布动作）), 清理 prunable worktree 元数据(对目录已不存在的 .wt-142 执行 git worktree prune，不动分支与提交), #126 D1/D2 临时资产治理(盘点并推进 ADS scratch 治理（需先确认其与 #91 的优先级）)

## Provenance

- 触发上下文：本地 Owner 于 2026-10-19 接手 #91 后，报告当前唯一口径阻塞为性能预算，并列出三项候选（拆分预算 / 分档目标 / 维持硬指标）。
- Human 未选择前两项，选择**维持硬指标**并明确要求判定 `PERF FAIL`、转入 REWORK / 重新技术选型、不进入验收。
- 该 Human 事件发生在 GitHub 之外的交互通道；本条 Evidence 是其规范存档，不改变其 Authority。历史 `HRE-20261010-002` 仍然有效：`<=512 MB` 与 `<1%` 是需真实测量并达到的工程预算，不得在未获 Human 新授权时静默上调或分档。

## 相关既测事实（不是本条 Human 原文）

2026-10-19 本地机器测量（#91 评论 05:00Z，head `c62d518` / `4bea7d1`）：

- 连接态 5 分钟窗口均值 **583.6 MB / 2.19 % 单核**，末分钟 1.22 %，整机 0.09 %；
- 目标为 **combined memory <=512 MB** 且 **Core CPU <1 % mean over 5 minutes**（4C/8GB 参考机，WebView2 子进程计入）。

## Interpretation (not part of the Human quote)

- 硬指标维持不变；当前实现被判 `PERF FAIL`，不是 `PERF_REWORK` 的软性偏离，而是验收结论：**#91 不进入 Engineering Acceptance**。
- 授权范围仅限本地动作：工具链恢复、机器证据复验、#91 记录发布、prunable worktree 元数据清理、#126 D1/D2 盘点。**未**授权合并 PR、未授权修改已接受 Product/Architecture/Technology 语义、未授权替换技术栈。
- 「重新技术选型」的候选与结论必须再次经 Human Technology Authority，本地 Owner 只能提供有证据的候选与影响分析。
