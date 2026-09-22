# ADS Core 领域模型与执行控制设计

> Status: **Design Baseline Draft**  
> Parent: ADS #14  
> Scope: ADS deterministic core；不定义 HyAgent 的推理策略。

## 1. 设计目标

ADS Core 必须把“工程工作、权限、执行、变更、证据、验收”表达为与 GitHub/Huayan/某种 Agent 无关的稳定语义。

Core 关注的是：

- 什么工作存在；
- 谁有权决定；
- 谁能执行；
- 哪次执行被授权；
- 哪些资源被占用；
- 哪些变更与结果可信；
- 什么条件允许状态推进；
- 什么事实是当前 canonical truth。

Core **不负责**：LLM reasoning、prompt engineering、自动 Skill ranking、IDE/UI、具体 GitHub API 调用。

---

# 2. Bounded Contexts

ADS Core 不应形成单体万能 FSM，建议划分六个语义上下文。

## 2.1 Work Control

对象：
- `Project`
- `WorkItem`
- `Task`
- `WorkQueueView`
- `Dependency`
- `Priority`
- `AdmissionDecision`

职责：描述“要做什么”和“什么时候允许进入可执行状态”。

## 2.2 Authority & Policy

对象：
- `Role`
- `AuthorityGrant`
- `CapabilityObservation`
- `Policy`
- `EffectivePolicy`
- `Decision`

职责：决定“谁有权做决定”“谁具备能力”“哪些动作允许发生”。

## 2.3 Execution Control

对象：
- `Execution`
- `ExecutionContract`
- `Executor`
- `Assignment`
- `Claim`
- `Lease`
- `Workspace`
- `WriterFence`

职责：把一个 Task 变成一次有界、可执行、可追踪的运行实例。

## 2.4 Change Control

对象：
- `Repository`
- `Baseline`
- `ChangeIdentity`
- `ChangeSet`
- `ChangeRequest`
- `IntegrationDecision`

职责：证明“改了什么、基于什么、如何进入 Development/Release Truth”。

## 2.5 Evidence & Acceptance

对象：
- `Result`
- `ValidationRun`
- `Evidence`
- `Review`
- `GateDecision`
- `Acceptance`
- `Release`

职责：证明工作是否满足 Contract，并由正确 Authority 作出最终判定。

## 2.6 Compatibility & Provenance

对象：
- `ContractVersion`
- `SchemaVersion`
- `CompatibilityRule`
- `MigrationRecord`
- `ProvenanceRef`

职责：保证系统演进时旧事实仍可解释，新事实不被旧实现污染。

---

# 3. Canonical Fact Model

## 3.1 Canonical Fact Store 是逻辑概念，不等于必须新建数据库

ADS 必须定义一个**唯一 canonical engineering facts boundary**，但其物理承载可以由部署决定：

- GitHub Issues/PR/refs；
- GitLab；
- repository-local versioned files；
- enterprise database；
- future HyAgent service store。

同一语义域同一时刻只能有一个 authoritative writer/source-of-truth。

禁止为了方便新增第二套 Queue/Result/Acceptance/Status store。

## 3.2 Projection

以下都只能是 projection/read model：

- UI status；
- chat summary；
- dashboard；
- local cache；
- telemetry aggregation；
- search index。

Projection 不得反向覆盖 canonical fact。

## 3.3 Truth level

每个可演进事实至少携带：

- `truth_level = release | development | candidate | historical`
- `source`
- `version`
- `created_at`
- `supersedes?`
- `decision_source?`

---

# 4. 核心对象设计

## 4.1 Project

最小语义：

```text
Project
- project_id
- profile_ref
- repository_topology
- provider_bindings
- authority_mapping
- policy_set
- compatibility_set
```

`Project` 是治理边界，不是单仓库别名。

## 4.2 WorkItem

```text
WorkItem
- work_item_id
- project_id
- type
- goal
- value
- priority
- dependencies
- decision_refs
- lifecycle_state
```

WorkItem 表达目标，不直接授权 mutation。

## 4.3 Task

```text
Task
- task_id
- work_item_id
- goal
- scope
- non_goals
- dependencies
- admission_policy
- required_authorities
- completion_contract
```

Task 是最小可执行规划单位，但仍不是一次具体执行。

## 4.4 Executor

```text
Executor
- executor_id
- executor_type
- capabilities
- trust_level
- runtime_location
- provider/model metadata
```

`executor_type` 可以是 Human、Agent、CI、Service、Device Runner。

注意：`capabilities` 不能产生 `AuthorityGrant`。

## 4.5 Execution

```text
Execution
- execution_id
- task_id
- generation
- contract_ref
- baseline_ref
- executor_ref?
- assignment_ref?
- workspace_ref?
- state
- started_at?
- terminal_at?
```

一次 REWORK 通常形成新 generation，而不是抹掉旧 execution。

## 4.6 Assignment / Claim / Lease

这三者是**可选并发控制能力**，不能强迫所有流程使用。

- `Assignment`：某次 Execution 被指派给哪个 Executor；
- `Claim`：多个兼容 Executor 竞争时的原子 winner 语义；
- `Lease`：Claim/Assignment 的活性窗口。

Owner Direct Execution 可以不创建独立 Claim/Lease。

Worker Pool 模式通常需要 Claim/Lease。

## 4.7 Workspace

```text
Workspace
- workspace_id
- project_id
- repository_bindings
- authority_source
- state
- cleanliness
- current_change_identity?
- active_writer?
```

Core 不要求 workspace 必须是 git worktree、clone、container 或 sandbox；这些是 Runtime/Provider capability。

不变量：

`one mutable physical workspace/index/HEAD -> at most one active writer`

## 4.8 ChangeIdentity

ChangeIdentity 用于证明“这次 mutation 属于哪个工作上下文”。

可以绑定：

- branch；
- commit range；
- ChangeSet ID；
- provider-native change object；
- multi-repo change group。

Core 不要求永久 `1 Task = 1 branch = 1 PR`。

## 4.9 Result

```text
Result
- result_id
- execution_id
- contract_version
- baseline_ref
- final_refs
- changed_paths
- actions
- validation_refs
- evidence_refs
- deviations
- terminal_disposition
```

Result 是 Executor 的**完成提案**，不是 Acceptance。

## 4.10 Evidence

```text
Evidence
- evidence_id
- subject_ref
- evidence_type
- source_type
- source_ref
- observed_at
- environment
- integrity_ref
- trust_class
```

`source_type` 至少：

- `tool_observed`
- `provider_observed`
- `runtime_observed`
- `agent_self_reported`
- `human_observed`

关键 Gate 不得只依赖 `agent_self_reported`。

---

# 5. Lifecycle 设计

## 5.1 Work Lifecycle

```text
DEFINED
  -> READY
  -> IN_PROGRESS
  -> REVIEW
  -> ACCEPTED
  -> COMPLETED
```

旁路状态：

- `BLOCKED`
- `WAITING_DECISION`
- `CANCELLED`

`HUMAN_DECISION` 是 Gate outcome / stop reason，不直接作为 Work state；其状态投影可为 `WAITING_DECISION`。

## 5.2 Execution Lifecycle

```text
PLANNED
  -> AUTHORIZED
  -> RUNNING
  -> RESULT_READY
  -> TERMINAL
```

旁路：

- `WAITING_EXTERNAL`
- `FAIL_CLOSED`
- `ABORTED`

## 5.3 Review Gate

顶层 Review/Gate outcome 固定：

- `PASS`
- `REWORK`
- `HUMAN_DECISION`

Machine Validation、Security Gate、Provenance Gate 等是 sub-gate，不新增顶层枚举。

## 5.4 Change Lifecycle

```text
BASELINED
 -> MUTATING
 -> CHANGESET_READY
 -> CHANGE_REQUESTED?
 -> INTEGRATED?
```

是否存在 ChangeRequest、是否 merge、如何 integration 均由 Project/Provider Policy 决定。

`INTEGRATED != ACCEPTED`；Acceptance 必须单独证明。

## 5.5 Release Lifecycle

```text
ACCEPTED DEVELOPMENT FACT
 -> RELEASE_CANDIDATE
 -> RELEASE_ACCEPTED
 -> RELEASED
```

具体 branch/tag/package 规则属于 Project Profile。

---

# 6. Authority / Capability / Delegation

## 6.1 AuthorityGrant

```text
AuthorityGrant
- authority_id
- project_id
- semantic_scope
- holder_role
- allowed_decisions
- constraints
- source
```

## 6.2 CapabilityObservation

```text
CapabilityObservation
- subject
- capability
- available
- evidence_ref
- freshness
```

Capability 是动态事实，Authority 是语义授权，两者独立。

## 6.3 Delegation Necessity

委托前必须能证明：

```text
required_capability
owner_capability = unavailable
bounded_executor_capability = available
semantic_authority remains with owner
```

如果 Owner capability 可用，则默认 Owner Direct Execution。

---

# 7. Effective Policy

ADS 必须有统一 Policy resolution，而不是每个工具自行解释规则。

建议优先级：

```text
Human / Organization hard decision
> ADS Core invariant
> Accepted project policy / Project Profile
> Provider capability/policy
> Task policy
> Execution Contract
> Runtime observation
```

下层只能**收紧**上层 hard constraint，不能静默放宽。

如果两个同级 canonical policy 冲突且没有 precedence：`FAIL_CLOSED`。

`EffectivePolicy` 必须可解释：输出每条有效规则的 source/provenance。

---

# 8. Commands, Events, Decisions

ADS Core 应区分三种信息。

## 8.1 Command

请求改变 canonical state，例如：

- `AdmitTask`
- `AuthorizeExecution`
- `AcquireExecution`
- `PublishResult`
- `SubmitReview`
- `AcceptWork`
- `ReleaseWork`

Command 必须先过 Authority + Policy + Preconditions。

## 8.2 Event

已发生且不可篡改的事实，例如：

- `TaskAdmitted`
- `ExecutionAuthorized`
- `ExecutionAcquired`
- `ResultPublished`
- `ReviewSubmitted`
- `WorkAccepted`
- `ReleasePublished`

不要求实现 Event Sourcing，但语义上必须区分“请求”和“已发生事实”。

## 8.3 Decision

带 Authority 的语义判定，例如：

- product decision；
- architecture decision；
- review decision；
- acceptance decision；
- human decision。

Decision 必须有 `decision_source` 和 scope。

---

# 9. Execution Modes

## 9.1 Owner Direct

适用：Owner 有 Authority 且 runtime capability 可完成。

流程：

```text
Task admitted
-> Owner reads EffectivePolicy
-> Owner performs action
-> observed Evidence
-> Review/Acceptance
```

不应为了“统一形式”强制制造 Local Packet / Claim。

## 9.2 Bounded Delegated

适用：Owner 缺少本地 checkout/build/test/device 等 capability。

```text
Owner freezes Contract
-> bind baseline + scope + mutation limits
-> Executor validates entry
-> guarded execution
-> Result + Evidence
-> terminal stop
-> Owner fresh-read
-> Review/Acceptance
```

当前 Huayan accepted Owner-centric Local Execution 主要属于该模式。

## 9.3 Worker Acquisition

适用：存在多个 Owner-admitted READY Task，希望 Worker 自动机械领取。

```text
READY projection
-> compatibility filter
-> deterministic ordering
-> atomic acquire
-> Assignment
-> exact Contract
-> execute
-> Result/readback
-> release/recycle
-> AVAILABLE
```

Worker 不决定 Task 是否应该 READY，也不产生产品优先级。

Huayan #2776/PR #2938 当前仅提供 Candidate evidence；Standalone ADS 必须等其 Acceptance + portability review 后再确定实现复用程度。

## 9.4 Automated Validation

CI/validation service 可以 acquire 受限 Validation Execution，但不能因运行成功获得 Acceptance Authority。

---

# 10. Failure Semantics

ADS 必须 fail-closed 的典型情况：

- Authority source unreadable；
- Contract missing/ambiguous；
- baseline stale/unreadable；
- workspace identity mismatch；
- competing writer；
- provider mutation outcome ambiguous；
- incompatible schema/contract version；
- required evidence missing；
- policy conflict unresolved。

可自动 REWORK 的典型情况：

- build/test failure；
- implementation defect；
- evidence incomplete但可重新获取；
- Contract 内允许的修复；
- transient tool failure 且 retry policy 允许。

只有以下类别应进入 Human Decision：

- 产品范围/价值冲突；
- 架构方向不可从 accepted facts 推导；
- 高风险不可逆操作授权；
- Authority 冲突；
- 安全/合规需要 Human 承担责任；
- 多个合法方案之间存在真实策略选择。

---

# 11. Observability & Telemetry

核心指标必须绑定 provenance：

- execution start/stop；
- claim/acquire/release（如适用）；
- retries；
- command/tool failures；
- machine gate result；
- semantic review result；
- rework round；
- scope drift；
- evidence defect；
- human decision；
- unnecessary escalation/pause；
- contract amendment；
- experience candidate。

必须区分：

- Machine Gate First-pass Rate；
- Semantic Review First-pass Rate。

不得用一个“总体 PASS rate”掩盖二者差异。

---

# 12. Core API Boundary（逻辑接口）

Standalone ADS 至少需要稳定的逻辑接口，具体语言/API 后定：

```text
WorkService
- define/admit/read/transition

AuthorityService
- resolve_role/authority/capability/delegation

ExecutionService
- authorize/assign/acquire/release/terminate

PolicyService
- resolve_effective_policy/evaluate

ChangeService
- bind_baseline/change_identity/integration

EvidenceService
- record/verify/query

ReviewService
- review/accept/rework/human-decision

CompatibilityService
- validate_schema/version/migrate
```

HyAgent 通过这些稳定语义接口消费 ADS，而不是直接依赖 Huayan Python 模块或 GitHub 数据结构。

---

# 13. 设计验证矩阵

| 场景 | 必须证明 |
|---|---|
| Owner Direct | 无不必要 delegation |
| Bounded Local | packet/contract 外 mutation=0 |
| REWORK | 不依赖 Human 手工 continue |
| Human Decision | 仅真实决策升级 |
| Worker Pool | Worker 不创造 READY/priority/scope |
| Multi-workspace | one workspace one writer |
| Multi-repo | one Work identity, N ChangeSets |
| Provider variation | Core 不修改 |
| Ambiguous mutation | 不 blind retry |
| Candidate vs Truth | Candidate 不能运行成 Accepted Authority |

---

# 14. 与迁移的关系

Huayan 中任何模块、规则、脚本、Schema 必须先映射到本文对象/接口后，才能决定迁移。

若找不到 Target Capability：默认 `REFERENCE_ONLY` 或 `RETIRE_REJECT`，而不是为了保留历史代码新增 Core 概念。

因此 migration 的输入是本文设计，Huayan source 只是 provenance source。
