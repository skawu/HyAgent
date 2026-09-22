# HyAgent 系统设计文档

> 状态：System Design Baseline V1 — Draft  
> 设计目标：以最终产品愿景建立长期稳定的系统边界，再按可用垂直切片实施。  
> 迁移原则：现有实现是证据和候选，不是目标架构的默认答案。

## 1. 文档地图

| 文档 | 说明 |
|---|---|
| [01-product-vision-and-principles.md](01-product-vision-and-principles.md) | 产品愿景、目标用户、价值、边界、设计原则 |
| [02-reference-architecture.md](02-reference-architecture.md) | 总体架构、模块边界、关键运行链路 |
| [03-engineering-control-plane.md](03-engineering-control-plane.md) | Work、Authority、Contract、Policy、Evidence、Acceptance |
| [04-agent-runtime-context-and-model.md](04-agent-runtime-context-and-model.md) | Agent Runtime、Context、Composition、Model Gateway |
| [05-domain-skill-experience.md](05-domain-skill-experience.md) | Domain Pack、Scenario、Skill、Pattern、Experience |
| [06-platform-provider-tool.md](06-platform-provider-tool.md) | Provider、Tool Runtime、MCP、设备与外部系统接入 |
| [07-security-reliability-observability.md](07-security-reliability-observability.md) | 信任边界、安全、可靠性、审计与可观测性 |
| [08-data-contracts-and-technology.md](08-data-contracts-and-technology.md) | 数据模型、协议、存储、事件、技术路线 |
| [09-deployment-and-evolution.md](09-deployment-and-evolution.md) | 本地/团队/企业部署、扩展机制、兼容性 |
| [10-product-slices-and-roadmap.md](10-product-slices-and-roadmap.md) | 可用版本、技术波次、验证与演进 |
| [11-engineering-workspace.md](11-engineering-workspace.md) | Web/CLI/IDE 信息架构、Task Workbench、Human Decision、用户工作流 |

既有 ADS 文档视为设计输入和历史 provenance。发生冲突时，以本目录经 Design Gate 接受后的版本为准。

## 2. 设计阅读顺序

```mermaid
flowchart LR
    V[产品愿景] --> A[总体架构]
    A --> C[工程控制平面]
    A --> R[Agent Runtime]
    A --> D[Domain / Skill / Experience]
    C --> I[Integration / Provider / Tool]
    R --> I
    D --> R
    I --> S[Security / Reliability / Observability]
    S --> T[Data / Contracts / Technology]
    T --> E[Deployment / Evolution]
    E --> M[Product Slices / Roadmap]
    M --> W[Engineering Workspace]
```

## 3. 设计事实层级

设计与开发过程中统一使用四种事实：

- **Release Truth**：已经完成正式验收并发布，可作为外部依赖；
- **Development Truth**：当前开发基线已接受，可作为后续开发依赖；
- **Candidate**：仍处于设计、实现、评审或实验中的候选；
- **Historical Evidence**：历史实现、旧规则、事故记录、实验数据，只用于 provenance 与复盘。

Candidate 不能被描述成现行能力；Historical Evidence 不能因为“曾经存在”自动进入目标系统。

## 4. 架构约束

```mermaid
flowchart TB
    H[Human / Organization Authority] --> CP[Engineering Control Plane]
    AR[Agent Runtime] -->|Action Proposal| CP
    CP -->|ALLOW / DENY / HUMAN| TR[Tool Runtime]
    TR --> ENV[Workspace / CI / Device / Provider]
    ENV --> EV[Evidence]
    EV --> CP
    KP[Knowledge Plane] --> AR
    PP[Project Profile] --> CP
    PP --> AR
```

系统长期保持以下边界：

- `Authority != Capability`
- `WorkItem != Task != Execution`
- `Task state != Execution state`
- `ChangeSet != ChangeRequest`
- `Evidence != self-report`
- `merged != accepted`
- `chat != canonical authority`
- `candidate != truth`
- `one mutable physical workspace -> at most one active writer`
- 一个 Executor 的强能力不能提升其语义 Authority。

## 5. 写作和图示规范

设计文档采用工程文档写法：

- 先给设计结论，再解释理由、边界和取舍；
- 用领域术语，不用宣传式口号和拟人化 Agent 话术；
- 关键对象给出状态图、时序图、部署图或数据关系图；
- 技术选型必须写清“为什么选、何时不用、替代方案”；
- 不把产品愿景写成当前已实现能力；
- 图使用 Mermaid，便于 GitHub 原生渲染、版本管理和 Review。

## 6. 设计 Gate

System Design Baseline V1 通过前，只允许设计、ADR、schema 草案、scenario walkthrough、事实核对和原型验证；大规模 Core 迁移继续 HOLD。

Design Gate 通过后才进入：

`Capability Map -> Dependency DAG -> Usable Slice -> Technical Wave -> Migration Mapping -> Atomic Tasks`
