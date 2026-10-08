# P0A Requirement Realization Implementation Contract V1

> WBS V2：P0A-03  
> Technology Proof：TP-23  
> 状态：IMPLEMENTED AS RUNTIME CONTRACT / LOCAL VALIDATION PASS / OWNER REVIEW PENDING（Issue #101）
>
> 状态变更说明（增量）：原 blocker `BLOCKED BY FACTSTORE + GOAL GUARD` 已解除（#87 Factstore V11 与
> #100 Goal Guard 均已 Engineering Accepted / Integrated）。实现见
> `runtime/hyagentd/internal/realization/` 与本文档下方 "实现投影" 一节；本文档的 Goal / Minimum
> Mechanism Types / Required Properties / Invariants / TP-23 Minimum Proof / Stop Condition 语义未改动，
> 仅追加实现投影与证明映射。

## Goal

让 Current Requirement 不再只存在于文档，而能查询其如何被系统保证、验证和验收。

Canonical chain：

`Requirement → Mechanism → Evidence → Validation → Acceptance`

## Minimum Mechanism Types

- `DETERMINISTIC_ENFORCEMENT`
- `OWNER_REVIEW`
- `RUNTIME_EVIDENCE_VALIDATION`

## Required Properties

每条 realization 至少记录：

- requirement stable identity / revision；
- mechanism type + implementation reference；
- evidence requirement；
- produced evidence references；
- validation claim/result；
- acceptance authority/result；
- current/superseded state；
- provenance。

对于 Machine Validation，还必须把 **Evidence Requirement** 与 **Execution Transport Binding** 分开记录；LOCAL / WORKFLOW / REMOTE_RUNNER 等 transport 不能替代 Evidence 语义，也不能由工具可用性自动升级为 required path。

## Invariants

- commit != realization；
- test exists != test passed；
- Result != Acceptance；
- superseded Requirement 不得继续投影为 current realization；
- Evidence 缺失时不能生成 PASS；
- Human acceptance 与 Engineering acceptance 分层；
- validation transport available/unavailable != validation PASS/FAIL；
- workflow success != Engineering Acceptance；
- workflow missing != blocker when an authorized equivalent local Evidence path exists。

## TP-23 Minimum Proof

选择至少三条 P0 Requirement：

1. deterministic enforcement；
2. Owner review；
3. runtime Evidence validation。

`HRE-20260928-027` 应作为 runtime Evidence validation / authority binding 的候选 proof：系统必须能查询“默认 LOCAL、WORKFLOW 需 Human explicit authority”的 mechanism、Evidence、Validation 与 Acceptance。

三条都必须从 Requirement 查询到最终 Acceptance，并能在 crash/restart 后恢复。

## Stop Condition

三类 Requirement 的 traceability proof PASS 即停止，不在本 item 内实现通用 ALM/requirements-management product。

---

# 实现投影（Requirement Realization V1，Issue #101）

实现位置：`runtime/hyagentd/internal/realization/`（复用 #87 Factstore V11，`SchemaVersion == 11`，
无 migration，无第二套 persistence）。

## 对象与事实种类

```text
req.requirement          一条稳定 requirement identity 的某个 revision（current projection + history 链）
req.mechanism            DETERMINISTIC_ENFORCEMENT / OWNER_REVIEW / RUNTIME_EVIDENCE_VALIDATION
req.evidence_requirement 需要证明什么、target、semantic acceptance、freshness、必要 provenance、transport binding
req.produced_evidence    一次真实执行：source、command、exit status、observed result、transport、digest、时间
req.validation           显式校验对象：rule、evidence refs、result、reasons（不由 evidence 自动推导）
req.acceptance           显式权威决定：authority 分层、authority reference、validation basis、result
req.authority_reference  单独注册的权威工件（Owner review record / merged PR / Human decision）
req.human_evidence       Human evidence 工件的 durable 投影（源文件必须存在并记录内容 digest）
```

canonical chain 由 durable relations 表达（`realized_by` / `requires_evidence` / `satisfies` /
`validated_by` / `validates` / `accepts` / `supersedes`），查询时从 requirement revision fact 出发做
relation 遍历 + current projection 复核，**不依赖进程内状态**。

## 关键语义

- **identity ≠ text**：revision 由显式 `ReviseRequirement` 推进；旧 revision 保留，current projection 移动。
- **fail closed 继承**：新 revision 不继承任何旧 realization；若旧 revision 曾 accepted，新 revision 明确
  呈 `REVALIDATION_REQUIRED`，不会静默 inheriting。
- **Evidence Requirement ≠ Produced Evidence**：`测试文件存在` / `命令存在` / `workflow 绿色` 都不是 evidence；
  produced evidence 记录真实执行的 source/exit/observed/transport/provenance。
- **Validation 显式**：PASS 需要证据同时满足 present、current、同 revision、同 mechanism、provenance 合法、
  真实执行且规则成立；缺失/未运行 → `INCOMPLETE`，stale → `STALE`，provenance/revision/机制不符 → `INVALID`，
  规则不成立 → `FAIL`。PASS 绝不会由 evidence 自动产生。
- **Result ≠ Acceptance**：acceptance 必须显式记录，且必须引用单独注册的 authority reference；
  `HUMAN_ACCEPTANCE` 必须引用以已注册 Human evidence（源文件存在）为据的 Human decision reference。

### Acceptance authority authenticity（P1 rework，Issue #123）

`Validation PASS → Verified Authority Artifact → RecordAcceptance(...)`。authority 不再来自调用方字符串，
也不来自调用方自称的身份。

- **AuthorityEvidence**（kind `req.authority_evidence`）：一条外部观察的 durable 投影，记录 authority type、
  immutable locator、subject、observation、verifier 的 canonical identity 与 digest、Human evidence 关联、
  `verified_at`、verifier identity/type，以及状态 `UNVERIFIED | VERIFIED | STALE | INVALID`。
- **verifier boundary**：只有受控 verifier 才能产生 `VERIFIED`。默认边界为 `GitCommitVerifier`，它**观测本地
  git 仓库**中该 claim 指向的 commit（不做任何 GitHub API / 网络集成）；无法观测的 claim 被记录为
  `UNVERIFIED` 并返回错误，绝不假设。runtime 可通过 `OpenWithOptions{Verifiers: ...}` 组合自己的边界
  （例如受控 import fixture）；未配置任何 verifier 时 **fail closed**（`ErrNoVerifier`）。Human decision 由
  内建 `human-artifact-verifier` 判定：必须存在已注册 HumanEvidence、源文件存在、内容 digest 与注册值一致、
  locator 与注册源一致。
- **AuthorityReference**：不再携带 locator/issued_by 等调用方字符串，只能指向一个已存在的 `VERIFIED`
  evidence（注册时即重新观测一次），因此 `RegisterAuthorityReference(caller strings...)` 无法制造 authority。
- **Actor 语义**：`Actor` 仅作为审计元数据保留在 acceptance 记录与 provenance 中；它**不再是** authority 判断依据，
  也不存在名称白名单/黑名单。任何名字（包括 `owner`/`human`/`admin`）都不会获得 authority，也不会被要求。
- **Owner authority currentness**：acceptance 事务内重新观测 —— evidence 必须 `VERIFIED` 且未 superseded，
  且 verifier 现在给出的 canonical identity/digest 必须与验证时一致（可发现 locator/对象被改写）；
  `SupersedeAuthorityEvidence` 后新 acceptance 一律拒绝，已存在 acceptance 被标记 stale/revalidation-required。
- **Human authority currentness**：Human Acceptance 写入前在事务内重校验 HumanEvidence 存在、源文件存在、
  digest 与注册值一致、HumanEvidenceID 与 reference 一致、authority reference 仍 current；任一不满足即
  fail closed（`ErrHumanEvidenceChanged`）。以变更后的内容重新注册 Human evidence 会使此前据其验证的
  authority 变 `STALE` 并使其 acceptance 需要 revalidation —— 不存在"验证过一次即永久有效"。
- **Explain 的 authority 链**：`Acceptance → AuthorityReference → Verified AuthorityEvidence →
  locator / canonical identity / verifier / verified_at`，不再输出 `issued_by="owner"` 之类的自述字符串。
- **Transport 语义复用**：transport binding 由 `goalguard.ValidateTransportBinding`（既有 accepted rule，
  HRE-20260928-027）判定，本层不复制第二套策略；LOCAL 默认无需授权，WORKFLOW 作为 required path 需要显式
  Human authority + pipeline 设计；required transport 不可用但有 authorized local equivalent → 不构成 blocker；
  transport 成功 ≠ Validation PASS，transport 缺失 ≠ Validation FAIL（`INCOMPLETE`）。
- **Invalidation**：evidence 被 supersede、mechanism 被 supersede 时，在同一事务内重新评估可达的 acceptance 并
  写入 `stale / revalidation_required` 投影；查询层同时做 live 重新判定（双保险）。
- **Atomicity**：一条逻辑 realization transition = 一个 Factstore 事务（requirement revision + projection、
  validation + projection、acceptance + relations、supersession + invalidation）；失败整体回滚，测试用
  确定性 stage 故障注入证明。
- **边界（related != belongs）**：Goal Guard governs whether mutation may happen；Requirement Realization records
  whether a requirement has been realized/validated/accepted。本层不写入 Goal Guard 的 scope，不成为其子模块；
  只复用其 transport rule。

## TP-23 proof 映射（真实 requirement identity + 真实本地执行）

```text
A DETERMINISTIC_ENFORCEMENT  TPR-AGENT-005（提出动作不等于获得扩大范围的授权）
   mechanism  = runtime/hyagentd/internal/goalguard（admission + opaque Grant）
   evidence   = 本地真实执行 go test ./internal/goalguard/ -run TestBypass -count=1
   validation = ALL_EVIDENCE_EXIT_ZERO → PASS；acceptance = OWNER_ENGINEERING（#120 merge 工件）
   TestTP23ProofA_DeterministicEnforcement
B OWNER_REVIEW               TPR-ACC-001（工程验收由 HyAgent 交付体系负责）
   mechanism  = Owner review of the integrated change（PR review + merge record）
   evidence   = 本地真实执行 git show -s --format=%H%n%an <#122 merge commit>
   关键断言   = machine validation PASS 后状态仍为 NOT_ACCEPTED；记录 Owner authority 后才 ACCEPTED
   TestTP23ProofB_OwnerReview
C RUNTIME_EVIDENCE_VALIDATION HRE-20260928-027-LOCAL-VALIDATION-DEFAULT（源自 Human evidence 的策略要求）
   mechanism  = goalguard ValidateTransportBinding + AGENTS.md validation policy
   evidence   = 本地真实执行 go build ./internal/realization/
   transport  = LOCAL 默认；未授权 WORKFLOW required path 被拒；授权 WORKFLOW + authorized local equivalent
                在 workflow 不可用时仍可 PASS
   acceptance = HUMAN_ACCEPTANCE，据注册的 HRE-20260928-027 Human decision 工件
   TestTP23ProofC_RuntimeEvidenceValidation
```

三条 proof 均验证 close/reopen 后 chain、current/superseded、validation、acceptance 与 stale 状态可恢复。

## 测试映射（本地真实执行）

```text
TestRealizationChainAndExplain / TestExplainWithoutAcceptanceNamesTheMissingLink / TestRealizationSurvivesRestart
TestTransportBindingRules / TestSupersededRevisionHistoryRemainsQueryable
TestNegative01..15 / TestNegativeAcceptanceWithoutBasis（含 §17 全部负向控制与 zero-wrong-acceptance 断言）
TestAtomicityRequirementRevision / TestAtomicityRealizationStages / TestAtomicitySupersessionInvalidation
TestAtomicityRestartAndInvalidationDurability
factstore: TestRelationsFromReadsOutgoingEdges / TestTxAddsRelationToExistingFact / TestTxRelationRejectsMalformedInput
authority authenticity（Issue #123）:
  TestAuthority01CallerBuiltLocatorIsNotAuthority / TestAuthority02ActorNamesCarryNoAuthority
  TestAuthority05VerifiedArtifactWrongBasis / TestAuthority06And07StaleAuthorityIsRefused
  TestAuthorityHumanSourceCurrentness（删除源 / 内容修改 / wrong id / forged locator / 重新注册变更内容）
  TestAuthority12And13FakeAuthorityLeavesNoAcceptance / TestAuthorityRestartRecovery
  TestAuthorityPositiveOwnerEngineering / TestAuthorityPositiveHumanAcceptance
  TestAuthorityVerifierBoundary / TestAuthorityWithoutVerifierFailsClosed
```
