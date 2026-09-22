# HyAgent 业务功能设计 V1

> 状态：Business Design Draft  
> 关联：Issue #17 / #14  
> 原则：**业务设计先行。本文不决定技术架构和技术选型。**

## 1. 产品定位

HyAgent 是面向专业软件工程场景的工程智能体平台。

它不以“能生成多少代码”为核心目标，而是围绕真实项目，把需求理解、项目上下文、领域知识、工程工具、执行过程、验证证据、评审验收和经验复用组织成一个连续工作系统。

HyAgent 的核心组合模型是：

`Domain × Scenario × Project × Task`

- **Domain**：专业工程领域，例如 Qt、Rockchip、流媒体、Web、工业边缘；
- **Scenario**：领域中的具体工作情境，例如跨平台适配、板端调试、性能诊断、离线部署；
- **Project**：真实项目的代码、规则、架构、工具链、约束和历史决策；
- **Task**：用户当前要完成的具体工程工作。

HyAgent 的目标不是维护一组固定“角色 Agent”，而是针对当前任务组合真正需要的领域能力、项目事实、工程方法和工具。

```mermaid
flowchart LR
    D[Domain\n领域能力] --> C[任务级能力组合]
    S[Scenario\n工程场景] --> C
    P[Project\n项目事实与约束] --> C
    T[Task\n当前目标] --> C
    C --> O[可执行的工程工作单元]
```

## 2. 要解决的问题

专业软件工程中的主要成本并不只来自编码本身，而来自以下问题：

1. **进入项目状态慢**：工程师需要反复阅读代码、文档、构建脚本、历史 Issue 和口头约定；
2. **经验难复用**：问题处理方法分散在个人记忆、聊天、脚本和临时文档中；
3. **自动化容易越界**：工具具备修改能力，不代表应该修改，也不代表结果可以直接接受；
4. **任务完成标准模糊**：代码改完、测试通过、PR 合并并不天然等于业务目标完成；
5. **跨环境工作割裂**：代码仓库、构建环境、设备、CI、Issue、评审和知识资产分散在不同系统；
6. **通用智能工具缺少项目深度**：能处理通用问题，但很难长期掌握特定项目、领域和组织工程方法；
7. **项目容易变成“模块完成”而不是“用户可用”**：大量底层工作完成后，用户仍无法完成一个真实闭环。

HyAgent 的价值在于把这些环节纳入同一业务语义，而不是再增加一个聊天入口。

## 3. 目标用户

### 3.1 一线工程师

典型包括软件、嵌入式、Qt/C++、Linux、Web、流媒体、工业边缘工程师。

他们关注：

- 快速理解当前任务和相关代码；
- 得到符合项目约束的实施方案；
- 让重复性工程步骤自动完成；
- 在出现失败时快速定位原因；
- 确认变更是否真正达到预期。

### 3.2 技术负责人 / 架构负责人

关注：

- 任务是否符合产品和架构方向；
- 变更是否越过边界；
- 关键决策是否可追溯；
- 团队是否在重复解决同一类问题；
- 经验能否沉淀为组织能力。

### 3.3 项目 Owner

关注：

- 当前版本真正交付什么用户价值；
- 哪些任务处于可执行、阻塞、评审或需要决策状态；
- 自动化执行是否受控；
- 结果是否有充分证据；
- 下一阶段是否应根据真实使用结果调整。

### 3.4 平台 / 工程系统维护者

关注：

- 项目如何接入；
- 工具、执行环境和外部系统如何统一管理；
- 权限、规则和数据边界如何落地；
- 如何维护领域包、Skill、验证方法和经验库。

## 4. 产品核心价值

```mermaid
flowchart LR
    A[真实工程任务] --> B[项目与领域理解]
    B --> C[受控执行]
    C --> D[验证与证据]
    D --> E[评审与验收]
    E --> F[经验沉淀]
    F -.复用.-> B
```

HyAgent 提供四类长期价值：

- **项目理解**：让任务从真实项目事实出发，而不是从空白聊天开始；
- **专业执行**：使用领域方法和已验证工程能力完成工作；
- **可控交付**：高风险动作、变更范围、验证和验收有明确边界；
- **经验复用**：把成功方法、失败模式和验证方式变成可管理资产。

## 5. 业务能力地图

```mermaid
flowchart TB
    subgraph W[Engineering Workspace]
        W1[项目工作台]
        W2[任务工作台]
        W3[变更与证据]
        W4[决策与评审]
    end

    subgraph P[Project Intelligence]
        P1[项目画像]
        P2[架构与模块]
        P3[规则与约束]
        P4[历史事实]
    end

    subgraph D[Domain Engineering]
        D1[领域]
        D2[场景]
        D3[专业能力]
        D4[验证方法]
    end

    subgraph X[Task & Execution]
        X1[目标理解]
        X2[任务分解]
        X3[执行过程]
        X4[失败与返工]
    end

    subgraph V[Validation & Acceptance]
        V1[验证]
        V2[证据]
        V3[评审]
        V4[验收]
    end

    subgraph K[Knowledge & Experience]
        K1[Skill]
        K2[Pattern]
        K3[Failure Signature]
        K4[Experience]
    end

    subgraph A[Administration]
        A1[组织与项目]
        A2[权限与边界]
        A3[能力目录]
        A4[审计与使用情况]
    end

    W --> P
    W --> X
    P --> X
    D --> X
    X --> V
    V --> K
    K --> D
    A --> W
```

这些是业务能力域，不代表最终软件模块划分。

## 6. 核心业务对象

```mermaid
classDiagram
    class Organization
    class Project
    class ProjectProfile
    class Domain
    class Scenario
    class Task
    class Execution
    class Change
    class Validation
    class Evidence
    class Decision
    class Review
    class Acceptance
    class Skill
    class Experience

    Organization "1" --> "*" Project
    Project "1" --> "1" ProjectProfile
    Project "1" --> "*" Task
    Domain "*" --> "*" Scenario
    Task "*" --> "*" Domain
    Task "*" --> "*" Scenario
    Task "1" --> "*" Execution
    Execution "1" --> "0..*" Change
    Execution "1" --> "0..*" Validation
    Validation "1" --> "*" Evidence
    Task "1" --> "0..*" Decision
    Task "1" --> "0..*" Review
    Task "1" --> "0..1" Acceptance
    Domain "1" --> "*" Skill
    Execution "*" --> "*" Skill
    Execution "1" --> "0..*" Experience
```

业务语义：

- **Project**：用户开展工程工作的长期边界；
- **Project Profile**：项目长期事实与规则的结构化描述；
- **Task**：当前需要完成并可判断是否完成的工程目标；
- **Execution**：一次具体执行尝试；
- **Change**：执行产生的工程变更；
- **Validation**：对某个声明或变更进行验证；
- **Evidence**：支持判断的可追溯事实；
- **Decision**：需要责任主体明确选择的事项；
- **Review**：对方案、变更或结果的责任性判断；
- **Acceptance**：确认目标是否满足业务和工程验收；
- **Domain / Scenario / Skill**：用于组织专业工程能力；
- **Experience**：从真实执行中提炼、尚需治理和验证的经验资产。

## 7. 端到端用户旅程

### 7.1 项目接入

```mermaid
flowchart LR
    A[选择/创建项目] --> B[识别项目结构与来源]
    B --> C[确认项目画像]
    C --> D[确认领域/场景]
    D --> E[确认规则与边界]
    E --> F[进入项目工作台]
```

用户的目标不是“配置一个 Agent”，而是让 HyAgent 理解这个项目是什么、允许做什么、如何验证、哪些经验可用。

### 7.2 完成一个真实工程任务

```mermaid
flowchart LR
    A[提出任务] --> B[理解目标与项目上下文]
    B --> C[形成执行计划/任务分解]
    C --> D[执行]
    D --> E[验证]
    E --> F[证据与结果]
    F --> G{评审/验收}
    G -->|通过| H[交付/关闭]
    G -->|返工| C
    G -->|需要决策| I[Human Decision]
    I --> C
    H --> J[经验候选]
```

用户不需要充当执行者与负责人之间的“消息中转”。只有真正需要产品、架构、风险或权限决策时，才要求 Human Decision。

### 7.3 问题诊断

针对“构建失败、板端异常、性能退化、视频花屏、依赖问题”等场景，HyAgent 应支持：

`现象 -> 环境与历史事实 -> 假设 -> 验证 -> 排除/确认 -> 修复 -> 回归 -> 经验`

关键不是生成更多建议，而是让诊断过程可重复、可验证、可积累。

## 8. 七个主要业务域

### 8.1 Engineering Workspace

用户的统一工作入口。

主要功能：

- 项目总览；
- 当前版本 / Slice；
- 当前任务与优先级；
- 任务详情和执行状态；
- 变更、验证和证据；
- Review / Acceptance；
- Human Decision；
- 历史执行与经验；
- 领域能力使用情况。

Workspace 不是聊天窗口的包装。聊天可以存在，但 Project、Task、Execution、Change、Evidence、Decision 才是主要业务对象。

### 8.2 Project Intelligence

负责形成项目的长期事实：

- 项目定位和目标；
- 代码/文档/资产范围；
- 架构和模块；
- 开发规则；
- 构建、测试和验证方式；
- 运行环境和设备；
- 数据/安全边界；
- 历史决策；
- 当前产品 Slice；
- 已启用领域和能力。

目标是让新任务不再从零建立项目认知。

### 8.3 Domain Engineering

负责管理专业能力，而不是管理人格化角色。

业务功能包括：

- Domain 目录；
- Scenario 目录；
- 专业 Skill；
- 已验证 Pattern；
- Validation Recipe；
- Failure Signature；
- 适用范围和版本；
- 项目启用与禁用；
- 跨项目验证和晋升。

### 8.4 Task & Execution

负责从目标到执行的完整过程：

- Task 创建与目标澄清；
- 与当前产品 Slice 的关系；
- 任务分解；
- 执行计划；
- 执行状态；
- 失败与重试；
- 返工；
- 多次 Execution 记录；
- 执行者与环境信息；
- 结果发布。

### 8.5 Change & Delivery

把“做过修改”和“形成可交付变更”区分开。

主要能力：

- 变更集合；
- 多仓库变更关联；
- 变更范围；
- 变更请求；
- 集成状态；
- 发布/交付状态；
- 变更与 Task/Execution 的追溯关系。

### 8.6 Validation, Review & Acceptance

负责回答“到底有没有做成”。

主要能力：

- 验证计划；
- 自动与人工验证结果；
- Evidence 汇总；
- Semantic Review；
- 返工原因；
- Human Decision；
- Acceptance；
- Release/Delivery 资格。

“测试通过”“PR 合并”“Agent 自报完成”都不能单独等于 Acceptance。

### 8.7 Knowledge & Experience

任务结束后，对可复用经验进行治理：

- 候选 Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- ADR / Decision；
- Task Template；
- Experience。

一次成功只能形成候选，不自动成为组织标准。

## 9. Human 与自动化边界

自动化应该消除机械工作，不应该把责任边界模糊掉。

默认不需要 Human 逐步确认：

- 已授权范围内的实现；
- 常规构建/测试；
- 可恢复失败；
- 同一合同内的合理重试和修正；
- 已定义规则可以确定的下一步。

需要 Human Decision 的典型情况：

- 产品目标或范围改变；
- 架构方向发生实质变化；
- 多个方案都有明显业务取舍；
- 安全、成本、发布、数据边界存在不可逆风险；
- 权限不足或责任主体不明确；
- 当前事实不足以按照既定规则确定结果。

## 10. 信息架构原则

产品界面围绕“工程工作”组织，不围绕“模型会话”组织。

```mermaid
flowchart TB
    Home[Home / Portfolio]
    Project[Project Workspace]
    Task[Task Workspace]
    Change[Change & Validation]
    Knowledge[Domain & Knowledge]
    Admin[Administration]

    Home --> Project
    Project --> Task
    Task --> Change
    Project --> Knowledge
    Home --> Admin
```

用户进入项目后，首页应首先回答：

- 当前产品阶段/版本是什么；
- 现在最重要的工作是什么；
- 哪些任务正在执行、等待评审或需要决策；
- 最近有哪些变更和风险；
- 哪些经验正在被复用或需要维护。

## 11. 与通用 Coding Agent 的业务边界

HyAgent 不以“能否对话、补全代码、调用工具”作为差异点。

区别主要在：

| 维度 | 通用 Coding Agent | HyAgent |
|---|---|---|
| 工作入口 | 会话/代码请求 | Project + Task |
| 能力组织 | 通用模型能力 | Domain × Scenario × Project × Task |
| 项目长期事实 | 主要依赖上下文 | Project Intelligence |
| 完成判断 | Agent/用户即时判断 | Validation + Evidence + Review + Acceptance |
| 工程经验 | 多数停留在会话 | 结构化、可验证、可晋升资产 |
| 自动化边界 | 以工具权限为主 | 以业务责任与执行边界为主 |
| 交付方式 | 单次任务输出 | 项目持续工程闭环 |

## 12. 产品演进原则

HyAgent 的系统设计可以面向最终目标，但实现必须采用可用垂直切片。

每个产品阶段必须满足：

- 用户有明确入口；
- 能完成一个真实、有价值的工程任务；
- 端到端流程可重复；
- 结果可验证；
- 当前不支持什么是明确的；
- 已经从真实使用得到下一阶段输入。

不接受“底层模块已完成但用户还不能使用”作为阶段完成。

## 13. 首个业务切片候选

Business Design V1 暂定首个真实切片为：

> **单项目、单任务闭环：用户进入一个真实项目，创建/选择任务，HyAgent 使用项目事实和领域能力完成有界执行，形成验证、证据和结果，由负责人完成 Review/Acceptance。**

首个切片暂不要求：

- 多组织；
- 大规模 Worker Pool；
- 完整自动 Skill 推荐；
- 多模型调度；
- 企业级分布式部署；
- 完整经验自动晋升。

这些是否进入下一阶段，由真实使用数据决定。

## 14. 业务指标

阶段性重点指标：

- Task completion rate；
- First-pass acceptance rate；
- Rework rounds；
- Human Decision rate；
- Unnecessary human escalation rate；
- Scope drift；
- Invalid / missing evidence；
- Time / steps to usable result；
- Project onboarding friction；
- Knowledge / Skill reuse；
- 重复 Failure Signature 数量；
- 用户是否持续使用同一工作流完成下一项任务。

指标不是为了做报表，而是决定下一版本先解决什么。

## 15. 当前非目标

Business Design V1 不决定：

- 后端语言；
- 前端框架；
- 数据库；
- API 协议；
- 消息总线；
- 工作流引擎；
- 容器/编排平台；
- Agent SDK；
- 模型 Provider；
- 具体微服务拆分。

这些必须等业务设计通过后，从业务需求和非功能需求反推。

## 16. Business Design Gate

进入技术架构设计前必须确认：

1. 产品定位、目标用户与核心价值一致；
2. 七个业务域能够支持完整用户旅程；
3. 核心业务对象之间没有职责冲突；
4. Human / automation / review / acceptance 边界可解释；
5. 首个可用 Slice 可以由真实用户实际完成；
6. Huayan、HyRemoteView walkthrough 不暴露明显业务模型缺口；
7. 能从本文稳定推导出 Architecture Requirements。
