# HyAgent 产品设计文档主次与事实状态映射

> 状态：ACTIVE  
> 当前阶段：PRODUCT DESIGN V2 HUMAN REVIEW CANDIDATE  
> 目的：保证 Desktop-first 决策后的产品事实只有一个集成主基线，避免主文档、Desktop 专项、宣传材料和历史产品设计长期并列成为“多套 HyAgent”。

## 1. 当前唯一集成产品设计主基线

当前主基线：

- `docs/product/hyagent-product-design-v2.md`

V2 负责完整回答：

- HyAgent 是什么产品、解决什么问题；
- Desktop-first 产品形态；
- 用户安装以后如何开始、每天如何工作；
- Project / Goal / Design / Engineering / Decision / Delivery 工作模型；
- Human / Owner / Executor 责任边界；
- Requirement Evidence / Design Baseline；
- Task / Execution / Validation / Evidence / Review / REWORK / Acceptance；
- Local Background Continuity；
- Domain / Skill / Experience；
- Local / Team / Enterprise；
- 产品对象、Lifecycle、异常、降级、安全、通知和产品切片；
- 后续内部技术架构的硬约束。

专项文档允许比 V2 更详细，但不得形成第二套产品定位、第二套用户工作方式或第二套核心对象语义。

## 2. Human 入口

| 文档 | 状态 | 用途 |
| --- | --- | --- |
| `hyagent-product-design-v2.md` | **CURRENT INTEGRATED BASELINE / HUMAN REVIEW CANDIDATE** | 系统性、详细产品设计主文档 |
| `desktop-usage-review-summary.md` | HUMAN SUMMARY / SUPPORTING | 快速理解 Desktop-first 使用方式 |
| `product-overview.md` | HISTORICAL SUMMARY | V1 阶段概览；不新增当前产品事实 |
| `README.md` | NAVIGATION | 当前产品设计入口与阶段状态 |

## 3. V1 的事实地位

`hyagent-product-design-v1.md` 已完成“平台产品模型”阶段使命。

当前状态：

- `SUPERSEDED_BY_PRODUCT_DESIGN_V2`

V1 中仍有效的产品愿景、ADS 治理语义、Owner、Requirement / Design、Delivery、Domain / Skill、Slice 等内容已经被 V2 吸收。

V1 不再作为 Desktop-first 之后的当前完整产品定义，因为它早于正式 Desktop 产品形态、Local Background Runtime、Workbench、Multi-window 和 Local/Team 用户态收敛。

## 4. Desktop 专项设计

| 文档 | 状态 | 职责 |
| --- | --- | --- |
| `product-form-factor-and-runtime-topology.md` | ACCEPTED PRODUCT DECISION / SUPPORTING | Desktop-first、Local Runtime、Optional Shared Service |
| `hyagent-desktop-product-design-v1.md` | SUPPORTING | Desktop 产品工作面详细设计 |
| `hyagent-desktop-workbench-v2.md` | SUPPORTING | Workbench / Dock / Split / Inspector / Engineering Panel |
| `product-usage-architecture.md` | SUPPORTING | 用户态产品架构 |
| `workspace-page-blueprint-v1.md` | SUPPORTING | 页面级蓝图 |
| `hyagent-desktop-motion-prototype-v1.md` | PROTOTYPE EVIDENCE | Desktop 动态交互证据 |
| `desktop-motion-review-v2.md` | REVIEW EVIDENCE | Desktop Motion Review |
| `desktop-usage-gate-v1.md` | GATE EVIDENCE | Desktop Usage Gate |
| `desktop-usage-review-summary.md` | HUMAN SUMMARY | Desktop-first 用户态审查摘要 |

Desktop 专项文档发现与 V2 冲突时，必须回到 V2 做 Impact Reconciliation，不能自行演进成第二套产品。

## 5. 需求、负责人、交付专项

以下继续作为 V2 的专项展开：

- `requirement-understanding-and-design-synthesis.md`
- `requirement-evidence-and-design-baseline.md`
- `requirement-and-design-workspace.md`
- `hyagent-owner-capability.md`
- `user-and-responsibility-model.md`
- `business-operating-model.md`
- `goal-delivery-lifecycle.md`
- `delivery-and-human-acceptance.md`
- `business-rules-and-acceptance.md`
- `business-capability-and-object-model.md`
- `domain-solution-model.md`
- `workspace-information-architecture.md`
- `project-onboarding-user-experience.md`
- `role-based-user-journeys.md`
- `user-scenarios-and-workflows.md`
- `product-slices-and-business-metrics.md`

## 6. ADS Heritage

以下文档只负责设计遗产、语义映射和复用边界，不得把历史实现反向升级成当前产品要求：

- `ads-heritage-and-hyagent-absorption.md`
- `ads-core-object-semantic-mapping.md`

稳定规则：

`产品目标 → 产品责任 → 后续架构能力 → 再判断 ADS 实现 REUSE / ADAPT / REWRITE / REFERENCE / RETIRE`

不允许：

`ADS 以前有 X → HyAgent 产品必须有 X`

## 7. Reference Case / Validation Evidence

以下用于证明设计，而不是定义产品：

- `reference-case-huayan-desktop-walkthrough-v1.md`
- `reference-case-hyremoteview-desktop-walkthrough-v1.md`
- `desktop-reference-walkthroughs-v1.md`
- `reference-project-walkthroughs.md`
- `product-design-validation-round-1.md`
- `product-design-validation-round-2.md`
- `product-design-validation-round-3.md`
- `self-recursive-validation.md`
- `business-design-semantic-review-v1.md`
- `product-design-quality-gate-final.md`

Validation 文件可以记录历史问题、旧 Gate 和已经失效的结论，但不能覆盖 V2 current facts。

## 8. 宣传 / 视频资产的事实地位

宣传材料必须消费产品设计，不拥有产品定义权。

- V3.1 产品演示片：展示“HyAgent 怎么用”；
- V4 品牌宣传片：表达“为什么 HyAgent 值得关注”；
- 宣传主张“HyAgent 持续对工程结果负责”只有在 V2 产品闭环中真实成立时才有效。

任何宣传视频为了视觉效果发明的新功能，都不得自动进入产品基线。

## 9. 退役旧文档

`business-functional-design.md` 继续保持历史退役状态。

当前链路：

`business-functional-design.md → hyagent-product-design-v1.md → hyagent-product-design-v2.md`

退役不是删除历史，而是防止旧文档继续被误用为 Current Design。

## 10. 文档变更规则

1. 新的产品级结论优先进入 `hyagent-product-design-v2.md`；
2. 需要深入时，再同步专项文档；
3. Human correction 到来后执行 Impact Reconciliation，不采用“补充说明”长期堆叠；
4. 旧结论被取代必须 rewrite / supersede；
5. 原型、宣传、Validation、Review 都不能反向成为第二套产品事实；
6. Human 正式产品审查优先针对 V2；专项文档只在需要下钻时阅读；
7. 在 V2 Human Review 完成前，Internal Architecture / Technology Selection / Implementation WBS 继续 HOLD。
