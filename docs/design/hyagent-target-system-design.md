# HyAgent 目标系统设计

> Status: **Design Baseline Draft**  
> Parent: ADS #14  
> Dependency: `ads-hyagent-system-design-baseline.md` / `ads-core-domain-and-execution-design.md`

## 1. 产品目标

HyAgent 的目标不是“再做一个 Coding Agent”，而是建设一个面向具体工程领域的专业工程智能体平台。

核心价值：

1. 把组织的工程知识、Skills、Patterns、Failure Signatures、Validation Recipes 变成可治理资产；
2. 把特定项目的代码、架构、工具链和安全约束变成 Project Intelligence；
3. 基于当前 Task 动态组合专业能力；
4. 由 Agent Runtime 完成概率性分析与执行；
5. 由 ADS Control Plane 对所有关键 mutation、Evidence、Acceptance 做确定性约束；
6. 让模型可以替换，但工程知识、治理和经验不随模型迁移而丢失。

---

# 2. 用户与使用方式

## 2.1 目标用户

- 软件工程师；
- 嵌入式/Linux 工程师；
- Qt/C++ 工程师；
- Rockchip 工程师；
- Web/前端工程师；
- 技术负责人；
- 工程体系负责人；
- 质量/发布负责人；
- 需要沉淀组织工程能力的研发团队。

## 2.2 用户不需要做什么

用户不需要先选择“架构师 Agent / 高级开发 Agent / 测试 Agent”。

用户进入项目后表达真实目标，例如：

- 修复 Qt/QML 花屏；
- 排查 RK3588 MPP 解码异常；
- 完成 Windows/Linux CMake 兼容；
- 对 ZLMediaKit 断流进行根因定位；
- 完成某个跨仓库接口升级；
- 分析并修复构建失败；
- 完成工业边缘部署。

系统根据：

`Task + Project + Domain + Scenario + Available Tools + Policy`

动态构造当前任务所需的工程能力。

---

# 3. 总体架构

```text
┌───────────────────────────────────────────────────────────┐
│                 Engineering Workspace                     │
│ Project / Work / Change / Evidence / Decision / History  │
└───────────────────────────┬───────────────────────────────┘
                            ↓
┌───────────────────────────────────────────────────────────┐
│                   Composition Engine                      │
│ Domain × Scenario × Project × Task                        │
└───────────────────────────┬───────────────────────────────┘
                            ↓
┌───────────────────────────────────────────────────────────┐
│                     Context Engine                        │
│ Effective Context + Provenance + Security + Freshness     │
└───────────────────────────┬───────────────────────────────┘
                            ↓
┌───────────────────────────────────────────────────────────┐
│                     Agent Runtime                         │
│ Understand / Plan / Reason / Retry / Replan / Propose     │
└─────────────┬───────────────────────────────┬─────────────┘
              │                               │
              ↓                               ↓
┌───────────────────────────┐    ┌──────────────────────────┐
│       Model Gateway       │    │    ADS Control Plane     │
│ model/provider abstraction│    │ Authority/Policy/Gate    │
└───────────────────────────┘    └──────────────┬───────────┘
                                                │
                                     ALLOW/DENY/HUMAN
                                                ↓
┌───────────────────────────────────────────────────────────┐
│                       Tool Runtime                        │
│ File / Git / Build / Test / Runtime / Device / Deploy     │
└───────────────────────────┬───────────────────────────────┘
                            ↓
┌───────────────────────────────────────────────────────────┐
│                     Provider Runtime                      │
│ GitHub / GitLab / GitCode / Jira / Jenkins / Internal    │
└───────────────────────────┬───────────────────────────────┘
                            ↓
┌───────────────────────────────────────────────────────────┐
│                Evidence / Result / Experience             │
└───────────────────────────────────────────────────────────┘
```

---

# 4. Engineering Workspace

Workspace 是 HyAgent 的主要用户工作面，不是聊天框包装。

## 4.1 一级对象

用户应该能看到：

- Project；
- Current Product Slice；
- WorkItem / Task；
- Current truth level；
- Execution；
- ChangeSet / ChangeRequest；
- Validation；
- Evidence；
- Review / Acceptance；
- Human Decision；
- Domain/Skill 使用记录；
- Experience candidates；
- history / provenance。

## 4.2 Interaction

支持：

- Chat；
- structured task view；
- diff/review；
- evidence view；
- execution timeline；
- Human Decision UI；
- project configuration；
- Domain/Skill explorer；
- diagnostics。

Chat 是 interaction channel，不是 canonical store。

---

# 5. Composition Engine

## 5.1 输入

```text
Task
ProjectProfile
AvailableProviders
AvailableTools
DomainRegistry
ScenarioRegistry
KnowledgeRegistry
ExecutionPolicy
```

## 5.2 输出

`CompositionPlan`：

```text
- domains[]
- scenarios[]
- skills[]
- patterns[]
- validation_recipes[]
- failure_signatures[]
- tool_capabilities[]
- context_requirements[]
- risk_flags[]
```

## 5.3 原则

- 组合的是能力，不是固定“人格 Agent”；
- 可以 1 个 Agent Runtime 消费多个 Domain/Skill；
- 也可以未来拆为多个协作 runtime，但 Multi-Agent 不是早期前提；
- CompositionPlan 必须有 provenance 和版本。

---

# 6. Context Engine

## 6.1 目标

为当前 execution 生成**最小充分 Effective Context**。

## 6.2 Context Sources

- ADS rules / contract；
- Project Profile；
- current WorkItem / Task；
- architecture docs；
- ADR；
- source code / relevant files；
- build/test config；
- selected Skill/Pattern/Recipe；
- Failure Signatures；
- previous relevant Evidence；
- provider facts；
- current runtime state。

## 6.3 ContextItem

建议：

```text
ContextItem
- id
- source
- type
- truth_level
- freshness
- authority_weight
- relevance
- sensitivity
- token_cost
- integrity_ref
```

## 6.4 Resolution

必须解决：

- conflicting facts；
- stale docs；
- candidate vs accepted；
- project-specific vs generic；
- token budget；
- sensitive data filtering。

Context Engine 不能因为“更相关”而让 Candidate 覆盖 Accepted fact。

---

# 7. Agent Runtime

## 7.1 职责

Agent Runtime 负责：

- goal understanding；
- investigation；
- decomposition；
- planning；
- hypothesis；
- code/config reasoning；
- action proposal；
- retry；
- replan；
- explanation。

## 7.2 不拥有的权力

Agent Runtime 不得自行：

- grant Authority；
- broaden Contract；
- bypass security；
- mark Evidence trusted；
- Accept；
- Release；
- rewrite canonical history。

## 7.3 Agent Loop 与 ADS 的关系

```text
observe
-> reason
-> propose action
-> ADS Gate
-> execute tool if ALLOW
-> observe result
-> produce Evidence
-> continue / replan / stop
```

ADS Gate 是 mutation path 的 mandatory boundary。

---

# 8. Model Gateway

## 8.1 目标

让 HyAgent 不绑定单一模型供应商。

模型是 Runtime Capability，不是 Authority。

## 8.2 Provider capability metadata

至少描述：

- context size；
- tool calling；
- reasoning capability；
- latency/cost；
- multimodal；
- code quality；
- local/remote；
- data policy；
- availability。

## 8.3 Routing

早期可以人工/static route；后续再做 Model Router。

模型选择不能改变工程 Gate。

---

# 9. Tool Runtime

## 9.1 Tool Capability

工具必须声明：

```text
- tool_id
- version
- capabilities
- mutation_class
- trust_zone
- required_authority
- input_schema
- output_schema
- evidence_type
- timeout/liveness
```

## 9.2 Tool action flow

```text
AgentActionProposal
-> resolve ExecutionContract
-> ADS Runtime Gate
-> Tool invocation
-> observed result
-> Evidence record
```

## 9.3 风险级别

建议：

- `R0_READ`
- `R1_LOCAL_REVERSIBLE`
- `R2_LOCAL_DURABLE`
- `R3_PROVIDER_MUTATION`
- `R4_SOURCE_REF_INTEGRATION`
- `R5_RELEASE_DESTRUCTIVE`

具体项目可以收紧。

---

# 10. Provider Runtime

Provider Runtime 实现 Provider Binding，不拥有 Core semantics。

支持对象可以包括：

- GitHub；
- GitLab；
- GitCode；
- Jira；
- Jenkins；
- artifact/package registry；
- internal project system。

Transport 可以是：

- MCP；
- REST；
- CLI；
- SDK。

Transport failure 不允许改变 semantic decision。

---

# 11. Domain / Scenario / Skill System

## 11.1 Domain Pack

Domain Pack 是一个版本化资产集合：

```text
DomainPack
- domain identity
- ontology / terminology
- architecture knowledge
- common tools
- skills
- patterns
- validation recipes
- failure signatures
- eval cases
```

## 11.2 Scenario Profile

把 Domain 能力约束到实际场景。

例如：

`Qt + Embedded + RK3588 + Multimedia`

比“高级 C++ Agent”更能表达真实工程上下文。

## 11.3 Skill Engine

未来 Skill Engine 负责：

- discover；
- match；
- rank；
- load；
- compose；
- validation binding。

Skill Engine 不拥有 Skill lifecycle promotion Authority。

---

# 12. Experience Engine

## 12.1 输入

- execution trace；
- Result/Evidence；
- review findings；
- repeated failures；
- tool diagnostics；
- task outcomes。

## 12.2 输出

只能先形成 Candidate：

- Skill Candidate；
- Pattern Candidate；
- Failure Signature Candidate；
- Validation Recipe Candidate；
- Task Template Candidate；
- ADR proposal。

## 12.3 Promotion

Promotion 需要：

- duplicate check；
- provenance；
- replay/eval；
- applicability；
- portability；
- Authority review。

LLM 只能 propose，不得自行 promote ACCEPTED。

---

# 13. Memory 与 Experience 的边界

HyAgent 不应把聊天 memory 当成组织工程知识。

区分：

- ephemeral conversation context；
- user/project preference；
- project facts；
- accepted knowledge object；
- experience candidate。

项目事实与工程知识必须进入可版本化、可审核的 canonical asset。

---

# 14. Security Architecture

## 14.1 默认原则

- least authority；
- local source boundary；
- secret isolation；
- tool allowlist；
- explicit mutation gate；
- provenance；
- no silent upload；
- no model-derived authority。

## 14.2 Source/local/remote

Project Profile 至少可定义：

```text
source_upload = forbidden|restricted|allowed
remote_model = disabled|allowed
sensitive_paths[]
redaction_rules[]
local_execution_required[]
external_provider_policy[]
```

## 14.3 Untrusted input

Source code、Issue、README、web content 都可能包含 prompt injection / malicious instructions。

Context Engine 和 Tool Runtime 必须把项目内容视为 data，不自动视为 Authority。

---

# 15. Runtime State & Continuity

## 15.1 Long task

长任务不能依赖 hidden chat session 才能恢复。

需要 canonical checkpoint：

```text
- execution_id
- current_phase
- completed_material_step
- next_action
- stop_reason
- resume_trigger
- contract/evidence refs
```

## 15.2 Legal stop reasons

建议：

- `TERMINAL_COMPLETE`
- `HUMAN_DECISION_REQUIRED`
- `AUTHORITY_HANDOFF`
- `LOCAL_EXECUTION_ACTIVE`
- `EXTERNAL_CAPABILITY_BLOCKED`
- `HARD_FAIL_CLOSED`
- `BOUNDED_DEADLINE_OR_LIVENESS_FAIL`

“当前聊天轮次结束”不是合法 stop reason。

---

# 16. 初始 Domain 路线

## HyAgent 0.1 — Qt Engineering

目标不是覆盖整个 Qt，而是完成一个真实、可重复使用的领域闭环。

推荐子域：

- Qt 6 / C++；
- CMake；
- Qt Quick/QML；
- Desktop + basic cross-platform；
- build/link/runtime diagnosis；
- packaging basics。

至少沉淀：

- Qt Project Profile template；
- Qt Domain Pack v1；
- 10~20 个高价值 Skills/Recipes/Failure Signatures；
- 真实项目 E2E；
- eval/conformance cases。

## HyAgent 0.2 — Rockchip / Embedded

在 Qt Domain 基础上引入：

- RK3588；
- Linux/OpenWrt；
- device/BSP；
- multimedia；
- deployment/debug。

验证多 Domain 组合，而不是新建固定“Rockchip Agent”。

---

# 17. HyAgent 0.1 最小可用闭环

```text
用户进入 Project
-> Task intake
-> resolve Project Profile
-> CompositionPlan
-> Effective Context
-> Agent reasoning
-> ADS-authorized tool execution
-> Validation
-> Evidence
-> Review/Acceptance
-> visible result
-> Experience Candidates
```

必须是真实项目任务，不允许只做 toy demo。

---

# 18. 成功指标

系统指标必须来自可信 telemetry：

- Task completion；
- First-pass Machine Gate；
- First-pass Semantic Acceptance；
- rework rounds；
- unnecessary Human escalation；
- scope drift；
- invalid evidence；
- repeated failures；
- Skill reuse；
- Failure Signature reuse；
- cross-project portability；
- time/steps to usable result（有可靠数据时）；
- onboarding friction；
- 用户继续使用意愿。

## 不应作为唯一指标

- 代码生成量；
- token 数；
- Agent 自报“成功”；
- 单次 benchmark 分数。

---

# 19. 与 ADS 开发顺序的关系

HyAgent 目标设计现在就需要明确，但不代表现在立即实现 Agent Runtime。

开发顺序：

```text
ADS/HyAgent System Design
-> ADS Core contracts
-> usable ADS slices
-> cross-project conformance
-> Knowledge-assisted ADS
-> HyAgent 0.1 runtime
-> first Domain Pack
-> real task E2E
```

只有当 ADS 稳定提供 Authority/Contract/Gate/Evidence/Project/Knowledge 基础后，HyAgent Runtime 才进入主实现。

---

# 20. Rebrand / Product Transition Gate

从 ADS 进入 HyAgent 主产品阶段建议至少满足：

1. ADS Standalone minimum kernel 可运行；
2. Project Profile + Provider abstraction 稳定；
3. Huayan + HyRemoteView 至少两个真实 Consumer 已验证；
4. heterogeneous conformance 基本通过；
5. Knowledge Schema 已可用；
6. 首个 Domain Pack 已具备真实资产；
7. Agent Runtime POC 开始；
8. 新增工作的主体已经从 governance migration 转为专业 Agent/Domain 工程。

在此之前仓库/阶段可继续称 ADS，但设计始终以 HyAgent 长期目标校验架构方向。
