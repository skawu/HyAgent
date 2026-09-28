# HyAgent Technology Selection V2 — Ecosystem-aligned Baseline

> 状态：**CURRENT TECHNOLOGY CANDIDATE / PRE-HUMAN-GATE**  
> 上游 Product：Accepted Requirements V3 / Product Design V4 + Solution Formation Discipline Amendment  
> 上游 Architecture：Accepted Internal Architecture V2  
> 上游 Detailed Design：Accepted Detailed Design V1  
> Technology Method：`technology-selection-criteria-v2.md`  
> V1：`technology-selection-v1.md` 仅作为 inside-out 历史候选输入  
> Implementation WBS：HOLD

---

# 1. V2 选型方法

V2 同时使用两条证据链：

```text
Inside-out
Product / Architecture / Detailed Design
→ 技术必须满足什么

Outside-in
主流产品 / 开放标准 / 官方 SDK / 成熟 Framework
→ 哪些根本不应自研
```

最终每个能力做：

`REUSE / ADAPT / BUILD / RETIRE`

核心原则：

> **复用机制，自有语义。**
>
> **通用基础设施尽量复用/适配；只有 HyAgent 的 Product / Goal / Authority / ADS / Acceptance / Shared Truth / Experience Governance 主干自研。**

---

# 2. V2 总体技术结构

```text
┌──────────────────────────────────────────────────────────┐
│ HyAgent Desktop — Product Workbench                      │
│ Qt 6.8 LTS + C++20 + Qt Quick/QML                       │
│ Product / Goal / Progress / Decision / Delivery          │
│ Engineering drilldown / Evidence / IDE Bridge            │
└─────────────────────┬────────────────────────────────────┘
                      │ gRPC + Protobuf (local typed IPC)
                      ▼
┌──────────────────────────────────────────────────────────┐
│ hyagentd — Local Delivery Runtime                        │
│ Go 1.27                                                  │
│                                                          │
│ BUILD:                                                   │
│ Product/Goal semantic runtime + ADS + Authority wrapper  │
│ Evidence/Acceptance + Capability/Experience governance   │
│                                                          │
│ REUSE/ADAPT:                                             │
│ OpenAI/Anthropic/Gemini official Go SDK                  │
│ official MCP Go SDK                                      │
│ system Git / worktree                                    │
│ LSP / DAP / Playwright / OpenTelemetry                   │
│ optional Agent Runtime adapters                          │
│ optional A2A external-agent adapter                      │
│                                                          │
│ SQLite + FTS5 + content-addressed local payload          │
└──────────────┬───────────────────────┬───────────────────┘
               │                       │
               │ IDE Bridge            │ semantic sync
               ▼                       ▼
      Existing IDEs             Team / Enterprise Server
 VS Code / Cursor / ...         Go modular monolith
 LSP / DAP / Git                PostgreSQL + optional S3
                               OIDC + OpenTelemetry
                                      │
                                      ▼
                              Vue 3 + TypeScript Web
```

Capability distribution:

`HyAgent semantic manifest + OCI Artifact / ORAS + Sigstore/Cosign`

---

# 3. Desktop / IDE — BUILD Product Workbench，REUSE IDE

## 3.1 选择

正式 Desktop 首选：

- Qt 6.8 LTS；
- C++20；
- Qt Quick / QML；
- Qt Desktop 只承担 Product-centered Workbench，不重造完整 IDE。

## 3.2 外部 Benchmark 后的修正

### VS Code Extension

作为 **IDE Bridge / Companion**，不是唯一正式 Desktop。

适合：
- 当前 Goal / Requirement context；
- file/location navigation；
- current change / evidence linkage；
- HyAgent MCP Server registration；
- command / status integration。

### Code - OSS Fork

不作为 V1 主方案。Cursor 证明该路线可行，但其代价包括大型上游跟随、扩展生态/市场、安全供应链和长期 Workbench 维护。HyAgent 当前差异化核心不是代码编辑器。

### Electron / Tauri

均可构建 Workbench，但不会自动继承完整 IDE 生态。Electron 带 Chromium/Node 安全与频繁升级责任；Tauri 引入 Rust+Web 但主要优化 shell/资源，不解决 Product/IDE 边界。作为 Qt fallback 而非首选。

## 3.3 不自研

- language server；
- debugger；
- 通用 IDE marketplace；
- VS Code 级编辑器生态。

优先复用 LSP / DAP / external IDE。

---

# 4. Local Runtime — Go 1.27，但不等于“所有 Agent 机制自研”

## 4.1 选择

`hyagentd`：Go 1.27 本地 user-level runtime。

外部生态验证：
- OpenAI 有官方 Go SDK，Responses 为主要 API；
- Anthropic 有官方 Go SDK；
- Google 有官方 GenAI Go SDK；
- MCP 有官方 Go SDK，并支持当前 `2026-07-28` spec；
- 因此 Provider/MCP 生态不要求核心 runtime 切换到 Python/TypeScript。

## 4.2 BUILD 边界

Go runtime 自有：
- Product/Goal semantic runtime；
- Goal Stewardship；
- ADS Governance；
- Authority / Authorized Action；
- Product/Engineering Progress / Alignment；
- Evidence/Acceptance；
- Capability/Experience governance；
- Team semantic-sync client。

## 4.3 REUSE / ADAPT 边界

- Provider REST/wire：官方 SDK；
- Tool protocol：官方 MCP SDK；
- external agent：A2A adapter；
- browser automation：Playwright；
- language/debug：LSP/DAP；
- tracing：OpenTelemetry；
- provider/framework-specific agent loop：可选 adapter worker。

---

# 5. Agent Runtime — Thin Core + Pluggable Backends

不选择一个通用 Agent Framework 作为 HyAgent 的事实/治理内核。

```text
HyAgent Goal / ADS                         BUILD
       ↓
Agent Runtime Adapter                      BUILD thin adapter
       ├─ Native Go Executor               ADAPT provider SDKs
       ├─ OpenAI Agents SDK Worker         OPTIONAL
       ├─ Google ADK Worker / A2A Agent    OPTIONAL
       ├─ future Microsoft Agent Framework OPTIONAL
       └─ future LangGraph Worker          OPTIONAL
```

## 5.1 OpenAI Agents SDK

ADAPT，可用于 OpenAI-specific executor：handoffs、guardrails、sessions、HITL、tracing；不能拥有 Goal Authority / canonical facts。

## 5.2 Google ADK

ADAPT，可用于 Google Agent 生态、MCP/A2A interop；不成为 ADS truth。

## 5.3 Microsoft Agent Framework

WATCH / PoC。设计覆盖 model/tool/MCP/workflow 很有价值，但 Go 截至当前仍 public preview，部分能力未齐备，不作为 V1 mandatory runtime。

## 5.4 LangGraph

OPTIONAL Adapter / design reference。checkpoint/HITL/durability 成熟，但 Python/JS graph state 不能取代 HyAgent Goal state。

## 5.5 Temporal

不进入 Desktop V1 基础依赖。未来 Team/Enterprise Remote Runner 出现跨机器、多天等待、强 durability/scale 的真实需求时优先评估 Temporal，而不是自研分布式工作流平台。

---

# 6. Model Provider — Official SDK + Capability Router

## 6.1 主路径

- OpenAI → official Go SDK / Responses API；
- Anthropic → official Go SDK；
- Gemini → official Google GenAI Go SDK；
- local / compatible → dedicated adapter + capability probe。

## 6.2 不采用最低公分母

HyAgent internal Model Contract 是 capability-oriented：
- streaming；
- structured output；
- tools / parallel tools；
- multimodal；
- reasoning controls；
- context / caching；
- provider-hosted tools / remote MCP；
- usage/cost/latency；
- data/retention/region policy。

Provider-specific profile 可以保留差异，不要求所有模型同一 prompt / 同一 tool exposure。

## 6.3 Model Qualification

Role ↔ Model 通过真实 evaluation / certification 匹配，不按品牌写死 Owner/Executor。

---

# 7. MCP — REUSE Official Protocol / SDK

MCP 是 HyAgent tool/resource/prompt interoperability 的首选标准。

默认：**HyAgent-managed MCP**。

```text
Model tool request
→ HyAgent Tool Gateway
→ Authority / Policy / Egress / Approval
→ official MCP client
→ MCP Server
→ Result/Evidence
```

Provider-managed remote MCP 仅在 remote SaaS / data boundary / audit 条件满足时使用。

HyAgent 同时计划作为 MCP Server 向 IDE / external coding agent 暴露受控 Product/Goal/Requirement/Evidence 能力。

明确：MCP 不承担 Goal/ADS/Acceptance。

---

# 8. A2A — External Agent Interoperability

A2A v1.0 已是稳定开放协议，适合跨 framework/vendor agent discovery、task、artifact、streaming/delegation。

V2 边界：

- Internal Owner/Executor：HyAgent ADS contract；
- external independent agent：A2A preferred。

由于部分语言 SDK 的 v1 maturity 仍在快速演进，A2A 在 V1 产品中先以 optional/experimental adapter 引入，通过 PoC 后再决定默认开启级别。

---

# 9. Code / Debug / Browser 工具生态

## Git

System Git + worktree：REUSE。

HyAgent own：mutation authorization、scope、evidence、review linkage。

## LSP / DAP

REUSE 标准和现有实现，不写通用 language server/debugger。

## Playwright

Web runtime validation / browser automation 优先 Playwright。其当前产品同时提供 Test、CLI 和 MCP 入口，可用于验证 Recipe / Evidence，而非自研浏览器驱动。

---

# 10. Local Facts

保持：SQLite + WAL + FTS5 + content-addressed payload。

原因仍成立：
- local-first；
- transactions / relationships / lifecycle；
- FTS；
- simple deployment；
- no network DB dependency。

`.agents` current design：

```text
.agents/
├─ state/hyagent.db
├─ objects/<digest>/...
├─ exports/...
└─ runtime/...
```

Markdown/JSON 可作为 deterministic export / interoperability，不再要求 file-only canonical store。

---

# 11. Desktop ↔ Runtime IPC

保持 Protobuf + gRPC 为候选主路径。

理由：
- C++ / Go 成熟；
- typed contract；
- bidirectional/streaming；
- contract compatibility testing；
- 可与部分 Team API 复用 schema。

Phase 0 仍必须验证 local loopback auth、port discovery、cancel、reconnect、upgrade/packaging。若成本高于收益，允许在不改变 Proto semantic contract 的前提下改 local transport。

---

# 12. Team / Enterprise Server

保持：
- Go modular monolith；
- PostgreSQL；
- optional S3-compatible payload；
- OIDC/OAuth2；
- OpenTelemetry；
- OCI container packaging；
- Kubernetes optional，不作为 V1 依赖。

Team Server 不运行成员 workspace coding agents。

Desktop ↔ Team 仍同步 **revisioned Semantic Change**，而不是 DB replication / generic file sync / last-write-wins。

---

# 13. Web

保持：Vue 3 + TypeScript + Vite；Node 使用当前受支持 LTS build line，并在实现基线中 pin 具体版本。

Web 只投影 Shared Truth / review / decision / dashboard，不成为产品开发执行平面。

---

# 14. Capability Artifact — V2 重大修正

V1 自定义 `.hycap ZIP + SHA-256 + Ed25519` 不再作为底层 canonical distribution/signing protocol。

V2：

```text
HyAgent Capability Semantic Manifest   BUILD
        +
OCI Artifact / OCI Layout              REUSE
ORAS push/pull/copy                     REUSE
Sigstore/Cosign signing                REUSE
Enterprise KMS / private trust         REUSE/ADAPT
```

`.hycap` 可保留为 Human-friendly offline bundle/export 名称，但内部优先封装 portable signed OCI layout，而不是平行实现 registry/signature stack。

---

# 15. Observability

OpenTelemetry：REUSE。

HyAgent 自定义 semantic spans/events：
- Goal；
- Owner/Executor run；
- model turn；
- tool/MCP call；
- Authorized Action；
- Review；
- Validation；
- Acceptance。

Observability data 不是 Product canonical truth。

---

# 16. V1 明确不引入

没有真实需求前不设为 baseline：
- Redis；
- Kafka/Pulsar；
- Elasticsearch/OpenSearch；
- standalone vector DB；
- Kubernetes mandatory；
- microservice decomposition；
- generic CRDT as Product Shared Truth；
- global Event Sourcing；
- Temporal Desktop dependency；
- self-built IDE / language server / debugger；
- self-built MCP/A2A protocol；
- self-built generic artifact registry/signing stack。

---

# 17. V2 Build / Reuse Summary

| Domain | Decision |
|---|---|
| Product/Requirement/Goal semantics | BUILD |
| ADS Governance / Authority | BUILD |
| Progress/Alignment/Acceptance | BUILD |
| Shared Semantic Truth | BUILD |
| Experience/Capability Governance | BUILD |
| Qt Product Workbench | BUILD on Qt |
| IDE code editing/debug ecosystem | REUSE/ADAPT |
| Model APIs | REUSE official SDK |
| Agent Framework | ADAPT optional |
| MCP | REUSE official protocol/SDK |
| A2A | REUSE/ADAPT external agents |
| Git | REUSE |
| LSP / DAP | REUSE |
| Browser automation | REUSE Playwright |
| SQLite / PostgreSQL | REUSE |
| Identity | REUSE OIDC/OAuth2 |
| Telemetry | REUSE OpenTelemetry |
| Capability distribution | REUSE OCI/ORAS + BUILD semantic manifest |
| Capability signing | REUSE Sigstore/Cosign |
| Distributed durability | ADAPT Temporal only when justified |

---

# 18. Selection Risk

仍需 Phase 0 证明的主要风险：

1. Qt Product Workbench + external IDE Bridge 是否比 VS Code fork 具有更好的总体 UX/维护成本；
2. Qt/C++ ↔ Go runtime packaging / IPC；
3. thin native Go Agent Loop 是否能在不丢 Provider 高级能力的前提下保持统一治理；
4. MCP 2026-07-28 local/remote/auth 与 HyAgent policy wrapper；
5. A2A v1 SDK maturity；
6. SQLite Goal durability 到什么规模需要 Temporal；
7. OCI/Sigstore 在 air-gapped enterprise 的可用性；
8. Qt Commercial LTS/license/maintenance policy。

这些全部进入 `technology-validation-plan-v2.md`。

---

# 19. V2 当前结论

> **HyAgent Technology V2 不选择“一套大框架包打天下”，而采用稳定自有主干 + 标准化生态接口 + 可替换执行后端。Product/Goal/Authority/ADS/Acceptance/Shared Truth 是 HyAgent 自有；IDE、Provider SDK、MCP、A2A、Git、LSP/DAP、Playwright、数据库、OIDC、Telemetry、OCI/Sigstore 尽量复用成熟生态。**

此结论提交 Technology Proof / Gate Review，不直接解锁 Implementation WBS。
