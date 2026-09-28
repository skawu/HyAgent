# HyAgent Detailed Design

> 当前主线：**Detailed Design V2 增量协调 / ACTIVE**  
> Current Product Baseline：Requirements V4 + Product Design V5 / PASS  
> Current Architecture Baseline：Internal Architecture V3 / PASS  
> Previous Detailed Design：V1 / HISTORICAL ACCEPTED BASELINE  
> Technology Selection：**HOLD**，直到 Detailed Design V2 通过 Gate  
> Implementation WBS：HOLD

## 当前目标

Detailed Design V1 已在 Architecture V2 基线上通过 Human Gate，其稳定语义继续复用，不做无理由重写。

Architecture V3 已由 Human 接受，因此当前必须增量细化以下新增架构责任：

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

## V2 Active Work

V2 必须优先做 **delta reconciliation**，而不是复制 V1 后机械扩写。当前应形成：

1. `detailed-design-v2-delta-impact-analysis.md`；
2. `hyagent-detailed-design-v2.md`；
3. 必要的 delta contract / invariant 文档；
4. `detailed-design-traceability-v2.json`；
5. `detailed-design-reference-cases-v2.md`；
6. `detailed-design-gate-v2.md`。

只有 V2 Owner Gate 收敛后才提交 Human Detailed Design Gate。
