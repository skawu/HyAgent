# ADS / HyAgent 系统设计基线

> Status: **Design Baseline Draft**  
> Decision source: ADS #14  
> Design principle: **系统设计完整，实施采用可用垂直切片，迁移服从目标设计。**

---

## 0. 文档目的与边界

本文不是 Huayan ADS 当前实现说明，也不是迁移清单。

本文定义：

1. ADS 到底是什么系统；
2. HyAgent 到底是什么产品；
3. 两者边界、关系和演进路径；
4. ADS Core 必须拥有的通用工程语义；
5. Authority、Capability、Execution、Evidence、Review、Acceptance 如何形成可信闭环；
6. Provider、Project、Repository、Knowledge、Domain、Skill 如何与 Core 解耦；
7. 后续 HyAgent Runtime 如何建立在 ADS 上；
8. 什么能力属于 Current ADS、Future ADS、HyAgent；
9. 如何从设计反推出 Capability Map、Usable Slice、Migration Map 和 WBS。

本文设计目标不由 Huayan 当前代码结构决定。Huayan 只是一个重要 Source Implementation、Reference Consumer 和 Provenance Source。

---

# D0 — Design Authority & Fact Model

## D0.1 事实层级

ADS/HyAgent 必须显式区分四类工程事实：

### Release Truth
已经完成正式 Acceptance，并进入发布/冻结事实。

### Development Truth
已经通过当前开发基线的设计/工程 Gate，可作为后续开发依赖，但尚未形成正式 Release。

### Candidate
仍在设计、实现、Review、Acceptance 或实验过程中的候选事实。

### Historical Evidence
只用于 provenance、复盘、兼容性和迁移判断，不具有当前运行 Authority。

约束：

- Candidate 不得冒充 Development/Release Truth；
- Historical Evidence 不得因为“代码曾经存在”而自动成为目标设计；
- Development Truth 与 Release Truth 可以不同，但必须有明确 Compatibility/Promotion 规则。

## D0.2 Design Authority

设计 Authority 按以下顺序解释：

`Human Owner decision`
`> Accepted Design Baseline / ADR`
`> Versioned Contract / Schema`
`> Accepted implementation / release`
`> Project Profile / Provider Binding`
`> WorkItem / Task / Execution facts`
`> Runtime observation / telemetry`
`> Candidate / Historical Evidence`

Implementation 不能反向定义 Product/Architecture Truth。

## D0.3 设计变更

关键设计变化必须满足：

`Problem -> Evidence -> Proposed Change -> Impact -> Compatibility -> Decision -> Supersession`

禁止通过修改实现代码悄悄改变 Core semantics。

---

# D1 — Product & System Definition

## D1.1 ADS 的产品定义

ADS（AI Development System）是：

> **面向 AI/Agent 参与的软件工程活动，提供确定性工程控制、权限边界、执行合同、证据、评审、验收、兼容性与可追溯性的通用 Engineering Control System。**

ADS 不是 Coding Agent，也不是 LLM Harness。

ADS 的主要职责是回答：

- 当前工作是什么；
- 谁拥有什么 Authority；
- 哪些能力当前可用；
- 某次执行被允许做什么；
- 哪些 mutation 合法；
- 什么证据可信；
- 结果是否可接受；
- 哪个事实是当前 Truth；
- 是否允许进入下一生命周期阶段。

## D1.2 HyAgent 的产品定义

HyAgent 是：

> **建立在 ADS Control Plane 之上的专业工程智能体平台，通过 Domain、Scenario、Project、Task、Skill、Context、Tools 和 Model 的动态组合，为特定工程领域完成端到端真实工程任务。**

HyAgent 不是“很多固定角色 Agent 的集合”。

核心组合模型：

`Domain × Scenario × Project × Task`

## D1.3 ADS 与 HyAgent 的关系

```text
HyAgent
├── Engineering Workspace
├── Composition Engine
├── Context Engine
├── Agent Runtime
├── Skill / Experience Engine
├── Model Gateway
├── Tool Runtime
├── Provider Runtime
└── ADS Control Plane
```

ADS 是 HyAgent 的确定性控制内核，但 ADS 可以独立存在并服务外部 Agent、Human、CI 或其它 Executor。

## D1.4 Consumer Project

Huayan、HyRemoteView 以及未来项目是 ADS/HyAgent 的 Consumer，而不是 ADS Core 的实现特例。

Consumer 差异通过以下方式表达：

- Project Profile；
- Provider Binding；
- Project Rules；
- Project Skills；
- Project Validation；
- Domain/Scenario enablement；
- Security policy。

---

# D2 — ADS Core Domain Model

## D2.1 设计原则

ADS 不建立一个“大一统万能状态机”。

必须将不同生命周期分开：

- Work lifecycle；
- Execution lifecycle；
- Change lifecycle；
- Review/Acceptance lifecycle；
- Release lifecycle；
- Knowledge lifecycle。

它们通过稳定 identity 和 transition contract 关联。

## D2.2 核心对象

### Project
一个工程治理边界。持有 Profile、Repository Topology、Authority Mapping、Policy 和 Compatibility。

### Repository
代码/文档/资产的版本化容器。Repository 不等于 Project；一个 Project 可以包含多个 Repository。

### WorkItem
用户/项目希望达成的工程目标。可以是 Feature、Bug、Architecture Work、Governance Work 等。

### Task
从 WorkItem 分解出的**可执行、可验证、可关闭**的原子工作单元。

### WorkQueue
满足某一 admission policy 的 Task 集合投影。它不是必须存在的物理数据库。

### Execution
一次具体执行尝试。Task 可以有多个 Execution；Execution 必须绑定 exact Contract 和 baseline。

### Assignment
把某个 Execution 授予某个 Executor 的可审计关系。并非所有 Execution 都要求 Worker-pool Assignment；Owner Direct Execution 可以没有独立 Assignment。

### Claim
在需要竞争性获取执行权的场景下，对某个 Execution/Task 的原子占用语义。

### Lease
Claim/Assignment 的时效或活性约束。Lease 是并发治理工具，不是所有 Task 的必填业务状态。

### Workspace
可执行 mutation/build/test/runtime 的物理或逻辑资源。

### ChangeSet
一次 Execution 实际产生的变更集合。

### ChangeRequest
请求 Review/Integration 的变更载体。GitHub PR / GitLab MR 只是 Provider Binding。

### ValidationRun
一次可追溯验证执行，记录 scope、environment、command、result 和 provenance。

### Evidence
支持某个声明、Gate 或 Acceptance 的可验证事实。

### Review
对设计、实现、Evidence、Change 等对象进行的责任性判断。

### Acceptance
拥有 Acceptance Authority 的角色对目标是否满足合同的最终工程判定。

### Release
将 Accepted 事实提升为正式可分发/可依赖 Truth 的过程与产物。

### Authority
某个角色对某类语义动作的合法决策权。

### Capability
某个 runtime/tool/executor **能否完成某类动作**的事实。Capability 不产生 Authority。

### Policy
约束行为是否合法的规则。

### Gate
在某个 lifecycle 边界给出的确定性判定。

## D2.3 关键不变量

- `Authority != Capability`；
- `Project != Repository`；
- `WorkItem != Task != Execution`；
- `Task state != Execution state`；
- `ChangeSet != ChangeRequest`；
- `Evidence != self-report`；
- `merged != accepted`；
- `chat != canonical authority`；
- `candidate != truth`；
- `one physical mutable workspace -> at most one active writer`；
- 一个 Executor 的强能力不能提升其语义 Authority。

## D2.4 Work 生命周期

建议最小语义：

`DEFINED -> READY -> IN_PROGRESS -> REVIEW -> ACCEPTED -> COMPLETED`

旁路：

- `BLOCKED`
- `HUMAN_DECISION`
- `CANCELLED`

具体项目可以通过 Profile 映射外部状态，但不得随意重定义 Core 语义。

## D2.5 Execution 生命周期

建议最小语义：

`PLANNED -> AUTHORIZED -> RUNNING -> RESULT_READY -> TERMINAL`

旁路：

- `WAITING_EXTERNAL`
- `FAIL_CLOSED`
- `ABORTED`

REWORK 通常创建新的 Execution generation，而不是篡改已完成 Execution 的 provenance。

---

# D3 — Authority & Execution Model

## D3.1 Role-first Authority

唯一合法关系：

`Human/Organization assignment -> Semantic Role -> Authority`

禁止：

- local/remote -> Authority；
- model/provider/client -> Authority；
- workspace/path -> Authority；
- GitHub token/write capability -> Authority。

## D3.2 Core Authority Types

Generic ADS 不硬编码 Huayan `HR-*` ID，但至少支持以下 Authority scopes：

- Product / Requirement Authority；
- Architecture Authority；
- Planning / Delivery Authority；
- Engineering-System Authority；
- Execution Authority；
- Mutation Authority；
- Review Authority；
- Acceptance Authority；
- Release Authority；
- Knowledge Promotion Authority。

Project Profile 将这些语义映射到项目角色。

## D3.3 Owner Direct Execution First

当拥有 Authority 的 Owner 当前 runtime 已具备所需 Capability 时，Owner 应直接完成该工作。

只有存在可证明 capability gap 时，才委托 Executor 做 bounded mechanical execution。

Delegation 只转移 Execution Capability，不转移 Authority。

## D3.4 Execution Modes

ADS 目标支持至少四种执行模式。

### Mode A — Owner Direct
Owner 有 Authority 且具备 Capability，直接完成分析、设计、Provider mutation、Review、Acceptance 等工作。

### Mode B — Bounded Delegated Execution
Owner 冻结 exact Execution Contract，将有限本地 edit/build/test/runtime work 委托 Executor。

这是当前 accepted Owner-centric 模型的基础形态。

### Mode C — Worker Acquisition / Assignment Loop
注册 Worker 从 **Owner-admitted Ready projection** 中机械 acquire Execution。

Worker 只能做：

- compatibility check；
- deterministic acquire；
- execute authorized contract；
- publish canonical Result/Evidence；
- release/recycle；
- acquire next eligible work。

Worker 不拥有：

- 产品优先级；
- 架构决策；
- Scope expansion；
- Acceptance；
- Release。

当前 Huayan #2776 属于该目标的 Candidate evidence；未 Acceptance 前不能作为 Standalone ADS current runtime。

### Mode D — Automation / CI Executor
CI Bot、build farm、validation runner 等可作为受限 Executor，只获得其 Contract 规定的 Authority/Capability。

## D3.5 Execution Contract

Execution Contract 定义“允许做什么”，至少包括：

- contract/version；
- Project / WorkItem / Task / Execution identity；
- authority source；
- executor requirements；
- baseline / truth reference；
- repositories / workspace constraints；
- allowed mutation；
- allowed/forbidden paths；
- Change identity / branch policy；
- required work；
- required validation；
- required evidence；
- security constraints；
- stop conditions；
- result schema；
- amendment history。

自然语言 Prompt 可以解释 Contract，但不能替代 Contract Authority。

## D3.6 Concurrency / exactly-once

ADS 必须支持：

- exact execution identity；
- generation；
- CAS / arbitration where required；
- one active writer per mutable workspace；
- Result exactly-once publication semantics；
- duplicate successor prevention；
- stale generation fail-closed；
- ambiguous mutation outcome 不盲目 retry。

---

# D4 — Provider / Project / Repository Model

## D4.1 三层模型

```text
ADS Semantic
    ↓
Provider Binding
    ↓
Transport
```

例如：

```text
ChangeRequest
    ↓
GitHub Pull Request / GitLab Merge Request / GitCode Pull Request
    ↓
MCP / REST / CLI / SDK
```

## D4.2 Provider Capability

Provider Binding 必须显式声明 Capability，例如：

- read repository；
- create/update WorkItem；
- create branch/ref；
- create/update ChangeRequest；
- review；
- merge；
- release；
- project-board mutation；
- artifact access。

缺失 Capability 不得通过“聊天声明已完成”绕过。

## D4.3 Project Profile

Project Profile 至少覆盖：

- identity；
- repositories / topology；
- providers；
- semantic role mapping；
- technology stack；
- architecture/modules；
- build/test/validation；
- security；
- repository policy；
- development/release policy；
- enabled domains/scenarios；
- rules/skills；
- context sources；
- compatibility。

## D4.4 Git Flow

Git Flow、branch naming、merge method、development/release truth 不是 ADS Core 常量。

它们属于 Project / Repository Policy。

ADS Core 只要求：

- change identity 可证明；
- baseline 可证明；
- integration legality 可验证；
- release truth 可追溯。

---

# D5 — Knowledge / Domain / Skill / Experience Model

## D5.1 Domain Pack

Domain Pack 表达长期专业工程知识域，例如：

- Qt；
- Rockchip；
- Multimedia；
- Streaming Media；
- Industrial Edge；
- Web/Vue；
- Digital Twin。

Domain Pack 不是 Agent 实例。

## D5.2 Scenario Profile

Scenario Profile 表达具体工程场景，例如：

- Qt Embedded；
- Cross-platform Build；
- Rockchip Debugging；
- Offline Deployment；
- Video Pipeline Diagnosis。

## D5.3 Knowledge Objects

一级对象：

- Rule；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- ADR / Decision；
- Task Template。

## D5.4 Skill Contract

Skill 至少包含：

- id/version；
- domain/scenario；
- applicability；
- prerequisites；
- inputs；
- procedure；
- required tools；
- validation；
- required evidence；
- known failures；
- provenance；
- confidence；
- lifecycle；
- portability。

## D5.5 Experience Lifecycle

```text
LOCAL -> CANDIDATE -> ACCEPTED -> DEPRECATED
                     \-> REJECTED
```

晋升 ACCEPTED 至少考虑：

- provenance；
- replay/validation；
- applicability；
- duplication；
- cross-project evidence；
- Authority approval。

一次成功任务不能自动成为组织知识。

---

# D6 — HyAgent Runtime Target Architecture

## D6.1 目标分层

```text
┌──────────────────────────────────────────────┐
│ Engineering Workspace / API / CLI / IDE     │
└──────────────────────┬───────────────────────┘
                       ↓
┌──────────────────────────────────────────────┐
│ Composition Engine                           │
│ Domain × Scenario × Project × Task           │
└──────────────────────┬───────────────────────┘
                       ↓
┌──────────────────────────────────────────────┐
│ Context Engine                               │
│ Effective Context + provenance + security    │
└──────────────────────┬───────────────────────┘
                       ↓
┌──────────────────────────────────────────────┐
│ Agent Runtime                                │
│ reason / plan / retry / replan / propose     │
└──────────────┬───────────────────────────────┘
               │ action proposal
               ↓
┌──────────────────────────────────────────────┐
│ ADS Control Plane                            │
│ Authority / Contract / Policy / Gate         │
└──────────────┬───────────────────────────────┘
               │ ALLOW / DENY / HUMAN
               ↓
┌──────────────────────────────────────────────┐
│ Tool Runtime                                 │
│ file/git/build/test/runtime/device/deploy    │
└──────────────┬───────────────────────────────┘
               ↓
┌──────────────────────────────────────────────┐
│ Provider Runtime                             │
│ GitHub/GitLab/GitCode/Jira/Jenkins/internal  │
└──────────────┬───────────────────────────────┘
               ↓
┌──────────────────────────────────────────────┐
│ Evidence / Result / Experience               │
└──────────────────────────────────────────────┘
```

Model Gateway 为 Agent Runtime 提供可替换模型能力，不参与 Authority 判定。

## D6.2 Composition Engine

输入：Task、Project Profile、available tools/providers、Domain/Skill Registry。

输出：

- selected Domain Packs；
- Scenario Profiles；
- Skills；
- Patterns；
- Validation Recipes；
- Failure Signatures；
- context requirements。

## D6.3 Context Engine

Context Engine 产生最小充分 Effective Context，而不是“塞满所有仓库”。

必须考虑：

- provenance；
- priority；
- freshness；
- token budget；
- sensitive data；
- local/remote model boundary；
- stale/candidate fact filtering。

## D6.4 Agent Runtime

负责概率性工作：

- understanding；
- decomposition；
- planning；
- reasoning；
- tool proposal；
- retry/replan；
- explanation。

Agent Runtime 不拥有：

- Acceptance；
- Release；
- Authority assignment；
- bypass Runtime Gate。

---

# D7 — Security / Trust / Evidence / Compatibility

## D7.1 Trust Zones

至少区分：

- Human/Organization Authority；
- ADS deterministic control；
- Agent reasoning；
- Local workspace/tool；
- external Provider；
- remote model/API；
- untrusted project input/source/content。

## D7.2 Data Boundary

Project Profile 必须可表达：

- source code 是否允许离开本地；
- remote model 是否允许；
- 哪类文件/内容可发送；
- secret/credential redaction；
- artifact retention；
- audit requirements。

## D7.3 Mutation Risk

工具动作至少按风险区分：

- Read-only；
- Local reversible mutation；
- Local durable mutation；
- Provider metadata mutation；
- Source/ref mutation；
- Merge/Release；
- destructive/irreversible action。

不同风险要求不同 Authority、Evidence 和 Gate。

## D7.4 Evidence Trust

Evidence 必须带 provenance。

来源至少区分：

- Tool-observed；
- Provider-observed；
- Runtime-observed；
- Agent self-reported；
- Human-observed。

Agent self-report 不能单独证明关键 mutation、test PASS、merge 或 Acceptance。

## D7.5 Version / Compatibility

至少版本化：

- ADS Core；
- Project Profile Schema；
- Execution Contract；
- Result/Evidence Contract；
- Provider Contract；
- Knowledge Schema；
- HyAgent Runtime API。

必须有 Compatibility Matrix 和 migration rule。

---

# D8 — End-to-End Scenarios & Conformance

## S1 Owner Direct

`WorkItem -> Owner Authority -> Capability available -> direct action -> Evidence -> Review/Acceptance`

验证：不因存在 Executor 而强制 delegation。

## S2 Bounded Local Execution

`Owner -> capability gap -> exact Contract -> Executor -> guarded mutation/build/test -> Result/Evidence -> Owner Review`

验证：packet 外 Authority = 0；wrong/stale/ambiguous => zero mutation。

## S3 Worker Acquisition（Future ADS）

`Owner-admitted READY projection -> Worker acquire -> exact Assignment -> execute -> Result/readback -> recycle -> available`

验证：Worker 不创造 roadmap/priority/scope/acceptance。

## S4 REWORK

`Review = REWORK -> correction Contract/generation -> execute -> fresh Evidence -> Review`

验证：不要求 Human 作为普通 continue button。

## S5 HUMAN_DECISION

只有真实产品/架构/风险/Authority 决策才进入 Human Decision。

## S6 Workspace Safety

stale head / wrong branch / dirty unattributable state / foreign writer / ambiguous identity 均 fail-closed。

## S7 Multi-repo Project

一个 WorkItem 可以关联多个 Repository / ChangeSet / ChangeRequest，但保持一个 Work identity 和明确 Acceptance。

## S8 Provider Variation

同一 Core semantic 用 GitHub binding 与 synthetic GitLab-like binding 执行，无需修改 Core。

## Reference Consumers

### Huayan
复杂真实项目、GitHub、Qt/C++、严格工程治理。

### HyRemoteView
第二真实项目，用来暴露 Huayan-specific 假设。

### Heterogeneous Consumer
非 Qt、不同 build/test、不同 provider semantics、不同 repository topology。

---

# D9 — Development Target & Roadmap

## D9.1 Design Gate First

在实现分解前必须完成：

`D0-D8 coherent`
`-> Architecture walkthrough`
`-> reference scenarios walkthrough`
`-> unresolved design decisions classified`
`-> Human design gate`

只有 Design Gate PASS 后，才建立正式 Capability/WBS。

## D9.2 Capability Map

设计冻结后按以下能力域分解：

1. Design/Contract Foundation；
2. ADS Work & Authority Core；
3. Execution Control；
4. Evidence/Review/Acceptance；
5. Provider Semantic & Binding；
6. Project Profile；
7. Compatibility & Conformance；
8. Knowledge Contract；
9. Worker Runtime（若已进入 Accepted target）；
10. HyAgent Composition/Context/Runtime；
11. Domain Pack / Skills；
12. Workspace/UI。

## D9.3 Product Slices

### Slice A0 — Design-backed Bootstrap
真实 Owner + bounded Executor 完成真实 ADS task；所有 Contract/Evidence 均符合目标设计。

### Slice A1 — Standalone ADS Minimum Kernel
ADS repo 自身拥有最小可运行 Work/Authority/Contract/Gate/Evidence 能力，不复制 Huayan runtime。

### Slice A2 — Single Consumer
一个真实项目通过 Project Profile 使用 ADS。

### Slice A3 — Worker-assisted ADS
在 Worker Acquisition 语义正式 Accepted 后，引入任务池机械领取与持续执行。

### Slice A4 — Cross-project ADS
至少 Huayan + HyRemoteView 共用同一 Core。

### Slice A5 — Heterogeneous ADS
异构 provider/tech/topology conformance。

### Slice A6 — Knowledge-assisted ADS
Skill / Pattern / Recipe / Failure Signature 真正进入任务闭环。

### Slice H0 — HyAgent 0.1
建议 Qt/C++/Qt Cross-platform 为首个 Domain，贯穿：

`Task -> composition -> context -> reasoning -> gated tools -> validation -> evidence -> acceptance`

### Slice H1 — Multi-domain
引入 Rockchip，验证 `Qt Embedded + Rockchip Debugging + Multimedia` 组合。

后续 Slice 基于真实 telemetry 决定。

## D9.4 Migration Method

Huayan -> ADS 不再按文件“搬运”。

每个 source unit 必须回答：

1. 它对应哪个 Target Capability？
2. 它实现的是 accepted semantic 还是 historical/candidate semantic？
3. 是否 Generic？
4. 是否与 Provider/Project 耦合？
5. 是否满足目标 Contract？
6. 迁移方式是什么？

合法 disposition：

- `REUSE_EXACT`
- `ADAPT_TO_TARGET`
- `REWRITE_FROM_CONTRACT`
- `PROJECT_SPECIFIC`
- `PROVIDER_SPECIFIC`
- `REFERENCE_ONLY`
- `RETIRE_REJECT`

M0 manifest 是 provenance 输入，不是最终 extraction plan。

## D9.5 Development Task Gate

任何实现 Task 必须能回答：

- Design source；
- Target capability；
- User/System value；
- Current Slice relation；
- dependencies；
- non-goals；
- Acceptance；
- Conformance impact；
- migration provenance（如适用）。

无法回答则不是 Ready implementation task。

---

# 10. 当前 / Future ADS / HyAgent 时间边界

| 能力 | Current accepted model | Future ADS target | HyAgent |
|---|---|---|---|
| Role-first Authority | 是 | 是 | 复用 |
| Owner Direct Execution | 是 | 是 | 复用 |
| Bounded Execution Contract | 是/Bootstrap 形态 | Core Contract | 复用 |
| Local Executor packet | 当前实现输入 | 一种 Contract carrier | Runtime 消费 |
| Worker Ready-pool acquire | Candidate | 可选执行模式 | Runtime capability |
| Provider-neutral semantic | 设计中 | 必须 | 复用 |
| Project Profile | 设计中 | 必须 | 复用 |
| Knowledge Contract | 设计中 | 必须 | Skill/Experience 基础 |
| Composition Engine | 否 | Contract only | 实现 |
| Context Engine | 否 | Context source contract only | 实现 |
| Agent Runtime | 否 | 不实现 | 实现 |
| Model Gateway | 否 | 不实现 | 实现 |
| Experience auto-mining | 否 | 不实现 | 后续实现 |
| Engineering Workspace UI | 否 | 非必须 | 实现 |

---

# 11. 设计验收条件

本文成为 Accepted Design Baseline 前必须完成：

1. D0-D9 无相互冲突；
2. Current / Future ADS / HyAgent 边界清晰；
3. Authority、Capability、Execution、State、Evidence 相互独立且可组合；
4. 不把 GitHub/Huayan implementation 当 Core semantic；
5. Worker Loop 明确为 optional execution mode，而不是重新授予 Worker 产品 Authority；
6. Project/Profile/Provider/Knowledge 边界明确；
7. Security/Trust/Compatibility 可实现；
8. Huayan/HyRemoteView/Heterogeneous walkthrough 完成；
9. 可以从本设计生成 Capability Map 和开发 DAG；
10. M0 manifest 可以按本设计重新分类；
11. Human Owner 完成关键 Design Gate。

---

# 12. 当前开发处置

在本设计基线 Accepted 前：

- M1 extraction：**HOLD**；
- M0 audit：保留为 evidence；
- 当前允许：design、ADR、schema draft、fact reconciliation、scenario/conformance design；
- 当前禁止：大规模搬运 Huayan Core、用 candidate runtime 反向定义 Standalone ADS、为迁移便利牺牲目标架构。

下一步应优先完成设计 Review、发现缺口、形成 ADR，然后才进入 Capability/WBS 分解。
