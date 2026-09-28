# HyAgent Implementation

> 当前阶段：**Implementation WBS V2 / Delta Replan Complete / Main Execution Blocked by #95**

## 当前基线

- Product：Requirements V4 / Product Design V5 — PASS
- Architecture V3：PASS
- Detailed Design V2：PASS
- Technology Selection V3：PASS / CURRENT ACCEPTED
- WBS：`implementation-wbs-v2.md`
- Delta：`implementation-wbs-v2-delta-impact-analysis.md`
- Technology Proof：`../technology/technology-validation-plan-v3.md` — TP-01..TP-26

`implementation-wbs-v1.md` 保留 historical provenance，不再作为 current execution plan。

## Current Mainline

- #86 — WBS V2 总治理：ACTIVE
- #95 — Execution Harness / Runner：**HUMAN ACTION REQUIRED / MAINLINE BLOCKER**
- #87 / PR #94 — Semantic Fact Repository：REUSE + EXTEND + REVALIDATE；BLOCKED BY #95
- Goal Guard / Admission / Drift / Blocking — new P0 hard blocker item
- Requirement Realization — new P0 hard blocker item
- #93 — Responsibility / Resource Attribution：REUSE + EXTEND；BLOCKED BY #87
- #88 — Native Agent Loop：REUSE + EXTEND；BLOCKED
- #89 — Provider Router + Runtime Binding：REUSE + EXTEND；BLOCKED
- #90 — MCP 2026-07-28 interop：REUSE + EXTEND；BLOCKED
- #91 — Desktop ↔ Runtime + Resource Governor：REUSE + EXTEND；BLOCKED
- #92 — Qt License / LTS / Supply Chain：资料准备可并行，最终 Gate 依赖 Desktop PoC
- #96 — Continuous Execution Dogfood：ACTIVE，产品化到 Goal Guard / Allowed Work Set

## Current Blocker Boundary

#95 的 `steps=[] / runner_id=0` 是 execution infrastructure blocker，不是代码 test FAIL，也不是 PASS。

因此：

- 禁止 merge #94；
- 禁止把静态 Review 冒充真实 Execution Evidence；
- 禁止继续无界扩展 #87 schema；
- 允许 WBS/Issue replan、V3 delta review、Qt licensing research、dogfooding治理与 runner 恢复工作继续。

## 完成规则

- 代码提交 != 完成；
- Result != Engineering Acceptance；
- 每个技术验证必须有可复现命令、测试结果、原始 Evidence 和 Owner Review；
- hard blocker FAIL 必须返回 Technology REWORK；
- 不允许修改 Product / Architecture 语义掩盖技术失败；
- blocker 必须收缩 Allowed Work Set，而不是默认全停或被绕过。

## 产品化节奏

单机主链稳定后尽快形成 MVS-01：

`Workspace → Product → Goal Contract → Allowed Work → Owner/Executor → 模型/工具/IDE → Build/Test → Evidence → Engineering Acceptance → Human Product Acceptance`

MVS 必须让 Human 看见当前 Goal、blocker、Allowed Work、drift/replan 和真正需要 Human Authority 的事项，而不是让 Human 充当负责人/执行者之间的继续按钮。