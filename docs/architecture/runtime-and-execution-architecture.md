# HyAgent 运行时与执行架构

> 状态：Architecture Design V1 / TARGET-FIRST REWORK  
> 上游：`hyagent-technical-architecture-v1.md`  
> 约束：`target-first-architecture-charter.md`  
> 重点：Goal Stewardship、Owner Continuity、Engineering Governance、Execution Target、Bounded Action、Mutation Isolation、Evidence、Review、REWORK 与 Human Decision。

---

## 1. 运行时设计目标

HyAgent 的运行时不能设计成“一个 Agent 一直循环调用工具”。

也不能设计成“先造一个全局 Scheduler，再把所有工作塞进去”。

目标运行时需要同时支持：

- 持续 Goal Stewardship；
- Owner / Model / Session 切换；
- Human / Agent / CI / Device 等多种 Executor；
- 可恢复工作；
- 受控 mutation；
- Evidence readback；
- 普通 retry / replan / REWORK；
- Human Decision；
- 本地源码与设备环境；
- provider degraded mode；
- 后续可替换的 assignment / scheduling strategy。

因此运行时从三个稳定责任出发：

> **Goal Stewardship 负责完整目标；Engineering Governance 负责允许什么；Engineering Execution 负责真实发生什么。**

---

## 2. Goal Stewardship

Goal Stewardship 是持续责任，不预设为常驻进程。

### 2.1 主要责任

- refresh current facts；
- requirement/design synthesis；
- engineering solution；
- work breakdown；
- work admission；
- choose executor capability；
- coordinate execution；
- interpret evidence；
- review / rework；
- delivery synthesis；
- decide next responsibility。

### 2.2 Stewardship Checkpoint

Goal Stewardship 至少需要恢复：

```text
StewardshipCheckpoint
- goal_ref
- owner_assignment_ref
- current_design_baseline_ref
- current_solution_ref
- open_decision_refs[]
- work_graph_ref
- active_action_refs[]
- latest_review_refs[]
- current_risk_refs[]
- human_acceptance_expectation_ref
- project_fact_snapshot_ref
- selected_capability_refs[]
- authority_snapshot_ref
- next_responsibility
- checkpoint_version
```

这是架构语义，不是最终数据库 Schema。

### 2.3 恢复流程

新的 Owner 运行实例启动时：

1. resolve current owner responsibility；
2. load Goal；
3. load current Accepted Design Baseline；
4. refresh high-impact Project Facts；
5. load active Decisions；
6. load current work / execution / review facts；
7. resolve professional capabilities；
8. resolve current Authority；
9. derive next responsibility；
10. 只有必要时才引用历史 conversation excerpts。

Conversation 是 Evidence，不是 continuity 主载体。

---

## 3. Engineering Governance 在运行时中的位置

Governance 不负责“怎么做”，只负责“当前动作是否合法、边界是什么、需要怎样证明”。

### 3.1 Governance 输入

典型输入是一个 **Action Intent / Work Intent**：

- 谁发起；
- 属于哪个 Goal / Work；
- 想对什么 Target 做什么；
- 基于哪个 current fact / baseline；
- 预期结果；
- 风险级别；
- 需要的 capability。

### 3.2 Governance 输出

输出可以是：

- ALLOW with boundary；
- DENY；
- REQUIRE_ADDITIONAL_FACT；
- REQUIRE_HUMAN_DECISION；
- REQUIRE_REVIEW / additional validation。

目标架构不要求这些一定通过一个 RPC 或一个中心服务完成。

---

## 4. Work / Task 与 Execution 分离

### 4.1 Work / Task

描述“需要交付什么工程结果”。

至少包含：

- Goal；
- scope；
- expected outcome；
- constraints；
- validation expectation；
- evidence expectation；
- dependency；
- responsibility；
- current baseline refs。

### 4.2 Execution / Action

表示一次真实执行尝试。

一个 Task 可以：

- 不需要单独 Executor，由 Owner/Human 直接完成；
- 有一次 Execution；
- 有多次 retry / successor execution；
- 被拆成多个 target-specific actions；
- 因 Design Baseline 变化失效。

Task 完成不自动等于 Goal 完成。

---

## 5. Execution Target

HyAgent 不把 repository/workspace 当成唯一执行对象。

### 5.1 Target 类型示例

- source repository；
- source workspace；
- document；
- design asset；
- build environment；
- CI pipeline；
- provider object；
- runtime service；
- device；
- deployment environment；
- diagnostic target；
- composite engineering target。

### 5.2 为什么 Target 要独立

同一个 Goal 可能同时涉及：

- 修改代码；
- 更新文档；
- 执行构建；
- 连接设备；
- 修改 CI；
- 读取 Provider 状态。

如果运行时默认“一次执行 = 一个 Git branch”，HyAgent 很快会被软件仓库工作流限制。

---

## 6. Bounded Action / Execution Boundary

历史 `Execution Contract` 的核心价值继续保留：受控执行必须有明确边界。

但目标架构先定义最小语义，不强迫所有场景共享历史 Packet 字段。

### 6.1 最小边界

任何具有副作用的 action 至少明确：

```text
ActionBoundary
- goal_ref
- work_ref
- action_ref
- responsible_principal
- executor_requirement / assigned_executor(optional)
- target_ref
- current_fact_refs[]
- allowed_actions[]
- forbidden_actions[]
- expected_outcome
- required_validation[]
- required_evidence[]
- security_constraints[]
- provider/tool constraints(optional)
- retry_policy(optional)
- stop_conditions[]
- escalation_conditions[]
```

### 6.2 可选扩展

只有场景真正需要时才增加：

- workspace identity；
- branch/head；
- lock / lease；
- timeout；
- idempotency key；
- device firmware version；
- provider precondition；
- network zone。

这样 Owner Direct、Coding Agent、CI、Device Worker 和 Human Engineer 都可以使用同一稳定语义，而不被 Git/Worker 历史字段绑死。

---

## 7. Work Admission

Goal Stewardship 可以提出 Work，但只有具备执行条件的 Work 才进入可执行集合。

Admission 至少检查：

- Goal 仍 current；
- Design Baseline 仍 current；
- scope / outcome 清楚；
- dependencies 满足或明确 blocked；
- validation 可判断；
- evidence expectation 清楚；
- responsibility 存在；
- required capability 可满足；
- 高影响 Decision 已解决；
- execution target 可用；
- mutation isolation 条件可满足；
- Authority 不冲突。

Work Admission 是语义判断 + deterministic guard 的组合。

---

## 8. Executor Capability

Executor 不按固定角色列表设计，而按 capability 描述。

可能能力：

- local filesystem access；
- authenticated Git provider mutation；
- C++/Qt development；
- build toolchain；
- device access；
- production deploy；
- read-only diagnostics；
- browser / enterprise app；
- high-trust local source handling。

选择 Executor 时匹配：

`Work Requirement × Project Policy × Available Capability × Trust Boundary`

模型更强不等于 Authority 更高。

---

## 9. Assignment / Scheduling Strategy

目标架构只稳定 **Assignment** 语义，不提前冻结调度机制。

### 9.1 Assignment

表示某个 action/execution 由哪个 Principal / Executor 负责。

### 9.2 可选策略

- direct invocation；
- owner push；
- worker pull；
- queue；
- scheduler；
- CI trigger；
- provider webhook；
- Human assignment。

### 9.3 Claim / Lease

只有出现多 Executor 竞争、长运行占用或 remote worker recovery 时才需要。

它们是调度/一致性机制，不是所有 Task 的核心产品对象。

---

## 10. Mutation Isolation

运行时必须避免冲突 mutation 破坏真实工程状态。

### 10.1 Mutation Domain

Action 在执行前需要确定可能发生冲突的资源域，例如：

- source workspace；
- branch / change set；
- config object；
- device slot；
- deployment target；
- project mutable resource。

### 10.2 隔离策略

可以采用：

- exclusive writer；
- isolated workspace / worktree；
- optimistic version check；
- resource lock；
- compare-and-swap；
- device partition；
- idempotency key。

### 10.3 稳定要求

- 冲突 mutation 不允许无保护并行；
- 不冲突 mutation 允许并行；
- stale observation/result 不覆盖 current state；
- destructive action 需要更强 readback 和 recovery；
- isolation failure 与工程失败区分归因。

---

## 11. Executor 启动

Executor 启动时不依赖 Human 复制长 Prompt。

典型流程：

1. resolve principal / executor identity；
2. resolve current assignment / action；
3. read current Action Boundary；
4. refresh required current facts；
5. verify target identity；
6. verify capability / security constraints；
7. acquire required isolation（如果需要）；
8. emit start observation；
9. execute bounded action；
10. run required validation；
11. collect observations / Evidence；
12. publish structured result；
13. perform required external readback；
14. release temporary isolation；
15. return responsibility to Goal Stewardship 或进入下一个合法 assignment。

具体 transport / daemon / CLI / SDK 后续决定。

---

## 12. Progress 与 Long-running

长运行工作需要可观察，但 Human 不需要看 token stream。

至少记录：

- started；
- current phase；
- last meaningful progress；
- blocked reason；
- heartbeat（需要时）；
- terminal observation。

这些属于 telemetry/observation，不等于 Task lifecycle。

---

## 13. Retry、Replan、REWORK

### Retry

在当前边界内处理可恢复瞬时失败，例如网络抖动、flaky test、临时工具错误。

### Replan

Goal Stewardship 根据新 Evidence 调整后续工程方案或 Work。

### REWORK

负责人 Review 已明确当前结果不满足 Acceptance，需要形成：

- failed condition；
- Evidence；
- expected correction；
- affected Design/Work；
- next bounded action；
- validation requirement。

### Human Decision

只有当前事实、Authority 或产品取舍无法由负责人合法决定时发生。

不能因为 Executor 失败就自动升级 Human。

---

## 14. Result 与 Observation

Executor 输出不能只是一句“done”。

至少要有结构化事实：

```text
ExecutionResult
- action_ref / execution_ref
- boundary_ref
- terminal_status
- observations[]
- actual_changes[]
- validation_results[]
- evidence_refs[]
- deviations[]
- unresolved_issues[]
- target_state_ref(optional)
- external_readbacks[]
- producer_principal
- started_at
- ended_at
```

自由文本 summary 用于解释，不替代真实 Evidence。

---

## 15. Result 到 Engineering Acceptance

一个执行结果最多说明“这次 Action/Execution 已经结束”。

它还需要经过：

1. structural validation；
2. boundary conformance；
3. required readback / observation；
4. Goal Stewardship semantic Review；
5. Work/Task engineering judgment；
6. Goal-level combination Review；
7. Engineering Acceptance；
8. Delivery；
9. Human Product Acceptance。

不是每个 Work 都需要 Human Review，但完整 Goal 最终仍进入 Human Product Acceptance，除非未来某类 Goal 明确采用其他验收策略。

---

## 16. Idempotency 与 Exactly-once

不追求全局 exactly-once。

架构先识别副作用风险。

### 可能需要强唯一性/幂等保护

- Human Acceptance record；
- destructive device action；
- production deployment；
- release / completion transition；
- Experience Promotion；
- resource isolation grant；
- external payment/license-like side effect（未来若存在）。

### 可以安全重试

- refresh Provider state；
- rebuild projection；
- read-only validation；
- search/index；
- context selection；
- deterministic build/test（环境允许时）。

具体事务/幂等机制后续按技术选型决定。

---

## 17. Fail-closed 与 Degraded Mode

### 必须阻止 mutation 的情况

- Authority ambiguous；
- current Design Baseline 无法确定；
- target identity 不明确；
- required precondition stale/unknown；
- mutation isolation 无法保证；
- destructive action readback/recovery 条件不足；
- required security capability 缺失。

### 可以 degraded continue 的情况

- optional model provider unavailable；
- search/index stale；
- dashboard projection failure；
- optional Experience mining unavailable；
- 某个 Provider 暂时不可用，但当前工作不依赖它；
- 非关键 telemetry 丢失。

系统要停止危险动作，而不是因为任何局部故障把整个 Goal 交回 Human。

---

## 18. Owner Review Runtime

Review 启动时 fresh-read：

- current Goal；
- current Design Baseline；
- current Work boundary；
- actual changes / observations；
- Validation；
- Evidence；
- external readback（需要时）；
- Project Facts；
- accepted Decisions；
- known risks。

Review 顶层结果：

- PASS；
- REWORK；
- HUMAN_DECISION。

内部可以有更多诊断状态，但 Human-facing 不制造大量并列 Gate。

---

## 19. Delivery Runtime

Goal Engineering Acceptance 成立后，Goal Stewardship 形成 Delivery projection。

Delivery 引用：

- original goal intent；
- current accepted Design Baseline；
- completed user scenarios；
- relevant actual changes；
- accepted validation/evidence；
- demo/artifact/environment/device entry；
- known limitations；
- remaining risks；
- Human acceptance question。

Delivery 不把未 accepted 的结果混入“已完成”。

---

## 20. Human Reject

Human Reject 后：

1. 记录 Acceptance = rejected；
2. Goal Stewardship 分类：requirement misunderstanding / design problem / implementation defect / scope change / acceptance change / new requirement；
3. 根据分类返回 Design、REWORK、Decision 或新 Goal；
4. 保留 Human feedback provenance；
5. 不把 Human 原话直接转成 Executor 指令。

---

## 21. Slice 0 Reference Sequence

```mermaid
sequenceDiagram
    participant H as Human
    participant S as Goal Stewardship
    participant D as Requirement & Design
    participant G as Governance Kernel
    participant E as Executor
    participant T as Execution Target
    participant V as Evidence / Review

    H->>S: 提出 Goal
    S->>D: 建立 Requirement Evidence
    D-->>S: current Design Baseline
    S->>G: Work / Action Intent
    G-->>S: Authorized Boundary
    S->>E: Assignment
    E->>T: 执行真实工程动作
    T-->>E: Observations
    E->>V: Result + Evidence
    V-->>S: Review inputs
    alt REWORK
      S->>G: next bounded work
    else Engineering PASS
      S->>H: Delivery
      H-->>S: Accept / Reject / New Requirement
    end
```

该 Sequence 不预设网络协议、消息总线、常驻 Owner、Worker Pull 或 Git branch。

---

## 22. Architecture Gate

运行时架构进入 PASS 前必须证明：

- Owner/Goal Stewardship 切换 Agent/Session 后能继续；
- Executor 不需要 Human 复制长 Prompt；
- Owner Direct、Coding Agent、CI、Device Worker 都能使用同一 bounded action 语义；
- repository 不是唯一 Execution Target；
- Claim / Lease 不是所有 Execution 的必需对象；
- 两个不冲突 mutation 可以隔离并行；
- stale Result 不覆盖 current state；
- Provider outage 可以按依赖范围 degraded/fail-closed；
- 普通 build/test failure 不请求 Human；
- Task/Work PASS 后负责人仍能发现 Goal-level mismatch；
- Human Reject 可以返回正确层级；
- Local → Team 增加 remote executors 时不改变 Goal / Evidence / Acceptance 语义。
