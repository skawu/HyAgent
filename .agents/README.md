# `.agents` — HyAgent Workspace Facts

`.agents/` 是当前 HyAgent Workspace 的 canonical machine-manageable fact and governance root。

本仓库正在自举验证 HyAgent 的 Workspace 模型。Bootstrap 应保持足够小：先通过真实工作验证语义，再扩展 Schema。

## 当前 canonical areas

- `requirements/evidence/` — Human 原始 Requirement Evidence 与来源；分析前记录。
- `requirements/analysis/` — 基于 Evidence 的 Owner Requirements Analysis；可以综合、归类、冲突分析，但不得改写原始 Human Evidence。
- `decisions/product/` — 已接受的 Human/Product Authority 决策。
- `decisions/architecture/` — 已接受的 Human/Architecture Authority 决策。
- `decisions/design/` — 已接受的 Human Detailed Design 决策。
- `decisions/technology/` — 已接受的 Human Technology Selection 决策。

Goals、Reviews、Execution、Validation、Delivery、Learning 等其他区域，只在其产品语义足够稳定后再引入。

## Mandatory distinction

Raw Human Evidence != Owner Analysis != Product Requirement != Product Design != Internal Architecture != Detailed Design != Technology Selection != Accepted Decision。

Conversation 可以产生 Evidence，但 Conversation 本身不是持久事实模型。

## 当前已接受基线

### 产品

- Target Product Requirements：`docs/product/hyagent-product-requirements-v3.md`
- Target Product Design：`docs/product/hyagent-product-design-v4.md`
- Product Gate Decision：`decisions/product/HYDEC-20260928-001-human-product-gate-pass-v3-v4.md`
- Solution Formation Amendment：`docs/product/solution-formation-discipline-v1.md`
- Product Evolution Amendment：`docs/product/product-evolution-by-user-evidence-v1.md`
- Responsibility Boundary Amendment：`docs/product/product-baseline-amendment-responsibility-boundary-discipline-v1.md`

产品演进稳定原则：

> **先基于需求、架构、外部生态和用户约束形成当前最优可验证基线，再通过 PoC、最小可用垂直切片和真实用户行为/反馈持续演进。当前候选不是永久冻结，用户 Evidence 可以触发重新设计或重新选型；重大变化仍需受控分析。**

责任边界稳定原则：

> **关系事实不能自动升级成责任事实。调用、连接、部署位置、支持、兼容、集成等只描述联系；Ownership、Lifecycle、Resource、Packaging、Authority 必须有独立 Evidence。依据不足时保持 UNKNOWN，不允许模型补齐。**

### 架构

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Architecture Gate Decision：`decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`

### 详细设计

- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Responsibility Boundary Invariants：`docs/design/responsibility-boundary-invariants-v1.md`
- Detailed Design Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-007-human-detailed-design-gate-pass-v1.md`

### 技术

- Technology Selection V2：PASS / ACCEPTED
- Technology Decision：`decisions/technology/HYDEC-20260928-001-human-technology-selection-gate-pass-v2.md`
- 当前入口：`docs/technology/README.md`
- 技术基线：`docs/technology/technology-selection-v2.md`
- 技术验证：`docs/technology/technology-validation-plan-v2.md`

## 当前实施主线

Implementation WBS 已解锁：

- WBS：`docs/implementation/implementation-wbs-v1.md`
- GitHub 主线：#86
- 当前唯一执行入口：#87 `Semantic Fact Repository`
- #88～#92 按依赖 BLOCKED
- #93 `Responsibility Boundary Gate` 在 #87 提供结构化边界事实后执行

当前主线：

`Accepted Product → Accepted Architecture → Accepted Detailed Design → Accepted Technology V2 → Phase 0A → MVS-01 → 真实用户试用 → Evidence 驱动复评`

#87 除事实持久化外，必须支持 Responsibility Boundary Fact，并验证 `localhost != ownership`、`relation != responsibility` 等系统不变量。

Human-facing 文档与界面优先使用中文主称；机器枚举、Schema、代码标识和第三方正式技术名称保持英文稳定。
