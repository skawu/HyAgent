# HyAgent Work、Action 与 Execution 模型

> 状态：Architecture Design V1 / P0 CANDIDATE  
> 目的：明确“要交付什么”“允许做什么”“实际发生了什么”的边界，避免把 Task、Execution、Git branch、Worker Assignment 和 Result 混成一体。

---

## 1. 三个对象解决三个不同问题

### Work

回答：

> **为了完成 Goal，需要交付什么可判断的工程结果？**

### Action

回答：

> **当前允许某个 Principal 对某个 Execution Target 做什么？**

### Execution

回答：

> **一次实际执行尝试中发生了什么？**

稳定关系：

`Goal → Work → Authorized Action → Execution / Observation → Evidence → Review`

它们不要求一一对应。

---

## 2. Work

Work 是 Goal Stewardship 组织工程工作的最小可交付单元。

### 2.1 Work 至少表达

- goal_ref；
- outcome；
- scope；
- constraints；
- dependencies；
- acceptance / validation expectation；
- evidence expectation；
- required capability；
- responsibility；
- relevant current design refs。

### 2.2 Work 不应包含

- 某个 Worker 的临时 lease；
- current branch head 这类 runtime-fresh 信息；
- 特定 Provider token；
- 某次执行 stdout；
- Agent 的自由推理过程。

### 2.3 Work 可以没有独立 Execution

例如：

- Owner 修改一段设计并完成内部 Review；
- Human 完成一个 Decision；
- 只进行事实确认。

不是所有 Work 都必须先建“Worker Task”。

---

## 3. Action Intent

当某个 Work 需要真实行为时，由 Goal Stewardship 或 Executor 提出 Action Intent。

至少表达：

- work_ref；
- proposer_principal；
- action_type；
- target_ref；
- requested_effect；
- relevant facts；
- requested capabilities。

Intent 只表示“希望发生”，不表示已经授权。

---

## 4. Action Boundary

Governance 根据当前 Authority、Policy、Target 和 Facts，把合法 Intent 转成受控 Action Boundary。

### 4.1 Mandatory Core

对于**有副作用 action**，最小稳定语义建议为：

```text
ActionBoundary
- action_id
- goal_ref
- work_ref
- responsible_principal
- target_ref
- baseline_refs[]
- allowed_effects[]
- forbidden_effects[]
- expected_outcome
- required_validation[]
- required_evidence[]
- stop_conditions[]
- escalation_conditions[]
- authority_ref
- boundary_version
```

### 4.2 Conditional Extensions

只有场景需要时增加：

- assigned_executor；
- workspace_ref；
- branch/head；
- device version；
- provider precondition；
- time budget；
- lease；
- lock/isolation token；
- idempotency key；
- network zone；
- tool allowlist。

### 4.3 Read-only Action

低风险只读操作可以使用简化 boundary。

目标不是所有读取都先走复杂审批，而是仍能表达：

- 谁在读取；
- 读取什么；
- 数据边界；
- sensitive/egress policy；
- 来源和 freshness。

因此 Architecture V1 不要求“每次 search 都创建完整 Execution Contract”。

---

## 5. Execution

Execution 是 Action Boundary 被实际执行的一次尝试。

### 5.1 Execution identity

需要区分：

- 同一个 Action 的 retry；
- 新的 successor action；
- REWORK 后的全新工作；
- provider-level retry；
- same execution process restart。

### 5.2 Execution 至少记录

- execution_ref；
- action_boundary_ref；
- executor_principal；
- target observation；
- started_at / ended_at；
- terminal status；
- actual effects；
- validation results；
- evidence refs；
- deviations；
- unresolved issues；
- external readbacks；
- runtime provenance。

---

## 6. Retry vs Successor Execution

### Retry

适用于：

- 相同 boundary；
- 相同 intended effect；
- 没有改变 Work/Design；
- 前一次没有产生不可安全重复的副作用，或动作具备幂等保障。

例如：network transient、flaky command、provider timeout after confirmed no mutation。

### Successor Execution

适用于：

- target baseline changed；
- required correction changed；
- previous execution产生了部分副作用；
- Design / Work 被修改；
- isolation context changed；
- retry policy 不再允许。

Successor 必须有新的 identity，并保持与前一次的 lineage。

---

## 7. REWORK 与 Work/Action

REWORK 不是重新执行原来的 Action。

负责人 Review 后至少形成：

- failed condition；
- supporting Evidence；
- affected Work/Design；
- correction intent；
- required new validation。

如果 correction 仍属于原 Work，可以形成 successor Action。

如果 Work 的 outcome/scope 已改变，应修改或创建新的 Work。

如果 Design Baseline 已改变，所有受影响 Action Boundary 都要重新评估。

---

## 8. Composite Work 与 Multi-target Action

### 8.1 优先拆分原则

如果一个工程结果涉及多个独立 Target，优先拆成多个 Action，方便：

- isolation；
- evidence；
- retry；
- responsibility；
- provider readback。

### 8.2 Composite Action

某些场景确实需要跨 Target 协调，例如：

- 配置 + deployment；
- firmware + device reboot；
- source change + schema migration。

目标架构不假定存在全局分布式事务。

Composite Action 需要明确：

- sub-actions；
- ordering；
- partial success；
- compensation / recovery；
- acceptance condition。

技术选型阶段再决定是否使用 workflow / saga / transaction-like mechanism。

---

## 9. Assignment

Assignment 只解决：

> 当前哪个 Principal / Executor 负责执行这个 Action？

它不等于 Work Ownership，也不等于 Goal Owner。

一个 Action 可以：

- 直接由 Owner 执行；
- 分配给 Human Engineer；
- 分配给 Coding Agent；
- 分配给 CI；
- 分配给 Device Worker。

Assignment 的实现可以 push、pull、queue、scheduler，Architecture V1 不冻结。

---

## 10. Mutation Isolation 与 Action Boundary

Action Boundary 应声明其 mutation domain / isolation requirement（如果有 mutation）。

例如：

- same source workspace：exclusive writer；
- independent worktree：可并行；
- same device firmware slot：exclusive；
- same config object：optimistic version check；
- provider merge：head/base precondition + idempotency/readback。

Isolation 是 Target-specific policy，不是所有 Action 的统一 Lease。

---

## 11. Result、Observation 与 Evidence

### Observation

Executor/Tool/Provider 实际观察到的事件或状态。

### Result

对本次 Execution 的结构化汇总。

### Evidence

可以被 Review 引用、具有 provenance / integrity / availability 的证明材料。

稳定关系：

`Observation → Result references → Evidence → Review`

Result 中的 summary 不能代替 Evidence。

---

## 12. 示例：修改源码

**Work**

修复远程连接画面停滞的已确认根因，并证明正常连接无回归。

**Action 1**

对 source target 修改确认的网络状态处理逻辑。

**Action 2**

在 test/build target 执行回归测试。

**Action 3**

在 device/runtime target 执行目标设备验证。

三个 Action 可以由不同 Executor 完成，但仍属于同一 Work / Goal。

---

## 13. 示例：只读诊断

**Work**

建立画面停滞的复现和证据链。

可能 Action：

- 读取 runtime logs；
- 抓取协议状态；
- 读取 thread state；
- 查询 device telemetry。

这些 Action 大部分没有 mutation，不需要 Writer/Lease，但仍受数据访问与敏感信息 policy 控制。

---

## 14. 示例：设备固件升级

**Work**

在测试设备上验证新 firmware 修复。

**Action Boundary** 需要额外：

- device identity；
- current firmware；
- artifact integrity；
- destructive operation permission；
- exclusive device slot；
- rollback/recovery；
- post-flash readback。

这证明不同 Target 需要扩展字段，而不能把所有执行强塞进 Git branch 风格 Contract。

---

## 15. Slice 0 最小模型

Slice 0 只需要：

- Work identity；
- Action Boundary；
- Executor assignment（简单模式即可）；
- Execution result；
- Evidence；
- Review / REWORK。

不需要：

- 全局 Ready Queue；
- Worker Pool；
- Claim；
- universal Lease；
- distributed Scheduler。

---

## 16. Architecture Gate

Work / Action / Execution 模型当前结论：**PASS CANDIDATE**。

Round 2 必须继续验证：

- Owner Direct read-only design work；
- Coding Agent source mutation；
- CI-only execution；
- Device destructive action；
- partial composite action；
- duplicate provider response；
- REWORK after Design Baseline changed；
- two isolated source mutations in parallel。

具体 Schema、serialization、RPC、queue、workflow 和 persistence 后置到技术选型。
