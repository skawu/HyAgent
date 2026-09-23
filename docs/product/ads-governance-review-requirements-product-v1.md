# HyAgent 需求与产品设计工作 ADS 治理复盘 V1

> Review 类型：Owner Semantic Review / ADS Governance Review  
> Review 对象：Product Requirements V1、Product Design V2、端到端 Traceability、Requirements↔Product Design 一致性 Review、#81、#82、PR #32  
> 顶层结论：**REWORK**  
> Human Decision：**NOT REQUIRED**  
> Internal Architecture：**HOLD**

---

## 1. 为什么需要本次复盘

最近一轮已经完成：

- `hyagent-product-requirements-v1.md`；
- `hyagent-product-design-v2.md`；
- `requirements-to-product-architecture-design-traceability.md`；
- `requirements-product-consistency-review-v1.md`；
- #81 / #82 / PR #32 的阶段状态同步。

这些结果从产品内容角度已经形成较完整结构，但 ADS 规范要求不能因为“文档写完”“映射看起来完整”“Owner 自审认为一致”就进入 Human Gate。

必须继续检查：

- Authority / Capability 是否混淆；
- Result 是否被误当 Acceptance；
- Candidate / Accepted / Superseded 是否混淆；
- Evidence / Provenance 是否真实存在；
- Gate vocabulary 是否稳定；
- Contract / Acceptance 是否可判定；
- Fresh-read 是否完成；
- 下一个动作是否真的满足 Task Admission。

---

## 2. 本次采用的 ADS 规则

本次以仓库当前 ADS Heritage 与业务规则为准，重点采用：

1. `Authority != Capability`；
2. `Task != Execution`；
3. `Result != Acceptance`；
4. `Machine PASS != Semantic PASS`；
5. `Merge != Completed`；
6. `Executor self-report != Evidence`；
7. 顶层 Review Gate 只使用 `PASS / REWORK / HUMAN_DECISION`；
8. `Accepted / Candidate / Superseded / Provenance` 必须明确；
9. Contract / Result / Evidence 不能只存在 Chat；
10. Human 不做普通 continue button；
11. Owner 对完整 Goal / outcome / lifecycle 负责；
12. 垂直切片必须满足 `Usable / Repeatable / Observable / Verifiable / Bounded / Learned`；
13. 新事实到来时执行 Impact Reconciliation，而不是补丁式追加。

---

# 第一部分：已完成工作的复盘

## 3. Review 对象 A：Product Requirements V1

### 3.1 做对的部分

**PASS 子结论：需求层被独立出来是正确的。**

当前已经明确区分：

`Requirement Evidence → Product Requirements → Product Design → Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

这纠正了之前“Product Design 同时承担需求定义”的问题。

**PASS 子结论：Requirement 与实现边界基本正确。**

PRD 主要描述：

- 为什么需要；
- 谁使用；
- 需要什么产品行为；
- 什么结果才算满足；

没有提前冻结 Framework / Database / IPC / Agent SDK。

**PASS 子结论：核心产品方向与 Human 已确认事实一致。**

Desktop-first、Local-first、Goal-first、Human 退出普通调度、Owner 持续责任、Decision 稀缺、真实 Delivery、两层 Acceptance 均已进入 Requirement。

### 3.2 ADS 发现的问题

#### RQ-G01：Requirement Evidence → Requirement 的 exact provenance 没有闭合

当前大部分 Requirement 只写：

- `HUMAN_CONFIRMED`；
- `PRODUCT_VISION`；
- 或只写 Priority，甚至没有 Source。

这只能说明“来源类别”，不能回答：

- 哪一次 Human 明确输入；
- 哪个 Accepted Decision；
- 哪个 Project Fact；
- 哪个历史 ADS 结论；
- 哪个 exact version；
- 哪个事实已经 superseded。

而当前 Traceability 从 `Product Requirement` 往下映射较完整，却没有真正建立 L0 `Requirement Evidence` 的稳定 ID 和 exact source reference。

这违反 ADS 的 Provenance 原则。

**严重度：P0 / BLOCKING。**

#### RQ-G02：Accepted 与 Candidate 在 PRD 内被整体状态掩盖

PRD 整体标记 `HUMAN REVIEW CANDIDATE`，但其中混合了不同事实状态：

- Desktop-first：Human 已明确确认；
- Web 不作为主入口：Human 已明确确认；
- Human 不做 continue button：Human 已明确确认；
- 某些 P1 Professional Capability / Team / Enterprise 需求：主要来自 Owner 综合与历史设计；
- 一部分详细 UX/NFR：属于 Candidate Requirement。

ADS 不允许把已经 Accepted 的 Human Decision 和 Owner Candidate Requirement 用一个文档整体状态抹平。

**严重度：P0 / BLOCKING。**

#### RQ-G03：不是所有正式 Requirement 都具备统一可判定 Contract

部分前部 P0 Requirement 已写：

- Priority；
- Source；
- Acceptance Semantic。

但大量后续 Requirement 只有 `Priority`，缺少：

- requirement state；
- exact provenance；
- acceptance semantics；
- scope / slice applicability；
- supersession relation（需要时）。

这导致后续无法做 deterministic coverage check。

**严重度：P0 / BLOCKING。**

#### RQ-G04：Priority 有混合表达，影响 Task Admission

例如：

- `P0（核心工作台能力）/ P1（高级多窗口细节）`；
- `P1（模型稳定）/ Slice 0 最小支持`；
- `P1/P2`。

这类表达适合说明，但不适合作为 canonical requirement priority。

一个 Requirement 如果同时包含 P0/P1 行为，应拆成两个 Requirement，或明确 Core / Extension 子条目，否则 Slice Admission 无法机器判断。

**严重度：P1；在 Slice 0 scope 计算前必须修复。**

#### RQ-G05：“Product Requirements Baseline”命名与事实状态存在歧义

文档一方面写 `PRODUCT REQUIREMENTS BASELINE`，另一方面又写 `HUMAN REVIEW CANDIDATE`。

ADS 语义下：

- Candidate baseline 可以存在；
- Accepted baseline 才能作为下游正式 Authority；

因此名称应明确为 `CANDIDATE PRODUCT REQUIREMENTS BASELINE`，或者逐项状态化后由 current accepted set 形成 Baseline。

**严重度：P1，但必须在 Human Gate 前修复。**

---

## 4. Review 对象 B：Product Design V2

### 4.1 做对的部分

**PASS 子结论：V2 已从历史技术架构和宣传视频中重新回到产品本身。**

当前 V2 以用户工作方式组织，而不是以模块、服务、Agent Framework 组织。

**PASS 子结论：Desktop-first 已成为正式产品形态，而不是视觉偏好。**

**PASS 子结论：主闭环与 ADS 责任模型一致。**

`Human Goal → Current Understanding → Design Baseline → Engineering → Validation/Evidence → Owner Review/REWORK → Delivery → Human Acceptance`

没有把 Task、PR、Build PASS 当成产品完成。

### 4.2 ADS 发现的问题

#### PD-G01：V2 当前可以保持 Candidate，但不能先于 Requirement Gate 获得 Acceptance

V2 自身没有出现新的 P0 产品方向错误，但它的上游 Requirement Baseline 目前未完成 provenance / lifecycle 收敛。

因此 V2 当前合法状态只能是：

`CANDIDATE / BLOCKED BY REQUIREMENT REWORK`

不能进入 Human Product Acceptance Gate。

**严重度：P0 / Gate dependency。**

#### PD-G02：V2 与 PRD 的映射当前依赖外部矩阵，主文档自身缺少版本绑定

这不是产品内容错误，但未来必须能解析：

- V2 当前版本对应哪一个 Requirement set/version；
- Requirement 被 supersede 后，哪些 V2 section 受影响。

不要求把大量 PR-* ID 塞进 Human 主文档，但至少需要 document-level baseline reference 和 section-level mapping metadata 可机器读取。

**严重度：P1。**

---

## 5. Review 对象 C：端到端 Traceability

### 5.1 做对的部分

当前矩阵已经正确做到：

- Architecture 尚未正式进入时明确 `HOLD/TBD/CANDIDATE`；
- 不把历史 Architecture Draft 伪装成 Accepted；
- Product Requirement → Product Design → Architecture Obligation → Detailed Design Target 的方向正确；
- 后续 Architecture 需要 `satisfies: [PR-*]` 的规则正确；
- Detailed Design 需要 Upstream Requirement / Architecture / Validation Plan / Evidence Required 的规则正确。

### 5.2 ADS 发现的问题

#### TR-G01：所谓“端到端”目前实际从 L1 开始，不是从 L0 开始

当前矩阵声明包含 `Requirement Evidence`，但没有正式 `RE-*` / Evidence ID、exact source、status、captured_at、supersession。

因此当前事实链实际是：

`Product Requirement → Product Design → downstream obligation`

而不是已经闭合的：

`Requirement Evidence → Product Requirement → ...`

**严重度：P0 / BLOCKING。**

#### TR-G02：缺少 baseline/version binding

追溯关系当前主要是“文档名 + 章节含义”，但缺少：

- source requirement version；
- product design version；
- mapping version；
- stale detection rule。

Requirement 更新后，旧映射可能继续显示 `MAPPED`，但实际上已 stale。

**严重度：P0（在 Architecture 恢复前必须完成）。**

#### TR-G03：当前 `MAPPED` 只证明语义上“找到位置”，不等于 Validation

这是正确的中间状态，但此前 Issue/Review 容易把 `MAPPED` 与 `PASS CANDIDATE` 组合成过强结论。

后续必须继续保持：

`Mapped != Validated != Accepted`

**严重度：治理修正。**

---

## 6. Review 对象 D：Requirements ↔ Product Design 一致性 Review

### 6.1 做对的部分

Owner 已经进行 semantic review，并发现没有明显需要推翻 V2 的产品方向冲突。

这一步有价值，属于 Owner Review。

### 6.2 ADS 发现的问题

#### RV-G01：顶层 Gate vocabulary 使用不规范

当前文档和 Issue 多次使用：

`PASS CANDIDATE`

ADS 明确要求顶层 Review Gate 保持：

- `PASS`
- `REWORK`
- `HUMAN_DECISION`

`Candidate` 可以是 Artifact Lifecycle / Review Readiness，但不能成为并列顶层 Gate。

因此本次复盘将当前顶层结论纠正为：

> **REWORK**

不是因为产品方向错，而是因为 Evidence / Provenance / lifecycle / Contract 还没有达到进入 Human Gate 的条件。

#### RV-G02：此前 Owner Review 缺少 deterministic coverage evidence

此前一致性 Review 是语义 Review，但没有提供机器可复现证据证明：

- 所有 P0 Requirement 均在 Traceability 出现；
- 所有 P0 Requirement 均有 Product Design mapping；
- 不存在重复 Requirement ID；
- 不存在混合/非法 priority；
- 不存在无 source / status / acceptance contract 的 P0 Requirement；
- 不存在指向 superseded product baseline 的 current mapping。

ADS 已经证明 Machine Validation 与 Semantic Review 必须分开。

当前缺的是前者，而不是继续写更多语义 Review。

**严重度：P0 / BLOCKING。**

---

## 7. Review 对象 E：#81 / #82 / PR #32 治理状态

### 7.1 做对的部分

- #82 已经成为正式需求工作入口；
- #81 已声明 V2 上游改为 Requirement Baseline；
- PR #32 保持 Draft，没有错误 Merge；
- Internal Architecture / Technology / Detailed Design / WBS 继续 HOLD；
- 没有因为已有 Architecture Draft 而越过 Human Gate。

### 7.2 需要修正

- #82 当前不能再写 `Requirements V1 = PASS CANDIDATE` 作为顶层结果；
- #81 不能进入 Human Product Gate，必须等待 Requirement REWORK；
- PR #32 应继续 Draft；
- Architecture #31 继续 HOLD；
- 不需要 Human Decision，因为以上问题都属于 Owner 可以直接修复的治理与事实建模问题。

---

# 第二部分：完成工作总评

## 8. ADS Gate 结论

### Understanding

PASS。

需求层、产品层、Desktop-first、Owner/Executor/Human、真实 Delivery 等方向已经理解正确。

### Coverage

REWORK。

产品内容覆盖较完整，但 Requirement metadata / provenance coverage 不完整。

### Coherence

REWORK。

主要问题是 Candidate / Accepted 与 Baseline 命名、顶层 Gate vocabulary、mixed priority。

### Reality

PASS（产品级）。

Huayan Feature 与 HyRemoteView Diagnosis 已用于产品模型验证，但尚不是实现 Evidence。

### Evidence / Provenance

REWORK。

L0 Requirement Evidence 尚未形成 durable exact provenance ledger。

### Verifiability

REWORK。

没有 deterministic requirement/traceability validator evidence。

### Actionability

REWORK。

在 source/status/acceptance/priority 规范化前，不应恢复 Architecture。

### 综合顶层 Gate

> **REWORK**

该 REWORK 不意味着产品方向失败。

它意味着：已经产出的 PRD、V2、Traceability 是有效 Candidate Artifact，但还没有满足 ADS 对正式 Requirement Baseline 和进入 Human Gate 的治理要求。

---

# 第三部分：对“下一步工作”的审查

## 9. 原计划下一步

原计划是：

> 直接进行 `Product Requirements V1 + Product Design V2` Human 联合 Review，然后若通过就恢复 Internal Architecture。

### ADS 审查结果

**不准入。**

原因：

- Requirement Evidence provenance 未闭合；
- 每条正式 Requirement 的 lifecycle/status/acceptance contract 不完整；
- 未完成 deterministic coverage validation；
- 顶层 Gate vocabulary 尚未纠正。

因此原计划不满足 Task Admission。

---

## 10. 修正后的下一步：Requirement Baseline Governance REWORK

下一步必须是一个有界 REWORK，而不是继续扩展产品内容。

### Scope

只修以下内容：

1. Requirement Evidence Ledger；
2. Requirement metadata normalization；
3. Accepted / Candidate / Superseded 分离；
4. Priority normalization；
5. Traceability version binding；
6. deterministic validator；
7. 重新执行 Semantic Review；
8. 同步 #81 / #82 / PR #32 状态。

### Forbidden Scope

本轮禁止：

- 新增产品能力；
- 恢复 Internal Architecture；
- 技术选型；
- Implementation WBS；
- 因为修文档顺手改产品方向；
- 把旧 Architecture Candidate 提升为 Accepted。

### Required Validation

至少需要机器可复现验证：

- Requirement ID 唯一；
- 所有 P0 Requirement 有 Source/Provenance；
- 所有 P0 Requirement 有 lifecycle state；
- 所有 P0 Requirement 有 Acceptance Semantic；
- Priority 只能使用 canonical values；
- 每个 P0 Requirement 在 Traceability 中有 current Product Design mapping；
- Traceability 不引用 superseded baseline；
- 所有 HOLD/CANDIDATE downstream 状态没有被误标 Accepted；
- Product Design V2 与 current Requirement Baseline version binding 一致。

### Required Evidence

- validator 输出；
- exact changed files；
- current Requirement count / P0 count；
- unmapped count = 0；
- missing provenance count = 0；
- missing acceptance count = 0；
- duplicate ID count = 0；
- invalid priority count = 0；
- stale mapping count = 0；
- Owner Semantic Review 结论。

### Stop Conditions

只有两种：

1. Owner 无法在现有 Human 决策下判断某条 Requirement 是否应该 Accepted / Candidate；此时形成明确 `HUMAN_DECISION`；
2. REWORK 完成，Owner Review `PASS`，再提交 Human 做 Requirements + Product Design 联合 Acceptance。

普通文档冲突、编号错误、缺失 provenance、validator 失败都不请求 Human。

---

## 11. 修正后的阶段顺序

`Requirement Evidence Capture`
→ `Requirement Baseline REWORK`
→ `Deterministic Validation`
→ `Owner Semantic Review`
→ **`PASS / REWORK / HUMAN_DECISION`**
→ `Human Requirements + Product Design Acceptance`
→ `Internal Architecture`
→ `Technical Detailed Design`
→ `Technology / Implementation`
→ `Validation / Evidence`
→ `Acceptance`

当前停留在：

> **Requirement Baseline Governance REWORK**

Internal Architecture 继续 HOLD。
