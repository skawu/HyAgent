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
- **关系事实不能自动升级成责任事实**：被调用、在本机、被支持、被集成都不等于由 HyAgent 拥有、安装、运行、承担资源或获得 Authority；依据不足时责任保持 Unknown。

## 产品形态

### 单机版

HyAgent Desktop 是完整产品；本地 Workspace、产品理解、Goal、Agent 交付、工具、验证和经验积累不依赖 Team Server。

### 团队版

多个完整 HyAgent Desktop + Team Collaboration / Shared Truth。

稳定原则：**协作集中，开发分布。** Team Server / Web 负责共享产品事实、Authority、Review、Decision、Conflict、Audit 和团队能力，不默认调度 Coding Agent 操作成员工作空间完成开发。

### 企业版

在团队协作之上沉淀跨产品、跨组织的企业 Policy、Standard、Method、Experience、Skill、Development Capability 与领域知识，使企业的软件工程能力能够持续复用和演进。

## 当前已通过评审的基线

- Product Requirements：`docs/product/hyagent-product-requirements-v4.md`（Human Product Gate PASS）
- Product Design：`docs/product/hyagent-product-design-v5.md`（Human Product Gate PASS）
- Product solution-formation amendment：`docs/product/solution-formation-discipline-v1.md`
- Product responsibility-boundary amendment：`docs/product/product-baseline-amendment-responsibility-boundary-discipline-v1.md`
- Human 产品评审：PASS
- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v3.md`（Human Architecture Gate PASS）
- Human 架构评审：PASS
- Detailed Design：`docs/design/hyagent-detailed-design-v2.md`（Human Detailed Design Gate PASS）
- Responsibility Boundary Invariants：`docs/design/responsibility-boundary-invariants-v1.md`
- Human 详细设计评审：PASS
- Technology Selection V3：PASS / ACCEPTED

## 当前主线

当前进行 **ADS 自校验 / 确定性治理硬化 / 迁移与 Conformance 收口**：

- `docs/implementation/implementation-wbs-v2.md`
- #86：Implementation 主线
- #87：Semantic Fact Repository —— **ENGINEERING ACCEPTED / INTEGRATED**（技术阻塞已清除；PR #118 已合并到当前治理分支，merge `8e630c5`）
- #88～#92：按依赖 BLOCKED
- #93：Responsibility Boundary Gate —— **HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #100 Goal Guard、#101 Requirement Realization：**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- 阶段语义：`technical blocker cleared != work admitted != execution authorized`；#87 通过不自动解锁 #100 / #93 / #101，解除 HOLD 需要独立阶段授权（Issue #107）；#88～#91 同理，只按其自身 current authority 判断，不由 #87 集成推导

当前首要系统不变量之一：

> **Relation Fact != Responsibility Fact。**

HyAgent 必须把调用、连接、部署位置、兼容、支持、集成等“关系事实”和 Ownership、Installation/Lifecycle/Resource Owner、Failure Domain、Packaging、Requirement Level、Authority 等“责任事实”分型存储、分型推理。LLM 的自然语言推断只能形成候选，不得无 Evidence 直接进入 Current Truth。

V2 稳定技术原则：

> **复用机制，自有语义。**

HyAgent 自研 Requirement / Product / Goal、ADS、Authority、Alignment、Acceptance、Shared Semantic Truth、Experience / Capability Governance；Provider SDK、MCP、A2A、Git、LSP/DAP、Playwright、数据库、OIDC、OpenTelemetry、OCI/ORAS、Sigstore/Cosign 等优先复用成熟生态。

Human-facing 文档和界面使用“自研 / 复用 / 适配 / 退役”等中文主称；`BUILD / REUSE / ADAPT / RETIRE` 只作为机器枚举或必要的跨工具标识。

## Workspace Fact Contract

本仓库是 HyAgent self-hosting workspace：

- `AGENTS.md`：稳定 Workspace entry contract；
- `.agents/`：当前 canonical machine-manageable facts / decisions；
- `docs/`：由事实派生的产品、架构、详细设计和技术选型基线。

任何 Agent 进入本仓库工作，都必须先读取 `AGENTS.md` 与 `.agents/`，不能把聊天上下文当成唯一事实源。
