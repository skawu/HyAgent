# HyAgent 业务设计文档

当前阶段只做 **Business Design**。技术架构、技术选型和大规模迁移在 Business Design Gate 通过前保持 HOLD。

## 设计顺序

`产品定位 -> 用户与场景 -> 产品主闭环 -> 业务能力 -> 业务对象 -> 用户旅程 -> 信息架构 -> 产品切片 -> Business Design Gate -> 技术架构 -> 技术选型`

## 当前文档

- [业务功能设计 V1](business-functional-design.md)
- [Human / Owner / Executor 产品主闭环](business-operating-model.md)
- [用户场景与端到端流程](user-scenarios-and-workflows.md)
- [业务能力与对象模型](business-capability-and-object-model.md)
- [Engineering Workspace 信息架构](workspace-information-architecture.md)
- [产品切片与业务指标](product-slices-and-business-metrics.md)

## 文档规则

1. 业务文档不预设后端语言、前端框架、数据库、通信协议、中间件或部署平台；
2. 图用于说明业务关系、用户流程、能力边界和页面关系，不用于提前锁定技术结构；
3. 历史 ADS/Huayan 实现只作为证据和经验，不作为产品定义；
4. 同一概念只保留一套稳定术语；
5. Human / Owner / Executor 主闭环是业务设计的上位约束，Workspace、Task、Execution、Review、Acceptance 等设计必须能够支撑该闭环；
6. Human 不作为普通流程中转或 continue button；负责人承担从需求理解、方案、任务分解、组织执行到工程 Review 的端到端责任；Human 对最终产品效果做验收；
7. Business Design Gate 通过后，技术架构必须逐项追溯到业务能力和非功能需求。
