# HyAgent

HyAgent 是**持续对完整软件工程目标负责的 Desktop-first 智能工程工作台**。

核心目标不是让模型多写代码，而是把 Human 的真实产品意图持续转化为可验证、可交付、可验收的软件结果，同时减少 Human 的中间协调负担。

稳定主链：

`Human Requirement Evidence → Requirements Analysis → Current Product → Goal → Multi-Agent Delivery → Validation / Engineering Acceptance → Delivery → Human Product Acceptance → Product Baseline / Experience`

## 当前核心产品心智

- Workspace 承载持久工程事实；
- Product 承载长期产品意图；
- Goal 承载阶段性产品变化；
- Engineering Work / Task 只承载实现；
- Human 面向 HyAgent 产品，不面向某个固定 Agent；
- Owner / Executor / Model 可替换，但 Goal responsibility 与产品事实不能丢失；
- Conversation 是交互和 Evidence 来源，不是产品事实库；
- Result != Engineering Acceptance != Human Product Acceptance；
- Product Progress != Task 完成百分比；
- 核心主干稳定，开发能力作为枝杈持续扩展；
- HyAgent 要越做越有经验，而不是越做越自以为是。

## 产品形态

### 单机版

HyAgent Desktop 是完整产品；本地 Workspace、产品理解、Goal、Agent 交付、工具、验证和经验积累不依赖 Team Server。

### 团队版

多个完整 HyAgent Desktop + Team Collaboration / Shared Truth。

稳定原则：**协作集中，开发分布。** Team Server / Web 负责共享产品事实、Authority、Review、Decision、Conflict、Audit 和团队能力，不默认调度 Coding Agent 操作成员工作空间完成开发。

### 企业版

在团队协作之上沉淀跨产品、跨组织的企业 Policy、Standard、Method、Experience、Skill、Development Capability 与领域知识，使企业的软件工程能力能够持续复用和演进。

## 当前已通过 Gate 的基线

- Product Requirements：`docs/product/hyagent-product-requirements-v3.md`
- Product Design：`docs/product/hyagent-product-design-v4.md`
- Human Product Gate：PASS
- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Human Architecture Gate：PASS
- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Human Detailed Design Gate：PASS

## 当前主线

当前正在进行 **Technology Selection V1**：

- `docs/technology/technology-selection-v1.md`
- `docs/technology/technology-selection-matrix-v1.md`
- `docs/technology/technology-validation-plan-v1.md`
- `docs/technology/technology-gate-v1.md`

Owner Technology Gate 当前：**PASS CANDIDATE / READY FOR HUMAN TECHNOLOGY GATE**。

Implementation WBS 仍然 HOLD，不能在 Technology Gate 通过前提前展开正式实现计划。

## Workspace Fact Contract

本仓库是 HyAgent self-hosting workspace：

- `AGENTS.md`：稳定 Workspace entry contract；
- `.agents/`：当前 canonical machine-manageable facts / decisions；
- `docs/`：由事实派生的产品、架构、详细设计和技术选型基线。

任何 Agent 进入本仓库工作，都必须先读取 `AGENTS.md` 与 `.agents/`，不能把聊天上下文当成唯一事实源。
