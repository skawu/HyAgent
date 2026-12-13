# HyAgent 目标技术架构方案

> 文档状态：HISTORICAL ADS BASELINE DRAFT / NON-AUTHORITATIVE  
> 原始项目阶段：ADS  
> 历史关联基线：Issue #2  
> 当前 HyAgent 有效架构：总体架构设计说明书正式 V3（SHA-256 `61664f5beb3c5e1976b8147da7380b2b7113d5aca1b840c3400801c0a57e6027`）  
> 当前有效技术选型：开源复用与技术选型报告正式 V8（SHA-256 `a39249328a6f7447b0dfee30eec8e8d0d104c6b871940422aa3073b79f4bdcd8`）  
> 本文只保留早期 ADS 架构研究，任何模块图或 Agent Runtime 构想均不得自动视为当前批准架构或实施授权。

## 1. 架构目标

HyAgent 的技术架构必须支持以下长期目标：

1. 不绑定单一大模型；
2. 不绑定 GitHub、GitLab、GitCode 等单一平台；
3. 不绑定 Huayan、HyRemoteView 等单一项目；
4. 不把通用 Agent Harness 当作核心竞争力；
5. 支持具体工程领域的深度能力组合；
6. 支持跨项目工程经验的结构化沉淀和复用；
7. 确定性工程治理与概率性 Agent 推理解耦；
8. 所有关键状态、Gate、Evidence、Acceptance 可以机器验证；
9. 支持未来本地执行、受控云模型 API、企业内网 Provider 等部署形态。

---

## 2. 总体架构

```text
┌──────────────────────────────────────────────────────────────┐
│                        HyAgent UI / API                       │
│      Engineering Workspace / Human Decision / CLI / IDE      │
└─────────────────────────────┬────────────────────────────────┘
                              │
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                    Composition Engine                        │
│                                                              │
│   Domain × Scenario × Project × Task                         │
│                                                              │
│   select Domain Packs                                        │
│   select Scenario Profiles                                   │
│   resolve Project Profile                                    │
│   resolve Skills / Patterns / Recipes / Failures              │
└─────────────────────────────┬────────────────────────────────┘
                              │
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                       Context Engine                          │
│                                                              │
│ ADS Rules + Project Context + ADR + Relevant Source + Skills  │
│ + Failure Signatures + Previous Evidence                     │
│                         ↓                                    │
│                    Effective Context                         │
└─────────────────────────────┬────────────────────────────────┘
                              │
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                       Agent Runtime                           │
│                                                              │
│ Planner / Executor / Retry / Replan / Tool Calling / Trace    │
└───────────────┬──────────────────────────────┬───────────────┘
                │                              │
                ▼                              ▼
┌──────────────────────────┐       ┌───────────────────────────┐
│      Model Gateway       │       │    ADS Control Plane      │
│ GPT / Claude / Gemini /  │       │ Task / State / Authority  │
│ Qwen / Local Model       │       │ Gate / Policy / Evidence  │
└──────────────────────────┘       │ Review / Acceptance       │
                                   └─────────────┬─────────────┘
                                                 │
                                    ALLOW / DENY / HUMAN
                                                 │
                                                 ▼
┌──────────────────────────────────────────────────────────────┐
│                       Tool Runtime                            │
│ File / Git / Build / Test / CI / Package / Deploy / Device   │
└─────────────────────────────┬────────────────────────────────┘
                              │
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                    Provider Runtime                           │
│ GitHub / GitLab / GitCode / Jira / Jenkins / Internal        │
│ MCP / REST API / CLI / SDK as transports                     │
└─────────────────────────────┬────────────────────────────────┘
                              │
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                     Evidence & Result                         │
└─────────────────────────────┬────────────────────────────────┘
                              │
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                    Experience Engine                          │
│ Local → Candidate → Accepted → Deprecated / Rejected          │
└──────────────────────────────────────────────────────────────┘
```

---

## 3. 核心分层原则

## 3.1 ADS Control Plane

ADS Control Plane 必须保持确定性，并尽可能不依赖 LLM。

职责：

- Task Model；
- State Machine；
- Authority；
- Claim / Lease；
- Change Identity；
- Execution Contract；
- Gate；
- Policy；
- Evidence；
- Review；
- Acceptance；
- Release；
- Exactly-once / idempotency；
- Version / Compatibility；
- Conformance。

原则：

> Agent 不能绕过 ADS Runtime Gate 直接执行受控 mutation。

## 3.2 Agent Execution Plane

Agent Runtime 负责概率性推理和任务执行：

- Requirement understanding；
- Problem decomposition；
- Planning；
- Code / configuration reasoning；
- Debugging；
- Tool selection；
- Retry / Replan；
- Result explanation。

Agent Runtime 可以基于成熟 Agent SDK/Harness，不要求从零自研基础 Tool Calling、Trace、Sandbox、Long-running execution。

## 3.3 Engineering Knowledge Plane

知识平面是 HyAgent 的长期核心资产之一。

```text
Knowledge Plane
├── Rule
├── Skill
├── Pattern
├── Validation Recipe
├── Failure Signature
├── ADR / Decision
└── Task Template
```

知识对象必须：

- 有稳定 Identity；
- 有版本；
- 有适用范围；
- 有来源 Provenance；
- 有验证方式；
- 有生命周期；
- 可被 Project Profile 引用；
- 可跨项目晋升和复用。

---

## 4. 推荐模块结构

长期 HyAgent 仓库/产品建议形成以下逻辑模块：

```text
hyagent/
├── ads-core/
├── composition-engine/
├── context-engine/
├── skill-engine/
├── experience-engine/
├── agent-runtime/
├── provider-runtime/
├── tool-runtime/
└── model-gateway/
```

当前 ADS 阶段只实现其中与 `ads-core`、schema、knowledge contract、provider semantic、project profile、conformance 直接相关的部分。

---

## 5. ADS Core

## 5.1 Work Model

ADS 不直接使用 GitHub Issue、GitLab Issue 等具体 Provider 对象作为核心模型，而定义统一语义：

- `WorkItem`：需要完成的工作；
- `WorkQueue`：可消费任务集合；
- `Task`：可执行工程任务；
- `ChangeSet`：一个任务产生的一组变更；
- `ChangeRequest`：对 ChangeSet 的审核/合并请求；
- `Review`：变更审核；
- `ValidationRun`：构建、测试、静态检查等验证；
- `Artifact`：构建或交付产物；
- `Release`：发布/交付结果。

GitHub Issue/PR、GitLab Issue/MR、GitCode PR 等只是这些语义对象的 Provider Binding。

## 5.2 State Machine

状态机应描述逻辑状态，不直接复刻某个平台字段。

最小状态示例：

```text
DEFINED
  ↓
READY
  ↓
CLAIMED
  ↓
EXECUTING
  ↓
VALIDATING
  ↓
REVIEWING
  ↓
ACCEPTED
  ↓
COMPLETED
```

异常或分支状态包括：

- BLOCKED；
- FAILED；
- NEED_HUMAN_DECISION；
- RELEASED；
- CANCELLED。

最终状态集合以独立 State Machine Schema 为准。

## 5.3 Authority Model

ADS 应定义工程语义上的 Authority，而不是把 GitHub 权限模型直接当作 ADS 权限模型。

至少区分：

- Work Authority；
- Execution Authority；
- Mutation Authority；
- Change Authority；
- Review Authority；
- Validation Authority；
- Acceptance Authority；
- Release Authority。

同一实体可以承担多个 Authority Role；Executor 可以是 Human、External Agent、HyAgent、CI Bot 等。

## 5.4 Execution Contract

`Execution Contract` 是 ADS Core 与未来 HyAgent Runtime 之间的关键接口。

它描述一次执行允许做什么，而不是描述 Agent 应该“怎么想”。

建议包含：

- task identity；
- execution identity；
- allowed repositories / paths；
- allowed mutation types；
- active branch / change identity；
- required validation；
- required evidence；
- policy constraints；
- security constraints；
- timeout / lease；
- human decision conditions。

当前阶段如果仍使用 JSON/YAML Packet，它应被视为 Execution Contract 的一种序列化载体，而不是 ADS 的核心概念。

---

## 6. Provider Semantic 与 Provider Runtime

### 6.1 三层模型

```text
ADS Semantic
    ↓
Provider Binding
    ↓
Transport
```

示例：

```text
ChangeRequest
    ↓
GitHub Pull Request / GitLab Merge Request / GitCode Pull Request
    ↓
MCP / REST API / CLI / SDK
```

### 6.2 当前 ADS 阶段职责

ADS 当前应完成：

- Provider-neutral semantic contract；
- Provider capability contract；
- Binding schema；
- Reference GitHub binding；
- Mock / synthetic heterogeneous provider conformance。

当前不要求实现完整 GitLab/GitCode Runtime。

### 6.3 HyAgent 阶段职责

未来 HyAgent Provider Runtime 负责：

- GitHub；
- GitLab；
- GitCode；
- Jira；
- Jenkins；
- 内部平台；
- MCP / REST / CLI / SDK 适配。

---

## 7. Project Profile

Project Profile 是跨项目复用的关键边界。

建议 Schema 至少覆盖：

```text
ProjectProfile
├── schema/version
├── identity
├── providers
├── repositories
│   └── topology
├── architecture
├── modules
├── technology_stack
├── toolchain
├── build
├── test
├── validation
├── ci
├── security
├── authorities
├── rules
├── domains
├── skills
├── context_sources
└── compatibility
```

Huayan 特有的 Qt/C++、Designer、Runtime、宿主 Qt、Project 字段、GitHub Project 等都必须进入 Project Profile 或 Provider Binding，不得留在 Generic Core。

---

## 8. Knowledge / Skill Architecture

## 8.1 Skill Contract

Skill 不应等同于 Prompt。建议至少包含：

```text
Skill
├── id
├── version
├── domain
├── scenario
├── applicability
├── prerequisites
├── inputs
├── procedure
├── required_tools
├── validation
├── required_evidence
├── known_failures
├── provenance
├── confidence
└── lifecycle
```

## 8.2 Knowledge Object Lifecycle

建议统一生命周期：

```text
LOCAL
  ↓
CANDIDATE
  ↓
ACCEPTED
  ↓
DEPRECATED
```

以及：

```text
REJECTED
```

一次任务中发现的经验只能先进入 `LOCAL` 或 `CANDIDATE`，不能由 Agent 自动升级为 `ACCEPTED`。

## 8.3 Provenance 与 Portability

知识对象必须明确：

- 来源项目；
- 来源任务/Issue/PR/Commit；
- 适用领域；
- 适用技术栈；
- 是否已跨项目验证；
- 当前 portability level。

这样才能避免把 Huayan 的局部做法错误固化成全局通用 Skill。

---

## 9. Composition Engine（HyAgent 阶段）

Composition Engine 输入：

- Task；
- Project Profile；
- Technology Stack；
- Available Providers；
- Available Tools；
- Domain/Skill Registry。

输出：

- Domain Packs；
- Scenario Profiles；
- Relevant Skills；
- Relevant Patterns；
- Validation Recipes；
- Failure Signatures；
- Tool Capabilities；
- Effective Context requirements。

这是 HyAgent 与固定 Agent 列表最大的架构差异。

---

## 10. Context Engine（HyAgent 阶段）

Context Engine 的目标不是“把仓库尽量多地塞给模型”，而是产生最小充分的 `Effective Context`。

来源：

- ADS Rules；
- Project Profile；
- Architecture；
- Relevant ADR；
- Task / WorkItem；
- Relevant source code；
- Selected Skills；
- Failure Signatures；
- Previous Evidence；
- Current execution state。

Context Engine 应支持：

- 来源追踪；
- 优先级；
- 时效性；
- Token budget；
- 敏感内容过滤；
- 本地/远程模型边界。

---

## 11. Skill Engine（HyAgent 阶段）

Skill Engine 负责：

- Discover；
- Match；
- Rank；
- Load；
- Compose；
- Execute；
- Validate。

Skill Engine 不拥有 Skill 定义权；Skill Schema、生命周期和治理规则来自 ADS/Knowledge Contract。

---

## 12. Experience Engine（HyAgent 阶段）

Experience Engine 负责：

- capture execution trajectory；
- detect candidate experience；
- deduplicate；
- applicability analysis；
- replay / eval；
- promotion proposal；
- deprecation proposal。

Experience Engine 可以使用 LLM 辅助发现候选，但最终晋升必须符合 ADS Knowledge Lifecycle 和 Acceptance 规则。

---

## 13. Tool Runtime 与安全边界

Tool Runtime 不直接把所有工具裸露给 LLM。

建议调用链：

```text
Agent Action Proposal
        ↓
ADS Runtime Gate
        ↓
ALLOW / DENY / HUMAN
        ↓
Tool Runtime
```

Tool Capability 可按风险分级，例如：

- R0：只读；
- R1：可逆本地修改；
- R2：外部平台 mutation；
- R3：发布、部署、生产环境、高风险设备操作。

具体风险模型后续由 Policy Schema 定义。

---

## 14. Model Gateway（HyAgent 阶段）

HyAgent 不绑定单一模型。

```text
Model Gateway
├── OpenAI
├── Claude
├── Gemini
├── Qwen
└── Local Model
```

Model Gateway 至少处理：

- provider abstraction；
- capability metadata；
- task-model routing；
- fallback；
- cost / latency policy；
- local/remote security constraints；
- context policy。

ADS Core 不应依赖 Model Gateway。

---

## 15. Repository Topology 与 Change Model

ADS 不应默认 `1 Task = 1 PR` 永远成立。

长期通用模型应支持：

```text
1 Atomic Task
    ↓
N ChangeSets
    ↓
N ChangeRequests
```

但必须满足：

- 所有 ChangeSet 具有统一 Work Identity；
- Writer/Mutation Authority 可追踪；
- Evidence 能绑定到准确 Change Identity；
- Acceptance 能判断所有必需 ChangeSet 是否完成。

单仓库项目可以通过 Project Profile 收紧为 `1 Task = 1 branch = 1 ChangeRequest`。

---

## 16. Conformance Architecture

ADS Generic Core 是否真正通用，不能靠代码审查看起来“没有 Huayan 字样”来证明。

至少建立三个 Reference Consumers：

1. **Huayan**：GitHub + Qt/C++；
2. **HyRemoteView**：GitHub + Qt/C++；
3. **Heterogeneous Synthetic Consumer**：非 Huayan、非 Qt，并模拟 GitLab/GitCode 等不同 Provider 语义。

要求：

> 三个 Consumer 在 **零修改 ADS Generic Core** 的前提下完成 Profile Load、Preflight、Ready、Claim、Execution Contract、Runtime Gate、Evidence、Review、Acceptance。

只有全部通过，ADS Standalone Baseline 才能宣告成立。

---

## 17. 版本与兼容性

必须尽早定义：

- ADS Core Version；
- Project Profile Schema Version；
- Knowledge Schema Version；
- Provider Contract Version；
- Execution Contract Version；
- Compatibility Matrix；
- Migration Mechanism。

原则：

> ADS 升级不能要求所有 Consumer 同时手工重写配置。

---

## 18. 当前 ADS 与未来 HyAgent 的模块边界

| 模块 | ADS 当前阶段 | HyAgent 阶段 |
|---|---:|---:|
| Task / State / Authority | 实现 | 使用 |
| Claim / Lease / Gate | 实现 | 使用 |
| Evidence / Acceptance | 实现 | 使用 |
| Provider Semantic Contract | 实现 | 使用 |
| Provider Runtime | 仅 Reference/Contract | 完整实现 |
| Project Profile | 实现 | 使用 |
| Skill Schema / Registry | 实现 Contract | 自动发现/执行 |
| Knowledge Lifecycle | 实现 | 自动辅助 |
| Domain Pack Runtime | 不实现 | 实现 |
| Composition Engine | 不实现 | 实现 |
| Context Engine | 只定义所需 Contract | 实现 |
| Agent Runtime | 不实现 | 实现 |
| Model Gateway | 不实现 | 实现 |
| MCP Client Runtime | 不实现 | 实现 |
| Experience Engine | 只定义生命周期 | 实现 |

---

## 19. 架构红线

1. 不把 GitHub API 直接写进 ADS Core 领域模型；
2. 不把 Huayan 特有规则写进 Generic Core；
3. 不用 Prompt 代替强制 Policy；
4. 不允许 Agent 自行定义“完成”；
5. 不把所有工程经验混入 AGENTS.md；
6. 不以固定“角色 Agent”作为领域能力组织方式；
7. 不把 MCP 等 Transport 当作业务语义抽象；
8. 不为未来 HyAgent 提前在 ADS 阶段实现 LLM/Agent Runtime；
9. 不因更换模型而丢失组织工程知识；
10. 不因支持某个新项目而修改 ADS Generic Core，除非发现真正的通用模型缺口。

---

## 20. 当前阶段技术决策

当前阶段技术主线确定为：

> **先完成 Standalone ADS Core：Provider-neutral、Executor-independent、Machine-verifiable、Knowledge-aware。**

随后再以 ADS Core 为内核进入 HyAgent，增加 Agent Runtime、Composition Engine、Context Engine、Skill Engine、Experience Engine、Provider Runtime 和 Model Gateway。

因此，本仓库当前所有开发任务应优先回答：

> 这项改动是否在构建未来 HyAgent 可直接使用的确定性工程核心？

若答案是否定的，应退出当前 ADS 收口范围。