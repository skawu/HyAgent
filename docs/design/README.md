# HyAgent Detailed Design

> 当前阶段：**DETAILED DESIGN V1 — ACCEPTED / CURRENT BASELINE**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> Detailed Design Gate：PASS  
> 上游产品：`docs/product/hyagent-product-requirements-v3.md` + `docs/product/hyagent-product-design-v4.md`  
> 上游架构：`docs/architecture/hyagent-internal-architecture-v2.md`  
> Human Decision：`.agents/decisions/design/HYDEC-20260928-003-human-detailed-design-gate-pass-v1.md`  
> Technology Selection：**ACTIVE**  
> Implementation WBS：HOLD

本目录把已通过 Human Architecture Gate 的稳定责任域细化为：

- 稳定对象与身份；
- 事实类型与关系；
- 生命周期 / 状态机；
- 跨责任域契约；
- Authority / Trust / Scope 语义；
- Runtime 与同步需要满足的约束；
- Technology Selection 的评价条件。

## 当前正式设计文档

| 文档 | 作用 |
|---|---|
| `hyagent-detailed-design-v1.md` | Detailed Design 总基线与跨域对象关系 |
| `semantic-fact-product-model-v1.md` | Workspace / Product / Requirement Evidence / Current Truth / Product Capability 详细语义 |
| `goal-delivery-ads-runtime-v1.md` | Goal Stewardship、Outcome、Owner/Executor、Work、Review、REWORK、Progress 与 Delivery |
| `capability-model-execution-v1.md` | Development Capability、Model Qualification、Context、Tool / Execution Contract |
| `collaboration-authority-v1.md` | Team Shared Truth、Semantic Change、Authority、Conflict、Local/Shared 边界 |
| `evidence-acceptance-learning-v1.md` | Evidence、Validation、Engineering Acceptance、Human Product Acceptance、Experience 生命周期 |
| `detailed-design-traceability-v1.json` | Architecture V2 → Detailed Design 9/9 追踪 |
| `detailed-design-reference-cases-v1.md` | Detailed Design 10/10 Reference Case 走查 |
| `detailed-design-gate-v1.md` | Human Detailed Design Gate；当前 PASS |

## 当前主线

`Accepted Product → Accepted Architecture V2 → Accepted Detailed Design V1 → Technology Selection → Technology Gate → Implementation WBS`

Technology Selection 必须服务既有语义契约，不得通过选择某个框架、数据库、同步算法或 Agent SDK 重新定义产品/架构行为。
