# HyAgent Detailed Design V2 — 增量影响分析

> 状态：DETAILED DESIGN DELTA ANALYSIS COMPLETE  
> 上游：Accepted Requirements V4 / Product Design V5 / Internal Architecture V3  
> 基线：Historical Accepted Detailed Design V1  
> 原则：保留 V1 已验证对象和契约，仅对 Architecture V3 新增责任做可实现语义收敛。

## 1. 结论摘要

Architecture V3 没有推翻 Detailed Design V1 的主干。V1 中 Workspace / Product / Goal / Outcome / Work / Action / Execution / Evidence / Review / Acceptance / Capability / Authority / Shared Truth 等对象继续成立。

V2 需要新增或强化 11 组契约：

1. Goal Contract；
2. Requirement Realization Contract；
3. Relationship / Responsibility Fact；
4. Admission Decision；
5. Blocking Boundary / Allowed Work Set；
6. Goal Drift Assessment / Drift Guard；
7. Deferred Work Candidate；
8. Engineering Solution Candidate / Evaluation / Acceptance；
9. Desktop Host Runtime / Managed Resource / Resource Attribution；
10. Provider Runtime Binding / Lifecycle Responsibility；
11. Feedback Impact Reconciliation。

不需要新增一套平行 Goal lifecycle，不需要新增第二套 Execution Contract，也不需要在 Detailed Design 阶段选择数据库、IPC、UI 框架、模型 SDK、进程管理器或工作流引擎。

## 2. V3 → V1 影响矩阵

| Architecture V3 Delta | V1 基础 | V2 处理 |
|---|---|---|
| Goal Contract | Goal 已有 intent/from/target/outcome/invariant/acceptance | EXTEND：增加 in/out scope、required evidence、stop/blocking/escalation 与 contract revision |
| Requirement Realization | Current Requirement / Outcome / Evidence 已有 | EXTEND：形成 Requirement → enforcement/review → evidence → acceptance 的显式闭环 |
| Relationship/Responsibility Fact | Responsibility Assignment / Authority 已有 | EXTEND：关系事实与责任事实分离，unknown responsibility 不可推断 |
| Admission | Work Package / Authorized Action 已有 | EXTEND：执行前判断 goal/evidence contribution、scope impact、blocker/authority |
| Blocking Boundary | Goal BLOCKED / dependency 已有 | EXTEND：阻塞不等于全停；计算 Allowed Work Set |
| Drift Guard | Requirement Alignment 已有 | EXTEND：拆成 scope/evidence/outcome/blocker 四维 assessment，并定义 freeze/replan/resume |
| Deferred Work | 无稳定对象 | NEW CONTRACT：保存有价值但不属于当前 Goal 的候选，不进入当前执行 |
| Engineering Solution | Capability composition 已有 | EXTEND：在 Technology Selection 前形成 solution candidate/evaluation/accepted solution |
| Desktop Host Resource | Execution Node / Tool Descriptor 已有 | EXTEND：Host runtime、managed resource、health、ownership、budget attribution |
| Provider lifecycle/resource | Model Provider 抽象已有 | EXTEND：接口绑定不等于进程/资源/生命周期归属 |
| Feedback Impact | Human correction / Experience 已有 | EXTEND：Feedback Evidence 先做 product/engineering impact reconciliation |

## 3. 必须保持的 V1 不变量

- Goal != Task list；
- Proposal != Authorization；
- Capability != Authority；
- Result != Engineering Acceptance != Human Product Acceptance；
- Projection != Canonical Fact；
- Raw Evidence 不被分析静默改写；
- Team sync 不采用 last-write-wins；
- local sensitive payload 可以留本地；
- Team Server 不默认成为 Coding Agent farm；
- Experience 影响“怎么做”，不能擅自改变“做什么”。

## 4. V2 新对象是否需要成为顶层产品对象

不需要。新增对象主要是运行/治理/设计事实：Goal Contract、Admission Decision、Blocking Boundary、Drift Assessment、Deferred Work Candidate、Engineering Solution、Managed Resource、Provider Runtime Binding、Impact Reconciliation。

Human 默认仍围绕 Product / Goal / Decision / Delivery 工作。新增对象通过 Product Workspace、Progress、Attention、Explainability 等 projection 按需呈现。

## 5. Technology Selection 边界

V2 只规定技术必须支持的语义，不提前决定数据库、IPC、进程管理器、工作流引擎、Provider SDK、同步算法或 mutation isolation 的具体机制。

## 6. 推进判断

当前没有发现必须返回 Product 或 Architecture 的语义冲突，也没有 Human A/B 决策点。

因此 Detailed Design V2 可以继续形成完整契约、traceability、reference cases 和 Owner Gate；Technology Selection 在 V2 Gate 通过前保持 HOLD。
