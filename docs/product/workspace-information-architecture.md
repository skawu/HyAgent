# Engineering Workspace 信息架构

## 1. 设计目标

Engineering Workspace 是用户使用 HyAgent 的主要业务入口。

它围绕 Project、Task、Change、Validation、Evidence、Decision 和 Knowledge 组织，而不是围绕聊天会话组织。

## 2. 顶层信息架构

```mermaid
flowchart TB
    Home[首页 / Portfolio]
    Projects[项目]
    Tasks[任务]
    Changes[变更与交付]
    Knowledge[领域与知识]
    Decisions[决策与评审]
    Admin[组织与管理]

    Home --> Projects
    Home --> Tasks
    Projects --> Tasks
    Tasks --> Changes
    Tasks --> Decisions
    Projects --> Knowledge
    Home --> Admin
```

## 3. 首页 / Portfolio

首页首先回答“现在最重要的工程工作是什么”。

建议展示：

- 近期项目；
- 当前 Product/Project Slice；
- 需要关注的 Task；
- 等待 Review/Acceptance 的工作；
- HUMAN_DECISION；
- 最近失败/风险；
- 最近完成的真实结果；
- 可复用经验或需要维护的知识候选。

不建议把“创建新聊天”作为首页第一动作。

## 4. Project Workspace

```mermaid
flowchart LR
    Overview[项目概览]
    Slice[当前 Slice]
    Work[任务]
    Changes[变更]
    Validation[验证与证据]
    Knowledge[领域与知识]
    Decisions[决策]
    Settings[项目设置]

    Overview --> Slice
    Overview --> Work
    Work --> Changes
    Work --> Validation
    Overview --> Knowledge
    Overview --> Decisions
    Overview --> Settings
```

### 项目概览

需要表达：

- 项目是什么；
- 当前版本/阶段交付什么；
- 当前最重要的 3～5 项工作；
- 主要风险；
- 最近变更；
- 当前领域能力；
- 最近决策。

### 当前 Slice

需要表达：

- target users；
- user value；
- end-to-end scenario；
- required capabilities；
- non-goals；
- 当前完成度不是“模块百分比”，而是用户闭环状态；
- 实际使用反馈；
- 下一 Slice 触发条件。

## 5. Task Workspace

Task 是工程工作的核心页面。

```mermaid
flowchart TB
    Goal[目标与验收]
    Context[项目/领域上下文]
    Plan[计划与分解]
    Exec[执行记录]
    Change[变更]
    Verify[验证与证据]
    Review[Review / Acceptance]
    Decision[Decision]
    Experience[经验候选]

    Goal --> Context
    Context --> Plan
    Plan --> Exec
    Exec --> Change
    Exec --> Verify
    Change --> Review
    Verify --> Review
    Review --> Decision
    Review --> Experience
```

### Task 头部必须快速回答

- 要完成什么；
- 为什么做；
- 服务哪个 Slice；
- 当前状态；
- 谁负责；
- 是否正在执行；
- 是否存在阻塞或需要决策；
- 最近一次 Review 结果。

### Execution 视图

用户可以查看：

- 每次 Execution 的目标；
- 使用了哪些项目/领域能力；
- 做了什么；
- 哪些动作失败；
- 哪些验证执行了；
- 最终结果与 Evidence；
- 是否产生 Rework。

默认不展示模型内部思维过程。

## 6. Change & Validation Workspace

变更视图需要将“改了什么”和“为什么这些改动是可信的”放在一起。

建议同屏关联：

- Change summary；
- changed scopes；
- related Task / Execution；
- Validation plan；
- Validation results；
- Evidence；
- known risks；
- Review status；
- delivery/release status。

## 7. Decision Center

Decision Center 只承载真正需要责任主体决策的事项。

```mermaid
flowchart LR
    A[Decision Request] --> B[问题与背景]
    B --> C[选项]
    C --> D[影响与风险]
    D --> E[建议选项]
    E --> F[Human Decision]
    F --> G[Decision Record]
```

每个 Decision 至少包含：

- 决策问题；
- 选项；
- 影响；
- 推荐；
- 最终选择；
- 决策人；
- 时间；
- 影响到哪些 Task / Project / Rule。

普通重试、常规实现选择和可恢复失败不进入 Decision Center。

## 8. Domain & Knowledge Workspace

主要用途不是浏览“提示词”，而是维护组织工程能力。

用户可查看：

- Domain；
- Scenario；
- Skills；
- Patterns；
- Validation Recipes；
- Failure Signatures；
- ADR/Decisions；
- Experience Candidates；
- 适用项目与使用记录；
- 生命周期和验证状态。

## 9. Chat 的位置

Chat 是交互方式之一，可以存在于 Project 或 Task 上下文中，但不能成为唯一业务容器。

合理方式：

- Task 内提问；
- 解释某个 Change；
- 请求重新规划；
- 查看为什么进入 HUMAN_DECISION；
- 查询某个 Domain/Skill。

不合理方式：

- 只有 Chat ID，没有 Task；
- 所有规则都靠聊天开场复制；
- 重要 Decision 只存在聊天中；
- 任务完成后无法从 Project 回溯。

## 10. 第一阶段页面范围

首个真实可用版本不需要一次做完所有页面。

建议首个 Slice 只要求：

- Project 列表/入口；
- Project Overview；
- Task Workspace；
- Change + Validation/Evidence；
- Review/Decision；
- 基础 Project Settings。

Domain/Knowledge 管理可以先提供只读或简化入口，等真实任务闭环验证后再扩展。
