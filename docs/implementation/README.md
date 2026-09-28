# HyAgent Implementation

> 当前阶段：**Implementation WBS V1 / Phase 0A ACTIVE**

## 当前基线

- Product：PASS
- Architecture V2：PASS
- Detailed Design V1：PASS
- Technology Selection V2：PASS / ACCEPTED
- WBS：`implementation-wbs-v1.md`
- Technology Proof：`../technology/technology-validation-plan-v2.md`

## GitHub 主线

- #86 — Implementation WBS V1 总治理
- #87 — **当前 ACTIVE**：P0A-02 Semantic Fact Repository
- #88 — BLOCKED：P0A-05 Native Agent Loop
- #89 — BLOCKED：P0A-03 Model Provider Capability Router
- #90 — BLOCKED：P0A-04 MCP 基础互操作
- #91 — BLOCKED：P0A-01 Desktop ↔ Runtime
- #92 — BLOCKED：P0A-06 Qt License / LTS / Supply Chain

Phase 0A 依赖：

`#87 → #88 → #89 → #90 → #91 → #92`

只有 #87 当前允许执行。前置任务 PASS 后由 Owner Review 解锁下一任务，不需要 Human 作为流程推进器。

## 完成规则

- 代码提交 != 完成；
- Result != Engineering Acceptance；
- 每个技术验证必须有可复现命令、测试结果、原始 Evidence 和 Owner Review；
- hard blocker FAIL 必须返回 Technology REWORK；
- 不允许修改 Product / Architecture 语义掩盖技术失败。

## 产品化节奏

Phase 0 不以“20 个 PoC 全部做完”为用户价值终点。

在单机主链足够稳定后，应尽快形成 MVS-01：

`Workspace → Product → Goal → Owner/Executor → 模型/工具/IDE → Build/Test → Evidence → Engineering Acceptance → Human Product Acceptance`

然后交给真实用户完成真实 Goal，用用户行为和反馈 Evidence 决定继续优化、调整或重新选型。
