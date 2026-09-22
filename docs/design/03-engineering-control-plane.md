# 03 — Engineering Control Plane

## 1. 定位

Engineering Control Plane 是 HyAgent 的确定性工程内核。原 ADS Core 的有效设计在此收敛，但它不再作为独立产品阶段存在。

它解决五类问题：

- 当前工作是什么；
- 谁有权做什么；
- 某次执行允许做什么；
- 证据是否可信；
- 结果是否可以进入下一生命周期。

## 2. 领域对象

```mermaid
classDiagram
    class Project
    class Repository
    class WorkItem
    class Task
    class Execution
    class ExecutionContract
    class Assignment
    class Claim
    class Lease
    class Workspace
    class ChangeSet
    class ChangeRequest
    class ValidationRun
    class Evidence
    class Review
    class Acceptance
    class Release

    Project "1" --> "1..*" Repository
    Project "1" --> "0..*" WorkItem
    WorkItem "1" --> "1..*" Task
    Task "1" --> "0..*" Execution
    Execution "1" --> "1" ExecutionContract
    Execution "0..1" --> "1" Assignment
    Assignment "0..1" --> "1" Claim
    Claim "0..1" --> "1" Lease
    Execution "1" --> "1" Workspace
    Execution "1" --> "0..*" ChangeSet
    ChangeSet "0..*" --> "0..*" ChangeRequest
    Execution "1" --> "0..*" ValidationRun
    ValidationRun "1" --> "0..*" Evidence
    ChangeRequest "1" --> "0..*" Review
    Task "1" --> "0..1" Acceptance
    Acceptance "1" --> "0..1" Release
```

对象之间通过稳定 ID 关联，不通过聊天上下文隐式关联。

## 3. 生命周期分离

HyAgent 不使用一个万能状态机。

### Work 生命周期

```mermaid
stateDiagram-v2
    [*] --> Defined
    Defined --> Ready
    Ready --> InProgress
    InProgress --> Review
    Review --> Accepted
    Accepted --> Completed
    Review --> InProgress: REWORK
    Defined --> Blocked
    Ready --> Blocked
    InProgress --> HumanDecision
    Blocked --> Ready
    HumanDecision --> InProgress
    InProgress --> Cancelled
```

### Execution 生命周期

```mermaid
stateDiagram-v2
    [*] --> Planned
    Planned --> Authorized
    Authorized --> Running
    Running --> ResultReady
    ResultReady --> Terminal
    Running --> WaitingExternal
    WaitingExternal --> Running
    Planned --> FailClosed
    Authorized --> FailClosed
    Running --> FailClosed
    Running --> Aborted
```

Task 的 REWORK 通常生成新的 Execution generation；已经完成的 Execution 不被篡改。

## 4. Authority 模型

Authority 从组织/人员对语义角色的授权产生，不从工具能力产生。

```mermaid
flowchart LR
    H[Human / Organization] --> R[Semantic Role]
    R --> A[Authority Scope]
    E[Executor Capability] -.does not grant.-> A
    A --> D[Decision]
```

核心 Authority scope 至少包括：

- Product / Requirement；
- Architecture；
- Planning / Delivery；
- Engineering System；
- Execution；
- Mutation；
- Review；
- Acceptance；
- Release；
- Knowledge Promotion。

Project Profile 将这些语义角色映射到实际人员、团队或自动化身份。

## 5. Execution Contract

Execution Contract 是 Control Plane 与任意 Executor 之间的正式接口。

最小字段：

```text
contract_version
project_id / work_item_id / task_id / execution_id
authority_source
baseline / truth_ref
executor_requirements
workspace_constraints
repositories
allowed_mutations
allowed_paths / forbidden_paths
change_identity
required_work
required_validation
required_evidence
security_constraints
stop_conditions
result_contract
amendment_history
```

自然语言只用于解释；Contract 必须有机器可验证表达。

## 6. 执行模式

### Owner Direct
拥有 Authority 且具备 Capability 的 Owner 直接完成工作，不人为制造 delegation。

### Bounded Delegation
Owner 冻结 Contract，把本地 edit/build/test/device 等机械执行委托给 Executor。Delegation 不转移产品、架构、Review、Acceptance Authority。

### Worker Acquisition
Worker 从 Owner-admitted Ready projection 中机械 acquire Execution。该模式支持连续消费，但 Worker 不创造优先级、Scope 和验收结论。

### Automation / CI
CI、build farm、validation runner 等按 Contract 作为受限 Executor。

## 7. Policy 与 Gate

Policy 决定规则，Gate 决定某个生命周期边界能否通过。

Control Plane 内部关键不变量直接由代码保证；组织/项目可配置规则通过 Policy Engine Port 扩展。

Top-level Review outcome 保持：

- `PASS`
- `REWORK`
- `HUMAN_DECISION`

其他状态只能是 sub-gate，不替代顶层结果。

## 8. Evidence 与 Acceptance

Evidence 必须携带：

- producer；
- source type；
- timestamp；
- exact subject/ref；
- environment；
- integrity metadata；
- related execution/validation；
- retention policy。

可信度按来源分层：Tool-observed、Provider-observed、Runtime-observed、Human-observed、Agent self-reported。

Agent 自报不能单独证明 commit、push、test PASS、merge、release 或 Acceptance。

## 9. 并发与 exactly-once

Control Plane 必须支持：

- execution generation；
- claim arbitration；
- stale generation rejection；
- one writer per mutable workspace；
- exactly-once Result publication semantics；
- idempotency key；
- duplicate successor prevention；
- ambiguous external mutation outcome 进入 reconciliation，而不是盲目重试。
