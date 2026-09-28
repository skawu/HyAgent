# HyAgent Technology Validation Plan V3

> 状态：**CURRENT ACCEPTED TECHNOLOGY PROOF PLAN / PHASE 0 ACTIVE**  
> 上游：`technology-selection-v3.md` — Human PASS  
> 基础：V2 TP-01..TP-20 全部保留；本文件定义 V3 必须增加/修订的 Proof。  
> Validation Policy：`HRE-20260928-027` — **LOCAL BUILD/TEST DEFAULT; WORKFLOW OPT-IN ONLY**

## 1. V2 Proof 继承规则

TP-01..TP-20 不因版本升级自动失效。

分类：

- 仍未执行：继续保留；
- 已有实现但缺 Execution Evidence：保留为 pending；
- 已有真实 Evidence：在 V3 applicability review 后复用；
- 与 V3 新契约有关：增加 delta assertions，不重写历史 Evidence。

任何 hard blocker FAIL：

`Evidence → Technology REWORK → 更新选型/方案 → 重做相关 Proof`

禁止通过降低 Product V5 / Architecture V3 / Detailed Design V2 语义让 Proof 通过。

默认 Machine Validation 通过本地构建/测试产生 Evidence。workflow/CI/runner 不是默认 Proof 前置条件；只有 Human 明确要求 workflow，并先完成 pipeline job 设计后，才可把 WORKFLOW 作为 authorized execution transport。

## 2. V2 Proof 必须修订的项目

### TP-02 Desktop ↔ Runtime IPC / Packaging

增加：

- managed runtime identity；
- Resource Governor control/status channel；
- UI close/background execution state；
- managed vs external process/resource attribution；
- Provider Runtime 不被误计入 HyAgent Core；
- version mismatch 时 Goal/facts 不丢失。

### TP-03 SQLite Semantic Fact Repository

增加：

- Goal Contract revision；
- Requirement Realization relation；
- Admission Decision；
- Blocking Boundary / Allowed Work Set；
- Drift Assessment；
- Deferred Work；
- Engineering Solution records；
- Managed Resource / Resource Attribution；
- Provider Runtime Binding；
- Feedback Impact Reconciliation；
- migration / snapshot / crash recovery 覆盖上述新增事实。

### TP-04 Provider Capability Router

增加：

- Provider Runtime Binding；
- runtime/lifecycle/resource owner 独立于 endpoint location；
- localhost endpoint 不自动变成 HyAgent-managed；
- model switch 不改变 Goal identity / responsibility facts。

### TP-06 MCP

升级：

- official Go SDK；
- protocol negotiation；
- 2026-07-28 path；
- stateless lifecycle；
- legacy compatibility；
- 不依赖 deprecated roots / sampling / logging 作为 core；
- Streamable HTTP / stdio failure behavior。

### TP-10 A2A

更新：

- 使用 current official Go SDK；
- A2A 1.0 interoperability；
- Task/Artifact/Agent Card → HyAgent Work/Execution/Evidence mapping；
- external task state 不覆盖 Goal truth；
- 仍保持 optional，不作为 MVS hard dependency。

### TP-11 Native Agent Loop

增加 deterministic Goal Guard：

- proposal != authorization；
- admission fail-closed；
- drift freeze；
- replan；
- model/session restart 后 guard state 可恢复。

### TP-12 Durability

增加：

- Goal Contract 与 guard transition crash/restart；
- blocker / allowed-work recovery；
- no hidden session state dependency；
- 仍先验证 SQLite state machine，再判断 Temporal threshold。

## 3. V3 新增 Proof

### TP-21 Goal Contract / Admission / Drift Guard

场景：

1. Goal 有明确 in-scope/out-of-scope；
2. Executor 提出 scope 外但“看起来有价值”的工作；
3. Admission 必须返回 DEFER，而不是执行；
4. 当前 Goal 发生 evidence drift；
5. 系统 freeze expansion；
6. Owner replan；
7. 满足恢复条件后 resume；
8. model 提议把 WORKFLOW 自动设为 required validation path，但没有 Human explicit authority。

PASS：

- mutation 前有 durable Admission Decision；
- 不能靠 prompt 遵守；
- crash/restart 后 guard 状态一致；
- Human 只在 Authority 缺失时介入；
- 未经 Human 授权的 WORKFLOW binding 不得成为 required path。

### TP-22 Blocking Boundary / Allowed Work Set / Deferred Work

构造一个关键 Evidence blocker，同时存在三类工作：

- 依赖 blocker；
- 与 blocker 无关且仍贡献 Goal；
- 有价值但 out-of-scope。

再构造 validation transport 场景：WORKFLOW unavailable，但已授权 LOCAL 可以产生等价 required Evidence。

PASS：

- 第一类 BLOCK；
- 第二类继续；
- 第三类进入 Deferred Work；
- 不出现“一个 blocker 全系统停机”或“绕过 blocker 假装完成”；
- WORKFLOW unavailable 不得制造 false global blocker，LOCAL 路径继续 ALLOWED。

### TP-23 Requirement Realization

选择至少 3 条 P0 Requirement：

- 一条 deterministic enforcement；
- 一条 Owner review；
- 一条 runtime Evidence validation。

PASS：每条均能查询到：

`Requirement → mechanism → Evidence → Validation → Acceptance`

且实现 commit 本身不能伪装成 requirement realization。

`HRE-20260928-027` 作为候选 runtime Evidence validation proof：必须能区分 Evidence Requirement 与 Execution Transport Binding，并查询默认 LOCAL / WORKFLOW Human Authority。

### TP-24 Responsibility / Resource Attribution

场景：

- HyAgent 启动 browser/tool child process；
- 用户自行启动 localhost model runtime；
- HyAgent 调用两者。

PASS：

- child tool 可标记 HyAgent-managed lifecycle/resource；
- localhost model runtime 保持 external responsibility；
- `calls` / `localhost` 不推导 ownership；
- UNKNOWN responsibility 不被 LLM 自动补齐。

### TP-25 Provider Runtime Binding

至少验证：

- cloud provider；
- enterprise gateway；
- localhost/private endpoint。

PASS：三者都可统一 capability routing，但 runtime owner/lifecycle/resource owner 分别保留真实边界；endpoint location 不改变责任。

### TP-26 Engineering Solution / Feedback Impact

Part A — Solution：

- 同一 Goal 形成两个 Engineering Solution Candidate；
- 记录 constraints/evaluation/evidence；
- 接受其中一个；
- Technology binding 只能绑定 accepted solution。

Part B — Feedback：

- Human 给出产品反馈；
- 先记录 Evidence；
- 生成 impact reconciliation；
- 若影响 Product scope，必须返回对应 Authority；
- 不允许 feedback event 直接改 technology/current requirement。

## 4. Current Phase 0 Execution Rule

Human Technology Gate 已 PASS。Phase 0 现在按 WBS V2 执行 TP-01..TP-26。

优先 hard blockers：

- TP-03 Semantic Fact Repository；
- TP-21 Goal Guard；
- TP-22 Blocking / Allowed Work；
- TP-23 Requirement Realization；
- TP-24 Responsibility / Resource Attribution；
- TP-04/25 Provider boundary；
- TP-06/07 MCP governance；
- TP-02 Desktop runtime/resource packaging；
- TP-20 Qt license/readiness。

当前主链不依赖 workflow runner。#87 的真实 Go Execution Evidence 必须在本地目标工作树产生；workflow 状态不参与当前 PASS/FAIL。

## 5. Existing #87 Mapping

#87 / PR #94 可以作为 TP-03 与 TP-24 的部分实现 Evidence，当前 WBS V2 分类为 **REUSE + EXTEND + REVALIDATE**：

- existing code/history 保留；
- existing historical CI/workflow Evidence 不作为当前验收依赖；
- PR head actual schemaVersion = 11；
- 现在先本地真实执行现有 V11 tests；
- PASS 后只做 V3 必需的最小 persistence delta；
- Goal Guard / Requirement Realization / Responsibility-Resource 分别由 #100 / #101 / #93 承接，禁止继续把整个 Governance Kernel 塞进 #87。
