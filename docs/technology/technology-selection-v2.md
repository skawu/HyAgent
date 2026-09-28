# HyAgent 技术选型 V2 — 面向主流生态的候选基线

> 状态：**当前技术候选 / 等待 Human 技术选型评审**  
> 上游产品：已通过的 Requirements V3 / Product Design V4 +《方案形成纪律 V1》  
> 上游架构：已通过的 Internal Architecture V2  
> 上游详细设计：已通过的 Detailed Design V1  
> 选型方法：`technology-selection-criteria-v2.md`  
> V1：`technology-selection-v1.md` 仅保留为第一轮内部约束驱动的历史候选输入  
> Implementation WBS：**HOLD**

> 说明：本文面向 Human 阅读，因此使用中文主称。`BUILD / REUSE / ADAPT / RETIRE` 只作为机器枚举或首次定义时的英文标识，对应“自研 / 复用 / 适配 / 退役”。

---

# 1. V2 选型方法

V2 同时使用两条证据链：

```text
由内向外
产品需求 / 架构 / 详细设计
→ 技术必须满足什么

由外向内
主流产品 / 开放标准 / 官方 SDK / 成熟框架
→ 哪些能力根本不应该重复自研
```

最终每个能力都必须明确属于：

- **复用（REUSE）**：直接使用成熟标准、产品或实现；
- **适配（ADAPT）**：成熟生态解决通用问题，HyAgent 只增加自己的适配和治理；
- **自研（BUILD）**：属于 HyAgent 核心产品语义，或外部方案无法满足关键边界；
- **退役（RETIRE）**：历史自研/候选能力已有更合适的成熟替代。

核心原则：

> **复用机制，自有语义。**
>
> **通用基础设施尽量复用或适配；只有 HyAgent 的产品、目标、权限、ADS、验收、团队共享语义事实与经验治理主干由 HyAgent 自研。**

---

# 2. V2 总体技术结构

```text
┌──────────────────────────────────────────────────────────┐
│ HyAgent Desktop — 产品工作台                             │
│ Qt 6.8 LTS + C++20 + Qt Quick/QML                       │
│ 产品 / Goal / 进度 / 决策 / 交付                        │
│ 工程下钻 / Evidence / IDE 连接                           │
└─────────────────────┬────────────────────────────────────┘
                      │ gRPC + Protobuf（本地强类型 IPC）
                      ▼
┌──────────────────────────────────────────────────────────┐
│ hyagentd — 本地交付运行时                                │
│ Go 1.27                                                  │
│                                                          │
│ 自研：                                                   │
│ Product/Goal 语义运行时 + ADS + Authority 包裹          │
│ Evidence/Acceptance + Capability/Experience Governance   │
│                                                          │
│ 复用 / 适配：                                            │
│ OpenAI / Anthropic / Gemini 官方 Go SDK                  │
│ 官方 MCP Go SDK                                          │
│ system Git / worktree                                    │
│ LSP / DAP / Playwright / OpenTelemetry                   │
│ 可选 Agent Runtime 适配后端                              │
│ 可选 A2A 外部 Agent 适配                                 │
│                                                          │
│ SQLite + FTS5 + 内容寻址的本地大对象                     │
└──────────────┬───────────────────────┬───────────────────┘
               │                       │
               │ IDE 连接              │ 语义同步
               ▼                       ▼
      现有 IDE                   Team / Enterprise Server
 VS Code / Cursor / ...          Go 模块化单体
 LSP / DAP / Git                 PostgreSQL + 可选 S3
                                OIDC + OpenTelemetry
                                       │
                                       ▼
                              Vue 3 + TypeScript Web
```

Capability 分发：

`HyAgent 语义清单 + OCI Artifact / ORAS + Sigstore/Cosign`

---

# 3. Desktop / IDE — 自研产品工作台，复用 IDE 生态

## 3.1 选择

正式 Desktop 首选：

- Qt 6.8 LTS；
- C++20；
- Qt Quick / QML；
- Qt Desktop 只承担**以产品为中心的工作台**，不重造完整 IDE。

## 3.2 外部生态基准后的修正

### VS Code Extension

作为 **IDE 连接 / Companion**，而不是唯一正式 Desktop。

适合承载：

- 当前 Goal / Requirement 上下文；
- 文件/位置跳转；
- 当前变更与 Evidence 关联；
- 注册 HyAgent MCP Server；
- 命令与状态集成。

### Code - OSS Fork

不作为 V1 主方案。Cursor 已证明该路线可行，但代价包括：大型上游跟随、扩展市场与兼容、安全供应链、长期 Workbench 维护。HyAgent 当前差异化核心不是代码编辑器本身。

### Electron / Tauri

均可以构建 Workbench，但不会自动继承完整 IDE 生态。Electron 带来 Chromium/Node 的安全和高频升级责任；Tauri 引入 Rust + Web，主要优化 shell/资源，不直接解决 Product/IDE 边界。因此作为 Qt 的备选方案，而不是当前首选。

## 3.3 明确不自研

- 通用 language server；
- 通用 debugger；
- IDE marketplace；
- VS Code 级完整编辑器生态。

这些优先通过现有 IDE、LSP、DAP 等成熟能力复用。

---

# 4. 本地运行时 — Go 1.27，但不等于所有 Agent 机制都自己实现

## 4.1 选择

`hyagentd`：Go 1.27，本机 user-level runtime。

外部生态验证表明：

- OpenAI 有官方 Go SDK；
- Anthropic 有官方 Go SDK；
- Google 有官方 GenAI Go SDK；
- MCP 有官方 Go SDK；
- 因此主流 Provider / MCP 生态不要求 HyAgent 核心 runtime 为了 SDK 支持切换到 Python/TypeScript。

## 4.2 自研边界

Go runtime 自有：

- Product / Goal 语义运行时；
- Goal Stewardship；
- ADS Governance；
- Authority / Authorized Action；
- 产品进度 / 工程进度 / Alignment；
- Evidence / Acceptance；
- Capability / Experience Governance；
- Team 语义同步客户端。

## 4.3 复用 / 适配边界

- Provider 网络协议：使用官方 SDK；
- 工具互操作：使用官方 MCP SDK；
- 外部独立 Agent：A2A 适配；
- 浏览器自动化：Playwright；
- 语言/调试：LSP / DAP；
- 可观测性：OpenTelemetry；
- Provider / Framework 特有 Agent loop：作为可选适配 worker。

---

# 5. Agent 运行机制 — 薄核心 + 可插拔后端

不选择任何一个通用 Agent Framework 作为 HyAgent 的事实库或治理内核。

```text
HyAgent Goal / ADS                         自研
       ↓
Agent Runtime 适配层                       自研薄层
       ├─ Native Go Executor               适配 Provider SDK
       ├─ OpenAI Agents SDK Worker         可选
       ├─ Google ADK Worker / A2A Agent    可选
       ├─ Microsoft Agent Framework        观察 / PoC
       └─ LangGraph Worker                 可选
```

## 5.1 OpenAI Agents SDK

定位：**适配**。可用于 OpenAI-specific executor 的 handoff、guardrail、session、Human-in-the-loop、tracing 等机制；不能拥有 Goal Authority，也不能成为 canonical facts。

## 5.2 Google ADK

定位：**适配**。可用于 Google Agent 生态以及 MCP/A2A 互操作；不能成为 ADS truth。

## 5.3 Microsoft Agent Framework

定位：**观察 + PoC**。其 model/tool/MCP/workflow 能力值得评估，但当前 Go 支持成熟度仍需真实验证，不作为 V1 强制 runtime。

## 5.4 LangGraph

定位：**可选适配 / 设计参考**。其 checkpoint、Human-in-the-loop、durability 能力值得复用，但 Python/JS graph state 不能取代 HyAgent Goal state。

## 5.5 Temporal

不作为 Desktop V1 的基础依赖。只有当 Team/Enterprise 的 Remote Runner 出现跨机器、多天等待、强 durability / scale 等真实需求时，再优先评估 Temporal，而不是从第一天就自研或部署分布式工作流平台。

---

# 6. 模型供应商接入 — 官方 SDK + 能力路由

## 6.1 主路径

- OpenAI → 官方 Go SDK / Responses API；
- Anthropic → 官方 Go SDK；
- Gemini → 官方 Google GenAI Go SDK；
- 本地模型 / OpenAI-compatible → 独立适配器 + capability probe。

## 6.2 不采用“最低公分母模型接口”

HyAgent 的内部模型契约采用**能力导向**，至少描述：

- streaming；
- structured output；
- tools / parallel tools；
- multimodal；
- reasoning controls；
- context / caching；
- Provider-hosted tools / remote MCP；
- usage / cost / latency；
- data / retention / region policy。

允许不同 Provider / Model 使用不同 prompt、tool exposure 与 context strategy，不把高级能力压平成 `prompt → text`。

## 6.3 模型资格

Owner / Executor 等角色通过真实 evaluation / certification 与 Model 匹配，而不是按厂商品牌写死。

---

# 7. MCP — 复用官方协议和 SDK

MCP 是 HyAgent 工具、资源和 prompt 互操作的首选标准。

默认模式：**HyAgent 管理 MCP**。

```text
Model 发出工具请求
→ HyAgent Tool Gateway
→ Authority / Policy / Data Egress / Approval
→ 官方 MCP Client
→ MCP Server
→ Result / Evidence
```

Provider-managed remote MCP 只在 remote SaaS、data boundary、audit 等条件满足时使用。

HyAgent 同时规划作为 MCP Server，向 IDE / 外部 Coding Agent 暴露受控的 Product / Goal / Requirement / Evidence 能力。

明确：MCP 只解决工具互操作，不能承担 Goal、ADS 或 Acceptance。

---

# 8. A2A — 用于外部独立 Agent 互操作

A2A 用于跨 Framework / Vendor 的独立 Agent discovery、task、artifact、streaming/delegation 等互操作。

边界：

- HyAgent 内部 Owner / Executor：继续使用 ADS / HyAgent 治理契约；
- HyAgent 与外部独立 Agent：优先 A2A。

A2A 在 V1 先以可选/实验适配器引入，通过 PoC 验证语言 SDK、兼容性和治理边界后再决定默认启用级别。

---

# 9. 代码 / 调试 / 浏览器工具生态

## Git

**复用** system Git + worktree。

HyAgent 自有的是 mutation authorization、scope、Evidence 与 Review linkage。

## LSP / DAP

**复用**标准及现有实现，不自研通用 language server / debugger。

## Playwright

Web runtime validation / browser automation 优先复用 Playwright，用于验证 Recipe / Evidence，不自研浏览器驱动。

---

# 10. 本地事实存储

保持：SQLite + WAL + FTS5 + content-addressed payload。

原因：

- local-first；
- 事务、关系和生命周期管理；
- FTS；
- 部署简单；
- 不依赖网络数据库。

`.agents` 当前候选结构：

```text
.agents/
├─ state/hyagent.db
├─ objects/<digest>/...
├─ exports/...
└─ runtime/...
```

Markdown / JSON 可作为 deterministic export / interoperability，但不再要求 file-only canonical store。

---

# 11. Desktop ↔ Runtime IPC

保持 Protobuf + gRPC 为候选主路径。

理由：

- C++ / Go 生态成熟；
- 强类型 contract；
- 支持 streaming；
- 便于兼容性测试；
- 可与部分 Team API 复用 schema。

Phase 0 必须验证 local loopback auth、port discovery、cancel、reconnect、upgrade / packaging。若真实 PoC 证明本地 gRPC 成本高于收益，可以在不改变语义 contract 的前提下更换 local transport。

---

# 12. 团队 / 企业 Server

保持：

- Go 模块化单体；
- PostgreSQL；
- 可选 S3-compatible payload；
- OIDC / OAuth2；
- OpenTelemetry；
- OCI container packaging；
- Kubernetes 可选，不作为 V1 依赖。

Team Server 不运行成员 Workspace 的 Coding Agent。

Desktop ↔ Team 同步的是带版本的 **Semantic Change**，而不是 DB replication、通用文件同步或 last-write-wins。

---

# 13. Web

保持：Vue 3 + TypeScript + Vite。Node 使用当前受支持的 LTS build line，在实现基线中固定具体版本。

Web 只投影 Shared Truth、Review、Decision、Dashboard 等协作信息，不成为产品开发执行平面。

---

# 14. Capability 制品 — V2 重大修正

V1 的 `.hycap ZIP + SHA-256 + Ed25519` 不再作为底层 canonical distribution/signing protocol。

V2：

```text
HyAgent Capability 语义清单      自研
        +
OCI Artifact / OCI Layout         复用
ORAS push/pull/copy                复用
Sigstore/Cosign signing           复用
Enterprise KMS / private trust    复用 / 适配
```

`.hycap` 可以保留为 Human-friendly offline bundle/export 名称，但内部优先封装 portable signed OCI layout，不再平行自研 registry / signature stack。

---

# 15. 可观测性

**复用** OpenTelemetry。

HyAgent 自定义 semantic spans/events，用于表达：

- Goal；
- Owner / Executor run；
- model turn；
- tool / MCP call；
- Authorized Action；
- Review；
- Validation；
- Acceptance。

Observability data 不是 Product canonical truth。

---

# 16. V1 明确不作为基础依赖的能力

没有真实需求前，不把以下能力设成 baseline：

- Redis；
- Kafka / Pulsar；
- Elasticsearch / OpenSearch；
- 独立 vector DB；
- 强制 Kubernetes；
- 微服务拆分；
- 通用 CRDT 作为 Product Shared Truth；
- 全局 Event Sourcing；
- Temporal Desktop 依赖；
- 自研完整 IDE / language server / debugger；
- 自研 MCP / A2A wire protocol；
- 自研通用 artifact registry / signing stack。

---

# 17. V2 自研 / 复用 / 适配汇总

| 技术域 | 当前决定 |
|---|---|
| Product / Requirement / Goal 语义 | **自研** |
| ADS Governance / Authority | **自研** |
| Progress / Alignment / Acceptance | **自研** |
| Shared Semantic Truth | **自研** |
| Experience / Capability Governance | **自研** |
| Qt Product Workbench | **基于 Qt 自研产品体验** |
| IDE 代码编辑 / 调试生态 | **复用 / 适配** |
| Model APIs | **复用官方 SDK** |
| Agent Framework | **按需适配** |
| MCP | **复用官方协议 / SDK** |
| A2A | **外部 Agent 场景复用 / 适配** |
| Git | **复用** |
| LSP / DAP | **复用** |
| 浏览器自动化 | **复用 Playwright** |
| SQLite / PostgreSQL | **复用** |
| Identity | **复用 OIDC / OAuth2** |
| Telemetry | **复用 OpenTelemetry** |
| Capability 分发 | **复用 OCI/ORAS + 自研语义清单** |
| Capability 签名 | **复用 Sigstore/Cosign** |
| 分布式耐久执行 | **达到真实阈值后适配 Temporal** |

机器内部若需要枚举，对应值可以分别使用 `BUILD / REUSE / ADAPT / RETIRE`；Human 文档和 UI 不以这些英文枚举作为主称。

---

# 18. 主要选型风险

仍需 Phase 0 证明：

1. Qt 产品工作台 + external IDE Bridge 相比 VS Code fork 是否具有更好的总体 UX / 维护成本；
2. Qt/C++ ↔ Go runtime packaging / IPC；
3. 薄 Native Go Agent Loop 是否能在不丢 Provider 高级能力的前提下保持统一治理；
4. MCP local / remote / auth 与 HyAgent policy wrapper；
5. A2A SDK maturity；
6. SQLite Goal durability 到什么规模需要 Temporal；
7. OCI / Sigstore 在 air-gapped enterprise 环境中的可用性；
8. Qt Commercial LTS / license / maintenance policy。

这些全部进入 `technology-validation-plan-v2.md`。

---

# 19. V2 当前结论

> **HyAgent Technology V2 不选择“一套大框架包打天下”，而采用稳定自有主干 + 标准化生态接口 + 可替换执行后端。Product / Goal / Authority / ADS / Acceptance / Shared Truth 属于 HyAgent 自有；IDE、Provider SDK、MCP、A2A、Git、LSP/DAP、Playwright、数据库、OIDC、OpenTelemetry、OCI/Sigstore 尽量复用成熟生态。**

当前结论只用于提交技术验证与 Human 技术选型评审，**不直接解锁 Implementation WBS**。