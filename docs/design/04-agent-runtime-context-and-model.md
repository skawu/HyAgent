# 04 — Agent Runtime、Context 与 Model

## 1. Agent Runtime 的职责

Agent Runtime 负责概率性工作：目标理解、问题分解、方案生成、调试推理、工具选择、重试和重规划。它不负责 Authority 分配、Acceptance 或 Release。

```mermaid
flowchart LR
    G[Goal] --> P[Planner]
    P --> C[Context Request]
    C --> X[Context Engine]
    X --> P
    P --> A[Action Proposal]
    A --> CP[Control Plane]
    CP -->|ALLOW| T[Tool Runtime]
    CP -->|DENY| P
    CP -->|HUMAN| H[Human Decision]
    T --> O[Observation]
    O --> P
```

## 2. Runtime 内部结构

Agent Runtime 不从一开始设计成多 Agent 网络。第一阶段采用单任务 Runtime + 明确可插拔策略：

- Goal Interpreter；
- Planner；
- Action Proposer；
- Observation Reducer；
- Retry / Replan Controller；
- Result Composer；
- Trace Recorder。

只有真实场景证明需要独立并行角色时，才引入 sub-agent / multi-agent orchestration。

## 3. Composition Engine

Composition 输入：

- Task；
- Project Profile；
- Domain Registry；
- Scenario Registry；
- available tools/providers；
- security policy；
- runtime capability。

输出：

- Domain Packs；
- Scenario Profiles；
- Skills；
- Patterns；
- Validation Recipes；
- Failure Signatures；
- required tools；
- context requirements。

```mermaid
flowchart TB
    T[Task] --> C[Composition Engine]
    P[Project Profile] --> C
    D[Domain Registry] --> C
    S[Scenario Registry] --> C
    R[Runtime Capability] --> C
    C --> E[Execution Capability Set]
```

组合结果是显式、有版本、有 provenance 的 manifest，不是运行时隐式 Prompt 拼接。

## 4. Context Engine

Context Engine 的目标是“最小充分”，不是“尽可能多”。

上下文来源：

- Project Profile；
- architecture / ADR；
- WorkItem / Task / Contract；
- relevant source；
- Domain/Skill；
- prior Evidence；
- Failure Signature；
- current runtime state。

每个 Context item 至少记录：

```text
source
subject
version/ref
truth_level
freshness
sensitivity
relevance
retention
```

Context Engine 要处理三类冲突：

1. stale 与 current；
2. candidate 与 accepted；
3. project-specific 与 generic。

## 5. 上下文预算

Context budget 同时考虑：

- token/size；
- latency；
- privacy；
- remote-model boundary；
- source locality；
- retrieval confidence。

源码默认不离开 Project Profile 定义的信任边界。远程模型需要源码时，先经过 data policy 和 redaction/filter。

## 6. Model Gateway

Model Gateway 负责不同模型 Provider 的统一调用，不拥有业务语义。

```mermaid
flowchart LR
    AR[Agent Runtime] --> MG[Model Gateway]
    MG --> OAI[OpenAI-compatible]
    MG --> CLAUDE[Anthropic adapter]
    MG --> GEM[Gemini adapter]
    MG --> QWEN[Qwen adapter]
    MG --> LOCAL[Local Model adapter]
```

统一能力描述包括：

- context window；
- tool calling；
- structured output；
- reasoning mode；
- multimodal；
- streaming；
- data residency；
- latency/cost class。

Runtime 依据任务需求选择 Capability，不在 Core 中硬编码模型名。

## 7. 模型路由策略

初期不做复杂自动路由。推荐顺序：

1. Project / Organization policy 先限制可用模型；
2. Task 需要的 capability 过滤；
3. 用户或项目设置选择默认模型；
4. 只有有真实数据后再引入 cost/latency/quality routing。

模型切换不能改变 Authority、Contract、Gate 或 Evidence 规则。

## 8. MCP 的位置

MCP 是 Tool/Context 生态接入协议，不是 HyAgent 的内部领域模型。

HyAgent 支持 MCP Client/Server Adapter，用于连接外部工具、数据和 UI 扩展；MCP Task、Tool、Resource 等概念通过 Adapter 映射到 HyAgent semantic，不直接取代 WorkItem、Execution、Evidence 等对象。

## 9. Trace 与可解释性

保存可审计 execution trace：输入事实、选中的 Skill、Action Proposal、Policy Decision、Tool Observation、Result 和 Evidence 引用。

不保存或暴露模型私有 chain-of-thought；产品需要的是可复核的工程决策依据和证据路径。
