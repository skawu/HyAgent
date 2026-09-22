# HyAgent 业务设计文档

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

当前阶段只做 **Business Design**。技术架构、技术选型和大规模迁移在 Business Design Gate 通过前保持 HOLD。

业务设计不是从技术模块出发，而是先回答：HyAgent 是什么产品、谁在使用、用户如何完成真实工程目标、负责人和执行者如何协作、什么情况下需要 Human、最终怎样验收、经验如何沉淀。

## 设计顺序

`产品定位 -> 用户与场景 -> 产品主闭环 -> 业务能力 -> 业务对象 -> 用户旅程 -> 信息架构 -> 产品切片 -> Business Design Gate -> 技术架构 -> 技术选型`

## 当前文档

- [产品概览](product-overview.md) — 一眼理解 HyAgent 的产品定位、主闭环、能力底座和适用领域；
- [业务功能设计 V1](business-functional-design.md) — 产品定位、用户价值、业务能力和整体业务边界；
- [Human / Owner / Executor 产品主闭环](business-operating-model.md) — HyAgent 最核心的产品运行模型；
- [用户场景与端到端流程](user-scenarios-and-workflows.md) — 从真实任务出发描述用户怎样使用产品；
- [业务能力与对象模型](business-capability-and-object-model.md) — 业务能力域及稳定业务对象；
- [Engineering Workspace 信息架构](workspace-information-architecture.md) — 用户在产品中看到什么、在哪里完成什么工作；
- [产品切片与业务指标](product-slices-and-business-metrics.md) — 每个阶段怎样形成真实可用版本，并由实际使用决定下一步。

## 当前产品主闭环

HyAgent 的理想工作方式固定为：

`Human -> 负责人 Owner -> 执行者 Executor -> 负责人 Review -> Human 最终验收 -> 经验沉淀`

其中：

- Human 表达需求、目标、约束和验收期望；
- 负责人完成需求理解、工程方案、任务分解、组织执行和落地效果审查；
- 执行者完成已明确且已授权 Task 的具体落地与验证；
- 普通返工在负责人和执行者之间闭环；
- 只有真正的产品、范围、架构风险或不可逆决策才请求 Human；
- Human 面对的是完整产品结果，而不是一堆机械执行步骤。

## 文档规则

1. 业务文档不预设后端语言、前端框架、数据库、通信协议、中间件或部署平台；
2. 业务设计中的图片首先服务于产品理解，可以使用宣传图、场景图、信息架构图和必要的业务关系图，不以生硬流程图代替产品表达；
3. 宣传素材必须与正式业务事实一致，不允许把 Candidate 能力画成当前既成能力；
4. 历史 ADS/Huayan 实现只作为证据和经验，不作为产品定义；
5. 同一概念只保留一套稳定术语；
6. Human / Owner / Executor 主闭环是业务设计的上位约束，Workspace、Task、Execution、Review、Acceptance 等设计必须能够支撑该闭环；
7. Human 不作为普通流程中转或 continue button；负责人承担从需求理解、方案、任务分解、组织执行到工程 Review 的端到端责任；Human 对最终产品效果做验收；
8. Business Design Gate 通过后，技术架构必须逐项追溯到业务能力和非功能需求。

## 宣传素材

项目级宣传素材统一放在 [`docs/assets/marketing/`](../assets/marketing/README.md)。这些素材既可用于 README 和项目介绍，也可直接嵌入产品/业务设计文档，但不替代详细业务设计。
