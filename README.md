# HyAgent

![HyAgent 产品总览](docs/assets/marketing/hyagent-product-overview-v1.svg)

HyAgent 是一款面向软件研发的 AI 应用，能够组织和管理多个 AI 助手组成协作团队，帮助用户完成从需求分析、产品设计、软件开发、测试验证到产品交付的全过程，让软件研发变得更加智能、高效和简单。

HyAgent 要解决的不是“让模型多写一些代码”，而是把 Human 的真实需求稳定地转成可以验收的软件工程结果。

理想工作方式是：

`Human -> 负责人 Owner -> 执行者 Executor -> 负责人 Review -> Human 最终验收 -> 经验沉淀`

- Human 提出需求、功能、约束和验收期望；
- Owner 理解真实目标，形成工程方案，定义验收并分解 Task；
- Executor 在明确范围内完成实现、调试、构建、测试和验证；
- Owner 基于真实 Change、Validation 和 Evidence 做工程 Review，并组织普通 REWORK；
- 只有真正的产品、范围、架构风险或不可逆问题才请求 Human Decision；
- Owner 工程验收通过后，Human 从真实产品效果做最终验收。

Human 不应该成为负责人和执行者之间的消息中转，也不应该成为普通流程的“继续”按钮。

## 当前阶段

当前只进行 **HyAgent Business Functional Design V1**。

设计顺序固定为：

`Business Functional Design -> Business Design Gate -> Architecture Design -> Technology Selection -> Capability/WBS -> Implementation`

在 Business Design Gate 通过前：

- 不定稿技术架构；
- 不定稿技术选型；
- 不进行大规模 Huayan ADS Core 迁移；
- 历史 ADS/Huayan 实现只作为经验、证据和可复用候选。

## 业务设计入口

- [产品概览](docs/product/product-overview.md)
- [业务设计索引](docs/product/README.md)
- [业务功能设计 V1](docs/product/business-functional-design.md)
- [Human / Owner / Executor 产品主运行模型](docs/product/business-operating-model.md)
- [业务规则、Review 与验收设计](docs/product/business-rules-and-acceptance.md)
- [业务能力与对象模型](docs/product/business-capability-and-object-model.md)
- [用户场景与端到端业务流程](docs/product/user-scenarios-and-workflows.md)
- [Engineering Workspace 信息架构](docs/product/workspace-information-architecture.md)
- [产品切片与业务指标](docs/product/product-slices-and-business-metrics.md)
- [Reference Project Walkthroughs](docs/product/reference-project-walkthroughs.md)
- [产品设计文档写作规范](docs/product/design-writing-standard.md)
- [项目语言与内容规范](docs/language-and-content-policy.md)

当前总纲与 Design Gate：Issue #14。  
当前业务设计任务：Issue #17。

## 设计原则

- 技术服务于业务；
- Human / Owner / Executor 主运行模型优先于技术实现；
- 项目事实高于聊天上下文；
- 正式设计、Decision、Review 和 Evidence 必须进入 GitHub，聊天内容本身不算项目交付；
- 系统设计面向最终目标，产品按可用垂直切片实现；
- 每个阶段都要形成用户可实际使用的版本，并由真实使用结果决定下一步；
- 专业能力围绕 Domain / Scenario / Project / Task 组合，不维护大量固定人格化 Agent；
- 设计文档使用产品/工程语言，减少口号、概念堆砌和模板化表达；
- Human-facing 内容中文优先，内部机器语义与代码实现英文优先，代码注释中文优先。
