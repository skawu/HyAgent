# HyAgent 运行时与执行架构

> 状态：Architecture Design V1 / ACTIVE  
> 重点：Owner Runtime、ADS Core、Execution Contract、Executor/Worker、Result/Evidence、REWORK 与 Human Decision 的运行关系。

---

## 1. 运行时设计目标

HyAgent 的运行时不能设计成“一个 Agent 一直在循环调用工具”。

它需要同时支持：

- 持续 Owner responsibility；
- 多种 Executor；
- 可恢复执行；
- 确定性治理；
- provider readback；
- ordinary retry / REWORK；
- Human Decision；
- Local source / device 环境；
- future worker acquisition；
- Owner / Executor 可以由不同模型、进程、机器甚至 Human 承担。

因此运行时采用：

> **Owner Runtime 负责持续目标与工程组织；ADS Core 负责确定性治理；Execution Runtime 负责具体有界执行。**

---

## 2. 三层运行责任

### 2.1 Owner Runtime

对完整 Goal 负责。

负责：

- current facts refresh；
- requirement/design synthesis；
- engineering solution；
- task breakdown；
- task admission；
- executor selection；
- execution coordination；
- evidence interpretation；
- review / rework；
- delivery synthesis。

### 2.2 ADS Core

负责：

- authority；
- task/execution identity；
- execution contract；
- assignment；
- mutation policy；
- workspace/writer safety；
- required validation/evidence；
- review/acceptance authorization；
- completion integrity。

### 2.3 Executor Runtime

负责：

- 获取当前授权 Execution Contract；
- 进入合法 workspace/environment；
- 执行 required work；
- 运行 required validation；
- 产生 Evidence；
- 提交 Result；
- 在当前 Contract 内处理普通可恢复问题；
- 触发 stop condition 时停止。

---

## 3. Owner Runtime 状态不等于模型 Session

Owner Runtime 需要一套 durable checkpoint。

### 3.1 Owner Checkpoint

概念上至少包含：

```text
OwnerCheckpoint
- goal_ref
- owner_assignment_ref
- accepted_design_baseline_ref
- current_solution_ref
- open_decisions[]
- task_graph_ref
- active_execution_refs[]
- latest_review_refs[]
- current_risks[]
- human_acceptance_ref
- project_fact_snapshot_ref
- selected_capabilities_ref
- next_responsibility
- checkpoint_version
```

具体存储格式后续技术选型决定。

### 3.2 恢复规则

Owner Runtime 启动 / 切换模型 / 切换 Agent 时：

1. resolve current Owner Assignment；
2. load current Goal；
3. load current Accepted Design Baseline；
4. refresh high-impact Project Facts；
5. load task/execution/review state；
6. load open Human Decisions；
7. resolve selected Domain/Skill；
8. derive next responsibility；
9. 只有必要时才恢复历史 conversation excerpts。

Conversation history 是辅助 Evidence，不是 Owner continuity 的主载体。

---

## 4. Planning 与 Task Admission

Owner 可以提出多个 Task，但 Task 只有经过 Admission 才进入可执行状态。

Admission 至少检查：

- Goal current；
- Design Baseline current；
- Scope 明确；
- dependencies 满足或显式 blocked；
- validation 可判断；
- evidence expectation 明确；
- owner authority 存在；
- executor capability 可满足；
- workspace/environment 可用；
- 没有未解决的高影响 Human Decision；
- 不与 active writer / conflicting task 冲突。

Task admission 是 Owner semantic decision + ADS deterministic checks 的组合。

---

## 5. Execution Contract

### 5.1 Contract 是执行唯一入口

Executor 不能只根据：

- Issue title；
- Chat 消息；
- README；
- branch name；
- 上一个 Agent 的自由文本总结；

自行推断可以做什么。

必须存在 current Execution Contract。

### 5.2 Contract 语义

至少覆盖：

```text
ExecutionContract
- contract_id
- contract_version
- goal_ref
- task_ref
- execution_ref
- owner_ref
- executor_ref / capability_requirement
- accepted_baseline_ref
- workspace_requirement
- source_baseline
- scope
- forbidden_scope
- required_work
- allowed_mutation
- allowed_tools
- required_validation
- required_evidence
- provider_constraints
- security_constraints
- lease / timeout(optional)
- retry_policy
- stop_conditions
- human_decision_conditions
```

### 5.3 Static 与 dynamic facts 分离

Contract 中应区分：

**相对稳定**：scope、required work、validation、forbidden area。

**动态运行事实**：current branch head、active lease、workspace id、provider status。

不能把会变化的事实冻结到 long-lived Contract 后长期不刷新。

---

## 6. Execution Modes

### 6.1 Owner Direct

Owner 有 capability 且 policy 允许时直接执行。

仍需：

- task / execution identity；
- scope；
- validation；
- evidence；
- review/acceptance separation。

“Owner 自己做”不等于绕过治理。

### 6.2 Bounded Delegated Execution

Owner 因真实 capability gap 把 Task 委派给 Executor。

典型：

- local checkout；
- local build；
- device access；
- authenticated provider action；
- specialized toolchain。

Executor 不扫描全局 backlog，只执行当前 Assignment。

这是当前最保守、最容易先落地的外部执行模式。

### 6.3 Worker Acquisition（未来）

当 Worker Loop 正式设计和验证后，可以允许 registered Worker 从 Owner 已准入的 Ready Projection 中机械 acquire。

关键边界：

- Owner 决定哪些 Task admitted；
- Worker 只做 mechanical acquire；
- no product/architecture/priority decision；
- atomic acquisition；
- unique assignment generation；
- result/recycle；
- current contract 必须机器可读。

它是 Execution Mode，不重新定义 Core semantic。

### 6.4 CI / Build / Test Executor

这类 Executor 通常输入固定、authority 较窄。

需要明确：

- trigger source；
- environment identity；
- artifact/evidence provenance；
- result observation；
- whether rerun is same execution or successor execution。

### 6.5 Device Executor

访问目标硬件、嵌入式设备、远程系统。

额外要求：

- device identity；
- environment / firmware version；
- destructive action class；
- physical / safety constraints；
- readback；
- offline/disconnect recovery。

---

## 7. Assignment、Claim、Lease 与 Writer

这些概念不是所有 Execution 都强制需要，但语义边界要明确。

### Assignment

谁被授权执行哪一个 Execution Contract。

### Claim

在多 Executor 竞争同一个 Ready Task 时的 acquire 语义。

### Lease

防止长运行 Executor 永久占用 assignment / workspace 的时间约束。

### Writer ownership

对一个实际可变 workspace/source tree 的写入所有权。

### 设计原则

- single local workspace 默认只允许一个 active writer；
- Claim 不等于 Owner Approval；
- Lease expiration 不自动代表工程失败；
- workspace mismatch 必须 fail-closed；
- stale generation 的 Result 不得覆盖 current result。

---

## 8. Executor 启动流程

一个 Executor 接收工作时建议遵循：

1. resolve executor identity；
2. resolve current assignment；
3. read current Execution Contract；
4. verify contract version / generation；
5. verify workspace / environment identity；
6. verify source baseline / current head；
7. verify writer authority；
8. verify allowed tools / capability；
9. emit START observability；
10. execute bounded work；
11. run required validation；
12. collect Evidence；
13. publish Result；
14. exact readback；
15. release lease/writer；
16. stop or obtain next legal assignment depending on execution mode。

这套流程后续应由 maintained runtime/tool 实现，而不是要求 Human/Agent 背长 Prompt。

---

## 9. Long-running 与 progress

任何明显长运行步骤都要可观察。

目标不是让 Human 看 token stream，而是让系统知道：

- start；
- current phase；
- last real progress；
- heartbeat；
- blocked reason；
- terminal result。

Executor 可使用：

`START → PHASE / PROGRESS → DONE | FAIL | BLOCKED`

这些属于 telemetry，不直接等于 Task lifecycle。

---

## 10. Retry、Replan 与 REWORK

### 10.1 Retry

同一 Contract 范围内的可恢复重试，例如：

- network transient；
- flaky test rerun；
- tool temporary failure。

不改变 Goal / Task / Scope。

### 10.2 Replan

Owner 根据新 Evidence 调整工程方案或后续 Task。

可能不需要 Human。

### 10.3 REWORK

Owner Review 已发现当前 Result 不满足 acceptance，需要明确返工。

REWORK 要产生新的事实：

- problem；
- evidence；
- expected correction；
- affected task / baseline；
- validation requirement。

### 10.4 Human Decision

只有超出 Owner 当前 Authority 或存在高影响歧义时才发生。

不能因为 Executor 报错就自动请求 Human。

---

## 11. Result Model

Result 不是自然语言总结，而是执行事实入口。

概念结构：

```text
ExecutionResult
- execution_ref
- contract_ref
- terminal_status
- actual_changes[]
- validation_results[]
- evidence_refs[]
- deviations[]
- unresolved_issues[]
- environment_ref
- provider_readbacks[]
- started_at
- ended_at
- producer_principal
- result_generation
```

自由文本 summary 可以存在，但不能代替结构化事实。

---

## 12. Result Acceptance

Result 发布后至少经过：

1. machine structural validation；
2. contract conformance；
3. provider/tool readback（需要时）；
4. Owner semantic Review；
5. Task Engineering Acceptance；
6. Goal-level combination Review；
7. Engineering Acceptance；
8. Delivery；
9. Human Product Acceptance。

不是所有 Task 都需要走完整 Human 层，但完整 Goal 最终需要 Human Acceptance，除非产品明确把该类 Goal 定义为 non-Human-final。

---

## 13. Exactly-once 与 Idempotency

不应该追求所有操作“全局 exactly once”。成本太高且不必要。

需要逐边界判断。

### 强要求候选

- unique Assignment generation；
- Human Acceptance record；
- Experience Promotion；
- release/completion transition；
- destructive external mutation；
- single-writer workspace grant。

### 可 idempotent retry

- fetch provider state；
- refresh context；
- search/index；
- rebuild projection；
- read-only validation；
- repeatable build/test（在环境允许时）。

后续技术选型应针对这些边界选择 transaction / compare-and-set / idempotency-key 等机制，而不是先选分布式事务框架。

---

## 14. Fail-closed 与 Degraded Mode

### Fail-closed 情况

- ambiguous Authority；
- stale/unknown Execution Contract generation；
- workspace/source baseline mismatch；
- conflicting active writer；
- missing required security capability；
- destructive mutation readback unavailable；
- current Accepted Baseline 无法确定。

### Degraded but continue 情况

- optional model provider unavailable；
- search index stale；
- non-critical dashboard projection failure；
- provider issue metadata 暂时无法刷新，但当前工作不依赖该字段；
- optional Experience mining unavailable。

系统必须区分“需要停止 mutation”和“整个 Goal 什么都不能做”。

---

## 15. Owner Review Runtime

Owner Review 启动时应 fresh-read：

- current Goal；
- current Accepted Design Baseline；
- Task Contract；
- actual Change；
- Validation；
- Evidence；
- provider readback；
- project rules；
- known risks。

Review 不能只看 Executor summary。

Review output 只使用顶层：

- PASS；
- REWORK；
- HUMAN_DECISION。

内部 sub-gates 可以更多，但不暴露成并列顶层状态。

---

## 16. Delivery Runtime

当 Goal Engineering Acceptance 成立后，Owner Runtime 创建 Delivery projection。

Delivery 需要：

- current accepted Goal intent；
- current accepted Baseline；
- accepted changes；
- important validation/evidence；
- experiential entry；
- known limitations；
- Human acceptance question。

Delivery 不允许把尚未 accepted 的 Task Result 混入“已完成”部分。

---

## 17. Human Reject 流程

Human Reject 后：

1. create Acceptance Result = rejected；
2. Owner 分类：requirement/design/implementation/scope/acceptance/new requirement；
3. 如果需求/设计问题，进入 Requirement & Design；
4. 如果实现问题，创建 REWORK；
5. 如果 Scope/Acceptance 变化，必要时 Human Decision；
6. 如果是新需求，当前 Goal 可完成，新建后续 Goal 候选；
7. 新事实全部可追溯到 Human feedback。

不能把 Human 原话直接作为 Executor Task。

---

## 18. Slice 0 Reference Sequence

```mermaid
sequenceDiagram
    participant H as Human
    participant W as Workspace
    participant O as Owner Runtime
    participant A as ADS Core
    participant E as Executor
    participant P as Provider/Device

    H->>W: 提出 Goal
    W->>O: Requirement Evidence
    O->>O: 形成 Design Baseline
    O->>A: 提交 Task / Execution Contract
    A-->>O: Contract accepted
    A->>E: Assignment
    E->>P: 执行修改/构建/测试/设备操作
    P-->>E: observed facts
    E->>A: Result + Evidence refs
    A-->>O: validated execution facts
    O->>O: Review
    alt REWORK
      O->>A: Amendment / successor Task
      A->>E: new Assignment
    else PASS
      O->>W: Delivery
      W->>H: Human Acceptance
    end
```

该 Sequence 只描述逻辑职责，不预设网络协议或进程边界。

---

## 19. 架构验证重点

Runtime Architecture 进入 PASS 前，需要用真实案例证明：

- Owner 切换 Agent/Session 后继续 Goal；
- Local Executor 不需要 Human 复制长 Prompt；
- Executor 只能执行 current assignment；
- stale Result 不覆盖 current generation；
- provider outage 能正确 degrade / fail-close；
-普通 build failure 不请求 Human；
- Task PASS 后 Owner 仍能发现 Goal-level mismatch；
- Human Reject 可以返回正确层级；
- future Worker Loop 可以作为新 mode 插入而不改 Contract semantic。
