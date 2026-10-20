# HyAgent Implementation WBS V2

> 状态：**CURRENT IMPLEMENTATION PLAN / OWNER PASS**  
> 上游：Product V5 / Architecture V3 / Detailed Design V2 / Technology Selection V3 — PASS  
> Delta：`implementation-wbs-v2-delta-impact-analysis.md`  
> 技术验证：`../technology/technology-validation-plan-v3.md` — TP-01..TP-26  
> 历史：`implementation-wbs-v1.md` 保留 historical provenance

## 1. 执行原则

WBS V2 不以“更多任务”为目标，而以建立最小、可验证、不会跑偏的执行主干为目标。

稳定执行链：

```text
Goal Contract
→ Allowed Work Set
→ Authorized Work
→ Execution
→ Evidence
→ Validation
→ Acceptance
→ Replan / Next Work
```

禁止：

- 以聊天中的“继续”替代 execution authorization；
- 以代码提交替代 Engineering Acceptance；
- 以 Tool/MCP success 替代 Goal completion；
- 在 blocker 下无限扩大静态 Review；
- 由 localhost / calls / integration 自动推导 ownership/responsibility；
- 默认依赖 GitHub Actions / GitLab CI / runner / workflow 作为构建测试或验收前置条件。

### 默认验证路径

依据 Human Evidence `HRE-20260928-027`：

- 本地构建 + 本地测试是默认 Machine Validation；
- workflow/CI 不是默认 Gate，也不得因 runner 缺失冻结主线；
- 只有 Human 明确提出使用 workflow 流水线时，才先与 Human 沟通流水线目标、job、环境、Evidence 与 Gate，再启用该路径；
- Local PASS 仍只是 Machine Evidence，不替代语义验证、Requirement Realization、Owner Review、Human Authority 或 Engineering Acceptance；
- 每条验证命令的结果判定遵循 `AGENTS.md` § Validation execution policy / Validation command result truthfulness（command resolution → process invocation → exit-code validation → stdout/stderr capture → semantic assertion）；禁止从输出为空推导 PASS，禁止把 `TOOL_NOT_FOUND` / `COMMAND_FAILED` 降级为普通断言失败。

## 2. Phase 0A — Governance + Semantic Runtime Hard Blockers

### P0A-00 Local Execution Readiness（执行就绪前置 + ADS 拥有的执行契约）

**所有权边界（Issue #108）**：

```text
environment prerequisite != HyAgent-owned product subsystem
related to execution != owned by HyAgent
required by current work != HyAgent product capability
```

- **ADS 拥有**：本地执行与 Evidence 契约 —— 什么算作可信执行 Evidence、命令结果如何判定与分类、失败如何 fail-closed。canonical 定义见 `AGENTS.md` § Validation execution policy / Validation command result truthfulness（Issue #105），实现与符合性证据见 Issue #104。
- **ADS/HyAgent 不拥有**：宿主/项目所需外部工具链的安装、provisioning、包管理、下载与 cache。项目 toolchain 是否存在属于**环境前置条件**（可由项目或 Executor 用外部/本地 provisioning 机制满足），其存在不自动产生 ADS/HyAgent 产品子系统。
- ADS 对项目 toolchain 的角色是**观察与记录**，不是提供：见 `docs/architecture/project-intelligence-and-freshness.md` §2.3 与 ownership 表（`compiler version` → `observed + version-bound`）。

环境前置条件的实际获取方式（环境修复）只作为 Execution Evidence 的 provenance，不构成 ADS Core 能力；因此 #103 已按此边界 **RETIRED / NOT PLANNED**。本项不得被实现为通用 toolchain manager / bootstrap / 包管理器 / cache 服务。

默认执行位置：Executor/开发机本地工作树。不得为了普通 build/test Evidence 等待 workflow runner。

PASS：在目标分支/HEAD 上真实执行 dependency restore、gofmt check、`go test ./... -count=1 -v`，并记录 OS/toolchain/HEAD/command/result。需要平台特定验证时，在对应本地目标平台执行并归档 Evidence。

每条命令的结果必须按 canonical 规则判定（`AGENTS.md` § Validation execution policy / Validation command result truthfulness）：`binary resolved ∧ process started ∧ exit status accepted ∧ semantic assertion satisfied` 才允许 PASS；`TOOL_NOT_FOUND` / `COMMAND_FAILED` / `ASSERTION_FAILED` 必须保持可区分，且不得从输出为空推导 PASS。

历史 #95 仅记录此前 workflow runner 不可用事实；按 Human 决策已退休，不再阻断主链。

### P0A-01 Semantic Fact Repository V3 Base

Issue：#87 / PR #110（原 PR #94 已 superseded 关闭，见 #109）

分类：REUSE + EXTEND + REVALIDATE。

对应：TP-03，兼顾 TP-24 的底层 responsibility persistence。

先以本地真实执行验证现有 V11 factstore，再只做 V3 必需的最小 persistence delta。Goal Guard runtime 不塞入 factstore。

PASS：现有 migration/crash/provenance/current-truth/responsibility/snapshot/object tests 在本地真实执行 PASS；V3 semantic families 能以明确 contract 持久化、恢复和追踪。

### P0A-02 Goal Guard / Admission / Drift / Blocking

Issue：#100。

对应：TP-21 / TP-22。

能力：

- Goal Contract revision；
- Work/Action Admission；
- ALLOW / DEFER / BLOCK / HUMAN AUTHORITY REQUIRED；
- Blocking Boundary；
- Allowed Work Set；
- Drift Assessment；
- freeze expansion → replan → resume；
- Deferred Work Candidate；
- crash/restart recovery。

PASS：out-of-scope valuable work 被 DEFER；blocker 只阻断依赖项；mutation 前存在 durable Admission Decision；Human 不成为普通 continue 按钮。

### P0A-03 Requirement Realization Index

Issue：#101。

对应：TP-23。

必须可查询：

`Requirement → mechanism → Evidence → Validation → Acceptance`

至少覆盖 deterministic enforcement / Owner review / runtime Evidence validation 三类 Requirement。

### P0A-04 Responsibility / Resource Attribution

Issue：#93。

对应：TP-24。

在现有 RelationFact / ResponsibilityFact 上实现：

- Responsibility Write Validator；
- Projection Guard；
- managed resource / resource owner；
- lifecycle/packaging/failure/data/authority boundary；
- cross-artifact consistency；
- metamorphic tests。

### P0A-05 Native Agent Loop + Guard Integration

Issue：#88。

对应：TP-11 / TP-12 部分。

V1 能力保留，并新增：

- proposal != authorization；
- 每次 mutation/tool action 前调用 Admission；
- blocker/allowed-work aware execution；
- model/session restart 不丢 Goal Guard state；
- Result/Evidence 不自我升级为 Acceptance。

### P0A-06 Provider Router + Runtime Binding

Issue：#89。

对应：TP-04 / TP-25。

至少覆盖 cloud / enterprise gateway / localhost-private endpoint；能力路由统一，但 runtime/lifecycle/resource owner 独立保存。

### P0A-07 MCP Interop + Protocol Refresh

Issue：#90。

对应：TP-06；后续治理包裹对应 TP-07。

必须覆盖 official Go SDK、2026-07-28 negotiation/stateless path、stdio/Streamable HTTP；deprecated roots/sampling/logging 不作为 core dependency。

### P0A-08 Independent Workbench ↔ Runtime + Resource Governor (V1)

Issue：#91。

对应：TP-02 / TP-24 部分。

**Current Human V1 product form:** independent AI workbench, **no embedded human source editor/IDE**. Human reads/edits/debugs source in a separate user-selected application, while Executors continue authorized file/Git/build/test mutations. Retain existing Go Runtime/proto IPC and owned-resource responsibilities. Besides IPC/packaging, implement managed resource registry, resource attribution, background execution visibility, concurrency/resource governor. **Qt-specific Client/QtGrpc implementation is superseded and not authorized for new work.** Human `HYDEC-20261010-002` now ACCEPTS **Vue 3/TypeScript/Vite/Router/Pinia/Element Plus + Wails v2 stable Go host + separately supervised Go hyagentd over restricted gRPC**; first deliver a real, small Windows end-to-end business+perf vertical slice of this stack, then incrementally implement V1 without another routine technology election. All actual dependencies need commercially compatible OSS audit. IDE plugin, integrated code view/editor, Fork and embedded debugging are NOT V1 acceptance tasks. The V1 slice must also prove that external-IDE Human edits in the shared workspace are detected as changes, not misattributed as Agent effects or silently overwritten by Agent activity; use existing #88 Goal Guard/drift/worktree contracts.

### P0A-09 Qt License / LTS / Supply Chain

Issue：#92。

对应：TP-20。

Human 2026-10-09 已明确 **禁止 Qt Commercial；若交付物包含 Qt，则只能采用可合规商业使用的 Qt OSS LGPLv3 路线**（`HRE-20261009-001` / `HYDEC-20261009-001` supersedes 2026-09-28 Commercial choice）。TP-20 需真实 Qt 开源 Kit 来源、Qt 模块及插件许可证、动态替换/relink、Qt 对应源代码/修改、SBOM/notice、社区 patch intake 和公司合规审核；Qt GRPC 为 GPLv3-only，闭源 Desktop 禁用并改 upstream gRPC C++/Protobuf。旧许可选择仅保留为历史 Evidence。

## 3. Phase 0B — Product Workbench / IDE / MCP Governance

保留 WBS V1 的：

- Product Workbench → external IDE basic handoff — TP-01 applies only to optional launch/open-project identity; full embedded editor/VS Code extension/deep IDE Bridge DEFERRED pending real user demand and new Human decision (`HYDEC-20261010-001`)；
- MCP Governance Wrapper — TP-07；
- HyAgent as MCP Server — TP-09；
- Git / worktree / LSP / DAP reuse — TP-13。

新增要求：所有 mutation path 必须经过 P0A Goal Guard / Authority / Evidence contracts。

## 4. Phase 0C — Qualification / Durability / Independent Validation

保留：

- Model Qualification — TP-05；
- Framework Adapter Boundary — TP-11；
- Local Durability / Temporal Threshold — TP-12；
- Playwright Validation — TP-14；
- Provider-managed vs HyAgent-managed MCP — TP-08。

新增：

### P0C-06 Engineering Solution / Feedback Impact Reconciliation

Issue：#102。

对应：TP-26。

验证 Solution Candidate → Evaluation → Accepted Solution → Technology Binding，以及 Feedback Evidence → Impact Reconciliation → Authority → accepted change。

## 5. MVS-01

单机 MVS 继续保持，但新增必须可见/可验证：

- 当前 Goal Contract；
- 当前 Allowed Work Set / blocker；
- scope drift / freeze / replan 状态；
- Requirement Realization；
- Human Attention 只显示真正需要 Human Authority 的事项；
- Responsibility/Resource projection 不混淆；
- current state 不依赖聊天上下文恢复。

## 6. Phase 0D — Team / Enterprise

保留 WBS V1 Team/Enterprise 路线：A2A、Semantic Sync、Team Server、OCI/ORAS、Sigstore/Cosign、offline wrapper。

V3 新 semantic facts 进入 Shared Truth 时必须保持 Authority / provenance / conflict / payload-reference separation。

## 7. Current Dependency Graph

```text
P0A-00 Local Execution Readiness
   ↓
P0A-01 #87 Factstore
   ├─────────────┐
   ↓             ↓
P0A-02 #100 Guard   P0A-04 #93 Responsibility/Resource
   ↓             │
P0A-03 #101 Req Realization
   ↓
P0A-05 #88 Agent Loop
   ↓
P0A-06 #89 Provider
   ↓
P0A-07 #90 MCP
   ↓
P0A-08 #91 Desktop/Runtime
   ↓
P0B/P0C → MVS
```

P0A-09 #92 的许可路线已决策，可继续并行准备 release-readiness Evidence。

本图只表达**技术依赖顺序**，不构成执行授权。技术依赖被清除（例如 #87 Engineering Acceptance）不等于对应任务已被准入或已被授权执行。

P0A-00 是"执行就绪前置 + ADS 拥有的执行/Evidence 契约"，**不是** HyAgent 拥有的 toolchain 子系统（Issue #108）：宿主工具链缺失是环境前置条件，不自动转化为 ADS/HyAgent 产品能力。

## 8. Current Blocker / Allowed Work Set (as-of 2026-10-09)

**Current accepted Stage Authority**: #86 Human Stage Gate A explicitly authorized HyAgent Product Runtime implementation. Prior `ADS-only / Product Implementation HOLD` state was a pre-authorization snapshot, retained at the end of this file only for audit; it cannot supersede the Human decision.

- P0A-01 #87 Factstore V11: ENGINEERING ACCEPTED / INTEGRATED, PR #118.
- P0A-02 #100 Goal Guard: ENGINEERING ACCEPTED / INTEGRATED, PR #120 / #122.
- P0A-03 #101 Requirement Realization: ENGINEERING ACCEPTED / INTEGRATED, PR #123.
- P0A-04 #93 Responsibility / Resource Attribution: ENGINEERING ACCEPTED / INTEGRATED, PR #124.
- P0A-05 #88 Native Agent Loop: **WBS V2 TP-11 / TP-12 planned minimum ENGINEERING ACCEPTED / INTEGRATED**, PR #125 merge `6e09f9c3775fd8b679560709199ab2f314e82db7`. Confirmed: proposal != authorization, Goal Guard admission/allowed-work/drift/replan, durable Result/Evidence, crash/restart and fail-closed non-repeat. **Not claimed**: positive Work no-op or action-specific UNCERTAIN recovery/retry authorization. These are unsupported and remain safely fenced.
- **DEFERRED, not hard blocker**: #130 positive Work No-op and uncertain effect reconciliation is a distinct authority-analysis candidate. No accepted P0A-05 / TP-11 / TP-12 scope or dependency graph makes it a prerequisite for #89. Reassess only when a real admitted scenario proves a need and authority exists.
- **P0A-06 #89 Provider Capability Router + Runtime Binding — ENGINEERING ACCEPTED / INTEGRATED / CLOSED** (TP-04/25; PR #133 merged at `9eae4a21027305bc2643b5b6cc9ca9da4d98c31c`). Three provider classes with bounded verified capabilities, explicit ownership and LOCAL_ONLY HTTPS/egress proofs. Other SDK adapters and production secret store are NOT claimed.
- **P0A-07 #90 MCP Interop + Protocol Refresh — ENGINEERING ACCEPTED / INTEGRATED / CLOSED**: TP-06, official MCP Go SDK v1.8.0 stdio/Streamable HTTP 2026-07-28 + legacy, bounded admission/ownership/network/args digest evidence. PR #135 merged `ed8a9829fbca045f59dca6bf18eacc54ba16b302` after Owner source review. **CURRENT PRODUCT WORK P0A-08 #91 Independent Workbench ↔ Runtime + Resource Governor — R3 MACHINE-VERIFIED / NOT ENGINEERING ACCEPTED**, TP-02/24; PR #137 (Go `hyagentd`, OPEN) and PR #142 (Vue 3 + Wails v2 Workbench, DRAFT) are built and locally measured on 2026-10-19: build/vet/test/race, real two-window viewer lease, user-scope offline installer, per-PID profile. Open gates: performance budget (connected idle 583.6 MB / 2.19 % of one core over 5 min), `#92` licence text, 8 h, 4C/8GB, WebView2-absent install. Qt-only client build no longer authorized; Qt OSS provenance is only relevant if that dependency actually ships. #102 is later Phase 0C.
- **PARALLEL ADS SELF-HOSTING GOVERNANCE**: #126 (Human HRE-20261008-001/002/003) owns AI-development scratch directory / lifecycle / safe cleanup. D0 design accepted as design-only; **D1 enforcement implemented and locally proven on 2026-10-20** (`internal/adsscratch`, execution contract v2 scratch binding/report, validator rules, `hyagentctl` wiring incl. `run --scratch` on the primary execution path with bind + postflight + registered run record, and an integration test) without Engineering Acceptance; **D2 physical cleanup of historical assets executed on 2026-10-20 under Human `HRE-20261020-001`** — zero residual ADS-scratch assets in the workspace, `ADSScratchStatus=CLEAN` on the scratch dimension. #126 as a whole still awaits Owner Review and Human Authority closure. It must not mutate WBS product dependency arrows, introduce a generic file manager/toolchain subsystem, or race with an active local execution.

- **DESKTOP WORKBENCH V1 (frontend + backend, Wails + Vue)**: per `HYDEC-20261010-002` (V1 client stack Vue 3 + TS + Vite + Element Plus + Wails v2 + separate `hyagentd` over local gRPC). Scaffolded on 2026-10-20 at `runtime/workbench/` (separate Go module; Wails host + Vue frontend) with the first bounded vertical slice: connect to `hyagentd`'s `Runtime` projection contract, render Goal/Work/Human-Attention + resource budget, graceful stop, live watch. **Verified to compile and link end-to-end** (`go build`, `npm run build`, `wails build`). It is a **read-only projection / control console** — the contract exposes no plan execution or acceptance. Build PASS is Machine Evidence only; not Engineering Accepted because the Windows **WebView2 runtime** is not installed on the build machine (window not launched), and #91 (PERF_HOLD/REWORK) + #92 (NSIS installer / WebView2 redistribution / license SBOM, NOT_RUN) remain open. Supporting change: added `runtime/hyagentd/pkg/runtimeclient` public client SDK so the desktop uses the contract without reaching into `internal` packages. See `docs/implementation/workbench-v1.md`.
- Local build/test remains the default; CI/workflow require Human opt-in. Machine PASS != Owner Acceptance. No artificial static-review work may replace real independent Workbench+Go Runtime IPC, process/packaging, resource-governor TP-02/24 evidence.

**Plan-conformance correction**: #86 Owner audit https://github.com/skawu/HyAgent/issues/86#issuecomment-6057360101. No change to WBS technical sequence, current Product / Architecture authority, Human Stage Gate A, or acceptance semantics; only outdated current-state projection and erroneously added cross-item blocker were corrected.

## 9. Stop Conditions

每个 Implementation Item 必须同时具备：

- bounded scope；
- upstream mapping；
- reproducible Evidence；
- explicit PASS/FAIL；
- blocker boundary；
- stop condition。

当 Evidence 缺失且没有新的 allowed action 时停止；当真实 Evidence 暴露缺陷时才扩大修复范围。

## 10. Current Entry (as-of 2026-10-10)

**Primary Product Runtime entry**: P0A-08 **#91 Independent Workbench ↔ Runtime + Resource Governor**. Human Technology `HYDEC-20261010-002` accepted Vue 3 / Wails v2 / separate hyagentd with function-first continuous performance measurement; no extra platform-selection Human decision. #90 P0A-07 TP-06 is ENGINEERING ACCEPTED / INTEGRATED (PR #135); #91 was actually dispatched to the local Windows Executor and delivered incomplete Go Runtime PR #137; Owner R1 fixes and the Human-approved **Vue 3 / Wails v2 non-editor** workbench with measurable real host/IPC/packaging **and correct functional projections** are still required before TP-02/24 can PASS. Local Executor shall complete the existing four independent Go Runtime R1 safety defects on PR #137 and then implement the **already accepted Vue 3 / Wails v2** standalone Workbench with typed local IPC, lifecycle/reconnect, real Resource Governor and Windows packaging/process/resource observations. Human source reading/editing stays in a separate IDE, and no embedded code editor/IDE plugin/Fork is permitted within V1. **Gate:** real Product/Goal/Agent/Attention/Evidence operation and safety PASS first; Phase-0 goals 5-min idle CPU <1%, entire Wails+WebView2+hyagentd <=512MB, cold-interactive <=3s on documented 4c/8GB Windows, 8-hour memory stability and 1/2/4 managed concurrency with real measurements. Failures are FUNCTIONAL_FAIL or PERF_REWORK, not fabricated PASS; do not shrink functionality, drop security, or hide sub-processes. No TP-07/TP-09 governance wrapper, generic model-runtime manager or CI scope expansion.

**Governance entry, separately bounded**: #126 ADS-owned scratch discipline may be implemented in a non-conflicting local execution window under its Human requirement; do not conflate source-control Git state with AI temporary asset hygiene. Keep scope minimal and deterministic; no second schema if existing execution contract can be safely extended.

**Deferred discovery**: #130 positive Work-specific No-op and uncertain-effect reconciliation remains a `DEFERRED_WORK_CANDIDATE`, **NOT** a #91 blocker. Neither feature is supported today. On a specific failing, admitted use case, link Evidence, evaluate missing accepted authority, and create a new bounded replan/decision; no invented gate/string or automatic retry.

**Stop conditions**: no Owner scope changes without accepted authority; no fake machine PASS; no unapproved local dispatch, concurrent workspace mutation or CI dependency. If all admitted allowed work is exhausted, report exact blocker rather than manufacturing Review/doc tasks.

## 11. Historical Execution-State Snapshots (audit only, superseded by Human Stage Gate A)

The texts below were previously headed “Current Blocker” and “Current Entry” **before** Human Stage Gate A. They are not current execution authorization and are preserved verbatim for traceability.

### Historical WBS V2 §8 — pre-authorization state

**Former heading: Current Blocker / Allowed Work Set**

#95 已 RETIRED（historical workflow runner blocker）。#87 已完成 Engineering Acceptance，当前状态为 `ENGINEERING ACCEPTED / INTEGRATED`：**factstore 技术阻塞已清除**。

**当前阶段：**ADS 自校验 / 确定性治理硬化 / 迁移与 Conformance 收口。HyAgent 产品实现（#100 Goal Guard、#93 Responsibility / Resource Attribution、#101 Requirement Realization）保持 `HOLD — PRODUCT IMPLEMENTATION NOT STARTED`。

必须保持的语义区分（Issue #107）：

```text
technical blocker cleared  !=  work admitted  !=  execution authorized
```

#87 通过只说明"技术阻塞已清除"，**不**自动准入或授权 #100 / #93 / #101。解除 HOLD 需要**独立的阶段授权**（Human 明确决定，或另行成立的 product-implementation phase authority），不由本 WBS 的依赖图、"#87 PASS"或聊天中的"继续"推导。

**BLOCKED / HOLD：**#100 / #93 / #101 及其下游 #88～#91 的产品运行时实现。

**ALLOWED / NEXT：**ADS 迁移/收口与 Conformance、治理级确定性硬化、#87 集成已收口（PR #118 已合并）。

不得因为 workflow 不可用而停止，也不得用静态 Review 替代缺失的本地执行 Evidence。

### Historical WBS V2 §10 — pre-authorization state

**Former heading: Current Entry**

当前阶段仍为 **ADS 自校验 / 确定性治理硬化 / 迁移与 Conformance 收口**。

#87 状态：`ENGINEERING ACCEPTED / INTEGRATED` —— 技术阻塞已清除，但**不构成对 #100 / #93 / #101 的准入或执行授权**。#100 Goal Guard、#93 Responsibility / Resource Attribution、#101 Requirement Realization 保持 `HOLD — PRODUCT IMPLEMENTATION NOT STARTED`。

当前执行入口：

1. ADS 迁移 / 收口与 Conformance 工作（阶段边界见 `docs/roadmap/ads-stage-scope-and-migration.md`）；
2. 治理层确定性收口：canonical 文本与执行语义（例如 #104 / #105 / #107）；
3. #87 集成已收口（PR #118 已合并），且不连带解除 #100 / #93 / #101 的 HOLD；
4. 进入 Phase 0A 产品运行时实现（#100 → #93 / #101 → #88 ...）需要**独立的阶段授权**；不得因为 #87 通过、依赖图箭头或"继续"指令而自动进入。

历史记录（保留 provenance）：#87 的本地验证入口为 `go mod download`、gofmt check、`go test ./... -count=1 -v`，逐条按 `AGENTS.md` § Validation execution policy / Validation command result truthfulness 判定（resolved / started / exit accepted / assertion satisfied）；该入口已真实执行并完成 Engineering Acceptance。

除非 Human 之后明确提出使用 workflow 流水线，否则本 WBS 不把 workflow/runner 作为验证或验收依赖。
