# HyAgent 角色化用户 Journey V2 — Provenance Only

> 状态：**SUPERSEDED / PROVENANCE ONLY**  
> 原上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> 当前替代：`docs/product/role-journey-review-v1.md` + `docs/product/hyagent-product-design-v3.md`  
> Authority：**NONE**

---

## 1. 退役原因

本文曾用于验证不同责任角色如何使用同一套：

`Project → Goal → Design → Engineering → Decision → Delivery`

其核心结论仍然成立：

- Role-aware 应理解为 responsibility-aware / authority-aware projection；
- 同一个 Human 可以在不同 Goal / Work 中承担不同责任；
- 不需要为 Persona 建立平行 Product Model；
- 产品负责人、技术负责人、工程师、Reviewer、Capability Maintainer、Admin 应看到不同默认深度，但共享同一事实模型。

但本文早期 Review 使用过 `PASS CANDIDATE` 顶层结论，并且没有覆盖当前 Role Journey Review 要求的完整字段，也早于以下长期产品行为的正式回收：

- Goal Cognitive Resume / Since-last-visit；
- Goal Intake Synthesis-first；
- Design Impact Lens；
- Human Takeover Work Package；
- Authority-aware Review Package；
- Capability Candidate Inbox / Promotion Queue；
- Fact Visibility / Ownership；
- Policy Explainability；
- Low-burden Project Onboarding / Usable Project Baseline。

继续维护本文会形成重复的 Role Journey Authority，因此从当前基线开始退役为 provenance/reference。

---

## 2. 当前正式事实位置

长期 Requirement：

`docs/product/hyagent-product-requirements-v2.md`

长期 Product Design：

`docs/product/hyagent-product-design-v3.md`

当前完整六角色 Journey Review / Gap / Replay Evidence：

`docs/product/role-journey-review-v1.md`

其中覆盖：

1. 产品 / 项目负责人；
2. 技术 / 架构负责人；
3. 一线工程师 / Human Executor；
4. Domain / Capability Maintainer；
5. Reviewer / Approver；
6. Team / Organization Admin。

并按统一字段检查 Trigger、Goal、Entry、first view、silent Owner work、Human required/not-required work、Decision、Engineering drill-down、Failure/Recovery、Delivery、Acceptance、Learning、Desktop-native opportunity、Local/Team/Enterprise difference、Pain Point 与 Product Gap。

---

## 3. Gate 语义

顶层 Gate 只使用：

- `PASS`；
- `REWORK`；
- `HUMAN_DECISION`。

`Candidate` 只用于 Artifact / Experience 生命周期，不再使用 `PASS CANDIDATE` 作为 Review Gate。

本文不再参与当前 Product Gate，也不得被后续 Architecture / Implementation 当成独立 Requirement 或 Product Design Authority。