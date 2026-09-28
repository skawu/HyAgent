# HyAgent Detailed Design

> 当前阶段：**DETAILED DESIGN V1 — PASS CANDIDATE / READY FOR HUMAN DETAILED DESIGN GATE**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> 上游产品：`docs/product/hyagent-product-requirements-v3.md` + `docs/product/hyagent-product-design-v4.md`  
> 上游架构：`docs/architecture/hyagent-internal-architecture-v2.md`  
> Traceability：`detailed-design-traceability-v1.json`（9/9）  
> Reference Cases：`detailed-design-reference-cases-v1.md`（10/10）  
> Gate：`detailed-design-gate-v1.md`  
> Technology Selection：HOLD  
> Implementation WBS：HOLD

本目录用于把已通过 Human Architecture Gate 的稳定责任域继续细化为：

- 稳定对象与身份；
- 事实类型与关系；
- 生命周期 / 状态机；
- 跨责任域契约；
- Authority / Trust / Scope 语义；
- Runtime 与同步需要满足的约束；
- 后续 Technology Selection 的评价条件。

本阶段**不选择**具体 UI 框架、数据库、IPC/RPC、消息系统、Agent SDK、模型供应商或同步算法。

## 当前设计文档

| 文档 | 作用 |
|---|---|
| `hyagent-detailed-design-v1.md` | Detailed Design 总基线与跨域对象关系 |
| `semantic-fact-product-model-v1.md` | Workspace / Product / Requirement Evidence / Current Truth / Product Capability 详细语义 |
| `goal-delivery-ads-runtime-v1.md` | Goal Stewardship、Outcome、Owner/Executor、Work、Review、REWORK、Progress 与 Delivery |
| `capability-model-execution-v1.md` | Development Capability、Model Qualification、Context、Tool / Execution Contract |
| `collaboration-authority-v1.md` | Team Shared Truth、Semantic Change、Authority、Conflict、Local/Shared 边界 |
| `evidence-acceptance-learning-v1.md` | Evidence、Validation、Engineering Acceptance、Human Product Acceptance、Experience 生命周期 |
| `detailed-design-traceability-v1.json` | Architecture V2 9 个责任域到 Detailed Design 的覆盖映射 |
| `detailed-design-reference-cases-v1.md` | 10 个跨域 Reference Case 走查 |
| `detailed-design-gate-v1.md` | Human Detailed Design Gate 输入；Owner 结论 PASS CANDIDATE |

## 设计顺序

`Accepted Architecture V2 → Object / Fact Semantics → State / Contract → Cross-domain Flow → Detailed Design Gate → Technology Selection`
