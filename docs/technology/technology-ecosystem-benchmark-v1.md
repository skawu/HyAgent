# HyAgent Technology Ecosystem Benchmark V1

> 状态：**ACTIVE / REQUIRED BEFORE TECHNOLOGY GATE**  
> 触发 Evidence：`.agents/requirements/evidence/HRE-20260928-008-technology-selection-must-benchmark-mainstream-and-reuse-ecosystem.md`  
> 目的：避免 Technology Selection 只在 HyAgent 内部约束中闭环，补足主流方案、开放标准、成熟 SDK / Framework / Tool 的横向基准与 Build/Reuse 决策。

---

# 1. 修正后的选型方法

Technology Selection 必须同时满足两条证据链：

1. **Inside-out**：从 Accepted Product / Architecture / Detailed Design 推导必须满足的责任、边界和约束；
2. **Outside-in**：对照主流 AI Coding / Agent Runtime / Model API / MCP / Agent Interop / IDE Protocol / Workflow / Tooling 生态，证明为什么复用、适配或自研。

任何核心技术只有 Inside-out 而没有 Outside-in benchmark，不能进入 Human Technology Gate。

---

# 2. 外部主流产品 / 技术模式

## 2.1 AI Coding Desktop / IDE

### Cursor / VS Code 路线

Cursor 官方文档明确其基于 VS Code codebase，并持续吸收 VS Code 的 editor / extension 生态。其 Agent 由 instructions + tools + model 组成，并按不同 frontier model 做模型特定调优；同时支持 MCP、local agent、remote background agent。

意义：

- “复用完整 IDE / 扩展生态”是主流路线之一；
- 如果 HyAgent 要成为完整代码编辑器，应认真评估 VS Code fork / extension，而不是自己重造 editor、language service、debugger；
- 但 HyAgent 已通过 Product Gate 的 Human-facing 中心是 Product / Goal，而不是 code editor，因此不能仅因为 Cursor 成功就复制 IDE-centric 产品心智。

## 2.2 Model Provider

主流 Provider 已提供官方 SDK、streaming、tool calling、structured output / schema、server tools / remote MCP 等能力。

- OpenAI：Responses API 是新项目推荐的主 API；官方 Go SDK存在；Responses / Agents SDK 支持 function tools、remote MCP 等；
- Anthropic：Messages API + tool use；官方 Go SDK；MCP connector 可直接接远程 MCP；
- Google Gemini：Google GenAI SDK 提供 Go；function calling、structured output、remote MCP 已进入官方接口。

意义：

> HyAgent 不应自己实现各家 HTTP、SSE、retry、auth、tool-call wire format；应优先使用官方 Provider SDK，在其上建立薄的 Provider Adapter / Capability Contract。

## 2.3 MCP

MCP `2026-07-28` 已发布，核心转为 stateless protocol，并有 formal extensions / auth hardening。官方 Go SDK 为 Tier 1，并支持最新协议及向后兼容。

Cursor、GitHub Copilot、OpenAI、Claude、Gemini 均已把 MCP 纳入工具扩展能力。

意义：

- HyAgent 必须成为标准 MCP Client / Host，而不是重新发明通用工具协议；
- MCP 是 Tool / Resource / Context interoperability，不替代 HyAgent 的 Authority、Goal、Evidence、Acceptance；
- 对外工具优先 MCP，HyAgent-native Tool Contract 只保留 MCP 无法表达的治理 metadata / execution semantics，不能形成平行通用工具生态。

## 2.4 Agent interoperability

A2A 1.0 已作为开放标准用于独立、opaque Agent 之间的 discovery / task / message / artifact / streaming / async collaboration。官方文档明确 MCP 与 A2A 互补：MCP 连接 agent↔tool/resource，A2A 连接 agent↔agent。

意义：

- HyAgent 内部 Owner / Executor Governance 不应简单被 A2A 替代；
- 但未来接入外部第三方 Agent、企业 Agent、远端独立 Agent，应优先评估 A2A，而不是先定义 HyAgent 私有 Agent-to-Agent wire protocol。

## 2.5 IDE / code intelligence standards

LSP 标准化 editor↔language server；DAP 标准化 editor↔debugger。Tree-sitter 提供通用增量解析。

意义：

- HyAgent 不应自己实现语言补全、符号跳转、debug protocol、通用 parser；
- 如果需要 code intelligence / navigation / diagnostics，应优先复用 LSP / DAP / Tree-sitter / existing IDE capabilities。

## 2.6 Browser / UI testing

Playwright 已提供标准 CLI 与 MCP server；其官方文档明确 MCP 适合结构化 agentic loop，CLI 更适合 coding agent 的 token-efficient automation。

意义：

- Browser automation / Web validation 不自研；
- HyAgent Development Capability 应选择 Playwright CLI / MCP 等成熟工具，并根据 context/token 成本决定暴露方式。

## 2.7 Agent / workflow frameworks

需要 benchmark 但不能直接成为 HyAgent Authority：

- OpenAI Agents SDK：agents / handoffs / tools / guardrails / tracing / sessions；
- LangGraph：durable execution / checkpoint / interrupt / HITL；
- Temporal：durable long-running workflow；
- AutoGen：multi-agent runtime / messaging / teams / distributed runtime；
- Microsoft Agent Framework：model/tool/MCP/workflow abstraction，Go 仍为 public preview；
- Google ADK：multi-language agent framework，支持 MCP / A2A / agent runtime。

结论：

这些框架已经解决大量“agent loop / durable execution / handoff / tracing / tool integration”问题，HyAgent 不应无视；但 HyAgent 的差异化主干是 Requirement/Product/Goal/Authority/ADS/Evidence/Acceptance/Learning。是否采用某个框架，必须验证其能否作为底层执行机制而不篡改 HyAgent 语义。

---

# 3. Build / Reuse / Adapt 边界

## 3.1 应直接复用标准 / 成熟实现

优先复用，不自研替代：

- Model Provider 官方 SDK：OpenAI / Anthropic / Google；
- MCP protocol + official SDK；
- A2A（外部独立 Agent interoperability）；
- Git / worktree；
- LSP；
- DAP；
- Tree-sitter（需要通用语法树时）；
- Playwright / Playwright MCP；
- SQLite / PostgreSQL；
- OIDC / OAuth2；
- OpenTelemetry；
- OCI / ORAS（能力包/企业制品分发候选）；
- Sigstore / Cosign（能力包签名/验证候选）；
- OCI containers（服务器部署，不强制 Kubernetes）。

## 3.2 应做 HyAgent Adapter / Policy Layer，而不是重造底层

- Model Capability Router / Provider Adapter；
- MCP Tool Gateway + Authorization / Egress / Evidence wrapper；
- A2A external-agent adapter；
- IDE integration / LSP-DAP bridge；
- Git execution / isolation adapter；
- Browser / device / CI integration adapter；
- Capability applicability / trust metadata；
- Context selection / compression / provider-specific optimization。

## 3.3 HyAgent 必须自有的核心

这些是产品差异化与 Authority 语义，不能外包给通用 Agent Framework：

- Requirement Evidence / evolution / current intent；
- Workspace / Product / Goal semantic model；
- Product Capability / Outcome / Delta；
- Goal Stewardship；
- ADS Authority / Owner / Executor / Review / REWORK；
- Product Progress / Engineering Progress / Alignment；
- Engineering Acceptance / Human Product Acceptance；
- Team Shared Semantic Truth / Authority conflict；
- Experience / Capability governance 与 enterprise promotion；
- Human-facing Product projection。

原则：

> **通用基础设施尽量买/用/适配；只有 HyAgent 的产品语义与治理主干才自研。**

---

# 4. Model Integration 修正方向

## 4.1 Provider Adapter

建议结构：

```text
Goal / Owner / Executor Runtime
        ↓
Model Capability Router
        ↓
Provider Adapter
 ├─ OpenAI Adapter → official openai-go / Responses API
 ├─ Anthropic Adapter → official anthropic-sdk-go / Messages API
 ├─ Gemini Adapter → official google.golang.org/genai
 ├─ OpenAI-compatible Adapter（local / enterprise endpoint）
 └─ External Agent Adapter → A2A（不是 Model API）
```

Provider Adapter 统一的是 HyAgent 需要的**语义事件**，不是把所有厂商能力压成最低公分母。

至少保留 capability flags：

- streaming；
- structured output / strict schema；
- tool calling / parallel tool calls；
- remote MCP；
- multimodal；
- reasoning controls；
- context limits；
- prompt caching；
- server-side tools；
- computer use / code execution；
- usage / cost / latency；
- data retention / egress constraints。

## 4.2 Model-specific profile

主流 AI coding 产品会针对不同模型调整 instructions / tools / context。HyAgent 不应假设一个 prompt + 一个 tool schema 对所有模型效果相同。

因此需要：

`Role Requirement + Model Qualification + Provider/Profile`

而不是：

`Owner = 某固定模型`。

---

# 5. MCP 在 HyAgent 中的正确位置

## 5.1 Primary mode：HyAgent 自己做 MCP Client

```text
Model
  ↓ tool call
HyAgent Model/Tool Loop
  ↓
MCP Client / Native Adapter
  ↓
HyAgent Authority + Policy + Approval + Audit
  ↓
MCP Server / Tool
  ↓
Evidence / Result
  ↓
Model
```

原因：

- local/private MCP server 不应因模型供应商而被迫暴露公网；
- HyAgent 必须统一执行 Authority、data egress、side-effect approval、Evidence；
- 同一 MCP Tool 可以供不同 Provider 使用；
- Provider 切换不会改变工具治理。

支持 transport：

- local stdio；
- local / remote Streamable HTTP；
- OAuth / enterprise auth；
- spec negotiation / compatibility。

## 5.2 Provider-side MCP connector：可选优化

OpenAI / Claude / Gemini 均可直接连接 remote MCP server。可以在明确的低风险 / remote-tool 场景使用，但不能成为 HyAgent 默认工具执行路径。

使用前必须判断：

- 是否绕过本地 Authority / Evidence；
- local sensitive data 是否会出网；
- provider 是否支持所需 MCP feature / transport / OAuth；
- 是否能够执行 HyAgent approval / audit contract。

## 5.3 HyAgent 作为 MCP Server

后续可考虑将部分 HyAgent capability 暴露给 VS Code / Cursor / Claude Code / 企业其他 Agent：

- read Product / Goal / Requirement facts；
- query capability / evidence；
- create controlled candidate Evidence / Change；
- 请求受 Authority 控制的动作。

但这是 Ecosystem Capability，不改变 HyAgent Desktop 主入口。

---

# 6. Desktop 技术需要重新横向比较

当前 Qt 方案不能仅因为“本地原生能力强”直接 PASS。

正式比较至少包含：

### A. VS Code Extension

优点：最大程度复用 editor / extension / LSP / DAP / terminal / source control。
缺点：产品 UI 与生命周期受 host extension API 限制；难以把 Product/Goal 作为第一等 Desktop 工作台。

### B. VS Code Fork / Electron

优点：复用完整 IDE 与 extension 生态；Cursor 已证明路线可行。
缺点：长期 upstream rebase / security / extension compatibility 成本很高；产品心智容易被 editor-centric 绑架；HyAgent 并不以“替换 IDE”为核心定位。

### C. Qt Native Workbench + existing IDE / protocol reuse

优点：Product-centered 独立 Desktop、工业/设备/多窗口/本地集成强；可以保持 Huayan/工业 Desktop 技术连续性。
前提：**绝不能再自己做完整 code editor / language service / debugger**，必须通过 IDE deep-link / CLI / LSP / DAP / terminal / Git 等复用现有开发工具链。

### D. Custom Electron / Tauri Workbench

需要作为对照项，但如果不复用 VS Code editor/extension 生态，其相对 Qt 的价值需要额外证明。

当前倾向仍可保留 C，但状态应从“已选定”降为“首选候选，等待 benchmark/PoC”。

---

# 7. 当前需要修正的原 Technology V1 项

1. `Qt 6.8 LTS`：从“selected”降为“preferred candidate”，必须与 VS Code Extension/Fork 做产品级比较；
2. `Go hyagentd`：外部生态反而增强其合理性——OpenAI / Anthropic / Google 均有官方 Go SDK，MCP Go SDK 为 Tier 1；仍需 PoC；
3. `Custom Model Adapter JSON-RPC`：不应作为默认 Provider 接入方式；主要 Provider 使用官方 SDK，out-of-process adapter 只作 escape hatch；
4. `.hycap ZIP + 自定义签名`：存在重复造轮子风险；必须优先比较 OCI Artifact + ORAS + Sigstore/Cosign；
5. `MCP + HyAgent Native Tool Contract`：需收窄为“标准 MCP 优先，HyAgent Native 只补治理 metadata / 本地特有 execution contract”；
6. Agent-to-Agent：新增 A2A 1.0 benchmark，不定义私有通用 Agent wire protocol；
7. Code intelligence / debugger：新增 LSP / DAP / Tree-sitter reuse 原则；
8. Agent runtime：必须对比 OpenAI Agents SDK / LangGraph / Temporal / AutoGen / Microsoft Agent Framework / Google ADK 的可复用范围。

---

# 8. Gate 结论

当前 Technology Selection V1 的状态应调整为：

> **REWORK — EXTERNAL BENCHMARK REQUIRED**

Implementation WBS 继续 HOLD。

下一步不是直接再选一遍技术，而是形成：

1. Technology Selection Criteria V2；
2. Desktop architecture benchmark；
3. Model / Agent runtime benchmark；
4. MCP / A2A / LSP / DAP / Tool ecosystem reuse map；
5. Capability packaging（custom vs OCI/ORAS/Sigstore）benchmark；
6. 更新后的 Technology Selection V2 + Proof Plan；
7. 再提交 Human Technology Gate。

---

# Official reference set（2026-09-28 checked）

- Cursor VS Code base: https://docs.cursor.com/get-started/migrate-from-vs-code
- Cursor Agent model/tools/instructions: https://prod.cursor.com/docs/agent/overview
- MCP 2026-07-28: https://blog.modelcontextprotocol.io/posts/2026-07-28/
- MCP official Go SDK: https://github.com/modelcontextprotocol/go-sdk
- OpenAI Responses/tools/MCP: https://developers.openai.com/api/docs/guides/tools
- OpenAI official Go SDK: https://github.com/openai/openai-go
- Anthropic Tool Use / MCP / Go SDK: https://platform.claude.com/docs/en/agents-and-tools/tool-use/overview
- Gemini Function Calling / Remote MCP: https://ai.google.dev/gemini-api/docs/function-calling
- Google GenAI Go SDK: https://github.com/googleapis/go-genai
- A2A 1.0: https://a2a-protocol.org/latest/specification
- LSP: https://microsoft.github.io/language-server-protocol/
- DAP: https://microsoft.github.io/debug-adapter-protocol/
- Tree-sitter: https://tree-sitter.github.io/tree-sitter/
- Playwright MCP: https://playwright.dev/docs/getting-started-mcp
- LangGraph: https://docs.langchain.com/oss/javascript/langgraph/thinking-in-langgraph
- Temporal Durable AI: https://docs.temporal.io/ai
- AutoGen: https://microsoft.github.io/autogen/dev/
- Microsoft Agent Framework: https://learn.microsoft.com/agent-framework/overview/
- Google ADK: https://google.github.io/adk-docs/
- ORAS / OCI Artifacts: https://oras.land/docs/concepts/artifact/
- Sigstore/Cosign: https://docs.sigstore.dev/cosign/signing/other_types/
