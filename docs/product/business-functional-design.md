# HyAgent 业务功能设计 V1

> 状态：Business Design Draft  
> 关联：#14、#17、#19、#21  
> 本文只定义产品与业务设计。技术架构、技术选型、服务拆分和部署方式在 Business Design Gate 通过前不定稿。

![HyAgent 产品总览](../assets/marketing/hyagent-product-overview-v1.svg)

## 1. 产品定义

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

这里的“端到端”不是指从提示词到代码，而是从 Human 提出需求开始，一直覆盖到方案形成、任务分解、执行落地、验证、工程审查、返工、最终验收和经验沉淀。用户面对的是完整工程目标，HyAgent 负责把目标转化为可执行、可验证、可交付的工程工作。

HyAgent 的理想运行方式是：

> Human 讲述需求和功能；负责人理解需求并转化为工程方案，分解为任务并组织执行；执行者完成任务落地与验证；负责人审查实际效果并组织返工；当工程结果达到交付条件后，由 Human 对最终产品效果进行验收。

产品主链路为：

`Human Intent -> Owner Understanding -> Engineering Solution -> Task Breakdown -> Executor Delivery -> Owner Review -> Human Acceptance -> Experience`

这条链路是 HyAgent 的上位业务模型。Workspace、任务池、执行者、Review、Human Decision、知识和经验等功能，都必须说明自己在这条链路中承担什么职责。

---

## 2. 产品要解决的问题

专业软件工程的主要成本并不只发生在编码阶段。真实项目中，需求往往先以业务语言、现象描述或使用反馈出现，真正落地之前还要经历需求理解、代码和历史事实检索、方案选择、任务拆分、人员或 Agent 调度、构建测试、设备验证、Review、返工和验收。当前这些工作通常分散在聊天、Issue、代码仓库、CI、个人经验和临时脚本中。

HyAgent 重点解决以下问题。

### 2.1 Human 被迫承担过多工程中转工作

当前使用通用 Coding Agent 时，Human 经常需要自己完成任务拆解、告诉 Agent 下一步做什么、把一个 Agent 的输出转发给另一个 Agent、检查执行结果是否可信，再决定是否继续。Agent 能写代码，但 Human 仍承担了项目经理、技术负责人和 Reviewer's 工作。

HyAgent 要减少的是这部分中间成本。Human 应主要负责表达目标、处理真正需要人工判断的决策和最终验收，而不是持续充当流程驱动器。

### 2.2 需求和工程任务之间缺少稳定的负责人

一句“实现这个功能”通常不能直接交给执行者。需要有人判断真实目标、受影响范围、架构约束、验收条件、任务依赖和风险。如果这层责任缺失，执行者只能边猜边做，最终很容易出现“代码完成了，但产品没有做成”。

因此 HyAgent 把“负责人 Owner”定义为核心业务角色。负责人不是转发消息，而是对 Goal / Feature 的工程交付结果负责。

### 2.3 执行结果缺少统一的完成判断

执行者自报完成、测试通过、PR 合并都不能单独证明业务目标已经完成。HyAgent 需要把 Change、Validation、Evidence、Review 和 Acceptance 组织在同一任务事实中，由负责人判断工程上是否达到交付条件，再由 Human 判断最终产品效果是否满足真实需求。

### 2.4 专业领域经验难以长期复用

Qt、Rockchip、流媒体、嵌入式 Linux、Web 等领域有大量需要长期积累的方法、排障路径、工具使用和验证方式。如果每次任务都只依赖模型临时推理，这些经验无法形成稳定能力。

HyAgent 把 Domain、Scenario、Skill、Pattern、Validation Recipe、Failure Signature 和 Experience 作为可治理的工程资产，使专业能力可以跨任务、跨项目复用。

### 2.5 项目上下文反复重建

真实项目中的架构、模块、编译方式、设备环境、规则、历史 ADR、当前 Slice 和已知限制不应该每次通过长 Prompt 重建。HyAgent 需要形成长期 Project Intelligence，使负责人和执行者从项目事实出发工作。

---

## 3. 产品边界

HyAgent 不是通用聊天机器人，也不是把 IDE 加一个对话框。它的核心业务对象是 Project、Goal、Task、Execution、Change、Validation、Evidence、Review、Decision、Acceptance 和 Experience。

HyAgent 也不以维护一组固定“架构师 Agent / 开发 Agent / 测试 Agent”为产品模型。负责人和执行者是稳定业务责任角色，具体由哪个模型、Agent、Human 或自动化 Worker 承担，是后续运行时和项目配置问题。

HyAgent 不把以下能力作为产品成立的前提：

- Human 为每个执行步骤点击“继续”；
- Human 手工把结果从负责人转给执行者或反向转发；
- Agent 自行宣布 Goal 完成；
- 所有项目共享同一套固定流程；
- 所有知识都放在系统 Prompt 中；
- 所有工作都必须在线或依赖单一模型服务。

---

## 4. 核心责任角色

### 4.1 Human

Human 是业务意图和最终价值的责任主体。

Human 提供的信息通常包括：要解决的问题、需要实现的功能、使用背景、不能接受的结果、优先级和最终验收期望。Human 不要求先把需求翻译成技术 Task，产品应允许使用自然业务语言描述目标。

Human 在运行过程中主要出现在三个位置：

| 阶段 | Human 的责任 | 不应承担的工作 |
| --- | --- | --- |
| 需求开始 | 描述目标、背景、约束、验收期望 | 手工拆技术任务 |
| 中途决策 | 对范围、产品、架构风险、不可逆操作等真正决策做选择 | 对普通构建失败、补测试、常规返工逐项确认 |
| 最终验收 | 判断真实产品效果是否满足需求 | 替负责人做工程 Review |

### 4.2 负责人 Owner

负责人对一个 Goal、Feature 或 WorkItem 的端到端工程交付负责。它是 HyAgent 的核心责任角色。

负责人从 Human 的表达中形成工程上可执行的目标定义，并持续负责直到提交最终结果供 Human 验收。负责人必须掌握完整上下文，而不是只掌握自己刚刚生成的一段方案。

负责人至少承担以下责任：

1. 需求理解：确认 Human 真正要解决的问题，而不是只复述原话；
2. 范围确认：识别必须做、明确不做以及存在歧义的部分；
3. 工程方案：结合项目架构、领域能力和既有决策形成实现方案；
4. 验收定义：把 Human 的效果期望转换成可验证的工程条件；
5. 任务分解：把 Goal 拆成边界明确、可以独立执行和验收的 Task；
6. 任务组织：维护优先级、依赖、可执行条件和任务池；
7. 执行调度：根据任务需要匹配执行者，不把产品和架构决策下放给执行者；
8. 过程控制：识别阻塞、范围漂移、无效重试和冲突变更；
9. 工程 Review：检查真实 Change、Validation 和 Evidence，而不是接受执行者自报；
10. 返工：工程结果不满足要求时直接形成 REWORK，不要求 Human 充当中转；
11. 决策升级：只有现有事实无法解决的产品、范围、风险或不可逆问题才请求 Human Decision；
12. 交付汇总：把多个 Task 的结果组合成完整 Goal 的交付结果，并提交 Human 最终验收。

负责人不等于固定 Agent 实例，也不要求始终由同一个模型运行。业务上必须保证责任连续和事实连续。

### 4.3 执行者 Executor

执行者负责已经明确、已经授权的 Task。执行者可以是 Coding Agent、本地 Agent、测试 Worker、构建 Worker、设备 Worker、CI 自动化或其他专业执行单元。

执行者关注的是当前 Task，而不是整个产品路线。它应得到足够明确的 Goal、Scope、Constraints、Required Work、Validation 和 Evidence 要求，并在授权范围内连续完成实现和验证。

执行者可以在 Task 内处理普通可恢复问题，例如重新构建、补充测试、修正实现或根据明确规则重试。但执行者不得自行修改产品目标、扩大 Scope、改变架构方向或降低验收标准。

---

## 5. 产品主运行模型

### 5.1 从需求到工程目标

Human 的原始描述首先进入“需求理解”阶段。负责人需要区分三类信息：

- **Intent**：Human 真正想获得的结果；
- **Constraint**：不能破坏的边界，例如兼容性、数据安全、设备环境、发布时间；
- **Acceptance Expectation**：Human 如何判断结果是否可接受。

负责人据此形成 Engineering Goal。Engineering Goal 不是技术方案，也不是 Task 清单，而是对“要做成什么”的工程化描述。

一个合格的 Engineering Goal 应能够回答：

| 问题 | 说明 |
| --- | --- |
| 为什么做 | 对应哪个真实用户问题或产品目标 |
| 做到什么程度 | 最终可观察结果是什么 |
| 哪些范围属于本次工作 | 避免任务自然扩张 |
| 哪些范围明确不做 | 避免把长期优化混入当前 Goal |
| 有哪些必须遵守的约束 | 架构、兼容、安全、设备、发布等 |
| 如何判断工程上做成 | Owner Review 的工程条件 |
| Human 最终看什么 | 产品效果、使用方式、行为变化或真实运行结果 |

### 5.2 从工程目标到方案

负责人在形成方案之前应读取项目事实，包括当前架构、相关模块、既有 ADR、当前 Slice、可用领域能力、已知 Failure Signature 和验证方式。

工程方案要解释“准备怎么实现”和“为什么采用这个路径”，但不需要把所有机械步骤都提前展开。方案应保留足够的技术自由度，让执行者可以在 Task 内处理局部实现问题，同时固定关键架构边界和验收条件。

对于存在明显不同取舍的方案，负责人先根据已有项目原则和授权范围做选择。只有选择涉及业务范围变化、重大架构方向、较高不可逆风险或 Human 明确保留的权限时，才发起 Human Decision。

### 5.3 任务分解

Task 是负责人交给执行者的基本工作单元。Task 必须能够被独立理解、独立执行、独立验证，并明确自己如何服务当前 Goal。

任务分解遵守四个原则：

- 不以“文件数量”或“模块数量”作为分解依据，而以可交付结果和验证边界为依据；
- 一个 Task 的 Scope 要足够小，使执行者不会在任务中重新设计产品目标；
- 依赖必须显式表达，不能依赖 Human 记忆；
- 如果多个 Task 需要共同才能形成产品效果，负责人负责组合判断，不能因为所有 Task 都完成就自动宣布 Goal 完成。

Task 与当前产品 Slice 的关系至少分为：`slice-critical`、`hard-prerequisite`、`slice-supporting`、`future-slice`、`architecture-only`。这用于帮助负责人看清当前工作是否真正服务可用版本，而不是让系统机械计算优先级。

### 5.4 任务池

任务池是负责人已经理解和组织过的工作集合，不是“所有未关闭 Issue 的集合”。

一个 Task 进入可执行状态之前，业务上至少要具备：

- Goal 与 Scope 已明确；
- 依赖已经满足或被明确允许并行；
- 当前版本确实需要执行该 Task；
- 执行者拥有完成 Task 所需的上下文和权限；
- Validation 和 Evidence 要求可执行；
- 不存在尚未解决的 Human Decision；
- 不存在会造成冲突的并行写入或互斥工作。

未来 Executor 可以机械消费“负责人已准入”的任务池，但 Executor 不能通过扫描全部 backlog 自行形成产品优先级。

### 5.5 执行

执行阶段关注“把 Task 做出来”。执行者按照任务边界完成实现、配置、测试、构建、调试、部署或设备操作，并产生结构化结果。

一个 Execution 至少应保留：

- 执行的 Task；
- 使用的项目基线；
- 实际执行者与执行环境；
- 实际变更；
- 实际运行的 Validation；
- 关键失败和重试；
- Evidence；
- 偏离原计划的地方；
- 当前结果状态。

这些事实属于项目工作记录，不应只存在于聊天历史中。

### 5.6 负责人 Review 与 REWORK

执行者返回结果后，负责人必须基于真实 Change、Validation 和 Evidence 进行工程 Review。

Review 至少检查：

| 检查项 | 负责人要回答的问题 |
| --- | --- |
| Goal 对齐 | 结果是否真的服务当前目标 |
| Scope | 是否存在范围漂移或遗漏 |
| 实现质量 | 方案是否按预期落地，有无明显结构问题 |
| Validation | 要求的验证是否真正执行 |
| Evidence | 证据是否足以支持结论 |
| 回归风险 | 是否引入未处理的兼容或行为变化 |
| 项目规则 | 是否违反现有架构、规范、安全和发布规则 |
| 组合效果 | 多个 Task 合起来是否形成预期 Feature / Goal |

如果不满足要求，负责人直接形成 REWORK，并把原因转化为下一轮明确工作。REWORK 是正常工程流程，不需要 Human 再次批准。

### 5.7 Human Decision

Human Decision 只用于负责人无法在现有授权、事实和规则内自行做出的决定，例如：

- 需求存在会改变产品行为的关键歧义；
- 范围需要实质扩大或缩小；
- 两种架构方案涉及明显不同的长期成本，需要 Human 选择；
- 操作具有高风险或不可逆影响；
- 现有验收目标相互冲突；
- 优先级冲突无法由当前产品 Slice 和既有规则推导。

普通构建失败、补测试、重新实现、局部代码 Review、已定义规则下的重试都不属于 Human Decision。

### 5.8 Human 最终验收

Owner Engineering Review 通过后，系统向 Human 展示完整 Goal 的结果，而不是一堆 Task 状态。

Human 最终验收关注：

- 功能是不是最初真正想要的；
- 使用方式是否合理；
- 实际产品效果是否达到预期；
- 已知限制是否可接受；
- 是否可以投入真实使用。

如果 Human 不接受，流程回到负责人重新理解和调整方案。此时不是简单把 Human 的反馈原样转发给 Executor。

---

## 6. 业务对象模型

HyAgent 的业务对象必须能完整承载上述主流程。

| 对象 | 业务定义 | 主要责任主体 |
| --- | --- | --- |
| Organization | 组织级项目、成员、能力与治理边界 | Human / Admin |
| Project | 一组持续演进的工程目标、代码、环境和事实的业务边界 | Owner |
| Project Profile | 项目长期事实、规则、架构、验证方式、环境与限制的结构化描述 | Owner / Maintainer |
| Slice | 当前阶段准备交付给真实用户的可用产品结果 | Human / Owner |
| Goal / Feature | Human 期望完成的完整结果 | Human / Owner |
| Task | 为完成 Goal 而定义的可执行工作单元 | Owner |
| Execution | 某个 Task 的一次实际执行尝试 | Executor |
| Change | Execution 产生的工程变更集合 | Executor |
| Validation | 对目标、Change 或行为进行验证的活动 | Executor / Owner |
| Evidence | 支持某个判断的事实记录 | Executor / System |
| Review | 负责人对方案、变更、验证和结果的工程判断 | Owner |
| Decision | 需要明确责任主体做选择的事项 | Owner / Human |
| Acceptance | 对结果是否满足当前层级验收要求的确认 | Owner / Human |
| Domain | 专业工程领域的长期能力边界 | Platform / Domain Maintainer |
| Scenario | 某领域中的具体工程工作情境 | Platform / Domain Maintainer |
| Skill | 可复用、可验证的工程方法或操作能力 | Domain Maintainer |
| Pattern | 经多次验证稳定有效的解决模式 | Domain Maintainer |
| Validation Recipe | 可复用的验证方法 | Domain Maintainer |
| Failure Signature | 已知失败模式及其识别、验证和处理经验 | Domain Maintainer |
| Experience | 从真实任务提炼并经过验证治理的经验资产 | Owner / Domain Maintainer |

必须长期保持以下边界：Project 不等于 Repository；Goal 不等于 Task；Task 不等于 Execution；Execution 不等于 Executor；Change 不等于 Change Request；Validation 不等于 Evidence；Review 不等于 Human Acceptance；Merge 不等于 Goal 完成；Skill 不等于 Prompt；Experience 不等于聊天记录。

---

## 7. Domain × Scenario × Project × Task

`Domain × Scenario × Project × Task` 是 HyAgent 组织专业能力的业务模型，不是技术路由表达式。

四个维度分别回答：

- **Domain**：这项工作属于哪些专业技术领域；
- **Scenario**：当前属于什么具体工程情境；
- **Project**：本项目有哪些独有事实、架构和约束；
- **Task**：本次具体要做成什么。

例如：

`Qt + Rockchip + Embedded Debugging + 某 RK3588 项目 + 修复 QML 视频运行一段时间后花屏`

系统需要组合 Qt 渲染、多媒体、Rockchip 平台、嵌入式调试相关知识，同时严格遵守该项目的实际代码结构、构建方式、设备环境和验收标准。能力组合的结果应该服务当前 Task，而不是创建一个长期固定的“高级 Qt Agent”。

---

## 8. Project Intelligence

Project Intelligence 负责建立项目长期事实，使每个新 Goal 不需要从零认识项目。

项目事实至少包括：

- 项目定位、用户与当前产品 Slice；
- 仓库及资产范围；
- 系统架构与关键模块；
- 关键 ADR 和历史决策；
- 构建、测试、打包、部署方式；
- 运行环境、设备和外部系统；
- 编码、Review、发布和安全规则；
- 当前已启用 Domain、Scenario 和 Skill；
- 已知 Failure Signature；
- 最近的重要变更、风险和限制。

项目事实必须可追溯到来源。对负责人来说，“知道项目是什么”比“知道上一段聊天说过什么”更重要。

---

## 9. Knowledge & Experience

HyAgent 的专业能力不是单次模型输出，而是长期工程资产。

### 9.1 Skill

Skill 描述一个可以复用并验证的工程能力，例如 Qt QML import 排障、CMake 链接依赖分析、Rockchip MPP 解码诊断。Skill 需要说明适用范围、输入、执行方法、所需工具、Validation、Evidence 和已知失败，不应只是自然语言提示词。

### 9.2 Failure Signature

Failure Signature 用于记录“什么现象通常意味着什么问题、如何验证、哪些处理方式已经证明有效”。例如某类运行一段时间后的花屏问题，如果已经在真实项目中定位过，下一次应优先复用已验证诊断路径，而不是重新发散猜测。

### 9.3 Experience

一次任务成功只能证明“这个方法在当前上下文有效”，不能直接成为组织级最佳实践。

经验生命周期仍采用：

`LOCAL -> CANDIDATE -> ACCEPTED -> DEPRECATED`

并保留 `REJECTED`。晋升需要 Replay、再次使用或跨项目验证。

---

## 10. Engineering Workspace 的业务职责

Workspace 是 HyAgent 的主要产品入口。它不能以聊天会话作为一级信息架构，而要围绕真实项目和工程目标组织信息。

### 10.1 Human 视角

Human 进入系统后首先关心：

- 当前项目和版本正在交付什么；
- 我提出的 Goal 被负责人如何理解；
- 当前整体进度是否正常；
- 是否真的有需要我做的 Decision；
- 当前最终效果是什么；
- 是否可以验收。

Human 不应该被默认暴露大量执行日志和每个 Task 的机械状态，除非主动展开。

### 10.2 Owner 视角

负责人需要看到：

- Goal、Scope、Constraints、Acceptance；
- 当前工程方案；
- Task Breakdown 与依赖；
- 任务池和当前可执行工作；
- Executor 与 Execution 状态；
- Change、Validation、Evidence；
- Review 和 REWORK；
- 风险、Decision 和阻塞；
- 最终 Delivery Summary。

### 10.3 Executor 视角

执行者只需要当前被授权工作所需的内容：

- 当前 Task；
- Scope 和禁止范围；
- 必需项目上下文；
- 相关 Domain / Scenario / Skill；
- Validation；
- Evidence 要求；
- 当前工作基线和允许的操作边界。

三个视角共享同一套事实，不建立三套任务系统。

---

## 11. 主要业务场景

### 11.1 功能开发

Human 用业务语言提出功能需求。负责人先理解目标并说明准备如何落地，在项目事实基础上形成方案和任务分解。多个执行者可以分别完成界面、后端、测试或设备侧工作。负责人汇总结果进行工程 Review，确认整体 Feature 可供 Human 体验。Human 最终从真实功能效果做验收。

### 11.2 Bug 修复

Human 可以只描述现象。负责人首先明确复现条件和影响范围，再组织诊断。执行者按最小验证路径排除假设，定位原因并修复。负责人要求回归验证和证据，并确认修复没有把问题转移到其他环境。Human 最终确认原问题在真实使用中消失。

### 11.3 复杂工程诊断

适用于嵌入式设备、性能退化、视频链路、跨平台和依赖问题。负责人控制诊断方向，防止执行者无限发散。每个主要假设都要对应验证；被排除的路径保留为执行事实。最终有效方法可以进入 Failure Signature 或 Validation Recipe 候选。

### 11.4 跨平台 / 多环境适配

负责人定义多个目标环境的共同验收条件和允许差异。执行者分别完成环境验证。负责人判断哪些差异属于平台适配、哪些说明架构仍存在耦合，不能只看到“某个平台编译通过”就宣布适配完成。

### 11.5 版本交付

一个 Slice 的 Task 全部完成，不等于版本完成。负责人必须验证端到端用户场景，确认当前版本真正可用，再提交 Human 做实际使用验收。真实使用反馈将成为下一 Slice 的输入。

---

## 12. 自动化与 Human 边界

HyAgent 希望提高自动化程度，但自动化不能以模糊责任为代价。

以下事项可以随着产品成熟逐步自动化：项目上下文收集、相关 Skill 选择、Task 调度、执行、构建测试、Evidence 收集、普通 REWORK、经验候选生成。

以下责任始终需要明确主体：Goal 的产品意义、架构重大取舍、高风险不可逆操作、工程结果 Review、最终产品验收。

“自动化程度高”不等于“没有负责人”。相反，自动执行越多，负责人越需要有清晰的目标、边界和 Review 责任。

---

## 13. 产品版本与垂直切片

HyAgent 的系统设计面向最终形态，但实现必须采用垂直切片。每一阶段都要让真实用户完成一个真实 Goal，而不是只交付内部模块。

### Slice 0：单项目 Human → Owner → Executor → Human 闭环

首个可用版本只验证最核心的产品假设：Human 能提出真实需求，负责人能理解并形成方案和 Task，执行者能完成真实项目修改和验证，负责人能够 Review 和自动组织 REWORK，Human 能看到完整产品结果并完成最终验收。

这个 Slice 不要求复杂的自动任务池、自动经验晋升、多租户或大规模分布式执行。只要闭环真实、可重复、可审查，就是有效产品。

### Slice 1：多任务 / 多执行者协作

在 Slice 0 被真实使用证明后，再加入任务池、多 Executor 并行、依赖和冲突控制，使一个较复杂 Feature 可以由多个执行单元协作完成，负责人仍对整体结果负责。

### Slice 2：领域能力复用

引入至少一个真实 Domain Pack 和稳定 Skills，使同类工程任务明显减少上下文准备和重复试错。

### Slice 3：跨项目复用

让 Huayan、HyRemoteView 等不同项目共享通用 Domain/Skill/Experience，而项目差异通过 Project Intelligence 表达，验证 HyAgent 不是单项目脚手架。

后续 Slice 是否继续扩展到自动经验晋升、更多 Provider、更复杂调度或企业能力，由实际使用数据决定，不提前锁死顺序。

---

## 14. 业务指标

HyAgent 的核心指标应反映“从需求到可验收结果”的质量，而不是单纯统计生成代码量或 Agent 调用次数。

| 指标 | 业务意义 |
| --- | --- |
| Requirement Understanding Rework | 负责人第一次理解偏差导致重新设计的比例 |
| First-pass Engineering Review Rate | Executor 结果第一次通过 Owner Review 的比例 |
| Human Final Acceptance Rate | Owner 提交给 Human 后第一次通过最终验收的比例 |
| Human Interruption Rate | 执行过程中需要 Human 介入的频率 |
| Unnecessary Human Escalation Rate | 本可由既定规则解决却错误打断 Human 的比例 |
| Rework Rounds | 一个 Task / Goal 平均返工轮次 |
| Scope Drift Rate | 执行结果超出或偏离既定 Scope 的比例 |
| Evidence Completeness | Review 所需证据是否完整 |
| Time to Usable Result | 从 Human 提出 Goal 到出现可实际使用结果的时间 |
| Skill Reuse Rate | 已验证 Skill 在相似任务中的复用情况 |
| Experience Promotion Success | Experience Candidate 经 Replay 后晋升的比例 |
| Repeat Usage | 用户是否愿意再次使用同一闭环完成下一个真实 Goal |

其中最重要的不是“Agent 做了多少步骤”，而是 Human 是否更少被打断、负责人是否能够稳定把目标做成、真实用户是否愿意继续使用。

---

## 15. 业务设计对后续技术架构提出的要求

本节不做技术选型，只记录业务设计已经明确要求技术架构必须支持的能力。

后续 Architecture Design 至少要回答：

1. 如何让 Human、负责人和执行者共享同一事实，而不是依赖聊天传递；
2. 如何保证负责人责任连续，即使底层模型或 Agent 实例发生切换；
3. 如何表达 Goal、Task、Execution、Review、Acceptance 的独立生命周期；
4. 如何支持任务池、多 Executor 和互斥工作而不让 Executor 自行决定产品优先级；
5. 如何让 Project Intelligence、Domain、Skill 和 Experience 可版本化、可追溯、可组合；
6. 如何让高风险 mutation 受授权和策略约束；
7. 如何收集真实 Validation 和 Evidence，而不是只接收执行者文字声明；
8. 如何支持本地源码、设备和企业内网环境；
9. 如何让不同 Provider 和模型可替换而不改变产品业务语义；
10. 如何支持从单机可用版本逐步演进到团队和企业部署，而不破坏核心业务模型。

这些问题将作为 Business Design Gate 通过后的 Architecture Requirements 输入。任何技术方案都必须回到这些业务要求说明其必要性。

---

## 16. Business Design Gate

Business Design V1 只有在以下事实成立后才进入技术架构阶段：

- 产品定位与 Human → Owner → Executor → Owner → Human 主闭环一致；
- 负责人和执行者的责任边界可以覆盖实际工程工作；
- Goal、Task、Execution、Review、Acceptance 等业务对象边界稳定；
- Human Decision 不再被当作普通流程步骤；
- Workspace 能分别支撑 Human、Owner、Executor 三种视角且共享同一事实；
- 至少通过 Huayan、HyRemoteView 两个真实项目 walkthrough；
- Slice 0 可以明确描述真实用户从入口到最终验收的完整路径；
- 业务设计能够直接推导 Architecture Requirements；
- Human Owner 对产品定位和业务功能完成最终 Business Design Gate。
