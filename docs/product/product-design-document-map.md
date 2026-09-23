# HyAgent 产品设计文档主次与事实状态映射

> 状态：ACTIVE  
> 目的：解决产品设计文档逐步增多后可能出现的“多份文档同时自称主基线”问题，固定 Human 主入口、专项文档边界和验证材料状态。

## 1. 唯一主产品设计

当前唯一产品设计主基线：

- `docs/product/hyagent-product-design-v1.md`

它承担以下职责：

- 对 Human 完整说明 HyAgent 是什么、为谁服务、怎样工作、为什么采用这种产品模型；
- 承载当前稳定产品定位、责任模型、核心工作区、交付闭环、ADS 内核边界、领域能力、产品切片和下一阶段架构输入；
- 作为后续 UX、技术架构和实现分解的上位产品事实；
- 作为 Human Product Design Gate 的正式验收对象。

任何 supporting 文档与主文档冲突时，优先视为 supporting 文档需要整改，不允许长期保留两套并列定义。

## 2. Human 入口文档

| 文档 | 状态 | 用途 |
| --- | --- | --- |
| `hyagent-product-design-v1.md` | CANONICAL | 完整产品设计主文档 |
| `product-overview.md` | HUMAN SUMMARY | 面向首次阅读者的短产品概览，不新增独立产品事实 |
| `README.md` | NAVIGATION | 产品设计入口和文档导航 |

## 3. 专项产品设计

以下文档只展开一个主题，不拥有上位产品定义权。

| 文档 | 状态 | 专项职责 |
| --- | --- | --- |
| `requirement-understanding-and-design-synthesis.md` | SUPPORTING | 需求理解方法与设计综合规则 |
| `requirement-evidence-and-design-baseline.md` | SUPPORTING | 需求证据、来源分层、Design Baseline 与影响协调 |
| `requirement-and-design-workspace.md` | SUPPORTING | 需求与设计工作区详细产品行为 |
| `hyagent-owner-capability.md` | SUPPORTING | HyAgent 负责人能力与连续性 |
| `user-and-responsibility-model.md` | SUPPORTING | Persona 与 Human / Owner / Executor 责任边界 |
| `business-operating-model.md` | SUPPORTING | 主责任链在具体运行过程中的展开 |
| `goal-delivery-lifecycle.md` | SUPPORTING | Goal 业务生命周期与回退条件 |
| `delivery-and-human-acceptance.md` | SUPPORTING | Delivery 与 Human 最终验收 |
| `business-rules-and-acceptance.md` | SUPPORTING | 准入、Scope、Review、Evidence、Acceptance 等业务规则 |
| `business-capability-and-object-model.md` | SUPPORTING | 业务能力与对象边界 |
| `domain-solution-model.md` | SUPPORTING | Domain × Scenario × Project × Task 专业能力组合 |
| `workspace-information-architecture.md` | SUPPORTING | Engineering Workspace 信息架构 |
| `product-slices-and-business-metrics.md` | SUPPORTING | 产品切片、阶段 Gate 与业务指标 |
| `ads-heritage-and-hyagent-absorption.md` | SUPPORTING / HERITAGE | ADS 设计遗产、复用边界与架构输入 |

专项文档允许比主文档更详细，但不得重新定义另一套产品定位、另一套责任模型或另一套核心对象含义。

## 4. 退役的旧主基线

`business-functional-design.md` 已完成其阶段使命。当前应视为：

- `SUPERSEDED_BY_PRODUCT_DESIGN_V1`

原因不是其中内容全部失效，而是其中已经成熟的事实已被《HyAgent 产品设计文档 V1》吸收。后续不再允许它继续以“唯一业务设计主基线”身份演进。

## 5. 验证与 Review 材料

以下文件是产品设计形成过程的 Evidence，不等同于产品设计本身：

| 文档 | 状态 | 用途 |
| --- | --- | --- |
| `product-design-validation-round-1.md` | VALIDATION EVIDENCE | 第一轮三案例回放 |
| `product-design-validation-round-2.md` | VALIDATION EVIDENCE | 第二轮回放与 P0 缺口发现 |
| `self-recursive-validation.md` | VALIDATION EVIDENCE | HyAgent 自身递归验证 |
| `business-design-semantic-review-v1.md` | REVIEW EVIDENCE | 业务设计语义审查 |
| `business-design-rework-plan.md` | WORKING PLAN | REWORK 计划，不定义产品 |
| `product-design-gap-tracker.md` | WORKING STATUS | 只跟踪阻塞 Human Gate 的剩余 Gap |
| `design-quality-gate.md` | QUALITY RULE | 设计质量 Gate 规则 |

验证文档可以记录历史问题和已失效结论，但不能被误读为当前产品事实。

## 6. 规范文档

以下文件定义“文档怎样写、内容怎样给 Human 呈现”，不定义 HyAgent 业务能力：

- `design-writing-standard.md`
- `business-glossary.md`
- `../language-and-content-policy.md`
- `../assets/marketing/README.md`

## 7. 文档变更规则

1. 新的产品级结论优先进入 `hyagent-product-design-v1.md`；
2. 需要详细展开时，再同步专项文档；
3. 新 Human 输入如果改变已有设计，直接修改当前有效设计，不新增“补充说明 2”“V1.1 临时说明”长期并存；
4. 专项文档发现与主设计冲突时，必须在当前产品设计周期内完成收敛；
5. Validation / Review 文件只能记录事实、发现和 Gate，不得反向成为第二套产品定义；
6. Human 正式验收只针对当前主产品设计及其 Review Summary，不要求 Human 遍历全部 supporting 文档。
