---
id: HRE-20261020-001
type: human_requirement_evidence
subject: Human 批准并确认 #126 D2 历史 ADS-scratch 资产安全清理
date: 2026-10-20
source: Agent 询问 + Human 交互选择（"删除（推荐）" 双向确认）
related: #126, HRE-20261008-001/002/003, PR #127, PR #128, implementation commit 7c79678
scope: ADS-owned AI development scratch assets (Gate D2)
status: ACTIVE
---

## 1. 原始询问与 Human 选择

Agent 对历史与本轮 ADS-scratch 资产做了只读盘点，并就删除范围提出两个独立交互问题；Human 对两者均选择 **"删除（推荐）"**：

- Q0（Agent 自身越界残留）：`%TEMP%/hyagent-lf-094031`、`hyagent-lf-110835`、`hyagent-lf-182213`（共约 28 MB，gofmt 门的 git-archive 提取目录）、`hyagent-commit-msg7.txt`、`hyagent-commit-msg8.txt`（提交信息临时文件）。
  → Human 批准删除。
- Q1（前序执行历史资产）：`%TEMP%/ads-89`（2026-10-16）、`%TEMP%/ads-r3-88`（2026-10-17），均为 0 MB 空目录，非本轮所属。
  → Human 批准作为 D2 历史清理删除。

## 2. 删除前只读盘点（2026-10-20，事实基础）

- 物理根 `F:\workspace\HyAgent`：仅 `HyAgent`（仓库）与 `huayan`；无 ADS-scratch 目录；10-08 报告提及的约 58 个根级脚本与 `.tmp-g4` 在当前物理根中**不存在**（HISTORICAL_UNVERIFIED：无 durable 清理记录可查，不能断言当时受控清理）。
- 仓库 `HyAgent`：`git status` 干净，无未跟踪 scratch 文件；仓库内 `.ads/` 不存在。
- 唯一残留为 `%TEMP%` 中的 `ads-89` / `ads-r3-88` 与本轮回合的 `hyagent-lf-*` / `commit-msg*`。

## 3. 执行结果（已执行）

- 7 项全部按批准删除：`hyagent-lf-094031`、`hyagent-lf-110835`、`hyagent-lf-182213`、`hyagent-commit-msg7.txt`、`hyagent-commit-msg8.txt`、`ads-89`、`ads-r3-88`。
- 删除后复检：`%TEMP%` 中 `^ads|^hyagent` 模式匹配项为零；物理根仅剩 `HyAgent` 与 `huayan`；仓库未跟踪文件为零。

## 4. 结论与状态

- 截至 2026-10-20，工作空间内 ADS-scratch 资产**零残留**：无 UNKNOWN_OWNER 目录、无越界临时文件、仓库与物理根干净。
- `ADSScratchStatus` 由 `NOT_CLEAN` 转为 **CLEAN**（针对 scratch 资产维度；不替代 Project Git clean 或其它治理维度）。
- 10-08 Executor 报告中的具体 UNKNOWN_OWNER 项（58 根脚本 / `.tmp-g4`）当前不可定位，记为 HISTORICAL_UNVERIFIED，不作为当前未清理证据。
- D1 机制（写不出绑定外、未登记即 UNKNOWN_OWNER 且永不自动删）已上线，从根本上阻止此类越界散落再次发生。

## 5. 非目标 / 边界

- 本次仅清理 ADS-scratch 资产维度；未触碰 `huayan` 项目、IDE/toolchain/Human 文件、系统目录或其它工作树。
- 删除属 Human 已授权可逆操作（空目录 + 越界临时物），不触及任何 durable Evidence 或活动执行。
- 机器 PASS / 清理完成 ≠ Engineering Acceptance；#126 整体仍待 Owner Review 与 Human Authority 收口。
