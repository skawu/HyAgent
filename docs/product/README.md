# HyAgent 产品设计文档

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

![从一句需求到可验收产品结果](../assets/marketing/hyagent-demand-to-delivery-v1.svg)

![HyAgent 用户使用环境](../assets/marketing/hyagent-user-operating-environment-v1.svg)

![HyAgent 用户使用旅程](../assets/marketing/hyagent-user-journey-v1.svg)

当前产品定位与主闭环已经通过 Human Product Design Gate。

但在内部技术架构进入正式 Human Gate 前，必须先把**用户态使用环境、用户工作方式和用户态产品架构**明确下来，避免后台架构反向定义产品。

## 一、Human 主入口

Human 当前优先阅读：

| 文档 | 用途 |
| --- | --- |
| [HyAgent 产品设计文档 V1](hyagent-product-design-v1.md) | 产品定位、愿景、核心业务模型与主闭环 |
| [用户态使用环境与使用方式 V1](user-operating-environment-and-usage-model.md) | **先回答用户在哪里用、打开后看到什么、从需求到验收怎么用** |
| [用户态产品架构 V1](product-usage-architecture.md) | **从 Human 视角定义 Home / Project / Goal / Decision / Delivery / Engineering Drill-down** |
| [产品概览](product-overview.md) | 一眼理解 HyAgent 是什么、解决什么问题 |
| [Human Design Review Summary](human-design-review-summary.md) | 已通过产品基线时使用的简洁审查摘要 |

当前顺序固定为：

`产品愿景 → 用户使用方式 → 用户态产品架构 → 内部技术架构 → 技术选型`

内部架构必须服务前面的用户态设计，不能反过来要求用户适应内部实现。

## 二、用户态产品设计

| 文档 | 作用 |
| --- | --- |
| [用户态使用环境与使用方式 V1](user-operating-environment-and-usage-model.md) | Local / Team / Enterprise 使用环境，首次使用、项目接入、提需求、看理解、Decision、工程进展和最终验收 |
| [用户态产品架构 V1](product-usage-architecture.md) | 用户实际面对的产品结构与工作面 |
| [Engineering Workspace 信息架构](workspace-information-architecture.md) | Human、负责人、执行者分别看到什么 |
| [需求与设计工作区](requirement-and-design-workspace.md) | Requirement Evidence、当前理解和 Design Baseline 怎样进入 Goal Workspace |
| [Delivery 与 Human 最终验收](delivery-and-human-acceptance.md) | Human 最终怎样面对真实产品结果验收 |

用户态当前核心结论：

> **HyAgent 不是一个超级 Chat 窗口，而是一个以 Project 为长期环境、以 Goal 为工作中心的智能软件工程工作空间。**

Human 默认使用方式：

> **说目标 → 看理解 → 让系统持续推进 → 做真正关键的 Decision → 体验完整 Delivery → 最终验收。**

## 三、产品设计专项文档

专项文档只展开细节，不重新定义第二套产品。

| 文档 | 专项职责 |
| --- | --- |
| [需求理解与设计综合模型](requirement-understanding-and-design-synthesis.md) | Human 持续、零散表达如何形成整体业务理解 |
| [需求证据与设计基线](requirement-evidence-and-design-baseline.md) | Requirement Evidence、来源分层、Design Baseline、Impact Reconciliation |
| [HyAgent 负责人能力](hyagent-owner-capability.md) | HyAgent 默认 Owner Capability、责任与连续性 |
| [用户与责任模型](user-and-responsibility-model.md) | Persona 与 Human / Owner / Executor 责任边界 |
| [Goal 交付生命周期](goal-delivery-lifecycle.md) | 从需求进入、Design Baseline、执行、Delivery 到 Human Acceptance |
| [业务规则、Review 与验收](business-rules-and-acceptance.md) | Work Admission、Scope、Evidence、Review 等规则 |
| [业务能力与对象模型](business-capability-and-object-model.md) | Goal / Task / Execution / Review / Acceptance 等对象边界 |
| [领域解决方案模型](domain-solution-model.md) | Domain × Scenario × Project × Task |
| [产品切片与业务指标](product-slices-and-business-metrics.md) | 垂直切片、六项 Stage Gate 和真实使用指标 |

## 四、ADS 设计遗产与工程治理边界

| 文档 | 用途 |
| --- | --- |
| [ADS 设计遗产复盘与 HyAgent 吸收矩阵](ads-heritage-and-hyagent-absorption.md) | 哪些 ADS 设计直接继承、哪些只继承语义但重做承载 |
| [ADS Core 与 HyAgent 产品对象语义映射](ads-core-object-semantic-mapping.md) | 检查 Goal / Task / Execution / Evidence / Review / Delivery / Acceptance 等对象与 ADS Core 的边界 |

稳定关系：

`HyAgent = Human 产品体验 + HyAgent 负责人能力 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

ADS 为 HyAgent 提供确定性工程治理语义；HyAgent 不能把 ADS 历史实现细节直接暴露成用户操作方式。

## 五、验证与 Review Evidence

| 文档 | 用途 |
| --- | --- |
| [第一轮场景验证](product-design-validation-round-1.md) | 发现需求与设计工作区、Delivery 等 P0 缺口 |
| [第二轮场景验证](product-design-validation-round-2.md) | 发现 HyAgent 负责人能力 P0 |
| [第三轮最终场景验证](product-design-validation-round-3.md) | 最新模型最终回放，P0 Product Model PASS |
| [最终 Product Design Quality Gate](product-design-quality-gate-final.md) | Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive 七类 Gate |
| [产品设计 Gap Tracker](product-design-gap-tracker.md) | 已有产品设计 Gap 事实 |
| [产品设计文档状态映射](product-design-document-map.md) | 主文档、supporting、validation、working plan 的事实状态 |
| [HyAgent 递归自验证](self-recursive-validation.md) | 用 HyAgent 自身真实失误验证产品能力 |

新增用户态设计需要再经过一次**Usage Gate**，重点验证：

- 用户是否能不用理解内部技术架构就开始工作；
- Home / Project / Goal / Decision / Delivery 是否足以覆盖主要工作；
- Human 是否真正退出普通 Task 调度；
- 一线工程师仍然能下钻真实工程细节；
- Local / Team / Enterprise 用户心智是否一致；
- Slice 0 是否能形成一个真实可用产品，而不是后台能力 Demo。

## 六、文档与语言规范

- [产品设计文档写作规范](design-writing-standard.md)
- [业务术语表](business-glossary.md)
- [语言与内容规范](../language-and-content-policy.md)
- [宣传素材](../assets/marketing/README.md)

Human-facing 内容中文为主；代码和机器字段英文为主；代码注释中文为主；Chat 只用于沟通，正式成果必须落 GitHub / Project Facts。

## 七、当前 Gate

产品定位和主闭环：**PASS**。

用户态使用方式与用户态产品架构：**ACTIVE / P0 补充设计**。

内部技术架构：**HOLD FOR USER-STATE REVIEW**。

技术选型与实现：**HOLD**。

后续顺序：

`用户态 Usage Gate → 内部 Architecture Gate → 技术选型 → Capability Map → Slice 0 WBS → 实现`
