# HyAgent Clean-sheet 责任架构

> 状态：Architecture Design V1 / TARGET CANDIDATE  
> 上游：`docs/product/hyagent-product-design-v1.md`  
> 约束：`target-first-architecture-charter.md`  
> 说明：本文不从 ADS 现有模块、代码目录或历史 Worker 机制出发，而从 HyAgent 最终产品闭环重新推导长期稳定责任边界。

---

## 1. 架构核心判断

HyAgent 不是“一个 Agent + 一组工具”，也不是“一个任务编排器 + 一个状态机”。

它需要长期稳定地完成四件事：

1. **把 Human 的真实意图持续理解成当前有效的工程目标与设计；**
2. **让一个明确负责人持续对完整 Goal 负责，而不是把责任切碎给一组 Agent；**
3. **让真实工程动作在可控边界内执行，并用可追溯 Evidence 证明发生了什么；**
4. **把工程结果重新组织成 Human 可以直接体验、判断和验收的 Delivery。**

因此目标架构的核心不是“Agent 数量”，而是：

> **持续责任 + 可恢复事实 + 受控行动 + 真实证据 + 两层验收。**

---

## 2. 一条最小但完整的系统闭环

目标架构先保证下面这条闭环成立，再考虑规模化。

```mermaid
flowchart LR
    H[Human]
    S[Goal Stewardship]
    D[Requirement & Design]
    G[Engineering Governance]
    E[Engineering Execution]
    V[Evidence & Review]
    L[Delivery]

    H -->|需求 / 反馈 / 决策| S
    S --> D
    D -->|当前 Design Baseline| S
    S -->|受控工作意图| G
    G -->|授权边界| E
    E -->|真实观察与 Evidence| V
    V -->|PASS / REWORK / DECISION| S
    S --> L
    L -->|可体验结果| H
    H -->|Accept / Reject / New Requirement| S
```

这里没有假设：

- Owner 是不是常驻 Agent；
- Executor 是不是 Worker；
- 是否有消息队列；
- 是否用 GitHub；
- 是否用某种 Agent SDK；
- 是否采用 Claim / Lease。

这些都属于后续实现策略。

---

## 3. 十个长期责任域

### 3.1 Human Experience

对 Human 负责的产品表面。

主要责任：

- 创建/进入 Project；
- 表达 Goal；
- 查看 HyAgent 当前理解；
- 查看关键场景、范围、风险与 Decision；
- 只在真正需要时处理 Human Decision；
- 直接体验 Delivery；
- 完成最终 Acceptance；
- 查看历史 Goal 和真实结果。

它不拥有底层 Task/Execution 生命周期，也不把 UI local state 变成产品事实。

### 3.2 Goal Stewardship

这是 HyAgent 的核心连续责任域。

它负责保证：

> 一个 Goal 从 Human Intent 进入以后，始终有明确责任主体知道“现在到底要做什么、为什么、做到哪一步、下一步由谁负责、什么时候才值得再找 Human”。

主要责任：

- 当前 Goal 责任归属；
- next responsibility；
- 需求理解过程组织；
- Engineering Solution 组织；
- Task / Work Intent 组织；
- 执行协调；
- Review / REWORK；
- Delivery 综合；
- Human Reject 后的重新分类。

它是一种持续能力，不预设为一个常驻服务或 Agent。

### 3.3 Requirement & Design

负责把持续、零散、上下文相关的 Human 输入变成 current design facts。

主要责任：

- Requirement Evidence；
- Business Understanding；
- Scenario Synthesis；
- Assumption / Unknown；
- Decision 输入；
- Design Baseline；
- Impact Reconciliation；
- supersession。

这里解决的是“理解和设计”，不是执行调度。

### 3.4 Engineering Governance

这是 ADS 语义应该进入的位置。

它负责让工程行为**可信和可控**，而不是负责理解 Human。

主要责任：

- Principal / Authority；
- Policy；
- Work / Action identity；
- bounded action / execution constraints；
- mutation authorization；
- validation / evidence requirements；
- lifecycle integrity；
- review / acceptance authorization；
- completion integrity；
- version / compatibility / conformance。

这里称为 **Engineering Governance Kernel**。

它继承 ADS 已验证语义，但不预设复用 ADS 当前实现。

### 3.5 Engineering Execution

负责把已经获得合法边界的工程意图变成真实动作。

执行对象可以是：

- source tree；
- files / docs；
- build environment；
- test environment；
- CI；
- Provider；
- Device；
- runtime system；
- deployment environment；
- Human engineer workspace。

执行者可以是：Human、Coding Agent、本地 Agent、CI、Builder、Tester、Device Worker 或其他工具。

这个责任域不决定产品目标，也不修改 Human Acceptance。

### 3.6 Project Intelligence

维护“当前项目真实是什么”。

主要责任：

- Project identity / scope；
- repositories / assets；
- architecture / module map；
- technology facts；
- build / test / validation；
- runtime / device；
- policy / security；
- ADR / accepted decisions；
- compatibility；
- current Slice；
- known issues / failures。

Project Intelligence 是长期项目事实，Context 只是某一次工作选择出的子集。

### 3.7 Professional Capability

把 HyAgent 从通用工程 Agent 变成特定软件工程领域解决方案平台。

主要对象：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience。

主要责任：

- identity；
- version；
- applicability；
- provenance；
- lifecycle；
- selection / recommendation；
- replay / validation；
- promotion proposal。

### 3.8 Evidence & Delivery

负责从真实工程动作回到“负责人能够审、Human 能够验收”的结果。

主要责任：

- Evidence identity；
- source / integrity / availability；
- Validation observation；
- Review input；
- Engineering Acceptance；
- Delivery aggregation；
- known limitation；
- Human Acceptance input。

Evidence payload 不要求全部复制到 HyAgent，但可用性和 provenance 必须能解析。

### 3.9 Integration

负责连接 HyAgent 与外部世界。

包括但不限于：

- VCS / code hosting；
- Issue / PR / MR；
- CI / artifact；
- local filesystem；
- build toolchain；
- device；
- model provider；
- enterprise platform；
- plugins / tools / protocols。

Integration 只做 binding / transport / observed capability，不拥有 HyAgent Core semantic。

### 3.10 Trust & Assurance

跨越其他责任域，负责系统是否值得信任。

主要责任：

- identity；
- authority provenance；
- policy resolution；
- data egress；
- secret boundary；
- audit；
- fact freshness；
- provenance；
- mutation isolation；
- degraded mode；
- integrity；
- security review。

---

## 4. 三类核心架构对象：Fact、Intent、Observation

为了避免把产品模型、执行机制和 Provider 状态混在一起，技术架构引入三个通用语义类别。

它们不是新的 Human-facing 产品术语，而是内部架构组织方式。

### 4.1 Fact

表示系统当前可以引用的事实。

例如：

- current Design Baseline；
- current Project Fact；
- Task；
- Decision；
- accepted Skill version；
- Provider readback snapshot。

Fact 需要 identity、source、currentness、provenance 和适当 lifecycle。

### 4.2 Intent

表示“希望发生什么”。

例如：

- propose design change；
- create Task；
- modify source；
- run build；
- flash device；
- merge change；
- accept Delivery。

Intent 本身不代表动作已经发生，也不自动产生 Authority。

### 4.3 Observation

表示“实际观察到发生了什么”。

例如：

- file changed；
- commit created；
- build passed；
- device rebooted；
- test failed；
- Provider says merged；
- Human says accepted。

Observation 经过治理和解释后，可以形成新的 Fact、Evidence、Review 或 Acceptance。

### 4.4 为什么需要区分

如果不区分：

- Agent 说“我会合并”可能被误写成 merged；
- Agent 说“测试通过”可能被误写成 Validation PASS；
- UI 点击“接受”可能在 Authority 不足时错误完成 Goal；
- stale Provider projection 可能被当成 current fact。

所以目标架构需要稳定保持：

`Intent != Authorized Action != Observation != Evidence != Acceptance`

---

## 5. Goal Stewardship 与运行实例解耦

### 5.1 稳定的是责任，不是进程

Goal Stewardship 至少需要恢复：

- Goal intent；
- current Design Baseline；
- active Decision；
- current Engineering Solution；
- Task graph / work intents；
- active executions；
- latest Review / REWORK；
- current risks / unknowns；
- Human Acceptance expectations；
- current Authority；
- important Project Fact freshness；
- next responsibility。

### 5.2 可以有多种承载方式

同一个架构契约应允许：

- 一次请求启动一个 Owner Agent；
- 长运行 Owner；
- durable workflow 唤醒模型；
- Human Owner + AI assistant；
- 多模型分别承担设计/Review，但共享同一个 Owner responsibility；
- 负责人切换模型后继续。

因此架构稳定对象应该是：

**Owner Assignment + Goal State + Stewardship Checkpoint / Handoff**

而不是“Owner Agent Session”。

---

## 6. 有界执行从“执行目标”开始设计

历史工程系统通常默认执行目标就是 repository/workspace。

HyAgent 需要更通用的 **Execution Target**。

目标可以是：

- source / repo；
- document；
- build environment；
- runtime environment；
- provider object；
- device；
- deployment target；
- diagnostic target；
- composite target。

### 6.1 有界执行最小语义

任何有副作用的工程执行至少应明确：

- 谁负责；
- 对什么 target；
- 允许什么 action；
- 不允许什么；
- 基于哪个 current fact / baseline；
- 期望结果；
- 怎样验证；
- 需要什么 Evidence；
- 什么情况停止或升级。

这就是 Execution Boundary 的稳定语义。

具体是否叫 `Execution Contract` 可以保留，但不能要求每个场景都拥有 branch、lease、workspace、timeout 等历史字段。

---

## 7. Mutation Isolation 而不是全局 One Writer

长期架构需要处理冲突写，但不能把单 workspace 的历史经验扩大成全局约束。

### 7.1 Mutation Domain

每个 mutation 应落在某个可识别的冲突域，例如：

- 同一个 source workspace；
- 同一 branch / change set；
- 同一 device firmware slot；
- 同一 deployment target；
- 同一 project configuration object。

### 7.2 隔离策略可以不同

可能使用：

- exclusive writer；
- independent workspace；
- worktree / branch；
- optimistic version check；
- resource lock；
- device partition；
- idempotency key；
- compare-and-swap。

架构稳定的是“冲突 mutation 不互相破坏”，不是某一种锁策略。

---

## 8. Professional Capability 与 Context 的关系

专业能力和 Context 不应先被设计成两个固定 Engine。

正确关系是：

1. Goal Stewardship 需要完成某个责任；
2. Project Intelligence 给出当前项目事实；
3. Professional Capability 提供适用领域能力；
4. 系统选择最小充分 Context；
5. 当前 Owner / Executor 使用这些 Context 完成工作；
6. Context Snapshot 保留来源、freshness 和数据边界。

因此架构必须有：

- Capability Resolver；
- Context Selection Contract；
- Context Snapshot；

但它们可以由同一逻辑模块、不同组件或不同部署承载。

---

## 9. Engineering Governance Kernel 的稳定边界

Governance Kernel 不应该拥有全部产品事实，也不负责“思考”。

它只负责确定性边界。

### 9.1 必须有的能力

- Principal / responsibility identity；
- Authority resolution；
- policy resolution；
- action / execution authorization；
- lifecycle integrity；
- acceptance authorization；
- evidence requirement / provenance rule；
- conflict / stale guard；
- completion integrity；
- version / compatibility / conformance。

### 9.2 不应该做的事情

- 自动理解 Human 需求；
- 选择产品方案；
- 判断 UX 是否好；
- 自动把模型推断提升成 Accepted fact；
- 决定专业 Skill 的业务适用性；
- 替 Human 做最终 Acceptance。

### 9.3 ADS 代码复用方式

后续针对每一项 Governance Capability 单独判定：

`REUSE / ADAPT / REWRITE / REFERENCE / RETIRE`

不存在“整个 ADS Core 必须整体迁移”的假设。

---

## 10. 外部系统与事实边界

### 10.1 HyAgent-owned semantic

例如：

- Goal；
- current Design Baseline；
- Owner responsibility；
- Decision；
- Task / Work intent；
- Review；
- Delivery；
- Human Acceptance；
- Knowledge lifecycle state。

### 10.2 External-owned fact

例如：

- Git commit；
- PR / MR；
- CI run；
- device observation；
- deployment state；
- external identity / permission；
- model response。

### 10.3 Binding

Binding 负责把两边关联，并明确：

- observed version；
- freshness；
- provider identity；
- readback；
- loss / deletion / outage 行为。

Provider unavailable 时，不应该让整个 Goal 自动失效；只对依赖最新 Provider 事实的动作 fail-closed。

---

## 11. 部署不是架构起点

### 11.1 Local Slice

可以把多个责任域放进一个应用/进程，只要逻辑边界不丢。

目标：最低资源成本跑通真实闭环。

### 11.2 Team

增加共享 facts、共享 project/knowledge、remote executor、集中 audit、多人协作。

### 11.3 Enterprise

在真实需求出现后增加 HA、组织策略、隔离、企业身份、跨网络 Worker、多租户等。

这三个形态共享相同产品语义，不是三套架构。

---

## 12. Slice 0 最小责任组合

Slice 0 只要求以下责任能够形成闭环：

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

Slice 0 可以先没有：

- distributed worker pool；
- worker acquisition；
- universal lease service；
- microservices；
- enterprise tenancy；
- knowledge marketplace；
- automatic experience promotion；
- advanced model router；
- vector memory platform。

但不能缺：

- durable Goal；
- current Design Baseline；
- recoverable stewardship；
- bounded real execution；
- Evidence；
- Review / REWORK；
- Delivery；
- Human Acceptance。

---

## 13. 这套责任架构怎样验证

Architecture Review 不问“模块图是不是漂亮”，而用场景打它。

至少验证：

1. Human 只给一个功能目标，系统能形成 Design Baseline 后再执行；
2. Human 中途补充要求，当前设计可以重构而不是继续补丁；
3. Owner 模型/Session 切换后继续同一个 Goal；
4. Coding Agent 和 Device Worker 都能在同一有界执行语义下工作；
5. GitHub 暂时不可用时，非 Git 工作仍能继续；
6. 两个不冲突 source task 可以隔离并行，不需要全局 one-writer；
7. Human Reject 后系统能回到需求/设计/实现正确层级；
8. Domain Skill 增加不会要求修改 Governance Core；
9. Local Slice 扩成 Team 时不修改 Goal / Evidence / Acceptance 语义。

如果某个历史 ADS 机制无法帮助这些场景成立，它就不应因为“以前已经做过”而进入目标架构。
