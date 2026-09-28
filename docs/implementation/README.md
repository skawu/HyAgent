# HyAgent Implementation

> 当前阶段：**Implementation WBS V2 / Delta Replan Complete / #87 LOCAL VALIDATION ACTIVE**

## 当前基线

- Product：Requirements V4 / Product Design V5 — PASS
- Architecture V3：PASS
- Detailed Design V2：PASS
- Technology Selection V3：PASS / CURRENT ACCEPTED
- Validation Policy：`HRE-20260928-027` — **LOCAL BUILD/TEST DEFAULT; WORKFLOW OPT-IN ONLY**
- WBS：`implementation-wbs-v2.md`
- Delta：`implementation-wbs-v2-delta-impact-analysis.md`
- Technology Proof：`../technology/technology-validation-plan-v3.md` — TP-01..TP-26

`implementation-wbs-v1.md` 保留 historical provenance，不再作为 current execution plan。

## Current Mainline

- #86 — WBS V2 总治理：ACTIVE
- #95 — historical Actions Runner blocker：**RETIRED / CLOSED / NOT PLANNED**
- #87 / PR #94 — Semantic Fact Repository：REUSE + EXTEND + REVALIDATE；**LOCAL RUN PENDING**
- #100 — Goal Guard / Admission / Drift / Blocking：BLOCKED BY #87
- #101 — Requirement Realization：BLOCKED BY #87 / #100
- #93 — Responsibility / Resource Attribution：REUSE + EXTEND；BLOCKED BY #87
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

- #87 下一步是目标 HEAD 上的真实本地 Go 1.27.x 全量测试；
- 在本地 Evidence 完整前禁止 merge #94；
- 禁止把静态 Review 冒充真实 Execution Evidence；
- 禁止继续无界扩展 #87 schema；
- workflow 状态不参与当前 Engineering Acceptance。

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
