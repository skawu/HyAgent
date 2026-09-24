# HyAgent Product Learning Requirement Candidates V1

> 状态：**CANDIDATE / WAITING TARGET REQUIREMENT INTEGRATION**  
> Human Evidence：`RE-HUM-010`  
> 说明：这些 Requirement 是本轮 self-hosting 新发现的长期产品需求。当前 #82 仍处于 REWORK，GitHub Actions deterministic validation 又被 Runner 基础设施阻塞，因此本文件先作为受控 Candidate；下一次 Target Requirement Registry V2 重建时必须合入 canonical PRD / validator，不允许遗失。

---

## PR-LEARN-001 — 真实开发与使用必须持续反哺 HyAgent

**State：ACCEPTED DIRECTION / DETAIL CANDIDATE**  
**Importance：STRATEGIC**  
**Horizon：PLATFORM**  
**Provenance：RE-HUM-010**

HyAgent 长期不能只是执行既定规则；它必须能够从真实 Goal、Human Correction、REWORK、Failure、Success、Evidence 和 Product Acceptance 中形成受治理的 Learning Candidate，并将验证后的经验反哺 Product、Governance、Domain Capability 和 Project Practice。

**Target Acceptance：** 系统能够证明某个已 Accepted 的 Guard/Pattern/Failure Signature 来自哪些真实 Evidence、在哪些场景验证、适用范围是什么，并让后续 Goal 实际使用它。

---

## PR-LEARN-002 — Human Correction 是一级学习事件

**State：CANDIDATE**  
**Importance：CORE**  
**Horizon：FOUNDATIONAL**  
**Provenance：RE-HUM-010 + RE-ADS-001**

当 Human 明确纠正系统理解、产品方向、范围或验收时，HyAgent 不能只修改当前文档/Task；必须判断是否触发跨 Artifact Impact Reconciliation、Failure Attribution 和 Learning Candidate。

**Target Acceptance：** 高影响 Correction 能追踪到所有受影响 Requirement/Design/Decision/Work，并明确是否产生 Failure Signature / Guard / Pattern Candidate。

---

## PR-LEARN-003 — Learning 必须区分作用域，禁止过度泛化

**State：CANDIDATE**  
**Importance：CORE**  
**Horizon：PLATFORM**  
**Provenance：RE-HUM-010 + RE-ADS-001**

Learning Candidate 至少能区分 `PROJECT / SCENARIO / DOMAIN / PRODUCT / GOVERNANCE / ORGANIZATION` 作用域。

**Target Acceptance：** 某 Project 的特殊约束不会被自动提升为全局 HyAgent 规则；跨项目通用 Guard 也不会被困在单项目 Chat History 中。

---

## PR-LEARN-004 — 一次成功或失败不能自动晋升 Accepted Experience

**State：CANDIDATE**  
**Importance：CORE**  
**Horizon：FOUNDATIONAL**  
**Provenance：RE-HUM-010 + RE-ADS-001**

Learning asset 遵守 `LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`，允许 `REJECTED`。

Promotion 至少考虑 provenance、root cause、适用范围、正反例、replay、validation 和 Review Authority。

**Target Acceptance：** 单次自托管经验默认只能形成 Candidate；没有 replay/validation 时不会进入后续 Goal 的默认治理规则。

---

## PR-LEARN-005 — HyAgent 自身开发必须持续 Dogfooding

**State：ACCEPTED DIRECTION / DETAIL CANDIDATE**  
**Importance：STRATEGIC**  
**Horizon：PLATFORM**  
**Provenance：RE-HUM-010**

HyAgent 自身开发应长期使用 HyAgent/ADS 的同一套 Requirement、Design、Execution、Evidence、Review、Delivery 和 Learning 语义。

**Target Acceptance：** 产品开发中的真实沟通错误、治理失败、Provider/CI 故障、用户态设计偏差可以进入 self-hosting Evidence，并形成可验证 Candidate，而不是散落在聊天或复盘文本中。

---

## PR-ALIGN-001 — 高影响输入需要语义层与时间视界识别

**State：CANDIDATE**  
**Importance：CORE**  
**Horizon：FOUNDATIONAL**  
**Provenance：RE-HUM-009 + RE-HUM-010**

Owner/HyAgent 在理解高影响 Human 输入时，应区分：

- `VISION / TARGET_PRODUCT / RELEASE / ARCHITECTURE / TASK`；
- `LONG_TERM_TARGET / CURRENT_STAGE / CURRENT_TASK / TEMPORARY_CONSTRAINT`；
- `CORRECTION / DECISION / REQUIREMENT / PREFERENCE / EXAMPLE / QUESTION`。

这些分类不要求 Human 填表；系统只在真正高影响歧义时询问 Human。

**Target Acceptance：** Product-level 输入不会因为附近正在讨论 Slice 0 就被自动解释成 Slice 0 Requirement。

---

## PR-ALIGN-002 — Target Product Truth 与 Realization 必须有显式防混淆 Guard

**State：CANDIDATE**  
**Importance：CORE**  
**Horizon：FOUNDATIONAL**  
**Provenance：RE-HUM-009 + RE-HUM-010**

Requirement/Product/Architecture Gate 前必须验证长期目标是否被当前实现顺序、当前技术能力或现有代码污染。

**Target Acceptance：** Gate 能发现“当前不做 → 长期不需要”“当前难做 → Requirement 降级”等错误推导，并在提交 Human 前进入 REWORK。

---

## 与现有长期需求的关系

这些 Candidate 不替代：

- `PR-REQ-003 Impact Reconciliation`；
- `PR-CAP-003 Experience lifecycle`；
- `PR-CAP-004 Failure Signature / Validation Recipe`；
- `PR-CAP-008 Experience 从真实结果中持续增长`。

它们补的是过去缺失的一层：

> **怎样把 Human 沟通纠偏和 HyAgent 自身开发实践稳定地进入上述 Experience/Failure/Pattern 生命周期。**

下一次 canonical integration 时应检查能否与现有 Requirement 合并，避免重复 ID/重复语义。