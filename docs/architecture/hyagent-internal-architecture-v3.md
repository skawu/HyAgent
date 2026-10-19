# HyAgent 内部技术架构 V3 — Goal-Guarded Product-aligned Architecture

> 状态：CURRENT ACCEPTED INTERNAL ARCHITECTURE BASELINE / HUMAN ARCHITECTURE GATE PASS（`HYDEC-20260928-004` / `HRE-20260928-023`）
> 上游产品需求：`docs/product/hyagent-product-requirements-v4.md`（94 条，Human Product Gate PASS）  
> 上游产品设计：`docs/product/hyagent-product-design-v5.md`（Human Product Gate PASS）  
> 前置分析：`docs/architecture/architecture-v3-delta-impact-analysis.md`  
> 上一版：`hyagent-internal-architecture-v2.md`（Human Architecture Gate PASS；现保留历史已接受来源地位，不再作为当前基线）
> Detailed Design：Detailed Design V2 — Human PASS / CURRENT ACCEPTED（`HYDEC-20260928-005`）
> Technology Selection：Technology Selection V3 — Human PASS / CURRENT ACCEPTED（`HYDEC-20260928-006`）

---

# 1. 架构目的

V3 回答：

> HyAgent 应由哪些稳定技术责任、事实与运行边界组成，才能在长时间自主软件工程交付中持续保持产品目标、范围、证据、责任与验收不跑偏，并让重要产品要求由系统机制真正执行？

V3 不选择 UI 框架、数据库、IPC/RPC、Agent SDK、模型品牌、工作流引擎、同步算法或具体进程数量。

---

# 2. 不可被架构反向修改的产品约束

1. `Workspace → Product → Goal → Engineering Work / Tasks` 是核心责任层次；
2. Human-facing 中心是 Product；
3. HyAgent 对 Human 持续负责，Owner / Executor / Model 可替换；
4. Raw Evidence、Analysis、Current Requirement、Product Capability、Engineering Solution、Execution Result 分离；
5. Product Progress、Engineering Progress、Requirement Alignment、Scope Change 分离；
6. Result、Review、Engineering Acceptance、Delivery、Human Product Acceptance 分离；
7. Desktop 是完整产品和主要开发执行平面；
8. Team / Enterprise Server 是协作治理平面，不默认成为 Coding Agent farm；
9. Authority != Capability；
10. Intent != Authorized Action；
11. 重要 P0 产品要求必须具有执行与验证闭环；
12. 关联 / 调用 / 依赖 / 运行位置不能自动推出 ownership / lifecycle / resource / product responsibility；
13. 持续执行必须以 Goal Contract 为稳定锚点；
14. 有价值的新发现不能静默扩大当前 Goal；
15. 技术选型必须晚于需求、约束和候选工程方案形成。

---

# 3. 两个主要运行平面

```text
┌─────────────────────────────────────────────────────────────┐
│ Collaboration / Governance Plane                           │
│ Team / Enterprise Server + Web                             │
│ Shared Truth / Authority / Review / Decision / Audit       │
│ Team & Enterprise Capability / Policy                      │
└────────────────────────▲────────────────────────────────────┘
                         │ semantic collaboration / sync
                         ▼
┌─────────────────────────────────────────────────────────────┐
│ Delivery / Execution Plane                                 │
│ HyAgent Desktop / explicit Execution Node                  │
│ Product Facts / Goal Stewardship / Governance / Agents     │
│ Capability / Model / Tool / Build / Test / Device / Git    │
│ Evidence / Validation / Local Workspace / Host Runtime     │
└─────────────────────────────────────────────────────────────┘
```

稳定原则：**协作集中，开发分布；集中治理，分布交付。**

---

# 4. 九个稳定责任域

V3 保留 V2 九责任域：

- A1 Product Experience & Projection；
- A2 Semantic Fact & Product Model；
- A3 Goal Stewardship & ADS Governance；
- A4 Development Capability；
- A5 Model / Context / Provider Abstraction；
- A6 Execution & Integration；
- A7 Evidence / Acceptance / Learning；
- A8 Collaboration & Enterprise Governance；
- A9 Trust / Authority / Policy。

新增需求不需要第十个顶层域，而是加强域间契约。

---

# 5. A1 — Product Experience & Projection

负责 Home、Product Workspace、Goal Focus、Capability / Outcome / Alignment / Delivery / Decision、Conversation、Engineering 下钻、Web projection、Since-last-visit 等 Human-facing 投影。

新增要求：

- 显示 Goal Contract 中 Human 可理解部分；
- 显示真实阻塞与当前允许继续的范围；
- 显示产品结果进展，不用工程活动数量冒充；
- 中文用户默认中文，输出经过语言约束与复核；
- 责任归属未知时显示未知，不自动补全；
- Desktop 资源页区分 HyAgent 自身与外部 Provider / Tool 消耗。

**V1 Human client boundary (`HYDEC-20261010-001`)：** A1 是独立 AI 工程工作台的 Product/Goal/Agent/Attention/Evidence/Acceptance 投影，**不承载人工源代码编辑器/IDE**。通过安全宿主适配器向用户选择的外部 IDE 交接本地工程或文件位置；不默认创建 IDE ownership / lifecycle / resource responsibility，外部应用的活动也不赋予 HyAgent Work/Goal Authority。运行时继续由 Go 核心持有事实和权限。Web 框架和桌面宿主待技术验证。

Projection 不拥有产品事实 Authority。

---

# 6. A2 — Semantic Fact & Product Model

A2 是工程语义核心，负责 Workspace、Requirement Evidence、Current Product Intent、Product Capability、Goal/Product Delta、Current Product Baseline、关系、历史、追溯与 materialized current truth。

稳定不变量：

```text
Raw Evidence
!= Analysis / Normalization
!= Current Requirement
!= Product Capability
!= Engineering Solution
!= Work / Action
!= Result / Evidence
!= Acceptance
```

## 6.1 Relationship / Responsibility Facts

V3 明确把以下关系分开表达：

- calls / uses；
- depends_on；
- runs_on；
- serves；
- owned_by；
- lifecycle_responsible_by；
- resource_responsible_by；
- product_responsible_by。

规则：

> 一个关系不能自动推出另一个关系。

例如 `HyAgent calls LocalModelProvider` 不能自动生成 `LocalModelRuntime owned_by HyAgent`。

## 6.2 Human 表述校正

明显笔误 / 术语规范化属于 Analysis / Normalization，可形成 derived representation，但 Raw Evidence 永久保留。任何实质改变目标、范围、风险或验收的变化继续走 Requirement Evolution + Authority。

---

# 7. Goal Contract — 持续执行的稳定锚点

Goal 进入持续执行前必须可解析当前 Goal Contract：

```text
GoalContract
- goal_ref
- why / expected_product_change
- product_outcomes[]
- in_scope[]
- out_of_scope[]
- invariants[]
- required_evidence[]
- acceptance_conditions[]
- stop_conditions[]
- blocking_boundaries[]
- human_escalation_conditions[]
- contract_version
- authority_refs[]
```

这是概念契约，不是最终 Schema。

Goal Contract 属于 Goal Truth。Owner 可以提出变更 Candidate，但不能静默改写 current contract。

---

# 8. A3 — Goal Stewardship & ADS Governance

A3 持续回答：

> 下一步应该做什么，才能让当前 Goal 在合法范围内真正接近期望产品结果？

职责：

- 恢复 current Goal Contract；
- 分解 Responsibility / Work；
- 形成 / 更新 Engineering Solution；
- Work / Action admission；
- Owner / Executor 协调；
- retry / replan / REWORK；
- Evidence interpretation；
- drift assessment；
- delivery synthesis；
- 只有真正缺少 Human Authority 时升级 Human。

ADS 主干保持：

`Owner → Authorized Work/Action → Executor → Result/Evidence → Owner Review → PASS/REWORK → Engineering Acceptance`

---

# 9. Work / Action / Execution 继续分离

### Work
为了 Goal 需要交付什么工程结果。

### Action Intent
某 Principal 希望对某 Target 做什么。

### Authorized Action Boundary
当前事实、Authority、Policy 和 Goal Contract 下允许发生什么。

### Execution
一次真实执行尝试实际发生了什么。

稳定关系：

`Goal Contract → Work → Action Intent → Admission / Authorization → Execution → Evidence → Review`

提出动作不等于获得授权。

---

# 10. Action / Work Admission V3

Admission 至少判断：

1. Goal / Goal Contract 是否 current；
2. 动作服务哪个 Product Outcome；
3. 是否属于 in-scope；
4. 是否违反 out-of-scope / invariant；
5. 是否推进 required evidence 或必要工程前置；
6. 当前是否有更关键 blocking boundary；
7. Design / Solution / Work baseline 是否 current；
8. Authority / Policy 是否允许；
9. required capability 是否满足；
10. target / isolation / validation / evidence 是否可满足。

输出：

- ADMIT；
- DENY；
- REQUIRE_FACT_REFRESH；
- REQUIRE_REPLAN；
- DEFER_TO_FUTURE_WORK；
- REQUIRE_HUMAN_DECISION。

`DEFER_TO_FUTURE_WORK` 保存发现价值但不扩大当前 Goal。

---

# 11. Blocking Boundary 与 Allowed Work Set

关键路径被支撑性问题阻塞时，系统维护：

```text
BlockingBoundary
- blocked_outcome/evidence
- blocking_fact
- affected_work[]
- still_allowed_work[]
- forbidden_expansion[]
- recovery_condition
- freshness
```

目的不是停止一切，而是：

> **把仍合法、仍有价值的工作收缩到与当前目标直接相关的集合。**

如果关键运行验证被阻塞，不允许用无限静态分析、文档扩写或外围重构制造假进度。

---

# 12. Goal Drift Assessment

A3 持续比较四类 delta：

- Scope Delta；
- Evidence Delta；
- Outcome Delta；
- Blocker Delta。

典型信号：

- 工程活动增长但 required evidence 不增长；
- scope 不断扩大但 product outcome 无变化；
- blocker 长期不变却持续产生外围 Work；
- action 与 Goal Contract 的 product outcome 无可解释关联；
- validation 被替换为 executor self-report。

Drift Assessment 是结构化事实 + 语义判断，不是一个“进度分数”。

---

# 13. Drift Guard 与自动恢复

偏航处理：

```text
detect drift
→ freeze new expansion
→ refresh Goal Contract / facts
→ identify real blocker / remaining outcomes
→ invalidate or defer illegal work
→ replan
→ re-admit legal work
→ resume autonomous delivery
```

只有以下情况升级 Human：

- 需要改变 Human 保留的产品范围 / 关键边界；
- 存在真正产品取舍；
- Authority 无法解析；
- 高风险 / 不可逆 / 安全合规事项需要 Human；
- 缺失事实无法通过系统、工具或已有证据恢复。

---

# 14. Requirement Realization Contract

重要 P0 要求必须能从产品要求追到运行机制：

```text
Requirement
→ Applicability
→ Responsible Architecture Domain
→ Enforcement / Semantic Review
→ Failure Handling
→ Required Evidence
→ Acceptance
```

概念对象：

```text
RequirementRealization
- requirement_ref
- applicability_rule
- responsible_domain
- enforcement_mode
- enforcement_refs[]
- semantic_review_refs[]
- failure_behavior
- evidence_requirements[]
- acceptance_refs[]
- realization_version
```

执行模式：

1. deterministic guard；
2. machine-detectable conformance check；
3. independent semantic review；
4. Human decision / acceptance。

一个 P0 要求若没有 realization mapping，不能被实现层标记为“已支持”。

---

# 15. Engineering Governance Kernel

Kernel 继续是跨域“规则执行与完整性边界”，不是工程大脑。

V3 加强：

- Goal Contract currentness guard；
- Action goal/scope admission guard；
- Requirement Realization conformance；
- responsibility fact integrity；
- blocking boundary guard；
- completion integrity 同时检查 required product evidence；
- accepted scope change 必须具有相应 Authority。

Kernel 不负责：产品创意、开放式方案优劣、UI 审美、复杂专业诊断。

---

# 16. A4 — Development Capability

A4 回答“这种软件怎样被可靠开发”。

能力保持来源、适用范围、工具、构建 / 运行 / 调试 / 测试 / 部署方法、验证方式、可信等级、版本、证据和生命周期。

新增规则：

- Capability Selection 不能替代 Engineering Solution Formation；
- “当前已有某 Skill / Tool”不能成为技术选型的唯一理由；
- 成熟生态、现有标准、自研方案均可成为 Solution Candidate 的输入；
- 未验证能力不能因 Agent 自信而升级可信等级。

---

# 17. Engineering Solution Formation

技术选型之前形成工程方案事实：

```text
Requirements / Product Impact
→ Constraints / Boundaries
→ Solution Candidates
→ Mainstream / Mature Ecosystem Evidence
→ Reuse / Build Evaluation
→ Fit / Cost / Maintenance / Risk
→ Validation Strategy
→ Accepted Engineering Solution
→ Technology Selection
```

概念语义：

- EngineeringSolutionCandidate；
- SolutionEvaluation；
- AcceptedEngineeringSolution；
- supersession / feedback-driven reconsideration。

Solution Evaluation 可以由 Agent / Human / tools 产生证据，但成为 current solution 必须遵守 Authority 与影响级别。

---

# 18. A5 — Model / Context / Provider Abstraction

模型是可替换智能资源，不是产品事实容器。

Provider Binding 至少区分：

- provider capability；
- endpoint / access；
- data egress；
- service owner；
- lifecycle owner；
- resource owner；
- health / availability；
- model qualification。

`connected_to / calls` 不自动转移 ownership。

本地模型运行时与远程模型服务在 HyAgent 产品层都可表现为 Provider；只有明确纳入产品责任时，HyAgent 才负责其安装、生命周期或资源预算。

---

# 19. A6 — Execution & Integration

真实 mutation 位于 Desktop 或显式 Execution Node。

A6 继续负责：

- source / Git / build / test / terminal / IDE / container；
- CI/CD / remote source host；
- device / debugger / runtime / deployment；
- external engineering provider；
- mutation isolation；
- retry / idempotency；
- result capture；
- credential / local data boundary；
- external side-effect auditability。

V3 增加 Host Runtime & Resource Supervision。

---

# 20. Desktop Host Runtime & Resource Supervision

该责任属于 A6，不建立新的产品平面。

产品级职责：

- Desktop 安装 / 升级 / 卸载生命周期；
- HyAgent 自有后台组件启动、停止、异常恢复；
- Workspace / Goal runtime recovery；
- 空闲与工作资源预算；
- 并发 Owner / Executor / background work 资源约束；
- 资源归因；
- 外部 Provider / Tool 健康观测，但不自动接管其生命周期。

资源归因至少区分：

- HyAgent Desktop core；
- HyAgent-managed child runtime；
- external model runtime；
- external tool / build / test；
- user-owned service / device。

具体多进程还是单进程继续由 Detailed Design 决定。

---

# 21. A7 — Evidence / Acceptance / Learning

A7 连接“发生了什么”和“产品是否兑现”。

负责：

- build/test/runtime/device/UI/log 等 Evidence；
- provenance / freshness / confidence；
- Requirement Realization evidence；
- Product Outcome evidence；
- Owner Review；
- Engineering Acceptance；
- Delivery Ready；
- Human Product Acceptance；
- Experience lifecycle。

新增 User Feedback Evidence：真实用户反馈首先作为 Evidence，不直接覆盖 current Product / Solution。它进入：

`Feedback Evidence → Analysis → Product/Engineering Impact → Candidate Change → Authority / Review → Accepted Change`

---

# 22. A8 — Collaboration & Enterprise Governance

继续负责 Shared Truth、semantic change、Authority、Review、Decision、Team Capability / Experience、Enterprise Policy / Capability、Audit 和 Web projection。

新增语义：

- Goal Contract / Requirement Realization 中需要共享的部分可进入 Shared Truth；
- Deferred Work Candidate 可在团队作用域协作，但不能自动进入 active Goal；
- responsibility facts 在 Team 模式仍需明确 source / authority；
- Team 不因某服务运行在中心服务器就自动拥有该服务的产品责任。

---

# 23. A9 — Trust / Authority / Policy

跨域稳定表达：

- Human / Agent / Service / Provider / Device principal；
- Authority scope；
- delegation / revocation；
- capability 与 authority 分离；
- product / engineering / security / compliance / acceptance authority；
- data classification / egress；
- credential；
- side-effect approval；
- provenance / audit；
- policy conflict priority。

新增不变量：

> **proposal authority、execution capability、scope-change authority、product acceptance authority 是不同能力。**

Owner 有能力提出下一步，不代表有权改变 Goal Contract 的 Human-reserved 部分。

---

# 24. Canonical Fact 分类 V3

| 类别 | 示例 |
|---|---|
| Raw Evidence | Human 原话、附件、测试、用户反馈 |
| Analysis / Normalization | 需求分析、术语校正、风险判断 |
| Current Product Truth | 当前需求、Capability、Constraint |
| Goal Truth | Goal、Goal Contract、Outcome、Alignment |
| Relationship / Responsibility | calls/depends/runs/owns/lifecycle/resource/product responsibility |
| Engineering Solution | Candidate、Evaluation、Accepted Solution |
| Engineering Work | Work、Action Intent、Authorized Action、Execution |
| Drift / Blocking | Blocking Boundary、Allowed Work Set、Drift Assessment |
| Evidence / Review | Validation、Review、Acceptance |
| Capability / Experience | Skill、Development Capability、Experience |
| Policy / Decision | Authority-controlled policy / decision |
| Projection / Cache | UI、摘要、Agent Context，可重建 |

---

# 25. Desktop 逻辑边界 V3

```text
HyAgent Desktop
├─ Product Experience
├─ Workspace / Semantic Fact Core
├─ Product Intent & Projection Engine
├─ Goal Delivery Runtime
│  ├─ Goal Contract / Stewardship
│  ├─ Work & Action Admission
│  ├─ Drift / Blocking Guard
│  ├─ ADS Governance
│  └─ Owner / Executor Coordination
├─ Requirement Realization / Conformance
├─ Engineering Solution & Capability Runtime
├─ Model / Context / Provider Gateway
├─ Execution / Tool Runtime
├─ Host Runtime & Resource Supervision
├─ Evidence / Validation / Acceptance
├─ Experience / Learning
└─ Collaboration Sync Client（可选）
```

这是逻辑边界，不等于进程列表。**V1 的 Human 可视客户端是独立工作台，没有嵌入式代码编辑器、通用 IDE 或 IDE Fork；人工读写代码在独立应用中完成，Agent 工具读写代码仍受原有守护和资源责任约束。**

---

# 26. Team / Enterprise Server 逻辑边界

```text
Collaboration / Governance Service
├─ Identity / Membership
├─ Shared Semantic Truth
├─ Authority / Decision / Review
├─ Goal / Product collaboration state
├─ Semantic Change / Conflict
├─ Team Capability / Experience Registry
├─ Enterprise Policy / Capability Governance
├─ Audit / Provenance
├─ Notification / Human Attention Projection
├─ Web API
└─ Web UI
```

默认不承担：成员源码执行器、Coding Agent farm、成员本地 build host。

---

# 27. Failure / Recovery 原则

必须 fail-closed：

- Authority ambiguous；
- current Product / Goal Contract 无法确定；
- target identity 不明确；
- high-impact responsibility fact 冲突；
- required isolation / security 不成立；
- destructive action 缺少 recovery/readback；
- mandatory Requirement Realization evidence 无法满足。

可以 degraded continue：

- optional Provider unavailable；
- projection/index stale；
- optional experience mining unavailable；
- 某个 blocker 只影响部分 outcome 且 Allowed Work Set 可解析。

局部故障不自动把整个 Goal 交回 Human。

---

# 28. 关键端到端链路

## 28.1 Goal 持续交付

```text
Accepted Product Baseline
→ Goal Contract
→ Engineering Solution
→ Work
→ Admission
→ Authorized Action
→ Execution
→ Evidence
→ Review / REWORK
→ Engineering Acceptance
→ Delivery
→ Human Product Acceptance
→ Product Baseline Update
```

## 28.2 偏航恢复

```text
Scope/Evidence/Outcome/Blocker observation
→ Drift Assessment
→ Freeze Expansion
→ Refresh Goal Contract
→ Replan
→ Re-admit legal work
→ Resume
```

## 28.3 新发现

```text
Useful discovery
→ Is it required by current Goal Contract?
  ├─ yes → Work/Action Admission
  └─ no  → Deferred Work Candidate
```

## 28.4 用户反馈驱动演进

```text
Real User Feedback
→ Evidence
→ Impact Analysis
→ Candidate Product/Solution Change
→ Authority / Review
→ Accepted Baseline
→ affected Goal/Work re-evaluation
```

---

# 29. V2 → V3 继承与增量

V2 的九责任域、两个运行平面、Desktop-first、Shared Truth、Goal Stewardship、ADS、Provider-neutral、Evidence、Authority、Capability、Team/Enterprise 边界全部保留。

V3 新增 / 强化：

1. Goal Contract；
2. Requirement Realization Contract；
3. Relationship / Responsibility Facts；
4. Work/Action 的 goal-contribution admission；
5. Blocking Boundary / Allowed Work Set；
6. Goal Drift Assessment / Drift Guard；
7. Deferred Work Candidate；
8. Engineering Solution Formation；
9. Desktop Host Runtime & Resource Supervision；
10. Provider lifecycle/resource ownership boundary；
11. User Feedback Evidence → Impact Reconciliation。

---

# 30. Architecture Gate V3 条件

V3 提交 Human Architecture Gate 前必须证明：

1. 94 条 Target Product Requirements 均有架构责任承接；
2. 原 V2 15 项 Gate 条件继续成立；
3. P0 Requirement 能追到 enforcement/review/evidence；
4. Goal Contract 不能被 Owner 静默扩大；
5. 有价值但超范围的新工作会 defer，而不是扩大当前 Goal；
6. blocker 能收缩 Allowed Work Set；
7. 工程活动增长而 evidence/outcome 不增长可触发 drift correction；
8. drift correction 能优先自动 replan，不把 Human 当继续按钮；
9. responsibility 不能由调用 / 运行位置自动推导；
10. Desktop 资源归因能区分 HyAgent 与 external runtime/tool；
11. local model provider 接入不自动把其运行时变成 HyAgent-owned；
12. Engineering Solution Formation 先于 Technology Selection；
13. 真实用户反馈可以推动 accepted product/solution 演进，但不能直接覆盖 current truth；
14. 不需要选择具体框架 / 数据库 / workflow engine 才能解释以上语义。

---

# 31. 当前结论

V3 架构没有推翻 V2，而是把 V2 已有的 Stewardship、Governance、Facts、Evidence 与 Execution 进一步闭合为长期自主执行所需的目标守护体系。

核心可以浓缩为：

> **HyAgent 以可追溯产品事实和 Goal Contract 锚定“要做什么”，以 Engineering Solution / Capability 组织“怎样做”，以 Admission + Governance Kernel 限制“当前允许做什么”，以 Evidence + Drift Guard 持续证明“是否仍在朝目标前进”，并把责任、资源和外部 Provider 边界保持为显式事实；只有真正缺少 Human Authority 时才打断 Human。**
