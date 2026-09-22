# Human / Owner / Executor 产品主闭环

> 状态：Business Design Draft  
> 关联：#17 / #19 / #21  
> 边界：本文只定义业务角色、业务闭环和验收关系，不决定 Agent Runtime、调度器、数据库、消息总线或其它技术实现。

## 1. 设计结论

HyAgent 的理想工作方式是：

> Human 讲述需求、功能和验收期望；负责人理解需求并将其转化为可执行的工程方案和任务；执行者完成具体落地；负责人审查实际结果并组织返工；Human 对最终产品效果进行验收。

产品主闭环固定为：

```mermaid
flowchart LR
    H1[Human\n需求 / 功能 / 约束 / 验收期望] --> O1[负责人\n理解目标与工程转化]
    O1 --> O2[方案 / 范围 / 任务分解]
    O2 --> E[执行者\n任务落地与验证]
    E --> O3[负责人\n结果审查]
    O3 -->|REWORK| O2
    O3 -->|需要真正决策| HD[Human Decision]
    HD --> O2
    O3 -->|工程上达到交付条件| H2[Human\n最终产品验收]
    H2 -->|不满足真实需求| O1
    H2 -->|通过| D[完成 / 交付 / 经验沉淀]
```

这条链路是 HyAgent Business Design 的上位模型。后续 Workspace、Task、Execution、Review、Acceptance、Experience 等业务设计都必须能够解释并支撑该闭环。

## 2. 三类核心责任主体

### 2.1 Human

Human 是业务意图和最终价值的责任主体。

Human 主要负责：

- 描述需求、问题、目标和预期效果；
- 给出业务背景、约束和不能接受的结果；
- 对产品、范围、架构风险或不可逆事项做真正需要人工判断的 Decision；
- 对最终可见结果进行产品验收。

Human 默认不负责：

- 把一句需求手工拆成大量技术 Task；
- 在负责人和执行者之间搬运消息；
- 每完成一步就点击“继续”；
- 替执行者收集证据；
- 替负责人做常规 Review；
- 在没有真正决策问题时充当流程解锁器。

### 2.2 Owner / 负责人

负责人是一个 Goal / Feature / WorkItem 的端到端工程责任主体。

负责人负责把 Human 的业务语言转换成工程上可执行、可验证、可交付的工作。

核心职责：

1. 理解需求和真实目标；
2. 识别未知项、边界、依赖、风险和约束；
3. 必要时向 Human 发起真正的澄清或 Decision；
4. 形成工程方案；
5. 定义验收条件和验证要求；
6. 把目标分解为可执行 Task；
7. 明确任务优先级、依赖和执行条件；
8. 为 Task 匹配合适执行者；
9. 持续掌握执行进展和异常；
10. Review 实际落地结果，而不是只看执行者自报；
11. 决定 PASS / REWORK / HUMAN_DECISION；
12. 汇总完整交付结果，提交 Human 做最终验收。

负责人不等于固定 Agent 实例，也不等于某一个具体模型。它是稳定业务角色。

### 2.3 Executor / 执行者

执行者负责执行已经明确、已授权且具备验收条件的 Task。

执行者负责：

- 理解当前 Task 的 Goal、Scope、约束和 Validation；
- 在允许范围内完成实现、修改、构建、测试、调试、部署等工作；
- 记录结果、失败、验证和证据；
- 在可恢复范围内自行处理普通执行问题；
- 完成后把结果返回负责人。

执行者不得自行：

- 改变 Human 的产品目标；
- 扩大 Task Scope；
- 修改系统架构方向；
- 改写验收标准；
- 宣布整个 Goal 已经完成；
- 将普通执行困难升级成 Human Decision。

执行者可以有多个，也可以具备不同专业能力。多执行者协作不改变“负责人统一承担端到端交付责任”的原则。

## 3. 负责人不是消息路由器

负责人不是简单的任务转发器。

如果负责人只做：

`Human -> 转述 -> Executor -> 转述 -> Human`

那么 HyAgent 没有形成真正的工程责任闭环。

负责人必须提供独立工程价值：

```mermaid
flowchart TB
    I[Human Intent] --> U[理解真实目标]
    U --> S[工程方案]
    S --> B[任务分解与边界]
    B --> X[组织执行]
    X --> R[工程 Review]
    R --> A[形成可供 Human 验收的完整结果]
```

核心区别在于：负责人对“有没有真正做成”负责，而不仅对“任务有没有发出去”负责。

## 4. Owner Review 与 Human Acceptance 必须分开

HyAgent 必须明确区分两层验收。

### 4.1 Owner Engineering Review / Acceptance

负责人关注工程结果是否满足当前方案和任务合同：

- 是否实现了计划内容；
- 是否存在 Scope Drift；
- 是否通过要求的 Validation；
- Evidence 是否可信；
- 是否引入明显回归；
- 是否满足架构和项目规则；
- 是否达到向 Human 展示和验收的条件。

### 4.2 Human Product Acceptance

Human 关注最终结果是否解决真实需求：

- 功能是不是我真正想要的；
- 使用效果是否符合预期；
- 业务边界是否正确；
- 关键体验是否可接受；
- 是否愿意把这个版本投入真实使用。

```mermaid
flowchart LR
    X[Executor Result] --> OR[Owner Engineering Review]
    OR -->|REWORK| X
    OR -->|工程通过| HA[Human Product Acceptance]
    HA -->|业务不满足| O[Owner 重新理解 / 调整方案]
    HA -->|通过| C[Goal Completed]
```

工程上正确但业务上不符合预期，仍然不能算 Goal 完成。

## 5. Human Decision 的边界

Human Decision 不是流程默认步骤。

只有以下类型问题才应打断 Human：

- 目标存在无法由现有事实推导的关键歧义；
- 产品范围发生实质变化；
- 架构方向存在多个代价明显不同的选项；
- 存在高风险、不可逆或超出既有授权的操作；
- 验收目标本身发生冲突；
- 业务优先级必须由 Human 重新选择。

普通问题不构成 Human Decision，例如：

- Executor 需要重试一次构建；
- Reviewer 要求修正代码；
- 需要补测试；
- 同一 Task 可以继续 REWORK；
- 已有规则能够决定下一步。

## 6. 端到端状态

从业务视角，一个 Goal 的主生命周期可以表达为：

```mermaid
stateDiagram-v2
    [*] --> IntentCaptured
    IntentCaptured --> Understood
    Understood --> Planned
    Planned --> Executing
    Executing --> OwnerReview
    OwnerReview --> Planned: REWORK
    OwnerReview --> HumanDecision: 需要人工决策
    HumanDecision --> Planned
    OwnerReview --> HumanAcceptance: 工程条件满足
    HumanAcceptance --> Understood: 业务效果不符合预期
    HumanAcceptance --> Completed: Human 验收通过
    Completed --> [*]
```

这不是技术状态机定义，而是产品必须能让用户理解和追踪的业务阶段。

## 7. 多执行者与任务池

复杂 Goal 可以拆成多个 Task，由不同执行者并行或串行完成。

```mermaid
flowchart TB
    O[负责人] --> T1[Task A]
    O --> T2[Task B]
    O --> T3[Task C]
    T1 --> E1[Executor 1]
    T2 --> E2[Executor 2]
    T3 --> E3[Executor 3]
    E1 --> R[负责人统一 Review]
    E2 --> R
    E3 --> R
    R --> H[Human Final Acceptance]
```

业务规则：

- Task Pool 由负责人基于已理解的目标生成和维护；
- Executor 可以机械消费已允许执行的 Task，但不能自行创造产品优先级；
- 多 Task 完成不等于 Goal 自动完成；
- 负责人必须判断组合后的整体效果；
- Human 最终验收面对的是完整 Goal / Feature，而不是一堆孤立 Task。

## 8. HyAgent 产品价值由这个闭环体现

如果 HyAgent 最终只是：

`Human 写 Prompt -> Agent 改代码`

它与通用 Coding Agent 的产品边界就不成立。

HyAgent 应交付的是：

```text
需求表达
-> 工程理解
-> 方案形成
-> 任务分解
-> 专业执行
-> 真实验证
-> 负责人 Review
-> 自动返工闭环
-> Human 最终验收
-> 经验进入下一次任务
```

产品真正减少的是 Human 在中间环节的认知、协调、跟踪和机械确认成本，同时保留 Human 对业务目标与最终价值的控制权。

## 9. 对 Workspace 的直接要求

后续 Workspace 至少要分别支持三种工作视角：

### Human 视角

重点看到：

- 我提出了什么目标；
- 负责人如何理解；
- 当前整体进展；
- 是否有真正需要我决定的问题；
- 当前最终效果；
- 是否可以验收。

### Owner 视角

重点看到：

- Goal / Scope / Acceptance；
- 当前方案；
- Task Breakdown；
- Task Pool / Dependencies；
- Executor 状态；
- Validation / Evidence；
- Review / REWORK；
- 风险和 Human Decision；
- Final Delivery Summary。

### Executor 视角

重点看到：

- 当前被授权 Task；
- Scope / Constraints；
- 必需上下文；
- Validation；
- Evidence 要求；
- 执行结果和失败。

三个视角共享同一事实，不应形成三套独立任务系统。

## 10. 首个产品 Slice 的最低闭环

首个真正可用的 HyAgent Slice，不应该先追求复杂的自动调度或知识自动晋升。

最低闭环应证明：

1. Human 可以自然语言描述一个真实需求；
2. Owner 能给出准确目标理解与可接受的工程方案；
3. Owner 能分解至少一个可执行 Task；
4. Executor 能在真实项目中完成 Task；
5. 结果有可验证 Evidence；
6. Owner 可以进行工程 Review，并在需要时自动进入 REWORK；
7. Human 能看到完整结果并完成最终验收；
8. 全流程无需 Human 充当 Owner 与 Executor 的消息中转。

只有这条链路被真实用户重复使用，才说明 HyAgent 的核心产品模型成立。
