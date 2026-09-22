# HyAgent 产品设计文档

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

![从一句需求到可验收产品结果](../assets/marketing/hyagent-demand-to-delivery-v1.svg)

当前阶段只做 **产品与业务设计**。技术架构、技术选型和大规模迁移在产品设计 Gate 通过前保持 HOLD。

HyAgent 的设计顺序固定为：

`产品定位 → 需求理解 → 用户场景 → 产品设计 → Human Review → 技术架构 → 技术选型 → 垂直切片开发`

聊天用于沟通需求、业务和 Decision；正式设计、Review、视觉素材、Evidence 与验收结果必须进入 GitHub 才算项目事实。

## 一、Human 主入口

Human 默认先阅读以下两份文档，不需要遍历全部专项文件。

| 文档 | 用途 |
| --- | --- |
| [HyAgent 产品设计文档 V1](hyagent-product-design-v1.md) | **当前产品设计整合稿，也是后续提交 Human 正式设计验收的主文档。** 系统说明产品定位、用户、需求理解、交付闭环、ADS 内核、领域方案、Workspace、验收、经验和产品切片 |
| [产品概览](product-overview.md) | 用较短篇幅和宣传图快速理解 HyAgent 是什么、解决什么问题 |

《HyAgent 产品设计文档 V1》当前状态为 `REWORK`。在它通过产品设计 Gate 前，专项文档可以继续补充事实，但不能形成第二套产品定义。

## 二、业务设计来源

以下文档是《HyAgent 产品设计文档 V1》的业务设计来源和专项展开。

| 文档 | 用途 |
| --- | --- |
| [业务功能设计 V1](business-functional-design.md) | 业务功能与主责任闭环的详细基线 |
| [需求理解与设计综合模型](requirement-understanding-and-design-synthesis.md) | 定义 Human 持续、零散表达如何被负责人综合成完整业务理解和设计基线 |
| [需求证据与设计基线模型](requirement-evidence-and-design-baseline.md) | 定义需求证据、整体业务理解、场景集、假设/未知、影响协调和 Design Baseline 等可追溯业务产物 |
| [需求与设计工作区](requirement-and-design-workspace.md) | 把需求证据、整体理解、场景综合、设计基线和影响协调落成 Goal Workspace 中可实际使用的一级产品工作面 |
| [用户与责任模型](user-and-responsibility-model.md) | 区分用户 Persona 与 Human / 负责人 / 执行者责任角色 |
| [产品主运行模型](business-operating-model.md) | 展开需求理解、方案、任务池、执行、Review、REWORK 和最终验收 |
| [Goal 交付生命周期](goal-delivery-lifecycle.md) | 定义完整 Goal 从需求进入到 Human 最终验收的业务阶段和回退规则 |
| [Delivery 与 Human 最终验收](delivery-and-human-acceptance.md) | 定义怎样把多个 Task / Execution / Review 组织成 Human 可直接体验和验收的完整交付结果 |
| [业务规则、Review 与验收设计](business-rules-and-acceptance.md) | 规定 Task 准入、连续执行、Review Gate、Scope Drift、Evidence、并发与经验沉淀边界 |
| [业务能力与对象模型](business-capability-and-object-model.md) | 定义 Goal、Task、Execution、Review、Acceptance、Domain、Skill、Experience 等稳定业务语义 |
| [领域解决方案模型](domain-solution-model.md) | 定义领域知识、Skills、经验、项目上下文和工具能力如何围绕真实工程任务组合 |
| [Engineering Workspace 信息架构](workspace-information-architecture.md) | 定义 Human、负责人、执行者分别看到什么、在哪里完成什么工作 |
| [产品切片与业务指标](product-slices-and-business-metrics.md) | 定义真实可用 Slice、阶段 Gate 和真实使用驱动的演进方式 |

## 三、ADS 设计遗产与 HyAgent 吸收

ADS 不是简单的旧实现或迁移源。它是 HyAgent 工程治理内核的前身和真实实验场。

| 文档 | 用途 |
| --- | --- |
| [ADS 设计遗产复盘与 HyAgent 吸收矩阵](ads-heritage-and-hyagent-absorption.md) | 说明哪些 ADS 设计直接继承、哪些只继承语义但重做承载、哪些不再延续，以及 ADS Core 与 HyAgent 上层能力的长期边界 |

当前稳定关系是：

`HyAgent = Human 产品体验 + 负责人智能与设计综合 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

## 四、验证、规范和附录

| 文档 | 用途 |
| --- | --- |
| [产品设计 V1 第一轮场景验证](product-design-validation-round-1.md) | 用 HyAgent 自身、Huayan、HyRemoteView 三个真实案例回放产品设计并识别 P0 缺口 |
| [Reference Project Walkthroughs](reference-project-walkthroughs.md) | 用 Huayan、HyRemoteView 两个真实项目验证业务模型 |
| [HyAgent 递归自验证](self-recursive-validation.md) | 用 HyAgent 自身设计过程中的真实失误验证需求理解、设计综合和工程治理能力 |
| [Business Design V1 语义审查](business-design-semantic-review-v1.md) | 当前业务设计语义 Review 与 Rework 清单 |
| [Business Design V1 整改计划](business-design-rework-plan.md) | 当前产品设计收敛顺序 |
| [业务术语表](business-glossary.md) | 固定核心业务术语，避免多套名称 |
| [产品设计文档写作规范](design-writing-standard.md) | 约束文档结构、真实场景和“去 AI 味”要求 |
| [语言与内容规范](../language-and-content-policy.md) | Human-facing 中文优先；机器语义与代码实现英文优先；代码注释中文优先 |
| [宣传素材](../assets/marketing/README.md) | 产品宣传图和视觉说明资产 |

## 五、当前产品主闭环

HyAgent 的理想工作方式是：

`Human 提出需求 → 负责人系统理解 → 形成设计与工程方案 → 分解和组织任务 → 执行者落地 → 负责人审查与返工 → Human 最终验收 → 经验沉淀`

其中：

- Human 表达需求、目标、约束和验收期望；
- 负责人维护整体业务理解和 Design Baseline，不按聊天轮次局部追加理解；
- 负责人主动发现 Human 未逐条说明但成熟设计必须考虑的边界、异常和兼容；
- 执行者完成已经明确且已授权任务的具体落地与验证；
- 普通返工在负责人和执行者之间闭环；
- 只有真正的产品、范围、架构风险或不可逆决策才请求 Human；
- Human 面对完整 Delivery，而不是底层执行协议。

## 六、当前 Gate

当前产品设计 Gate：**REWORK**。

第一轮三案例回放后，已经新增并落库两个 P0 产品能力：

- 需求与设计工作区；
- Delivery 与 Human 最终验收。

进入技术架构前还需要完成：

- 把上述两个 P0 能力正式吸收到《HyAgent 产品设计文档 V1》主文档；
- 继续收敛 Goal Workspace、业务对象和生命周期，使 Delivery / Design Baseline 不与现有对象冲突；
- 合并或削减重复 supporting 文档；
- 对 Human-facing 存量文档完成中文主称整改；
- 用新增能力再次回放 HyAgent、Huayan、HyRemoteView 三个案例；
- 重新通过 Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive Gates；
- 最后形成 Human Design Review Summary，提交正式产品设计 Gate。

这些问题没有收敛前，不进入技术架构定稿。