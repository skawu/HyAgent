# HyAgent Technology Selection V3 — Current Accepted Baseline

> 状态：**HUMAN PASS / CURRENT ACCEPTED TECHNOLOGY BASELINE**  
> Human Decision：`.agents/decisions/technology/HYDEC-20260928-006-human-technology-selection-gate-pass-v3.md`  
> 上游产品：Requirements V4 / Product Design V5 — PASS  
> 上游架构：Internal Architecture V3 — PASS  
> 上游详细设计：Detailed Design V2 — PASS  
> 历史技术基线：Technology Selection V2 — Human PASS / historical accepted  
> Delta：`technology-selection-v3-delta-impact-analysis.md`  
> External Refresh：`technology-ecosystem-refresh-20260928.md`  
> Implementation WBS：**DELTA REPLAN AUTHORIZED**

## 1. V3 技术原则

1. **复用机制，自有语义。**
2. **Goal 守护必须由 durable facts + deterministic guard + semantic review + Evidence 共同实现，不是 prompt 技巧。**
3. **关联不等于责任；部署位置不等于生命周期/资源 ownership。**
4. **外部 SDK / Framework / Protocol 可以提供机制，但不能获得 Product / Goal / Authority / Acceptance ownership。**
5. **技术选型必须服务已形成的 Engineering Solution，而不是反过来让框架定义需求。**
6. **历史实现是 Evidence，不是 current authorization。**

## 2. Current Accepted Stack

```text
HyAgent Independent Workbench (V1)
Web UI / local desktop host: technology evaluation PENDING (`HYDEC-20261010-001`)
        │
        │ Protobuf + gRPC local typed contract
        ▼
hyagentd — Go 1.27.x
        │
        ├─ Semantic Fact Repository
        │  SQLite + WAL + FTS5 + content-addressed objects
        │
        ├─ Goal / ADS Governance Kernel
        │  Goal Contract
        │  Requirement Realization
        │  Admission / Drift Guard
        │  Blocking / Allowed Work Set
        │  Deferred Work
        │
        ├─ Execution / Resource Supervisor
        │  Authorized Action
        │  managed process/resource registry
        │  resource attribution
        │
        ├─ Model / Tool Integration
        │  official Provider Go SDKs
        │  official MCP Go SDK
        │  optional A2A external-agent adapter
        │
        └─ Local sync / Evidence / Acceptance / Capability

Existing IDE / Toolchain
Git + worktree + LSP + DAP + Playwright

Team / Enterprise
Go modular monolith + PostgreSQL + optional S3-compatible payload
OIDC/OAuth2 + OpenTelemetry
Vue 3 + TypeScript Web projection

Capability Distribution
OCI / ORAS + Sigstore / Cosign
```

## 3. Independent Workbench V1 — CLIENT TECHNOLOGY RE-EVALUATION

**Human 产品边界已确定，UI 技术尚未选型：** 独立可安装的 AI 工程工作台，人工源代码阅读/编辑在外部 IDE 中完成，V1 不内嵌编辑器/Debugger/VS Code Fork，也不需要自行开发 IDE 插件（`HRE-20261010-001` / `HYDEC-20261010-001`）。原先 Qt 6.8 LTS + C++20 + Qt Quick/QML 绑定在 **V1 客户端部分已被覆盖，不能继续作为新 UI 实现授权**。允许在独立工作台的 Web UI/桌面宿主候选中按产品任务、安装/IPC/资源、脱机、安全和分发许可证证据选择，不预设 Vue/React/Tauri/Electron/Wails。以下 Desktop 职责保持，专属 IDE 功能移交外部编辑器。

Desktop 负责：

- Product / Goal / progress / decision / delivery 工作台；
- Human Attention；
- 当前事实和 explainability projection；
- 工程结果/变更摘要/测试与日志的只读投影；可打开用户选择的外部 IDE，但内置人工代码编辑/查看和 IDE 插件均不作为 V1 交付前置条件；
- managed runtime 状态展示。

Desktop 不负责：

- 自研完整代码编辑器；
- 通用 debugger / language server；
- canonical fact storage；
- 模型推理 Runtime。

## 4. `hyagentd`

保留 Go 1.27 line，实施时 pin 到受支持的 1.27.x patch。

`hyagentd` 是本地 Delivery / Governance Runtime，承载：

- canonical local facts；
- Goal Stewardship；
- ADS Governance；
- Authority / Policy evaluation；
- deterministic Goal Guard；
- Execution orchestration；
- Evidence / Acceptance；
- Model / MCP / Tool integration；
- Capability / Experience；
- local/team semantic sync client；
- HyAgent-owned process/resource supervision。

不把每个 Owner/Executor/Goal 映射成独立 OS 进程。

## 5. Semantic Fact Repository

保留 SQLite + WAL + FTS5 + content-addressed payload。

V3 至少支持这些 durable semantic families：

- Raw Evidence / Analysis / Current Requirement；
- Product / Capability / Constraint / Baseline；
- Goal / Goal Contract / Outcome；
- Work Package / Action / Execution；
- Relationship Fact / Responsibility Fact；
- Requirement Realization；
- Admission Decision；
- Blocking Boundary / Allowed Work Set；
- Goal Drift Assessment / Guard transition；
- Deferred Work Candidate；
- Engineering Solution Candidate / Evaluation / Accepted Solution；
- Resource Attribution / Managed Resource；
- Provider Runtime Binding；
- Feedback Impact Reconciliation；
- Evidence / Validation / Review / Acceptance；
- Experience / Capability / Authority / Shared Truth metadata。

不因对象增加改用图数据库。只有真实查询/一致性/规模 Evidence 证明 SQLite relational model 不足时才重新选型。

## 6. Goal Guard

V3 新增明确技术边界：

```text
Proposed Work / Action
        ↓
Goal Contract + Current Requirements + Authority + Blockers
        ↓
Admission Decision
        ├─ ALLOW
        ├─ DEFER
        ├─ BLOCK
        └─ HUMAN AUTHORITY REQUIRED
        ↓
Authorized Action
        ↓
Execution / Evidence
        ↓
Drift Assessment
        ├─ continue
        ├─ freeze expansion
        ├─ replan
        └─ escalate only when authority is missing
```

模型可以生成 proposal、analysis、candidate replan，但不能绕过 Admission 直接产生 authorized mutation。

## 7. Requirement Realization

使用现有 relational fact/edge 模型建立可查询链路：

`Current Requirement → enforcement/review → Evidence → Validation Claim → Engineering Acceptance → Human Product Acceptance`

Requirement Realization 不是单独工作流引擎，也不是测试用例表的别名。

## 8. Relationship / Responsibility

责任必须是显式事实。

技术层至少区分：

- relation；
- ownership；
- lifecycle responsibility；
- resource responsibility；
- packaging responsibility；
- authority responsibility。

`UNKNOWN` 是合法状态；禁止由 `calls / connects_to / runs_on / localhost / integrated_with` 推断 responsibility。

## 9. Desktop Host Runtime / Resource Supervisor

保留 `desktop-install-runtime-resource-budget-v1.md` 的主方向，并提升为 V3 current contract。

HyAgent 默认核心进程仍保持：

- Qt Desktop；
- `hyagentd`。

按需启动的 HyAgent-managed tool/process 必须注册：

- principal/owner；
- purpose / Work Package；
- lifecycle policy；
- cancellation；
- cleanup/orphan strategy；
- CPU/RAM/disk attribution；
- concurrency budget。

Resource Governor 只治理 HyAgent 有责任且有控制权的资源。

## 10. Model Provider Runtime Boundary

保留 `model-provider-runtime-boundary-v1.md`。

默认：

- HyAgent 接入 Provider API；
- Provider Runtime owner != HyAgent；
- `localhost` 只是 endpoint location；
- 本地模型 Runtime 的模型权重、GPU、显存、升级、进程生命周期不进入 HyAgent Core responsibility。

只有显式产品能力将某 Runtime 纳入 HyAgent-managed service 时，才产生新的 lifecycle/resource responsibility fact。

## 11. Provider SDK

继续 official SDK first：

- OpenAI official Go SDK；
- Anthropic official Go SDK；
- Google Gen AI Go SDK；
- Local/private/OpenAI-compatible 通过独立 adapter + capability probe。

内部 contract 按能力建模，不按厂商品牌硬编码角色。

Provider session/thread/cache 只能成为 integration state / evidence reference，不能成为 Goal canonical truth。

## 12. MCP

继续使用 official MCP Go SDK。

V3 要求：

- 支持协议版本 negotiation；
- Phase 0 验证 2026-07-28；
- 不把 deprecated roots / sampling / logging 作为 HyAgent 核心依赖；
- stdio / Streamable HTTP 按实际场景选择；
- 所有 mutation tool 仍经过 Authority / Policy / Admission / Evidence wrapper。

MCP server success != Engineering Acceptance。

## 13. A2A

A2A 保留为外部独立 Agent 互操作标准，状态：**OPTIONAL / NOT P0 CORE DEPENDENCY**。

官方 Go SDK maturity 已不再是主要阻碍，但是否默认启用仍需真实场景证明价值。

A2A Task / Artifact / Agent Card 通过 adapter 映射到 HyAgent Work/Execution/Evidence；不得覆盖 Goal identity、Authority 或 Acceptance。

## 14. Agent Framework / Durable Workflow

保持薄核心 + adapter：

- Native Go Executor：主路径；
- OpenAI Agents / Google ADK / Microsoft Agent Framework / LangGraph：可选 worker / adapter / design reference；
- Temporal：只有 Remote Runner / Team 长时 durable workflow 达到真实阈值后再引入。

Goal Guard、Admission、Drift、Authority 不委托给外部 framework session state。

## 15. IDE / Engineering Tools

继续复用：

- system Git + worktree；
- LSP；
- DAP；
- Playwright；
- external IDE / VS Code companion。

HyAgent 自有的是 Goal/Authority/Evidence linkage，而不是重造通用 IDE 工具。

## 16. Team / Enterprise

保留：

- Go modular monolith；
- PostgreSQL；
- optional S3-compatible payload；
- OIDC/OAuth2；
- OpenTelemetry；
- Vue 3 + TypeScript Web；
- OCI container packaging；
- Kubernetes optional。

同步仍是 Semantic Change / accepted Shared Truth，不是 SQLite/PostgreSQL replication 或 last-write-wins。

V3 新事实进入 shared truth 时继续遵守 payload/reference separation。

## 17. Capability Distribution

保留 OCI / ORAS + Sigstore / Cosign。

`.hycap` 只允许作为 offline UX wrapper，不形成第二套 manifest/signature semantics。

## 18. Engineering Solution Formation

V3 技术实现必须支持“先方案、后选型”：

```text
Problem / Goal
→ constraints
→ solution candidates
→ comparison / evidence
→ accepted engineering solution
→ technology binding
→ implementation
```

这套记录继续进入 semantic fact model，不新建平行 truth store。

## 19. Feedback-driven Evolution

用户反馈：

`Feedback Evidence → Impact Reconciliation → affected baseline level → Authority → accepted change`

不得由 telemetry / comment / Agent summary 直接修改 Product/Technology current truth。

## 20. Implementation Re-entry Rule

Human Technology Gate 已 PASS，但不直接“恢复旧 WBS”。

必须先对每个已有 implementation item 分类：

- REUSE AS-IS；
- REUSE + EXTEND；
- REWORK；
- RETIRE；
- DEFER。

#87 / PR #94 当前预判：**REUSE + REVALIDATE + EXTEND**，最终以 Implementation WBS V2 delta review 为准。

## 21. Accepted Conclusion

**PASS / CURRENT ACCEPTED TECHNOLOGY BASELINE。**

Human 已选择 1 / PASS 的历史完整技术基线仍可追溯。**其 V1 Desktop Qt 绑定已被 2026-10-10 新 Human 产品形态决策局部 supersede；当前客户端 UI/宿主尚未重新接受，不能引用旧 Qt 绑定推进开发。** Go/SQLite/gRPC/SDK/semantic-sync 的权限与运行时约束保持已接受状态，最终独立工作台技术栈须在 TP-02/24 对应的本地 PoC 后得到正式绑定。

Implementation 已获准进入 WBS delta replan；任何已有代码仍需按新 baseline 重新计算 execution authorization 与 Evidence Gate。