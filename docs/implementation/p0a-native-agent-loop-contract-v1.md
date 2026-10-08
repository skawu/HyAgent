# Native Agent Loop + Goal Guard Integration — Implementation Contract V1

> WBS V2：P0A-05
> Issue：#88
> Technology Proof：TP-11（Native Agent Loop）、TP-12（Durability）
> 状态：IMPLEMENTED AS RUNTIME CONTRACT / LOCAL VALIDATION PASS / OWNER REVIEW PENDING
>
> 本文档是 **implementation projection**，不是新的 Product / Human authority。每条语义都必须指向已接受的
> authority；若本文档与 authority 冲突，以 authority 为准。

## 1. Purpose

把「HyAgent 对目标持续负责、但提案不等于授权」落成 **runtime deterministic semantics**：

```text
model proposal → admission → ALLOW / BLOCK / DEFER / REQUIRE_REPLAN / HUMAN_AUTHORITY_REQUIRED
              → execution only when authorized → Result → Produced Evidence（≠ Acceptance）
```

Agent Loop 是 **consumer**：它调用已接受的 Goal Guard（#100）、Requirement Realization（#101/#123）、
Responsibility（#93）与 Factstore V11（#87），不复制其中任何治理逻辑，也不替代它们。

## 2. Authority mapping

| 本契约语义 | 已接受 authority |
|---|---|
| Human 不是"继续"按钮；内部事件不打断 Human | `TPR-GOAL-002`、`TPR-GOAL-003` |
| Goal 跨会话/Agent/模型持续，责任连续 | `TPR-GOAL-004` |
| 可执行目标合同（期望结果/范围/必需证据/验收/停止条件/阻塞边界/Human 升级条件） | `TPR-GOAL-006` |
| 新动作必须经目标与范围准入；有用发现进入后续工作池 | `TPR-GOAL-007` |
| 阻塞时收缩工作并支持自动重新规划；仅缺 Human 决策权时才打断 Human | `TPR-GOAL-008` |
| 执行者不得自行改变目标/范围/架构/验收 | `TPR-AGENT-004`、`TPR-AGENT-005` |
| Result ≠ Evidence ≠ Acceptance；验收由交付体系负责 | `TPR-ACC-001`、Detailed Design V2 §4、#101 契约 |
| 外部模型运行时不自动成为 HyAgent 自身运行责任 | `TPR-MODEL-005` |
| Admission Decision 十项判断与四种逻辑结果；blocker 不全局停机；四维 drift；Drift Guard 8 步；Deferred Work | Detailed Design V2 §6 / §7 / §8 / §9 / §10 |
| 端到端 Goal 持续交付链路、偏航恢复链路、新发现分流 | Internal Architecture V3 §28.1 / §28.2 / §28.3 |
| 连续执行不得偏航或隐藏当前状态；产品规则必须由系统强制而非 Agent 自觉 | `HRE-20260928-018` ~ `HRE-20260928-021` |
| 校验命令结果真实性（`TOOL_NOT_FOUND` / `COMMAND_FAILED` / `ASSERTION_FAILED` / `PASS`，空输出不等于 PASS） | 根 `AGENTS.md`「Validation command result truthfulness」（#104/#105） |
| managed resource / external localhost runtime 责任边界 | #93 契约（`p0a-responsibility-resource-attribution-contract-v1.md`） |

## 3. Goal / Work / Execution / Session / Provider Turn / Tool Invocation / Result / Evidence 分离

身份彼此独立，且**不依赖** UI 页面、聊天 Session、Agent 实例、进程 ID 或数据库实现（Detailed Design V2 §2）：

| 身份 | 含义 | 关键性质 |
|---|---|---|
| **Goal** | Goal Guard 拥有的长期 durable 目标 | revision 递增；loop 只消费，不修改 |
| **Work** | 当前 Goal + Allowed Work Set 允许的一段工作 | 有自己 identity；可被 BLOCK/DEFER/CANCEL |
| **Execution** | 某次实际 attempt | **retry = 新 Execution identity**，同 Work；attempt / previous / retry reason |
| **Session** | provider 会话 | 可丢失；**丢失 ≠ Goal/Work/Execution 历史丢失** |
| **Provider Turn** | 一次模型回合记录 | 记录 turn number / purpose / proposal 数 / context 来源 |
| **Tool Invocation** | 一次被准入的 tool 调用 | 绑定 goal/revision/work/execution/action/tool/capability/mutation class/target/admission decision/evidence |
| **Result** | 执行动作的原始结果 | 含 resolved executable / exit status / stdout-stderr digest / start-end / transport |
| **Produced Evidence** | 满足某 Evidence Requirement 的产物 | 链接到 Result；不是 Acceptance |
| **Acceptance** | 只有 #101 verified authority path 能产生 | loop **没有**该能力 |

## 4. Agent execution lifecycle

```text
CREATED → ADMISSION_PENDING → AUTHORIZED → (WAITING_PROVIDER ⇄ RUNNING ⇄ WAITING_TOOL) 
        → SUCCEEDED | FAILED | RETRY_PENDING | FROZEN_REPLAN_REQUIRED | RECOVERY_REQUIRED
任何状态 + cancel → CANCEL_REQUESTED → CANCELLED
```

- 状态转移 **deterministic**：转移表 `allowedTransitions` 显式列出合法边，未列出的边 fail closed
  （`ErrIllegalTransition`，负向 20）。
- 状态 **durable**：每次转移一个 Factstore 事务；恢复后可读（TP-12 A/B/C/D）。
- `ADMISSION_PENDING` / `AUTHORIZED` 是真实相位：崩溃后可以区分"已准入但从未执行"与"从未准入"（TP-12 B）。
- 运行结束时若仍有 mutation 处于 `STARTED`：标记 `UNCERTAIN` 且执行进入 `RECOVERY_REQUIRED`，绝不写成普通失败。

## 5. Provider turn boundary

Loop 拥有：turn lifecycle、request/response boundary、cancellation、retry classification、context refresh trigger。
Provider 通过最小接口注入（本轮为 deterministic fixture provider）。

**不实现**（属 #89）：provider selection、model routing、fallback router、API key management、model catalog。

## 6. Tool proposal / admission / execution

```text
Provider response → 0..n proposals → 每个 action 先 Admission → ALLOW 才执行
                  → 执行记录（invocation STARTED，与 execution 同事务）→ Result + Evidence（同事务）
                  → context refresh → 下一 provider turn
```

- 禁止 "model proposed tool call → tool executes → afterwards record evidence"：`handleProposal` 是唯一执行路径，
  未准入的 proposal 只产生 durable refusal（`DENIED`），tool **绝不执行**。
- **capability 显式声明**：`READ_ONLY` 或 `MUTATION`；`MUTATION` 必须声明 `MutationKind`（普通工作区动作）或
  `GovernedMutationClass`（Goal Guard governed mutation）。空声明、错声明一律注册失败
  （不得按 tool 名字猜 read-only）。
- **governed mutation 与普通 mutation 区分**：普通工作区 mutation 需要 `ALLOW` 决定；只有 governed mutation
  （例如写入 Goal 证据）才需要 opaque `Grant`。
- 每次执行前重新读取 current goal revision，决定必须描述 current facts；revision 已变化 → 拒绝（负向 2）。

### Tool invocation 绑定（packet §6）

`GoalID` · `GoalRevision` · `WorkID` · `ExecutionID` · `ActionID` · `ToolID` · `Capability` · `MutationKind` /
`GovernedMutationClass` · `TargetResourceID` · `AdmissionOutcome` + `AdmissionDecisionFactID` ·
responsibility gate 结果 · `Identity` / `ActionIdentity`（work 级）。

## 7. Allowed Work Set / blocker

- 每一轮执行前、每一次 retry 前都 fresh-read：current Goal revision、GuardState、Allowed Work Set、Blocking Boundary
  （**不缓存一次用到底**，packet §8）。
- blocker affected work → `BLOCK`（durable admission 决定 + invocation `DENIED`），Work → `BLOCKED`；
  unrelated allowed work **不受影响**（不全局停机）。
- blocker 存在时仍继续执行 affected work：由 Goal Guard 的 blocker gate 拒绝（负向 4）。

## 8. Drift / freeze / replan / resume

- Loop 消费 #100 已实现的四维 drift（scope / evidence / outcome / blocker）。drift detected →
  当前 action **不执行** → DriftAssessment durable → Guard `FROZEN_REPLAN_REQUIRED` → 执行停止扩张 →
  进入显式 replan 路径（Work → `REPLAN_REQUIRED`，execution → `FROZEN_REPLAN_REQUIRED`，retry class =
  `REPLAN_REQUIRED`，**不是 retry**）。
- frozen 状态下的 **read-only** 诊断在 allowed work set 内仍可执行（Drift Guard step 2）。
- replan：implementation-only 的确定性 replan（不改变 scope）不需要 Human；scope/boundary 变化按 #100 current
  authority 升级。Loop 调用 `ProposeReplan` / `AcceptReplan`，**不实现新 Planner**。
- accepted replan → Goal revision+1 → `ACTIVE` → 新 admission → 继续执行（TP-11 C）。

## 9. Retry

```text
same Work identity, new Execution identity, new Admission
```

- 记录 attempt / previous execution / retry reason / retry class / 新 admission / 新 Result/Evidence。
- 分类（`ClassifyRetry`）：

| class | 例子 |
|---|---|
| `RETRYABLE` | transient transport/provider 失败、timeout、临时进程失败、bounded budget 耗尽 |
| `NON_RETRYABLE` | admission denied（BLOCK/DEFER/HUMAN）、stale Goal revision、责任 UNKNOWN/CONFLICT、authority 缺失、无效 evidence requirement、tool/命令失败 |
| `REPLAN_REQUIRED` | scope/evidence/outcome/blocker drift（走 Goal Guard replan path） |

- **不复用旧 Grant**：loop 的 API 不接受外部 grant；每次执行都重新 admission，且决定必须描述 current revision。
- **不确定性围栏**：某 logical action（`ActionIdentity`）在更早 attempt 中仍为 `UNCERTAIN`/`STARTED` 时，
  新 attempt 拒绝执行同一 action，直到显式 `ResolveUncertainInvocation`（负向 18、TP-12 C2）。

## 10. Cancel

- durable 状态：`CANCEL_REQUESTED` → `CANCELLED`。
- cancel 后 **不再启动新的 mutating tool**（provider turn 中与 side effect 前各有一次检查）。
- **cancel 不得把正在执行的外部副作用伪装成"安全取消"**（#88 B3）：若 execution 仍有 `STARTED` 的 mutation，
  直接 `CancelExecution` 不会写入终态 `CANCELLED`，而是把该 invocation 归为 `UNCERTAIN` 并将 execution 置为
  `RECOVERY_REQUIRED`（返回错误说明无法完成取消）；只有没有任何在途 mutation 时取消才到达 `CANCELLED`。
  取消期间工具返回的真实 Result/Evidence 仍必须提交（执行保留其取消相位，由 finalizer 决定含义）。
  历史遗留的"终态 CANCELLED + 在途 mutation"不会被恢复流程改写：恢复只报告该条件并保持围栏关闭。
- provider turn 通过 `context` 取消；tool 取消能力由 tool 自身决定。
- 已提交 side effect **不能伪装成未发生**：已完成 invocation/Result 保留；仍在 `STARTED` 的 mutation 归为
  `UNCERTAIN` + `RECOVERY_REQUIRED`。
- cancel **不删除** execution history（负向 8）。

## 11. Context refresh

每个 provider turn 的上下文从 durable facts 重建（packet §25）：current Goal + revision、GuardState、
Allowed Work Set（allowed/forbidden/blocked + derivation basis）、blocker、Work、current Execution、
最近 Results / Produced Evidence、responsibility 约束、requirement 状态（若绑定）。Session 历史是辅助输入，
不是唯一 truth。

## 12. Crash / restart

| 场景 | 语义 |
|---|---|
| **A provider session lost** | session 标记 `LOST`；Goal / Work / Execution history / Allowed Work Set 全部保留；`ResumeProviderSession` 建立新 session |
| **B AUTHORIZED 但 tool 未开始** | 重启后 execution 仍为 `AUTHORIZED`，无 invocation/Result；`RecoverWork` → `RECOVERY_REQUIRED`；**绝不假装已执行** |
| **C tool 已执行、下一 provider turn 前崩溃** | Result/Evidence 已存在 → 不重复执行；execution → `RECOVERY_REQUIRED`，新 attempt 继续 |
| **C' mutation 在执行中崩溃** | invocation → `UNCERTAIN`、execution → `RECOVERY_REQUIRED`，**不盲目重试**。**正面解除路径未实现**：见 §22 R3 的 `POSITIVE_RECOVERY_NOT_AVAILABLE` / `UNSUPPORTED_AUTHORITY_PATH`；当前证据只证明"fail-closed 不重复"，**不构成**已授权的恢复/重试证明 |
| **D frozen 状态重启** | 仍为 `FROZEN_REPLAN_REQUIRED`，不会恢复 `ACTIVE` |
| **E 历史 CANCELLED 携带在途 mutation** | recovery **在任何写入之前拒绝**（`ErrLegacyCancelledInFlight`），不重写终态、不做非法转移；围栏因 `STARTED` 仍关闭（R2-P1-4）|

## 13. Exactly-once / at-least-once 边界

- **内部**逻辑转移：一个转移 = 一个 Factstore 事务（原子）。
- **外部** tool side effect：数据库事务之外，默认**无法**保证 exactly-once。因此记录 invocation identity、
  started/completed 状态、Result/Evidence、可用时的 idempotency 信息与 recovery 状态；无法证明时 fail closed。
- 相同 proposal 在同一 execution 内按 identity 去重，不重复执行（负向 19）。

## 14. Result / Evidence / Acceptance 边界

- Loop **可以**写 Result、写 Produced Evidence、请求 Validation（`ValidationRunner` 只有一个窄接口，
  **没有** acceptance 方法）。
- Loop **不能**把 tool success 或 `go test PASS` 变成 Acceptance；`ExplainExecution` 明确报告
  `AcceptanceClaimed = false`，requirement 状态由 #101 查询（负向 9/10/24）。
- 必需证据缺失时 Work 不得 SUCCEEDED（负向 11/12）：成功判定读取 Goal Guard 的 current evidence 事实，
  不读取模型自述。
- **Work 完成依据是 durable、可审计的**（#88 B4），provider 自述永远不是依据：

  | basis | 条件 |
  |---|---|
  | `EVIDENCE_BACKED` | Work 声明的每条必需证据都是 Goal Guard 的 current evidence |
  | `ACTION_BACKED` | Work 未声明必需证据，但本次 execution 有至少一个已提交的 `PASS` Result |
  | `AUTHORIZED_NO_OP` | **未实现（R3 修正）**：需要一条"本 Work 声明的义务已满足"的**已接受 Work-satisfaction authority**；本仓库不存在，因此声明 `NoOpCompletion` 的 Work 一律 fail closed（`ErrNoCompletionBasis` + `UNSUPPORTED_AUTHORITY_PATH`）。Requirement Realization 的 ACCEPTED 是 requirement truth，**不是** Work 完成授权 |

  三者之外一律 `FAILED`（`ErrNoCompletionBasis`），原因必须点名缺什么；basis / authority / facts 随 Work 一起
  durable 记录。

## 15. Evidence persistence

每次实际命令/tool 调用记录：Execution ID、Tool Invocation ID、action、resolved executable、transport、
exit status、stdout/stderr digest 与有界摘录、start/end、result state、provenance、Goal revision、Work ID、
Transport。result state 复用已接受的判定规则（#104/#105）：`PASS` 需要 tool **解析成功 + 进程已启动 + exit 被接受 +
语义断言成立**。判定只使用 tool 明确声明的证明事实（`Resolution` / `Started`），不接受"exit=0 且断言为真"的
无证明自述：缺少 resolution 或 start 证明一律 `COMMAND_FAILED`。空输出**不等于**未执行——真实执行且断言成立时
空输出可以是 PASS，而断言不成立是 `ASSERTION_FAILED`，二进制无法解析是 `TOOL_NOT_FOUND`。
`Result` 持久记录 `Resolution` / `ProcessStarted` / `AssertionSatisfied` / `ExitStatus` / resolved executable /
transport，因此判定链本身可审计。`CommandTool` 通过 `ProcessRunner`（默认 `OSProcessRunner`，真实
`exec.LookPath` + `os/exec`）执行；缺少执行通道或缺少探针 transport 时 **fail closed**，绝不虚构成功。

## 16. Responsibility / resource boundary

资源相关 mutation（start/stop/restart/reconfigure/install/update/delete data）执行前必须查询 #93 对应维度：

- `UNKNOWN` → 拒绝（"localhost/调用关系不是 ownership 证据"）；
- `CONFLICT` → 拒绝；
- `KNOWN` 但 party 不是所需 party → 拒绝；
- 声明覆盖的维度全部 KNOWN 且 party 正确 → 允许。

工具声明它需要的维度（`ResponsibilityChecks`）；managed launch contract 只覆盖其声明的维度，
不会扩散到 DATA / AUTHORITY / PACKAGING（负向 13/14/15/16）。Explain 会指出是哪个 resource 与 dimension
拒绝了 mutation。

## 17. Query / Explain

- `CurrentWork(workID)` / `CurrentWorkState(workID)`
- `ExecutionHistory(workID)`：全部 attempt，含失败与被围栏拒绝的 attempt
- `CurrentExecution(executionID)`：状态、相位、Result/Invocation/ProducedEvidence 列表
- `ExplainExecution(executionID)`：链条
  `Goal → Work → Admission → Tool Invocation → Result → Evidence`，并给出 barrier（BLOCK / REQUIRE_REPLAN /
  HUMAN / RESPONSIBILITY_UNKNOWN / RESPONSIBILITY_CONFLICT / SIDE_EFFECT_UNCERTAIN）。
- `RecoverWork(workID)`：恢复报告（无副作用）。

## 18. Atomicity

一个逻辑内部转移 = 一个 Factstore 事务，例如 `Execution RUNNING + ToolInvocation STARTED`、
`Result + Evidence 链接 + Execution 状态`。任一阶段故障 → 整体回滚、无半状态（测试用确定性 stage 注入证明）。
外部副作用不在事务内，按 §13 建模不确定性。

## 19. Factstore / 集成边界

- 复用 #87 Factstore V11（facts / relations / current projection / provenance / `WithTx`）；
  `SchemaVersion` 仍为 11，无 migration，无第二数据库。
- Goal Guard：**直接复用**（admission / drift / replan / allowed work set / blocker / governed grant），
  禁止复制。Agent Loop 是消费者。
- Requirement Realization：只能写 Result / Produced Evidence / 请求 Validation，不能写 Acceptance。
- Responsibility：所有 "can I manage this resource?" 都查询 #93，禁止复制 ownership 判断。

## 20. Stop Condition

Loop 的终止条件（缺一不可）：

1. Goal Contract 声明的 Stop Conditions 被确定性命中；
2. bounded provider turns（实现默认 `DefaultMaxTurns = 8`）；
3. bounded tool invocations（实现默认 `DefaultMaxToolInvocations = 16`）；
4. cancellation；
5. blocker / freeze / replan stop；
6. 必需的 Result/Evidence 缺失 → fail closed（不伪造成功）。

预算数值是 **implementation default**，没有 accepted authority 固定产品永久值，因此保持可配置。

## 21. TP-11 / TP-12 proof

```text
TP-11 A authorized tool loop     ALLOW → tool executes once → Result/Evidence durable → 下一 turn 看到证据 → Work SUCCEEDED
TP-11 B blocked action           Allowed Work Set 外 → tool 不执行 → decision durable → Work BLOCKED + barrier 可解释
TP-11 C drift                    undeclared work → 不执行 → FROZEN → 显式 replan（revision+1, ACTIVE）→ 后续执行成功
TP-11 D responsibility           external localhost runtime：可调用（relation），lifecycle mutation 因 UNKNOWN 拒绝，
                                 不产生 ownership；managed child 仅在被覆盖维度内允许（D2）
TP-11 E restart                  运行时重启：Goal/Work/Execution/Result/证据无损，已提交 mutation 不重复执行
TP-12 A session loss             会话丢失不丢 Goal/Work/Execution/Allowed Work Set；可重建 session
TP-12 B AUTHORIZED→crash         重启后不得假装已执行；→ RECOVERY_REQUIRED
TP-12 C Result→crash             已提交 Result 保留、不重复执行；可新 attempt 继续
TP-12 C' in-flight mutation       → UNCERTAIN；不盲目重试；**fail-closed 非重放证明**（正向解除当前不可用）
TP-12 D frozen restart            FROZEN_REPLAN_REQUIRED 保持，不恢复 ACTIVE
```

## 22. R2 语义补充（#88 R2 Owner 裁定）

**四类事实必须分开**（任一"文件存在"都不构成授权）：

| 事实 | 含义 |
|---|---|
| `ArtifactExists` | 文件存在 / 摘要匹配 → **仅 provenance**，不是授权 |
| `DecisionAuthorized` | 由**已识别 authority gate** 作出、并绑定到本 Goal/revision/Work/Execution/Invocation/ActionIdentity 与决定结果 |
| `EffectObserved` | 一个**实际执行**过的观测结果，能区分副作用状态（NOT_APPLIED / APPLIED） |
| `RetryPermitted` | 独立决定；**绝不**从 exit code、取消状态或 `APPLIED_RECONCILED` 推断 |

- **R2-P0-1**：`ReconcileUncertainInvocation` 逐项校验上述事实。观测必须是 loop 内**真实执行**的只读观测
  Result（`Resolution=RESOLVED` + `ProcessStarted=true`，且 tool 已声明）；决定必须可归属、带 reason、与本动作
  完全绑定；`APPLIED_RECONCILED` 必须写明已对账影响；决定结论必须与观测一致。最后要求 gate 属于
  `RecognisedReconciliationGates()` —— **该列表当前为空**：本仓库不存在"授权重试某一不确定副作用"的已接受
  authority，伪造（IAM/RBAC、token 文件、自造 Human evidence、宽容 fallback）均被禁止。因此解除一律 fail closed：
  不写任何事实、invocation 保持 `UNCERTAIN`、围栏保持关闭，并明确报告缺失的授权路径（残余依赖）。
  `AUTHORIZED_NO_OP` 在 R3 被修正为**未实现路径**（见下）。
- **R2-P0-2**：`APPLIED_RECONCILED` 记录为 `RECONCILED_APPLIED`，**绝不**转成 `NOT_EXECUTED`；同一 ActionIdentity
  永久禁止再次执行（需要新动作则必须是新 admission 的可区分动作）。`NOT_APPLIED` 只有在存在 durable 决定记录时
  才可重试；裸 `NOT_APPLIED`（历史/手写状态）按围栏关闭处理。
- **R2-P0-3**：命令 Result 与副作用确定性分离。`Result` 与 invocation 都记录 `SideEffect`
  （`NOT_STARTED` / `UNKNOWN` / `APPLIED`）：未启动 → 无副作用（普通失败，不进围栏）；**已启动的 mutation 即使
  exit≠0**、只要未成功且未证明未触碰状态 → Result 如实为 `COMMAND_FAILED`，副作用为 `UNCERTAIN`，围栏关闭，
  禁止盲目重试（第二轮写入被阻止，重启后同样）。
- **R2-P1-4**：历史"CANCELLED + 在途 mutation"由 recovery **在写入前拒绝**并报告
  （`ErrLegacyCancelledInFlight` + `LegacyConditions`），不改写终态、不弱化终态不变量；围栏因 `STARTED` 已关闭。

### B1–B4（上一轮）语义补充

- **B2 不确定性解除必须可验证**：`ReconcileUncertainInvocation` 取代了仅凭字符串解围栏的旧路径。解除要求
  全部成立：`decision id` / 可归属 `resolved_by` / `reason`；`outcome` 明确区分 `NOT_APPLIED`（确认未发生）与
  `APPLIED_RECONCILED`（已发生并已对账，且必须写明 `applied_effect`）；`AuthorizationRef` 必须在 workspace 内
  **可解析**（仓库工件或 `.agents/requirements/evidence/` 下的 Human evidence）；至少一条 evidence，且每条都要
  经 loop 校验（Human/authority 引用可解析并记录 digest；`TOOL_OBSERVATION` 必须指向本 loop 已声明的 tool；
  `INVOCATION_NOT_STARTED` 必须由 durable Result 的 `ProcessStarted=false` 证明）。任何一条不满足 → 围栏保持
  关闭、invocation 仍为 `UNCERTAIN`、不记录任何决策。决策与状态变更在同一事务提交，重启后同样生效且不可重放。
- **B3 取消与在途 mutation**：见 §10；分类规则由 `classifyInFlightInvocations` 统一实现，finalize / 取消 /
  恢复共用，因此不存在"某条路径把未完成副作用当作已完成或已安全取消"的可能。
- **B4 完成依据**：见 §14；`RequiredEvidence=[]` 且 provider 仅返回 `Final=true`/零提案，**不构成**成功依据。

## 23. R3 语义补充（#88 R3 Owner 源码复审）

- **R3-P0-1 Work 完成真值**。Provider 的 `Final`、调用方声明的 `NoOpCompletion`、一个*相关* requirement 的
  ACCEPTED，都不是本 Work 的完成授权。完成依据只有两种可机械核验的形式：
  | basis | 条件 |
  |---|---|
  | `EVIDENCE_BACKED` | 本 Work 声明的每条必需证据都是 Goal Guard 的 current evidence |
  | `ACTION_BACKED` | 结果**映射到本 Work 声明的义务**：该 Result 为 PASS；其 invocation 为 COMPLETED 且被 Goal Guard 以 ALLOW 准入（记录 decision fact id）；`MutatesWorkspace=true` 的 Work 只接受 mutation capability，且要求 `SideEffect=APPLIED`（read-only 结果永不关闭声明了工作区变更的 Work）；本 Work 声明 `AdvancesEvidence` 时该结果必须产出其中至少一条 |
  `AUTHORIZED_NO_OP` 需要"本 Work 义务已满足"的已接受 authority，本仓库不存在 → 一律 `ErrNoCompletionBasis` +
  `UNSUPPORTED_AUTHORITY_PATH`，Work 记 FAILED，不写任何 completion basis。零证据 Work 既不获授权、也没有
  obligation-mapped 结果时不得因 provider 自述成功。
- **R3-P0-2 副作用证明的信任边界**。命令 Result 与副作用确定性分离；副作用状态区分为
  **trusted**（`Result.SideEffect` + `Result.SideEffectBasis`）与 **declared**（`Result.DeclaredSideEffect`，仅审计）。
  只有两种 trusted 依据：`LOOP_DERIVED_NOT_STARTED`（loop 自己证明从未启动：未解析/未启动/无执行通道）与
  `TRANSPORT_OBSERVED_APPLIED`（已启动 + 解析成功 + 无传输错误 + exit 接受 + 断言成立）。其余一律
  `SELF_REPORTED_UNVERIFIED` → `SideEffect=UNKNOWN`：**已启动但非 PASS 的 mutation 永远是 UNCERTAIN 并关闭围栏**，
  工具自述 `NOT_STARTED` 不能解围栏（`COMMAND_FAILED` 结果如实保留）。反向亦然：工具不能谎称"已应用"来规避未启动事实。
- **R3-P1-3 全历史只读预检**。`RecoverWork` 在任何写入之前对整个 Work 历史做只读预检，检出"终态 execution
  仍带 `STARTED` invocation"这一不变量违例（`SUCCEEDED`/`FAILED`/`CANCELLED` × STARTED）。存在时：
  `report.LegacyConditions` 记录该 execution 的状态与在途 invocation，返回 `ErrLegacyCancelledInFlight`，
  **任何 attempt 都不写入**（早先可修复的 attempt 也不被部分修复）；重启后同样稳定拒绝。不放松任何终态转移规则。
- **恢复/解除的授权可得性（明确标注）**：`RecognisedReconciliationGates() == nil` 表示"不确定副作用的正向解除/
  重试路径**未实现**"（`POSITIVE_RECOVERY_NOT_AVAILABLE` + `UNSUPPORTED_AUTHORITY_PATH`）。这是安全默认，不是
  恢复可用的证明；也**不得**通过往 gate 列表加字符串来"打开"它——`verifyObservation` 只校验"该观测确实执行过且
  只读"，无法独立证明观测语义结论与副作用状态匹配，简单 allowlist 不安全。TP-12 C' 因此只算 fail-closed 非重放证明。
  若某条已接受 authority 真的足以承担该语义，需先提交精确的 source binding / permission / evidence 再实现。

## 24. Explicit non-goals

不做：#89 Provider Router / provider selection / fallback / API key manager · #90 MCP · #91 Desktop · #102 ·
generalized workflow engine · multi-agent scheduler · distributed orchestration · cloud queue · generic BPM ·
model routing · generalized IAM/RBAC · new Factstore · automatic Planner · LLM semantic drift classifier ·
policy DSL · broad UI。

## 23. Deferred capabilities

- `#89–#91/#102` 继续 BLOCKED。
- Multi-agent 并发（同一 Work/Execution 的单写者假设之外）不在本轮；concurrency/resource governor 属 P0A-08/#91。
- 真实 provider adapter（cloud/enterprise gateway/localhost）由 #89 提供；本轮使用 deterministic fixture provider。
- Tool 的真实取消能力、idempotency key 协商由具体 tool/adapter 提供；loop 只建模其不确定性。
