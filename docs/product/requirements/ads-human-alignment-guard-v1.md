# ADS Human Alignment Guard V1

> 状态：VALIDATED CANDIDATE / PROMOTION HOLD  
> 来源：`RE-HUM-009`、`RE-HUM-010`  
> Replay：`human-alignment-guard-replay-v1.md`  
> 目标：在 Human-facing Requirement/Product/Architecture 工作进入稳定 Baseline 或 Human Gate 前，减少“系统理解层级正确但时间视界错误”“局部实现约束污染长期产品目标”以及“长期考虑错误扩张当前任务”这类问题。

---

## 1. Guard 不是问卷

本 Guard 默认由 Owner/系统静默执行，不把更多表单和确认步骤转嫁给 Human。

只有当不同解释会改变产品价值、长期范围、不可逆风险或 Acceptance 时才触发 Human Decision。

---

## 2. 输入分类

高影响 Human 输入至少解析：

| 维度 | 值 |
| --- | --- |
| Authority | CORRECTION / DECISION / REQUIREMENT / PREFERENCE / EXAMPLE / QUESTION |
| Semantic Layer | VISION / TARGET_PRODUCT / RELEASE / ARCHITECTURE / DETAILED_DESIGN / TASK / EVIDENCE |
| Time Horizon | LONG_TERM_TARGET / CURRENT_STAGE / CURRENT_TASK / TEMPORARY_CONSTRAINT |
| Impact Scope | ARTIFACT / GOAL / PROJECT / PRODUCT / GOVERNANCE / DOMAIN / ORGANIZATION |

系统应保留 confidence / ambiguity；不要求 Human 维护标签。

---

## 3. 默认解释规则

当 Human 明确讨论 Product Vision / Product Requirements / Product Design，但没有限定 MVP / 当前 Release：

> 默认按 `TARGET_PRODUCT + LONG_TERM_TARGET` 处理。

当 Human 明确讨论“本版本、当前阶段、这个 PoC、这次 Bug 修复”：

> 按 `CURRENT_STAGE / CURRENT_TASK` 处理；长期 Target 只能作为不变量/边界，不得扩张当前 Scope。

---

## 4. Gate 前七问

1. 这份 Baseline 表达的是 Target Product 还是 Current Realization？
2. 当前实现困难是否改变了长期 Requirement？
3. 哪些长期能力仅因为当前不做而消失？
4. Priority 是否实际上在表达实现顺序？
5. 当前设计扩到下一合理规模时是否要推翻核心对象/语义？
6. Human 之前的长期纠正是否已传播到全部受影响 Artifact？
7. 当前 Task 是否已有明确 bounded scope；如果有，长期考虑是否正在错误扩大当前交付？

任一关键问题无法合理回答：`REWORK`。

---

## 5. Correction 处理

高影响 Human Correction 不能只改当前文件：

```text
Human Correction
  → durable Evidence
  → Impact Reconciliation
  → Failure Attribution
  → Failure Signature Candidate
  → Guard/Pattern Candidate
  → Replay Plan
```

当前 Goal 修复与系统学习必须分别关闭。

---

## 6. Anti-overfitting

Guard 不允许把所有需求都扩大成“大而全长期规划”。

若 Human/Project 明确限定当前范围，Owner 必须尊重该范围；长期 Target 只负责不被误写，而不是强迫当前 Task 实现未来能力。

因此同时防止：

- **Myopia**：当前实现污染长期目标；
- **Over-expansion**：长期考虑污染明确的当前任务 Scope。

---

## 7. Replay Evidence

已通过五类 semantic replay：

- HyAgent 长期 Product Requirements；
- Huayan 长期产品 vs current frozen implementation；
- HyRemoteView 长期产品 vs G3 PoC；
- Huayan current-task build-system hardening；
- frozen contract current implementation。

Replay 文档：`human-alignment-guard-replay-v1.md`。

Owner Semantic Review：PASS。

当前未发现明显 Myopia false negative 或 Over-expansion false positive。

---

## 8. Promotion 状态

当前：

`VALIDATED CANDIDATE / PROMOTION READY AFTER MACHINE EVIDENCE`

尚未 Accepted，因为：

- deterministic replay validator 虽已落库，但 GitHub Actions Runner 尚未真正执行；
- Product/Governance 范围的 Promotion 需要对应 Authority；
- 单次 self-hosting 不能自动变成全局规则。

Internal Architecture 继续 HOLD。
