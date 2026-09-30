# HyAgent Implementation

> 当前阶段：**ADS 自校验 / 确定性治理硬化 / 迁移与 Conformance 收口；HyAgent 产品实现 HOLD**

## 当前基线

- Product：Requirements V4 / Product Design V5 — PASS
- Architecture V3：PASS
- Detailed Design V2：PASS
- Technology Selection V3：PASS / CURRENT ACCEPTED
- Validation Policy：`HRE-20260928-027` — **LOCAL BUILD/TEST DEFAULT; WORKFLOW OPT-IN ONLY**
- WBS：`implementation-wbs-v2.md`
- Delta：`implementation-wbs-v2-delta-impact-analysis.md`
- Technology Proof：`../technology/technology-validation-plan-v3.md` — TP-01..TP-26
- Execution / Result-Evidence contract：`execution-contract-v1.md`、`result-evidence-contract-v1.md`（机器可读 `execution-artifacts-schema-v1.json`；fail-closed validator `tools/requirements/validate_execution_artifacts.py`）— Issue #8

`implementation-wbs-v1.md` 保留 historical provenance，不再作为 current execution plan。

## Current Mainline

- #86 — WBS V2 总治理：ACTIVE
- #95 — historical Actions Runner blocker：**RETIRED / CLOSED / NOT PLANNED**
- #87 / PR #118 — Semantic Fact Repository：REUSE + EXTEND + REVALIDATE；**ENGINEERING ACCEPTED / INTEGRATED**（技术阻塞已清除；集成载体 PR #94 → PR #110 → PR #118；前两者均已 superseded 关闭，PR #118 已合并到当前治理分支，merge `8e630c5`）
- #100 — Goal Guard / Admission / Drift / Blocking：**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #101 — Requirement Realization：**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #93 — Responsibility / Resource Attribution：REUSE + EXTEND；**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #88 — Native Agent Loop：REUSE + EXTEND；BLOCKED
- #89 — Provider Router + Runtime Binding：REUSE + EXTEND；BLOCKED
- #90 — MCP 2026-07-28 interop：REUSE + EXTEND；BLOCKED
- #91 — Desktop ↔ Runtime + Resource Governor：REUSE + EXTEND；BLOCKED
- #92 — Qt Commercial / LTS / Supply Chain：Human 已选 Commercial Qt；release-readiness Evidence 可并行
- #96 — Continuous Execution Dogfood：ACTIVE，产品化到 Goal Guard / Allowed Work Set / validation transport boundary

## Current Validation Boundary

默认 Machine Validation 必须以**本地构建 + 本地测试**完成。GitHub Actions / GitLab CI / runner / workflow 不是默认依赖，也不得因其不可用冻结主线。

只有 Human 明确提出使用 workflow 流水线时，才先沟通并设计 pipeline jobs、环境、Evidence 与 Gate，再把 workflow 绑定为授权验证路径。

当前因此：

- #87 的真实本地 Go 1.27.x 验证已完成并取得 Engineering Acceptance，且已集成（`ENGINEERING ACCEPTED / INTEGRATED`，PR #118 / merge `8e630c5`）；
- 集成 PR #118 已合并到当前治理分支；集成完成与 #100 / #93 / #101 的 HOLD 相互独立，不构成对它们的准入或执行授权；
- 禁止把静态 Review 冒充真实 Execution Evidence；
- 禁止继续无界扩展 #87 schema；
- workflow 状态不参与当前 Engineering Acceptance。

阶段语义区分（Issue #107，必须保持）：

`technical blocker cleared != work admitted != execution authorized`

#87 通过不自动准入或授权 #100 / #93 / #101；解除 HOLD 需要独立的阶段授权。

## 完成规则

- 代码提交 != 完成；
- Result != Engineering Acceptance；
- Local machine PASS != Engineering Acceptance；
- 每个技术验证必须有可复现命令、测试结果、原始 Evidence 和 Owner Review；
- hard blocker FAIL 必须返回 Technology REWORK；
- 不允许修改 Product / Architecture 语义掩盖技术失败；
- blocker 必须收缩 Allowed Work Set，而不是默认全停或被绕过；
- Evidence Requirement 与 Execution Transport Binding 必须分离。

## 产品化节奏

单机主链稳定后尽快形成 MVS-01：

`Workspace → Product → Goal Contract → Allowed Work → Owner/Executor → 模型/工具/IDE → Build/Test → Evidence → Engineering Acceptance → Human Product Acceptance`

MVS 必须让 Human 看见当前 Goal、blocker、Allowed Work、drift/replan 和真正需要 Human Authority 的事项，而不是让 Human 充当负责人/执行者之间的继续按钮。
