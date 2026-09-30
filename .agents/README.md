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

- Target Product Requirements：`docs/product/hyagent-product-requirements-v4.md`
- Target Product Design：`docs/product/hyagent-product-design-v5.md`
- Human Product Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-022-human-product-gate-pass-v4-v5.md`
- Solution Formation Amendment：`docs/product/solution-formation-discipline-v1.md`
- Product Evolution Amendment：`docs/product/product-evolution-by-user-evidence-v1.md`
- Responsibility Boundary Amendment：`docs/product/product-baseline-amendment-responsibility-boundary-discipline-v1.md`

产品演进稳定原则：

> **先基于需求、架构、外部生态和用户约束形成当前最优可验证基线，再通过 PoC、最小可用垂直切片和真实用户行为/反馈持续演进。当前候选不是永久冻结，用户 Evidence 可以触发重新设计或重新选型；重大变化仍需受控分析。**

责任边界稳定原则：

> **关系事实不能自动升级成责任事实。调用、连接、部署位置、支持、兼容、集成等只描述联系；Ownership、Lifecycle、Resource、Packaging、Authority 必须有独立 Evidence。依据不足时保持 UNKNOWN，不允许模型补齐。**

### 架构

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v3.md`
- Human Architecture Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-023-human-architecture-gate-pass-v3.md`

### 详细设计

- Detailed Design：`docs/design/hyagent-detailed-design-v2.md`
- Responsibility Boundary Invariants：`docs/design/responsibility-boundary-invariants-v1.md`
- Human Detailed Design Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-024-human-detailed-design-gate-pass-v2.md`

### 技术

- Technology Selection V3：PASS / CURRENT ACCEPTED
- Human Evidence：`requirements/evidence/HRE-20260928-025-human-technology-selection-gate-pass-v3.md`
- 当前入口：`docs/technology/README.md`
- 技术基线：`docs/technology/technology-selection-v3.md`
- 技术验证：`docs/technology/technology-validation-plan-v3.md`
- Qt Desktop 许可路线：**Commercial Qt / ACCEPTED**
- Qt Human Evidence：`requirements/evidence/HRE-20260928-026-human-qt-commercial-policy-decision.md`

## Validation execution policy

Human Evidence：`requirements/evidence/HRE-20260928-027-local-build-test-default-workflow-opt-in.md`。

- 默认 Machine Validation = **本地构建 + 本地测试**；
- GitHub Actions / GitLab CI / hosted runner / self-hosted runner / workflow 不是默认依赖；
- workflow 缺失或不可用不得在存在等价本地 Evidence 路径时制造 hard blocker；
- 只有 Human 明确要求 workflow 时，才先与 Human 沟通并设计 pipeline jobs、环境、Evidence 与 Gate；
- Local PASS 只是 Machine Evidence，不替代 Owner Review、Requirement Realization、Engineering Acceptance 或 Human Authority。

命令结果的判定规则（command resolution → process invocation → exit-code validation → stdout/stderr capture → semantic assertion；`TOOL_NOT_FOUND` / `COMMAND_FAILED` / `ASSERTION_FAILED` / `PASS`）**不在本文件重复定义**；canonical 定义见 `AGENTS.md` § Validation execution policy / Validation command result truthfulness（Issue #105）。

## 当前实施主线

Implementation WBS V2 已生效；当前阶段为 **ADS 自校验 / 确定性治理硬化 / 迁移与 Conformance 收口**：

- WBS：`docs/implementation/implementation-wbs-v2.md`
- Delta：`docs/implementation/implementation-wbs-v2-delta-impact-analysis.md`
- GitHub 主线：#86
- #87 / PR #118 `Semantic Fact Repository V3 Base`：**ENGINEERING ACCEPTED / INTEGRATED**（factstore 技术阻塞已清除；集成 PR #118 已合并到当前治理分支，merge `8e630c5`；历史载体 PR #94 → PR #110 均已 superseded 关闭）
- #95 historical workflow runner blocker：**RETIRED / CLOSED / NOT PLANNED**
- #100 Goal Guard、#93 Responsibility / Resource Attribution、#101 Requirement Realization：**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #88～#91：按 WBS V2 技术依赖继续 BLOCKED
- #92 Qt Commercial release-readiness Evidence 可并行推进

语义区分（Issue #107，必须保持）：

`technical blocker cleared != work admitted != execution authorized`

#87 通过不自动准入或授权 #100 / #93 / #101；解除 HOLD 需要**独立的阶段授权**（Human 明确决定，或另行成立的 product-implementation phase authority）。

当前主线：

`Accepted Product V5 → Architecture V3 → Detailed Design V2 → Technology V3 → ADS 自校验 / 治理硬化 / Conformance →（独立阶段授权后）WBS V2 Phase 0A 产品实现 → MVS-01 → 真实用户试用 → Evidence 驱动复评`

#87 除事实持久化外，必须支持 Responsibility Boundary Fact，并验证 `localhost != ownership`、`relation != responsibility` 等系统不变量。

Human-facing 文档与界面优先使用中文主称；机器枚举、Schema、代码标识和第三方正式技术名称保持英文稳定。
