# 用户场景与端到端流程

## 1. 用户不是在“使用一个模型”

HyAgent 的业务入口是项目和任务。用户关心的是工程目标、当前事实、执行状态、变更、验证、证据和决策。

```mermaid
journey
    title 工程师完成真实任务的主旅程
    section 进入项目
      打开项目工作台: 5: 工程师
      查看当前版本与重点任务: 5: 工程师
      选择/创建任务: 5: 工程师
    section 准备工作
      获取相关项目事实: 4: HyAgent
      识别领域与场景: 4: HyAgent
      明确目标与边界: 5: 工程师,HyAgent
    section 执行
      形成计划并执行: 4: HyAgent
      处理可恢复失败: 4: HyAgent
      仅在关键决策时请求 Human: 5: 工程师,负责人
    section 交付
      验证结果: 5: HyAgent
      汇总证据: 5: HyAgent
      Review/Acceptance: 5: 负责人
      沉淀经验候选: 4: HyAgent
```

## 2. 场景 S1：新项目接入

目标：让 HyAgent 对一个真实项目形成可持续使用的项目认知，而不是依赖一次性的长 Prompt。

```mermaid
flowchart LR
    A[选择项目] --> B[识别工程范围]
    B --> C[确认项目目标与当前版本]
    C --> D[确认模块/规则/验证方式]
    D --> E[确认领域与场景]
    E --> F[项目画像可用]
    F --> G[进入真实任务]
```

用户应看到：

- 项目简介与当前阶段；
- 当前 Slice / 版本目标；
- 关键模块和工程环境；
- 当前任务；
- 规则与已知限制；
- 已启用的领域能力；
- 最近的变更、风险和决策。

## 3. 场景 S2：实现一个功能

```mermaid
sequenceDiagram
    actor U as 工程师/Owner
    participant H as HyAgent
    participant P as Project
    participant R as Reviewer/Acceptance

    U->>H: 创建功能任务
    H->>P: 获取项目事实、约束和相关历史
    H-->>U: 给出目标理解、边界和计划
    H->>P: 在授权范围内执行变更
    H->>P: 执行验证
    H-->>R: 提交变更、结果和证据
    alt 通过
        R-->>H: Acceptance
        H-->>U: 任务完成
    else 返工
        R-->>H: REWORK 原因
        H->>P: 修正并重新验证
    else 需要决策
        R-->>U: Human Decision
        U-->>H: 决策结果
    end
```

产品必须保证：返工不是重新开一段没有上下文的对话；任务、执行、证据和评审始终属于同一工作闭环。

## 4. 场景 S3：复杂问题诊断

适用于运行一段时间后异常、性能退化、依赖冲突、板端故障、视频链路问题等。

```mermaid
flowchart TD
    A[问题现象] --> B[确认环境与复现条件]
    B --> C[读取相关历史与已知失败模式]
    C --> D[形成诊断假设]
    D --> E[设计最小验证]
    E --> F{假设成立?}
    F -->|否| D
    F -->|是| G[实施修复]
    G --> H[回归验证]
    H --> I[结果与证据]
    I --> J[形成 Failure Signature / Recipe 候选]
```

业务要求：

- 每个假设要能对应验证；
- 失败原因和排除过程可回看；
- 同类问题再次出现时优先复用已有经验；
- 诊断过程不能无限发散。

## 5. 场景 S4：跨平台 / 跨环境适配

用户关心的不是“生成一份兼容代码”，而是：

- 当前差异是什么；
- 哪些是平台差异，哪些是项目差异；
- 哪些能力应该抽象，哪些不应该；
- 如何证明多个目标环境均满足要求；
- 未来新增平台是否需要重新改核心逻辑。

HyAgent 应把多环境验证结果与同一 Task/Change 关联，避免每个平台形成独立的事实孤岛。

## 6. 场景 S5：技术负责人进行 Review

Reviewer 不应被迫阅读完整执行过程，只需要快速回答：

- 目标是什么；
- 实际改了什么；
- 为什么这样改；
- 是否越过范围；
- 哪些验证已执行；
- 哪些 Evidence 支持结果；
- 是否有已知风险和未解决项；
- 需要 PASS、REWORK 还是 HUMAN_DECISION。

```mermaid
flowchart LR
    A[Task Goal] --> R[Review Workspace]
    B[Change Summary] --> R
    C[Validation] --> R
    D[Evidence] --> R
    E[Known Risks] --> R
    R --> F{Decision}
    F --> P[PASS]
    F --> W[REWORK]
    F --> H[HUMAN_DECISION]
```

## 7. 场景 S6：经验复用

任务完成后系统可以提出经验候选，但不能自动宣布为组织标准。

```mermaid
flowchart LR
    A[真实任务结果] --> B[Experience Candidate]
    B --> C[验证适用范围]
    C --> D[再次使用/Replay]
    D --> E{稳定可复用?}
    E -->|否| F[保留局部/拒绝]
    E -->|是| G[组织级能力]
```

用户需要能够看到经验来自哪个项目、哪个任务、验证过几次、适用于哪些场景。

## 8. 场景 S7：项目 Owner 管理产品 Slice

项目 Owner 不是只看 Issue 数量，而是看当前版本是否真正可用。

项目视图应同时表达：

- 当前 Slice 的用户目标；
- 端到端场景；
- 必需能力；
- 当前阻塞；
- 用户可用性；
- 实际使用反馈；
- 下一阶段触发条件。

只有真实用户闭环成立，Slice 才可以完成。
