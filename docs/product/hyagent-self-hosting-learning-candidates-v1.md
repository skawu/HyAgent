# HyAgent Self-hosting Learning Candidates V1

> 状态：VALIDATED CANDIDATES / PROMOTION HOLD  
> 来源：`RE-HUM-009`、`RE-HUM-010` 及 Requirements/Product Design REWORK  
> Replay：`requirements/human-alignment-guard-replay-v1.md`  
> Owner Review：`product-learning-replay-review-v1.md`

---

## FS-HORIZON-COLLAPSE-001 — Target / Realization Horizon Collapse

### Signature

以下现象同时或部分出现时命中：

- 讨论对象是 Product Requirements / Product Vision；
- 文档以 Slice/Release/当前实现难度决定 Requirement 是否存在或是否重要；
- 长期能力仅因为“当前不做”而从 Target Product 中消失；
- Human 后续出现“不要只局限眼前 / 这是长期规划 / 以后也要考虑”等纠正；
- Roadmap/Slice 获得修改 Target Requirement Truth 的隐性 Authority。

### Root Cause

语义层级未显式分离：

`Target Product Truth`、`Realization Order`、`Current Task Scope`、`Implementation Constraint` 被 Owner 合并理解。

### Failure Attribution

- Owner / Design Failure；
- System / Governance Failure。

### Current State

`VALIDATED CANDIDATE`

已通过 HyAgent / Huayan / HyRemoteView / current-task / frozen-contract 多场景 semantic replay。

---

## G-HORIZON-SEPARATION-001 — Horizon Separation Guard

### Trigger

进入以下 Artifact 的 Owner Gate / Human Gate 前：

- Product Vision；
- Product Requirements；
- Product Design；
- System Architecture；
- Product Roadmap。

### Checks

1. Target Product 与 Realization 是否分离？
2. Requirement importance 是否被 current slice 替代？
3. 是否存在“当前不实现，所以长期不存在”的推导？
4. 如果删除当前实现限制，目标产品定义是否会改变？
5. 是否覆盖合理长期变化轴？
6. Roadmap 是否只描述兑现顺序，而没有修改 Requirement Authority？
7. 当前任务是否已经被 Human/Project 明确限定，若是，长期考虑是否正在错误扩大当前 Scope？

任一关键检查失败：Gate=`REWORK`。

### Current State

`VALIDATED CANDIDATE / PROMOTION READY AFTER MACHINE EVIDENCE`

Semantic Replay 已证明 Guard 同时防止 Myopia 与 Over-expansion；machine validation 仍被 GitHub Actions Runner 阻塞。

---

## P-TARGET-FIRST-REALIZATION-SECOND-001 — Target-first / Realization-second Pattern

### Applicability

适用于产品、需求、平台、长期系统能力设计。

### Pattern

先回答：

> 最终产品为了兑现愿景必须是什么？

再回答：

> 如何从简单到复杂实现？

稳定事实链：

`Evidence → Target Requirements → Target Product Design → Realization Profile → Architecture → Detailed Design → Implementation`

### Anti-pattern

`当前技术/资源/Slice → 功能清单 → 反推产品终态`

### Boundary

对于明确 current task，本 Pattern 只要求“不让 current task 改写长期 Target”，不要求 current task 实现长期能力。

### Current State

`VALIDATED CANDIDATE / PROMOTION READY AFTER MACHINE EVIDENCE`

---

## EXP-HYAGENT-SELF-001 — 垂直 Slice 必须由完整 Target Model 约束

### Evidence

HyAgent 自身产品设计先强调 real-use-driven vertical slice，在缺少独立 Target Product Model 时，Owner 将多项长期能力按 Slice 0 是否需要来判断，最终触发 Human `REWORK`。

### Candidate Learning

“从简单到复杂实现”和“面向最终目标设计”不是二选一：

- Target Model 保证长期方向不被近期实现污染；
- Vertical Slice 保证产品不是一次性大而全建设；
- Roadmap 负责连接二者。

### Current State

`VALIDATED CANDIDATE`

---

## Replay Evidence

已完成：

- Replay A — HyAgent Long-term Product Requirements；
- Replay B — Huayan Target Product vs current canonical implementation；
- Replay C — HyRemoteView Target Product vs G3 PoC；
- Replay D — Huayan current-task build-system hardening；
- Replay E — frozen contract current implementation。

Semantic Owner Review：`PASS`。

Deterministic validator 已落库：

- `tools/requirements/validate_human_alignment_guard_replays.py`
- `requirements/human-alignment-guard-replay-fixtures-v1.json`

但 GitHub Actions Runner 仍在 step 执行前失败，所以 machine evidence 尚未成立。

---

## Promotion Gate

Candidate 只有满足以下条件才可进入 Accepted Experience/Pattern：

- 真实 Evidence 可追溯；
- Root Cause 在多个案例中成立；
- 至少存在反例/边界测试；
- Guard 能在提交 Human 前发现同类问题；
- 不造成明显过度设计；
- Scope 明确；
- Machine Validation PASS；
- Owner Semantic Review PASS；
- 涉及 Product / Governance / Organization 级规则时，按对应 Authority 进入 Human/Organization Acceptance。

当前：`PROMOTION = HOLD`。
