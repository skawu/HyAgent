# HyAgent 需求理解与设计综合模型

> 状态：Business Design Draft  
> 目的：定义 HyAgent 如何从 Human 的自然语言需求、业务描述、使用反馈和持续补充中形成完整业务理解，并产出可以让 Human 审阅、后续 UX/架构/开发直接使用的系统化设计文档。

## 1. 这不是辅助能力，而是 HyAgent 的核心能力

HyAgent 如果只能在 Human 已经把需求拆清楚、功能说完整、边界列明确以后再去执行任务，那么它本质上仍然只是一个 Coding Agent 的上层包装。

真正困难的工作发生在更前面：

- Human 往往只描述自己当前最关心的一部分；
- 需求可能以业务语言、现象、抱怨、示例或一句“我希望……”出现；
- 同一个产品意图通常跨多个页面、模块、角色和生命周期；
- Human 不会主动把所有异常、边界、兼容、数据、权限和验收条件一次性列完；
- 多轮沟通中，新信息可能推翻旧假设；
- 如果负责人只“听一句、理解一句、写一句”，最后会得到一堆局部正确但整体不成立的设计。

因此，HyAgent 的负责人必须具备一项独立业务能力：

> **把持续到来的 Human 表达当作证据流，而不是任务流；维护一个持续更新的整体业务理解模型；每次吸收新信息后重新检查整体设计，而不是在旧文档末尾追加一段内容。**

这项能力决定 HyAgent 能否真正从“Human 表达需求”走到“Owner 形成可靠设计”。

---

## 2. 核心原则：Conversation is Evidence, not the Model

聊天记录不是需求模型，也不是设计文档。

Human 的每一次表达都属于需求证据，包括：

- 原始需求；
- 对已有设计的纠正；
- 一个真实使用例子；
- 对术语的修正；
- 对某个页面的不满意；
- 对范围的否定；
- 对最终效果的补充；
- “这个不对”“先不要做技术”“不要频繁问我”等协作要求。

负责人需要把这些证据吸收到统一的 Business Understanding 中。

产品应长期保持以下关系：

`Human Conversation / Files / Existing Project Facts / Usage Feedback`

`→ Evidence Intake`

`→ Business Understanding Model`

`→ Design Synthesis`

`→ Design Baseline`

`→ Human Review / Decision`

`→ Updated Design Baseline`

正式设计来自 Business Understanding Model，而不是直接把聊天内容整理成 Markdown。

---

## 3. 负责人理解需求时必须维护什么

负责人应维护一个持续演进的 **Business Understanding Model**。它不是给 Human 填写的大表格，而是负责人内部用于保证理解完整性的结构。

至少包含以下维度。

| 维度 | 负责人必须回答的问题 |
| --- | --- |
| Product Intent | Human 最终想改变什么、为什么值得做 |
| Target User | 谁真正使用、谁受影响、谁验收 |
| Current State | 用户现在怎样工作，痛点实际发生在哪里 |
| Desired State | 做完以后用户的工作方式应该怎样变化 |
| Trigger / Entry | 什么事件让用户开始这个场景，从哪里进入 |
| End-to-end Scenario | 从开始到完成，用户和系统经历哪些关键阶段 |
| Business Objects | 场景中有哪些稳定对象、状态和关系 |
| Business Rules | 哪些条件、约束、权限、顺序和判断必须成立 |
| Exceptions | 什么情况下正常路径不成立，如何处理 |
| Scope | 当前设计明确包含什么、不包含什么 |
| Integration / Dependency | 依赖哪些已有能力、外部系统、项目事实 |
| Compatibility / Lifecycle | 老数据、旧项目、版本演进、迁移如何影响设计 |
| Acceptance | Owner 和 Human 分别怎样判断做成 |
| Risks / Unknowns | 哪些事实尚不清楚，哪些假设可能改变设计 |
| Terminology | Human 使用哪些关键业务词，含义是否稳定 |

负责人不要求 Human 一次性回答这些问题。负责人应该主动利用项目事实、领域知识、历史设计和真实场景补全能够推导的部分，只把真正高影响的未知项提交 Human 决策。

---

## 4. 需求理解不是“复述 Human 原话”

一个合格的 Owner Understanding 至少完成四层转化。

### 第一层：字面需求

Human 直接说了什么。

例如：

> “Designer 中拖入模型组件后，希望实例、绑定和默认动作能自动形成，第一次使用不要配一堆东西。”

### 第二层：真实问题

负责人需要判断这句话背后的用户问题。

可能包括：

- 首次创建页面时配置成本过高；
- 用户必须理解模型、绑定、动作之间的内部关系才能开始使用；
- 模型驱动的价值没有体现在实际编辑体验中；
- 内置组件与业务模型之间缺少合理默认关系。

### 第三层：目标工作方式

负责人要描绘做完以后用户怎样工作。

例如：

1. 用户选择具有模型语义的组件；
2. 拖入页面；
3. 系统根据当前模型和模板形成可见默认配置；
4. 用户能检查、修改这些关系；
5. 保存后 Runtime 使用明确配置运行；
6. 自定义模型缺信息时得到清楚引导，而不是隐式失败。

### 第四层：系统性影响

负责人继续分析：

- Designer 与 Runtime 是否共享同一业务事实；
- 默认配置来自模板还是运行时推断；
- 旧项目是否需要兼容；
- 自定义组件如何扩展；
- 用户撤销、复制、删除、修改模型时发生什么；
- 自动生成内容是否可追踪；
- 这个能力对发布、示例工程和模板有没有影响。

只有走到第四层，才算完成系统性理解。

---

## 5. 不按聊天轮次理解，按业务主题重组

多轮对话很容易诱导负责人形成错误工作方式：

`Human 说 A -> 写 A`

`Human 说 B -> 在文档后面补 B`

`Human 纠正 C -> 再打一块补丁`

最终文档虽然“包含了所有对话内容”，但整体结构混乱，甚至同一概念前后冲突。

正确方式是：

1. 识别本轮 Human 输入影响哪些业务主题；
2. 更新这些主题的事实、假设、Decision 和未知项；
3. 检查新信息是否改变其他章节；
4. 重新综合相关设计；
5. 删除已经失效的旧结论；
6. 最后再更新正式文档。

Human 的新输入可能只是一句话，但它可能需要修改五个章节。

例如 Human 说：

> “技术永远服务于业务，先不要做技术架构。”

这不是只改一句 Roadmap，而是同时影响：

- 当前设计阶段；
- PR 范围；
- 文档目录；
- Gate；
- Architecture 的状态；
- 技术选型的 Authority；
- 后续 Task 优先级。

负责人必须按影响面处理，而不是只在聊天中回复“同意”。

---

## 6. 负责人主动补全，而不是等待 Human 一点一点喂信息

HyAgent 的负责人必须具备 **Silent Dimension Discovery**：Human 没有主动提到，但任何成熟产品设计都必须检查的维度，负责人应主动分析。

对于一个业务功能，至少主动检查：

- 第一次使用；
- 继续使用；
- 编辑已有结果；
- 删除 / 撤销；
- 空状态；
- 错误状态；
- 权限不足；
- 数据不完整；
- 外部依赖不可用；
- 多对象 / 批量场景；
- 长时间运行；
- 旧版本 / 兼容；
- 自定义扩展；
- 导入 / 导出；
- 恢复 / 重试；
- 最终验收。

不是所有维度都需要进入当前 Scope，但负责人必须检查过并做出“纳入 / 排除 / 后续”的明确判断。

这能避免设计只覆盖 Human 最先提到的 happy path。

---

## 7. 什么时候应该问 Human，什么时候应该自己推导

HyAgent 不追求“永远不问”，也不允许“遇到一点不确定就问”。

负责人先尝试从以下来源推导：

1. 当前 Human 已表达的产品原则；
2. Project Facts；
3. 已接受的设计文档和 ADR；
4. 当前 Slice；
5. Domain / Scenario 知识；
6. 真实用户场景；
7. 既有兼容和安全规则。

只有未知项会显著改变以下内容时，才应立即询问 Human：

- 产品定位；
- 用户价值；
- Scope；
- 关键业务行为；
- 长期架构方向；
- 高风险或不可逆操作；
- 最终 Acceptance。

低影响未知项允许负责人形成明确假设继续推进，并在设计中标记。

Human 不应该被问：

- “这个章节要不要继续写？”
- “要不要补一个异常场景？”
- “要不要把刚才说的放进文档？”
- “这个普通工程问题你选哪个实现？”

这些属于 Owner 的职责。

---

## 8. 从理解模型到用户场景

设计不应该从“功能列表”开始，而应先形成少量完整用户场景。

一个场景至少包含：

| 项目 | 内容 |
| --- | --- |
| Actor | 谁在做这件事 |
| Context | 当时处于什么业务背景 |
| Trigger | 什么触发场景 |
| Goal | 用户想达到什么结果 |
| Entry | 从哪里开始 |
| Main Journey | 正常情况下怎样完成 |
| System Responsibility | 产品在每个阶段承担什么责任 |
| User Decision | 哪些地方需要用户真实判断 |
| Exceptions | 哪些情况会偏离正常路径 |
| Result | 完成以后形成什么可观察结果 |
| Acceptance | 用户怎样判断这个场景可用 |

场景应该用真实语言描述，不要一开始就写成技术时序图。

先让读者看到“一个人怎么使用这个产品”，再抽象业务能力和对象。

---

## 9. 从场景反推业务能力，而不是先凑能力地图

业务能力必须有场景依据。

形成能力时，负责人要问：

> 如果删除这个能力，哪个真实用户场景会无法完成？

如果回答不出来，这个能力可能只是抽象概念，而不是当前业务设计真正需要的能力。

同样，一个场景中多次重复出现的责任，才有资格逐步上升为稳定业务能力。

例如 HyAgent 的“Owner Review”不是因为智能平台通常有 Review 模块，而是因为：

- Executor 自报不能等于完成；
- 多 Task 合并后可能整体失败；
- Human 不应承担工程审查；
- 最终产品验收与工程验收必须分层。

因此 Review 是从真实业务责任推导出来的。

---

## 10. 从场景反推业务对象

业务对象也不能先从数据库或 API 想象。

一个对象应该满足至少一个条件：

- 有独立业务身份；
- 有自己生命周期；
- 被多个场景引用；
- 需要独立追溯、Review 或 Acceptance；
- 与另一个对象混在一起会造成责任混淆。

例如 Goal、Task、Execution 必须分开，因为：

- Human 验收 Goal；
- Owner 定义 Task；
- Executor 产生 Execution；
- 一个 Goal 有多个 Task；
- 一个 Task 可以有多次 Execution。

如果把三者合成一个“Task”，真实业务会立刻失真。

---

## 11. Design Synthesis：负责人最终要产出什么

对于一个新产品、复杂 Feature 或系统级业务设计，负责人最终产出的不是一份聊天总结，而是一份 **Design Baseline**。

Design Baseline 建议包含以下内容。

### A. Executive Product / Feature Definition

用一到三段话说明：

- 这是做什么的；
- 为谁解决什么问题；
- 做完以后工作方式如何变化。

### B. Current State / Problem

描述当前真实工作方式和成本，不写泛泛“效率低”。

### C. Target Users & Responsibility

说明谁使用、谁负责、谁验收，不把组织岗位和 Human / Owner / Executor 混淆。

### D. Core User Scenarios

至少覆盖主场景和一个关键异常场景。

### E. End-to-end Journey

说明从触发到结果的完整体验。

### F. Business Rules

明确准入、权限、判断、异常、兼容、返工和验收规则。

### G. Business Objects

只定义场景真正需要长期稳定存在的对象。

### H. Scope & Non-goals

明确当前不做什么。

### I. Acceptance

分别定义工程验收和 Human 产品验收。

### J. Risks / Unknowns / Decisions

只保留真正会影响方向的未知和 Decision。

### K. Product Slice

说明首个可用版本怎样让用户完成完整场景。

### L. Architecture Inputs

Business Design Gate 通过后，列出技术架构必须解决的问题，但不提前给技术答案。

---

## 12. 什么样的文档更容易让 Human 满意

Human 对设计文档的满意，不来自“写得长”或“看起来专业”，而来自几个更实际的条件。

### 12.1 第一眼能判断“你真的理解我在做什么”

文档开头应该直接体现：

- 产品是谁用；
- 当前真正的问题是什么；
- 目标体验是什么；
- 最重要的业务边界是什么。

如果开头仍然是行业背景、AI 趋势或空泛愿景，Human 很难判断负责人是否理解项目。

### 12.2 Human 说过的重要原则在设计中有结构性体现

例如 Human 说“不要让我充当中转”，不能只在文档写一句原则，而必须影响：

- Owner 职责；
- Executor 返回方式；
- REWORK；
- Decision Center；
- Workspace；
- 验收流程。

Human 能从多个设计点看到同一原则被真正贯彻，才会产生“你理解了”的感觉。

### 12.3 文档主动发现 Human 没说完的问题

优秀设计应该让 Human 看到：

> “这些问题我确实没有逐条说，但你已经替我考虑到了。”

这包括异常、兼容、继续开发、自定义能力、旧项目、撤销、权限、真实验收等。

### 12.4 能直接指出边界和取舍

文档不能所有东西都“支持”。

明确写出：

- 当前不做；
- 为什么不做；
- 什么条件下以后再做。

这比罗列大量未来能力更可信。

### 12.5 能让 Human 找到自己的语言

用户已经使用并修正过的业务术语应优先保留。

例如用户明确把某产品定义为“模型驱动的工业应用平台”，设计文档不能为了显得专业又改成“新一代智能 SCADA 平台”。

稳定术语本身就是理解正确的证据。

---

## 13. 去除“AI 味”不是改文风，而是改变设计产生方式

所谓“AI 味”通常不是因为用了某几个词，而是因为文档的生成方式暴露了：内容没有真正经历业务判断。

典型表现：

- 开篇长篇行业背景；
- 大量正确但任何产品都能用的句子；
- 机械的“三大目标 / 五大能力 / 七层架构”；
- 每节都重复“核心价值是……”；
- 抽象名词很多，真实用户动作很少；
- 为了完整把所有未来能力都写进去；
- 只写 happy path；
- 几乎没有 Non-goals；
- 不敢写明确取舍；
- 用“智能、自动、闭环、赋能”替代责任和规则；
- 图很多，但去掉图以后没有新增信息；
- 换一个产品名称后大部分内容仍然成立。

真正去 AI 味，需要在写作前完成真实设计。

---

## 14. 文档去 AI 味的编辑规则

设计完成后，负责人再做一轮独立 Editorial Pass。

### 14.1 删除“换个产品名仍然成立”的句子

例如：

> “平台通过智能化能力提升研发效率，构建高效协同闭环。”

这类句子不提供设计信息，应删除或改写成具体工作方式。

### 14.2 把形容词换成可判断事实

不要写：

> “提供强大的任务治理能力。”

改成：

> “Task 只有在 Goal、Scope、依赖、Validation 和执行条件明确后才能进入可执行池。”

### 14.3 把“系统支持”改成用户行为和责任

不要连续写：

> “系统支持需求管理、任务管理、验收管理。”

改成：

> “Human 提出 Goal 后，Owner 负责把需求转成工程目标和 Task；Executor 返回 Result 后，Owner 基于 Evidence Review；Human 最终只验收完整 Goal。”

### 14.4 不重复结论

同一原则只在上位文档完整定义一次，其他文档引用并展开自己的职责，不反复换一种说法重写。

### 14.5 保留真实例子

抽象概念后尽量使用项目真实例子验证。

真实例子比“例如电商系统、博客系统”这类通用占位案例更有价值。

### 14.6 英文术语只在有必要时使用

Goal、Task、Execution、Owner、Executor 等已经成为 canonical term，可以保留。

不为了显得专业把普通中文表达全部替换成英文名词。

### 14.7 图必须承担信息

宣传图用于快速理解产品；对象图、状态图、时序图只在它们比文字更容易说明关系时使用。

不为了“图文并茂”添加装饰性架构图。

---

## 15. 设计文档自审 Gate

负责人提交 Human Review 前至少完成以下检查。

### 15.1 Understanding Gate

- 是否准确复述 Human 的真实目标，而不是只复述词句；
- 是否保留 Human 已明确的产品原则；
- 是否存在和 Human 纠正过内容冲突的旧结论；
- 是否标出了会改变方向的未知项。

### 15.2 Coverage Gate

- 是否覆盖主用户、主场景、异常场景；
- 是否检查 Scope / Non-goals；
- 是否检查兼容、编辑、删除、恢复、权限、失败等静默维度；
- 是否覆盖 Owner 和 Human 两层 Acceptance。

### 15.3 Coherence Gate

- 同一术语是否只有一个含义；
- 角色责任是否前后一致；
- 场景、能力、对象、Workspace 是否相互支持；
- 是否存在一个章节说自动执行、另一个章节又要求 Human 手工中转的冲突。

### 15.4 Reality Gate

- 每个主要能力是否能找到真实场景支撑；
- 是否引用真实 Project Facts；
- 是否混入当前不存在的 Candidate 能力；
- 首个 Slice 是否真的可以让用户使用。

### 15.5 Editorial Gate

- 是否存在大段通用宣传话术；
- 是否机械凑数量；
- 是否有重复章节；
- 是否用了太多抽象名词而缺少用户动作；
- 是否可以删除 20% 内容而不丢任何设计信息。如果可以，继续精简。

### 15.6 Actionability Gate

- UX 能否从文档继续设计页面；
- Architecture 能否明确知道下一步需要解决哪些问题；
- WBS 能否从设计拆出工作；
- Human 能否知道自己最终要验收什么。

---

## 16. Human Review 应该怎样组织

Human 不应该被要求逐页校对所有文字。

负责人提交设计时，应首先给 Human 一份短的 Review Summary：

- 我如何理解这个产品 / Feature；
- 我认为最重要的三个用户场景；
- 我做了哪些关键取舍；
- 当前明确不做什么；
- 有哪些真正需要 Human 决定的问题；
- 文档中最值得 Human 重点检查的章节。

Human 可以直接指出：

- “产品定位不对”；
- “场景漏了”；
- “这个边界不合理”；
- “我不是这个意思”；
- “这一项不用现在做”。

负责人收到反馈后应更新整个 Business Understanding Model，再重构受影响设计，而不是只修改 Human 点名的那一句话。

---

## 17. 需求增量进入以后怎样避免补丁式文档

每次 Human 新输入进入后，负责人执行一次 **Impact Reconciliation**。

至少判断：

- 是否改变 Product Intent；
- 是否改变 Persona / Responsibility；
- 是否改变某个核心 Scenario；
- 是否改变 Business Rule；
- 是否改变 Object Boundary；
- 是否改变 Scope / Non-goal；
- 是否改变 Acceptance；
- 是否改变当前 Slice；
- 是否使某个旧结论失效。

然后：

1. 删除失效内容；
2. 重写受影响章节；
3. 检查跨文档一致性；
4. 更新术语；
5. 更新 Review Summary。

不允许简单追加“补充说明 V2”“新增说明”“特别说明”长期堆积。

---

## 18. 负责人如何知道自己还没真正理解

出现以下信号时，应认为 Understanding 尚未完成：

- 设计只能复述 Human 原话，无法描述完整用户场景；
- 功能列表很多，但说不清谁在什么时候用；
- 需要频繁问 Human“下一步做什么”；
- Human 每次补充一句都会推翻大片设计；
- 同一个概念在不同文档中含义不同；
- Owner 无法自己判断普通边界问题；
- Acceptance 只能写成“功能正常”；
- 设计无法明确 Non-goals；
- Reference Project 一套进去就出现大量例外；
- 文档看起来完整，但无法拆出真实可用 Slice。

这些都不是“文档写得不够好”，而是业务理解模型还不稳定。

---

## 19. HyAgent 自身就是第一条递归验证场景

这套能力必须先用于 HyAgent 自己的设计。

当前 HyAgent Business Design 已经暴露过典型问题：

- 过早进入技术架构和技术选型；
- 把旧 ADS 迁移计划当成产品主线；
- 把 Candidate 的 Worker Loop 当成 Accepted 规范；
- 负责人按对话局部响应，没有先重构完整设计；
- 宣传图先于详细业务理解；
- 文档一度存在“概念很多，但 Human 仍需要不断纠偏”的问题。

这些事实不应被当作单次沟通失误，而应成为 HyAgent 的第一组产品设计 Evidence。

因此当前 Business Design V1 必须把“需求理解与设计综合”作为一级产品能力，并用本项目自身验证：

> Human 是否可以持续用自然语言表达需求，而 Owner 能够主动形成完整、系统、稳定的设计，而不是等待 Human 把每一章都讲出来。

---

## 20. 对 HyAgent 产品能力地图的修正

原有主闭环：

`Human Intent -> Owner Understanding -> Engineering Solution -> Task Breakdown -> Execution -> Review -> Human Acceptance`

需要把 Owner Understanding 展开为真实产品能力：

`Human Intent`

`-> Requirement Discovery`

`-> Business Understanding`

`-> Scenario Synthesis`

`-> Design Baseline`

`-> Engineering Goal / Solution`

`-> Task Breakdown`

`-> Execution`

`-> Review`

`-> Human Acceptance`

对于复杂产品/Feature，**Design Baseline 是 Task Breakdown 之前的正式业务事实**。

对于很小的 Task，可以压缩这些阶段，但不能取消责任：负责人仍然需要知道目标、Scope 和 Acceptance。

---

## 21. 对 Workspace 的要求

未来 Workspace 需要让负责人维护的不只是 Task，还应包括：

- Raw Human Intent；
- Current Understanding；
- Scenario Map；
- Facts / Assumptions / Decisions / Unknowns；
- Scope / Non-goals；
- Acceptance；
- Design Baseline；
- Design Review Feedback；
- Impact Reconciliation；
- 当前仍未解决的高影响问题。

Human 则主要看到：

- 原始需求；
- Owner 当前理解；
- 关键场景；
- 重要边界；
- 需要自己做的 Decision；
- 当前 Design Baseline。

Human 不需要看到 Owner 的所有中间推理过程。

---

## 22. 对后续 Architecture Design 的输入

Business Design Gate 通过后，技术架构必须回答：

- 如何长期保存原始 Human Intent 与当前 Design Baseline；
- 如何表示 Facts / Assumptions / Decisions / Unknowns 的来源和版本；
- 如何在新 Human Input 到来时做 Impact Reconciliation；
- 如何保持跨文档术语和业务对象一致；
- 如何把 Project Facts、Domain Knowledge 和历史 Decision 提供给 Owner；
- 如何让 Owner 能重新综合整体设计，而不是只生成增量文本；
- 如何支持 Design Baseline 版本、Review 和 Acceptance；
- 如何在不暴露私有推理过程的情况下保留工程 Decision Source；
- 如何把 Design Baseline 稳定传递给后续 Architecture / WBS / Execution；
- 如何用 HyAgent 自身和 Reference Project 建立 Requirement Understanding / Design Synthesis 的长期 Eval。

这些问题必须由业务目标反推技术方案，不能反过来因为某个模型或 Agent Framework 的能力限制而降低产品目标。
