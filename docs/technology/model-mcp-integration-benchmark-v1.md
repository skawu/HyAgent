# HyAgent Model / MCP Integration Benchmark V1

> 状态：**ACTIVE TECHNOLOGY ANALYSIS**  
> 目的：明确 HyAgent 如何复用主流大模型 API / SDK、如何组织 Provider-neutral 能力，以及 MCP 在 HyAgent 中的运行位置。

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
 ├─ OpenAI-compatible / local
 └─ Future providers
```

Provider Adapter 负责 credential / endpoint、request/response mapping、streaming normalization、structured output、tool call mapping、usage metadata、provider errors/retry hints、capability descriptor、retention/region/egress metadata。

Goal identity、Requirement/Product facts、Owner Authority、Work/Review/Acceptance、Tool side-effect authorization、Experience promotion 始终属于 HyAgent。

---

# 3. 官方 SDK 优先

## OpenAI

优先采用官方 API / SDK。Responses / Agents 能承载 function tool、MCP 等能力。若 HyAgent 要完全控制 Agent loop，可使用 Responses；若某局部能力适合 Agents SDK，可评估其 handoff、guardrail、session、tracing 等机制。

## Anthropic

优先官方 SDK / Messages tool use；Anthropic 同时提供 remote MCP connector 和 client-side MCP helpers。HyAgent 本地/private 工具仍优先由自己持有 MCP client connection，以保留本地治理。

## Gemini

优先 Google GenAI SDK，并利用官方 function calling / structured output / MCP 等能力。

## OpenAI-compatible / local model

作为独立 Adapter 类别，不假定“兼容 OpenAI API = 能力与 OpenAI 等同”；仍需真实 capability probe / certification。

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

至少描述 reasoning/coding quality、structured output reliability、tool calling、parallel tools、MCP、context、multimodal、streaming、latency、cost、region/data retention、source-code egress、qualification version/date/evidence。

不同 Provider / Model 允许不同 prompt、tool exposure 和 context strategy。

---

# 5. MCP 的三种接入模式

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
MCP Client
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

未来可向 Cursor / VS Code / Claude Code / 企业 Agent 暴露受控能力，例如 read Product/Goal/Requirement truth、query capability/evidence、create Evidence/Semantic Change candidate、request approved action。任何 mutation 仍经过 HyAgent Authority。

---

# 6. MCP 不替代什么

MCP 不替代 Agent-to-Agent delegation（优先 A2A）、Goal/Work lifecycle、ADS Owner/Executor Authority、Product facts、Review/Acceptance、Team Shared Truth、Experience governance。

MCP tool call 成功只表示一次工具调用成功，不表示 Work、Goal 或产品通过验收。

---

# 7. Tool Registry / Discovery

HyAgent 内部不需要再造一个“另一套 MCP”。Tool Catalog 可以统一描述 MCP tools、native OS/process primitives、provider-hosted tools、CLI/IDE integrations、A2A external agents，但最终都映射到 HyAgent **Authorized Action**。

`available capability != authorized action`

Tool discovery 与 Action authorization 必须分离。

---

# 8. Agent Runtime Framework 的正确使用方式

HyAgent 不预设“从头写完整 agent loop”。每个机制分别 benchmark：model/tool turn loop、manager/handoff、session/resume、interrupt/human approval、tracing、durable execution、sandbox/workspace、retry/timeout。

可能形成混合结构：

```text
HyAgent Goal Stewardship / ADS       ← 自有 Authority
        ↓
Agent Runtime Adapter                ← 适配
        ↓
Provider SDK / Agent SDK / Workflow  ← 复用机制
        ↓
Model / Tool / MCP
```

OpenAI Agents SDK 已提供 agent/tool/handoff/guardrail/session/tracing；Temporal 提供 crash/network/human-wait 场景的 durable execution；Microsoft Agent Framework 提供 model/tool/MCP/workflow abstractions。HyAgent 应评估是否复用这些机制，而不是全部自己实现。

---

# 9. Technology Selection V2 的验证问题

1. Go 作为主要 local agent runtime 时，各 Provider 官方 SDK 能力是否足够完整？
2. 若最强 Agent SDK 主要为 Python/TypeScript，是否采用独立 worker/adapter，而不是迫使整个 HyAgent 改语言？
3. 哪些 Goal 需要真正 durable workflow engine，哪些用 SQLite state machine 足够？
4. MCP Go SDK 2026-07-28 的 transport/auth/MRTR 是否满足 HyAgent Tool Gateway？
5. Provider-side MCP connector 与 HyAgent-managed MCP 在权限、Evidence、latency/token 上如何选择？
6. A2A 在 external agent integration 中的成熟度是否达到 V1 使用标准？
7. Model qualification 怎样用实际 evaluation 而不是静态 feature list 完成？

这些问题必须进入 Technology Proof，而不是在 Implementation 后再补。
