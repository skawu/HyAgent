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

稳定原则：

> **先基于需求、架构、外部生态和用户约束形成当前最优可验证基线，再通过 PoC、最小可用垂直切片和真实用户行为/反馈持续演进。**

### 架构

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Architecture Gate Decision：`decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`

### 详细设计

- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Detailed Design Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-007-human-detailed-design-gate-pass-v1.md`

### 技术选型

- Technology Selection：`docs/technology/technology-selection-v2.md`
- Technology Gate：PASS / ACCEPTED
- Technology Decision：`decisions/technology/HYDEC-20260928-001-human-technology-selection-gate-pass-v2.md`
- Human Evidence：`requirements/evidence/HRE-20260928-013-human-technology-selection-gate-pass-v2.md`
- Validation Plan：`docs/technology/technology-validation-plan-v2.md`

稳定原则：

> **复用机制，自有语义。** 主流标准、官方 Provider SDK、IDE Protocol、MCP/A2A、artifact/signing 与成熟基础设施优先复用；只有在它们无法保持已接受的 HyAgent Product/Authority 语义时才考虑自研。

> **当前技术基线是可验证、可演进的工程判断，不是永久锁死。** Qt 产品工作台 + 外部 IDE Bridge 是当前首选候选；若真实用户使用证明切换成本不可接受，应正式重开 Desktop/IDE 路线比较。

## 当前 Implementation 主线

Technology Selection V2 已经 Human PASS，Implementation WBS 已解锁。

- WBS：`docs/implementation/implementation-wbs-v1.md`
- GitHub 主线：#86
- 当前唯一 ACTIVE 执行任务：#87 `P0A-02 Semantic Fact Repository`
- 后续依赖：#88 → #89 → #90 → #91 → #92

当前主线：

`Accepted Technology Selection V2 → Phase 0A → Phase 0B/0C → MVS-01 → 真实用户试用 → Evidence 驱动复评 → Team/Enterprise 验证`

Phase 0A 顺序：

`#87 Facts → #88 Native Agent Loop → #89 Model Router → #90 MCP → #91 Desktop/Runtime → #92 Qt License/LTS`

只有 #87 当前允许执行；后续任务由 Owner Review 在前置 PASS 后依次解锁，不需要 Human 作为“继续”按钮。

Human-facing 文档与界面优先使用中文主称；机器枚举、Schema、代码标识和第三方正式技术名称保持英文稳定。