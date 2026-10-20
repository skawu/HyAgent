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
- P0A-08 性能预算裁决：`decisions/technology/HYDEC-20261019-001-p0a-08-perf-budget-hold-perf-fail.md`（Human `HRE-20261019-001`）：维持 `<=512 MB` / `<1 %` 硬指标，实测 583.6 MB / 2.19 % 判 `PERF FAIL`，转 REWORK / 重新技术选型；**未授权**技术栈替换或预算分档。
- **当前 V1 产品形态：独立 AI 工程工作台 + 外部 IDE 手工看/改代码**（Human `HRE-20261010-001` / `HYDEC-20261010-001`）。内嵌编辑器/IDE/Fork/插件不是 V1 任务；**Human 已选 Vue 3 + TypeScript/Vite/Router/Pinia/Element Plus + Wails v2 stable + 独立 Go hyagentd/gRPC**（`HRE-20261010-002` / `HYDEC-20261010-002`），功能正确可用优先、性能开发阶段持续治理，需真实本地 PoC/TP-02/24。若最终依赖 Qt，仍受已接受 **Commercial Qt FORBIDDEN / LGPLv3-compatible** 约束（`HRE-20261009-001` / `HYDEC-20261009-001`），不得引入 GPL-only Qt Grpc；所有实际上架 OSS 依赖需分发合规验证。

## Validation execution policy

Human Evidence：`requirements/evidence/HRE-20260928-027-local-build-test-default-workflow-opt-in.md`。

- 默认 Machine Validation = **本地构建 + 本地测试**；
- GitHub Actions / GitLab CI / hosted runner / self-hosted runner / workflow 不是默认依赖；
- workflow 缺失或不可用不得在存在等价本地 Evidence 路径时制造 hard blocker；
- 只有 Human 明确要求 workflow 时，才先与 Human 沟通并设计 pipeline jobs、环境、Evidence 与 Gate；
- Local PASS 只是 Machine Evidence，不替代 Owner Review、Requirement Realization、Engineering Acceptance 或 Human Authority。

命令结果的判定规则（command resolution → process invocation → exit-code validation → stdout/stderr capture → semantic assertion；`TOOL_NOT_FOUND` / `COMMAND_FAILED` / `ASSERTION_FAILED` / `PASS`）**不在本文件重复定义**；canonical 定义见 `AGENTS.md` § Validation execution policy / Validation command result truthfulness（Issue #105）。

## 当前实施主线（as-of 2026-10-09）

**当前权威链**：root `AGENTS.md` → `.agents/` Accepted Human/Product/Architecture/Design/Technology facts → `docs/implementation/implementation-wbs-v2.md` → GitHub #86（总主线）及当前 Issue/PR。旧的 HOLD/Runner 快照不是当前授权。

- **Human Stage Gate A：PRODUCT RUNTIME IMPLEMENTATION AUTHORIZED**。Human 在 #86 明确选择进入产品实现阶段（comment #5906841894），不得用过期的治理阶段 HOLD 覆盖该决策。
- #87 Factstore V11：**ENGINEERING ACCEPTED / INTEGRATED**（PR #118）。
- #100 Goal Guard：**ENGINEERING ACCEPTED / INTEGRATED**（PR #120 + #122，最终 Owner #6049178502）。
- #101 Requirement Realization：**ENGINEERING ACCEPTED / INTEGRATED**（PR #123，最终 Owner #6050379786）。
- #93 Responsibility / Resource Attribution：**ENGINEERING ACCEPTED / INTEGRATED**（PR #124，最终 Owner #6051409657）。
- **#88 Native Agent Loop：P0A-05 WBS V2 最小范围 ENGINEERING ACCEPTED / INTEGRATED / CLOSED**（PR #125 merge `6e09f9c3775fd8b679560709199ab2f314e82db7`；TP-11/TP-12 的 admission、durability、fail-closed 非重放等已接受）。**正向 Work No-op 和不确定副作用解围栏尚不可用**，不能伪称为已实现。
- **#89 Provider Router：P0A-06 ENGINEERING ACCEPTED / INTEGRATED / CLOSED**（PR #133 merge `9eae4a21`；TP-04/25）。**#90 MCP Interop：P0A-07 ENGINEERING ACCEPTED / INTEGRATED / CLOSED**（PR #135 merge `ed8a9829fbca045f59dca6bf18eacc54ba16b302`；Go SDK v1.8.0/stdio/Streamable HTTP/Goal Guard）。**#91 V1 Independent Workbench ↔ Runtime + Resource Governor：P0A-08 PERF FAIL / REWORK REQUIRED — NOT ENGINEERING ACCEPTED**（Human `HRE-20261019-001` / `HYDEC-20261019-001`：性能预算维持 `<=512 MB` / `<1 %` 硬指标，实测 583.6 MB / 2.19 % 单核未达，不进入验收；`#137 4bea7d1` 与 `#142 c62d518` 的 build/vet/test/race/LF-gofmt 已复核 PASS，但 PR 不得以已验收名义合并；性能剖析或技术栈替换需另行 Human Authority。前序 `HRE-20261010-001` / `HYDEC-20261010-001` 的 V1 独立工作台 + 外部 IDE 边界继续有效）。**#102** Phase 0C。**#130 DEFERRED / NON-GATING**。
- **#126 ADS-owned AI scratch governance**：HRE-20261008-001/002/003 随 PR #127 正式归档，D0 设计随 PR #128 归档；**D1 实施与确定性验证已于 2026-10-20 完成**（`internal/adsscratch`、执行合同 v2 的 scratch 绑定/报告、validator 语义规则、`hyagentctl` 的 `draft --scratch`/`run --scratch`/`scratch` 接入、含 `run` 主执行路径的集成测试；未做 Engineering Acceptance），**D2 历史资产安全清理已于 2026-10-20 经 Human `HRE-20261020-001` 批准执行**：物理根仅 `HyAgent`/`huayan`、仓库无未跟踪 scratch、%TEMP% 残留均删除，工作空间内 ADS-scratch 资产零残留，`ADSScratchStatus=CLEAN`（scratch 维度；10-08 报告中的 58 根脚本 / `.tmp-g4` 当前不可定位，记 `HISTORICAL_UNVERIFIED`）。#126 整体仍待 Owner Review / Human Authority 收口；不能以 #126 替代产品主线 #91。
- **前端 / 桌面 Workbench（Wails + Vue）**：按 `HYDEC-20261010-002` 已于 2026-10-20 在 `runtime/workbench/`（独立 Go 模块：Wails host + Vue frontend）落地首个受界垂直切片——连 `hyagentd` 的 `Runtime` 投影契约，渲染 Goal/Work/Human-Attention 投影与资源预算、请求优雅停止、实时 watch。**已验证 `go build`/`npm run build`/`wails build` 全链路编译链接通过**。为**只读投影 + 控制控制台 + 唯一受管变更面 `RequestWork`**——`RequestWork` 是 Goal-Guard 把关的「受管 Work 执行」请求（runtime 的 Guard 决定准入、工作台/扩展永不签发 authority、被拒请求关闭拒绝且绝不派发），但契约仍**不暴露 plan 执行 / accept 写**；WebView2 runtime 未在构建机安装（窗口未启动），#91 性能门 PERF_HOLD/REWORK、#92 分发许可门 NOT_RUN 仍开，仅编译链接 + 契约端到端集成测试通过、未 Engineering Accept。新增 `runtime/hyagentd/pkg/runtimeclient` 公开客户端 SDK（其 `Status`/`Resources`/`Watch`/`GraceStop`/`RequestWork` 已由集成测试起真实 runtime 经 gRPC 跑通；`TestRequestWorkAdmissionGate`/`TestRuntimeClientRequestWork` 证明治理门真实生效）。详见 `docs/implementation/workbench-v1.md`。
- **角色和执行真实性**：远程 Owner 与本地 Executor 都遵循 ADS；发布 Issue Packet != 实际 dispatch；`git status clean` != ADS 临时资产清理完成；机器 PASS != Owner Review / Acceptance。
- **验证政策**：local build/test 为默认；workflow 仅在 Human 明确授权时介入。环境 toolchain 为宿主前置条件，不被自动变成 HyAgent Product subsystem（#108）。

下列内容为截至 2026-09-28 的 **Historical Snapshot**，只保留原始事实来源与旧决策演进；不得由其重新推导当前 HOLD 状态。

---

### Historical snapshot（2026-09-28，已被 #86 Human Stage Gate A 及后续合并取代）

#### 旧“当前实施主线”

Implementation WBS V2 已生效；当前阶段为 **ADS 自校验 / 确定性治理硬化 / 迁移与 Conformance 收口**：

- WBS：`docs/implementation/implementation-wbs-v2.md`
- Delta：`docs/implementation/implementation-wbs-v2-delta-impact-analysis.md`
- GitHub 主线：#86
- #87 / PR #118 `Semantic Fact Repository V3 Base`：**ENGINEERING ACCEPTED / INTEGRATED**（factstore 技术阻塞已清除；集成 PR #118 已合并到当前治理分支，merge `8e630c5`；历史载体 PR #94 → PR #110 均已 superseded 关闭）
- #95 historical workflow runner blocker：**RETIRED / CLOSED / NOT PLANNED**
- #100 Goal Guard、#93 Responsibility / Resource Attribution、#101 Requirement Realization：**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #88～#91：按 WBS V2 技术依赖继续 BLOCKED
- #92 Qt OSS LGPLv3 commercial-distribution compliance Evidence 与 #91 并行（Qt Commercial forbidden；GPL-only Qt modules prohibited）。

语义区分（Issue #107，必须保持）：

`technical blocker cleared != work admitted != execution authorized`

#87 通过不自动准入或授权 #100 / #93 / #101；解除 HOLD 需要**独立的阶段授权**（Human 明确决定，或另行成立的 product-implementation phase authority）。

当前主线：

`Accepted Product V5 → Architecture V3 → Detailed Design V2 → Technology V3 → ADS 自校验 / 治理硬化 / Conformance →（独立阶段授权后）WBS V2 Phase 0A 产品实现 → MVS-01 → 真实用户试用 → Evidence 驱动复评`

#87 除事实持久化外，必须支持 Responsibility Boundary Fact，并验证 `localhost != ownership`、`relation != responsibility` 等系统不变量。

Human-facing 文档与界面优先使用中文主称；机器枚举、Schema、代码标识和第三方正式技术名称保持英文稳定。

