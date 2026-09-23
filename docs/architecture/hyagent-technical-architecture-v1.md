# HyAgent 技术架构设计 V1

> 文档状态：Architecture Design Draft / ACTIVE  
> 上游产品基线：`docs/product/hyagent-product-design-v1.md`  
> Product Design Gate：PASS WITH P1 CONTINUATION  
> Technology Selection：HOLD  
> 说明：本文定义 HyAgent 的目标技术架构和长期稳定边界，不预先指定具体编程语言、数据库、消息系统、Agent SDK 或部署平台。

---

## 1. 架构目标

HyAgent 的技术架构要支撑的不是一个“多 Agent 编排器”，而是从 Human 需求到 Human 最终验收的完整软件工程闭环。

产品已经冻结的主链路是：

`Human 提出需求 → HyAgent 负责人系统理解 → Design Baseline → 工程方案 → Task / Execution → Validation / Evidence → 负责人 Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

架构必须保证这条链路在以下变化发生时仍然成立：

- 负责人背后的 Agent / Model / Session 发生变化；
- 执行者从 Human 工程师切换到 Coding Agent、Local Worker、CI 或 Device Worker；
- GitHub 切换为其他 Provider；
- 项目从单仓库扩展到多仓库、多设备、多环境；
- 系统从单机个人使用演进到团队和企业部署；
- Domain / Skill / Project Context 不断增加；
- 部分外部 Provider、模型或设备暂时不可用；
- 同一 Goal 经历多轮 REWORK、Human Decision 和 Design Baseline 变化。

因此 V1 架构必须优先稳定的是**业务语义、事实边界、责任边界和扩展接口**，而不是先确定部署规模或技术框架。

---

## 2. 架构驱动因素

### 2.1 产品驱动

技术架构必须直接支持以下已经通过的产品要求：

1. Human 可以用业务语言开始，不需要先拆技术 Task；
2. HyAgent 必须提供持续负责人能力，而不是只提供 Executor；
3. 需求理解不能只存在模型上下文中，必须形成可恢复事实；
4. 新 Human 输入需要触发影响协调，旧设计可以被明确 supersede；
5. Goal、Task、Execution、Review、Acceptance 等不能混为一个状态；
6. Human 不成为 Owner 与 Executor 之间的消息中转；
7. Executor 自报不能替代 Validation / Evidence；
8. Owner Engineering Acceptance 与 Human Product Acceptance 分离；
9. Delivery 面向 Human 聚合产品结果，而不是复制底层状态；
10. ADS 工程治理内核需要提供确定性 Authority / Contract / Gate / Evidence / Acceptance 语义；
11. Domain × Scenario × Project × Task 必须可组合专业能力；
12. 正式事实不能只存在 Chat；
13. 首个版本必须端到端可用，而不是先横向完成所有基础设施。

### 2.2 非功能驱动

长期架构还要满足：

- **可恢复**：负责人、Worker 或 Provider 重启后能够继续当前 Goal；
- **可审计**：关键 Decision、Authority、Execution Contract、Evidence、Review、Acceptance 可追溯；
- **可验证**：机器事实和语义 Review 有明确边界；
- **可扩展**：增加新 Provider、新 Executor、新 Domain 不修改核心语义；
- **可演进**：Local → Team → Enterprise 不重写业务对象；
- **可隔离**：不同项目、Workspace、源码和设备边界清晰；
- **可降级**：外部模型或 Provider 不可用时，系统能明确退化而不是产生错误事实；
- **资源可控**：Context、模型调用、索引和 Worker 不要求无限扩张；
- **本地优先能力**：源码、构建、设备等需要留在本地时，平台仍能工作。

---

## 3. 系统上下文

```mermaid
flowchart LR
    H[Human]
    W[HyAgent Engineering Workspace]
    O[HyAgent Owner Capability]
    A[ADS Engineering Governance Core]
    X[Executor / Worker]
    P[Engineering Providers]
    M[Model Providers]
    D[Devices / Runtime Environments]
    K[Domain / Skill / Experience]

    H <--> W
    W <--> O
    O <--> K
    O <--> A
    A <--> X
    X <--> P
    X <--> D
    O <--> M
    A <--> P
```

### 3.1 HyAgent 自己拥有的责任

HyAgent 本身必须拥有并维护：

- Project / Goal / Design Baseline 等核心产品事实；
- Owner responsibility 与当前责任归属；
- Requirement Evidence / Decision / Acceptance；
- ADS Core 的工程治理语义；
- Project Intelligence；
- Domain / Skill / Experience 元数据与生命周期；
- Provider Binding；
- Workspace 面向 Human 的聚合视图。

### 3.2 外部系统拥有的事实

GitHub / GitLab / CI / Device / external model 等外部系统继续拥有各自原生事实，例如：

- commit / branch / PR / MR；
- CI Run / Build Result；
- Device Runtime Observation；
- Provider Account / Permission；
- 外部模型响应。

HyAgent 可以引用、索引、投影和校验这些事实，但不能把外部对象 ID 本身变成通用 Core 语义。

---

## 4. 总体逻辑架构

HyAgent 采用**逻辑分层、实现不预设微服务**的原则。一个 Local 版本可以把多个逻辑模块部署在同一进程或同一应用中；团队和企业版本再根据规模拆分。

```mermaid
flowchart TB
    subgraph Experience[Human Experience Layer]
      UI[Engineering Workspace]
      DEC[Human Decision / Acceptance]
    end

    subgraph Product[Product Intelligence Layer]
      REQ[Requirement & Design]
      OWNER[Owner Runtime]
      PROJ[Project Intelligence]
      COMP[Domain / Skill Composition]
      DELIV[Delivery Synthesis]
    end

    subgraph Governance[Engineering Governance Layer]
      ADS[ADS Core]
      AUTH[Authority / Policy]
      CONTRACT[Execution Contract]
      GATE[Validation / Review / Acceptance Gate]
    end

    subgraph Runtime[Execution Layer]
      EXEC[Execution Coordinator]
      TOOL[Tool Runtime]
      WORKER[Worker / Executor Adapter]
      MODEL[Model Gateway]
    end

    subgraph Integration[Integration Layer]
      PROVIDER[Provider Bindings]
      DEVICE[Local / CI / Device Bindings]
    end

    subgraph Foundation[Fact & Assurance Layer]
      FACTS[Canonical Facts]
      PROV[Provenance / Audit]
      OBS[Telemetry / Observability]
      KNOW[Knowledge / Experience Assets]
    end

    UI --> REQ
    UI --> OWNER
    OWNER --> PROJ
    OWNER --> COMP
    OWNER --> ADS
    OWNER --> MODEL
    OWNER --> DELIV
    ADS --> AUTH
    ADS --> CONTRACT
    ADS --> GATE
    CONTRACT --> EXEC
    EXEC --> TOOL
    TOOL --> WORKER
    WORKER --> PROVIDER
    WORKER --> DEVICE
    REQ --> FACTS
    OWNER --> FACTS
    ADS --> FACTS
    DELIV --> FACTS
    PROVIDER --> PROV
    DEVICE --> PROV
    EXEC --> OBS
    COMP --> KNOW
```

这张图表达的是**职责关系**，不是部署拓扑。

---

## 5. Human Experience Layer

### 5.1 Engineering Workspace

Workspace 是产品入口，但不是 canonical fact storage。

它负责：

- 根据 Human / Owner / Executor 责任显示不同视图；
- 聚合 Project、Goal、Decision、Delivery 等事实；
- 提供需求输入、Review、Decision、Acceptance 等交互入口；
- 将复杂内部状态转成 Human 能理解的中文状态；
- 支持下钻到 Execution / Evidence / Provider readback，但不默认暴露。

### 5.2 Workspace 不拥有的东西

Workspace 不应该：

- 自己定义 Task 状态；
- 用 UI local state 代表 canonical lifecycle；
- 把页面表单字段直接当 Core Schema；
- 把 Agent streaming output 当正式 Result；
- 把某个 Provider 的 Issue/PR 字段映射成产品对象本体。

---

## 6. Requirement & Design Architecture

需求与设计是 HyAgent 上层产品能力，不进入 ADS Core，但其关键事实必须被持久化和版本化。

### 6.1 主要对象

- Requirement Evidence；
- Business Understanding Snapshot；
- Scenario Set；
- Assumption / Unknown；
- Decision；
- Design Baseline；
- Impact Reconciliation Record。

### 6.2 Design Baseline 的架构要求

Design Baseline 必须满足：

- 有稳定 identity；
- 有版本；
- 有当前状态；
- 能指向其 Requirement Evidence；
- 能指向 superseded baseline；
- 能声明当前仍开放的 Unknown / Decision；
- 能作为 Engineering Solution / Task Contract 的来源；
- Human 可以看到差异摘要；
- 负责人切换后可以恢复。

### 6.3 设计事实与文档分离

正式 Markdown / HTML / Report 是 Design Baseline 的**Human representation**，不是唯一事实模型。

这样才能避免：

- 修改文档时丢失来源；
- 一份 Markdown 同时承担 Evidence、State、Decision、Presentation；
- Owner 切换后只能重新阅读长文档推断当前事实。

---

## 7. HyAgent Owner Runtime

Owner Runtime 是整个 HyAgent 与普通工程治理平台最关键的架构差异。

### 7.1 Owner Runtime 不是一个模型会话

Owner Runtime 表示一套持续责任执行环境，它依赖：

- Owner Assignment；
- Current Project Facts；
- Current Goal Facts；
- Current Design Baseline；
- Decision / Authority；
- Task / Execution / Review 状态；
- Domain / Skill Composition；
- Context Snapshot；
- Model / Tool capability；
- Owner checkpoint / handoff facts。

具体 Agent / Model / Session 只是当前运行载体。

### 7.2 Owner continuity

每个高影响步骤前，Owner Runtime 必须从 durable facts 恢复 current state，而不能依赖聊天历史。

Owner continuity 至少需要：

1. **Goal checkpoint**：当前 Goal 意图、Scope、Acceptance、风险；
2. **Design checkpoint**：当前 Baseline、Decision、Unknown；
3. **Delivery checkpoint**：Task / Execution / Review / REWORK；
4. **Authority checkpoint**：当前允许 Owner 做什么；
5. **Context checkpoint**：本次推理使用了哪些 facts / skills / evidence；
6. **next responsibility**：当前应该继续 Review、Plan、Wait、Decision 还是 Delivery。

### 7.3 Owner Runtime 的输出必须可落事实

模型输出只有在被转成受控对象后才成为正式事实，例如：

- proposed requirement interpretation；
- proposed Design Baseline；
- proposed Engineering Solution；
- proposed Task；
- proposed Review Result；
- proposed Experience Candidate。

ADS Core / product rules 决定哪些动作可提交、谁有 Authority、是否需要 Human Decision。

---

## 8. Project Intelligence 与 Context

Project Intelligence 解决“当前项目真实是什么”，Context 解决“当前这一步模型/Executor 最少需要知道什么”。

二者不能等同。

### 8.1 Project Intelligence

长期项目事实包括：

- Project identity / scope；
- repositories / assets；
- architecture / module map；
- technology facts；
- build / test / validation；
- runtime / device；
- policy / authority；
- ADR / accepted decisions；
- compatibility；
- enabled domains / skills；
- known failures；
- security / source boundary。

### 8.2 Context Snapshot

一次 Owner reasoning 或 Execution 使用的 Context Snapshot 应是可追溯、有限、可复现的选择结果。

应记录：

- target Goal / Task；
- selected current facts；
- selected code/docs references；
- selected Domain / Skill；
- selected Evidence；
- omitted sensitive context；
- freshness / version；
- token/resource budget class；
- provider/model constraints。

### 8.3 Context 不是长期 Memory 的别名

不能用“把所有历史对话和仓库全部塞给模型”解决 Context。

目标是：

> 最小充分、来源明确、时效明确、与当前 Goal/Task 有关。

---

## 9. Domain / Skill / Experience Architecture

专业能力按 `Domain × Scenario × Project × Task` 组合。

### 9.1 Domain 层

描述长期稳定专业领域，例如 Qt/QML、Embedded Linux、Rockchip、Multimedia、Web 等。

### 9.2 Scenario 层

描述具体工程情境，例如 QML 性能、设备树诊断、视频链路问题等。

### 9.3 Project 层

施加项目实际约束，例如版本、模块、编码规则、部署目标和安全边界。

### 9.4 Task 层

只加载本次需要的 Skill / Pattern / Validation Recipe / Failure Signature / Tool capability。

### 9.5 Knowledge 生命周期

知识对象至少需要：

- identity；
- version；
- applicability；
- provenance；
- validation；
- lifecycle；
- project/domain scope。

生命周期继续遵循：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

并支持 `REJECTED`。

一次成功不能直接修改 Accepted Skill。

---

## 10. ADS Engineering Governance Core

ADS Core 是确定性工程治理内核，其目标不是“替模型思考”，而是保证受控工程动作可信。

### 10.1 ADS Core 稳定职责

- Principal / Authority；
- Goal / Task / Execution identity；
- Execution Contract；
- Assignment；
- Claim / Lease / writer / workspace safety（执行模式需要时）；
- Policy / Gate；
- Validation requirement；
- Evidence provenance；
- Review / Acceptance authorization；
- Change / Release completion integrity；
- idempotency / exactly-once boundary；
- Provider-neutral semantic；
- Project Profile contract；
- version / compatibility / conformance；
- Knowledge lifecycle governance。

### 10.2 ADS Core 不负责

- 判断 Human 真正需要什么；
- 自动生成产品设计；
- 决定 UI 交互；
- 选择“更漂亮”的方案；
- 替 Human 最终产品验收；
- 把模型推理当 Authority。

### 10.3 多生命周期

HyAgent 不使用一个大状态机表达全部工程过程。

至少分离：

- Goal lifecycle；
- Design Baseline lifecycle；
- Task lifecycle；
- Execution lifecycle；
- Change lifecycle；
- Validation lifecycle；
- Review lifecycle；
- Acceptance lifecycle；
- Knowledge lifecycle。

聚合页面可以给 Human 展示一个简化 Goal 状态，但底层对象不丢失各自生命周期。

---

## 11. Execution Architecture

### 11.1 统一 Execution Contract

所有执行模式必须共享统一的 Execution Contract 语义。

Contract 至少描述：

- Goal / Task / Execution identity；
- baseline / generation；
- Owner / Executor；
- scope / forbidden scope；
- allowed repository / workspace / paths；
- allowed mutation classes；
- required work；
- required validation；
- required evidence；
- tool / provider / environment constraints；
- authority limits；
- timeout / lease（需要时）；
- stop conditions；
- Human Decision conditions。

### 11.2 支持多种 Execution Mode

架构必须同时允许：

- Owner Direct Execution；
- Bounded Delegated Execution；
- CI / Builder / Test Executor；
- Device Executor；
- 未来 Accepted Worker Acquisition。

这些模式可以拥有不同 scheduling / transport，但不能各自发明 Task、Result、Evidence 和 Acceptance 语义。

### 11.3 Result 与 Evidence

Executor 返回的不是一个字符串“done”。

Result 至少引用：

- execution identity；
- actual change；
- actual validation；
- actual evidence；
- deviations；
- unresolved issues；
- environment / provider provenance；
- terminal reason。

### 11.4 REWORK

REWORK 不是把旧 Prompt 再发一次。

Owner 需要形成可追溯的：

- failed acceptance condition；
- supporting evidence；
- expected correction；
- amendment / successor task；
- validation requirement。

---

## 12. Provider Integration Architecture

Provider Integration 采用三层边界：

`HyAgent / ADS Semantic → Provider Binding → Transport`

例如：

`ChangeRequest → GitHub Pull Request Binding → API / CLI / Plugin transport`

### 12.1 Core 不依赖 Provider 字段

Core 不应该直接依赖：

- GitHub label；
- GitHub Project field；
- GitLab MR state；
- Jira workflow status；
- 某个 CI 平台 job name。

这些进入 Binding / Project Profile。

### 12.2 Provider readback

所有高影响外部 mutation 应有 readback / provenance。

例如：

- 创建 PR 后保存 provider object id + observed state；
- merge 后以 provider readback 确认；
- CI 状态以 provider observed result 为准；
- 不能只依赖 Agent 说“已经创建”。

### 12.3 Provider unavailable

Provider 不可用时必须区分：

- 当前只是无法刷新投影；
- canonical fact 是否仍可继续；
- 某项 mutation 是否必须 fail-closed；
- Human 是否需要被打断。

不能把任意 Provider outage 都升级成全局 Human Decision。

---

## 13. Canonical Fact Architecture

HyAgent 需要明确区分五类数据：

### 13.1 Canonical Product / Governance Facts

HyAgent 自己拥有，例如：

- Project；
- Goal；
- Requirement Evidence；
- Design Baseline；
- Decision；
- Task；
- Execution Contract；
- Review；
- Acceptance；
- Delivery metadata；
- Knowledge lifecycle state。

### 13.2 External Provider Facts

外部系统拥有，例如：

- commit / PR；
- CI run；
- device observation；
- external account permission。

### 13.3 Projection / Index

为了 UI / search / dashboard 生成的可重建视图，不产生新 Authority。

### 13.4 Cache

为了性能存在，可丢弃、可重建，不能参与最终判断。

### 13.5 Telemetry

用于运行观察和分析，其 provenance 必须区分：

- tool observed；
- provider observed；
- runtime observed；
- agent self-reported；
- human observed。

这五类数据不能混在同一“状态表”里而没有来源区别。

---

## 14. Evidence、Review 与 Delivery

### 14.1 Evidence Repository

Evidence 不要求所有二进制都复制到 HyAgent，但必须有可引用身份、来源、完整性和生命周期。

Evidence 可以是：

- commit / diff；
- build/test result；
- log；
- screenshot / recording；
- runtime/device result；
- provider readback；
- structured report；
- Human observation。

### 14.2 Review

Review 由 Owner responsibility 驱动，输入来自 canonical facts + provider facts + Evidence。

Review output 必须与当前 Goal / Baseline / Acceptance 绑定。

### 14.3 Delivery

Delivery 是面向 Human 的**聚合视图**，不复制所有底层状态。

它通过引用形成：

- current accepted Design Baseline；
- relevant changes；
- accepted validations；
- Review conclusion；
- known limitations；
- experiential entry；
- Human Acceptance question。

这样底层状态变化时不会出现两套互相冲突的“Delivery 数据”。

---

## 15. Model Gateway

模型是概率性能力来源，不是 Authority 来源。

Model Gateway 需要提供的是**能力与边界抽象**，而不是让产品 Core 依赖某个 SDK。

长期需要表达：

- provider/model identity；
- capability profile；
- context / tool capability；
- locality / data egress class；
- cost / quota class；
- latency / availability；
- structured output capability；
- model-specific limitation。

Owner Runtime 根据当前 Goal、Project policy 和数据边界选择模型。

模型失败可以触发 retry / alternate model / Human Owner takeover，但不会自动改变产品事实。

---

## 16. Identity、Authority 与 Policy

### 16.1 Principal

长期架构至少要能够表达：

- Human principal；
- HyAgent Owner runtime principal；
- Executor / Worker principal；
- CI / Device principal；
- Provider principal；
- service principal。

### 16.2 Authority

Authority 不由运行位置或模型能力推导。

Authority 需要明确来源：

- organization policy；
- project policy；
- Goal / Task assignment；
- explicit Human Decision；
- Provider permission 只是可执行能力的一部分。

### 16.3 Policy resolution

策略存在多个层次时，要有稳定优先级和冲突规则。

架构阶段先定义语义：

`Organization → Project → Goal / Slice → Task / Execution`

高层约束可收紧，低层不能静默放宽禁止项。

具体 policy engine 后续再选型。

---

## 17. Security & Trust Boundaries

HyAgent 至少需要以下信任区：

1. Human / Workspace；
2. HyAgent trusted core；
3. Local source / build workspace；
4. Executor / Worker；
5. external model provider；
6. external engineering provider；
7. device / runtime environment；
8. external knowledge / tool source。

### 17.1 数据外发

Project policy 必须能规定：

- source code 是否允许发往外部模型；
- 哪类文件只允许本地模型；
- secret / credential 永不进入模型 context；
- device telemetry 是否可以外发；
- Evidence 哪些只保存 local reference。

### 17.2 Tool trust

Tool / plugin / connector 不因为“已经安装”就自动获得项目 mutation 权限。

每个 tool capability 应经过：

- identity；
- capability declaration；
- project allowlist / policy；
- execution contract；
- observed result / readback（关键 mutation）。

---

## 18. Observability、Audit 与 Provenance

### 18.1 Observability

面向运行维护，回答：

- 现在系统在做什么；
- 哪个 Goal / Execution 卡住；
- 模型、Tool、Worker、Provider 哪个失败；
- latency / retry / resource 怎样。

### 18.2 Audit

面向责任和合规，回答：

- 谁在什么 Authority 下做了什么；
- 使用哪个 Baseline / Contract；
- 哪个 Decision 允许这个动作；
- 哪个 Result / Evidence 支撑 Review / Acceptance。

### 18.3 Provenance

面向事实可信度，回答：

- 这条信息来自 Human、Provider、Tool、Runtime、Agent 还是推断；
- 来源版本是什么；
- 是否 stale；
- 是否已经 superseded。

三者有关联，但不能合并成一份日志。

---

## 19. 部署演进

### 19.1 Local All-in-One

目标：个人 / 小团队首先真实可用。

可将 Workspace、Owner Runtime、ADS Core、Project Intelligence、Context、Tool Runtime 等部署在一个本地应用或少量进程中。

关键不是“单体还是微服务”，而是逻辑边界已经稳定。

Slice 0 优先采用这一形态验证端到端闭环。

### 19.2 Team Server

增加：

- shared canonical facts；
- shared project / knowledge；
- multiple Human / Owner / Executor；
- remote Worker；
- centralized audit；
- organization policy。

但业务对象、Contract 和 Provider Binding 不应重写。

### 19.3 Enterprise Distributed

在真实规模需要时进一步支持：

- HA；
- region / network isolation；
- distributed workers；
- enterprise identity；
- large-scale observability；
- policy federation；
- isolated model gateway；
- tenant / project isolation。

这不是 Slice 0 前提。

---

## 20. Slice 0 最小架构

Slice 0 的目标不是“实现所有模块”，而是跑通一条真实闭环。

最小逻辑能力：

1. Project 已接入；
2. Human 创建 Goal；
3. Requirement Evidence 可持久化；
4. Owner Runtime 可以读取 current facts 并形成 Design Baseline；
5. Owner 可以形成 Engineering Solution / Task；
6. ADS Core 可以发布一个 bounded Execution Contract；
7. 一个真实 Executor 可以完成 source/build/test/diagnostic work；
8. Result / Evidence 可以 readback；
9. Owner 可以 Review / REWORK；
10. Engineering Acceptance 可以形成 Delivery；
11. Human 可以 Accept / Reject / New Requirement；
12. Owner 可以从新 Requirement 重新进入设计；
13. 全过程关键事实在重启后可恢复。

### Slice 0 不要求

- 分布式 scheduler；
- 自动 Worker Pool；
- 全 Provider 覆盖；
- 自动 Experience Promotion；
- 大规模多租户；
- 高可用集群；
- 完整 Project Onboarding；
- vector memory platform；
- complex workflow engine。

---

## 21. 架构稳定边界与可后置边界

### V1 必须稳定

- core business object identity；
- canonical fact / provider fact distinction；
- provenance model；
- Owner continuity contract；
- Execution Contract / Result / Evidence；
- Authority / Capability distinction；
- Provider Binding boundary；
- Project Profile boundary；
- Knowledge object lifecycle；
- multi-lifecycle separation；
- Human Acceptance boundary。

### 可以后置

- distributed scheduling；
- advanced worker acquisition；
- cross-region deployment；
- automatic knowledge mining；
- vector search implementation；
- full marketplace；
- advanced cost router；
- enterprise tenancy details。

---

## 22. 与历史 ADS 架构的关系

历史 `technical-architecture.md` 中以下方向继续保留：

- Control Plane 与 Agent Runtime 分离；
- Provider-neutral；
- Project Profile；
- Composition / Context；
- Tool Runtime；
- Model Gateway；
- Evidence / Experience；
- deterministic governance 与 probabilistic reasoning 分离。

需要修正或扩展：

- 不再使用一个 Task state machine 表达完整产品生命周期；
- Owner Runtime 提升为一级架构能力；
- Requirement / Design / Delivery 成为正式产品事实；
- Canonical Fact Architecture 单独设计；
- Workspace 不只是 UI/API，而是 Human 产品体验边界；
- Worker Acquisition 仅是一种未来 execution mode；
- GitHub 不再被视为默认 canonical store；
- Chat / long prompt bootstrap 只保留为历史过渡经验。

---

## 23. Architecture Review 仍需完成的事项

当前主方向已经明确，但 Architecture Gate 前仍需继续细化：

- canonical fact ownership matrix；
- multi-lifecycle relationship；
- Owner checkpoint / handoff contract；
- provider readback / degraded-mode rules；
- concurrency / one-writer / workspace isolation；
- result / evidence immutable vs mutable boundaries；
- context snapshot freshness；
- policy resolution；
- Local / Team deployment data boundary；
- security threat model；
- Slice 0 reference sequence；
- HyAgent / Huayan / HyRemoteView 架构回放。

在这些问题完成 Review 前，Technology Selection 继续 HOLD。
