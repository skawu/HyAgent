# HyAgent Owner Semantic Review V4 — Role Journey Reconciliation

> Review Type：**OWNER SEMANTIC REVIEW**  
> Scope：Target Product Requirements V2 + Product Design V3 + Role Journey reconciliation  
> Overall Product Gate：**REWORK**  
> This Semantic Review Gate：**PASS**  
> Human Decision：**NOT REQUIRED**  
> Internal Architecture / Technology / Detailed Design / WBS：**HOLD**

---

# 1. Review 目标

本 Review 不判断当前实现是否完成，也不依赖 GitHub Actions Runner。

它只回答：

> **Role Journey Review 新暴露并回收的长期产品行为，是否与 HyAgent 已有长期产品模型一致，是否产生重复/冲突 Requirement，是否被 Team/Enterprise 或当前实现绑架，是否形成第二套 canonical object/lifecycle，以及是否已经出现必须提交 Human 的产品方向冲突。**

Review 输入：

- `docs/product/hyagent-product-requirements-v2.md`；
- `docs/product/hyagent-product-design-v3.md`；
- `docs/product/role-journey-review-v1.md`；
- `docs/product/end-to-end-product-journey-v1.md`；
- `docs/product/requirements/target-product-requirements-registry-v2.json`；
- `docs/product/requirements/target-requirements-product-design-map-v2.json`；
- Human Corrections `RE-HUM-009/010/011`。

当前 Requirement Registry expected count：**130**。

---

# 2. 新增 Requirement Review

## 2.1 PR-PROJ-007 — Low-burden Project Onboarding / Usable Project Baseline

**Verdict：PASS**

与 `PR-PI-003 自动发现与 Human correction` 有关联但不重复：

- `PR-PI-003` 约束 Project Fact 获取方式；
- `PR-PROJ-007` 定义 Human-facing onboarding journey 与“何时算可开始真实 Goal”的完成条件。

没有把某个 Connector / Provider 写死，也没有要求所有事实一次发现完成。

Importance / Horizon：`CORE / FOUNDATIONAL` 合理。一个 Desktop-first Goal 产品如果首次导入真实工程仍要求 Human 重新填写机器可发现信息，会直接违背“Human 不承担工程中间协调”的核心价值。

## 2.2 PR-REQ-004 — Goal Intake Synthesis-first

**Verdict：PASS**

与 `PR-G-001 从真实 Goal 开始工作`、`PR-REQ-002 Current Understanding` 相互补充而非重复：

- `PR-G-001` 定义入口对象；
- `PR-REQ-002` 定义可见理解；
- `PR-REQ-004` 定义 intake 的默认顺序和 Human burden boundary。

它直接防止产品退化成 Prompt → Task → Agent 模式。

Importance / Horizon：`CORE / FOUNDATIONAL` 合理。

## 2.3 PR-DES-004 — Design Impact Lens

**Verdict：PASS**

与 `PR-REQ-003 Impact Reconciliation`、`PR-DES-003 设计资产多形态同源` 不重复：

- Impact Reconciliation 是 Owner 责任；
- Design Impact Lens 是 Human 尤其技术/架构负责人理解其结果的 projection。

它没有建立第二套 Design，而明确从 Current Design facts 投影 semantic impact。

Importance / Horizon：`CORE / PLATFORM` 合理；基础 Goal 可以没有复杂 Impact Lens，但长期专业工作台必须具备。

## 2.4 PR-ENG-009 — Human Takeover Work Package

**Verdict：PASS**

与 `PR-ENG-002 受控执行`、`PR-ENG-007 人工接管` 不重复：

- `PR-ENG-002` 定义受控执行合同；
- `PR-ENG-007` 定义 Human takeover 能力；
- `PR-ENG-009` 定义 takeover 时 Human 如何获得 bounded context、怎样返回 Evidence/Result，以及 Owner responsibility 不转移。

这避免“接管 = 把仓库和聊天扔给 Human”。

Importance / Horizon：`CORE / PLATFORM` 合理。

## 2.5 PR-VER-006 — Authority-aware Review Package

**Verdict：PASS**

与 `PR-U-006 Reviewer/Approver/Auditor`、`PR-VER-004 Review Gate`、Decision semantics 不重复。

该 Requirement 明确：同一 Evidence 可以服务不同 Authority，但 Review target、requested authority、allowed conclusions、validity/downstream effect 不同。

它保持：`Review != Acceptance`，也没有把所有 Review 升级成 Human Decision。

Importance / Horizon：`CORE / PLATFORM` 合理。Local 环境也可能由同一 Human 同时承担 Product/Technical/Security Authority，责任仍需分离。

## 2.6 PR-CAP-009 — Capability Candidate Inbox / Promotion Queue

**Verdict：PASS**

与 `PR-CAP-003/008`、`PR-LEARN-*` 共享同一 Candidate lifecycle；新增的是 Capability Maintainer 的专业工作面，不是新的 Learning lifecycle。

Importance / Horizon：`STRATEGIC / PLATFORM` 合理；它不污染普通 Goal 用户主工作流。

## 2.7 PR-SEC-007 — Fact Visibility / Ownership 可理解

**Verdict：PASS**

与 `PR-LTE-002/003/004`、`PR-SEC-002/005` 相互补充：已有 Requirements 定义数据边界、共享和 provenance；本 Requirement 解决普通用户如何理解一个 Fact/Evidence 当前属于哪里、谁可见/可写、source of truth 与 sync/export boundary。

虽然 Team/Enterprise 场景更突出，但 Local 也存在 local-only/private/external-owned facts，因此 `CORE / PLATFORM` 合理，不是 Enterprise-only Requirement。

## 2.8 PR-SEC-008 — Policy Explainability

**Verdict：PASS**

与 `PR-SEC-004 Policy 层级`、`PR-UX-008 Human interruption explainability`、`PR-NFR-006 Partial Degradation` 不重复：

- Policy 层级定义规则来源；
- Interruption explainability定义为何打断 Human；
- Partial Degradation 定义局部失败影响范围；
- 本 Requirement 专门定义 Policy block 的 Human-facing explanation、fallback、exception/approval 和 affected scope。

它强化 `Support/Policy Blocker != Goal Blocker`。

Importance / Horizon：`CORE / PLATFORM` 合理。

## 2.9 PR-UX-010 — Goal Cognitive Resume / Since-last-visit

**Verdict：PASS**

与 `PR-UX-005 Workspace 恢复`、`PR-NFR-002/003` 不重复：

- Workspace Restore / NFR 解决 UI/runtime/work continuity；
- Cognitive Resume 解决 Human 在跨天/跨周 Goal 中的认知连续性。

这正是长期 Owner-led 产品区别于 Chat History / Task Log 的关键行为。

Importance / Horizon：`CORE / FOUNDATIONAL` 合理。

---

# 3. Cross-cutting Semantic Review

## 3.1 Core Product Mental Model

**PASS**

9 项新增 Requirement 没有改变：

`Project → Goal → Design → Engineering → Decision → Delivery`

它们只让这条主心智在真实日常使用中成立。

## 3.2 Human / Owner / Executor Boundary

**PASS**

- Goal Intake 先综合，不把 Human 变 Task dispatcher；
- Human Takeover 只接管 bounded Work；
- Reviewer 只使用对应 Authority；
- Admin 只治理平台边界；
- Owner 继续保持 Goal responsibility。

没有发现 Authority 与 Capability 混淆。

## 3.3 Decision Scarcity

**PASS**

Authority-aware Review 与 Policy Exception 没有扩大 Decision 数量。

普通 REWORK、Policy fallback、Provider failure、Human Engineer takeover 均保持在已有 Authority 内继续，只有真正缺 Human Authority 时才进入 Decision Center。

## 3.4 Canonical Object / Lifecycle Proliferation

**PASS**

以下均明确是 projection / work surface：

- Since-last-visit Digest；
- Design Impact Lens；
- Review Package；
- Takeover Package；
- Candidate Inbox / Promotion Queue。

没有新增第二套 Goal、Design、Review、Experience 或 Acceptance object lifecycle。

## 3.5 Long-term Target vs Current Realization

**PASS**

新增 Requirement 都描述长期用户责任与行为，不包含：

- 当前框架；
- 数据库/IPC；
- 当前 Agent SDK；
- 当前 Runner；
- 当前 Slice 页面数；
- 当前实现难度。

没有 Myopia。

同时它们没有要求当前 bounded Slice 立即完成全部长期能力，Realization 继续由 Roadmap 决定，没有 Over-expansion。

## 3.6 Local / Team / Enterprise Continuity

**PASS**

- Local 仍是完整产品形态；
- Team 增加共享 facts/review/remote capability；
- Enterprise 增加 policy/audit/organization governance；
- Fact Visibility / Policy Explainability 让规模扩大更可理解，而不是建立第二套产品。

## 3.7 Desktop-first Product Value

**PASS**

Role Journey 进一步证明 Desktop-first 是产品责任而非 UI 偏好：

- multi-window / multi-monitor Working Set；
- local file / IDE / Terminal / Device；
- Human Takeover；
- Deep Link；
- Background Work / Recovery；
- Workspace Restore + Cognitive Resume。

没有回退到 Web-first / Chat-first。

## 3.8 Scenario-first Progress

**PASS**

新增 Requirement 没有把 Task / PR / Agent / CI 状态重新提升成 Human-facing Progress。

Resume、Design Impact、Review、Delivery 仍围绕 Scenario / Outcome / Evidence / Risk / Acceptance。

## 3.9 Partial Degradation / Support Mainline Separation

**PASS**

当前 self-hosting 本身再次验证：GitHub Actions / Runner 阻塞没有冻结 Role Journey Review、PRD/Product Design reconciliation 或 semantic review。

`Machine Validation Blocked != Product Mainline Blocked` 保持成立。

## 3.10 Product Learning Boundary

**PASS**

Capability Candidate Inbox 只是现有 Candidate lifecycle 的专业 work surface。

`RE-HUM-011` 暴露的 Mainline Displacement 仍是 Candidate Evidence，不因本次再次观察自动 Promotion 为 Accepted global Guard。

---

# 4. Supporting Document Authority Review

本轮发现两类 supporting drift，并已 REWORK：

## 4.1 顶层 `PASS CANDIDATE` 漂移

旧 `end-to-end-product-journey-v1.md`、`role-based-user-journeys.md` 使用过 `PASS CANDIDATE` 作为 Review Gate。

当前规则：

- 顶层 Gate：`PASS / REWORK / HUMAN_DECISION`；
- Candidate：仅 Artifact / Experience lifecycle。

处理：

- `role-based-user-journeys.md` 已退役为 `SUPERSEDED / PROVENANCE ONLY`；
- `end-to-end-product-journey-v1.md` 已按当前 V3 重写，Supporting Journey Review 使用 `PASS`，并明确不等于 Human Product PASS；
- `docs/product/README.md` 已更新当前 Gate 语义。

## 4.2 Resume Requirement 漂移

旧 end-to-end Journey 曾判断 meaningful resume “无需新 Requirement ID，只深化 PR-UX-005”。Role Journey 深化证明：

- UI/workspace recovery；
- Owner/work continuity；
- Human cognitive continuity；

是不同责任。

处理：主 PRD 已新增 `PR-UX-010`；旧 Supporting 判断已明确 superseded。

## 4.3 已抽样 Supporting Detail

`product-usage-architecture.md`：当前是 Desktop-first / Goal-first V3 downstream detail，没有发现 Browser-first / Task-first authority drift。

`long-term-team-enterprise-product-detail-v1.md`：Shared/Local/Private/External-owned facts 与 Policy UX 和当前 `PR-SEC-007/008` 一致；其稳定行为已经回收到 canonical PRD/Product Design。

Supporting Detail 以后只能展开主基线，不能反向拥有独立 Product Authority。

---

# 5. Replay Review

## 5.1 Huayan Feature-like Goal

**PASS**

Role Journey 新能力可以自然服务 Feature：Goal Intake、Current Understanding、Design Impact、Human Engineer takeover、scenario-first progress、real product Delivery。

## 5.2 HyRemoteView Diagnosis-like Goal

**PASS**

Cognitive Resume 可以表达 hypothesis/evidence change；Takeover Package 支持现场诊断；Authority-aware Review 支持 root-cause/fix evidence；Partial Degradation 不把 Device/Runner issue 扩大成 Goal failure。

## 5.3 HyAgent Self-hosting

**PASS**

本轮实际执行保持 Product Mainline，没有因 #34 阻塞停下，也没有进入 Architecture。

---

# 6. Review Result

`ROLE JOURNEY RECONCILIATION SEMANTIC REVIEW = PASS`

`TARGET PRODUCT REQUIREMENTS V2 OVERALL = REWORK`

`TARGET PRODUCT DESIGN V3 OVERALL = REWORK`

`HUMAN LONG-TERM PRODUCT GATE = NOT YET SUBMITTED`

`HUMAN_DECISION = NOT REQUIRED`

`INTERNAL ARCHITECTURE = HOLD`

Semantic Review PASS 的含义仅是：本轮 9 项 Role Journey-derived Requirement 与当前长期产品模型一致，没有发现需要 Human 产品方向决策的冲突。

它不代表整个 Long-term Product 已经可以 PASS。

---

# 7. Remaining Product Mainline

在提交 Human Long-term Product Review Candidate 前，Owner 继续：

1. 更新 #81 / #82 / #84，清理旧“等待 Machine Evidence 才能继续”的状态描述；
2. 更新 Draft PR #32 的 Product Mainline / current gate 描述，保持 Draft，不 merge；
3. 继续检查 Supporting Product Detail 是否还有 Browser-first、Slice-centric、Task-centric、`PASS CANDIDATE` 等 Authority drift；
4. 对完整 130 条 Requirement 做 coverage review：User Jobs / Journey / exception / Local-Team-Enterprise / Capability / Acceptance；
5. 对完整 Product Design V3 做 final pre-Human semantic review；
6. 只有上述收敛后，才形成 Human Product Review Candidate。

GitHub Actions / Runner / deterministic validator 继续作为 parallel support stream，不拥有上述 Product Mainline 调度权。