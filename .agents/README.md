# `.agents` — HyAgent Workspace Facts

`.agents/` 是当前 HyAgent Workspace 的 canonical machine-manageable fact and governance root。

本仓库正在自举验证 HyAgent 的 Workspace 模型。Bootstrap 应保持足够小：先通过真实工作验证语义，再扩展 Schema。

## 当前 canonical areas

- `requirements/evidence/` — Human 原始 Requirement Evidence 与来源；分析前记录。
- `requirements/analysis/` — 基于 Evidence 的 Owner Requirements Analysis；可以综合、归类、冲突分析，但不得改写原始 Human Evidence。
- `decisions/product/` — 已接受的 Human/Product Authority 决策。
- `decisions/architecture/` — 已接受的 Human/Architecture Authority 决策。
- `decisions/design/` — 已接受的 Human Detailed Design 决策。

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

产品演进稳定原则：

> **先基于需求、架构、外部生态和用户约束形成当前最优可验证基线，再通过 PoC、最小可用垂直切片和真实用户行为/反馈持续演进。当前候选不是永久冻结，用户 Evidence 可以触发重新设计或重新选型；重大变化仍需受控分析。**

### 架构

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Architecture Gate Decision：`decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`

### 详细设计

- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Detailed Design Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-007-human-detailed-design-gate-pass-v1.md`

## 当前技术主线

`HRE-20260928-008` 指出技术选型不能只在 HyAgent 自身世界闭环；`HRE-20260928-009/010` 进一步确立：HyAgent 自己以及未来面向用户的软件工程交付，都不能从需求直接跳到偏好实现，而必须先判断影响深度，在需要时做架构分析，再基于明确标准、外部生态和 Human/组织约束形成技术方案；`HRE-20260928-011` 要求 Human-facing 术语中文优先；`HRE-20260928-012` 进一步明确：技术方案应作为阶段性可验证基线进入真实用户使用，再根据行为和反馈 Evidence 持续演进，而不是在设计阶段永久锁死。

Technology V1 因此进入 REWORK，外部生态基准完成后形成 Technology Selection V2。

当前状态：

- Technology Selection V2：**候选通过 / 等待 Human 技术选型评审**
- Implementation WBS：**HOLD**
- 当前入口：`docs/technology/README.md`
- 技术候选：`docs/technology/technology-selection-v2.md`
- 技术选型评审：`docs/technology/technology-gate-v2.md`
- 技术验证：`docs/technology/technology-validation-plan-v2.md`
- 选型方法：`docs/technology/technology-selection-criteria-v2.md`

当前主线：

`已接受 Detailed Design V1 → Technology Selection V2 → Human 技术选型评审 → Implementation WBS / Phase 0 技术验证 → 最小可用垂直切片 → 真实用户试用 → 基于 Evidence 的路线复评`

稳定技术原则：

> **复用机制，自有语义。** 主流标准、官方 Provider SDK、IDE Protocol、MCP/A2A、artifact/signing 与成熟基础设施优先复用；只有在它们无法保持已接受的 HyAgent Product/Authority 语义时才考虑自研。

> **当前技术基线是可验证、可演进的工程判断，不是永久锁死。** 例如 Qt 产品工作台 + 外部 IDE Bridge 是当前首选候选；若真实用户使用证明切换成本不可接受，应正式重开 Desktop/IDE 路线比较，而不是为了维护早期结论而忽略用户证据。

Human-facing 文档与界面优先使用中文主称；机器枚举、Schema、代码标识和第三方正式技术名称保持英文稳定。