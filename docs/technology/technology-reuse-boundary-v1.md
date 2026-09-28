# HyAgent Technology Reuse Boundary V1

> 状态：**CURRENT REUSE ANALYSIS**  
> 目的：明确哪些能力优先复用成熟生态，哪些只做适配，哪些属于 HyAgent 必须自研的产品语义主干。

---

# 1. 总原则

> **通用基础设施尽量买/用/适配；只有 HyAgent 的产品语义与治理主干才自研。**

“避免重复造轮子”不是绝对不写代码，而是：

- 协议已有标准，不另造平行标准；
- Provider 已有官方 SDK，不手写其 wire protocol；
- IDE 生态已有 Language/Debug protocol，不重造语言服务/调试器；
- Browser automation 已成熟，不自研浏览器驱动；
- Artifact / signing 已有供应链生态，不轻率自定义 registry/signing stack；
- 通用 durable workflow 已有成熟系统，先 benchmark 再决定是否自研调度机制。

---

# 2. 当前 Reuse Map

| 能力 | 当前方向 | HyAgent 自有部分 |
|---|---|---|
| Git / source operations | REUSE system Git / worktree | mutation policy、scope、evidence |
| Language intelligence | REUSE LSP / existing IDE | product-context selection / UX projection |
| Debugger integration | REUSE DAP / existing debugger | Goal/Evidence linkage |
| Parsing | REUSE Tree-sitter when needed | semantic extraction rules |
| Browser automation | REUSE Playwright CLI/MCP | validation recipe / evidence / authority |
| OpenAI | REUSE official SDK/API | Provider Adapter + Qualification + Policy |
| Anthropic | REUSE official SDK/API | Provider Adapter + Qualification + Policy |
| Gemini | REUSE official SDK/API | Provider Adapter + Qualification + Policy |
| Tool interoperability | REUSE MCP | Authority/Egress/Approval/Evidence wrapper |
| External agent interoperability | REUSE A2A | Authority/Goal adapter |
| Identity | REUSE OIDC/OAuth2 | HyAgent Authority Scope |
| Local relational store | REUSE SQLite | HyAgent fact schema / resolution logic |
| Team relational store | REUSE PostgreSQL | Shared Semantic Truth model |
| Telemetry | REUSE OpenTelemetry | HyAgent semantic spans/events |
| Artifact distribution | benchmark OCI/ORAS | capability manifest semantics |
| Artifact signing | benchmark Sigstore/Cosign | enterprise trust/promotion policy |
| Durable workflow | benchmark Temporal / frameworks | Goal/ADS semantic authority remains HyAgent |
| Agent loop / handoff | benchmark Provider/framework SDKs | ADS Owner/Executor governance |
| Desktop IDE surface | benchmark VS Code ecosystem vs Qt workbench | Product-centered UX belongs HyAgent |

---

# 3. HyAgent 必须自研 / 自有 Authority 的主干

## Requirement / Product semantics

- Raw Requirement Evidence；
- Requirement relation / resolution；
- Current Product Intent；
- Product Capability / Constraint / Baseline；
- Product Delta。

## Goal delivery governance

- Goal Stewardship；
- Product Outcome；
- Owner Responsibility Scope；
- Executor Authorization；
- ADS PASS / REWORK / HUMAN_DECISION；
- Product / Engineering Progress；
- Requirement Alignment。

## Acceptance

- Evidence 与 Result 的关系；
- Engineering Acceptance；
- Delivery Ready；
- Human Product Acceptance；
- baseline update。

## Team / Enterprise semantics

- Shared Semantic Truth；
- Semantic Change / Product Conflict；
- Authority scope；
- Experience / Capability promotion；
- Enterprise Policy 与企业核心能力沉淀。

这些不能直接交给通用 Agent Framework / Workflow Engine，因为它们定义了 HyAgent 产品本身。

---

# 4. Model integration：不重造 Provider SDK

建议：

```text
HyAgent Goal / Owner / Executor
          ↓
Model Capability Router
          ↓
Provider Adapter
          ├─ OpenAI official SDK
          ├─ Anthropic official SDK
          ├─ Google GenAI official SDK
          ├─ OpenAI-compatible/local endpoint
          └─ external independent agent → A2A
```

Provider Adapter 只做：

- HyAgent semantic request/event 转换；
- capability discovery / qualification；
- tool schema / structured output mapping；
- streaming normalization；
- usage / latency / cost observation；
- egress / credential / retention policy；
- provider/model-specific profile。

不做：

- 自己实现 TLS/HTTP/SSE SDK；
- 自己复刻厂商完整 tool-call parser；
- 强行把各 Provider 的高级能力抹平成最低公分母。

---

# 5. MCP：标准优先，治理包裹

默认：HyAgent 自己建立 MCP Client / Host，支持本地和远程 MCP Server。

```text
LLM requests tool
      ↓
HyAgent Tool Gateway
      ↓
Authority / Policy / Data Egress / Approval
      ↓
MCP Client
      ↓
MCP Server / Tool
      ↓
Result + Evidence capture
```

这里 HyAgent 自研的是**治理包裹层**，不是 MCP 协议。

Provider-side MCP connector 可以用于合适场景，但只有在：

- data boundary 允许；
- approval / audit 不被绕过；
- remote tool 已可安全暴露；
- provider connector feature 足够；

时采用。

未来 HyAgent 也可以作为 MCP Server，把只读 Product/Goal facts 或受控 actions 暴露给其他 IDE/Agent，实现生态互操作。

---

# 6. Agent Runtime：不把“多 Agent”当成必须自研调度器

需要逐项 benchmark：

- Provider-specific Agents SDK；
- Microsoft Agent Framework / AutoGen；
- Google ADK；
- LangGraph；
- Temporal 等 durable execution。

判断时拆成机制，不按“选一个大框架包打天下”：

- model turn loop；
- tool loop；
- manager/handoff；
- checkpoint/resume；
- human interrupt；
- retries/timeouts；
- long-running durability；
- tracing/eval；
- sandbox/workspace；
- multi-provider abstraction。

可以组合使用。例如 Provider SDK 处理模型/tool loop，HyAgent ADS 保持治理 Authority；若长期 Goal 的 durable execution 需要更强保证，可再评估 Temporal，而不是从第一天就自研一套工作流引擎。

---

# 7. 禁止的“伪复用”

复用也不能破坏 HyAgent：

- 不能为了使用某 Agent Framework，把 Goal 退化成 framework workflow state；
- 不能为了使用 provider-hosted agent，把 sensitive local workspace 默认上传；
- 不能让 MCP tool 的“成功返回”直接等价 Engineering Acceptance；
- 不能因为 VS Code 是主流就把 Product-centered HyAgent 退化成 editor plugin；
- 不能因为 Temporal durable 就让其 workflow history 变成 Product Truth；
- 不能让 Provider conversation/session 成为 `.agents` 的替代品。

复用的是机制，Authority 仍由 HyAgent 主干定义。
