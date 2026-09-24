# HyAgent Target Product Learning Requirements V1

> 状态：CANONICAL TARGET REQUIREMENT EXTENSION / REWORK  
> 上游 Human Evidence：`RE-HUM-010`  
> 主需求文档：`docs/product/hyagent-product-requirements-v2.md`  
> 说明：本文件在 #82 REWORK 期间作为 Target Product Requirements V2 的受控扩展，补齐 Product Learning / Human Alignment。最终 Human Gate 前应与主 PRD 做一次文档收敛，避免长期形成重复主基线。

---

## PR-LEARN-001 — 真实开发与使用持续反哺 HyAgent

**State：ACCEPTED / STRATEGIC / PLATFORM / RE-HUM-010**

HyAgent 长期必须能够从真实 Goal、Human Correction、REWORK、Failure、Success、Evidence 与 Product Acceptance 中形成受治理的 Learning Candidate，并将验证后的经验反哺 Product、Governance、Domain Capability 和 Project Practice。

**Target Acceptance：** 任一已 Accepted 的 Guard / Pattern / Failure Signature / Experience 都能追溯来源、Replay、适用范围与 Promotion Authority，并能让后续 Goal 实际使用。

---

## PR-LEARN-002 — Human Correction 是一级学习事件

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-010 + RE-ADS-001**

Human 明确纠正系统理解、产品方向、范围或 Acceptance 时，HyAgent 不能只修改当前文档或 Task；必须判断是否触发 Impact Reconciliation、Failure Attribution 与 Learning Candidate。

**Target Acceptance：** 高影响 Correction 能传播到受影响 Requirement / Design / Decision / Work，并明确是否产生可复用 Candidate。

---

## PR-LEARN-003 — Learning 必须有作用域

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-010 + RE-ADS-001**

Learning Candidate 至少区分 `PROJECT / SCENARIO / DOMAIN / PRODUCT / GOVERNANCE / ORGANIZATION` 作用域，防止单项目特殊情况被错误提升成全局规则。

**Target Acceptance：** Promotion 前必须明确 scope、counterexample 与适用边界。

---

## PR-LEARN-004 — 单次成功或失败不能自动 Promotion

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-010 + RE-ADS-001**

Learning asset 遵守 `LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`，允许 `REJECTED`；Promotion 至少检查 provenance、root cause、作用域、正反例、Replay、Validation 与 Review Authority。

**Target Acceptance：** 单次 self-hosting 经验默认只能形成 Candidate；没有足够验证时不会成为后续 Goal 的默认治理规则。

---

## PR-LEARN-005 — HyAgent 自身开发持续 Dogfooding

**State：ACCEPTED / STRATEGIC / PLATFORM / RE-HUM-010**

HyAgent 自身开发长期使用与用户项目同一套 Requirement、Design、Execution、Evidence、Review、Delivery 与 Learning 语义。

**Target Acceptance：** 本产品开发中的沟通错误、治理失败、Provider/CI 故障、用户态设计偏差可以进入 self-hosting Evidence，并形成受治理 Candidate，而不是只留在聊天或复盘文本。

---

## PR-ALIGN-001 — 高影响输入识别语义层与时间视界

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009 + RE-HUM-010**

Owner/HyAgent 在理解高影响 Human 输入时，应区分：

- Authority：Correction / Decision / Requirement / Preference / Example / Question；
- Semantic Layer：Vision / Target Product / Release / Architecture / Detailed Design / Task / Evidence；
- Time Horizon：Long-term Target / Current Stage / Current Task / Temporary Constraint；
- Impact Scope：Artifact / Goal / Project / Product / Governance / Domain / Organization。

这些分类默认由系统静默完成，只在真正高影响歧义时请求 Human。

**Target Acceptance：** Product-level 输入不会因为附近正在讨论当前 Slice 而自动降为当前版本 Requirement；明确的 current task 也不会被自动扩展成长期产品重构。

---

## PR-ALIGN-002 — Target Product 与 Realization 有显式 Guard

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009 + RE-HUM-010**

Requirement / Product / Architecture Gate 前必须验证：长期目标是否被当前实现顺序、当前技术能力、现有代码或当前 Provider 污染，同时检查是否把长期考虑错误扩张到明确 bounded task。

**Target Acceptance：** Gate 能在提交 Human 前发现“当前不做 → 长期不需要”“当前难做 → Requirement 降级”“长期目标 → 当前 Task 必须全部实现”等错误推导，并进入 REWORK。

---

## 与既有 Requirement 的边界

本扩展不替代：

- `PR-REQ-003` Impact Reconciliation；
- `PR-CAP-003` Experience lifecycle；
- `PR-CAP-004` Failure Signature / Validation Recipe；
- `PR-CAP-008` Experience 从真实结果中持续增长。

新增的是：

> Human 沟通纠偏、产品自身 dogfooding 和真实工程失败，如何稳定进入上述 Experience / Failure / Pattern 生命周期，并让未来 Goal 自动受益。
