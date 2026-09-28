# HyAgent Agent Runtime / Durable Execution 外部基准 V1

> 状态：ACTIVE TECHNOLOGY ANALYSIS
> 目的：判断 HyAgent 哪些 Agent/Workflow 机制应该复用成熟 Framework，哪些必须由 HyAgent 自有主干承担。

## 1. 不能把两个问题混为一谈

### A. HyAgent 产品/治理语义

包括：
- Product / Requirement / Goal；
- Goal Stewardship；
- ADS Owner / Executor responsibility；
- Authority；
- Product Outcome / Alignment；
- Engineering Acceptance / Human Product Acceptance；
- Shared Semantic Truth；
- Experience / Capability Governance。

这些属于 HyAgent 差异化主干，必须 **BUILD / OWN**。

### B. Agent / Workflow 运行机制

包括：
- model turn loop；
- tool calling；
- handoff；
- session / checkpoint；
- retry / timeout；
- human interrupt；
- tracing；
- long-running durability；
- remote agent interoperability。

这些必须优先 **REUSE / ADAPT**。

## 2. OpenAI Agents SDK

当前能力：Agents、tools、handoffs、guardrails、sessions、HITL、tracing，并以 Responses API 为默认模型接口；官方明确指出，如果应用要自己掌握 loop/tool dispatch/state，可以直接使用 Responses API；需要 SDK 管理 turns/tools/handoffs/sessions 时使用 Agents SDK。

评价：
- 能力成熟，适合作为 OpenAI Provider 的高能力 Agent Executor；
- Python / TypeScript 更成熟，不适合直接成为 Go `hyagentd` 的全局治理内核；
- Provider affinity 较强；
- SDK session 不能成为 HyAgent Product/Goal canonical truth。

决策：**ADAPT / OPTIONAL EXECUTOR BACKEND**。

## 3. Google ADK

当前能力：多 Agent、tools、MCP、A2A、多语言 SDK；Go 生态在持续增强。ADK 明确把 MCP 用作 tool/context 集成、A2A 用作跨 Agent 互操作。

评价：
- 对协议生态复用非常有参考价值；
- 可作为 Gemini/Google Agent 生态适配能力；
- 不应把 ADK session / agent hierarchy 等价为 HyAgent ADS/Goal。

决策：**ADAPT / PROVIDER OR EXTERNAL AGENT BACKEND**，不是核心 runtime authority。

## 4. Microsoft Agent Framework

当前能力：agent、sessions、context providers、MCP、workflows、handoff / concurrent / sequential / magentic 等 orchestration；Go SDK 已提供 graph workflow，但截至 2026-08/09 官方仍标记 Go 为 public preview，Declarative Agents、RAG、CodeAct、functional workflows 等尚未齐备。

评价：
- 抽象与 HyAgent 需要的 model/tool/workflow 很接近；
- Go 支持方向值得持续跟踪；
- 当前成熟度不足以成为 HyAgent V1 的硬依赖；
- 可以作为 Framework Adapter PoC 对象。

决策：**WATCH / ADAPT PoC，不作为 V1 核心依赖**。

## 5. LangGraph

当前能力：graph state、checkpoint、durable execution、HITL、fault tolerance、time travel；Python/JS 生态成熟。

评价：
- checkpoint / interrupt 机制成熟；
- graph state 如果成为 canonical workflow truth，会与 HyAgent Goal/ADS state 重叠；
- Python/JS runtime 与当前 Go local core 增加常驻语言成本；
- 适合作为特殊 executor backend 或设计参考。

决策：**ADAPT OPTIONAL / REFERENCE，不作为核心 truth engine**。

## 6. Temporal

当前能力：跨 crash/network outage/multi-day human wait 的 durable execution；适合长时间、关键业务、分布式 Workflow。

评价：
- 可靠性很强；
- 引入 Temporal Server/Worker/operational model 对单机 Desktop V1 过重；
- 对未来 Team/Enterprise Runner、无人值守长任务、跨机器流程非常有价值；
- Workflow state 仍不能成为 Product/Goal canonical truth。

决策：
- **Desktop V1：不作为基础依赖**；
- **Team/Enterprise Remote Runner：保留 ADAPT 候选**，有真实 durability/scale 需求时引入。

## 7. HyAgent V2 Runtime 决策

不采用“选择一个通用 Agent Framework，然后让 HyAgent 全部建立在其对象模型上”。

推荐结构：

```text
HyAgent Goal Stewardship / ADS Governance       BUILD
        │
        ├─ Durable Goal State（local semantic DB） BUILD
        │
        ├─ Agent Runtime Adapter                 BUILD thin adapter
        │     ├─ Native Go Agent Loop            ADAPT official provider SDKs
        │     ├─ OpenAI Agents Worker            OPTIONAL ADAPT
        │     ├─ Google ADK / external agent      OPTIONAL ADAPT/A2A
        │     └─ future Framework adapters
        │
        ├─ Tool Gateway                          BUILD governance
        │     └─ MCP official SDK                REUSE
        │
        └─ Remote Agent Gateway
              └─ A2A                             REUSE/ADAPT
```

### Native Go Agent Loop 的边界

HyAgent 允许自有一个**薄运行循环**，只负责：
- 调用 provider adapter；
- 处理 normalized model events；
- 请求 Authorized Tool；
- 接收 tool result；
- cancellation / retry budget；
- 将运行事件写入 Execution/Evidence。

它不重新实现：
- 模型 HTTP SDK；
- MCP wire protocol；
- A2A；
- 通用 workflow DSL；
- 分布式 durable execution platform；
- tracing backend。

这是“自有语义、复用机制”的最小实现。

## 8. 为什么暂不把 Temporal/LangGraph/MS Agent Framework 设为 mandatory

1. HyAgent Desktop 必须 local-first、低基础设施依赖；
2. Goal/ADS state 已是核心产品语义，不能让 Framework state 反向成为事实源；
3. 不同 Provider/Framework 的成熟语言不同；
4. 通过 Adapter 保留后续复用能力，比现在锁定单一 Framework 更符合 Provider-neutral；
5. V1 可以先证明自己的最小 Goal → Agent → Tool → Evidence 闭环，再用真实压力决定是否购买更重 runtime。

## 9. 强制 Technology Proof

- Native Go loop + OpenAI/Anthropic/Gemini 官方 SDK；
- MCP stdio + remote HTTP tool loop；
- crash/restart 后 Goal/Execution 恢复；
- Human interrupt / resume；
- OpenAI Agents SDK adapter PoC；
- A2A remote agent PoC；
- 对一个 multi-hour / interrupt case 评估 SQLite state machine 与 Temporal 的边界。

## 10. 外部参考

- OpenAI Agents SDK: https://openai.github.io/openai-agents-python/
- Temporal Durable AI: https://docs.temporal.io/ai
- Microsoft Agent Framework: https://learn.microsoft.com/en-us/agent-framework/
- LangGraph persistence/checkpoint: https://docs.langchain.com/
- Google ADK: https://google.github.io/adk-docs/
