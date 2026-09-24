# HyAgent Product Design Documents

> 当前阶段：**LONG-TERM REQUIREMENTS + PRODUCT DESIGN REWORK — ACTIVE MAINLINE**  
> Overall Human Gate：**REWORK / NOT YET SUBMITTED**  
> Internal Architecture / Technology / Detailed Design / WBS：**HOLD**

## 当前产品主线

Human Authority：

- `RE-HUM-009`：长期目标不能被当前 Slice / 实现便利限制；
- `RE-HUM-010`：真实开发与 Human 纠偏必须受治理地反哺 HyAgent；
- `RE-HUM-011`：`继续`必须回归需求分析与产品设计主线，支撑性 blocker 不得抢占 Product Mainline。

当前正式主线：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Human Product Gate`

GitHub Actions、validator、Runner、Product Learning Promotion 等属于**并行支撑流**。它们可以阻塞相应 Evidence / Gate 证明，但不能冻结仍可继续的 Requirements Analysis / Product Design，也不能把 Human 变成基础设施调度者。

当前主线 Issues：#81、#82、#84。#34 只作为 Runner/Actions supporting blocker 并行跟踪。

---

## 当前 canonical 主基线

按以下顺序阅读：

1. **Requirement Evidence**  
   `docs/product/requirements/requirement-evidence-ledger-v1.md`
2. **Target Product Requirements V2**  
   `docs/product/hyagent-product-requirements-v2.md`
3. **Target Product Design V3**  
   `docs/product/hyagent-product-design-v3.md`
4. **Product Realization Roadmap V1**  
   `docs/product/product-realization-roadmap-v1.md`
5. **Requirement Registry**  
   `docs/product/requirements/target-product-requirements-registry-v2.json`
6. **Requirements ↔ Product ↔ Realization Traceability**  
   `docs/product/requirements/target-requirements-product-design-map-v2.json`

完整事实链：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Realization Profile → Internal Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

Architecture 当前没有解锁。

---

## 当前长期产品收敛

核心产品心智保持：

`Project → Goal → Design → Engineering → Decision → Delivery`

长期正式入口：**HyAgent Desktop**。

当前主 PRD 共 **130** 条长期 Requirement Candidate / Accepted facts。最近 Role Journey Review 新增并回收 9 项稳定长期需求：

- `PR-PROJ-007` — Low-burden Project Onboarding / Usable Project Baseline；
- `PR-REQ-004` — Goal Intake Synthesis-first；
- `PR-DES-004` — Design Impact Lens；
- `PR-ENG-009` — Human Takeover Work Package；
- `PR-VER-006` — Authority-aware Review Package；
- `PR-CAP-009` — Capability Candidate Inbox / Promotion Queue；
- `PR-SEC-007` — Fact Visibility / Ownership 可理解；
- `PR-SEC-008` — Policy Explainability；
- `PR-UX-010` — Goal Cognitive Resume / Since-last-visit。

此前已收敛的关键用户态 Requirement 继续有效：

- `PR-GOAL-007` — Human-legible Goal Operating View；
- `PR-GOAL-008` — Goal Type-aware Workspace / Projection；
- `PR-NFR-006` — Partial Degradation / Recovery 可理解；
- `PR-UX-008` — Human Interruption 必须可解释；
- `PR-UX-009` — Human-facing Progress 以结果/场景为中心。

---

## Product Design V3 当前关键用户行为

主 Product Design V3 已收敛：

- Home = Human Attention Center；
- Project Onboarding → `Usable Project Baseline`；
- Goal Intake = synthesis-first，而不是 prompt-first/task-first；
- Goal Operating Workspace 七个逻辑工作面；
- Cognitive Resume / Since-last-visit meaningful change digest；
- Scenario-first / Outcome-first Progress；
- Goal Type-aware Projection；
- Design Impact Lens；
- Human Takeover Work Package；
- Progressive Engineering Drill-down；
- Authority-aware Review Package；
- Human Decision scarcity / explainability；
- Delivery / Engineering Acceptance / Human Product Acceptance 分离；
- Capability Candidate Inbox / Promotion Queue；
- Fact Visibility / Ownership；
- Policy Explainability；
- Partial Degradation / Recovery；
- Local / Team / Enterprise semantic continuity；
- Desktop-native multi-window / multi-monitor Working Set；
- Product Learning / Self-hosting。

新 work surface（Resume Digest、Impact Lens、Review Package、Takeover Package、Candidate Inbox）全部是 canonical facts 的 projection / work surface，**不是新的 canonical product object**。

---

## Role Journey / User Operating Model

Supporting Review：

`docs/product/role-journey-review-v1.md`

该文档没有 Product Authority，只用于 Gap / replay evidence。六类 Journey：

1. 产品 / 项目负责人；
2. 技术 / 架构负责人；
3. 一线工程师 / Human Executor；
4. Domain / Capability Maintainer；
5. Reviewer / Approver；
6. Team / Organization Admin。

统一检查 Trigger、User Goal、Entry Point、first view、silent Owner work、Human required/not-required work、Decision、Engineering drill-down、Failure/Recovery、Delivery、Acceptance、Learning、Desktop-native opportunity、Local/Team/Enterprise difference、Pain Point 与 Product Gap。

当前没有发现需要建立 Persona-specific 平行产品模型，也没有新的 Human Product Direction 冲突。

---

## Supporting Product Documents Authority

Supporting 文档只允许：

- 展开 canonical Requirement / Product Design；
- 提供 Journey / Replay / Gap / Review Evidence；
- 提供下游 UX detail。

它们不得：

- 重新定义长期 Product Requirement；
- 用 Slice 0 / 当前实现限制 Target Product；
- 使用 Task/PR/CI 取代 Goal Progress；
- 建立第二套 Goal/Design/Review/Acceptance 生命周期；
- 使用 `PASS CANDIDATE` 作为顶层 Gate。

顶层 Review / Gate 只使用：

`PASS / REWORK / HUMAN_DECISION`

Candidate 只用于 Artifact / Experience 生命周期。

`role-based-user-journeys.md` 的旧角色化表达已由 `role-journey-review-v1.md` 和主 Product Design V3 吸收；旧文件只保留 provenance/reference，不拥有当前 Authority。

`end-to-end-product-journey-v1.md` 继续作为 Journey evidence，但其 Resume / Handoff 等稳定结论以主 PRD / Product Design 当前内容为准。

---

## Product Learning / Self-hosting

Product Learning 已收敛进主 PRD / Product Design，不再由平行 extension 拥有 Authority。

当前已存在的 self-hosting candidates：

- `FS-HORIZON-COLLAPSE-001`；
- `G-HORIZON-SEPARATION-001`；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`；
- `EXP-HYAGENT-SELF-001`。

`RE-HUM-011` 暴露的 Mainline Displacement 风险继续作为 Candidate Evidence 观察，不能因一次实例自动 Promotion 为全局 Guard。

---

## 当前 Gate

- Requirements Analysis：**ACTIVE / REWORK**；
- Target Product Requirements V2：**REWORK**；
- Target Product Design V3：**REWORK**；
- Role Journey Reconciliation：**PASS**（supporting semantic review，不等于 Human Product PASS）；
- Requirement ↔ Product Design Traceability：**UPDATED / REVIEWING**；
- Supporting Document Authority Cleanup：**ACTIVE**；
- Deterministic Validation：**PARALLEL BLOCKED BY #34**；
- Human Long-term Product Gate：**NOT YET SUBMITTED**；
- Human Decision：**NOT REQUIRED**；
- Internal Architecture：**HOLD**。

当前下一责任：完成新增 9 项 Requirement 的 duplicate/overlap/horizon/authority semantic review，清理 Supporting Document Authority drift，更新 #81/#82/#84 与 Draft PR #32 的正式状态，然后再判断是否形成 Human Product Review Candidate。