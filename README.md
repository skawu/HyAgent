# HyAgent

HyAgent 是面向专业软件工程场景的工程智能体平台。

它围绕真实 Project 和 Task 工作，把项目事实、领域能力、工程执行、验证证据、评审验收和经验复用组织成连续闭环，而不是把工程活动压缩成一次聊天或一次代码生成。

核心组合模型：

`Domain × Scenario × Project × Task`

HyAgent 面向 Qt/C++、嵌入式 Linux、Rockchip、多媒体、流媒体、Web、工业边缘等专业工程场景，并允许后续扩展到更多领域。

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

- [业务设计索引](docs/product/README.md)
- [业务功能设计 V1](docs/product/business-functional-design.md)
- [用户场景与端到端流程](docs/product/user-scenarios-and-workflows.md)
- [业务能力与对象模型](docs/product/business-capability-and-object-model.md)
- [Engineering Workspace 信息架构](docs/product/workspace-information-architecture.md)
- [产品切片与业务指标](docs/product/product-slices-and-business-metrics.md)

当前总纲与 Design Gate：Issue #14。  
当前业务设计任务：Issue #17。

## 产品原则

- 技术服务于业务；
- 系统设计完整，产品按可用垂直切片实现；
- 项目事实高于聊天上下文；
- 专业能力围绕 Domain/Scenario 组织，不维护大量固定角色 Agent；
- 自动化减少机械工作，但不模糊责任、评审和验收边界；
- 每个阶段必须形成用户可实际使用的版本，并由真实使用结果决定下一步。
