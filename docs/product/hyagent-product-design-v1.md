# HyAgent 产品设计文档 V1

> 文档状态：产品设计整合稿 / REWORK  
> 当前阶段：业务与产品设计  
> 技术架构与技术选型：HOLD  
> 说明：本文面向 Human，是 HyAgent 产品设计的整合阅读稿。本文从当前业务设计、ADS 设计遗产、真实运行经验和 Reference Project 中综合形成。当前仍处于语义收敛阶段，未通过 Business Design Gate 前不进入技术架构定稿。

![HyAgent 产品总览](../assets/marketing/hyagent-product-overview-v1.svg)

## 1. 产品定位

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

它要解决的不是“如何让模型多写一些代码”，而是软件工程中更完整的问题：

> Human 用业务语言描述自己真正想要的功能、问题和结果，负责人能够理解需求、补全场景、形成设计和工程方案，把工作拆成可以可靠执行的任务；执行者完成具体落地和验证；负责人基于真实证据审查结果并组织返工；最后 Human 面对完整产品结果进行验收。

HyAgent 的目标不是把所有工程工作自动化，而是让 Human 从大量重复的需求翻译、任务拆分、信息搬运、过程跟踪、执行确认和低价值协调中退出，把注意力集中在产品目标、关键取舍和最终效果上。

HyAgent 的理想主责任闭环是：

`Human 提出需求 → 负责人系统理解 → 形成设计与工程方案 → 分解与组织任务 → 执行者落地 → 负责人审查与返工 → Human 最终验收 → 经验沉淀`

这个闭环中，Human 不是任务调度员，也不是负责人和执行者之间的消息中转。

---

## 2. 产品为什么存在

### 2.1 当前软件工程协作中的真实问题

即使已经使用 Coding Agent、IDE Copilot、自动化测试和 CI，一个复杂 Feature 或工程问题仍然需要大量人工中间工作。

Human 往往需要亲自完成：

- 反复解释产品背景和项目约束；
- 把业务语言翻译成技术任务；
- 告诉 Agent 下一步做什么；
- 在多个 Agent、工程师、CI、设备和仓库之间搬运信息；
- 发现 Task 虽然“完成”，但整体用户场景没有做成；
- 判断执行者自报的 PASS 是否可信；
- 遇到测试失败后决定是否继续；
- 自己整合多个 Task 的结果；
- 在最后才发现负责人理解的产品目标与自己不一致。

这些问题的本质不是“代码写得不够快”，而是**需求理解、设计、责任、执行、事实、审查和验收之间没有形成稳定的系统闭环**。

### 2.2 通用 Coding Agent 无法单独解决的问题

通用 Coding Agent 的优势是广泛适配、快速执行和通用代码能力，但它通常缺少长期稳定的：

- 产品责任模型；
- 项目事实模型；
- 需求理解与设计综合；
- 专业领域经验组织；
- Authority / Capability 边界；
- Execution Contract；
- Evidence 与 Review；
- Human Product Acceptance；
- 真实使用驱动的 Experience 生命周期。

因此 HyAgent 不以“更强的通用 Agent”作为产品定位。

---

## 3. HyAgent 与 ADS 的关系

ADS 与 HyAgent 的目的并不冲突。ADS 是 HyAgent 工程治理内核的前身、设计遗产和真实实验场。

ADS 已经通过 Huayan 和 Self-Hosting 运行验证了很多关键原则：

- Human / 负责人 / 执行者责任分离；
- Authority 与 Capability 分离；
- Task 与 Execution 分离；
- Result 不等于 Acceptance；
- Machine Validation 不等于 Semantic Review；
- 执行者自报不能替代 Evidence；
- PASS / REWORK / HUMAN_DECISION 作为稳定顶层 Gate；
- accepted / candidate / superseded 必须区分；
- Provider-neutral；
- Project Profile；
- Knowledge / Skill / Experience 生命周期；
- 垂直切片与真实使用驱动。

ADS 当前暴露的问题主要在技术承载方式，而不是这些目标本身。例如 Contract、Authority、Result 和部分治理事实曾高度依赖 Chat、Issue、人工转发和执行纪律；仓库本地发现、机器强制、可信 telemetry 和 Owner continuity 还不够成熟。

因此 HyAgent 对 ADS 的处理原则是：

> **继承 ADS 已验证的治理语义和工程经验，把 ADS 保留为 HyAgent 内部工程治理内核；重新设计需求理解、负责人运行模型、领域解决方案、上下文、执行组织、Human Workspace 和机器化承载。**

产品关系应理解为：

`HyAgent = Human 产品体验 + 负责人智能与设计综合 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

ADS 不再是与 HyAgent 并列的完整对外产品。

---

## 4. 产品用户与责任角色

HyAgent 必须区分“谁在组织中使用产品”和“谁在一个具体 Goal 中承担责任”。

### 4.1 主要用户

#### 产品 / 项目负责人

关心：产品方向、当前版本是否真正可用、哪些问题需要自己判断、完整 Goal 是否值得验收。

#### 技术 / 架构负责人

关心：Owner 对需求的工程理解、方案是否破坏系统一致性、关键技术边界、架构类决策和长期质量。

#### 一线工程师

关心：当前 Task 到底要做什么、上下文是否完整、Scope 是否清楚、怎样验证、失败原因是什么、什么时候需要人工接管。

#### Domain Maintainer

关心：某个专业领域的 Skill、Pattern、Validation Recipe、Failure Signature 是否准确、可复用、适用于哪些版本和项目。

#### 平台管理员

关心：组织、项目、Provider、Tool、Worker、权限、安全、审计和平台运行状态。

### 4.2 三类交付责任

#### Human

对“为什么做”和“最终结果是否有价值”负责。

Human 负责：

- 描述问题、需求、功能目标和期望；
- 给出重要约束和不能接受的结果；
- 处理真正改变产品方向、范围、架构或高风险边界的 Decision；
- 对最终真实产品效果验收。

Human 不负责：

- 手工拆技术 Task；
- 在 Owner 与 Executor 之间搬运消息；
- 对普通构建失败、补测试、局部返工逐项确认；
- 替 Owner 做工程 Review。

#### 负责人（Owner）

负责人是 HyAgent 的核心责任主体，对完整工程目标的端到端交付负责。

负责人承担四类责任：

**业务理解责任**：理解 Human 的真实目标，识别用户、现状、目标状态、场景、规则、边界、异常和验收。

**设计责任**：形成完整设计基线，保证设计的一致性、可追溯性和系统性；新输入到来后重构受影响设计，而不是补丁式追加。

**交付责任**：形成工程方案、拆分 Task、管理依赖和优先级、选择执行者、处理 Scope Drift、组织 REWORK。

**审查责任**：基于 Change、Validation 和 Evidence 审查结果，检查完整用户场景，形成 Engineering Acceptance 后再提交 Human。

负责人可以直接执行简单工作，也可以委派多个执行者，但 Goal 责任不能一起委派掉。

#### 执行者（Executor）

执行者只负责已经明确、已经授权的具体 Task。

执行者可以是：Human 工程师、Coding Agent、本地 Agent、CI、测试 Worker、Build Worker、设备 Worker 等。

执行者负责在 Scope 内完成具体工作、验证和 Evidence；不自行改变产品 Goal、扩大 Scope、修改 Acceptance 或宣布完整 Goal 已完成。

---

## 5. 需求理解与设计综合

这是 HyAgent 区别于普通 Coding Agent 的第一核心能力。

Human 的需求天然是持续、零散、上下文相关的。需求可能来自一句话、一张截图、一个现场现象、对旧方案的不满意、对术语的纠正，甚至一句“这个不是我要的”。

因此 HyAgent 不允许采用：

`Human 说一点 → Owner 理解一点 → 文档补一点`

而采用：

`需求证据 → 整体业务理解 → 用户场景综合 → 设计基线 → Human Review → 工程方案`

### 5.1 Conversation 是证据，不是需求模型

聊天记录只是需求证据之一。

需求证据还包括：

- Human 明确要求和纠正；
- 真实使用反馈；
- 项目事实；
- 已接受设计与 ADR；
- 已有产品和代码行为；
- 运行数据与 Validation；
- 负责人推断；
- 待验证假设。

这些来源不能混为一谈。Human 已明确的事实不能被 Owner 推断覆盖；Owner 推断也不能伪装成 Human 已确认结论。

### 5.2 负责人维护整体业务理解

负责人持续维护的业务理解至少覆盖：

| 主题 | 负责人必须回答的问题 |
| --- | --- |
| 产品意图 | 最终想改变什么，为什么值得做 |
| 目标用户 | 谁真正使用，谁受影响，谁验收 |
| 当前状态 | 用户现在怎样工作，痛点发生在哪里 |
| 目标状态 | 做完以后用户怎样工作 |
| 场景入口 | 什么事件触发，从哪里进入 |
| 端到端场景 | 从开始到完成经历哪些阶段 |
| 业务对象 | 有哪些长期稳定对象和关系 |
| 业务规则 | 哪些条件、权限、顺序和约束必须成立 |
| 异常 | 正常路径失败时怎么办 |
| 当前范围 | 本阶段做什么，不做什么 |
| 依赖 | 依赖哪些已有能力、项目事实和外部系统 |
| 兼容 | 旧数据、旧项目、版本演进怎样处理 |
| 验收 | Owner 与 Human 分别怎样判断完成 |
| 风险 / 未知 | 哪些事实仍不确定，哪些假设可能改变设计 |

Human 不需要填写一张完整问卷。Owner 应优先从已有事实和专业能力中推导，只把高影响未知项升级给 Human。

### 5.3 四层需求理解

一个需求至少经过四层分析：

1. **字面需求**：Human 直接说了什么；
2. **真实问题**：为什么 Human 会提出这个需求；
3. **目标工作方式**：做成后用户怎样完成完整场景；
4. **系统性影响**：它会影响哪些对象、规则、页面、生命周期、兼容、异常和验收。

只有完成第四层，才允许形成稳定设计。

### 5.4 主动发现未表达维度

Owner 需要主动检查 Human 没有逐条说明、但成熟设计必须考虑的维度。

不同场景检查重点不同：

- 新功能：首次使用、继续使用、编辑、删除、撤销、空状态、错误状态、兼容、自定义、验收；
- Bug / 诊断：复现条件、影响范围、证据、假设、排除路径、修复回归、长稳；
- 迁移：来源、目标、兼容、数据、回滚、旧行为差异；
- 多平台 / 多设备：能力差异、依赖、环境、验证矩阵；
- 系统级产品设计：用户、场景、对象、规则、生命周期、权限、边界、阶段价值。

这不是一张万能 checklist，而是领域化设计检查。

### 5.5 新输入必须触发影响协调

Human 新增一句话后，Owner 先判断它影响哪些设计主题。

如果它改变产品定位、场景、规则、对象、Scope、Acceptance、Workspace 或 Slice，就重写受影响内容并删除失效结论。

不能通过“补充说明 1 / 补充说明 2 / V1.1”长期堆叠互相冲突的设计。

---

## 6. 从需求到最终验收的产品运行模型

HyAgent 需要形成以下完整运行链：

### 阶段 A：需求进入

Human 使用自然语言、文件、截图、Issue、现有项目事实或运行反馈说明需求。

产品输出不是立刻创建 Task，而是先形成可追溯的需求证据。

### 阶段 B：负责人理解与设计

负责人：

- 理解真实目标；
- 检查已有项目事实；
- 描绘核心用户场景；
- 识别关键业务对象和规则；
- 明确 Scope / Non-goals；
- 明确 Owner Engineering Acceptance 和 Human Product Acceptance；
- 识别假设、风险与真正 Human Decision；
- 形成当前 Design Baseline。

### 阶段 C：工程方案

负责人形成满足当前 Design Baseline 的工程方案。

方案需要说明：

- 要改变哪些已有能力；
- 复用什么；
- 哪些部分必须新增；
- 主要风险；
- 如何验证；
- 如何不破坏既有场景和兼容边界。

### 阶段 D：Task Breakdown

Task 不按“文件数量”机械拆分，而按可独立交付、可独立验证的工程结果拆分。

每个 Task 进入执行前至少需要明确：

- 所属 Goal；
- Scope；
- 禁止范围；
- 依赖；
- Baseline；
- Required Work；
- Validation；
- Evidence；
- Stop Conditions；
- Owner；
- Executor；
- 与当前 Slice 的关系。

### 阶段 E：Executor 落地

执行者在授权边界内持续执行，不要求 Human 对普通步骤逐项点“继续”。

执行者遇到普通失败时应优先修复、重试或返回 Owner，不直接升级 Human。

### 阶段 F：Validation 与 Evidence

执行结果必须伴随可以验证的 Evidence，例如：

- commit / diff；
- build / test；
- runtime / device result；
- screenshot / recording；
- provider readback；
- structured result；
- Human observation。

Evidence 要保留来源。Agent 总结只能解释 Evidence，不能替代 Evidence。

### 阶段 G：Owner Review

Owner 审查的是“这个结果是否真的使 Goal 更接近完成”，而不只是“任务命令是否成功”。

Review 至少检查：

- Scope 是否正确；
- 关键 Validation 是否成立；
- Evidence 是否足够；
- 是否存在回归；
- 是否符合项目架构；
- 是否满足完整用户场景；
- 是否应该 REWORK；
- 是否存在真正 Human Decision。

### 阶段 H：Human Product Acceptance

只有 Owner Engineering Acceptance 通过以后，Human 才进入最终验收。

Human 关注：

- 这是不是自己真正要的东西；
- 真实使用方式是否合理；
- 功能、交互和效果是否满足预期；
- 是否愿意接受这个版本。

PR merged、Task closed、Build PASS 都不能替代 Human 最终验收。

---

## 7. 核心业务对象

HyAgent 的业务对象必须能够支撑完整闭环，而不是围绕聊天消息组织。

| 对象 | 作用 |
| --- | --- |
| Project | 一个长期产品/工程项目，不等于单一 Repository |
| Product Slice | 当前阶段用户真正可以得到的完整价值 |
| Goal | Human 最终关心和验收的完整结果 |
| Requirement Evidence | Human / Project / Runtime 等来源的需求证据 |
| Design Baseline | 当前已综合形成的产品 / Feature 设计事实 |
| Decision | 影响产品、范围、架构、风险或验收的重要决定 |
| Task | Owner 分解出的可执行工程单元 |
| Execution | Task 的一次实际执行尝试 |
| Change | 实际发生的工程变更 |
| Validation | 对结果进行验证的过程 |
| Evidence | 可供 Review / Acceptance 判断的真实证据 |
| Review | Owner 对执行结果和 Goal 状态的工程判断 |
| Acceptance | 对结果是否达到相应交付条件的确认 |
| Domain | 长期稳定的专业工程领域 |
| Scenario | 具体工程情境 |
| Skill | 可复用、可验证、带适用范围的专业工程能力 |
| Pattern | 已多次验证的设计/处理方式 |
| Validation Recipe | 怎样证明一类结果是正确的 |
| Failure Signature | 怎样识别已知失败模式并快速排查 |
| Experience | 从真实工程任务中沉淀、经过验证的长期经验 |
| Project Profile | 描述项目长期差异、约束和能力的项目事实契约 |

需要保持以下边界：

`Goal != Task != Execution`

`Validation != Evidence`

`Review != Acceptance`

`Engineering Acceptance != Human Product Acceptance`

`Merge != Completed`

`Skill != Prompt`

`Experience != Chat History`

---

## 8. ADS 工程治理内核在产品中的职责

ADS 负责确定性治理，不负责替 Owner 理解 Human。

长期职责包括：

- Authority / Capability separation；
- Goal / Task / Execution / Change / Review / Acceptance 的确定性治理语义；
- Execution Contract；
- Assignment 与有界执行权限；
- Claim / Lease / writer / workspace safety（在具体执行模式需要时）；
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

> 当前动作是否被允许？当前事实是否可信？结果是否满足确定性治理条件？

HyAgent 负责人负责回答：

> Human 真正要什么？应该怎样设计？怎样组织工程交付？为什么认为结果可以交给 Human 验收？

两者不能互相替代。

---

## 9. 领域解决方案

HyAgent 的专业能力组织模型是：

`Domain × Scenario × Project × Task`

### Domain

表示长期稳定的专业工程能力，例如：Qt / QML、C++ / CMake、Embedded Linux、Rockchip、Multimedia、Streaming Media、Web、Digital Twin、Industrial Edge。

### Scenario

把领域收敛到具体工程情境，例如 Qt Embedded、QML Performance、Device Tree Debugging、Rockchip Multimedia、Streaming Diagnostics。

### Project

提供当前项目自己的架构、版本、规则、环境、安全、设备和兼容约束。

### Task

决定本次真正需要哪些知识、Skills、Failure Signatures、Validation Recipes 和工具能力。

领域解决方案首先服务负责人，而不是绕过负责人直接控制 Executor。

负责人需要能够看到：

- 推荐了什么能力；
- 为什么匹配；
- 适用哪些版本和条件；
- 哪些地方与 Project Facts 冲突；
- 这些经验来自哪里；
- 怎样验证。

Executor 只得到当前 Task 的最小充分上下文，不默认加载整个组织的知识库。

---

## 10. Project Intelligence

HyAgent 必须能够理解“当前项目真实是什么”，而不是每次依赖 Human 重新解释。

Project Intelligence 至少需要表达：

- 产品定位和当前 Scope；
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

---

## 11. Engineering Workspace 产品形态

Engineering Workspace 是 HyAgent 的主要产品入口。它首先是工程工作空间，其次才是聊天工具。

用户打开产品后，应该立即知道：

- 当前项目在交付什么；
- 哪些 Goal 最重要；
- 哪些任务正在执行；
- 哪些结果等待 Review；
- 哪些事情真的需要 Human 决策；
- 哪些 Goal 已经可以验收；
- 最近出现了哪些风险、失败和经验。

### 11.1 Human 首页

优先展示：

- 需要我决定；
- 等待我验收；
- 我关注的 Goal；
- 最近完成；
- 当前版本真实使用反馈。

Human 默认不看底层几十个 Task 和执行日志。

### 11.2 Owner 首页

优先展示：

- 当前负责的 Goal；
- 当前 Design Baseline 和主要风险；
- 可执行 Task Pool；
- 正在执行；
- 等待 Review；
- REWORK；
- Human Decision；
- 当前 Slice 端到端完成情况；
- 重复 Failure Signature。

### 11.3 Executor 首页

优先展示：

- 当前授权 Task；
- Scope / Constraints；
- 必要 Project Context；
- Validation；
- Evidence；
- Workspace / Environment；
- Stop Conditions；
- Result 提交入口。

Executor 没有当前授权工作时，不因为“空闲”就获得浏览和消费 future backlog 的 Authority。

### 11.4 Goal Workspace

Goal Workspace 是 Human 与 Owner 最重要的共享页面。

顶部必须能够直接比较：

- Human 原始需求；
- Owner 当前理解；
- 目标用户场景；
- In Scope / Out of Scope；
- 当前方案；
- Engineering Acceptance；
- Human Acceptance；
- 当前风险和 Decision；
- 当前交付状态。

这样可以尽早发现“Human 说的”和“Owner 理解的”是否发生偏移。

### 11.5 Task Workspace

Task Workspace 固定显示任务契约，而不是把关键信息藏在聊天和评论里。

Executor 应该清楚看到：Goal、Scope、Baseline、Required Work、Validation、Evidence、Stop Conditions、Owner、Executor 和当前工作区状态。

---

## 12. Human Decision

Human Decision 不是普通 continue button。

只有以下问题才应该中断 Human：

- 产品定位发生变化；
- 用户价值或 Scope 需要取舍；
- 两个合理方案存在长期架构差异；
- 高风险或不可逆操作；
- 安全 / 合规边界；
- Acceptance 标准发生冲突；
- Human 自己明确要求保留决策权的事项。

普通编译失败、补测试、局部实现调整、Executor retry、普通 REWORK 都不应升级 Human。

Human Decision 应结构化呈现：

- 决策问题；
- 为什么现在必须决定；
- 选项；
- 每个选项的影响；
- 负责人建议；
- 不决策的后果。

---

## 13. Review、REWORK 与两层验收

### 13.1 Owner Review

Owner Review 面向工程交付，判断：

- 是否真的完成 Required Work；
- Evidence 是否可信；
- Validation 是否充分；
- 是否越界；
- 是否破坏兼容；
- 是否符合项目架构；
- 完整用户场景是否成立。

### 13.2 REWORK

REWORK 是 Owner 与 Executor 之间的正常工作循环。

Owner 发现问题后直接形成：

- 问题；
- Evidence；
- 期望修正；
- 原 Task Amendment 或新的 bounded Task；
- 再验证条件。

Human 不负责把 Review 意见转述给 Executor。

### 13.3 Human Product Acceptance

Human 验收的是产品结果，而不是工程流程。

即使所有 Build / Test / PR 都通过，只要 Human 真实体验后认为产品方向或使用方式不对，Goal 就没有完成。

Human 拒绝后，Owner 先分析属于：

- Requirement misunderstanding；
- Design problem；
- Implementation defect；
- Scope change；
- Acceptance change；
- New requirement。

再重新形成设计或 Task，而不是直接把 Human 原话原封不动转发给 Executor。

---

## 14. Knowledge 与 Experience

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
- 是否在第二个 Task / Project 中成立；
- 是否存在反例；
- 应更新已有 Skill / Pattern，还是新增对象。

生命周期保持：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

并允许 `REJECTED`。

---

## 15. 失败归因

HyAgent 不能把所有失败都归因于“模型不够聪明”。

至少区分：

| 失败类型 | 典型问题 |
| --- | --- |
| Requirement / Contract Failure | 需求、Scope、Acceptance、Task Contract 不完整或错误 |
| Owner / Design Failure | 业务理解、设计、分解、Review 判断错误 |
| Executor / Agent Failure | 在有效任务定义下执行错误 |
| System / Governance Failure | 状态、Authority、Gate、Evidence、调度机制错误 |
| Project Fact / Context Failure | 项目事实错误、过期或缺失 |
| Tool / Environment Failure | 编译器、CI、设备、网络、权限、环境问题 |
| Provider Failure | GitHub / GitLab / 外部平台失败或能力限制 |
| Knowledge Failure | Skill / Pattern / Failure Signature 失效、不适用或过时 |

失败必须尽可能带 Evidence 和 corrective layer，避免把系统设计缺陷误优化成“换更强模型”。

---

## 16. 产品切片

HyAgent 的系统设计可以面向最终愿景，但实现按真实可用垂直切片推进。

每个 Slice 必须同时满足：

- **Usable**：真实用户能够完成目标任务；
- **Repeatable**：第二次不需要重新发明流程；
- **Observable**：关键状态、失败和结果可观察；
- **Verifiable**：结果有 Validation / Evidence / Review；
- **Bounded**：当前明确不支持什么；
- **Learned**：已经从真实使用得到下一阶段输入。

### Slice 0：单项目完整交付闭环

验证最核心假设：Human 提需求，Owner 能理解和形成方案，Executor 完成真实修改，Owner Review / REWORK，Human 最终验收。

至少完成：

- 一个真实 Feature；
- 一个真实 Bug / 诊断；
- 一次真实 REWORK；
- 一次 Human 最终验收。

不要求：大规模任务池、多组织、多租户、自动经验晋升、多模型路由、分布式 Worker、完整 Domain Marketplace、多 Provider 全覆盖。

### Slice 1：多 Task / 多 Executor

验证中等复杂 Goal 能由多个 Task / Executor 协作完成，同时保持一个 Owner 对完整 Goal 负责。

### Slice 2：专业领域能力复用

验证 Skill / Pattern / Failure Signature / Validation Recipe 能真实提高同类任务质量和效率。

### Slice 3：跨项目复用

验证 Huayan、HyRemoteView 等项目能使用同一套核心业务语义，通过 Project Facts 表达差异，不修改核心产品模型。

后续 Slice 不预先冻结，由真实使用结果决定。

---

## 17. 产品业务指标

HyAgent 的业务指标应围绕“Human 是否更少参与低价值协调、工程结果是否更可靠”设计。

### Human 视角

- 一个 Goal 中 Human 被中断多少次；
- 不必要的 Human Escalation；
- 从需求到第一次可实际体验结果的时间；
- Owner 提交后 Human 首次验收通过率；
- Human 是否愿意继续使用完成下一 Goal。

### Owner 视角

- 因需求理解错误导致重新设计的次数；
- 因 Task Contract 不清导致返工的比例；
- Executor 首次结果通过 Review 的情况；
- 平均 REWORK 轮次；
- Scope Drift；
- 单 Task 通过但 Goal 组合失败的次数。

### Executor / System 视角

- 在有效 Contract 下的执行成功情况；
- Required Evidence 完整率；
- Validation 失败是否能够正确归因；
- 可恢复 retry；
- 环境 / Provider 阻塞。

### Knowledge / Experience 视角

- Skill 复用情况；
- Failure Signature 是否帮助缩短诊断；
- Candidate 最终接受 / 拒绝；
- 跨项目复用是否成功。

不使用没有可靠依据的“AI 自评 90%”“智能度 95%”作为产品指标。

---

## 18. 当前明确不做

Business Design V1 不把以下内容写成当前已实现产品能力：

- 完全无人值守的软件研发；
- Agent 自主改变产品方向；
- Agent 自主修改 Acceptance；
- 所有任务默认自动领取；
- 一次任务成功自动晋升组织经验；
- 把所有工程知识塞进单个 Prompt；
- 把聊天历史当正式事实库；
- 把 GitHub / GitLab 某个平台字段当成通用产品模型；
- 为了“先进”提前绑定具体数据库、消息总线、模型 SDK、前端框架或微服务架构。

---

## 19. 对下一阶段技术架构的业务输入

Business Design Gate 通过后，Architecture Design 必须回答以下问题，但当前文档不提前给出技术答案：

- canonical facts 怎样持久化并支持 supersession；
- Owner continuity 怎样脱离单次会话；
- Requirement Evidence / Design Baseline 怎样版本化和追溯；
- Execution Contract / Result / Evidence 怎样可靠传递和校验；
- accepted / candidate / stale facts 怎样区分；
- bounded execution 与 future worker acquisition 怎样共享一套 Contract；
- Project Facts 怎样组织并保持新鲜；
- Domain / Skill / Experience 怎样做版本、适用范围和 provenance；
- Provider-neutral semantic 与 GitHub/GitLab Binding 怎样隔离；
- machine validation 与 semantic review 怎样分层；
- telemetry provenance 怎样区分 tool / provider / agent / human；
- Human Workspace 怎样隐藏底层治理复杂度；
- Local source / device / external model 的 trust boundary 怎样建立；
- 单机可用版本怎样演进到团队 / 企业级使用。

架构设计必须逐项追溯到这些业务要求，不允许用技术框架名称替代问题回答。

---

## 20. 产品设计文档的完成标准

本文最终进入 Human Design Gate 前，必须满足：

### 理解完整性

- 产品定位不需要 Human 再次纠正；
- Owner 能解释 Human 为什么要做这个产品；
- 核心用户、核心场景、Non-goals 清楚。

### 场景完整性

- Feature、Bug / 诊断、多 Executor、Human Decision、REWORK、最终验收均有真实场景支持；
- 不只覆盖 happy path。

### 一致性

- 主设计与专项文档不形成第二套事实；
- Human / Owner / Executor、Goal / Task / Execution、Review / Acceptance 等含义稳定；
- ADS Core 与 HyAgent 上层职责不重复。

### 可继续设计

- UX 可以从本文推导 Workspace 与页面；
- Architecture 可以从本文推导业务约束；
- 后续 WBS 可以从明确的 Goal / Slice 反推，不需要重新理解产品。

### Human 可读性

- 中文为主；
- 不依赖大量英文术语才能理解；
- 不用宣传口号替代设计；
- 不用机械的“几大体系”包装内容；
- 宣传图负责快速理解，正文负责设计事实。

### 递归验证

HyAgent 自己的设计过程必须证明：

- 不再技术先行；
- 不再 migration-first；
- 不再把 Candidate 当 Accepted；
- 不再只在 Chat 中形成最终成果；
- Human 新输入会触发整体影响协调；
- 不再由 Human 一点点补完整设计。

---

## 21. 当前状态与下一步

当前产品设计 Gate：**REWORK**。

已稳定的上位设计：

- HyAgent 产品定位；
- ADS 作为工程治理内核；
- Human / 负责人 / 执行者主责任闭环；
- 需求理解与 Design Baseline；
- 领域解决方案模型；
- Workspace 基本信息架构；
- 两层验收；
- Experience 生命周期；
- 垂直切片和六项阶段 Gate。

继续收敛的重点：

- 用 HyAgent 自身开发过程完成递归自验证；
- 用 Huayan、HyRemoteView 两个真实项目进一步回放本文模型；
- 合并或削减与本文重复的 supporting 文档；
- 完成全部 Human-facing 文档中文主称整改；
- 增加“从一句需求到可验收产品结果”的产品场景宣传图；
- 形成最终 Human Design Review Summary；
- Human 通过产品设计后，才进入技术架构设计。
