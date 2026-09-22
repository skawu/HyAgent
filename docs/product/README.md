# HyAgent 业务设计文档

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

当前阶段只做 **业务功能设计**。技术架构、技术选型和大规模迁移在 Business Design Gate 通过前保持 HOLD。

业务设计先回答：HyAgent 是什么产品、谁在使用、Human 的需求怎样被负责人系统理解、用户如何完成真实工程目标、负责人和执行者如何协作、ADS 已经验证过哪些治理语义、什么情况下需要 Human、最终怎样验收、经验如何沉淀。

设计顺序固定为：

`产品定位 → ADS 设计遗产吸收 → 需求发现与整体业务理解 → 用户场景综合 → 设计基线 → 用户与责任 → 交付闭环 → 业务对象与规则 → Workspace → 产品切片 → 真实项目验证 → Business Design Gate → 技术架构 → 技术选型`

## 一、Human 主入口

Human 默认先阅读以下两份文档，不需要先遍历全部专项文档。

| 文档 | 用途 |
| --- | --- |
| [产品概览](product-overview.md) | 一眼理解 HyAgent 是什么、解决什么问题、主责任闭环是什么 |
| [业务功能设计 V1](business-functional-design.md) | 当前唯一业务设计主基线，承载产品定位、核心场景、责任模型、业务边界、切片与后续架构输入 |

如果 supporting 文档与《业务功能设计 V1》出现冲突，应先视为设计一致性问题，不允许长期保留两套并列结论。

## 二、专项设计

专项文档用于展开主设计中的关键主题，不重新定义第二套产品。

| 文档 | 用途 |
| --- | --- |
| [ADS 设计遗产复盘与 HyAgent 吸收矩阵](ads-heritage-and-hyagent-absorption.md) | 系统复盘 ADS 已验证治理语义、Bootstrap 技术限制、运行失败与 HyAgent 复用边界，明确直接继承、重设计、不继承和新增能力 |
| [需求理解与设计综合模型](requirement-understanding-and-design-synthesis.md) | 定义 Human 持续、零散表达如何被负责人综合成完整业务理解和设计基线 |
| [需求证据与设计基线模型](requirement-evidence-and-design-baseline.md) | 定义需求证据、整体业务理解、场景集、假设/未知、影响协调和 Design Baseline 等可追溯业务产物 |
| [用户与责任模型](user-and-responsibility-model.md) | 区分用户 Persona 与 Human / 负责人 / 执行者责任角色，定义 Owner 交接和 Authority 边界 |
| [Human / Owner / Executor 产品主运行模型](business-operating-model.md) | 展开需求理解、方案、任务池、执行、Review、REWORK 和最终验收 |
| [Goal 交付生命周期](goal-delivery-lifecycle.md) | 定义完整 Goal 从需求进入到 Human 最终验收的业务阶段和回退规则 |
| [业务规则、Review 与验收设计](business-rules-and-acceptance.md) | 规定 Task 准入、连续执行、Review Gate、Scope Drift、Evidence、并发与经验沉淀边界 |
| [业务能力与对象模型](business-capability-and-object-model.md) | 定义 Goal、Task、Execution、Review、Acceptance、Domain、Skill、Experience 等稳定业务语义 |
| [领域解决方案模型](domain-solution-model.md) | 定义领域知识、Skills、经验、项目上下文和工具能力如何围绕真实工程任务组合 |
| [用户场景与端到端业务流程](user-scenarios-and-workflows.md) | 用 Feature、Bug、诊断、多 Executor、Decision、Acceptance 等真实场景检查业务模型 |
| [Engineering Workspace 信息架构](workspace-information-architecture.md) | 定义 Human、负责人、执行者分别看到什么、在哪里完成什么工作 |
| [产品切片与业务指标](product-slices-and-business-metrics.md) | 定义 Slice 0 起步方式、阶段 Gate 和真实使用驱动的演进方式 |

## 三、验证、规范和附录

| 文档 | 用途 |
| --- | --- |
| [Reference Project Walkthroughs](reference-project-walkthroughs.md) | 用 Huayan、HyRemoteView 两个真实项目验证业务模型 |
| [HyAgent 递归自验证](self-recursive-validation.md) | 用 HyAgent 自身设计过程中的真实失误验证需求理解、设计综合和工程治理能力 |
| [Business Design V1 语义审查](business-design-semantic-review-v1.md) | 当前业务设计语义 Review 与 Rework 清单；当前 Gate 为 REWORK |
| [业务术语表](business-glossary.md) | 固定核心业务术语，避免多套名称 |
| [产品设计文档写作规范](design-writing-standard.md) | 约束设计文档结构、真实场景和“去 AI 味”要求 |
| [语言与内容规范](../language-and-content-policy.md) | Human-facing 中文优先；机器语义与代码实现英文优先；代码注释中文优先 |
| [宣传素材](../assets/marketing/README.md) | 产品宣传图和视觉说明资产 |

## 四、当前产品主闭环

HyAgent 的理想工作方式是：

`Human 提出需求 → 负责人系统理解 → 形成设计与工程方案 → 分解和组织任务 → 执行者落地 → 负责人审查与返工 → Human 最终验收 → 经验沉淀`

其中：

- Human 表达需求、目标、约束和验收期望；
- 负责人不能只复述 Human 原话，而要维护整体业务理解、主动发现缺失维度并形成完整设计基线；
- 执行者完成已经明确且已授权任务的具体落地与验证；
- 普通返工在负责人和执行者之间闭环；
- 只有真正的产品、范围、架构风险或不可逆决策才请求 Human；
- Human 面对完整产品结果，而不是一堆机械执行步骤。

这条闭环不是从零设计。ADS Self-Hosting 已经验证了 Owner outcome responsibility、bounded Executor、Evidence、Review、Acceptance、Human Decision 等关键治理语义；HyAgent 在其基础上补齐需求理解、设计综合、领域解决方案和 Human-facing 产品体验。

## 五、ADS 与 HyAgent 的关系

ADS 不应再被理解为“旧产品”或单纯的迁移源。

当前统一定义：

> **ADS 是 HyAgent 内部可复用的工程治理内核和早期实验场。其已经验证的确定性治理语义继续保留；其 Bootstrap / Huayan 技术承载限制转化为 HyAgent 需要解决的产品与架构问题。**

需要直接继承的核心内容包括：

- Authority 与 Capability 分离；
- Human / 负责人 / 执行者责任边界；
- Execution Contract、Result、Evidence、Review、Acceptance；
- Machine Validation 与 Semantic Review 分层；
- Accepted / Candidate / Superseded / Provenance；
- Provider-neutral semantic 与 Project Profile；
- Knowledge / Skill / Experience 生命周期；
- fail-closed、安全写入边界和公平失败归因；
- 垂直切片与 `Usable / Repeatable / Observable / Verifiable / Bounded / Learned` 阶段 Gate。

需要重新设计技术承载的内容包括：Chat-carried Authority、长 Prompt bootstrap、procedural enforcement、Agent self-report telemetry、过度依赖 GitHub 作为所有 canonical state，以及单一状态机承载多个生命周期等。

详细复盘见：[ADS 设计遗产复盘与 HyAgent 吸收矩阵](ads-heritage-and-hyagent-absorption.md)。

## 六、需求理解的上位规则

聊天记录只是**需求证据**，不是需求模型，也不是设计文档。

负责人收到 Human 新输入后，应先判断它影响哪些业务主题，再更新整体业务理解和设计基线。新输入如果推翻旧设计，应删除或重写失效内容，不在文档末尾长期堆“补充说明”。

负责人还要主动检查 Human 没有逐条说出的重要维度，例如异常、编辑、恢复、兼容、权限、已有结果继续使用、真实验收等，但不能把一张万能清单机械套在所有场景上，应结合 Feature、诊断、迁移、多平台或系统级设计选择检查维度。

ADS 对 durable Contract、Evidence、provenance 和 fresh-read current truth 的经验应直接用于需求理解产物：Human 原始表达、负责人推断、已确认事实、未知项和 Design Baseline 必须能够区分和追溯，不能只存在于模型当前上下文中。

## 七、业务设计文档规则

1. 技术服务于业务。业务文档不预设后端语言、前端框架、数据库、通信协议、中间件或部署平台。
2. 先完成业务理解，再写文档；不能把聊天整理成 Markdown 当成设计完成。
3. Human / 负责人 / 执行者主闭环是业务设计的上位约束。任何新功能都要说明自己在该闭环中承担什么职责。
4. 设计内容具体到责任、输入、结果、异常、返工、验收和边界，不用口号替代设计。
5. Human-facing 内容中文为主；必要英文 canonical term 首次定义即可，不做无意义中英双语堆叠。
6. 不为了形式机械凑“几大能力、几层架构”；能力域和对象必须有真实场景和责任依据。
7. 产品定位页使用宣传图、场景图和视觉化概览；精确状态、对象关系和依赖再使用表格或必要的 Mermaid。
8. 宣传素材必须与正式业务事实一致，不把 Candidate 技术能力画成当前既成能力。
9. ADS 已验证设计是 HyAgent 的重要设计输入；ADS/Huayan 的具体实现仍只能作为有 provenance 的复用候选，不能反向定义 HyAgent 产品范围。
10. Chat 用于需求和业务沟通；正式设计、Decision、Review、Evidence、验收结果和视觉素材必须进入 GitHub 才算项目交付。
11. 同一概念只保留一套稳定术语；Supporting 文档不得形成第二套主定义。
12. Business Design Gate 通过后，技术架构必须逐项追溯到这些业务能力、ADS Heritage 和业务约束。
13. 后续复用 ADS/Huayan 源码必须先完成 `Target Capability → Required Semantics → ADS Heritage → Exact Provenance → Reuse Decision`，不能先迁移再解释用途。

## 八、当前 Business Design Gate 状态

当前语义审查结论：**REWORK**。

进入技术架构设计前，至少还需要完成：

- 将 ADS Heritage / Absorption Matrix 与主业务设计彻底对齐；
- 将需求证据与 Design Baseline 模型纳入主设计；
- 用 HyAgent 自身开发过程完成递归自验证；
- 收敛主设计与 supporting 文档的职责，消除重复 canonical 定义；
- 对现有 Human-facing 文档做一次中文主称 Editorial Rework；
- 检查产品概览和宣传素材是否充分体现“需求理解与设计综合”这一核心差异；
- 重新通过 Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive Gates；
- 最后再提交 Human Business Design Gate Review Summary。

这些问题没有收敛前，不用技术框架或系统模块名称掩盖业务设计缺口。
