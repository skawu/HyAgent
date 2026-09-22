# HyAgent 业务设计文档

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

当前阶段只做 **Business Design**。技术架构、技术选型和大规模迁移在 Business Design Gate 通过前保持 HOLD。

业务设计不是从技术模块出发，而是先回答：HyAgent 是什么产品、谁在使用、负责人如何系统理解 Human 持续表达的需求、怎样形成完整设计、用户如何完成真实工程目标、负责人和执行者如何协作、什么情况下需要 Human、最终怎样验收、经验如何沉淀。

设计顺序固定为：

`产品定位 -> 用户与责任 -> 需求理解与设计综合 -> Human/Owner/Executor 主运行模型 -> 业务能力与对象 -> 业务规则 -> 用户场景 -> Workspace -> 产品切片 -> Reference Walkthrough -> Business Design Gate -> 技术架构 -> 技术选型`

## 当前文档

| 文档 | 用途 |
| --- | --- |
| [产品概览](product-overview.md) | 一眼理解 HyAgent 是什么、核心闭环和能力底座 |
| [业务功能设计 V1](business-functional-design.md) | 当前业务设计总文档，定义产品定位、角色、主流程、能力边界、Slice 和业务指标 |
| [用户与责任模型](user-and-responsibility-model.md) | 区分长期用户 Persona 与 Human / Owner / Executor 责任角色，定义多角色、Owner 交接与 Authority 边界 |
| [需求理解与设计综合模型](requirement-understanding-and-design-synthesis.md) | 定义负责人如何从 Human 的持续表达形成整体业务理解、用户场景和 Design Baseline，并系统解决“说一点理解一点”和文档 AI 味问题 |
| [Human / Owner / Executor 产品主运行模型](business-operating-model.md) | 详细定义需求理解、方案、任务池、Executor、Review、REWORK、Human Decision 和两层验收 |
| [领域解决方案模型](domain-solution-model.md) | 定义 Domain × Scenario × Project × Task 如何组合知识、Skills、经验、项目事实和工具能力形成专业工程解决方案 |
| [Goal 交付生命周期](goal-delivery-lifecycle.md) | 定义一个 Goal 从原始需求到工程验收、Human 最终验收和 Completed 的完整业务阶段与回退规则 |
| [业务规则、Review 与验收设计](business-rules-and-acceptance.md) | 规定 Task 准入、连续执行、Review Gate、Scope Drift、Evidence、并发和经验沉淀边界 |
| [业务能力与对象模型](business-capability-and-object-model.md) | 定义 Goal、Task、Execution、Review、Acceptance、Domain、Skill、Experience 等稳定业务语义 |
| [业务术语表](business-glossary.md) | 固定 HyAgent、ADS、Goal、Task、Execution、Review、Acceptance、Authority/Capability 等 canonical 业务术语 |
| [用户场景与端到端业务流程](user-scenarios-and-workflows.md) | 用 Feature、Bug、诊断、多 Executor、Decision、Acceptance 等真实场景验证业务模型 |
| [Engineering Workspace 信息架构](workspace-information-architecture.md) | 分别定义 Human、Owner、Executor 在产品中看到什么、在哪里完成什么工作 |
| [产品切片与业务指标](product-slices-and-business-metrics.md) | 定义 Slice 0 起步方式、每阶段可用 Gate 和真实使用驱动的产品演进 |
| [Reference Project Walkthroughs](reference-project-walkthroughs.md) | 用 Huayan、HyRemoteView 两个真实项目检查业务模型是否成立 |
| [产品设计文档写作规范](design-writing-standard.md) | 约束正式设计文档的写法、术语和“去 AI 味”标准 |

## 当前产品主闭环

HyAgent 的理想工作方式固定为：

`Human -> 负责人 Owner -> 执行者 Executor -> 负责人 Review -> Human 最终验收 -> 经验沉淀`

其中“负责人理解 Human”不能被压缩成一次 Prompt 解析。对于产品级、复杂 Feature 或系统设计，负责人应先完成：

`Human Intent -> Requirement Discovery -> Business Understanding -> Scenario Synthesis -> Design Baseline`

再进入工程方案、Task Breakdown 和 Execution。

其中：

- Human 表达需求、目标、约束和验收期望；
- 负责人维护整体 Business Understanding，而不是按聊天轮次局部追加理解；
- 负责人主动补全 Human 未逐条说明但成熟设计必须检查的场景、边界、异常、兼容和验收维度；
- 负责人形成可以让 Human 审阅的 Design Baseline，再继续工程方案和任务分解；
- 执行者完成已明确且已授权 Task 的具体落地与验证；
- 普通返工在负责人和执行者之间闭环；
- 只有真正的产品、范围、架构风险或不可逆决策才请求 Human；
- Human 面对的是完整产品结果，而不是一堆机械执行步骤。

## 业务设计文档规则

1. 技术服务于业务。业务文档不预设后端语言、前端框架、数据库、通信协议、中间件或部署平台。
2. Human / Owner / Executor 主闭环是业务设计的上位约束。任何新功能都要说明在该闭环中承担什么职责。
3. Conversation 是需求证据流，不是需求模型；正式设计必须来自整体 Business Understanding 和 Design Synthesis。
4. Human 新增一句需求后，负责人必须检查它对产品定位、场景、规则、对象、Scope、Acceptance 和当前 Slice 的整体影响，不允许长期用“补充说明”堆叠文档。
5. 设计内容要具体到责任、输入、结果、异常、返工、验收和边界，不用口号替代设计。
6. 文档使用正常的产品/工程语言，避免“赋能、智能驱动、全面升级、深度融合、持续进化”等无法直接指导设计和开发的表述。
7. 不为了形式机械凑“几大能力、几层架构”；能力域和对象必须有真实场景和责任依据。
8. 产品定位页可以使用宣传图、场景图和视觉化概览；精确状态、对象关系和依赖再使用表格或必要的 Mermaid。
9. 宣传素材必须与正式业务事实一致，不把 Candidate 技术能力画成当前既成能力。
10. 历史 ADS/Huayan 实现只作为证据、经验和可复用候选，不反向决定 HyAgent 产品模型。
11. Chat 用于需求和业务沟通；一旦形成正式结论，必须进入 GitHub 文档、Issue、ADR、Review 或 Evidence 才算项目交付。
12. 同一概念只保留一套稳定术语，避免同一对象多套名称。
13. Business Design Gate 通过后，技术架构必须逐项追溯到这些业务能力和业务约束。

## Business Design Gate 输入

在进入技术架构设计前，当前文档体系至少要能稳定回答以下问题：

- Human 持续、零散表达需求时，Owner 如何形成完整而非碎片化的 Business Understanding；
- 哪些 Human 未主动说明的业务维度需要 Owner 主动检查；
- 什么时候 Owner 可以基于事实自行推导，什么时候才构成真正 Human Decision；
- 如何从 Business Understanding 形成 User Scenario、Business Rule、Object 和 Design Baseline；
- 如何在新输入到来后重构受影响设计，而不是增量堆补丁；
- 如何判断一份设计文档已经“理解了 Human”，而不是只有漂亮措辞；
- Human 提出一句真实需求后，系统怎样形成 Engineering Goal；
- Owner 如何形成方案、Task Breakdown、Task Pool、Review 和 Delivery Summary；
- Executor 在什么边界内连续执行，什么情况下必须返回 Owner；
- REWORK 为什么不需要 Human 参与；
- 哪些问题才构成 Human Decision；
- Owner Engineering Acceptance 和 Human Product Acceptance 如何分层；
- 多 Task、多 Executor 如何仍然保持一个 Goal 的责任闭环；
- Project Intelligence、Domain、Skill 和 Experience 在真实任务中怎样发挥作用；
- Workspace 怎样分别支撑 Human、Owner、Executor，而不形成三套事实；
- Slice 0 怎样在真实项目中完成至少一个可重复的端到端交付；
- Huayan、HyRemoteView walkthrough 是否暴露业务模型缺口；
- 哪些业务要求必须由下一阶段 Architecture Design 解决。

这些问题没有稳定答案前，不用技术框架或系统模块名称掩盖业务设计缺口。

## 宣传素材

项目级宣传素材统一放在 [`docs/assets/marketing/`](../assets/marketing/README.md)。素材可以用于 README、产品说明和正式设计文档，但不替代详细业务设计。
