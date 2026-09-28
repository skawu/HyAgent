# HyAgent Model / MCP / A2A Integration Benchmark V1

> 状态：**ACTIVE TECHNOLOGY ANALYSIS / V2 INPUT**  
> 目的：明确 HyAgent 如何复用主流大模型 API/SDK、组织 Provider-neutral 能力，以及 MCP / A2A 在 HyAgent 中的正确边界。

---

# 1. 不采用“一个统一 HTTP API 封装所有模型”

主流模型平台已经提供官方 SDK、tool calling、structured output、streaming、server tools / MCP 等能力，而且各家能力并不完全相同。

HyAgent 如果只实现一个最低公分母 `generate(prompt) -> text` 接口，会失去 tool calling、strict structured output、parallel tools、reasoning control、prompt/context caching、multimodal、remote MCP、provider-side tools、computer/code execution、usage/latency/cost/retention 等重要信息。

因此模型抽象采用 **Capability Router + Provider Adapter**，不是最低公分母 API。

---

# 2. Provider Integration

```text
Goal / Owner / Executor
        ↓
Role Requirement
        ↓
Model Capability Router
        ↓
Qualification / Policy / Cost / Egress
        ↓
Provider Adapter
 ├─ OpenAI
 ├─ Anthropic
 ├─ Gemini
 ├─ Local / Private Model API
 └─ Future providers
```

Provider Adapter 负责 credential / endpoint、request/response mapping、streaming normalization、structured output、tool call mapping、usage metadata、provider errors/retry hints、capability descriptor、retention/region/egress metadata。

Goal identity、Requirement/Product facts、Owner Authority、Work/Review/Acceptance、Tool side-effect authorization、Experience promotion 始终属于 HyAgent。

稳定边界：

> **HyAgent 接入模型 API，不拥有模型推理 Runtime。**

模型 Provider 可以部署在公网、企业内网、局域网或 `localhost`。即使 endpoint 位于本机，模型推理服务的进程、GPU/显存/内存、模型文件、升级和生命周期仍属于模型 Provider / Runtime 自身，除非未来另有明确产品要求把某个 Runtime 纳入 HyAgent 产品本体。

---

# 3. 官方 SDK 优先，Go Runtime 可行性得到外部证据支持

## OpenAI

- 官方 `openai-go` 已以 Responses API 为主要接口；
- 当前 SDK 支持 streaming、function calling、Responses WebSocket 等能力；
- 当前新版本要求 Go 1.25+；
- OpenAI Agents SDK（Python/TypeScript）可作为 provider-specific Agent Executor，但不是 HyAgent canonical runtime。

决策：**Go official SDK REUSE；Agents SDK OPTIONAL ADAPT。**

## Anthropic

- 官方提供 `anthropic-sdk-go`；
- 当前 SDK 要求 Go 1.24+；
- Messages/tool use、remote MCP connector / client-side MCP 能力可以直接复用。

决策：**Go official SDK REUSE。**

## Gemini

- 官方 `googleapis/go-genai` 覆盖 Gemini Developer API / Enterprise Agent Platform；
- 支持 multimodal、function calling 等模型能力；
- Google ADK 同时支持 MCP/A2A，并可作为 Google Agent 生态 adapter。

决策：**Go GenAI SDK REUSE；ADK OPTIONAL ADAPT。**

## Local / Private Model API

本地模型不是一种特殊的 HyAgent Runtime 模式，而只是模型 Provider 的一种部署位置。

HyAgent 必须支持通过 Provider Adapter 接入：

- OpenAI-compatible local/private endpoint；
- 具有自身 API 的本地/私有模型服务；
- 企业内部模型网关；
- 后续新增的其他模型服务。

HyAgent 不假定“兼容 OpenAI API = 能力与 OpenAI 等同”；任何本地/私有 Provider 仍需真实 capability probe / qualification。

HyAgent 默认不负责安装、启动、停止、升级 Ollama、vLLM、llama.cpp server 或其他模型推理 Runtime，也不把其硬件资源消耗计入 HyAgent Core 最低配置。

## 结论

当前没有证据要求因为 Provider SDK 而放弃 Go `hyagentd`。OpenAI、Anthropic、Google 以及 MCP 都有官方 Go 路线，因此 Go 仍是 Local Runtime 的强候选；但具体 agent framework 可以通过独立 adapter/worker 使用 Python/TypeScript，而不是迫使核心 runtime 改语言。

这里的 `Local Runtime` 指 HyAgent 自身 `hyagentd`，不指本地模型推理 Runtime。

---

# 4. Model Qualification

模型通过资格合同选择：

```text
Role Requirement
+ Task Characteristics
+ Data Policy
+ Available Model Capabilities
+ Current Qualification Evidence
→ Model Candidate
```

至少描述：
- reasoning/coding quality；
- structured output reliability；
- tool calling / parallel tools；
- MCP / provider-hosted tools；
- context / multimodal / streaming；
- latency / cost；
- region / retention；
- source-code egress policy；
- qualification version/date/evidence。

不同 Provider / Model 允许不同 prompt、tool exposure 和 context strategy。

静态 feature list 只能用于预筛选，真正的 Owner/Executor 资格必须通过 HyAgent evaluation suite 验证。

---

# 5. MCP：直接复用官方协议与 SDK

官方 Go MCP SDK 当前已支持 MCP `2026-07-28`，并保留多版本协商兼容；SDK直接提供 client/server、stdio、Streamable HTTP、authorization/OAuth 等能力。

因此 HyAgent **不实现自有 MCP wire protocol**。

## Mode A — HyAgent-managed MCP（默认）

```text
Model emits tool request
        ↓
HyAgent Agent Loop
        ↓
Tool Gateway
        ↓
Authority / Policy / Approval / Egress
        ↓
Official MCP Client
        ↓
MCP Server
        ↓
Result / Evidence
```

适合 local stdio、private network、source/build/device、有 side effect、需要统一 Audit/Evidence 的工具。

## Mode B — Provider-managed remote MCP（可选）

适合 remote SaaS、无敏感本地 payload、provider connector 支持所需 auth/approval、且 HyAgent 可以获得充分调用结果/audit information 的场景。

不适合本地源码、私有设备、严格本地 credential/approval，或会绕过 HyAgent Evidence contract 的场景。

## Mode C — HyAgent as MCP Server（生态出口）

向 VS Code/Cursor/Claude Code/企业工具暴露受控能力，例如：
- read Product/Goal/Requirement current truth；
- query accepted capability/evidence；
- create Requirement Evidence candidate；
- create Semantic Change candidate；
- request approved action。

任何 mutation 仍经过 HyAgent Authority。

## MCP 不替代什么

MCP 不替代 Agent-to-Agent delegation、Goal/Work lifecycle、ADS Owner/Executor Authority、Product facts、Review/Acceptance、Team Shared Truth、Experience governance。

`MCP call success != Work PASS != Goal PASS`

---

# 6. A2A：用于外部独立 Agent，不替代内部 ADS

A2A v1.0 已在 2026-03 宣布为 production-ready open standard，解决跨框架/跨厂商 Agent discovery、task/message/artifact、streaming、delegation；官方定位也明确：MCP 主要连接 agent↔tool/context，A2A 连接 agent↔agent。

当前判断：

```text
HyAgent Internal Owner/Executor
→ ADS / HyAgent Governance Contract

HyAgent ↔ external independent Agent
→ A2A preferred
```

原因：内部 Owner/Executor 具有 HyAgent 特有 Authority、Responsibility、Review、Acceptance，不应为了协议统一而降级成通用 remote-agent task。

风险：A2A 规范已 1.0，但部分语言 SDK 的 v1 支持仍在快速成熟。V1 先做互操作 PoC / feature flag，不把具体 SDK 实现设成不可替换核心依赖。

---

# 7. Tool / Agent Registry 不重复造协议

HyAgent Catalog 可以统一投影：
- MCP tools/resources；
- native OS/process primitives；
- provider-hosted tools；
- IDE/CLI integrations；
- A2A external agents。

但 Catalog 是 HyAgent capability/authority projection，不是新的通用互操作协议。

核心区分：

`available capability != authorized action`

Tool/Agent discovery 与 Action authorization 必须分离。

---

# 8. Provider / Framework 复用层级

```text
HyAgent Product / Goal / ADS / Authority / Acceptance   BUILD
        ↓
Model Capability Router / Tool Gateway                  BUILD thin governance
        ↓
Provider / Agent Runtime Adapter                        ADAPT
        ↓
Official Provider SDK / MCP SDK / A2A SDK              REUSE
```

任何 Framework 的 session/checkpoint/task 都只能是运行机制，不能成为 Requirement/Product/Goal canonical truth。

---

# 9. Technology Proof

1. OpenAI / Anthropic / Gemini Go SDK 在统一 normalized event contract 下跑通 streaming + tools + structured output；
2. 至少一个 Local / Private Model API endpoint 通过 Provider Adapter 接入，并完成 capability probe；
3. provider-specific capability 不因统一接口丢失；
4. official MCP Go SDK 跑通 local stdio、remote HTTP、auth、cancel/progress；
5. Tool Gateway 能在 MCP call 前执行 Authority/Egress/Approval；
6. provider-managed remote MCP 与 HyAgent-managed MCP 做 latency/security/evidence 对比；
7. HyAgent MCP Server 被 VS Code/Cursor 类客户端消费；
8. A2A v1 remote agent discovery/task/artifact/stream PoC；
9. Model Qualification 用实际 benchmark/eval，而不是手工 feature table。

本地/私有模型 Proof 只验证 API 接入与能力识别，不要求 HyAgent 部署或管理模型 Runtime。

---

# 10. 明确不自研 / 不承担

V1 不自研：
- OpenAI/Anthropic/Gemini REST SDK；
- MCP wire protocol；
- A2A wire protocol；
- 一套替代 MCP 的通用 Tool Plugin Protocol；
- 用模型厂商 session 代替 HyAgent canonical facts。

V1 默认也不承担：
- 本地模型下载与模型文件管理；
- 本地模型推理引擎安装/升级；
- GPU/显存调度；
- 模型 Runtime 生命周期管理。

这些属于模型 Provider / Runtime 产品边界。HyAgent 只通过 API/Adapter 接入。

---

# 11. 外部参考

- OpenAI Go SDK: https://github.com/openai/openai-go
- OpenAI Agents SDK: https://openai.github.io/openai-agents-python/
- Anthropic Go SDK: https://platform.claude.com/docs/en/cli-sdks-libraries/sdks/go
- Google GenAI Go SDK: https://github.com/googleapis/go-genai
- MCP Go SDK: https://github.com/modelcontextprotocol/go-sdk
- MCP Go SDK docs: https://go.sdk.modelcontextprotocol.io/
- A2A: https://a2a-protocol.org/
- Google ADK MCP/A2A: https://google.github.io/adk-docs/
