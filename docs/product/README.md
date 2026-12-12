# HyAgent 产品设计文档

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

![从一句需求到可验收产品结果](../assets/marketing/hyagent-demand-to-delivery-v1.svg)

当前产品设计内容基线：**V2 / HUMAN CONTENT APPROVED**。

Human 于 2026-10-31 批准产品设计 V2 内容原件（SHA-256 `e3cda9ebe1a4d5f8dc6b5370f61861d603d2eaefbcfc27af5b6f84c1a3588bd5`）。后续保全式正式版候选 SHA-256 为 `c3e342e3b222c5e56f20b032412ad458da6d7e01f6f6f188bdb4113074c5ca7a`；Windows WPS 实机与 OfficeKit 受控签发尚未完成。产品设计内容批准、文档正式签发和产品代码实施授权是三个不同状态。

当前架构 V3、技术选型 V8、工程实施方案 V5 的批准状态与精确来源见 [#149](https://github.com/skawu/HyAgent/issues/149)。SRS/F01 仍暂停、V22/F02 来源仍未核、G5 尚未授权；不得因产品设计 V2 内容批准推定这些门禁解除。

## 一、Human 主入口

Human 正式 Review 只需要优先阅读：

| 文档 | 用途 |
| --- | --- |
| Human 批准的《HyAgent 产品设计说明书 V2》 | **当前唯一产品设计内容基线**；原件与批准记录保存在项目 Library，精确 SHA 和状态见 [#149](https://github.com/skawu/HyAgent/issues/149) |
| [产品概览](product-overview.md) | 面向首次阅读者的产品定位、完整生命周期和当前有效状态 |


Human 无需遍历全部 supporting 文档；本仓库中的 V1 文件是历史候选，不得作为当前 V2 正式基线。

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
| [产品设计 Gap Tracker](product-design-gap-tracker.md) | V1 产品模型评审的历史证据，不代表 V2 实施或 G5 验收 |
| [产品设计文档状态映射](product-design-document-map.md) | 固定主文档、supporting、validation、working plan 的事实状态 |
| [HyAgent 递归自验证](self-recursive-validation.md) | 用 HyAgent 自身真实失误验证产品能力 |

## 五、文档与语言规范

- [产品设计文档写作规范](design-writing-standard.md)
- [业务术语表](business-glossary.md)
- [语言与内容规范](../language-and-content-policy.md)
- [宣传素材](../assets/marketing/README.md)

Human-facing 内容中文为主；代码和机器字段英文为主；代码注释中文为主；Chat 只用于沟通，正式成果必须落 GitHub / Project Facts。

## 六、当前产品与工程状态

- 产品设计 V2：Human 内容批准；正式版 WPS / OfficeKit 签发未完成。
- 总体架构 V3、技术选型 V8、完整产品工程实施方案 V5：内容批准，精确来源与授权见 [#149](https://github.com/skawu/HyAgent/issues/149)。
- 需求规格 SRS / F01：Human 暂停；正式交互原型 V22 / F02：来源未核实。
- G5：完整产品实施尚未授权；WK-03 有限实施例外及 C1 条件批准不得扩展解释。
- 首个 Windows 试用交付以 [#155](https://github.com/skawu/HyAgent/issues/155) 为准；未通过真实产品验收前不发布。

本索引是导航，不产生新的产品定义、授权或验收结论。
