# Responsibility / Resource Attribution — Implementation Contract V1

> WBS V2：P0A-04
> Issue：#93
> Technology Proof：TP-24
> 状态：IMPLEMENTED AS RUNTIME CONTRACT / LOCAL VALIDATION PASS / OWNER REVIEW PENDING
>
> 本文档是 **implementation projection**，不是新的 Product / Human authority。每条语义都必须指向已接受的
> authority；若本文档与 authority 冲突，以 authority 为准。

## 1. Purpose

把已接受的不变量

```text
关系说明“它和我有什么联系”；责任说明“谁必须为它负责”。两者是不同事实类型，前者不能自动推出后者。
```

落成 **runtime deterministic semantics**，而不是 Prompt 纪律：什么资源存在、它和 HyAgent 有什么联系、
谁在哪个维度上为它负责，都必须由 durable facts 与 deterministic validator 决定。

## 2. Authority mapping

| 本契约语义 | 已接受 authority |
|---|---|
| 关联 ≠ 归属/责任；依据不足保持未知 | `TPR-CORE-008`（Product Requirements V4） |
| 外部模型运行时/工具/用户自有服务与 HyAgent 自身资源预算分离 | `TPR-FORM-005` |
| 仅因调用接口不得推导外部模型运行时属于 HyAgent | `TPR-MODEL-005` |
| Relationship Fact 与 Responsibility Fact 分离；`relationship != responsibility`；未知责任保持 UNKNOWN | Detailed Design V2 §5.1 / §5.2 / §5.3 |
| Managed Resource 五分类与 Resource Attribution 六问 | Detailed Design V2 §13 |
| Provider Runtime Binding 不自动转移生命周期责任 | Detailed Design V2 §14 |
| calls/uses/depends_on/runs_on/serves/owned_by/lifecycle_responsible_by/resource_responsible_by 分开；一个关系不能推出另一个 | Internal Architecture V3 §6.1（及 §L36 / §L427 / §L431 / §L718） |
| RB-I1..RB-I5、责任边界卡、稳定判定规则、Case A–D metamorphic tests | `.agents/requirements/analysis/responsibility-boundary-system-invariant-v1.md`、`responsibility-boundary-confusion-prevention-v1.md`（来源 `HRE-20260928-016` / `HRE-20260928-017`） |
| Responsibility Write Validator、Projection Guard、managed resource / resource owner、lifecycle/packaging/failure/data/authority boundary、cross-artifact consistency、metamorphic tests | `docs/implementation/implementation-wbs-v2.md` P0A-04（#93 / TP-24） |
| Human 结论必须来自既有 Human evidence 工件 | 根 `AGENTS.md` Requirement capture order；`HRE-20260928-027` |

## 3. Responsibility vs Relation（第一原则）

**Relation Fact** 只表达联系：`USES` / `CALLS` / `DEPENDS_ON` / `CONNECTS_TO` / `EXECUTES` / `HOSTS` /
`OBSERVES` / `READS` / `WRITES`。

**Responsibility Fact** 是独立的一等事实：subject / resource / dimension / party / state / authority /
provenance / revision。

机械保证（不是提醒）：

1. 责任投影**只**允许来自 Responsibility Fact；
2. `WriteResponsibilityClaim` 明确拒绝把 relation 事实（按 fact id 或 relation identity）当作 evidence；
3. `RecordRelation` 不产生任何责任，也不改变任何维度状态；
4. 写入 relation 后，受影响资源的归属/生命周期/资源/打包等维度仍然可以是 UNKNOWN。

## 4. Managed Resource

Resource 是**稳定 identity**，携带描述性、可观测属性（kind、display name、locator、external）。

- identity 不得是 locator：`ValidateResourceIdentity` 拒绝 URL、`host:port`、文件系统路径、`localhost` /
  `127.0.0.1`。同一个 `localhost` 上可以同时存在 HyAgent-owned 子进程、用户自启的 model runtime、外部数据库、
  系统服务与第三方工具，必须可区分。
- lifecycle / runtime / packaging boundary 与 management classification **不是** Resource 的可写字段：它们由
  责任事实派生（RB-I4），因此写资源或写关系都不可能顺带写入责任。
- classification 取值来自 Detailed Design V2 §13 的五分类，且 LIFECYCLE 非 KNOWN 时恒为 `UNCLASSIFIED`
  —— 部署位置不参与判定。

## 5. Responsibility dimensions

`LIFECYCLE`（start/stop/restart/upgrade/teardown）· `RESOURCE`（CPU/memory/disk/port/process lifetime）·
`PACKAGING`（bundle/install/version/update/dependency distribution）· `FAILURE`（detect/retry/recover/
surface/escalate）· `DATA`（create/retain/mutate/delete/backup/access boundary）· `AUTHORITY`（mutate/
start-stop/reconfigure/accept/approve/revoke）。

六维严格正交（RB-I3）：任何一条 claim 只影响一个维度；`GuaranteedKnown` 不扩散，一个维度的 KNOWN 不会因为
"同一资源"而成为另一个维度的 KNOWN。

## 6. KNOWN / UNKNOWN / CONFLICT

- **KNOWN**：存在 current、provenance 合法、维度覆盖且通过了写验证器的 Responsibility Fact，并且其证据在读取时
  仍然 current（Human 依据还需 digest 未变）。
- **UNKNOWN** 是合法状态，不是错误：`UNKNOWN != error`，但 `UNKNOWN != model may guess`。没有任何已接受依据时，
  回答必须是 UNKNOWN 并说明原因（"UNKNOWN because no accepted responsibility evidence exists for this dimension"）。
- **CONFLICT**：同一 `resource + dimension` 上存在两份不可兼容的 current 声明（不同 party），或某声明的 party 与
  已接受 authority 相矛盾。CONFLICT 必须 durable、queryable、fail closed，不允许 last-write-wins /
  first-write-wins / 模型任选一方 / 静默覆盖；解除必须依靠新的 accepted authority 或显式 supersession。
- **CONFLICT 身份是 `(resource, dimension)`**：current conflict projection 的 subject key 为
  `conflictSubject(resourceID, dimension)`（`resourceID + "::" + dimension`），`ConflictID` 使用同一编码，因此
  一个维度不可能覆盖另一个维度的 current conflict。同一资源可以**同时**存在多个维度的 conflict（例如
  `LIFECYCLE = CONFLICT` 与 `PACKAGING = CONFLICT`），互不影响；读路径为
  `CurrentConflict(resourceID, dimension)` 与 `CurrentConflicts(resourceID)`（按维度返回）。刻意**不提供**
  "某资源的唯一 conflict"这一权威 API：它不存在，且会误导调用者（#124 P1 rework）。

## 7. Write validation

`WriteResponsibilityClaim` 在一次 Factstore 事务内验证：

1. resource 存在且为 current（外来 resource id → fail closed）；
2. dimension 合法；
3. party identity 合法；
4. 证据存在、current、provenance 合法、且**不是** relation；Human 依据必须仍是注册时的工件（digest 复核）；
5. 证据 kind 允许覆盖该维度（见 §8）；
6. 与已接受 authority constraint 的关系（见 §10）；
7. 与 current claims 的兼容性（同 party → 确定性 supersede；不同 party → CONFLICT）。

**无效** claim（无依据、外来资源、relation 充当依据、维度未覆盖、party/dimension 非法、依据已撤回）→ 硬拒绝、
零写入、返回 error：本包 `Errors are all fail-closed with respect to durable state` 的声明对**所有**公开 mutation
API 成立。

**争议** claim（与已接受 authority 矛盾，或与另一份 current claim 不兼容）→ 作为 contested 事实**durable
记录**（`Conflicting=true` + conflict projection），调用返回成功但 `claim.Accepted() == false`，attribution 报
CONFLICT 且任何投影都被拒绝。理由：丢弃会掩盖矛盾，接受会违反 authority；唯一同时满足"CONFLICT 必须 durable"与
"error ⇒ 无状态变更"的做法是把它记录为未被接受的争议事实。

## 8. Evidence kind 与可覆盖维度

Responsibility Evidence 的 kind 采用已接受依据来源（RB-I2）：

| kind | 可覆盖维度 |
|---|---|
| `PRODUCT_AUTHORITY` | 全部六维 |
| `ARCHITECTURE_AUTHORITY` | 全部六维 |
| `HUMAN_DECISION` | 全部六维（需注册的 Human evidence id，且源文件存在并记录 digest） |
| `MANAGED_RESOURCE_CONTRACT` | 仅 contract 明确声明且限于 `LIFECYCLE` / `RESOURCE` / `FAILURE` |
| `VERIFIED_RUNTIME_OBSERVATION` | 仅 `LIFECYCLE` / `RESOURCE` / `FAILURE`，且 observation 必须是 `MANAGED_LAUNCH` |

明确不可作为责任依据（packet §16）：`HOSTNAME` / `PID` / `PORT` / `SOCKET` / `API_AVAILABILITY` —— 它们最多是
Resource / Relation evidence。`capable of calling a stop API` 不等于 `有权 stop`。

## 9. Prohibited inference（编码为拒绝，不是提醒）

```text
localhost / 127.0.0.1        -/->  HyAgent owns resource
A calls B                    -/->  A owns B
A depends_on B               -/->  A manages B's lifecycle
API reachable                -/->  authority over it
PID / child process 观察      -/->  完整 ownership（只有明确 launch/managed contract 才产生受契约覆盖的维度）
integration / supported      -/->  installation / packaging / lifecycle 责任
configured path              -/->  packaging responsibility
使用某数据                    -/->  data ownership
Agent/LLM 认为                -/->  KNOWN（proposal != responsibility fact）
```

## 10. Cross-artifact consistency

已接受 Product / Architecture authority 可以登记 `AuthorityConstraint`（resource + dimension + forbidden party
+ basis + source evidence），把"文档说 X，runtime 说 Y"的冲突变成可执行判定：

- constraint 只能由 `PRODUCT_AUTHORITY` / `ARCHITECTURE_AUTHORITY` / `HUMAN_DECISION` 依据建立；
- 违反 constraint 的 claim 被记录为 contested，attribution 报 CONFLICT，投影被拒绝；
- 典型：对"外部 localhost model runtime"登记 `TPR-MODEL-005` constraint 后，任何 `HyAgent` 的 LIFECYCLE /
  PACKAGING / RESOURCE 声明都不可能成为 KNOWN，也不可能进入 installer / process tree / resource budget 投影。

## 11. Projection Guard

上层投影（Installer / Resource Budget / Process Tree / Failure Attribution / Security Boundary）必须经过
`GuardProjection`：

| 投影 | 要求的责任 |
|---|---|
| `INSTALLER` | `PACKAGING = HYAGENT` |
| `RESOURCE_BUDGET` | `RESOURCE = HYAGENT` |
| `PROCESS_TREE` | `LIFECYCLE = HYAGENT` |
| `FAILURE_ATTRIBUTION` | `FAILURE` KNOWN（任意 party） |
| `SECURITY_BOUNDARY` | `DATA` KNOWN（任意 party） |

`UNKNOWN` 显示 `UNKNOWN`，`CONFLICT` 显示 `CONFLICT`；不允许"选择最可能的那个"。已 KNOWN 但 party 不是投影所
假设的 party 同样拒绝，并回报真实 party。

## 12. Query / Explain

- `QueryResource(resourceID)`：identity + relations + 每个维度的 KNOWN/UNKNOWN/CONFLICT + party + evidence +
  basis + derived classification；六个维度真实并存（可同时出现多个 CONFLICT、多个 KNOWN 与 UNKNOWN），
  conflict 不作为全资源单字段强行映射。
- `WhoIsResponsible(resourceID, dimension)`：state、party、claim、evidence、currentness。
- `ExplainResponsibility(resourceID, dimension)`：`Resource → Responsibility Fact → Evidence/Authority →
  provenance`，含 relation 说明（"a relationship never implies responsibility"）、active constraints、
  unresolved conflicts；UNKNOWN 时明确说明"UNKNOWN because no accepted responsibility evidence exists"，
  依据撤回时说明是哪条 evidence 不再有效。

## 13. Invalidation / supersession

- 同 party 再次声明 → 旧 claim 标记 `Superseded`（历史保留，current projection 移动），新 claim 必须自带依据，
  **不继承**旧 authority。
- 证据被撤回（`SupersedeResponsibilityEvidence`）→ 引用它的 claim 不再产生 KNOWN：attribution 在读取时重新
  校验依据，立即变为 UNKNOWN 并说明原因。
- authority constraint 与 claim 矛盾 → CONFLICT，直到有新的 accepted authority / 显式 supersession。
- conflict 的解除：`SupersedeResponsibilityClaim` 后用同一事务重新推导，冲突投影标记 `Resolved`，存活 claim 的
  争议标记被清除，投影才能离开 CONFLICT。
- **解除是按维度的**：只解决 `LIFECYCLE` 时 `PACKAGING` 仍为 CONFLICT，其它维度（KNOWN / UNKNOWN）也不改变；
  反之亦然。每个维度的 conflict history（含 `Resolved` 与 resolution basis）独立保留，两个维度不共用任何
  current conflict slot。

## 14. Atomicity

一个逻辑 responsibility mutation = 一个 Factstore 事务（复用 #87 `Store.WithTx`）：

- claim + conflict projection + attribution projection 一起提交或全部回滚；
- 每个 `(resource, dimension)` 的 conflict mutation 是一个事务；某维度事务失败不改变其它维度的 current state，
  也不留下半投影的 attribution（#124 P1 rework）；
- evidence 注册、constraint 注册、resource 注册、relation 记录各自单事务；
- 返回给调用者的值在事务内读回；
- 测试用确定性 stage 故障注入（`responsibility.claim` / `conflict.project` / `attribution.project` /
  `evidence.register` / `evidence.supersede` / `constraint.register` / `resource.register` / `relation.record` /
  `claim.supersede`）证明回滚，而不是"SQLite 大概会失败"。

## 15. Factstore / 集成边界

- 复用 #87 Factstore V11：generic facts、relations、current projection、provenance、`WithTx`；`SchemaVersion`
  仍为 11，无 migration，不新建第二套数据库。
- Goal Guard：**governs whether a responsibility mutation may happen**；本包不把 responsibility 语义塞进 Goal Guard，
  也不吞并它。
- Requirement Realization：**proves the requirement was implemented / validated / accepted**；本包只拥有 responsibility
  语义。relationship 由 durable relations 表达，`related != belongs`。

## 16. Explicit non-goals

不做：generalized IAM / RBAC / identity 框架 · OS process manager / container manager / service manager /
package manager · local model installer / Ollama 管理 · Provider Router / MCP / Desktop / Agent Loop ·
generalized CMDB / infrastructure ownership platform · 自动 LLM 冲突裁决 · broad Factstore redesign。

## 17. TP-24 acceptance

```text
Proof A Relation != Responsibility  HyAgent calls/connects/observes 外部 localhost model runtime
                                    → LIFECYCLE / PACKAGING / RESOURCE = UNKNOWN；relation 仅作为 relation 可查
                                    TestTP24ProofA_RelationIsNotResponsibility
Proof B Managed child resource      明确 Managed Resource Contract 的 HyAgent helper
                                    → LIFECYCLE / RESOURCE / FAILURE = KNOWN(HYAGENT)，Explain 回到 contract；
                                      DATA / AUTHORITY / PACKAGING 仍 UNKNOWN
                                    TestTP24ProofB_ManagedChildResource
Proof C Conflict                    同一 resource+dimension 两份 current authority 声明冲突
                                    → CONFLICT（durable/queryable/投影阻断），仅 accepted supersession 可解除
                                    TestTP24ProofC_ConflictAndAcceptedResolution
Proof D Restart                     A/B/C 全部 close/reopen 后一致（UNKNOWN 仍 UNKNOWN、CONFLICT 仍 CONFLICT、
                                      KNOWN 仍 KNOWN）
                                    TestTP24ProofA/B/C 内含 reopen 断言 + TestTP24ProofD_RestartKeepsAttributionQueryable
```

## 18. Deferred capabilities

`#88–#91/#102` 继续 BLOCKED；managed resource registry 的运行时治理（P0A-08 / #91）、Provider runtime binding
（P0A-06 / #89）、团队模式下的责任来源（Architecture V3 §L513）等仍属后续条目。本契约只实现 deterministic
persistence、validator、projection guard 与 query。
