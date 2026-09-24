# HyAgent Product Design Documents

> 当前阶段：**LONG-TERM REQUIREMENTS + PRODUCT DESIGN REWORK — ACTIVE MAINLINE**  
> Human Gate：**REWORK / NOT YET READY FOR REVIEW**  
> Internal Architecture / Technology / Detailed Design / WBS：**HOLD**

## 当前产品主线

Human 已再次明确：`继续`必须沿 HyAgent 需求分析与产品设计主线推进。

当前正式主线：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Human Product Gate`

GitHub Actions、validator、Runner、Product Learning Promotion 等属于**并行支撑流**。它们可以阻塞相应 Gate Evidence，但不能冻结仍可继续的 Requirements Analysis / Product Design，也不能把 Human 变成基础设施调度者。

对应 Human Evidence：

- `RE-HUM-009`：长期目标不能被当前 Slice / 实现便利限制；
- `RE-HUM-010`：真实开发与 Human 纠偏必须受治理地反哺 HyAgent；
- `RE-HUM-011`：继续必须回归需求分析与产品设计主线，支撑性 blocker 不得抢占 Product Mainline。

当前主线 Issue：#84 `[产品设计][P0][ACTIVE] HyAgent 长期需求分析与用户态产品设计深化`。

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
5. **Requirements ↔ Product ↔ Realization Traceability**  
   `docs/product/requirements/target-requirements-product-design-map-v2.json`

完整事实链仍是：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Realization Profile → Internal Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

Architecture 目前没有解锁。

---

## 本轮 Product Mainline 新增收敛

本轮已从“产品模型是什么”继续深化到“用户每天怎样真实使用”。

主 PRD 已新增并收敛为 Candidate：

- `PR-GOAL-007` — Human-legible Goal Operating View；
- `PR-GOAL-008` — Goal Type-aware Workspace / Projection；
- `PR-NFR-006` — Partial Degradation / Recovery 可理解；
- `PR-UX-008` — Human Interruption 必须可解释；
- `PR-UX-009` — Human-facing Progress 以结果/场景为中心。

主 Product Design V3 已加入：

- Goal Operating Workspace；
- Overview / Requirement & Design / Plan & Progress / Engineering / Decision / Delivery / Timeline & Learning 七个逻辑工作面；
- Scenario-first / Outcome-first Progress；
- Feature / Diagnosis / Migration / Product Design 等 Goal Type-aware projection；
- responsibility-aware engineering drill-down；
- Human interruption explainability；
- Goal blocker / Work blocker / Validation blocker / support issue 分离；
- Partial Degradation / Recovery Experience；
- `Support Blocker != Goal Blocker`。

这些行为已经用 Huayan Feature、HyRemoteView Diagnosis、HyAgent Self-hosting 三类不同 Goal 做 semantic replay。

---

## 当前用户态 Supporting Product Detail

以下文档用于把主 Product Design 展开到真实使用方式，均为 **V3 downstream supporting detail**，不拥有独立修改主基线的 Authority：

- `long-term-product-mainline-reconciliation-v1.md` — 本轮主线 Impact Reconciliation；
- `product-mainline-gap-replay-v1.md` — 三类真实 Goal Gap Replay；
- `end-to-end-product-journey-v1.md` — 从 Project Onboarding 到 Human Acceptance / Learning 的连续 Journey；
- `product-usage-architecture.md` — Desktop 用户态产品架构；
- `workspace-information-architecture.md` — Goal-first Workspace IA；
- `workspace-page-blueprint-v1.md` — Desktop Workbench 页面/Panel/Window 蓝图；
- `project-onboarding-user-experience.md` — Desktop-first Project Onboarding；
- `role-based-user-journeys.md` — responsibility-aware 角色 Journey；
- `long-term-team-enterprise-product-detail-v1.md` — Shared/Local/Private Fact、Policy、Compliance、Team/Enterprise 产品细化；
- `business-capability-and-object-model.md` — 长期 Product Capability / Object Model V2。

Supporting 文档中的稳定行为应逐步回收主 Product Design；与 V3 冲突的旧 V1 / Browser-first / Slice-centric / Task-centric 表达必须 supersede 或改写。

---

## 当前端到端 Journey 结论

当前已覆盖：

`Open / Onboard Project → Create Goal → Current Understanding → Design → Engineering → REWORK → Decision（必要时）→ Partial Degradation / Recovery → Handoff / Resume → Delivery → Human Acceptance → Learning`

当前发现但不需要新 Requirement ID 的 Detail Gap：

- Workspace Resume 不只是恢复窗口，还应提供 Human-legible meaningful change summary；
- Owner / Executor Handoff 必须告诉接手者当前 next meaningful responsibility；
- `PR-UX-006 Role-aware View` 应按当前 Responsibility / Authority 动态投影，而不是静态账号 Persona。

这些继续在 Product Design 主线收敛，不请求 Human Decision。

---

## Product Learning / Self-hosting

Product Learning 已物理收敛进主 PRD 与 Product Design，不再依赖平行 extension 作为 current fact source。

当前已验证 Candidate：

- `FS-HORIZON-COLLAPSE-001`；
- `G-HORIZON-SEPARATION-001`；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`；
- `EXP-HYAGENT-SELF-001`。

`RE-HUM-011` 暴露的“support work / Gate blocker 抢占 Product Mainline”继续作为 self-hosting Evidence/Candidate 观察，不能因为一次实例就自动 Promotion 为全局治理规则。

---

## 当前 Human Review 状态

`docs/product/human-requirements-product-joint-review-summary-v1.md` 目前仍是 REWORK 状态说明，不是 Human PASS 请求。

下一次 Human Gate 必须让 Human 能同时审：

1. 最终长期 Target Product 要成为什么；
2. 真实用户怎样从 Project / Goal 一直工作到 Delivery；
3. 不同角色、Goal Type、Local/Team/Enterprise 是否仍是一套产品心智；
4. Current Requirements ↔ Product Design ↔ Realization 是否一致；
5. 哪些只是当前实现顺序，哪些是长期不可丢失的产品责任。

在这些产品主线内容没有收敛前，不因为 Machine Validation 恢复就提前提交 Human Gate。

---

## 并行 Supporting Validation

#34 GitHub-hosted Runner 问题继续独立跟踪。

保持：

`Machine Validation != Semantic Review`

也新增明确：

`Machine Gate Blocked != Product Mainline Blocked`

Product Mainline 仍继续 Requirements / Product Design / Semantic Replay / Supporting Detail Reconciliation。

---

## 当前 Gate

- Requirements Analysis：**ACTIVE REWORK**；
- Target Product Requirements：**REWORK / CANDIDATE**；
- Target Product Design：**REWORK / CANDIDATE**；
- User Operating Model：**ACTIVE / CONSOLIDATING**；
- Role Journeys：**PASS CANDIDATE**；
- End-to-end Journey：**PASS WITH DETAIL GAPS**；
- Product Learning Semantic Replay：**PASS**；
- Deterministic Validation：**PARALLEL BLOCKED BY #34**；
- Human Review Candidate：**NOT YET**；
- Human Decision：**NOT REQUIRED**；
- Internal Architecture：**HOLD**。