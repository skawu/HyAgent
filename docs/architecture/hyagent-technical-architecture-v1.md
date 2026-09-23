# HyAgent 技术架构设计 V1

> 文档状态：**TARGET-FIRST REWORK / ACTIVE**  
> 上游产品基线：`docs/product/hyagent-product-design-v1.md`  
> Product Design Gate：PASS WITH P1 CONTINUATION  
> 架构设计章程：`target-first-architecture-charter.md`  
> Technology Selection：HOLD  
> 说明：本文从 HyAgent 最终产品愿景重新推导目标架构。ADS 历史设计与实现只作为验证经验和反例，不作为目标架构模板。

---

## 1. 架构目标

HyAgent 的技术架构要支撑的是一套完整的软件工程产品，而不是一个多 Agent 编排器。

已经通过 Human Product Design Gate 的主闭环是：

`Human 提出需求 → HyAgent 负责人系统理解 → Design Baseline → 工程方案 → Task / Execution → Validation / Evidence → 负责人 Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

架构必须让这条闭环在以下变化发生时仍然成立：

- 负责人背后的 Agent / Model / Session 变化；
- Executor 从 Human 工程师切换到 Coding Agent、CI、Builder、Tester 或 Device Worker；
- GitHub 切换为其他工程 Provider；
- 项目从单仓库扩展到多仓库、多设备、多运行环境；
- 本地源码不能发往外部模型；
- 部分 Provider、设备或模型离线；
- 系统从个人本地使用演进到团队和企业部署；
- Domain / Skill / Project Context 持续增长；
- 同一 Goal 经历多轮设计变化、REWORK、Decision 和 Human Reject。

因此 V1 架构首先稳定：

> **责任、事实、Authority、执行边界、Evidence、验收边界和扩展边界。**

进程、服务、数据库、消息系统、Agent SDK 和部署平台后置。

---

## 2. Clean-sheet 规则

### 2.1 不可改变的是产品愿景

架构必须继续保证：

- Human 从业务需求出发，不先拆技术 Task；
- HyAgent 提供持续负责人能力；
- 负责人责任与具体 Agent/Model/Session 解耦；
- 需求理解形成可恢复 Design Baseline；
- Human 不做普通任务调度和消息中转；
- Executor 只在授权范围内工作；
- Evidence 不等于 Agent 自报；
- Engineering Acceptance 与 Human Product Acceptance 分离；
- ADS 已验证的确定性工程治理语义继续存在；
- 专业能力可按 Domain × Scenario × Project × Task 组合；
- 正式事实不只存在 Chat；
- 实现按真实可用垂直切片推进。

### 2.2 可以全部重来的内容

以下全部重新开放：

- ADS 是否独立服务、库或内核模块；
- Owner 是否常驻 Runtime；
- 是否存在 Scheduler；
- Worker push / pull / queue / acquire；
- Claim / Lease / Writer 的具体机制；
- 是否使用 Event Sourcing；
- 数据库存储方式；
- 服务拆分；
- Agent SDK；
- Context/Composition 是否独立 Engine；
- Model Gateway 是否独立部署；
- GitHub/GitLab 工作流；
- 现有 ADS 代码是否复用。

任何历史概念要进入目标架构，必须重新证明它服务当前产品目标。

---

## 3. 第一性架构：十个长期责任域

目标架构先按责任分解，而不是按微服务分解。

```mermaid
flowchart TB
    subgraph Human[Human Experience]
      HX[需求 / Decision / Delivery / Acceptance]
    end

    subgraph Steward[Goal Stewardship]
      GS[持续负责人责任]
      RD[Requirement & Design]
    end

    subgraph Core[Engineering Core]
      GOV[Engineering Governance]
      PI[Project Intelligence]
      PC[Professional Capability]
      ED[Evidence & Delivery]
    end

    subgraph Exec[Engineering Execution]
      EX[Execution]
      IT[Integration]
    end

    subgraph Assurance[Trust & Assurance]
      TA[Identity / Authority / Policy / Audit / Provenance / Freshness / Isolation]
    end

    HX <--> GS
    GS <--> RD
    GS <--> GOV
    GS <--> PI
    GS <--> PC
    GOV <--> EX
    EX <--> IT
    EX --> ED
    ED --> GS
    TA --- GS
    TA --- GOV
    TA --- EX
    TA --- IT
```

这张图表达的是长期责任，不是进程拓扑。

Slice 0 可以把多数责任实现在一个应用内；Enterprise 也不要求机械“一域一服务”。

---

## 4. Human Experience

Human Experience 是产品边界，不是状态源。

它负责：

- 输入 Goal、需求、反馈和附件；
- 展示 HyAgent 当前理解与 current Design Baseline；
- 展示真正需要 Human 的 Decision；
- 展示当前 Goal 是否已经可以体验和验收；
- 提供 Delivery 入口；
- 记录 Human Acceptance / Reject / New Requirement；
- 提供必要下钻，而不是默认暴露底层治理复杂度。

Workspace 不拥有 Task lifecycle，不因为 UI 显示“完成”就产生 completion Authority。

---

## 5. Goal Stewardship：持续负责人能力

这是 HyAgent 与普通 Coding Agent、Workflow Bot 最重要的架构差异。

### 5.1 稳定对象是责任，不是 Session

一个 Goal 必须始终能解析：

- 谁对完整 Goal 负责；
- 当前产品目标是什么；
- current Design Baseline 是什么；
- 当前工程方案是什么；
- 正在执行什么；
- 当前 Review / REWORK 状态；
- 哪些 Decision 未关闭；
- 当前风险和 Unknown；
- 下一责任是什么；
- 什么时候才值得请求 Human。

### 5.2 Owner Continuity Contract

负责人切换 Agent、模型、进程或人员后，需要从 durable facts 恢复：

- Goal identity / intent；
- current accepted Design Baseline；
- open Decisions；
- current Engineering Solution；
- Task / Work graph；
- active Execution / Action；
- latest Review / REWORK；
- current Risks / Unknowns；
- Human Acceptance expectations；
- current Authority；
- important Project Facts freshness；
- selected professional capabilities；
- next responsibility。

不要求恢复上一会话的 chain-of-thought。

### 5.3 运行形态保持开放

Goal Stewardship 可以由：

- request-driven Agent；
- event-driven activation；
- long-running owner process；
- durable workflow；
- Human Owner + AI assistant；
- 多模型协作；

承载。

Architecture V1 不提前决定其中一种。

---

## 6. Requirement & Design

Requirement & Design 负责把持续输入变成 current design facts。

### 6.1 核心对象

- Requirement Evidence；
- Business Understanding；
- Scenario Set；
- Assumption；
- Unknown；
- Decision；
- Design Baseline；
- Impact Reconciliation Record。

### 6.2 Design Baseline 的稳定要求

Design Baseline 必须：

- 有稳定 identity；
- 可 version；
- 可以明确 current / candidate / superseded；
- 能追溯 Requirement Evidence；
- 能表达仍未解决的 Unknown / Decision；
- 可以作为 Engineering Solution 和受控工作边界的来源；
- 负责人切换后可恢复；
- Human 可以看到有意义的差异，而不是重新阅读全部聊天。

### 6.3 文档不是唯一事实模型

Markdown / HTML / Report 是 Human representation。

正式 design facts 不能只靠一篇长文档承担 Evidence、Decision、State、Version 和 Presentation 五种责任。

---

## 7. Engineering Governance Kernel（ADS 语义）

ADS 在目标架构中首先表示一组经过实践验证的治理语义，而不是必须整体复用的代码包。

### 7.1 Kernel 必须负责

- Principal / responsibility identity；
- Authority resolution；
- Policy resolution；
- work/action identity；
- bounded mutation / execution authorization；
- lifecycle integrity；
- stale / conflict guard；
- validation / evidence requirement；
- Review / Acceptance authorization；
- completion integrity；
- version / compatibility / conformance；
- Knowledge lifecycle governance。

### 7.2 Kernel 不负责

- 理解 Human 真正需要什么；
- 生成产品设计；
- 判断某个 UX 更好；
- 选择专业领域方案；
- 把模型推断自动提升成 Accepted fact；
- 替 Human 做最终 Product Acceptance。

### 7.3 复用规则

后续针对每个 Governance Capability 单独执行：

`Target Capability → Required Semantics → ADS Heritage → Exact Provenance → REUSE / ADAPT / REWRITE / REFERENCE / RETIRE`

不存在“先整体迁移 ADS Core”的前提。

---

## 8. Fact、Intent、Observation：运行时基本语义

内部技术架构使用三类通用语义来避免把“想做什么”和“真的发生了什么”混在一起。

### 8.1 Fact

当前可以被系统引用的事实，例如：

- current Design Baseline；
- Project Fact；
- Decision；
- Task；
- accepted Skill version；
- provider snapshot。

### 8.2 Intent

某个 Principal 希望发生的动作，例如：

- 修改 source；
- 运行 build；
- 创建设计版本；
- 刷写 device；
- merge change；
- 接受 Delivery。

Intent 不代表动作已发生。

### 8.3 Observation

系统实际观察到发生的事实，例如：

- file changed；
- commit created；
- build passed；
- device restarted；
- test failed；
- Provider reports merged；
- Human accepted。

稳定边界：

`Intent != Authorized Action != Observation != Evidence != Acceptance`

---

## 9. Canonical Facts Architecture

Canonical 表示语义 Authority，而不是“全部集中存储”。

### 9.1 五类信息

- HyAgent-owned Semantic Facts；
- External-owned Facts；
- Projection / Index；
- Cache；
- Telemetry / Observation。

### 9.2 HyAgent-owned 典型事实

- Project；
- Goal；
- Requirement Evidence metadata；
- Design Baseline；
- Decision；
- Owner Assignment；
- Task / Work；
- Review；
- Acceptance；
- Delivery metadata；
- Knowledge lifecycle state。

### 9.3 External-owned 典型事实

- commit / branch / PR / MR；
- CI run；
- artifact；
- device observation；
- deployment state；
- external permission；
- model response。

### 9.4 核心原则

- Candidate 不自动覆盖 Accepted；
- Superseded 不进入 current context；
- projection/cache 没有 mutation Authority；
- Agent self-report 不能产生 Acceptance；
- provider outage 只影响依赖该 Provider fresh state 的动作；
- canonical facts 不要求在同一个数据库。

详细设计见 `canonical-facts-and-state-model.md`。

---

## 10. 多生命周期

HyAgent 不使用一个大状态机承载整个工程过程。

至少分离：

- Goal；
- Design；
- Task / Work；
- Execution / Action；
- Change；
- Validation；
- Review；
- Acceptance；
- Knowledge。

Human 可以看到一个简化 Goal projection，但底层对象保留自己的变化模型。

这样可以避免：

- PR merged 被误认为 Goal Completed；
- Build PASS 被误认为 Human Accepted；
- Executor finished 被误认为 Engineering Accepted；
- Candidate Design 被误认为 current accepted design。

---

## 11. Engineering Execution：从 Execution Target 开始

目标架构不假设所有工作都发生在 Git repository。

### 11.1 Execution Target

目标可以是：

- source / repo；
- document；
- local workspace；
- build environment；
- CI；
- provider object；
- device；
- runtime environment；
- deployment target；
- diagnostic target；
- composite target。

### 11.2 有界执行最小语义

任何有副作用的工程执行至少明确：

- Goal / Work identity；
- responsible principal；
- execution target；
- current baseline / fact references；
- allowed actions；
- forbidden actions；
- expected outcome；
- required validation；
- required evidence；
- stop / escalation conditions。

这就是稳定的 Execution Boundary。

可以继续使用 `Execution Contract` 作为名称，但 Contract 不要求所有场景拥有 branch、lease、workspace、timeout 等字段。

### 11.3 Executor 形态

- Owner Direct；
- Human Engineer；
- Coding Agent；
- Local Agent / Worker；
- CI / Builder / Tester；
- Device Worker；
- Provider Adapter；
- specialized tool。

所有 Executor 共享 bounded action、Evidence 和 responsibility 语义，但调度策略可以不同。

---

## 12. Assignment 与 Scheduling 保持策略可替换

产品要求的是：合法工作能够到达合适 Executor，且责任和冲突清楚。

Architecture V1 不冻结 push/pull。

长期可以支持：

- direct invocation；
- owner push；
- worker pull；
- queue；
- scheduler；
- provider trigger；
- CI trigger；
- Human assignment。

Claim / Lease / Worker Acquisition 只有在具体调度场景需要时才进入实现。

它们不是所有 Task / Execution 的通用业务对象。

---

## 13. Mutation Isolation

长期架构需要解决的是“冲突 mutation 不破坏真实工程状态”。

不把历史 one-writer 扩大成全局规则。

### 13.1 Mutation Domain

可能是：

- source workspace；
- branch/change set；
- config object；
- device slot；
- deployment target；
- project mutable resource。

### 13.2 可选隔离策略

- exclusive writer；
- independent workspace / worktree；
- optimistic version check；
- resource lock；
- compare-and-swap；
- idempotency key；
- device partition。

稳定要求：

- 冲突写要被检测和隔离；
- 不冲突工作允许并行；
- stale result 不能覆盖 current state；
- destructive mutation 需要更强 readback / recovery。

---

## 14. Project Intelligence 与 Context

Project Intelligence 解决“项目真实是什么”；Context 解决“当前这一步需要知道什么”。

### 14.1 Project Intelligence

长期维护：

- Project identity / scope；
- repos / assets；
- architecture / modules；
- technology facts；
- build / test / validation；
- runtime / devices；
- policy / authority；
- ADR / accepted decisions；
- compatibility；
- enabled domains / skills；
- known failures；
- security / source boundary。

### 14.2 Context Selection

一次 Owner / Executor 工作只选择最小充分 Context。

Context Snapshot 至少能说明：

- target Goal / Work；
- selected facts；
- selected source/docs refs；
- selected professional capability；
- selected Evidence；
- freshness；
- omitted sensitive context；
- resource budget class；
- model/provider constraints。

### 14.3 Context 不等于 Memory

不能用“把所有聊天、仓库和经验全部塞给模型”解决 Context。

目标是：

> 最小充分、来源明确、时效明确、敏感边界明确。

---

## 15. Professional Capability

专业能力组织保持：

`Domain × Scenario × Project × Task`

稳定对象包括：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience。

这些对象需要：

- identity；
- version；
- applicability；
- provenance；
- validation；
- lifecycle；
- scope。

一次真实工作只能形成 Candidate experience，不自动晋升 Accepted。

是否实现独立 Composition Engine / Skill Engine 后置。

架构只要求：

- Capability Resolver；
- Context Selection Contract；
- Capability provenance；
- lifecycle governance。

---

## 16. Integration

Integration 连接 HyAgent 与外部工程世界。

### 16.1 边界

`HyAgent Semantic ↔ Binding ↔ External Capability / Fact`

### 16.2 External systems

包括：

- GitHub / GitLab / GitCode；
- VCS；
- Issue / PR / MR；
- CI；
- artifact store；
- filesystem；
- build toolchain；
- device；
- deployment system；
- model provider；
- enterprise platform；
- plugins / connectors / protocols。

### 16.3 Readback

高影响 mutation 需要合适 readback。

但 readback 策略按风险决定，不要求所有 read-only/low-risk action 使用相同流程。

Provider unavailable 时区分：

- projection stale；
- current fact unknown；
- mutation must stop；
- unrelated work may continue。

不能把一个 Provider outage 升级成整个 Goal 停工。

---

## 17. Evidence、Review、Engineering Acceptance、Delivery

### 17.1 Evidence

Evidence 必须可以解析：

- identity；
- producer / observer；
- source；
- related Goal / Work / Execution；
- integrity；
- availability；
- sensitivity；
- observed time；
- provenance。

payload 可以留在外部系统。

### 17.2 Review

负责人 Review 输入：

- current Goal；
- current Design Baseline；
- actual Change / Observation；
- Validation；
- Evidence；
- Project Rules；
- Risk。

顶层结论保持：

- PASS；
- REWORK；
- HUMAN_DECISION。

### 17.3 Engineering Acceptance

判断当前 Goal 是否达到“可以交给 Human 验收”的工程条件。

### 17.4 Delivery

Delivery 是 Human-facing 聚合视图，不复制底层状态。

它引用：

- current accepted Goal / Design；
- 已完成用户场景；
- relevant changes；
- accepted validation / review；
- demo / artifact / environment entry；
- known limitations；
- remaining risks；
- Human Acceptance question。

---

## 18. Identity、Authority 与 Policy

### 18.1 Principal

目标架构至少能够表达：

- Human；
- Goal Stewardship / Owner runtime instance；
- Executor / Agent / Worker；
- CI / Device；
- service；
- external provider identity。

### 18.2 Authority

Authority 不能从模型能力、运行位置或“这是本地 Agent”推导。

Authority 来自：

- organization policy；
- project policy；
- Goal / Work assignment；
- Human Decision；
- accepted design / governance facts。

Provider permission 是“能不能调用外部系统”的能力条件，不等于 HyAgent product Authority。

### 18.3 Policy resolution

逻辑优先级至少表达：

`Organization → Project → Goal / Slice → Work / Execution`

低层可以收紧，但不能静默放宽高层禁止项。

具体 Policy Engine 后续选型。

---

## 19. Security 与 Trust Boundary

长期需要至少区分：

- Human / Workspace；
- HyAgent trusted product/governance core；
- local source/build environment；
- Executor / Agent / Worker；
- external model；
- external engineering provider；
- device / runtime environment；
- external tool / knowledge source。

Project policy 必须能表达：

- source 是否允许出网；
- 哪些内容只能给本地模型；
- secret/credential 永不进入模型 Context；
- device telemetry 是否允许外发；
- Evidence 是否只能保留 local reference；
- destructive device/deploy action 谁能授权。

Tool/Plugin 已安装不代表自动获得 mutation Authority。

---

## 20. Observability、Audit、Provenance

三者不能混成一份日志。

### Observability

回答“系统现在在做什么、哪里卡住、资源和故障怎样”。

### Audit

回答“谁在什么 Authority 下做了什么”。

### Provenance

回答“这条事实从哪里来、是否 fresh、是否 superseded、谁确认”。

Agent reasoning trace 可以帮助调试，但不成为核心工程 Authority。

---

## 21. 部署演进

### 21.1 Local

目标：以最低资源和最少基础设施跑通真实端到端闭环。

多个逻辑责任可以部署在同一应用/少量进程。

### 21.2 Team

根据真实需要增加：

- shared facts；
- shared project / knowledge；
- multiple Human / Owner / Executor；
- remote executor；
- centralized audit；
- organization policy。

### 21.3 Enterprise

进一步增加：

- HA；
- network / region isolation；
- enterprise identity；
- distributed execution；
- policy federation；
- tenant/project isolation；
- enterprise observability；
- isolated model access。

三种部署形态共享同一业务语义和核心契约。

---

## 22. Slice 0 最小架构

Slice 0 的目标不是“完成基础设施”，而是验证 HyAgent 最核心产品假设。

```mermaid
flowchart TB
    H[Human Workspace]
    GS[Goal Stewardship + Requirement & Design]
    PI[Project Intelligence]
    GK[Governance Kernel]
    EX[One Real Execution Path]
    ED[Evidence / Review / Delivery]

    H <--> GS
    GS <--> PI
    GS <--> GK
    GK --> EX
    EX --> ED
    ED --> GS
    GS --> H
```

最小成功条件：

1. 一个已经接入的真实 Project；
2. Human 创建真实 Goal；
3. Requirement Evidence 持久化；
4. current Design Baseline 可恢复；
5. Goal Stewardship 可以形成工程方案和 Work；
6. 一个真实 execution target 可被 bounded mutation；
7. 真实 Validation / Evidence 可 readback；
8. 负责人可以 Review / REWORK；
9. Engineering Acceptance 可以形成 Delivery；
10. Human 可以 Accept / Reject / New Requirement；
11. 重启/切换模型后可以继续；
12. 至少用一个 Feature 和一个 Bug/诊断验证。

Slice 0 不要求：

- distributed scheduler；
- Worker Pool；
- Worker Acquisition；
- universal Lease service；
- microservices；
- 多组织/多租户；
- knowledge marketplace；
- auto experience promotion；
- advanced model router；
- vector memory platform；
- full Project Onboarding。

---

## 23. Architecture V1 必须稳定与可以后置

### 23.1 必须稳定

- product responsibility boundaries；
- Goal Stewardship / Owner continuity contract；
- Requirement / Design fact model；
- Fact / Intent / Observation boundary；
- canonical semantic / external fact distinction；
- provenance；
- multi-lifecycle separation；
- Engineering Governance Kernel semantic；
- bounded execution semantic；
- Execution Target abstraction；
- Mutation Isolation semantic；
- Evidence / Review / Acceptance boundary；
- Provider Binding boundary；
- Project Intelligence boundary；
- Professional Capability lifecycle；
- Human Acceptance boundary；
- trust / egress / authority principles。

### 23.2 可以后置

- service decomposition；
- concrete database；
- event bus；
- workflow engine；
- push/pull scheduler；
- Claim / Lease；
- exact lock implementation；
- Model Gateway deployment；
- Composition/Context engine split；
- distributed workers；
- enterprise tenancy；
- cross-region；
- auto knowledge mining；
- vector search；
- marketplace。

---

## 24. ADS 历史的正确使用方式

ADS 历史继续提供：

- 已验证语义；
- failure signatures；
- Self-Hosting evidence；
- portability/provenance 经验；
- governance edge cases。

但不再提供默认模块图。

任何 ADS 历史实现要进入未来代码基线，必须后置到：

`Target Capability → Required Semantics → Exact ADS Provenance → Reuse Decision`

如果重写更符合目标架构，就重写。

---

## 25. 当前 Architecture Gate

当前状态：**REWORK / TARGET-FIRST**。

已完成：

- 产品基线冻结；
- target-first architecture charter；
- clean-sheet responsibility architecture；
- canonical fact 重新去存储中心化假设；
- 架构需求从历史模块改为产品责任追溯。

下一轮必须继续完成：

- 运行时与执行架构按 Goal Stewardship / Execution Target / Mutation Isolation 重写；
- 安全和部署边界按 clean-sheet responsibility map 复核；
- 形成 Reference Case architecture walkthrough；
- 证明 Local → Team → Enterprise 不改变核心语义；
- 形成 Architecture Review Summary；
- 通过 Architecture Gate 后才进入 Technology Selection。
