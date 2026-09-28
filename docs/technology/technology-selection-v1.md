# HyAgent Technology Selection V1

> 状态：**REWORK INPUT / SUPERSEDED AS HUMAN-GATE CANDIDATE**  
> 说明：本版是基于已接受 Product / Architecture / Detailed Design 约束形成的 inside-out 第一轮候选技术栈。Human 在 `HRE-20260928-008` 指出仍缺少主流生态、标准、官方 SDK / Framework 与 Build-vs-Reuse 横向基准，因此本版不再具备提交 Human Technology Gate 的充分性。  
> 当前主线：`technology-ecosystem-benchmark-v1.md` → Technology Selection V2  
> 上游 Product：`docs/product/hyagent-product-requirements-v3.md` + `docs/product/hyagent-product-design-v4.md`  
> 上游 Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`  
> 上游 Detailed Design：`docs/design/hyagent-detailed-design-v1.md`  
> Implementation WBS：HOLD

---

# 1. 选型目标

Technology Selection V1 不重新讨论产品对象、Authority、Goal 生命周期、Shared Truth 或 Acceptance 语义，只选择能够可靠承载这些既定契约的实现技术。

> **注意：本节及后续技术结论现在仅作为第一轮候选输入。新的 Technology Gate 还必须证明：主流生态是否已有成熟标准/SDK/框架可复用，以及为什么需要 BUILD / REUSE / ADAPT。**

核心评价维度：

1. Desktop-first 与真实本地工程环境集成；
2. Windows / Linux / macOS 跨平台与长期维护；
3. 本地长任务、Agent/Tool 调度和 UI 生命周期解耦；
4. `.agents` local-first、事务一致性、全文检索与可恢复；
5. Team Shared Truth / Authority / offline reconnect / semantic conflict；
6. 未上传源码也能团队协作；
7. Development Capability / Model / Tool 可扩展但有可信边界；
8. 企业部署、审计、安全和长期运维成本；
9. 不引入没有真实价值的分布式基础设施；
10. 能够从单机自然演进到团队/企业，而不是两套重写。

---

# 2. 总体技术栈结论（V1 候选，待 V2 外部基准复核）

```text
HyAgent Desktop UI
Qt 6.8 LTS + C++20 + Qt Quick/QML
        │
        │ local typed IPC
        ▼
HyAgent Local Runtime（hyagentd）
Go 1.27
        │
        ├─ SQLite + FTS5              local semantic repository
        ├─ content-addressed files    evidence / large payload
        ├─ Model adapters             provider-neutral
        ├─ MCP client                 external tool ecosystem
        ├─ system Git                 source/change isolation
        └─ execution worker           local tools / build / test / device
        │
        │ optional team semantic sync
        ▼
Team / Enterprise Server
Go 1.27 modular monolith
        │
        ├─ PostgreSQL 18
        ├─ optional S3-compatible object storage
        ├─ gRPC / Protobuf Desktop API
        ├─ HTTP/JSON + SSE Web API
        └─ OIDC identity integration
        │
        ▼
Web Collaboration UI
Vue 3 + TypeScript + Vite
Node.js 24 LTS build toolchain
```

V1 明确**不**把 Redis、Kafka、Kubernetes、ElasticSearch、独立向量数据库、通用 CRDT、微服务拆分作为基础依赖。

---

# 3. Desktop：Qt 6.8 LTS + C++20 + Qt Quick/QML

## 3.1 V1 候选

HyAgent Desktop 第一轮候选采用：

- **Qt 6.8 LTS 系列**；
- **C++20**；
- **Qt Quick / QML** 作为主要 Human-facing UI；
- 必要的 OS / device / native integration 通过 C++ adapter；
- 核心产品语义不直接写进 QML，QML 只承担 presentation / interaction。

V2 必须与 **VS Code Extension、VS Code Fork/Electron、custom Electron/Tauri** 做正式比较。若保留 Qt，明确不重造完整 code editor、language service、debugger，而优先通过 existing IDE / terminal / Git / LSP / DAP 等成熟生态集成。

## 3.2 原因

HyAgent Desktop 需要长期承担：

- 多窗口 / 多显示器专业工作台；
- 本地文件与拖拽；
- 终端、Build/Test、Git、设备、调试器等深度本地集成；
- 长时间运行产品；
- Windows / Linux / macOS；
- x64 / ARM64；
- 企业环境中的原生凭证、通知、文件权限与安全边界。

Qt 对这些要求具有较强原生 Desktop 能力，但这只是内部适配优势，不能替代生态复用比较。

## 3.3 Qt 边界

```text
QML / Qt View
    ↓
C++ Presentation Adapter
    ↓
Typed local API
    ↓
hyagentd semantic / goal / capability runtime
```

UI 可以独立重构，后台长任务不因 Desktop UI crash/restart 丢失。

## 3.4 Licensing / Maintenance 风险

Qt 6.8 长期 patch 维护与商业 LTS 权益有关。正式发布前必须确认公司实际 Qt license 与维护策略满足发布、patch 与安全维护要求。

---

# 4. Local Runtime：Go 1.27 独立后台进程

## 4.1 V1 候选

Desktop 候选内置本机后台运行时 `hyagentd`，采用 **Go 1.27**，承担 Workspace registry、Semantic Fact、Goal Stewardship、ADS Governance、Model / Context、Development Capability、Tool / Execution、Evidence / Learning、Team Sync 与 background recovery。

V2 必须进一步评估：OpenAI / Anthropic / Gemini 官方 Go SDK、MCP Go SDK，以及 OpenAI Agents SDK、LangGraph、Temporal、AutoGen、Microsoft Agent Framework、Google ADK 等 Agent / workflow runtime 哪些能力可以复用、哪些与 HyAgent 主干不匹配。

## 4.2 Runtime 边界

Go 作为实现语言不等于 HyAgent 要自研所有 Agent runtime mechanics。长期工作、checkpoint、interrupt、tracing、tool execution 等能力需要逐项做 Build / Reuse / Adapt 选择。

---

# 5. Desktop ↔ Local Runtime IPC：gRPC + Protobuf（V1 候选）

采用 **Protocol Buffers + gRPC** 作为 Qt/C++ ↔ Go 本地 Runtime typed contract 是当前候选，原因是 C++/Go 成熟支持、streaming 与 contract versioning。V2 仍需从 packaging、local auth、debugging、upgrade compatibility 和是否值得双进程成本角度验证。

---

# 6. `.agents` 本地事实存储：SQLite + Content-addressed Payload（V1 候选）

每 Workspace 候选：

```text
.agents/
├─ state/hyagent.db
├─ objects/<sha256>/...
├─ exports/
└─ runtime/
```

SQLite + WAL + FTS5 继续是强候选，因为 HyAgent 核心事实存在关系、事务、Authority、生命周期与全文搜索需求。团队协作走 Semantic Sync，不共享 `.db`。

---

# 7. Team / Enterprise Server（V1 候选）

当前候选仍为 **Go modular monolith + PostgreSQL 18 + optional object storage**，不默认拆微服务、不强制 Redis/Kafka/Kubernetes。V2 需要补齐与成熟 identity / artifact / observability / workflow 生态的复用边界，而不是把所有平台能力写进自研 server。

---

# 8. Model Integration — V1 结论已被修正

V1 的“provider-neutral + custom JSON-RPC adapter”不能继续作为主要接入路线。

V2 原则：

```text
HyAgent Model Capability Router
        ↓
Provider Adapter
  ├─ OpenAI official SDK / Responses API
  ├─ Anthropic official SDK / Messages API
  ├─ Google GenAI official SDK
  ├─ OpenAI-compatible endpoint adapter
  └─ External Agent → A2A（不是 Model API）
```

自定义 out-of-process JSON-RPC adapter 只保留为企业私有 / 特殊 Provider 的 escape hatch。

Provider abstraction 统一 HyAgent 需要的语义事件，但必须保留各模型能力差异，不能压成最低公分母。

---

# 9. MCP — V1 结论已被修正为 MCP-first

MCP 是外部工具/资源生态的首选开放协议。HyAgent 原则上作为 MCP Client / Host，让工具调用经过自身 Authority / Policy / Approval / Evidence；Provider-side remote MCP connector 可作低风险远程工具优化，但不能默认绕过 HyAgent 治理。

HyAgent Native Tool Contract 不再被定位成与 MCP 平行的通用工具协议，只补充 MCP 无法承载的 HyAgent-specific governance / execution metadata。

未来外部独立 Agent interoperability 优先评估 A2A，不先造私有通用 Agent wire protocol。

---

# 10. Capability Packaging — V1 自定义 `.hycap` 暂不定稿

`.hycap ZIP + SHA-256 + Ed25519` 具有重复造轮子风险。V2 必须比较 OCI Artifact / ORAS / Sigstore/Cosign，在成熟 artifact registry、content address、签名与供应链验证能力可满足需求时优先复用。

---

# 11. 当前复杂度原则

仍保持：不因“主流”就机械引入复杂基础设施。主流生态的价值是减少重复实现和提高互操作性，不等于 Redis/Kafka/K8s/微服务越多越先进。

---

# 12. 当前结论

Technology Selection V1 当前定位：

> **Inside-out candidate input，等待 External Ecosystem Benchmark 与 Technology Selection V2。**

当前不提交 Human Technology Gate；Implementation WBS 继续 HOLD。

完整 benchmark 与后续修正见：`technology-ecosystem-benchmark-v1.md`。
