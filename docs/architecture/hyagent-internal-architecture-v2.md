# HyAgent 内部技术架构 V2 — Product-aligned Architecture

> 状态：**CURRENT INTERNAL ARCHITECTURE CANDIDATE / PRE-ARCHITECTURE-GATE**  
> 上游产品需求：`docs/product/hyagent-product-requirements-v3.md`  
> 上游产品设计：`docs/product/hyagent-product-design-v4.md`  
> Human Product Gate：**PASS**  
> Product Gate Decision：`.agents/decisions/product/HYDEC-20260928-001-human-product-gate-pass-v3-v4.md`  
> 上一版：`hyagent-technical-architecture-v1.md` 及本目录既有 V1 架构文档仅作为历史架构输入与验证经验  
> Technology Selection：**HOLD**  
> Detailed Design / Implementation WBS：**HOLD**

---

# 0. 架构目的

本架构回答：

> **HyAgent 应由哪些稳定技术责任组成，才能在不破坏已通过 Product Gate 的产品语义前提下，长期支撑单机、团队和企业形态的软件工程交付？**

本架构不回答：

- 具体编程语言与 UI 框架；
- 数据库产品；
- IPC / RPC / 消息总线产品；
- Team Server 的同步协议；
- Agent SDK 供应商；
- 具体模型品牌；
- `.agents` 最终文件 / 数据库 Schema；
- 第一版 WBS。

固定推导顺序：

`Accepted Product Requirements → Accepted Product Design → Stable Responsibilities → Canonical Facts / Authority → Runtime Boundaries → Deployment Planes → Architecture Gate → Detailed Design / Technology Selection`

---

# 1. 不可被架构反向修改的产品约束

V2 架构必须把以下产品事实视为输入约束，而不是架构可重新讨论的偏好。

1. **Workspace → Product → Goal → Engineering Work / Tasks** 是核心对象责任层次。
2. Human-facing 中心是 **Product**，不是 Chat、Agent、Issue、Repository 或 Task。
3. HyAgent 对 Human 持续负责；Owner / Executor / Model 是可替换工作实例或资源。
4. Requirement Evidence、当前有效需求和 Product Capability 必须可追溯且不可由实现反向静默重写。
5. Product Progress、Engineering Progress、Requirement Alignment 必须分离。
6. Result、Engineering Acceptance、Delivery、Human Product Acceptance 必须分离。
7. 单机版必须是完整 HyAgent；Team / Enterprise 不能把 Desktop 降级为薄客户端。
8. **开发执行发生在 HyAgent Desktop / 明确的执行节点；Team Server / Web 当前不是 Agent 产品开发调度中心。**
9. Team 维护 Shared Truth 与 Authority；Enterprise 沉淀跨产品、跨组织的企业核心软件工程能力。
10. 核心主干稳定，开发范式 / 工具 / Skill / Experience / 企业能力以枝杈扩展。
11. 未经验证的能力不能伪装成正式支持；Capability / Experience / Model 均需要来源、范围、证据、可信级别和生命周期。
12. Conversation 是交互与 Evidence 来源，不是唯一事实模型。

任何架构方案与这些约束冲突，应判为 Architecture REWORK，而不能要求产品基线迁就实现。

---

# 2. V2 的核心架构判断

## 2.1 一个产品，两个主要运行平面

HyAgent 长期采用两个主要运行平面的产品架构，而不是“客户端 + 云端 Agent 平台”。

```text
┌────────────────────────────────────────────────────────────┐
│                    Collaboration / Governance Plane         │
│ Team / Enterprise Server + Web                            │
│ Shared Truth / Authority / Review / Decision / Audit      │
│ Team & Enterprise Capability / Policy / Dashboard         │
└───────────────────────▲────────────────────────────────────┘
                        │ semantic sync / collaboration
                        ▼
┌────────────────────────────────────────────────────────────┐
│                     Delivery / Execution Plane              │
│ HyAgent Desktop（第一等完整产品）                           │
│ Product Model / Goal Delivery / Owner & Executor Runtime   │
│ Model / Capability / Tool / Build / Test / Device / Git    │
│ Evidence / Validation / Local Workspace Facts              │
└────────────────────────────────────────────────────────────┘
```

稳定原则：

> **协作集中，开发分布；集中治理，分布交付。**

Team / Enterprise Server 可以协调共享 Goal、责任、事实变化、Review 与 Authority，但当前产品基线下不直接启动 Coding Agent 去操作成员工作空间完成产品开发。

未来如需要 CI Agent、无人值守测试或集中算力，应建模为受控 **Execution Node / Runner Capability**，而不是把 Team Server 本身变成开发主机。

## 2.2 Canonical 不等于中央数据库

“权威事实”表达的是语义 Authority，而不是物理位置。

- 单机模式：Workspace 本地事实可成为该 Workspace 的 canonical source；
- 团队模式：需要共享的产品语义进入 Team Shared Truth；
- 源码、设备日志、密钥和大体积敏感数据可以保持 Local-only；
- Team Server 可持有共享事实与本地事实的 provenance/reference，而无需持有全部 payload；
- UI、Dashboard、搜索索引、摘要、Agent Context 均属于 projection，不应成为事实源。

---

# 3. 九个稳定架构责任域

V2 按稳定责任域分解，不按微服务数量分解。

```text
Human / Web / Desktop UI
        │
        ▼
[1 Product Experience & Projection]
        │
        ▼
[2 Semantic Fact & Product Model] ←→ [8 Collaboration & Enterprise Governance]
        │                                  │
        ▼                                  ▼
[3 Goal Stewardship & ADS Governance] ←→ [9 Trust / Authority / Policy]
        │
  ┌─────┼─────────────┐
  ▼     ▼             ▼
[4 Capability]   [5 Model/Context]   [6 Execution & Integration]
  │                                  │
  └──────────────┬───────────────────┘
                 ▼
        [7 Evidence / Acceptance / Learning]
```

这些是逻辑责任，不代表“一域一进程”或“一域一服务”。

---

# 4. 责任域 1：Product Experience & Projection

负责把复杂工程事实投影为不同 Human / Agent 可理解的产品视图。

职责：

- Home Human Attention Center；
- Product Workspace；
- Goal Focus；
- Product Capability / Outcome / Alignment / Delivery / Decision 视图；
- Conversation / Assistant；
- Engineering 下钻；
- Web Dashboard / Review / Decision / Acceptance projection；
- “自上次查看后发生了什么”的 Human-semantic projection。

边界：

- Projection 不拥有 Requirement / Goal / Acceptance Authority；
- UI 状态不能成为 Goal completion truth；
- Chat history 不等于 Product Model；
- Desktop 和 Web 可以呈现同一 Shared Truth 的不同投影，但不能形成两套产品事实。

---

# 5. 责任域 2：Semantic Fact & Product Model

这是 HyAgent 的工程语义核心。

负责：

- Workspace 事实边界；
- Requirement Evidence 与 provenance；
- Requirement evolution relationship；
- 当前有效 Product Intent；
- Product Capability / Product Outcome / Constraint / Acceptance expectation；
- Goal 与 Product Delta；
- Current Product Baseline；
- materialized current truth 与完整历史之间的关联；
- `.agents` canonical facts；
- 从事实生成 Agent Context / UI Projection 的可追溯输入。

核心不变量：

```text
Raw Evidence != Analysis != Current Requirement != Product Capability
             != Engineering Design != Execution Result
```

当前产品事实由历史 Evidence、关系、Authority 与有效范围综合得出，不能采用“最后一句话赢”或“最新文件赢”。

架构上需要支持：

- append-preserving provenance；
- supersede / clarify / supplement / conflict 等语义关系；
- 当前事实 materialization；
- 反向追溯；
- semantic conflict detection；
- 事实版本与生效范围。

本阶段不锁定 Event Sourcing、关系数据库或文件 Schema。

---

# 6. 责任域 3：Goal Stewardship & ADS Governance

这是 HyAgent 持续交付责任的核心运行时。

## 6.1 顶层 Stewardship 属于 HyAgent

Human 面向 HyAgent。HyAgent 必须保证：

- Goal 不因 Agent / Model / Session 变化失去负责人；
- Goal 的产品结果定义持续可恢复；
- 内部多个 Owner / Executor 可以变化；
- 工作失败时优先自动 REWORK、重分解、换执行者或换模型；
- 只有真正需要 Human Authority 的事项才上升给 Human。

## 6.2 ADS 作为治理内核语义

ADS 保留为治理主干，至少保持：

`Owner → Authorized Work → Executor → Result/Evidence → Owner Review → PASS/REWORK → Engineering Acceptance`

并保持：

- Authority != Capability；
- Result != Acceptance；
- Executor 不能自行扩大 Scope；
- Machine PASS != Semantic PASS；
- Review 必须 fresh-read，不依赖执行者自报；
- Human 不做 Owner / Executor 间的消息中转。

## 6.3 Work 模型

V2 建议稳定区分：

- **Goal**：Human 可验收的阶段产品变化；
- **Product Outcome**：Goal 完成后必须成立的产品结果；
- **Responsibility Scope**：某 Owner 对哪部分结果负责；
- **Work Package**：为产生结果而组织的工程工作；
- **Authorized Action**：明确允许发生的 mutation / external operation；
- **Execution**：某次真实运行；
- **Result / Evidence**：运行产生的结果和可验证证据。

避免把 Goal 退化为 Task 列表。

---

# 7. 责任域 4：Development Capability

负责回答：

> **这种软件怎样被可靠开发？**

Development Capability 是“枝杈”运行机制，不改变主干治理。

能力可以来源于：

- HyAgent 官方已验证；
- 企业已验证；
- 团队已验证；
- Workspace 局部能力；
- 实验 / 适配中能力。

能力至少需要描述的语义维度：

- 适用软件 / 场景；
- 项目识别方式；
- 必要工具与环境；
- 构建 / 运行 / 调试方式；
- 测试 / 验证方式；
- 部署 / 设备方式；
- 数据 / 安全约束；
- 支持哪些 Owner / Executor responsibility；
- 当前可信级别与证据；
- 版本 / 兼容范围；
- 适用范围与来源。

Capability 运行时负责：

1. 检测当前 Goal 需要哪些能力；
2. 判断可用能力是否满足可信等级；
3. 组合必要 Skill / Tool / Validation Recipe / Domain Knowledge；
4. 未覆盖时进入“能力形成”流程，而不是直接伪装支持；
5. 将新能力保持在正确作用域，不能自动污染全局或官方能力。

---

# 8. 责任域 5：Model / Context / Provider Abstraction

模型是可替换智能资源，不是产品状态容器。

责任：

- Provider-neutral model capability contract；
- 模型资格 / 角色适配；
- Context selection；
- Tool / structured-output / coding / reasoning / multimodal 等能力描述；
- data-egress / source-access policy compatibility；
- 模型退化、重试、换模和 fallback；
- 对 Human 暴露能力不足，而不是掩盖。

关键架构规则：

- Product Facts 不存于模型上下文；
- Model switching 不改变 Goal identity / current truth；
- Owner role 与 Executor role 可使用不同能力等级模型；
- “某供应商模型”不能硬编码为某种产品角色；
- Context 必须从 canonical facts 与当前 Work 动态选择，而不是长期堆叠聊天记录。

---

# 9. 责任域 6：Execution & Integration

真实工程 mutation 的主要执行边界位于 Desktop 或显式受控 Execution Node。

Execution Target 可以包括：

- Workspace files / source；
- Git；
- build / test；
- terminal / local process；
- IDE / editor；
- container；
- CI/CD；
- remote source host；
- device / serial / CAN / debugger；
- runtime / deployment；
- docs / issue / external engineering provider。

必须保持：

- action authorization；
- mutation isolation；
- result capture；
- retry / idempotency where required；
- credential boundary；
- local sensitive data boundary；
- external side-effect auditability。

Team Server 不默认承担这些本地 mutation。

外部 CI、设备农场或未来 Runner 可以作为 Integration / Execution Node 被 Desktop/Goal Delivery 使用，但它们与 Team Collaboration Server 是不同责任。

---

# 10. 责任域 7：Evidence / Acceptance / Learning

此域连接“真实工程发生了什么”和“产品是否真的兑现”。

## 10.1 Evidence & Validation

负责：

- 结构化收集 build/test/runtime/device/UI/log 等 Evidence；
- 将 Evidence 关联到 Product Outcome / Work / Execution；
- 区分 Agent 自报与独立 Evidence；
- 评估 coverage / freshness / confidence；
- 为 Owner Review 与 Engineering Acceptance 提供输入。

## 10.2 Acceptance

至少分离：

- Executor Result；
- Owner Review；
- Engineering Acceptance；
- Delivery Ready；
- Human Product Acceptance；
- Product Baseline Update。

## 10.3 Learning / Experience

学习链路：

`Observation → Candidate Experience → Scope / Evidence / Review → Accepted Experience → Reuse → Revalidation → Promote / Deprecate / Reject`

经验：

- 不能修改历史 Evidence；
- 不能自动修改产品 Goal；
- 不能越权成为 Policy；
- 可以影响后续“怎么做”；
- 必须保留 applicability 和 counter-evidence。

---

# 11. 责任域 8：Collaboration & Enterprise Governance

此域主要运行在 Team / Enterprise Collaboration Plane。

## 11.1 Team Shared Truth

负责共享：

- 当前 Product / Goal / Requirement semantic；
- 产品变化候选；
- Decision；
- Review / Acceptance state；
- Responsibility / Authority；
- selected Evidence metadata / references；
- Team Capability / Experience；
- audit trail。

不要求默认共享：

- 全部源码；
- 全部本地日志；
- secret；
- 大体积二进制；
- Agent 临时 scratchpad / cache。

## 11.2 Semantic Change Collaboration

团队成员 / Desktop 对 shared truth 的修改应体现为受控 semantic change，而不是“任何人最后同步的文件就是团队事实”。

变化进入共享当前事实时必须考虑：

- 谁提出；
- 改变什么事实；
- 影响范围；
- 所需 Authority；
- 是否冲突；
- 是否需要显式 Decision；
- provenance。

具体同步协议、branch/merge 命名和 CRDT/数据库实现后置。

## 11.3 Enterprise Capability Governance

企业级负责：

- 企业 Policy / Standard / Method / Experience / Skill / Development Capability；
- 模型与 Provider 使用政策；
- 数据外发规则；
- capability promotion / deprecation；
- 跨产品复用；
- 组织审计。

企业能力的价值不是“存档”，而是进入新的 Goal Delivery 自动被选择和使用。

---

# 12. 责任域 9：Trust / Authority / Policy

Trust & Authority 是跨域基础，不属于某个单独 UI。

需要稳定表达：

- Human / Agent / Service / Provider / Device principal；
- Authority scope；
- delegation / revocation；
- capability 与 authority 分离；
- product / engineering / security / compliance / acceptance authority；
- data classification / egress；
- credential handling；
- side-effect approval；
- provenance / audit；
- policy conflict priority。

团队模式的“无异议即认可”不能解释为任意成员看过即可；是否可按无异议进入 shared truth，必须结合 affected scope 和 Authority。

---

# 13. 核心事实分类

V2 建议先稳定事实类别，而不是先锁定存储 Schema。

| 类别 | 示例 | Authority / 说明 |
|---|---|---|
| Raw Evidence | Human 原话、附件、测试结果 | append-preserving provenance |
| Analysis | Requirements Analysis、风险判断 | Owner-derived，可被新分析替代但需追溯 |
| Current Product Truth | 当前需求、Capability、Constraint | 综合 Evidence + Authority 得出 |
| Goal Truth | Goal、Outcome、状态、Alignment | HyAgent Stewardship 维护 |
| Decision | Human/Team Authority 决策 | 明确 Authority 与生效范围 |
| Engineering Work | Work Package、Action、Execution | 工程运行事实 |
| Evidence / Review | Validation、Review、Acceptance | 不与 Result 混同 |
| Capability / Experience | 开发能力、经验、Skill | 有 scope / trust / lifecycle |
| Policy | 企业/安全/数据制度 | 高 Authority，不由 Experience 自动产生 |
| Projection / Cache | UI 卡片、摘要、Agent Context | 可重建，不是 source of truth |

---

# 14. Desktop 内部逻辑边界

单机版不需要为了“架构漂亮”拆成大量服务。逻辑上应至少保持以下边界可测试、可替换：

```text
HyAgent Desktop
├─ Product Experience
├─ Workspace / Semantic Fact Core
├─ Product Intent & Projection Engine
├─ Goal Delivery Runtime
│  ├─ Stewardship
│  ├─ ADS Governance
│  └─ Owner / Executor coordination
├─ Development Capability Runtime
├─ Model / Context Gateway
├─ Execution / Tool Runtime
├─ Evidence / Validation / Acceptance
├─ Experience / Learning
└─ Collaboration Sync Client（Team/Enterprise 可选）
```

这些逻辑边界是否为进程、模块、库、线程或插件由 Detailed Design / Technology Selection 决定。

---

# 15. Team / Enterprise Server 逻辑边界

```text
Team / Enterprise Collaboration Service
├─ Identity / Membership
├─ Shared Semantic Truth
├─ Authority / Decision / Review
├─ Goal / Product collaboration state
├─ Semantic Change / Conflict
├─ Team Capability / Experience Registry
├─ Enterprise Policy / Capability Governance（Enterprise）
├─ Audit / Provenance
├─ Notification / Human Attention projection
├─ Web API
└─ Web UI
```

明确不作为当前默认责任：

```text
× Coding Agent farm
× 成员工作区源码执行器
× 默认远程 shell / build 主机
× 替 Desktop 调度产品开发 Agent
```

专用 Runner 如后续需要，必须以单独 Execution Node 信任边界接入。

---

# 16. 单机 → 团队 → 企业的架构演进

## 16.1 单机

- Desktop 自包含核心产品责任；
- Workspace local facts；
- 本地 execution；
- 可接外部 model/provider/tool；
- 无 Team Server 也成立。

## 16.2 团队

增加：

- Shared Semantic Truth；
- identity / Authority；
- semantic changes / conflicts；
- team review / decision；
- Team Capability / Experience；
- Web projection；
- Desktop sync client。

不删除 Desktop 的 Delivery Runtime。

## 16.3 企业

进一步增加：

- multi-team / multi-product scope；
- enterprise policy；
- enterprise capability promotion；
- model/provider/data governance；
- enterprise audit；
- cross-product capability reuse。

企业层不直接取代产品/团队层事实 Authority。

---

# 17. 关键端到端架构链路

## 17.1 从零产品

```text
Human Expression
→ Raw Requirement Evidence
→ Requirements Analysis
→ Current Product Intent / Capability
→ Human Product Baseline
→ Goal + Product Outcomes
→ Capability Selection
→ Owner Responsibility
→ Work / Executor / Execution
→ Evidence
→ Engineering Acceptance
→ Delivery
→ Human Product Acceptance
→ Product Baseline Update
→ Experience Candidate
```

## 17.2 已有产品变更

```text
Workspace Discovery
→ Existing Product Reconstruction
→ Confirmed / Inferred / Conflict / Unknown
→ Human-corrected Product Baseline
→ Goal / Delta
→ Delivery Loop
→ Baseline Update
```

## 17.3 团队协作

```text
Local Product/Goal Work
→ Candidate Semantic Change
→ Shared Truth Impact Analysis
→ Authority / Conflict
→ Review / Decision when required
→ Shared Current Truth
→ Other Desktops receive semantic update
```

## 17.4 企业能力形成

```text
Local Practice
→ Candidate Experience / Capability
→ Team Validation
→ Team Accepted Capability
→ Cross-product Evidence
→ Enterprise Candidate
→ Enterprise Authority Review
→ Enterprise Capability
→ New Goal automatic applicability / reuse
```

---

# 18. 与 V1 架构的继承与修正

## 18.1 继续保留的 V1 原则

- target-first；
- Authority != Capability；
- Goal stewardship；
- ADS governance semantics；
- Evidence-based acceptance；
- provider-neutral；
- context selection 与事实分离；
- canonical 不等于单一中心数据库；
- local sensitive payload 可不出网；
- mutation isolation；
- execution target 不以 Git-only 为中心。

## 18.2 必须修正的 V1 重心

1. `Project` 不再是 Human-facing 顶层长期对象，改为 `Workspace → Product → Goal`；
2. `Project Intelligence` 重新归入 Workspace / Product Semantic Fact Core，不再让“项目”吞掉产品语义；
3. Human Experience 从 Goal/Design 主视图提升为 Product-centered projection；
4. Team / Enterprise 明确采用“多个完整 Desktop + Collaboration Plane”；
5. Team Server 的 Remote Execution 从默认平台能力降级为未来可选 Execution Node；
6. Professional Capability 进一步收敛为可验证、可扩展的 Development Capability，并与 Experience / Enterprise Capability 晋级链路统一；
7. Requirement Evidence 与 current product truth 成为架构一等事实，而不是泛化的 Project Facts；
8. Product Progress / Alignment / Human Product Acceptance 成为明确的一等责任，不由工程 Task 状态间接推导。

因此 V1 架构文档不再直接作为当前架构基线，但可继续作为设计证据和历史验证输入。

---

# 19. 架构质量 Gate 条件

V2 进入 Human Architecture Gate 前必须至少证明：

1. 81 条 Target Product Requirements 的各 family 均有架构责任承接；
2. 两条核心用户旅程（0→1 / Existing Product）可以端到端闭合；
3. Desktop-only 模式不依赖 Team Server 成立；
4. Team 模式不要求源码上传服务器即可协作；
5. Team Server 不承担默认 Agent product-development execution；
6. Agent / Model / Session 替换不丢 Goal responsibility；
7. Requirement history 与 current intent 可并存；
8. Product progress / alignment / acceptance 不由 Task completion 冒充；
9. 未验证 Development Capability / Model 不会被伪装为已认证能力；
10. Enterprise capability 能从局部实践受控晋级并反向被后续 Goal 使用；
11. Authority 与 Capability 在单机、团队和企业形态下均不混淆；
12. Technology Selection 仍可后置，不需要通过选择具体框架才能解释架构。

---

# 20. 当前结论

V2 当前架构核心可以浓缩为：

> **HyAgent 以 Workspace Semantic Fact Core 保存可追溯工程语义，以 Product Model 维护 Human 当前有效产品事实，以 Goal Stewardship + ADS Governance 持续组织多 Owner / Executor 交付；Desktop 是 Development / Execution Plane，Team / Enterprise Server 是 Shared Truth / Authority / Capability Governance Plane；Development Capability、Model、Tool、Experience 都是可替换和可晋级的枝杈，但任何枝杈都必须遵守主干的事实、Authority、Evidence、Review 与 Acceptance 规则。**

下一步：完成 Product Requirements V3 → Architecture V2 traceability 与关键 Reference Case walkthrough，再提交 Human Architecture Gate。
