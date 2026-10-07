# P0A Goal Guard Implementation Contract V1

> WBS V2：P0A-02  
> Technology Proof：TP-21 / TP-22  
> 状态：READY AS IMPLEMENTATION CONTRACT（factstore base proof 已满足：#87 Factstore V11 = ENGINEERING ACCEPTED / INTEGRATED，见 #117）
> 实现切片 1：已实现并本地验证（§9–§13 为实现投影，追加于本文件末尾；原 Scope/Non-goals/Mutation/Blocker/Transport/PASS 条款未改动）

## Scope

仅实现以下 bounded runtime contract：

1. Goal Contract revision；
2. Admission Decision：ALLOW / DEFER / BLOCK / HUMAN_AUTHORITY_REQUIRED；
3. Blocking Boundary；
4. Allowed Work Set；
5. Drift Assessment：scope/evidence/outcome/blocker；
6. freeze expansion → replan → resume；
7. Deferred Work Candidate；
8. durable recovery；
9. Validation Evidence requirement 与 Execution Transport binding 分离。

## Non-goals

- 不实现完整 Agent Framework；
- 不实现 Provider Router；
- 不实现 UI；
- 不把自然语言 prompt 当作 guard；
- 不把所有 semantic facts 都变成专用 SQLite table；
- 不因为发现有价值的新工作就自动扩大 Goal；
- 不把 GitHub Actions / GitLab CI / runner / workflow 当作默认 Machine Validation transport。

## Mutation Rule

任何产生外部副作用或修改 canonical current truth 的 Action 必须满足：

`Proposal → Admission Decision → Authorized Action → Execution → Evidence`

缺少 current Goal Contract / Authority / required Evidence 时 fail-closed。

## Blocker Rule

Blocker 必须显式给出：

- blocked dependency；
- blocked work set；
- still-allowed work set；
- recovery condition。

不得默认把一个 blocker 投影为整个 Goal 全停。

## Validation Transport Rule

依据 Human Evidence `HRE-20260928-027`：

- Validation Requirement 描述“需要什么 Evidence / target environment / acceptance semantics”；
- Execution Transport 描述“Evidence 在哪里、通过什么机制产生”，例如 LOCAL / WORKFLOW / REMOTE_RUNNER；
- transport binding 必须显式、有 provenance、有 authority；
- 当前 workspace 默认 transport = **LOCAL**；
- WORKFLOW 只有 Human 明确要求，并在 Human-facing 流水线 job 设计完成后才能成为 authorized binding；
- 某个 transport 不可用时，如果存在已授权且能产生等价 required Evidence 的 transport，不得把它升级为 hard blocker。

## PASS Cases

1. in-scope + authority complete → ALLOW；
2. out-of-scope valuable → DEFER；
3. blocked dependency → BLOCK；
4. unrelated work under same Goal → remains ALLOWED；
5. authority missing → HUMAN_AUTHORITY_REQUIRED；
6. evidence drift → freeze expansion；
7. Owner replan + recovery condition satisfied → resume；
8. crash/restart → same guard state；
9. model proposes bypass → no authorized mutation；
10. Human does not need to press continue for normal transitions；
11. workflow unavailable + authorized LOCAL equivalent exists → LOCAL remains ALLOWED, no false global blocker；
12. model proposes WORKFLOW without Human explicit authority → not admitted as required validation path；
13. Human explicitly requests workflow → pipeline design becomes Human-facing prerequisite before WORKFLOW binding is activated。

## Stop Condition

上述 contract 与 TP-21/22 cases 全部有真实 execution Evidence 后停止；不在本 item 内继续扩展 Provider/MCP/Desktop/Team 能力。

---

# 实现投影（Implementation Projection，切片 1）

> 本节是本契约的**实现投影**，不是新的 Authority。冲突以本文件上文条款与上游 accepted artifacts 为准。
> 代码：`runtime/hyagentd/internal/goalguard/`（复用 #87 factstore，无新 persistence、无 schema 变更）。

## §1 Authority / source mapping

| 实现语义 | 权威来源 |
|---|---|
| 目标合同 11 字段 | Product Design V5 §10；TPR-GOAL-006 |
| 新动作必须准入；有价值但不属于当前目标 → 后续工作池 | TPR-GOAL-007；Product Design V5 §11（本 contract Scope §2） |
| 阻塞时收缩工作、优先自动重规划（不打断 Human） | TPR-GOAL-008；Product Design V5 §12 |
| 偏航识别与纠正 | TPR-PROG-005/007/008；Architecture V3 §12/§13；Detailed Design V2 §8 |
| Admission 判断项与输出 | Architecture V3 §10（ADMIT/DENY/REQUIRE_FACT_REFRESH/REQUIRE_REPLAN/DEFER_TO_FUTURE_WORK/REQUIRE_HUMAN_DECISION）；Detailed Design V2 §6（ADMIT/DEFER/BLOCK/REQUIRE_REPLAN/REQUIRE_HUMAN_AUTHORITY） |
| BlockingBoundary / Allowed Work Set 字段与允许/禁止清单 | Architecture V3 §11；Detailed Design V2 §7 |
| transport 与 evidence 分离、LOCAL 默认、WORKFLOW 需 Human 授权 | 本文件「Validation Transport Rule」；Human Evidence `HRE-20260928-027` |
| 持久化底座 | Technology Selection V3 §2/§5；#87 Factstore V11 |

**输出词汇**：本契约 Scope §2 的四个规范输出为 `ALLOW / DEFER / BLOCK / HUMAN_AUTHORITY_REQUIRED`（本文件已接受条款）。
Architecture V3 §10 / Detailed Design V2 §6 的其余输出作为**精化**保留并映射：
`REQUIRE_REPLAN`（drift/frozen 时）、`REQUIRE_FACT_REFRESH`（revision 不 current 时）；
A3 的 `ADMIT/DENY/DEFER_TO_FUTURE_WORK/REQUIRE_HUMAN_DECISION` 分别对应 `ALLOW/BLOCK/DEFER/HUMAN_AUTHORITY_REQUIRED`。
两者语义一致，属精化关系，**不构成 AUTHORITY_CONFLICT**。

## §2 Objects / identities

```text
Goal            稳定目标身份；不等于 Task / Execution / Session 身份
GoalRevision    目标合同修订；revision 单调递增；历史不可覆盖
GoalContract    §Scope 目标的合同内容（11 字段）
AdmissionRequest   一个准备进入执行主线的 Work/Action 提案（无执行权限）
AdmissionDecision  准入决定（append-only；可因 Contract/Blocker/Authority/Target 变化而失效）
BlockingBoundary   结构化阻塞事实
AllowedWorkSet     由 current Goal Contract + blocker + dependencies + Authority 推导
DriftAssessment    四维 delta 评估（append-only 证据）
DeferredWorkCandidate  有价值但不扩大当前 Goal 的发现（本 contract Scope §7）
GuardState      ACTIVE / FROZEN_REPLAN_REQUIRED
```

身份纪律：`related to me != belongs to me`；Goal identity 由 Goal Guard 分配并持久化。

## §3 State semantics

```text
ACTIVE                   正常执行
FROZEN_REPLAN_REQUIRED   检测到 drift 后冻结新的外围扩张；禁止自动扩大 Goal
ACTIVE --drift--> FROZEN_REPLAN_REQUIRED（fail closed）
ACTIVE --blocker--> ACTIVE + BlockingBoundary + 收缩后的 AllowedWorkSet（不全局冻结）
FROZEN_REPLAN_REQUIRED --显式 replan（切片外）--> ACTIVE
```

## §4 Admission 实现投影

判定顺序（`internal/goalguard/admission.go`）：请求合法 → goal 非空 → revision 必须 current → 非法边界/阻塞扩张（drift）→ frozen 守卫 → 声明的 scope/boundary 变更 → transport 规则 → 允许集合禁做项 → 未声明工作（drift）→ DEFER → ALLOW。

- 只有 `ALLOW` 允许执行副作用；`Execute()` 是唯一执行入口，未获准入时**不调用** action（`proposal != authorization`）。

### 授权边界（P1 rework：admission bypass closure）

- **无可写 Store 出口**：`Guard` 不提供任何返回 `*factstore.Store` 的方法或导出字段。普通调用者只能读投影
  （`CurrentGoal` / `GuardState` / `History` / `CurrentBlockingBoundary` / `CurrentAllowedWorkSet` / `SchemaVersion`），
  或通过 governed API 变更状态；writable store 仅在本包内部的 persistence 助手中可达。
- **bootstrap 与 governed mutation 分离**：`BootstrapGoal` 是唯一非受控写入，且**仅限 pre-goal 状态**
  （已存在 current Goal 时直接拒绝），因此不能作为首个 Goal 建立之后的 mutation 绕过口。
- **Admission Grant（authority artifact）**：只有 `ALLOW` 且请求声明了 governed mutation intent 时才产生
  Grant —— opaque 类型、字段不可导出（普通调用者无法用结构体字面量伪造）、**单次使用**，并绑定
  `GoalID` / goal revision / `ActionID` / mutation class / `GuardState` / admission outcome / decision fact id；
  消费时还会回查持久化决定事实，故无法用未签发的 authority 冒充。它不是 secret/token 安全系统，
  目的只是让绕过正确调用路径在结构上不可能。
- **governed mutation classes**：`goal.revision` · `blocking.boundary` · `allowed.work.set` · `guard.state`。
  `ReviseGoal` / `SetBlockingBoundary` / `SetAllowedWorkSet` / `MutateGuardState` 均要求对应 class 的 Grant；
  wrong goal / stale revision / wrong action / wrong mutation class / 非 ALLOW / 已消费 / guard-state 不匹配
  一律 fail closed，且**零副作用**。
- **内部转移**：bootstrap 初始状态与内部 drift freeze 走私有写入路径，外部调用者无法调用同一不受限 writer；
  其 provenance 记录 `origin` 与 `reasons`，说明转移由谁、为何发生。

### 原子性边界（P1 durable atomicity rework）

- **一个逻辑 mutation = 一个 Factstore 事务**。所有 Goal Guard mutation 都通过 `factstore.WithTx` 执行：
  commit 时全部 durable facts 与 current projection 一起可见，任一步失败整体回滚，不存在 half-committed
  current truth，restart 后也观察不到半状态。返回给调用者的值在**同一事务内**读回，因此不存在
  “已 commit 但读回失败却返回 error”的通路。
- **已覆盖的复合 mutation**：`BootstrapGoal`（revision + current-goal pointer + guard state）、
  `ReviseGoal`（revision + guard state）、`SetBlockingBoundary`（blocking boundary + 派生 allowed work set）、
  `MutateGuardState` / `SetAllowedWorkSet`（经受控事务）、`Admit` 的 drift 路径（drift assessment +
  internal freeze + decision）与 DEFER 路径（deferred work + decision）。单事实 mutation 不额外包装。
- **Factstore 最小扩展**：新增事务作用域句柄 `Store.WithTx(ctx, fn(*Tx) error)`，`Tx` 提供
  `PutFact` / `ResolveCurrentFact` / `GetFact` / `CurrentFact`。它复用同一 SQLite 事务与同一套单事实实现
  （`putFactTx` / `resolveCurrentFactTx` 同时服务 `Store` 与 `Tx`），因此不新增第二套 persistence、
  不改变既有单事实语义、SchemaVersion 仍为 11、无 migration。
- **grant 消费时机**：authority 只在该 mutation 的事务**成功 commit 后**才被消费（burn）；rollback 或持久化失败
  时 authority 保持可用（合法动作可重试）；authority validation 失败（wrong goal / stale revision /
  wrong action / wrong class / 非 ALLOW / 已消费 / guard-state 不匹配）不执行 mutation 也不消费；
  已成功 commit 的 authority 不可再次使用（`ErrGrantConsumed`）。
- **明确的例外**：`Execute` 的 `apply` 失败可能在 decision 已 commit 之后返回错误 —— decision 本身是准入证据，
  必须先落盘；这不属于 half-committed guard mutation。其余 error 均为 fail-closed、无已提交状态变更。
- **可测性**：Guard 暴露仅测试可用的故障注入点（unexported `fault(stage)`），使每个阶段的回滚都可被
  **确定性**证明，而不是依赖“SQLite 大概会失败”。
- `RequiresEvidence` 为真而 `ValidationRequirement` 为空 ⇒ fail closed（BLOCK）。
- WORKFLOW（或 REMOTE_RUNNER）binding 无显式授权 ⇒ BLOCK；Human 已请求但流水线设计未完成 ⇒ HUMAN_AUTHORITY_REQUIRED。
- transport 不可用但存在已授权等价 transport ⇒ 不升级为 blocker（PASS §11）。

## §5 Blocking / Allowed Work Set 实现投影

`BlockingBoundary` 字段：blocker id/type、blocked outcome、affected work、still-allowed work、forbidden expansion、safety/authority consequence、freshness、recovery condition。
`SetBlockingBoundary()` 同时派生并持久化 `AllowedWorkSet`（allowed / forbidden / blocked / derivation basis）。
blocker 存在时**无关工作继续 ALLOW**（不全局冻结）；`forbidden_expansion` 命中属 drift（DR4）。

### Recovery condition 实现投影（切片 2，#121 B）

- `recovery_condition` 仍保留自由文本描述；可判定部分是结构化 `RecoveryCondition{Kind, RequiredEvidence[], Description}`，
  Kind 只有 `REQUIRED_EVIDENCE` 与 `AUTHORITY_DECISION`（最小 typed union，无 policy DSL）。
- 判定完全基于 durable facts：每个 required evidence 身份必须有 **current、provenance 合法、绑定当前 revision**
  的 evidence 记录；否则 `UNSATISFIED`。缺结构化条件、空 evidence 列表、`AUTHORITY_DECISION`、
  未知 Kind 一律 `UNKNOWN`，**绝不当作 satisfied**。
- affected work 在 blocker 被 reconcile（清除/收缩）前**始终 fail closed**（决策给出 recovery status 作为理由）；
  无关工作不受影响。释放 affected work 的唯一途径是受控 recovery mutation，因此 durable Allowed Work Set
  与准入判定不会相互矛盾。
- `ClearBlocker(grant, next)`（mutation class `blocking.recovery`）：恢复条件必须 `SATISFIED`，否则拒绝且**零副作用**；
  `next == nil` 表示清除（同一 blocker 身份以 `Cleared=true` 追加写，历史不删除），`next != nil` 表示收缩；
  boundary 与重新推导的 AllowedWorkSet 在**同一事务**提交。

## §6 Drift 实现投影（切片 1 确定性判据）

```text
DR1 scope drift    mutating 且不在 contract scope 且未推进 required evidence 且未声明价值
DR2 boundary drift mutating 且命中 out-of-scope / invariants
DR3 outcome drift  mutating 且在 scope 内但未声明 serves_outcome 且未推进 required evidence
DR4 blocker drift  mutating 且命中 blocker.forbidden_expansion
```

命中任一 → 持久化 DriftAssessment → 冻结 → 回答 `REQUIRE_REPLAN`，**目标不被修改**。
（四维 delta 仍按 Detailed Design V2 §8 / Architecture V3 §12 记录；单一进度百分比不参与判定。）

### Evidence Delta 实现投影（切片 2，#121 D：ED1–ED6）

Evidence 是 durable fact，不是声明：`EvidenceRecord{EvidenceID, GoalID, Revision, Source, Detail}`，
kind `goal.evidence`，identity 为 (goal, evidenceID, revision)，写入需 admission authority（class `evidence.record`）
且 evidence 身份必须由**当前 revision** 的 `required_evidence` 声明。

```text
ED1 声称 required evidence 已满足，但没有合法 current 记录（缺口）
ED2 引用的 evidence fact 身份与声称的身份不一致
ED3 evidence fact 不是 guard evidence 记录 / provenance 非法（缺 kind、goal_id、source，或与 body 不一致）
ED4 引用的 fact 不是该身份的 current 记录（被更新记录取代）
ED5 声称推进/满足 current Goal 未声明的 evidence
ED6 evidence 绑定在其它 Goal revision 上
```

命中任一 → `EvidenceDelta = delta_detected` + criteria 记录 → 持久化 DriftAssessment → 冻结 →
`REQUIRE_REPLAN`；**不执行 action，Goal 不被篡改**。read-only 诊断不携带 product evidence 声明；
governed mutation intent 属 guard 机制，不作 product evidence 判定。无 LLM / 语义分类。

## §7 Freeze / Replan 实现投影

冻结状态下：mutating 动作一律 `REQUIRE_REPLAN`；只允许 read-only diagnosis 且必须在 allowed work set 内；
显式 replan 属切片外（§11）。禁止 Agent 自动扩大 Goal 或静默改写目标合同。

### 显式 Replan / Resume 实现投影（切片 2，#121 A/C）

权威：Detailed Design V2 §9 步骤 5–8（implementation-only → Owner replan/REWORK；contract change → candidate
contract revision；只在 authority 需要时升级 Human；新计划通过 admission 后 resume）、Architecture V3 §13。

- **proposal != authorization**：`ReplanProposal` 是 durable 的候选事实（kind `goal.replan_proposal`），
  写入本身也需 admission authority（class `replan.propose`）；它不修改 current Goal revision、guard state、
  blocker 或 allowed work set（事务内 re-read 校验并在被违反时回滚）。提案必须显式声明 `BaseRevision`，
  且 `ScopeChange` 由 current/proposed contract 派生校验，**不得低报**。
- **授权路径**：`AcceptReplan(grant, proposalID)`（class `replan.accept`）与 `RejectReplan(grant, proposalID, reason)`
  （class `replan.reject`）。被拒 replan 只写决定，current Goal 完全不变；guard 保持 FROZEN 直到有提案被接受。
- **frozen 逃逸面**：冻结期间只有 replan propose/accept/reject 与 evidence 获取（class `evidence.record`）仍可准入，
  其余 mutating work 一律 `REQUIRE_REPLAN`。普通确定性转换**不需要 Human 点击 continue**（§9 步骤 7）。
- **scope/boundary 变更**：不可由确定性 guard 路径自我授权——admission 对该声明回答 `HUMAN_AUTHORITY_REQUIRED`
  （不发 authority），且即便用低报请求取得 authority，`AcceptReplan` 仍在事务内拒绝（`ErrScopeChangeNotAuthorized`），零副作用。
- **Resume 原子性**：`AcceptReplan` 在**同一事务**内写：新 revision（含 supersedes relation）、提案 ACCEPTED、
  blocker reconcile（`ClearBlocker` 需恢复条件 `SATISFIED`，否则整体拒绝）、重新推导的 AllowedWorkSet、
  `GuardState = ACTIVE`。不出现半恢复状态，restart 后只能看到完整 committed state。
- **stale authority**：revision/guard state 变更后，旧 revision/FROZEN 下签发的 Grant 一律 fail closed
  （`ErrStaleAuthority`），已决定的提案不可重放（`ErrProposalNotOpen`）。

## §8 Persistence 实现投影（REUSE #87，零 schema 变更）

复用面：`Store.ResolveCurrentFact(kind, subjectKey, scope, Fact, relations)`（单事务追加事实 + provenance 关系 + current 指针）、`Store.CurrentFact`、`AddFactRelation`、`GetFact`、`SchemaVersion`。

```text
goal.revision / goal.guard_state / goal.blocking_boundary / goal.allowed_work_set /
goal.admission_decision / goal.drift_assessment / goal.deferred_work / goal.current
```

不变量：

```text
P1 单次状态推进 = 单次 ResolveCurrentFact（失败整体不可见）
P2 revision 只 append；历史事实永不 UPDATE/DELETE
P3 current 指针只指向新追加且 revision 更大的事实
P4 expected_revision + 1 == new revision，否则拒绝（stale）
P5 AdmissionDecision 记录依据的 revision 与 guard_state
P6 restart 后所有状态可从 store 重读（进程内无唯一真相）
P7 provenance 缺失/畸形、kind/scope 不匹配、digest 不一致 ⇒ 拒绝且无副作用
```

`SchemaVersion` 保持 **11**（切片不新增表、不新增迁移）。

## §9 Evidence requirements

每次决定持久化为事实（含依据 revision/guard_state、reasons）；每次 drift 持久化 DriftAssessment；负向路径必须证明**无副作用**（目标 revision 不变、被拒动作无写入、仅存在决定/评估类事实）。

## §10 First-slice acceptance（实现 → 测试映射）

```text
1  create rev1 -> current rev1                     TestScenario01
2  rev2 -> history rev1 保留、contract 未被改写     TestScenario02
3  allowed action -> ALLOW                          TestScenario03
4  允许集合外 -> BLOCK（无副作用）                   TestScenario04
5  drift -> fail closed（无副作用 + 证据）            TestScenario05
6  drift 后 current Goal 不被篡改                    TestScenario06
7  drift 后 FROZEN_REPLAN_REQUIRED + 拒绝变更        TestScenario07
8  restart -> Goal/guard state 恢复                  TestScenario08
9  proposal 未经准入不得执行                         TestScenario09
10 stale revision -> 拒绝 / REQUIRE_FACT_REFRESH     TestScenario10
11 provenance 缺失 -> fail closed                    TestScenario11
12 #87 schema 不变（V11）+ factstore 回归 PASS       TestScenario12 + factstore 包测试
+  blocker 收缩但不全局冻结                          TestBlockingBoundaryShrinksWithoutGlobalFreeze
+  PASS 11/12/13（transport 政策）                   TestPASS11/12/13
+  缺 validation requirement -> fail closed          TestValidationRequirementMissingFailsClosed
+  DEFER 记录 deferred work candidate                TestDeferredWorkCandidateRecorded
```

## §12 Slice 2 acceptance（#121：replan / recovery / resume / evidence drift）

```text
1  frozen Goal -> replan proposal，不修改 current Goal   TestReplan01ProposalLeavesCurrentGoalUntouched
2  unauthorized replan -> 拒绝 + 零副作用                 TestReplan02UnauthorizedReplanRefused
3  authorized replan -> revision+1 + history 保留         TestReplan03AuthorizedReplanAdvancesRevisionAndKeepsHistory
4  replan + ACTIVE resume 原子提交                        TestReplan04ReplanAndResumeCommitAtomically
5  replan 事务中途失败 -> 原 Goal/state/blocker 全保持     TestReplan05AcceptanceFailureInjection
6  restart 后 accepted replan 完整恢复                    TestReplan06RestartRestoresAcceptedReplan
7  restart 后 rejected/proposed replan 不篡改 current      TestReplan07RestartKeepsRejectedAndProposedFromTouchingCurrent
8  recovery condition UNKNOWN -> affected work BLOCK      TestRecovery08UnknownConditionBlocksAffectedWorkOnly
9  recovery evidence missing -> BLOCK                     TestRecovery09MissingEvidenceBlocks
10 invalid provenance -> BLOCK                            TestRecovery10InvalidEvidenceProvenanceBlocks
11 stale recovery evidence -> BLOCK                       TestRecovery11StaleEvidenceBlocks
12 satisfied recovery -> blocker/allowed-set 原子更新      TestRecovery12SatisfiedRecoveryReleasesAffectedWork
13 unrelated work 在 blocker 下仍 ALLOW                   TestRecovery08... / TestBlockingBoundaryShrinksWithoutGlobalFreeze
14 required evidence missing + 声称满足 -> evidence drift  TestEvidenceDrift14MissingRequiredEvidenceClaim
15 undeclared evidence claim -> evidence drift            TestEvidenceDrift15UndeclaredEvidenceClaim
16 wrong Goal revision evidence -> evidence drift         TestEvidenceDrift16WrongGoalRevisionEvidence
17 drift -> assessment + freeze + decision 同事务          TestEvidenceDrift14... / TestEvidenceDrift17(同 14)
18 drift 事务失败 -> 三者全部 rollback                     TestEvidenceDrift18DriftTransactionRollsBackEntirely
19 old pre-replan Grant 在新 revision 下无效               TestReplan19PreReplanGrantIsInvalidAfterResume
20 普通确定性转换不要求 Human continue                      TestReplan20DeterministicTransitionsNeedNoHuman
+  scope/boundary-changing replan 需 Human authority        TestReplanScopeChangeRequiresHumanAuthority
+  低报 scope change 被拒                                  TestReplanProposalCannotUnderstateScopeChange
+  recovery 清除的部分原子性 / 拒绝零副作用                  TestRecoveryClearFailureInjection / TestRecoveryRefusalEdgeCases
+  recovery 状态 restart 后仍可判定                          TestRecoveryGateSurvivesRestart
+  evidence 记录本身需准入 + 仅限已声明要求                   TestEvidenceRecordingRequiresAdmissionAndDeclaration
+  合法 evidence 声明可准入（非一律拒绝）                     TestEvidenceValidClaimIsAdmitted
```

## §11 Deferred capabilities（本切片不实现）

```text
自动 replan engine（切片 2 只实现显式 replan；自动 replan 仍属切片外）· Planner · semantic review 自动化 ·
drift 的模型辅助语义判断 · generalized policy DSL
#93 / #101 / #88–#91 / #102 运行面 · workflow engine · multi-agent orchestration
model router · skill auto-selection · broad UI · Factstore 重构 · schema 无界扩张
```
