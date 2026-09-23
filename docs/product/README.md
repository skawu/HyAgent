# HyAgent 产品设计文档

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

![从一句需求到可验收产品结果](../assets/marketing/hyagent-demand-to-delivery-v1.svg)

当前状态：**HUMAN REVIEW CANDIDATE**。

技术架构、技术选型、Capability/WBS 和大规模迁移继续 HOLD，直到 Human Product Design Gate 通过。

## 一、Human 主入口

Human 正式 Review 只需要优先阅读：

| 文档 | 用途 |
| --- | --- |
| [HyAgent 产品设计文档 V1](hyagent-product-design-v1.md) | **唯一产品设计主基线，也是本轮 Human Product Design Gate 的正式验收对象** |
| [Human Design Review Summary](human-design-review-summary.md) | 用较短篇幅说明负责人怎样理解 HyAgent、关键产品取舍、当前 Non-goals 和 Human 本轮真正需要判断的问题 |
| [产品概览](product-overview.md) | 一眼理解 HyAgent 是什么、解决什么问题 |

Human 不需要为了完成本轮产品设计验收遍历全部 supporting 文档。

## 二、产品设计专项文档

专项文档只展开细节，不重新定义第二套产品。

| 文档 | 专项职责 |
| --- | --- |
| [需求理解与设计综合模型](requirement-understanding-and-design-synthesis.md) | Human 持续、零散表达如何形成整体业务理解 |
| [需求证据与设计基线](requirement-evidence-and-design-baseline.md) | Requirement Evidence、来源分层、Design Baseline、Impact Reconciliation |
| [需求与设计工作区](requirement-and-design-workspace.md) | 把需求理解落成 Goal Workspace 中可实际使用的产品工作面 |
| [HyAgent 负责人能力](hyagent-owner-capability.md) | HyAgent 默认 Owner Capability、责任与连续性 |
| [用户与责任模型](user-and-responsibility-model.md) | Persona 与 Human / Owner / Executor 责任边界 |
| [Goal 交付生命周期](goal-delivery-lifecycle.md) | 从需求进入、Design Baseline、执行、Delivery 到 Human Acceptance |
| [Delivery 与 Human 最终验收](delivery-and-human-acceptance.md) | Human 怎样面对完整产品结果验收 |
| [业务规则、Review 与验收](business-rules-and-acceptance.md) | Task Admission、Scope、Evidence、Review 等规则 |
| [业务能力与对象模型](business-capability-and-object-model.md) | Goal / Task / Execution / Review / Acceptance 等对象边界 |
| [领域解决方案模型](domain-solution-model.md) | Domain × Scenario × Project × Task |
| [Engineering Workspace 信息架构](workspace-information-architecture.md) | Human、负责人、执行者分别看到什么 |
| [产品切片与业务指标](product-slices-and-business-metrics.md) | 垂直切片、六项 Stage Gate 和真实使用指标 |

## 三、ADS 设计遗产与工程治理边界

| 文档 | 用途 |
| --- | --- |
| [ADS 设计遗产复盘与 HyAgent 吸收矩阵](ads-heritage-and-hyagent-absorption.md) | 哪些 ADS 设计直接继承、哪些只继承语义但重做承载 |
| [ADS Core 与 HyAgent 产品对象语义映射](ads-core-object-semantic-mapping.md) | 检查 Goal / Task / Execution / Evidence / Review / Delivery / Acceptance 等对象与 ADS Core 的边界 |

稳定关系：

`HyAgent = Human 产品体验 + HyAgent 负责人能力 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

## 四、验证与 Review Evidence

| 文档 | 用途 |
| --- | --- |
| [第一轮场景验证](product-design-validation-round-1.md) | 发现需求与设计工作区、Delivery 等 P0 缺口 |
| [第二轮场景验证](product-design-validation-round-2.md) | 发现 HyAgent 负责人能力 P0 |
| [第三轮最终场景验证](product-design-validation-round-3.md) | 最新模型最终回放，P0 Product Model PASS |
| [最终 Product Design Quality Gate](product-design-quality-gate-final.md) | Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive 七类 Gate |
| [产品设计 Gap Tracker](product-design-gap-tracker.md) | P0 已关闭，剩余为 P1 非阻塞项 |
| [产品设计文档状态映射](product-design-document-map.md) | 固定主文档、supporting、validation、working plan 的事实状态 |
| [HyAgent 递归自验证](self-recursive-validation.md) | 用 HyAgent 自身真实失误验证产品能力 |

## 五、文档与语言规范

- [产品设计文档写作规范](design-writing-standard.md)
- [业务术语表](business-glossary.md)
- [语言与内容规范](../language-and-content-policy.md)
- [宣传素材](../assets/marketing/README.md)

Human-facing 内容中文为主；代码和机器字段英文为主；代码注释中文为主；Chat 只用于沟通，正式成果必须落 GitHub / Project Facts。

## 六、当前 Product Design Gate

当前质量结论：**PASS CANDIDATE / READY FOR HUMAN PRODUCT DESIGN REVIEW**。

Human 通过产品设计后，下一阶段顺序固定为：

`技术架构设计 → 技术选型 → Capability Map → Slice 0 WBS → 实现`
