# 业务能力与对象模型

## 1. 目的

本文只定义业务能力和业务对象，不决定软件模块、服务拆分、数据库表或 API。

## 2. 业务能力分层

```mermaid
mindmap
  root((HyAgent))
    Engineering Workspace
      项目工作台
      任务工作台
      变更与证据
      决策与评审
    Project Intelligence
      项目画像
      架构与模块
      规则与约束
      当前产品 Slice
      历史事实
    Domain Engineering
      Domain
      Scenario
      Skill
      Pattern
      Validation Recipe
      Failure Signature
    Task & Execution
      目标理解
      任务分解
      执行
      返工
      Human Decision
    Change & Delivery
      Change
      Change Request
      多仓变更
      集成
      Release/Delivery
    Validation & Acceptance
      Validation
      Evidence
      Review
      Acceptance
    Knowledge & Experience
      Experience Candidate
      Replay
      Promotion
      Deprecation
    Administration
      Organization
      Project
      Member/Role
      Capability Catalog
      Audit
```

## 3. 核心业务对象

### Organization

组织级治理边界。用于表达项目归属、成员、组织级能力资产和管理策略。

### Project

用户持续开展工程工作的业务边界。Project 可以关联一个或多个代码仓库、设备环境和外部工程系统，但这些都不是 Project 本身。

### Project Profile

项目的长期结构化事实，包括项目目标、当前阶段、模块、规则、验证方式、环境、领域能力和已知限制。

### Product Slice / Project Slice

当前阶段要交付的真实用户价值。Slice 不是 Sprint，也不是模块里程碑。

至少包含：

- target user；
- user value；
- end-to-end scenario；
- required capabilities；
- non-goals；
- usability acceptance；
- feedback / telemetry；
- next-slice trigger。

### Task

一个可判定是否完成的工程目标。Task 必须属于 Project，并且应该说明与当前 Slice 的关系。

### Execution

对 Task 的一次具体执行尝试。一次 Task 可以有多次 Execution，例如首次实现、返工或不同环境验证。

### Change

Execution 产生的工程变更集合。Change 可能跨多个文件、仓库或外部工程对象。

### Validation

验证某个目标、声明或 Change 是否满足条件的活动。

### Evidence

支持判断的事实。Evidence 必须能回答“这个结论依据是什么”。

### Review

具有责任边界的评审活动，可以针对方案、Change、Validation、Evidence 或整体 Task 结果。

### Acceptance

确认 Task/目标是否真正达到业务和工程验收条件。

### Decision

必须由明确责任主体做出的选择。Human Decision 是 Decision 的一种，不是所有流程的默认步骤。

### Domain

专业工程能力的长期分类边界，如 Qt、Rockchip、Streaming Media。

### Scenario

Domain 中更具体的工作情境，如 Qt Embedded、Rockchip Debugging、Offline Deployment。

### Skill

可复用、可验证的工程方法或操作能力。

### Pattern

多次验证有效的设计/处理模式。

### Validation Recipe

可复用的验证方法。

### Failure Signature

已知失败模式及其识别特征、诊断方式和处理经验。

### Experience

从真实执行中产生、经过适用性和验证治理后可被复用的经验资产。

## 4. 关键关系

```mermaid
flowchart TB
    O[Organization] --> P[Project]
    P --> S[Current Slice]
    P --> PP[Project Profile]
    P --> T[Task]
    S --> T

    T --> E1[Execution 1]
    T --> E2[Execution 2 / Rework]

    E1 --> C[Change]
    E1 --> V[Validation]
    V --> EV[Evidence]
    C --> R[Review]
    EV --> R
    R --> A[Acceptance]

    D[Domain] --> SK[Skill]
    SC[Scenario] --> SK
    SK --> E1

    E1 --> EX[Experience Candidate]
    EX --> K[Knowledge/Experience]
```

## 5. 对象边界原则

必须长期保持以下区分：

- Project ≠ Repository；
- Slice ≠ Sprint ≠ Milestone；
- Task ≠ Execution；
- Execution ≠ Executor；
- Change ≠ Change Request；
- Validation ≠ Evidence；
- Evidence ≠ Agent 自报；
- Review ≠ Acceptance；
- Merge ≠ Acceptance；
- Skill ≠ Prompt；
- Experience ≠ Chat history；
- Domain ≠ Agent role。

## 6. Task 与 Slice 的关系

每个 Task 除技术分类外，应说明它对当前 Slice 的价值关系：

- `slice-critical`：直接阻塞当前用户闭环；
- `hard-prerequisite`：用户不直接感知，但安全/验收/兼容等无法绕过；
- `slice-supporting`：支撑当前 Slice；
- `future-slice`：属于后续版本；
- `architecture-only`：只为长期设计服务。

这套分类的目的不是自动算优先级，而是让产品负责人看清“我们现在做的工作到底是否服务当前用户版本”。

## 7. Experience 的业务生命周期

```mermaid
stateDiagram-v2
    [*] --> Local
    Local --> Candidate: 有真实任务来源
    Candidate --> Accepted: 验证/Replay/复用通过
    Candidate --> Rejected: 不成立或不可复用
    Accepted --> Deprecated: 被替代/不再推荐
    Deprecated --> [*]
    Rejected --> [*]
```

一次任务成功最多证明“这个方法在这个上下文中有效”，不能自动证明它是组织级最佳实践。

## 8. Domain × Scenario × Project × Task

该组合不是技术路由规则，而是业务上的“能力适配模型”。

示例：

`Qt + Embedded + 某 RK3588 项目 + 修复 QML 视频花屏`

意味着：

- 使用 Qt 领域知识；
- 采用嵌入式运行环境相关经验；
- 遵守该项目自身架构、工具链和规则；
- 围绕“视频花屏”这一任务选择相关能力。

最终目标是让同一 Domain 能跨项目复用，同一 Project 能组合多个 Domain，而不是为每个项目复制一套 Agent。
