# HyAgent 产品设计文档 V1

> 文档状态：产品设计整合稿 / REWORK  
> 当前阶段：产品与业务设计  
> 技术架构与技术选型：HOLD  
> 适用对象：Human、产品负责人、技术负责人、后续 UX/架构设计人员  
> 说明：本文是 HyAgent 当前唯一产品设计主文档。专项文档用于展开细节，不得形成第二套产品定义。产品设计 Gate 通过前，不进入技术架构定稿和大规模 ADS/Huayan 迁移。

![HyAgent 产品总览](../assets/marketing/hyagent-product-overview-v1.svg)

![从一句需求到可验收产品结果](../assets/marketing/hyagent-demand-to-delivery-v1.svg)

---

## 1. 产品定位

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

它解决的不是“让模型多写一些代码”，而是软件工程中更完整的问题：

> Human 用业务语言描述自己真正想要的功能、问题和结果；HyAgent 负责人理解需求、补全场景、形成设计和工程方案，把工作拆成可以可靠执行的任务；执行者完成具体落地和验证；负责人基于真实证据审查结果并组织返工；最后 Human 面对完整产品结果进行验收。

HyAgent 的理想主闭环是：

`Human 提出需求 → HyAgent 负责人系统理解 → 形成设计基线与工程方案 → 分解和组织任务 → 执行者落地 → 负责人审查与返工 → 形成 Delivery → Human 最终验收 → 经验沉淀`

Human 不再承担普通任务调度、消息搬运、低价值确认和结果整合工作。

---

## 2. 产品为什么存在

### 2.1 当前软件工程真正浪费时间的地方

即使已经使用 Coding Agent、IDE Copilot、CI 和自动化测试，一个中等以上复杂度的 Feature、Bug 或系统问题仍然需要 Human 做大量中间工作：

- 反复解释产品背景、项目现状和约束；
- 把业务语言翻译成技术任务；
- 告诉 Agent 下一步做什么；
- 在多个 Agent、工程师、CI、设备和仓库之间搬运消息；
- 判断执行者自报“完成”是否可信；
- 测试失败后人工决定是否继续；
- 手工整合多个 Task 的结果；
- 最后才发现“代码都完成了，但产品不是自己要的”。

这些问题的本质不是代码生成速度，而是**需求理解、设计、责任、执行、事实、审查和验收之间没有形成稳定的产品闭环**。

### 2.2 HyAgent 与通用 Coding Agent 的差异

通用 Coding Agent 解决“如何完成一个给定开发任务”非常有效，但通常不会长期负责：

- 当前产品真正要解决什么；
- 多轮 Human 输入如何综合成一套当前有效设计；
- 哪些项目事实是 Accepted，哪些只是 Candidate；
- 任务是否越权、结果是否有可靠 Evidence；
- 多个任务合起来是否真的完成用户场景；
- 哪些专业领域经验值得复用；
- Human 最终应该验收什么。

HyAgent 的产品目标因此不是“更强的通用 Agent”，而是**把正确的事情理解清楚、设计清楚、组织落地，并让交付结果可信且可验收**。

---

## 3. HyAgent 与 ADS 的关系

ADS 与 HyAgent 的目标并不冲突。ADS 是 HyAgent 工程治理内核的前身、设计遗产和真实实验场。

ADS 已经通过 Huayan 和 Self-Hosting 实际运行验证了很多关键原则：

- Human / 负责人 / 执行者责任分离；
- Authority 与 Capability 分离；
- Goal / Task / Execution 不能混为一体；
- Result 不等于 Acceptance；
- Machine Validation 不等于 Semantic Review；
- 执行者自报不能替代 Evidence；
- `PASS / REWORK / HUMAN_DECISION` 作为稳定顶层 Gate；
- Accepted / Candidate / Superseded 必须区分；
- Provider-neutral 工程语义；
- Project Profile；
- Knowledge / Skill / Experience 生命周期；
- fail-closed、安全写入边界和公平失败归因；
- 垂直切片和真实使用驱动。

ADS 当前暴露的主要问题不是这些目标错误，而是技术承载方式不足：Contract、Authority、Result 和部分治理事实曾高度依赖 Chat、Issue、人工转发和执行纪律；仓库本地发现、机器强制、可信 telemetry 和负责人连续性仍不够成熟。

因此 HyAgent 对 ADS 的处理原则是：

> **继承 ADS 已验证的治理语义和工程经验，把 ADS 保留为 HyAgent 内部工程治理内核；重新设计需求理解、负责人能力、领域解决方案、上下文、执行组织、Human Workspace 和机器化承载。**

产品关系稳定为：

`HyAgent = Human 产品体验 + 负责人能力 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

ADS 不再作为与 HyAgent 并列的完整对外产品。

---

## 4. 产品用户与责任角色

HyAgent 必须区分“组织中的用户身份”和“一个具体 Goal 中承担的交付责任”。

### 4.1 主要用户

**产品 / 项目负责人**：关心产品方向、当前版本是否真正可用、哪些问题需要自己判断、完整 Goal 是否值得验收。

**技术 / 架构负责人**：关心需求的工程理解、方案是否破坏系统一致性、关键技术边界、架构类 Decision 和长期质量。

**一线工程师**：关心当前 Task 要做什么、范围是否清楚、怎样验证、失败原因是什么、什么时候需要人工接管。

**领域能力维护者**：关心某个专业领域的 Skill、Pattern、Validation Recipe、Failure Signature 是否准确、可复用、适用于哪些版本和项目。

**平台管理员**：关心组织、项目、Provider、Tool、Worker、权限、安全、审计和平台运行状态。

### 4.2 三类交付责任

#### Human

Human 对“为什么做”和“最终结果是否有价值”负责。

Human 主要负责：

- 描述问题、需求、目标和期望；
- 给出重要约束和不能接受的结果；
- 处理真正改变产品价值、范围、架构方向、高风险边界或最终验收标准的 Decision；
- 对最终真实产品效果验收。

Human 不负责：

- 手工拆技术 Task；
- 在负责人和执行者之间转发消息；
- 对普通构建失败、补测试、局部返工逐项确认；
- 替负责人做工程 Review；
- 自己汇总多个 Task 才知道产品到底做成了什么。

#### 负责人（Owner）

负责人对完整工程目标的端到端交付负责，是 HyAgent 的核心责任主体。

负责人承担四类责任：

- **业务理解责任**：理解 Human 的真实目标，识别用户、现状、目标状态、场景、规则、边界、异常和验收；
- **设计责任**：维护当前 Design Baseline，对设计完整性、一致性和可追溯性负责；
- **交付责任**：形成工程方案、分解任务、管理依赖和优先级、选择执行者、组织普通 REWORK；
- **审查责任**：基于真实 Change、Validation 和 Evidence 审查完整用户场景，形成工程验收后再提交 Human。

负责人可以自己执行简单 Task，也可以委派多个执行者，但 Goal 责任不能一起委派掉。

#### 执行者（Executor）

执行者只负责已经明确、已经授权的具体 Task。

执行者可以是 Human 工程师、Coding Agent、本地 Agent、CI、测试 Worker、Build Worker、设备 Worker 等。

执行者负责在授权范围内完成实现、调试、构建、测试、验证或设备操作，并返回真实 Evidence；不自行改变 Goal、扩大范围、修改验收标准或宣布完整 Goal 已完成。

---

## 5. HyAgent 负责人能力

如果“负责人”只是一种抽象责任角色，而 Human 仍然必须自己承担需求理解、设计综合、Task Breakdown 和结果整合，那么 HyAgent 会退化成一个工程治理平台。

因此 HyAgent 必须把**持续负责人能力**作为产品核心能力。

### 5.1 默认理想体验

对于普通软件工程 Goal，默认由 HyAgent 提供负责人能力，Human 保留关键 Decision 和最终产品验收权。

典型过程：

1. Human 选择项目并描述需求；
2. HyAgent 创建 Goal；
3. HyAgent 负责人读取当前有效的项目事实和设计；
4. 综合需求、场景、规则、边界和验收；
5. 形成 Design Baseline；
6. 只有高影响问题才请求 Human Decision；
7. 形成工程方案和 Task；
8. 组织执行者连续工作；
9. 基于 Evidence Review / REWORK；
10. 形成 Delivery；
11. Human 最终验收。

### 5.2 负责人能力不是固定 Agent 人格

需要明确区分：

- **Owner Responsibility**：稳定责任；
- **HyAgent Owner Capability**：产品提供的负责人能力；
- **具体 Agent / Model / Session**：运行载体。

具体模型、会话和执行位置不能天然产生 Owner Authority。

### 5.3 Human 也可以担任 Owner

以下情况可以由 Human / 工程师担任负责人：

- 组织规定某类任务必须人工负责；
- 当前领域能力尚不足；
- Goal 极小，人工直接负责更简单；
- 高风险项目处于试运行阶段；
- 技术负责人希望保持直接设计控制。

即使 Human 是 Owner，HyAgent 仍应提供需求整理、项目事实、Task Contract、Evidence、Review 和 Delivery 支持。

### 5.4 负责人连续性

负责人不是一个聊天会话。

具体 Agent、模型、Session 或人员变化后，新的负责人必须能够恢复：

- 原始 Human Intent；
- 当前整体理解；
- 当前 Design Baseline；
- 关键 Decision；
- 当前工程方案；
- Task / Execution / Review；
- 风险和未知；
- Delivery 状态；
- Human Acceptance 期望。

负责人连续性必须建立在项目事实之上，而不是上一轮自由文本总结。

---

## 6. 需求理解与设计综合

这是 HyAgent 区别于普通 Coding Agent 的第一核心能力。

Human 的需求天然是持续、零散、上下文相关的。它可能来自一句话、一张截图、一个现场现象、对旧方案的不满意、对术语的纠正，甚至一句“这个不是我要的”。

因此不能采用：

`Human 说一点 → 负责人理解一点 → 文档补一点`

而应采用：

`需求证据 → 整体业务理解 → 用户场景综合 → Design Baseline → 按影响决定是否需要 Human Decision → 工程方案`

### 6.1 Conversation 是证据，不是需求模型

聊天记录只是需求证据之一。

需求证据还包括：

- Human 明确要求和纠正；
- 真实使用反馈；
- 项目事实；
- 已接受设计和 ADR；
- 已有产品和代码行为；
- 运行数据与 Validation；
- 负责人推断；
- 待验证假设。

这些来源不能混为一谈。Human 已明确的事实不能被负责人推断覆盖；负责人推断也不能伪装成 Human 已确认事实。

### 6.2 整体业务理解

负责人持续维护的当前理解至少回答：

| 主题 | 必须回答的问题 |
| --- | --- |
| 产品意图 | 最终想改变什么，为什么值得做 |
| 目标用户 | 谁真正使用，谁受影响，谁验收 |
| 当前状态 | 用户现在怎样工作，痛点发生在哪里 |
| 目标状态 | 做完以后用户怎样工作 |
| 场景入口 | 什么事件触发，从哪里进入 |
| 端到端场景 | 从开始到完成经历哪些阶段 |
| 业务对象 | 有哪些稳定对象和关系 |
| 业务规则 | 哪些条件、权限、顺序和约束必须成立 |
| 异常 | 正常路径失败时怎么办 |
| 当前范围 | 当前阶段做什么、不做什么 |
| 依赖 | 依赖哪些已有能力、项目事实和外部系统 |
| 兼容 | 旧数据、旧项目、版本演进怎样处理 |
| 验收 | 负责人和 Human 分别怎样判断完成 |
| 风险 / 未知 | 哪些事实仍不确定，哪些假设可能改变设计 |

Human 不需要填写一张完整问卷。负责人应优先利用当前事实和专业能力推导，只把高影响未知项升级 Human。

### 6.3 四层需求理解

一个需求至少经过四层分析：

1. **字面需求**：Human 直接说了什么；
2. **真实问题**：为什么 Human 会提出这个需求；
3. **目标工作方式**：做成以后用户怎样完成完整场景；
4. **系统性影响**：它会影响哪些对象、规则、页面、生命周期、兼容、异常和验收。

只有完成第四层，才允许形成稳定设计。

### 6.4 主动发现未表达维度

负责人需要主动检查 Human 没有逐条说明、但成熟设计必须考虑的维度。

不同 Goal 类型的重点不同：

- **新功能**：首次使用、继续使用、编辑、删除、撤销、异常、兼容、自定义、验收；
- **Bug / 诊断**：复现条件、影响范围、假设、Evidence、排除路径、修复回归、长稳；
- **迁移 / 兼容**：来源、目标、差异、旧行为、数据、回滚、兼容矩阵；
- **多平台 / 多设备**：能力差异、依赖、环境、验证矩阵；
- **系统级产品设计**：用户、场景、对象、规则、生命周期、权限、边界、阶段价值。

这不是统一问卷，而是结合 Domain / Scenario 的设计检查。

### 6.5 新输入必须触发影响协调

Human 新增一句话后，负责人先判断它影响哪些主题。

如果它改变产品定位、场景、规则、对象、范围、验收、Workspace 或当前 Slice，就重写受影响内容并让旧结论失效。

不允许通过“补充说明 1 / 补充说明 2 / V1.1”长期堆叠互相冲突的设计。

---

## 7. 需求与设计工作区

Requirement Understanding 不能只存在于负责人脑内或 Markdown 文档中。它必须成为 Goal Workspace 的一级产品工作面。

### 7.1 需求证据

保存“为什么会得到当前设计”的原始证据，并区分：

- Human 明确要求；
- Human 纠正；
- Project Fact；
- Accepted Design；
- Owner inference；
- Assumption；
- Unknown。

每条证据至少要有来源、时间、有效状态和关联设计主题。

### 7.2 当前整体理解

面向负责人维护：产品意图、目标用户、当前/目标状态、核心痛点、范围、非目标、依赖、兼容、验收、风险和未知。

面向 Human 则呈现为清楚的：

- 我最初提出了什么；
- HyAgent 当前怎样理解；
- 当前最重要的用户场景；
- 当前做什么、不做什么；
- 最终怎样验收。

### 7.3 场景工作台

负责人把抽象需求变成真实用户场景或诊断模型。

Feature 关注用户旅程、首次使用、编辑、异常、兼容和验收；Bug / 诊断关注现象、假设、Evidence、排除结果、修复和长稳；迁移关注来源、目标、差异、数据、回滚和兼容。

产品不能强迫所有 Goal 使用同一个 PRD 模板。

### 7.4 假设、未知与 Decision

必须区分：

- 已确认事实；
- 可继续推进的低风险假设；
- 需要验证的未知；
- 真正需要 Human 的 Decision。

“负责人不确定”本身不是打断 Human 的理由。

### 7.5 Design Baseline

Design Baseline 是当前可用于工程方案的有效设计事实，至少包含：

- 当前整体理解；
- 核心场景；
- 规则与边界；
- 关键对象；
- 当前范围和非目标；
- 验收；
- Decision；
- 风险和未知；
- 对工程方案的约束。

### 7.6 影响协调

Human 新输入进入后，产品需要让负责人明确：

- 新输入影响什么；
- 与哪些当前事实冲突；
- 哪些场景和规则变化；
- 哪些旧结论失效；
- 范围 / 验收是否变化；
- 是否需要 Human Decision；
- 是否需要新的 Design Baseline。

### 7.7 何时可以进入工程方案

不要求所有未知项消失，但至少要满足：

- 真实目标清楚；
- 目标用户清楚；
- 核心端到端场景成立；
- 当前范围和非目标清楚；
- 关键规则和高风险边界清楚；
- 工程验收与 Human 产品验收可判断；
- 剩余未知项不会让当前工程方向失去意义，或已有明确验证任务。

---

## 8. 从需求到最终验收的产品运行模型

### 阶段 A：需求进入

Human 使用自然语言、文件、截图、Issue、已有项目事实或运行反馈描述需求。

产品先形成可追溯需求证据，不立即生成 Task。

### 阶段 B：负责人理解与设计

负责人：

- fresh-read 当前有效事实；
- 理解真实目标；
- 描绘核心场景；
- 明确规则、范围、非目标和验收；
- 识别假设、风险与真正 Human Decision；
- 形成 Design Baseline。

低风险细化继续推进，不要求 Human 逐版审批。

### 阶段 C：工程方案

负责人根据 Design Baseline 形成工程方案，说明：

- 要改变哪些已有能力；
- 复用什么；
- 新增什么；
- 主要风险；
- 怎样验证；
- 怎样保护已有场景和兼容。

### 阶段 D：任务分解

Task 不按文件数量机械拆分，而按可独立交付、可独立验证的工程结果拆分。

每个 Task 进入执行前至少明确：

- 所属 Goal；
- 范围与禁止范围；
- 依赖；
- Baseline；
- Required Work；
- Validation；
- Evidence；
- Stop Conditions；
- Owner；
- Executor；
- 与当前 Slice 的关系。

### 阶段 E：执行者落地

执行者在授权边界内持续执行。普通失败优先修复、重试或返回负责人，不直接升级 Human。

### 阶段 F：Validation 与 Evidence

执行结果必须伴随可验证 Evidence，例如：

- commit / diff；
- build / test；
- runtime / device result；
- screenshot / recording；
- provider readback；
- structured result；
- Human observation。

Evidence 必须保留来源。Agent 总结只能解释 Evidence，不能替代 Evidence。

### 阶段 G：负责人 Review / REWORK

负责人检查：

- 是否符合当前 Design Baseline；
- 范围是否正确；
- Validation 是否充分；
- Evidence 是否可信；
- 是否存在回归；
- 是否符合项目架构；
- 完整用户场景是否成立；
- 是否需要 REWORK；
- 是否出现真正 Human Decision。

普通 REWORK 在负责人和执行者之间闭环。

### 阶段 H：形成 Delivery

负责人把多个 Task、Execution、Validation、Review 和 Evidence 整理成 Human 可以直接理解和体验的完整交付结果。

### 阶段 I：Human Product Acceptance

Human 面对真实功能、应用、设备、Demo、诊断结论或设计成果进行验收。

PR merged、Task closed、Build PASS 都不能替代 Human 最终验收。

### 阶段 J：经验沉淀

任务过程中的 Skill、Pattern、Validation Recipe、Failure Signature 和经验先形成 Candidate，经 Replay / 再验证后才可能晋升为长期资产。

---

## 9. 核心业务对象

HyAgent 的产品对象必须围绕完整工程交付组织，而不是围绕聊天消息组织。

| 对象 | 作用 |
| --- | --- |
| Project | 一个长期产品 / 工程项目，不等于单一 Repository |
| Product Slice | 当前阶段用户真正可以得到的完整价值 |
| Goal | Human 最终关心和验收的完整结果 |
| Requirement Evidence | Human / Project / Runtime 等来源的需求证据 |
| Design Baseline | 当前已综合形成的有效产品 / Feature / 问题设计事实 |
| Decision | 影响产品、范围、架构、风险或验收的重要决定 |
| Task | 负责人分解出的可执行工程单元 |
| Execution | Task 的一次实际执行尝试 |
| Change | 实际发生的工程变更 |
| Validation | 对结果进行验证的过程 |
| Evidence | 可供 Review / Acceptance 判断的真实证据 |
| Review | 负责人对执行结果和 Goal 状态的工程判断 |
| Delivery | 一个 Goal 提交 Human 验收时的完整交付视图 |
| Acceptance | 对结果是否达到相应交付条件的确认 |
| Domain | 长期稳定的专业工程领域 |
| Scenario | 具体工程情境 |
| Skill | 可复用、可验证、带适用范围的专业工程能力 |
| Pattern | 已多次验证的设计 / 处理方式 |
| Validation Recipe | 怎样证明一类结果是正确的 |
| Failure Signature | 怎样识别已知失败模式并快速排查 |
| Experience | 从真实工程任务中沉淀、经过验证的长期经验 |
| Project Profile | 描述项目长期差异、约束和能力的项目事实契约 |

必须保持以下边界：

`Goal != Task != Execution`

`Validation != Evidence`

`Review != Acceptance`

`Engineering Acceptance != Human Product Acceptance`

`Delivery != Artifact`

`Merge != Completed`

`Skill != Prompt`

`Experience != Chat History`

---

## 10. ADS 工程治理内核在产品中的职责

ADS 负责确定性工程治理，不负责替负责人理解 Human。

长期职责包括：

- Authority / Capability separation；
- Goal / Task / Execution / Change / Review / Acceptance 的确定性治理语义；
- Execution Contract；
- Assignment 与有界执行权限；
- Claim / Lease / writer / workspace safety（具体执行模式需要时）；
- Gate / Policy；
- Validation / Evidence provenance；
- Review / Acceptance authorization；
- Release / Successor / completion integrity；
- idempotency / exactly-once 约束；
- Provider-neutral engineering semantics；
- Project Profile contract；
- Version / Compatibility / Conformance；
- Knowledge asset identity / lifecycle / provenance contract。

ADS 负责回答：

> 当前动作是否被允许？当前事实是否可信？结果是否满足确定性工程治理条件？

HyAgent 负责人负责回答：

> Human 真正要什么？应该怎样设计？怎样组织交付？为什么认为结果可以交给 Human 验收？

两者不能互相替代。

---

## 11. 领域解决方案

HyAgent 的专业能力组合模型是：

`Domain × Scenario × Project × Task`

### Domain

表示长期稳定的专业工程能力，例如 Qt / QML、C++ / CMake、Embedded Linux、Rockchip、Multimedia、Streaming Media、Web、Digital Twin、Industrial Edge。

### Scenario

把领域收敛到具体工程情境，例如 Qt Embedded、QML Performance、Device Tree Debugging、Rockchip Multimedia、Streaming Diagnostics。

### Project

提供当前项目自己的架构、版本、规则、环境、安全、设备和兼容约束。

### Task

决定本次真正需要哪些知识、Skills、Failure Signatures、Validation Recipes 和工具能力。

领域解决方案首先服务负责人，而不是绕过负责人直接控制 Executor。

负责人应能看到：

- 推荐了什么；
- 为什么匹配；
- 适用哪些版本和条件；
- 是否与 Project Facts 冲突；
- 经验来自哪里；
- 怎样验证。

Executor 只得到当前 Task 的最小充分上下文，不默认加载整个组织知识库。

---

## 12. Project Intelligence 与项目接入

HyAgent 必须能够理解“当前项目真实是什么”，而不是每次依赖 Human 重新解释。

Project Intelligence 至少表达：

- 产品定位和当前范围；
- 主要用户和当前 Slice；
- Repositories / Assets；
- Architecture / Modules；
- Technology Stack；
- Build / Test / Validation；
- Runtime / Devices；
- Rules / Policies；
- ADR / Decisions；
- Enabled Domains / Skills；
- Compatibility；
- Known Issues / Failure Signatures；
- 安全和源码外发边界。

Project Facts 是长期事实，不应该是一段越来越长的 System Prompt。

### 12.1 最终产品需要 Project Onboarding

长期产品必须支持从“还没有接入 HyAgent”开始：

- 创建或导入 Project；
- 连接 Repository、文档、CI、设备和其他事实源；
- 建立初始 Project Facts；
- 确认产品定位、范围、安全和主要规则；
- 确认可用执行能力；
- 创建第一个 Goal。

但 Slice 0 可以明确以“一个已经接入的真实项目”为前置条件，Project Onboarding 不阻塞首个可用版本验证。

---

## 13. Engineering Workspace 产品形态

Engineering Workspace 是 HyAgent 的主要产品入口。它首先是工程工作空间，其次才是聊天工具。

用户打开产品后，应该立即知道：

- 当前项目在交付什么；
- 哪些 Goal 最重要；
- 哪些工作正在执行；
- 哪些结果等待 Review；
- 哪些事情真的需要 Human 决策；
- 哪些 Goal 已经可以验收；
- 最近出现了哪些风险、失败和经验。

### 13.1 Human 首页

优先展示：

- 需要我决定；
- 等待我验收；
- 我关注的 Goal；
- 最近完成；
- 当前版本真实使用反馈。

Human 默认不看几十个底层 Task 和执行日志。

### 13.2 负责人首页

优先展示：

- 当前负责的 Goal；
- 当前 Design Baseline 和主要风险；
- 新进入但尚未综合的需求证据；
- 可执行 Task Pool；
- 正在执行；
- 等待 Review；
- REWORK；
- Human Decision；
- 当前 Slice 端到端完成情况；
- 重复 Failure Signature。

### 13.3 Executor 首页

优先展示：

- 当前授权 Task；
- 范围与约束；
- 必要 Project Context；
- Validation；
- Evidence；
- Workspace / Environment；
- Stop Conditions；
- Result 提交入口。

Executor 没有当前授权工作时，不因为“空闲”就获得消费 future backlog 的 Authority。

### 13.4 Goal Workspace

Goal Workspace 是 Human 与负责人最重要的共享页面。

建议业务结构：

`概览 → 需求与设计 → 工程方案 → 任务与执行 → Review / REWORK → Delivery → Human Acceptance → Experience`

#### 概览

直接比较：

- Human 原始需求；
- HyAgent 当前理解；
- 当前目标用户场景；
- 当前范围 / 非目标；
- 当前状态；
- 风险；
- 是否需要 Human Decision。

#### 需求与设计

展示需求证据、当前整体理解、核心场景、假设与未知、Design Baseline、版本变化和影响协调。

#### 工程方案

展示当前方案、关键取舍、影响范围、验证方法和主要风险。

#### 任务与执行

展示 Task 依赖、执行者、当前状态、Validation、Evidence 和是否阻塞 Goal。

#### Review / REWORK

展示负责人 Review、问题证据、返工要求和当前工程验收状态。

#### Delivery

把完整 Goal 转成 Human 可直接理解和体验的交付结果。

#### Human Acceptance

Human 进行最终验收，并可接受、拒绝或提出新需求。

### 13.5 Task Workspace

Task Workspace 固定展示任务契约，不能把关键信息藏在聊天和评论里。

Executor 应清楚看到 Goal、范围、Baseline、Required Work、Validation、Evidence、Stop Conditions、Owner、Executor 和当前工作区状态。

---

## 14. Human Decision

Human Decision 不是普通 continue button。

只有以下问题才应中断 Human：

- 产品定位发生变化；
- 用户价值或范围需要取舍；
- 两个合理方案存在长期架构差异；
- 高风险或不可逆操作；
- 安全 / 合规边界；
- 最终验收标准发生冲突；
- Human 明确要求保留决策权的事项。

普通编译失败、补测试、局部实现调整、Executor retry、普通 REWORK 都不应升级 Human。

Human Decision 应结构化呈现：

- 决策问题；
- 为什么现在必须决定；
- 选项；
- 每个选项的影响；
- 负责人建议；
- 不决策的后果。

### 14.1 不是所有 Design Baseline 都要求 Human 审批

HyAgent 的目标是减少无意义 Human 中断。

- 小范围细化：负责人可以更新设计并继续；
- 中等影响变化：负责人完成影响协调，按风险决定是否通知 Human；
- 高影响变化：涉及产品目标、核心范围、关键行为、长期架构、高风险操作或最终验收时，必须形成 Human Decision。

Human 可以随时查看当前 Design Baseline，但产品不把所有 Goal 设计成审批流。

---

## 15. Review、REWORK、Delivery 与两层验收

### 15.1 负责人 Review

负责人判断：

- 是否完成 Required Work；
- 是否符合当前 Design Baseline；
- Evidence 是否可信；
- Validation 是否充分；
- 是否越界；
- 是否破坏兼容；
- 是否符合项目架构；
- 完整用户场景是否成立。

### 15.2 REWORK

REWORK 是负责人和 Executor 之间的正常工作循环。

负责人发现问题后直接形成：

- 问题；
- Evidence；
- 期望修正；
- 原 Task Amendment 或新的 bounded Task；
- 再验证条件。

Human 不负责把 Review 意见转述给 Executor。

### 15.3 Delivery

Task、Execution、PR 和 Build 都不是 Human 最终验收对象。

Delivery 至少包含：

- 原始目标；
- 这次实际做成了什么；
- 已成立的用户场景；
- 可直接体验的入口、环境、设备、Demo 或验证步骤；
- 与原始需求的对应关系；
- 关键设计决定；
- 主要验证事实；
- 已知限制；
- 仍存在的风险；
- Human 最值得检查的验收点。

Delivery 不等同于构建 Artifact，而是 Goal 进入 Human Product Acceptance 的产品交付视图。

### 15.4 Owner Engineering Acceptance

负责人判断：

- 工程实现符合当前 Design Baseline；
- Required Work 已完成；
- Evidence 可信；
- Validation 充分；
- 没有不可接受回归；
- 端到端场景达到可交付条件；
- 已知限制已经明确。

通过后才形成可提交 Human 的 Delivery。

### 15.5 Human Product Acceptance

Human 判断：

- 这是不是自己真正要的结果；
- 真实使用方式是否符合预期；
- 产品价值是否成立；
- 当前限制是否可以接受；
- 是否愿意接受进入下一阶段。

即使所有 Build / Test / PR 都通过，只要 Human 真实体验后认为产品方向或使用方式不对，Goal 就没有完成。

### 15.6 Human 拒绝后

负责人先判断属于：

- 需求理解错误；
- 设计问题；
- 实现缺陷；
- 范围变化；
- 验收标准变化；
- 新需求。

再决定返回需求与设计、直接 REWORK、调整范围或创建新的 Goal；不能把 Human 原话原封不动转发给 Executor。

---

## 16. Knowledge、Experience 与失败归因

HyAgent 不把聊天历史当组织经验。

长期工程资产包括：

- Rule；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- ADR / Decision；
- Task Template；
- Reference Task；
- Experience。

一次成功只能形成 Candidate。

经验进入长期资产前至少要回答：

- 它是 Project-specific 还是 Generic；
- 适用哪些版本和环境；
- 是否已经 Replay；
- 是否在第二个 Task / Project 中再次成立；
- 是否存在反例；
- 应更新已有 Skill / Pattern，还是新增对象。

生命周期保持：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

并允许 `REJECTED`。

### 16.1 失败不能都算 Agent Failure

至少区分：

| 失败类型 | 典型问题 |
| --- | --- |
| Requirement / Contract Failure | 需求、范围、验收、Task Contract 不完整或错误 |
| Owner / Design Failure | 业务理解、设计、分解、Review 判断错误 |
| Executor / Agent Failure | 在有效任务定义下执行错误 |
| System / Governance Failure | 状态、Authority、Gate、Evidence、调度机制错误 |
| Project Fact / Context Failure | 项目事实错误、过期或缺失 |
| Tool / Environment Failure | 编译器、CI、设备、网络、权限、环境问题 |
| Provider Failure | GitHub / GitLab / 外部平台失败或能力限制 |
| Knowledge Failure | Skill / Pattern / Failure Signature 失效、不适用或过时 |

失败尽可能带 Evidence 和 corrective layer，避免把系统设计缺陷误优化成“换更强模型”。

---

## 17. 三个真实 Reference Case

产品设计不能只在抽象示例中成立。

### 17.1 HyAgent 自身

Human 持续提出产品升级、ADS 吸收、业务先于技术、中文、去 AI 味、GitHub 落库、系统性需求理解等要求。

HyAgent 应把这些输入综合为一套当前有效产品设计，而不是按聊天轮次追加补丁。

该案例验证：

- Requirement Evidence；
- Impact Reconciliation；
- Design Baseline；
- Owner continuity；
- canonical output；
- Product Design Delivery。

### 17.2 Huayan

场景：Designer 拖入模型组件后，默认实例、绑定和动作自然形成，同时保持模型驱动、可编辑、自定义和旧工程兼容。

该案例验证：

- Human 可以只描述产品体验；
- 负责人主动补全首次使用、编辑、撤销、自定义、兼容、Designer/Runtime 一致性；
- 多 Task / Executor 可以协作；
- Human 最终验收真实 Designer 使用体验，而不是 Task 列表。

### 17.3 HyRemoteView

场景：工业设备远程连接偶发画面停滞，需要定位并修复，不能影响正常设备稳定性。

该案例验证：

- HyAgent 支持诊断型 Goal，不只支持 Feature Coding；
- 被证伪假设也是有效工程结果；
- Evidence 决定下一步诊断方向；
- 负责人而不是 Human 组织普通诊断循环；
- 最终 Delivery 面向现场问题、修复效果和回归稳定性。

三个案例共同证明：**Goal 的业务内容可以不同，但 Human / 负责人 / ADS / Executor / Delivery / Human Acceptance 的责任闭环可以稳定复用。**

---

## 18. 产品切片

HyAgent 的系统设计面向最终愿景，但实现按真实可用垂直切片推进。

每个 Slice 必须同时满足：

- **Usable**：真实用户能够完成目标任务；
- **Repeatable**：第二次不需要重新发明流程；
- **Observable**：关键状态、失败和结果可观察；
- **Verifiable**：结果有 Validation / Evidence / Review；
- **Bounded**：当前明确不支持什么；
- **Learned**：已经从真实使用得到下一阶段输入。

### Slice 0：单项目完整交付闭环

前提：一个真实项目已经接入 HyAgent。

验证：

`Human 创建 Goal → HyAgent 负责人理解与设计 → 工程方案 → Task → Executor → Evidence → Owner Review / REWORK → Delivery → Human Acceptance`

至少完成：

- 一个真实 Feature；
- 一个真实 Bug / 诊断；
- 一次真实 REWORK；
- 一次 Human 最终验收。

Slice 0 不要求：

- 大规模任务池；
- 多组织 / 多租户；
- 完整 Project Onboarding；
- 自动经验晋升；
- 多模型路由；
- 分布式 Worker；
- 完整 Domain Marketplace；
- 多 Provider 全覆盖。

### Slice 1：多 Task / 多 Executor

验证中等复杂 Goal 可以由多个 Task / Executor 协作完成，同时保持一个负责人对完整 Goal 负责。

### Slice 2：专业领域能力复用

验证 Skill / Pattern / Failure Signature / Validation Recipe 能真实提高同类任务质量和效率。

### Slice 3：跨项目复用

验证 Huayan、HyRemoteView 等项目可以使用同一套核心业务语义，通过 Project Facts 表达差异，不修改核心产品模型。

后续 Slice 不预先冻结，由真实使用结果决定。

---

## 19. 产品业务指标

产品指标围绕“Human 是否更少参与低价值协调、工程结果是否更可靠”设计。

### Human 视角

- 一个 Goal 中 Human 被中断多少次；
- 不必要 Human Escalation；
- 从需求到第一次可实际体验结果的时间；
- Delivery 提交后 Human 首次验收通过情况；
- Human 是否愿意继续使用完成下一 Goal。

### 负责人视角

- 因需求理解错误导致重新设计的次数；
- 新输入发生后遗漏影响面的次数；
- 因 Task Contract 不清导致返工的比例；
- Executor 首次结果通过 Review 的情况；
- 平均 REWORK 轮次；
- Scope Drift；
- 单 Task 通过但 Goal 组合失败的次数。

### Executor / System 视角

- 在有效 Contract 下的执行成功情况；
- Required Evidence 完整率；
- Validation 失败是否正确归因；
- 可恢复 retry；
- 环境 / Provider 阻塞。

### Knowledge / Experience 视角

- Skill 复用情况；
- Failure Signature 是否缩短诊断；
- Candidate 最终接受 / 拒绝；
- 跨项目复用是否成功。

不使用没有可靠依据的“AI 自评 90%”“智能度 95%”作为产品指标。

---

## 20. 当前明确不做

当前产品设计不把以下内容写成已经具备或必须首版完成的能力：

- 完全无人值守的软件研发；
- Agent 自主改变产品方向；
- Agent 自主修改最终验收标准；
- 所有任务默认自动领取；
- 一次任务成功自动晋升组织经验；
- 把所有工程知识塞进单个 Prompt；
- 把聊天历史当正式事实库；
- 把 GitHub / GitLab 某个平台字段当成通用产品模型；
- 为了“先进”提前绑定具体数据库、消息总线、模型 SDK、前端框架或微服务架构；
- 为了角色形式强制 Human、Owner、Executor 必须是三个不同主体。

---

## 21. 对下一阶段技术架构的业务输入

产品设计 Gate 通过后，Architecture Design 必须回答以下问题，但本文不提前给出技术答案：

- canonical facts 怎样持久化并支持 supersession；
- Owner continuity 怎样脱离单次会话；
- Requirement Evidence / Design Baseline 怎样版本化和追溯；
- HyAgent Owner Capability 怎样跨模型 / Session 保持责任连续；
- Execution Contract / Result / Evidence 怎样可靠传递和校验；
- Accepted / Candidate / stale facts 怎样区分；
- bounded execution 与未来 worker acquisition 怎样共享一套 Contract；
- Project Facts 怎样组织并保持新鲜；
- Project Onboarding 怎样建立初始 facts / authority / capabilities；
- Domain / Skill / Experience 怎样做版本、适用范围和 provenance；
- Provider-neutral semantic 与 GitHub/GitLab Binding 怎样隔离；
- machine validation 与 semantic review 怎样分层；
- telemetry provenance 怎样区分 tool / provider / agent / human；
- Human Workspace 怎样隐藏底层治理复杂度；
- Delivery 怎样可靠聚合来自多个 Task 的事实而不复制状态；
- Local source / device / external model 的 trust boundary 怎样建立；
- 单机可用版本怎样演进到团队 / 企业级使用。

架构设计必须逐项追溯到这些业务要求，不允许用技术框架名称替代问题回答。

---

## 22. 产品设计文档的完成标准

### 理解完整性

- 产品定位不需要 Human 再次纠正；
- 负责人能解释 Human 为什么要做这个产品；
- 核心用户、核心场景、非目标清楚。

### 场景完整性

- Feature、Bug / 诊断、多 Executor、Human Decision、REWORK、Delivery、最终验收均有真实场景支持；
- 不只覆盖 happy path。

### 一致性

- 主设计与专项文档不形成第二套事实；
- Human / Owner / Executor、Goal / Task / Execution、Review / Delivery / Acceptance 等含义稳定；
- ADS Core 与 HyAgent 上层职责不重复。

### 可继续设计

- UX 可以从本文推导 Workspace 和页面；
- Architecture 可以从本文推导业务约束；
- 后续 WBS 可以从明确 Goal / Slice 反推，不需要重新理解产品。

### Human 可读性

- 中文为主；
- 必要英文仅保留 canonical identifier、业内稳定术语或机器语义；
- 不用宣传口号替代设计；
- 不用机械“几大体系”包装内容；
- 宣传图负责快速理解，正文负责设计事实。

### 递归验证

HyAgent 自己的设计过程必须证明：

- 不再技术先行；
- 不再 migration-first；
- 不再把 Candidate 当 Accepted；
- 不再只在 Chat 中形成最终成果；
- Human 新输入会触发整体影响协调；
- 不再由 Human 一点点补完整设计；
- 负责人切换后不需要依赖上一轮聊天总结；
- Human 最终看到的是完整产品设计 Delivery，而不是一组中间文档。

---

## 23. 当前状态与下一步

当前产品设计 Gate：**REWORK**。

已稳定的上位设计：

- HyAgent 产品定位；
- ADS 作为工程治理内核；
- Human / 负责人 / 执行者主责任闭环；
- HyAgent 负责人能力；
- 需求理解、需求与设计工作区、Design Baseline；
- 领域解决方案模型；
- Project Intelligence；
- Engineering Workspace；
- Human Decision；
- Review / REWORK；
- Delivery 与两层验收；
- Experience 生命周期和失败归因；
- 垂直切片和六项阶段 Gate。

剩余 P0 收敛项：

1. 清理 supporting 文档中与本文重复的 canonical 定义；
2. 对 Goal / Task / Execution / Change / Validation / Evidence / Review / Delivery / Acceptance / Authority / Decision 做 ADS Heritage 逐项一致性 Review；
3. 对 Human-facing 主入口完成一轮中文主称 Editorial Review；
4. 用本文最新模型对 HyAgent、Huayan、HyRemoteView 做最终快速回放；
5. 执行 Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive 七类 Product Design Quality Gate；
6. 达到 Review Candidate 后，形成简洁 Human Design Review Summary，提交 Human 正式产品设计验收。

Human 通过产品设计后，下一阶段才是技术架构设计。