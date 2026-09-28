# HyAgent Technology Selection Criteria V2

> 状态：**CURRENT TECHNOLOGY SELECTION METHOD**  
> 触发：`HRE-20260928-008`、`HRE-20260928-009`  
> 上游：Accepted Product / Architecture / Detailed Design + 当前 Goal Requirement / User & Organization Constraints  
> 下游：Technology Selection V2 / Human Technology Gate

---

# 1. 目的

Technology Selection 不再采用：

`HyAgent 需要什么 → 找一个能做的技术 → 定稿`

也不得在服务用户时采用：

`用户提出需求 → Agent 熟悉某技术 → 直接给实现方案`

改为：

```text
Requirement / Product Impact
        ↓
必要的 Architecture Analysis / Accepted Architecture
        ↓
形成技术能力与非功能约束
        ↓
User / Organization Constraints
        ↓
External Ecosystem Benchmark
        ↓
标准 / 官方 SDK / 成熟产品 / Framework / Protocol 候选
        ↓
Selection Criteria + Trade-off
        ↓
与 Human 讨论真正影响取舍的事项
        ↓
BUILD / REUSE / ADAPT / RETIRE
        ↓
PoC / Compatibility / Operations / License / Security Evidence
        ↓
Technology Selection
```

核心原则：

> **先把问题理解对，再把系统边界设计对，最后才讨论用什么实现。**

> **技术选型不是模型的偏好，而是有需求、有依据、有标准、有比较、有用户约束、有验证的工程决策。**

---

# 2. Technology Selection 前置条件：先判断方案深度

HyAgent 在进入 Technology Selection 前必须先判断当前变化等级。

## L0 — 局部确定性实现

明确 Bug、小范围 UI/行为修复、已有模式内的小改动；不改变产品语义、架构责任和长期技术承诺。

可以直接复用 Accepted Technology Baseline，不重新做全量选型，但仍需 Evidence / Review / Acceptance。

## L1 — 方案级变化

新增完整功能、引入重要第三方依赖、改变模块内部设计或新增集成。

至少需要：Requirement Impact、方案候选、技术依据、Architecture Compatibility、用户关键约束和必要 PoC。

## L2 — 架构级变化

新子系统、运行/数据/安全边界变化、跨模块责任重分配、长期存储/同步/执行机制变化。

必须经过 Architecture Impact / Architecture Decision 后再进入 Technology Selection。

## L3 — 产品/平台级变化

产品定位、核心对象、关键用户流程、团队/企业模式、重大安全/合规/商业边界变化。

必须返回 Product Requirement / Product Design，不允许技术实现直接吸收。

因此：

> **不是所有事情都走完整重流程，但 HyAgent 必须先判断“这是小实现，还是已经在改变方案/架构/产品”。**

---

# 3. 六级评价

每个技术域都必须从以下六层评价。

## L1 — Product / Requirement Fit

它是否真正满足用户目标、场景、Acceptance、非功能要求，并保持已经通过 Gate 的 Product / Goal / Authority / Evidence / Acceptance 语义？

如果技术要求反向修改产品语义，直接淘汰或触发 Technology REWORK，不允许产品迁就实现。

## L2 — Architecture Fit

是否符合既有责任边界、数据边界、Trust / Authority、Execution Plane、local-first / Desktop-first 等架构约束。

如果当前 Goal 会改变这些边界，必须先做 Architecture Impact，而不是用技术选型偷偷改架构。

## L3 — Ecosystem Leverage

行业是否已经存在：

- 开放标准；
- 官方 SDK；
- 主流 Framework；
- 可维护开源实现；
- 成熟开发者生态；
- IDE / Debug / Browser / Artifact / Identity 等现有基础设施。

若存在，默认假设是 REUSE / ADAPT，而不是 BUILD。

## L4 — Reliability / Security / Operations

检查：

- 成熟度；
- 发布与兼容政策；
- 安全更新；
- observability；
- crash/recovery；
- offline/local-first；
- auth/credential/data-egress；
- 企业私有化；
- license / supply chain；
- upgrade / migration。

## L5 — User / Organization Fit

技术选型必须显式吸收用户/组织现实：

- 已有技术栈与可复用资产；
- 团队技能与维护能力；
- 招聘/培训成本；
- 部署环境与设备条件；
- 本地 / 云 / 私有化约束；
- 采购与 license 接受度；
- 成本预算；
- 供应商战略和 lock-in 接受度；
- 企业开发规范 / 安全制度 / 合规要求；
- 用户对性能、可维护性、交付周期等取舍的偏好。

HyAgent 必须把这些转化为 Selection Constraints，而不是简单“用户说什么就选什么”，也不能因为技术上更先进就忽略用户的真实组织条件。

## L6 — Engineering Economics & Strategic Differentiation

检查：

- 开发成本；
- 维护成本；
- upstream 跟随成本；
- 跨平台 packaging；
- 调试复杂度；
- 性能与资源；
- vendor lock-in；
- escape hatch；
- 是否形成 HyAgent / 用户产品的真正差异化。

只有当某能力属于产品护城河，或者现有方案无法满足关键语义时，BUILD 才获得正向加分。

核心问题：

> **用户是否会因为我们自己重新实现这个东西而获得独有价值？**

如果答案是否定的，应优先复用。

---

# 4. BUILD / REUSE / ADAPT / RETIRE 决策规则

## REUSE

标准或成熟实现可以直接满足需求，HyAgent 只配置/调用。

典型：Git、SQLite、PostgreSQL、OIDC、OpenTelemetry、LSP、DAP。

## ADAPT

成熟生态解决了 70%–95% 通用问题，HyAgent 只增加自己的 product/governance adapter。

典型：Provider SDK、MCP、A2A、Playwright、IDE bridge、Agent runtime framework。

## BUILD

满足至少一个条件：

1. 属于 HyAgent / 用户产品的核心产品语义；
2. 外部方案无法表达关键 Authority / Product / Acceptance 语义；
3. 外部方案的约束会破坏关键 Architecture / local-first / sensitive-data boundary；
4. 可证明自研总成本低于适配/锁定成本；
5. 需要稳定、长期、供应商中立的业务内核。

## RETIRE

历史自研或候选能力已有成熟生态替代，而且保留会产生双重协议、双重事实源或额外维护成本时，应退役。

---

# 5. Human 参与规则：多听多问，但不转嫁分析责任

HyAgent 应优先从 Workspace facts、Requirement Evidence、代码、文档、运行环境和已有企业能力中恢复上下文。

只有当未知信息会实质改变方案时，才主动向 Human 提问，例如：

- 产品边界；
- 关键架构取舍；
- 成本/License；
- 组织已有技术资产；
- 安全/数据/部署政策；
- 长期维护与供应商策略；
- 不可逆技术承诺。

提问必须尽量包含：

`已知事实 → 未知点 → 可选方案 → 影响 → 推荐`

而不是让 Human 自己承担技术方案设计。

因此：

> **充分理解用户，而不是频繁询问用户。**

---

# 6. 各技术域 Gate 必答问题

## Desktop / IDE

- HyAgent 是否真的需要内置完整代码编辑器？
- VS Code Extension / Fork 能复用多少？
- Qt 独立 Product Workbench 是否更符合 Product-centered？
- 如果用 Qt，怎样复用 IDE/LSP/DAP，而不是自己造 IDE？

## Model

- 是否有官方 SDK？
- streaming/tool calling/structured output/MCP/multimodal/reasoning 怎么映射？
- provider-specific capability 如何保留？
- model qualification / fallback 如何实现？
- data egress / enterprise endpoint / local model 如何兼容？

## Agent Runtime

- turn loop、tool loop、handoff、checkpoint、interrupt、HITL、tracing、durability 哪些已有成熟框架？
- 哪些是 Framework 能提供的机制，哪些必须由 ADS/Goal Stewardship 拥有 Authority？
- 是否需要 Temporal 级 durable execution，还是本地数据库 + state machine 足够？

## Tool / MCP

- 能否直接用 MCP？
- local stdio / remote Streamable HTTP / OAuth 是否满足？
- HyAgent policy / approval / audit / evidence 放在哪一层？
- provider-side MCP connector 何时允许？
- Native Tool Contract 是否真的必要？

## Agent Interop

- 外部独立 Agent 是否可用 A2A？
- 内部 Owner/Executor 是否需要 A2A，还是内部治理 contract 更合适？

## Code Intelligence

- LSP / DAP / Tree-sitter / existing IDE 是否足够？
- 禁止无明确差异化价值地重造 language server / debugger。

## Artifact / Capability Package

- OCI Artifact / ORAS 能否承载 capability package？
- Sigstore/Cosign 能否承担签名/验证？
- 什么 HyAgent metadata 需要另加 manifest？

---

# 7. 评分原则

定量评分只做辅助，避免“总分最高自动获胜”。建议维度：

| 维度 | 权重倾向 |
|---|---:|
| Product / requirement fit | 极高 |
| Architecture fit | 极高 |
| Ecosystem reuse / interoperability | 高 |
| Reliability / maturity | 高 |
| Security / data boundary | 极高 |
| User / organization fit | 极高 |
| Long-term maintainability | 高 |
| Local / offline / cross-platform | 高 |
| Engineering cost | 中高 |
| Performance | 按场景 |
| Vendor neutrality / escape hatch | 中高 |
| Strategic differentiation | 高 |

任何 Product / Architecture / Security / User Hard Constraint 失败，即使总分高也不能入选。

---

# 8. Technology Gate 证据要求

每个 P0 技术选择必须有：

1. Requirement mapping；
2. Architecture mapping / impact；
3. User / Organization Constraints；
4. 至少 2–3 个现实候选（若确实只有一个标准，说明原因）；
5. 外部权威/官方资料；
6. REUSE / ADAPT / BUILD / RETIRE 决策；
7. selection criteria / trade-off；
8. license / lifecycle / compatibility 说明；
9. PoC 或可执行验证计划；
10. failure / fallback / migration path；
11. 明确“不自研什么”；
12. 对重大取舍给 Human 的解释与意见记录。

没有这些材料，不得只凭“熟悉”“流行”“最新”“看起来合适”通过 Technology Gate。
