# HyAgent Technology Ecosystem Refresh — 2026-09-28

> 状态：CURRENT EXTERNAL FRESHNESS EVIDENCE  
> 目的：在 Technology Selection V3 增量协调前，检查 V2 依赖的关键外部生态是否发生足以推翻既有选型的变化。

## 1. 结论

未发现需要推翻 Technology Selection V2 核心技术方向的外部变化。

但发现两项需要进入 V3 的现实更新：

1. MCP 官方 Go SDK 已支持 2026-07-28 协议，协议生命周期出现 stateless 模式，roots / sampling / logging 在该协议版本被正式 deprecated；HyAgent 不能把这些旧特性作为核心依赖。
2. A2A 1.0 与官方 Go SDK 已明显成熟，V2 中“Go SDK maturity 可能不足”的风险下降；A2A 可从“SDK 成熟度实验”调整为“可选外部 Agent 互操作候选”，但仍不是 HyAgent 内部 ADS/Goal 主干。

## 2. Qt

官方信息：Qt 6.8 LTS 仍处于长期维护周期，维护期到 2029-10。

结论：

- Qt 6.8 LTS + C++20 + Qt Quick/QML：**RETAIN**；
- Qt 仍只承担 Human-facing Product Workbench，不扩张为自研完整 IDE。

Source:
- https://www.qt.io/blog/qt-6.5-reaches-end-of-support
- https://www.qt.io/blog/qt-6.8-released

## 3. Go

Go 1.27 已于 2026-08-19 发布；2026-09-01 已发布 Go 1.27.1。

结论：

- `hyagentd` Go 1.27 line：**RETAIN**；
- 实现基线应 pin 到受支持的 1.27.x patch，而不是把 `1.27.0` 写死成永久版本。

Source:
- https://go.dev/blog/go1.27
- https://go.dev/doc/devel/release

## 4. Model Provider Official Go SDK

当前 OpenAI、Anthropic、Google 均继续存在活跃官方 Go SDK 路线。

结论：

- Official SDK first：**RETAIN**；
- Provider Adapter 继续采用 capability-oriented contract，不做最低公分母 `prompt -> text`；
- SDK session / provider thread / hosted state 不获得 HyAgent Goal / Product canonical authority。

Source:
- https://github.com/openai/openai-go
- https://github.com/anthropics/anthropic-sdk-go
- https://github.com/googleapis/go-genai

## 5. MCP

官方 Go SDK 当前支持 MCP 2026-07-28，并继续兼容多个旧协议版本。2026-07-28 引入新的 stateless lifecycle；roots / sampling / logging 被 deprecated 并处于兼容窗口。

结论：

- Official MCP Go SDK：**RETAIN**；
- V3 Proof 必须覆盖 protocol negotiation 与 2026-07-28；
- HyAgent 核心能力不得依赖 deprecated roots / sampling / logging；
- MCP 仍只解决 Tool / Resource / Prompt interoperability，不承担 Goal / ADS / Acceptance。

Source:
- https://go.sdk.modelcontextprotocol.io/
- https://github.com/modelcontextprotocol/go-sdk

## 6. A2A

A2A 已有 1.0 protocol 与官方 Go SDK；Go SDK 持续维护并提供 client/server、多 transport 与 compatibility 能力。

结论：

- A2A external-agent interoperability：**RETAIN / OPTIONAL**；
- 不再把“是否存在成熟 Go SDK”作为主要 blocker；
- 是否进入默认产品路径仍由真实用户场景、互操作需求、Authority/Evidence mapping PoC 决定；
- HyAgent 内部 Owner / Executor 继续使用 HyAgent ADS contract，不用 A2A task state 替代 Goal truth。

Source:
- https://a2a-protocol.org/latest/sdk/
- https://github.com/a2aproject/a2a-go

## 7. Freshness Decision

外部生态刷新结果：

- 核心技术栈无强制替换；
- MCP validation recipe 必须升级；
- A2A maturity risk 下调；
- Technology V3 的主要变化来自 Product V5 / Architecture V3 / Detailed Design V2 新语义，而不是外部框架替换。
