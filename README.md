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
- HyAgent 要越做越有经验，而不是越做越自以为是；
- HyAgent 应帮助 Human 把问题想完整，而不是只把原话执行得更快；
- 技术方案必须有需求、架构、外部生态、用户约束和选型标准依据，不能从需求直接跳到偏好的实现；
- 当前产品/技术基线必须在真实用户使用中持续验证和演进，不因早期设计结论永久冻结。

## 产品形态

### 单机版

HyAgent Desktop 是完整产品；本地 Workspace、产品理解、Goal、Agent 交付、工具、验证和经验积累不依赖 Team Server。

### 团队版

多个完整 HyAgent Desktop + Team Collaboration / Shared Truth。

稳定原则：**协作集中，开发分布。** Team Server / Web 负责共享产品事实、Authority、Review、Decision、Conflict、Audit 和团队能力，不默认调度 Coding Agent 操作成员工作空间完成开发。

### 企业版

在团队协作之上沉淀跨产品、跨组织的企业 Policy、Standard、Method、Experience、Skill、Development Capability 与领域知识，使企业的软件工程能力能够持续复用和演进。

## 当前已通过评审的基线

- Product Requirements：`docs/product/hyagent-product-requirements-v3.md`
- Product Design：`docs/product/hyagent-product-design-v4.md`
- Human 产品评审：PASS
- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Human 架构评审：PASS
- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Human 详细设计评审：PASS
- Technology Selection：`docs/technology/technology-selection-v2.md`
- Human 技术选型评审：**PASS**
- Technology Decision：`.agents/decisions/technology/HYDEC-20260928-001-human-technology-selection-gate-pass-v2.md`

## 当前 Implementation 主线

Technology Selection V2 已接受，Implementation WBS 已正式解锁。

- WBS：`docs/implementation/implementation-wbs-v1.md`
- Technology Proof：`docs/technology/technology-validation-plan-v2.md`
- GitHub Implementation 主线：#86
- 当前执行任务：#87 `Semantic Fact Repository`

Phase 0A 依赖顺序：

`#87 Facts → #88 Native Agent Loop → #89 Model Router → #90 MCP → #91 Desktop/Runtime → #92 Qt License/LTS`

只有 #87 当前 ACTIVE；前置任务 PASS 后由 Owner Review 自动解锁下一任务，不需要 Human 作为流程“继续”按钮。

随后主线是：

`Phase 0A → Phase 0B/0C → MVS-01 单机最小可用垂直切片 → 真实用户试用 → Evidence 驱动产品/技术复评 → Team/Enterprise 验证`

稳定技术原则：

> **复用机制，自有语义。**

HyAgent 自研 Requirement / Product / Goal、ADS、Authority、Alignment、Acceptance、Shared Semantic Truth、Experience / Capability Governance；Provider SDK、MCP、A2A、Git、LSP/DAP、Playwright、数据库、OIDC、OpenTelemetry、OCI/ORAS、Sigstore/Cosign 等优先复用成熟生态。

## Workspace Fact Contract

本仓库是 HyAgent self-hosting workspace：

- `AGENTS.md`：稳定 Workspace entry contract；
- `.agents/`：当前 canonical machine-manageable facts / decisions；
- `docs/`：由事实派生的产品、架构、详细设计、技术选型与实施基线。

任何 Agent 进入本仓库工作，都必须先读取 `AGENTS.md` 与 `.agents/`，不能把聊天上下文当成唯一事实源。