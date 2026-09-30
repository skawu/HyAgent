# HyAgent Detailed Design

> 当前状态：**Detailed Design V2 — Human PASS / CURRENT ACCEPTED BASELINE**
> Current Product Baseline：Requirements V4 + Product Design V5 / PASS  
> Current Architecture Baseline：Internal Architecture V3 / PASS  
> Previous Detailed Design：V1 / HISTORICAL ACCEPTED BASELINE  
> Technology Selection：**V3 PASS / CURRENT ACCEPTED**（`HYDEC-20260928-006`）
> Implementation WBS：delta replan ACTIVE；HyAgent 产品实现 **HOLD**

## 当前目标

Detailed Design V1 已在 Architecture V2 基线上通过 Human Gate，其稳定语义继续复用，不做无理由重写。

Architecture V3 由 Human 接受后（`HYDEC-20260928-004`），Detailed Design V2 已完成对以下新增架构责任的增量协调，并通过 Human Detailed Design Gate（`HYDEC-20260928-005` / `HRE-20260928-024`）：

- Goal Contract；
- Requirement Realization Contract；
- Relationship / Responsibility Facts；
- Goal/Scope/Evidence-aware Admission；
- Blocking Boundary / Allowed Work Set；
- Goal Drift Assessment / Drift Guard；
- Deferred Work Candidate；
- Engineering Solution Formation；
- Desktop Host Runtime & Resource Supervision；
- Provider lifecycle/resource ownership boundary；
- User Feedback Evidence → Impact Reconciliation。

## V1 Historical Accepted Design

- `hyagent-detailed-design-v1.md`
- `semantic-fact-product-model-v1.md`
- `goal-delivery-ads-runtime-v1.md`
- `capability-model-execution-v1.md`
- `collaboration-authority-v1.md`
- `evidence-acceptance-learning-v1.md`
- `responsibility-boundary-invariants-v1.md`
- `detailed-design-reference-cases-v1.md`
- `detailed-design-traceability-v1.json`
- `detailed-design-gate-v1.md`

## V2 Current Accepted Baseline

V2 采用 **delta reconciliation**，而不是复制 V1 后机械扩写。已接受基线（Human Detailed Design Gate PASS：`HYDEC-20260928-005`）为：

1. `detailed-design-v2-delta-impact-analysis.md`；
2. `hyagent-detailed-design-v2.md`；
3. 必要的 delta contract / invariant 文档；
4. `detailed-design-traceability-v2.json`；
5. `detailed-design-reference-cases-v2.md`；
6. `detailed-design-gate-v2.md`。

Owner Detailed Design Gate 与 Human Detailed Design Gate 均已通过；V1 保留历史已接受来源地位，不再作为当前基线。
