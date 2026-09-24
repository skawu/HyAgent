# HyAgent Product Mainline Gap Replay V1

> 状态：**SEMANTIC REPLAY PASS / REQUIREMENT INTEGRATION NEXT**  
> Parent：#84  
> 输入：`long-term-product-mainline-reconciliation-v1.md`  
> Cases：Huayan Feature / HyRemoteView Diagnosis / HyAgent Self-hosting  
> Architecture：HOLD

---

## 1. Replay 目的

验证 `GAP-MAIN-001..006` 是否只是当前 HyAgent 文档整理问题，还是确实代表长期产品需求/产品设计缺口。

判定原则：

- 至少跨两种不同 Goal 类型成立，才考虑提升为通用 Product Requirement；
- 只属于某一 Domain/Scenario 的行为留在 Scenario/Capability；
- 只属于文档治理的问题不创造新产品对象；
- 不因为当前实现方便而降低长期目标，也不把长期目标强塞进当前 bounded task。

---

## 2. Case A — Huayan Feature Goal

Reference：`reference-case-huayan-desktop-walkthrough-v1.md`

Goal：模型组件拖入后形成实例/Binding/默认动作，同时保持可见、可编辑、可撤销和旧工程兼容。

### GAP-MAIN-001 — Human-legible Goal Operating View

**命中。**

Human 需要持续看到：原始需求、Current Understanding、Design Baseline、场景级完成状态、兼容性 REWORK、真正的 Schema Decision、Delivery readiness。

如果只看 Task/PR，产品负责人无法判断“用户体验是否已经成立”。

### GAP-MAIN-002 — Goal Type-aware Product Behavior

**命中。**

Feature Goal 的默认 Design/Progress 应围绕 User Scenario、Interaction、Compatibility、Undo/Redo、Product Acceptance，而不是 Diagnosis 的 Hypothesis/Experiment。

### GAP-MAIN-003 — Human Interruption Explainability

**命中。**

`legacy_schema_open FAIL` 不应打断 Human；“是否自动升级旧工程 Schema”才需要 Human Decision。产品必须解释为什么后者是产品/兼容性 Authority 问题。

### GAP-MAIN-004 — Scenario-first Progress

**命中。**

Human 关心“默认实例、Binding、Action、Undo、Runtime consume、旧工程兼容”是否成立，而不是完成了多少内部 Task。

### GAP-MAIN-005 — Degraded / Recovery Explanation

**弱命中。**

Build/Test provider 故障可以局部阻塞 Validation，但不应让 Requirement/Design/非依赖工作全部停下。需要解释受影响范围。

---

## 3. Case B — HyRemoteView Diagnosis Goal

Reference：`reference-case-hyremoteview-desktop-walkthrough-v1.md`

Goal：定位并修复工业设备远程画面偶发停滞，不破坏正常设备稳定性。

### GAP-MAIN-001 — Human-legible Goal Operating View

**强命中。**

Human 需要看到：现象、Current Hypotheses、已排除方向、当前实验、Candidate Fix、目标设备、Long-run Validation、Delivery readiness。

普通 Task 状态无法表达“诊断理解正在收敛”。

### GAP-MAIN-002 — Goal Type-aware Product Behavior

**强命中。**

Diagnosis Goal 必须自然呈现：

`Symptom → Evidence → Hypothesis → Experiment → Rule-out / Root Cause → Candidate Fix → Regression / Long-run`

这和 Feature Goal 的默认工作面明显不同，但两者仍共享同一个 Goal / Evidence / Decision / Delivery 生命周期。

### GAP-MAIN-003 — Human Interruption Explainability

**强命中。**

普通实验失败、瞬时网络 retry 不应打断 Human；高风险设备动作、范围变化、Acceptance 变化才应升级。Human 必须知道系统为什么此刻需要自己。

### GAP-MAIN-004 — Scenario-first Progress

**强命中。**

Diagnosis 的进度不是“完成 70% Task”，而是“已复现 / H1 排除 / H2 有证据 / 修复候选 / 回归 / 长稳”。

### GAP-MAIN-005 — Degraded / Recovery Explanation

**强命中。**

Device、Network、Remote Executor、Telemetry 可能部分不可用。产品需要告诉用户哪些 observation stale、哪些 experiment 暂停、哪些工作仍能继续，以及恢复后哪些验证必须重跑。

---

## 4. Case C — HyAgent Self-hosting Product REWORK

Evidence：`RE-HUM-009`、`RE-HUM-010`、`RE-HUM-011`。

Goal：形成长期 HyAgent Product Requirements / Product Design，而不是完成某个 validator 或文档动作。

### GAP-MAIN-001 — Human-legible Goal Operating View

**强命中。**

Human 真正关心的是：长期产品需求分析到了哪里、产品设计还缺什么、什么时候值得再次 Human Review；而不是 Runner、commit 数或 validator 是否触发。

本次偏航直接证明 Goal Operating View 不能被当前 support task 状态替代。

### GAP-MAIN-002 — Goal Type-aware Product Behavior

**命中。**

Requirements/Product Design Goal 应默认强调 Evidence、Current Understanding、Target Product、Impact Reconciliation、Design Baseline、Semantic Review，而不是套用 Feature/Coding 进度。

### GAP-MAIN-003 — Human Interruption Explainability

**强命中。**

Runner failure 只阻塞 Machine Evidence。它没有 Authority 把 Human 的“继续产品设计”改写为“请去排查 GitHub Billing/Actions”。

### GAP-MAIN-004 — Scenario-first Progress

**强命中。**

主线进度应是：长期需求模型 → 用户态设计 → Gap Replay → 主基线收敛 → Human Review Candidate；而不是 CI 状态。

### GAP-MAIN-005 — Degraded / Recovery Explanation

**强命中。**

GitHub Actions unavailable 是典型局部 degraded condition：Machine Gate 暂不可完成，但 Requirement Analysis / Product Design / Semantic Replay 仍可继续。

---

## 5. Replay 结论

| Gap | Huayan Feature | HyRemoteView Diagnosis | HyAgent Self-hosting | 结论 |
| --- | --- | --- | --- | --- |
| GAP-MAIN-001 Goal Operating View | PASS | PASS | PASS | 通用长期需求 |
| GAP-MAIN-002 Goal Type-aware Behavior | PASS | PASS | PASS | 通用长期需求 |
| GAP-MAIN-003 Human Interruption Explainability | PASS | PASS | PASS | 通用长期需求 |
| GAP-MAIN-004 Scenario-first Progress | PASS | PASS | PASS | 通用长期需求 |
| GAP-MAIN-005 Degraded/Recovery Explanation | PARTIAL | PASS | PASS | 通用长期需求 |
| GAP-MAIN-006 Supporting Detail Authority Drift | N/A | N/A | PASS | 文档/治理修复，不创造产品 Requirement |

没有发现明显 over-expansion：这些要求不规定具体框架、数据库、Agent SDK、页面布局，也不要求每个 Goal 显示所有细节。

---

## 6. Requirement Integration Decision

建议将 5 个通过 Replay 的 Gap 收敛成 5 条 `CANDIDATE` Target Requirements：

### PR-GOAL-007 — Human-legible Goal Operating View

Human 无需下钻 Task/Execution，即可理解原始 Goal、当前理解、当前设计/解决路径、场景级 Progress、主要 Risk/Blocker、下一产品事件、Decision 与 Delivery readiness。

建议：`CANDIDATE / CORE / FOUNDATIONAL`。

### PR-GOAL-008 — Goal Type-aware Workspace / Projection

Feature、Diagnosis、Refactor、Migration、Release、Security 等共享核心 Goal lifecycle，但拥有适合该类型的默认 Design / Progress / Validation / Delivery projection；类型差异不得复制出平行核心模型。

建议：`CANDIDATE / CORE / PLATFORM`。

### PR-UX-008 — Human Interruption 必须可解释

当 HyAgent 主动打断 Human 时，必须说明为什么 Owner/System 不能合法自行继续、需要什么 Authority/Knowledge/Risk acceptance、影响什么以及是否存在替代路径。

建议：`CANDIDATE / CORE / FOUNDATIONAL`。

### PR-UX-009 — Human-facing Progress 以结果/场景为中心

Human 默认进度必须优先表达用户场景、目标结果、Evidence、Risk/Decision/Delivery maturity；Task/PR/Agent/CI 状态仅作为可下钻工程事实。

建议：`CANDIDATE / CORE / FOUNDATIONAL`。

### PR-NFR-006 — Partial Degradation / Recovery 可理解

局部 Provider/Runner/Device/Network/Executor 故障时，产品必须明确什么被阻塞、什么仍可继续、哪些事实变 stale、哪些工作需重新授权/重验，并在恢复后解释恢复状态。

建议：`CANDIDATE / CORE / PLATFORM`。

Provenance 建议使用：`RE-HUM-011 + RE-OWN-001/002`；其中“Human 不做普通 support dispatcher”的 Authority 同时继承 `RE-DEC-001`。

---

## 7. Product Design Integration Decision

以下行为应直接进入长期 Product Design 主文档，而不是永久留在 Supporting Documents：

1. Goal 的七个逻辑工作面：Overview / Requirement & Design / Plan & Progress / Engineering / Decision / Delivery / Timeline & Learning；
2. Scenario-first / outcome-first progress；
3. Goal Type-aware projections；
4. interruption explainability；
5. partial degradation / recovery explanation；
6. Task / Execution 作为工程下钻，不作为普通 Human 一级心智。

这不是视觉冻结，具体 Tab/Pane/Split View 在后续 UX/Prototype 阶段确定。

---

## 8. Gate

`SEMANTIC REPLAY = PASS`

`REQUIREMENT INTEGRATION = AUTHORIZED AS CANDIDATE`

`PRODUCT DESIGN INTEGRATION = AUTHORIZED AS CANDIDATE`

`HUMAN_DECISION = NOT REQUIRED`

`ARCHITECTURE = HOLD`

下一步：把上述 5 条 Requirement 与对应 Product Design 行为物理收敛进主 V2/V3，并更新 Registry / Traceability；随后继续主线用户旅程与产品工作面审查。