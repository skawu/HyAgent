# HyAgent 产品设计文档 V1

> 文档状态：**SUPERSEDED / HISTORICAL CANDIDATE**  
> 历史状态：V1 曾作为 Human Review Candidate；现已被 Human 批准的产品设计 V2 取代。  
> 当前有效产品设计：V2（批准原件 SHA-256 `e3cda9ebe1a4d5f8dc6b5370f61861d603d2eaefbcfc27af5b6f84c1a3588bd5`）。  
> 当前有效基线与变更门禁：见 [GitHub #149](https://github.com/skawu/HyAgent/issues/149)。  
> 事实地位：本文仅保留 V1 历史内容和形成过程，不再拥有当前产品定位、产品设计或技术实施定义权。

![HyAgent 产品总览](../assets/marketing/hyagent-product-overview-v1.svg)

![从一句需求到可验收产品结果](../assets/marketing/hyagent-demand-to-delivery-v1.svg)

---

## 1. 产品定义

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

它解决的不是“让模型多写一些代码”，而是软件工程中更完整的问题：

> **Human 用业务语言说明自己真正想要的功能、问题和结果；HyAgent 负责人系统理解需求、补全场景、形成设计和工程方案，组织执行者完成落地与验证；负责人基于真实 Evidence 做工程审查和返工；最后 Human 面对完整可体验结果进行最终验收。**

产品主闭环固定为：

`Human 提出需求 → HyAgent 负责人系统理解 → Design Baseline → 工程方案 → Task / Execution → Validation / Evidence → 负责人 Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

Human 不再承担普通任务调度、消息搬运、低价值确认和多个 Task 的人工结果整合。

---

## 2. 产品愿景

HyAgent 最理想的状态不是“自动写完所有代码”，而是让 Human 可以从真实业务目标开始工作。

Human 只需要说明：

- 想解决什么问题；
- 希望用户最终怎样使用；
- 哪些原则不能违反；
- 什么结果自己愿意接受。

其余大部分工程工作由 HyAgent 负责人持续承担：理解真实目标、查阅项目事实、描绘完整用户场景、发现遗漏边界、形成当前设计、组合领域能力、拆解 Task、组织执行、检查 Evidence、做 Review、发起普通 REWORK、形成 Delivery。

只有真正影响产品价值、核心范围、长期架构、高风险操作或最终验收的事项才重新请求 Human。

HyAgent 因此不是“一个更复杂的聊天式 Coding Agent”，而是一套围绕软件工程目标持续工作的产品。

---

## 3. 为什么需要 HyAgent

现有 Coding Agent、IDE Copilot、CI、自动测试已经显著提高单点开发效率，但复杂软件工程仍然存在大量 Human 中间劳动。

典型问题包括：

- Human 每次都要重新解释项目背景和约束；
- Human 把业务语言翻译成技术 Task；
- Agent 做完一个 Task 后 Human 再告诉它下一步；
- 多个 Agent、工程师、CI、设备、Repository 之间的信息靠 Human 搬运；
- 执行者自报完成，但没有足够 Evidence；
- Task 都关闭了，完整用户场景仍然不可用；
- PR 已经 merge，Human 才发现“不是自己想要的产品”；
- 同类工程问题重复试错，经验埋在聊天和个人记忆中；
- Agent、模型或 Session 一换，需求理解和项目事实需要重新恢复。

这些问题的根因不是“模型不够聪明”，而是**需求理解、设计、责任、执行、事实、审查、验收和经验之间没有形成稳定产品闭环**。

HyAgent 的价值就是把这段工程过程产品化。

---

## 4. HyAgent 与 ADS 的关系

ADS 与 HyAgent 的最终目的并不冲突。ADS 是 HyAgent 工程治理内核的前身、设计遗产和真实实验场。

ADS 已经通过 Huayan 与 Self-Hosting 验证了大量重要语义：

- Human / 负责人 / 执行者责任分离；
- Authority 与 Capability 分离；
- Goal / Task / Execution 不能混为一个对象；
- Result 不等于 Acceptance；
- Machine Validation 不等于 Semantic Review；
- 执行者自报不能替代 Evidence；
- `PASS / REWORK / HUMAN_DECISION` 作为稳定顶层 Gate；
- Accepted / Candidate / Superseded 必须区分；
- Provider-neutral；
- Project Profile；
- Knowledge / Skill / Experience 生命周期；
- fail-closed、安全写入边界、exact provenance；
- 垂直切片和真实使用驱动。

ADS 当前暴露的问题主要来自技术承载，而不是上述目标本身。例如，历史上 Contract、Authority、Result 和部分治理事实高度依赖 Chat、Issue、人工中转和执行纪律；仓库本地发现、机器强制、可信 telemetry、负责人连续性还不够成熟。

HyAgent 因此不推倒 ADS，也不整体搬运 ADS，而是：

> **继承 ADS 已验证的确定性治理语义，把 ADS 保留为内部工程治理内核；在其上增加需求理解、HyAgent 负责人能力、领域解决方案、Project Intelligence、Engineering Workspace、Delivery 和 Human 产品验收。**

稳定关系为：

`HyAgent = Human 产品体验 + HyAgent 负责人能力 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

ADS 负责回答：

> 当前动作是否被允许？当前事实是否可信？执行是否有界？Evidence 是否可追溯？Review / Acceptance Authority 是否正确？

HyAgent 负责人负责回答：

> Human 真正要什么？应该怎样设计？怎样组织工程交付？为什么当前结果值得交给 Human 验收？

---

## 5. 目标用户

HyAgent 面向长期维护、工程约束复杂、需要真实构建/设备/CI/多 Repository/多专业能力的软件工程场景，而不是只面向一次性代码生成。

### 5.1 产品 / 项目负责人

关心产品目标、当前版本是否真正可用、哪些问题需要自己决定、完整 Goal 是否可以验收。

### 5.2 技术 / 架构负责人

关心需求的工程理解、方案是否破坏系统一致性、关键技术边界、长期兼容和架构类 Decision。

### 5.3 一线工程师

关心当前 Task 要做什么、范围是什么、需要哪些上下文、怎样验证、失败原因是什么、什么时候需要人工接管。

### 5.4 领域能力维护者

维护某个专业领域的 Skill、Pattern、Validation Recipe、Failure Signature 和适用范围。

### 5.5 平台管理员

负责 Project 接入、Provider / Tool / Worker 能力登记、权限、安全、审计和平台运行状态。

个人高级开发者、专业软件团队和企业研发组织都可以使用 HyAgent，但首个产品切片优先验证“一个真实项目 + 一个 Human + HyAgent 负责人 + 有界 Executor”的完整闭环。

---

## 6. Human、负责人、执行者

用户身份和交付责任必须分开。一个人在不同 Goal 中可以承担不同责任。

### 6.1 Human

Human 对“为什么做”和“最终结果是否有价值”负责。

Human 主要负责：

- 描述问题、需求、目标和期望；
- 给出重要约束和不可接受结果；
- 处理真正的高影响 Decision；
- 对真实产品效果完成最终验收。

Human 不负责：

- 把产品需求拆成技术 Task；
- 在负责人和执行者之间转发消息；
- 对普通构建失败、补测试、局部返工逐项点“继续”；
- 替负责人做工程 Review；
- 自己汇总多个 Task 才知道产品做成了什么。

### 6.2 负责人（Owner）

负责人对完整 Goal 的工程交付负责。

负责人承担四类责任：

| 责任 | 具体内容 |
| --- | --- |
| 业务理解 | 理解真实目标、用户、现状、目标状态、场景、规则、边界、异常和验收 |
| 设计 | 维护当前 Design Baseline，对完整性、一致性、可追溯性负责 |
| 交付 | 形成工程方案、拆解 Task、管理依赖、选择 Executor、处理 Scope Drift 和普通 REWORK |
| 审查 | 基于 Change / Validation / Evidence 检查完整用户场景，形成 Engineering Acceptance 和 Delivery |

完整 Goal 默认只有一个当前主负责人。多个专业负责人可以参与，但不能让 Human 再次成为总协调者。

### 6.3 执行者（Executor）

执行者只负责已经明确、已经授权的 Task。

执行者可以是 Human 工程师、Coding Agent、本地 Agent、CI、测试 Worker、Build Worker、设备 Worker 等。

执行者负责实现、调试、构建、测试、验证或设备操作，并返回真实结果和 Evidence；不能自行改变 Goal、扩大 Scope、修改 Human Acceptance 或宣布完整 Goal 已完成。

---

## 7. HyAgent 负责人能力

“负责人”不能只是治理文档中的抽象角色。HyAgent 产品本身必须提供可以承担 Owner responsibility 的持续负责人能力，否则 Human 仍要自己做需求理解、Task Breakdown 和结果整合。

### 7.1 默认体验

普通 Goal 默认由 HyAgent 负责人承担 Owner responsibility：

1. fresh-read 当前有效 Project Facts、Accepted Design 和 Decision；
2. 吸收 Human 新 Requirement Evidence；
3. 更新整体理解和用户场景；
4. 形成或修订 Design Baseline；
5. 组合 Domain / Scenario / Skill / Experience；
6. 形成工程方案；
7. 拆解 Task 并组织 Executor；
8. Review / REWORK；
9. 形成 Delivery；
10. Human 最终验收。

### 7.2 Owner responsibility 不等于 Agent Instance

必须区分：

- Owner responsibility：谁对当前 Goal 工程结果负责；
- HyAgent Owner capability：平台提供的负责人能力；
- Agent / Model / Session：实现这一能力的运行载体。

模型更强、运行在本地、可以写代码，都不能自动生成 Authority。

### 7.3 Owner continuity

负责人不是一个聊天窗口。

Agent、模型、Session 或人员切换后，接管者必须能够恢复：

- Human 原始 Intent；
- 当前整体理解；
- 当前 Design Baseline；
- Decision；
- 工程方案；
- Task / Execution / Review；
- 风险与未知；
- Delivery 状态；
- Human Acceptance。

不能要求上一任负责人写一段自由文本总结再人工搬运。

### 7.4 Human 也可以成为 Owner

对于极小任务、高风险项目、组织强制人工 Owner 或 HyAgent 当前领域能力不足的情况，Human / 工程师可以承担 Owner responsibility。

即使如此，HyAgent 仍应提供项目事实、需求整理、Task Contract、Evidence、Review 和 Delivery 支持。

---

## 8. 需求理解：Conversation 是 Evidence，不是 Model

Human 的真实需求通常不是一次性 PRD，而是持续出现的一组证据：一句需求、一个截图、一次现场反馈、一个反例、对旧设计的纠正、一个不能违反的原则。

HyAgent 不允许采用：

`Human 说一点 → 负责人理解一点 → 文档补一点`

而采用：

`Requirement Evidence → 整体业务理解 → 用户场景综合 → Design Baseline → 按影响决定是否需要 Human Decision → 工程方案`

### 8.1 Requirement Evidence 来源

需求证据可以来自：

- Human 明确需求和纠正；
- 使用反馈；
- Screenshot / File / Prototype；
- Project Facts；
- Accepted Design / ADR；
- 已有代码和产品行为；
- Runtime / Device / Validation；
- Owner inference；
- 待验证 Assumption。

Human 明确事实、Project Fact、Owner inference、Assumption、Unknown 必须能区分，不能把负责人猜测显示成 Human 已确认结论。

### 8.2 四层需求理解

一个需求至少经过四层：

1. **字面需求**：Human 直接说了什么；
2. **真实问题**：为什么 Human 会提出这个需求；
3. **目标工作方式**：做成后用户怎样完成完整场景；
4. **系统性影响**：会影响哪些对象、页面、规则、生命周期、异常、兼容和验收。

只有完成第四层，才允许稳定进入工程设计。

### 8.3 Silent Dimension Discovery

负责人需要主动检查 Human 没有逐条说出、但成熟设计必须考虑的维度。

新功能通常检查首次使用、继续使用、编辑、删除、撤销、异常、兼容、自定义、验收；诊断问题检查复现、影响范围、假设、Evidence、排除路径、回归和长稳；迁移检查来源、目标、差异、数据、回滚和兼容。

这不是一个固定问卷，而是与 Domain / Scenario 相关的设计检查。

### 8.4 Impact Reconciliation

Human 新输入进入后，负责人先判断它影响哪些当前设计主题。

如果产品定位、场景、规则、对象、Scope、Acceptance、Workspace 或 Slice 被改变，就必须更新全部受影响设计，并让旧结论明确 superseded。

不允许通过“补充说明 1 / 2 / 3”长期堆叠互相冲突的设计。

---

## 9. 需求与设计工作区

需求理解不能只存在于负责人当前上下文中。它必须成为 Goal Workspace 的一级工作面。

### 9.1 Human 默认看到

- **我最初提出了什么**：保留原始需求，不被负责人改写覆盖；
- **HyAgent 当前怎样理解**：真实目标、目标用户、最重要场景、Scope、关键约束、Human Acceptance；
- **这次新增内容改变了什么**：新增、修改、删除 / superseded、仍未知；
- **现在需要我决定什么**：只显示真正 Human Decision。

Human 可以下钻 Evidence 和完整 Design Baseline，但默认不被内部事实表淹没。

### 9.2 负责人工作面

负责人维护：

- Requirement Evidence Inbox；
- 当前整体理解；
- 用户场景 / 诊断假设；
- 业务规则和边界；
- Assumption / Unknown / Decision；
- Design Baseline；
- Impact Reconciliation；
- 设计覆盖面与冲突。

产品不显示虚假的“需求完整度 92%”，而是明确告诉负责人哪些关键设计问题还没有答案。

### 9.3 Design Baseline

Design Baseline 是当前可用于工程方案的有效设计事实，至少包含：

- 当前整体理解；
- 核心场景；
- 规则与边界；
- 关键对象；
- Scope / Non-goals；
- Engineering Acceptance / Human Acceptance；
- Decision；
- 风险和未知；
- 对工程方案的约束。

进入工程方案前不要求所有 Unknown 消失，但剩余未知不能让当前工程方向失去意义，或者已经存在明确验证路径。

---

## 10. HyAgent 如何产出 Human 愿意审查的设计文档

HyAgent 不能把聊天摘要直接改成 Markdown 就称为“设计文档”。

设计文档来自 Design Baseline，而不是聊天顺序。

### 10.1 先 Design Pass，再 Editorial Pass

Design Pass 先完成：

- 用户和真实问题；
- 当前 / 目标工作方式；
- 核心用户场景；
- 对象与规则；
- 异常与恢复；
- Scope / Non-goals；
- 兼容；
- 决策；
- 验收。

Editorial Pass 再负责：

- 删除重复内容；
- 删除换一个产品名仍然成立的“正确废话”；
- 删除“赋能、智能驱动、全面升级”等空泛表达；
- 把“强大、智能、高效”换成可以判断的产品行为；
- 中文为主，必要英文 canonical term 首次定义即可；
- 宣传视觉负责快速理解，正文负责设计事实；
- 不用无依据的“90% 完整度”“95% 智能度”自评分。

### 10.2 文档质量 Gate

提交 Human 前，负责人至少检查：

- Understanding：是不是理解真实目标，而不是复述；
- Coverage：是否覆盖主场景、异常、兼容和验收；
- Coherence：章节和对象是否互相一致；
- Reality：是否有真实项目 / Evidence 支撑；
- Editorial：是否还有明显 AI 味和概念堆砌；
- Actionability：UX / Architecture / WBS 是否能继续；
- Recursive：HyAgent 自身是否已经使用这套方法完成当前设计。

Human 应看到一份成熟的 Design Review Candidate，而不是替负责人逐页补基本设计。

---

## 11. 从需求到交付的完整运行模型

### A. 需求进入

Human 通过自然语言、文件、截图、Issue、已有项目事实或运行反馈说明需求。产品先形成可追溯 Requirement Evidence，不立即创建 Task。

### B. 负责人理解与设计

负责人 fresh-read 当前事实，形成整体理解、核心场景、Scope、Non-goals、验收、Risk / Unknown 和 Design Baseline。

### C. 工程方案

负责人说明需要改变什么、复用什么、新增什么、主要风险、怎样验证以及怎样保护兼容和已有场景。

### D. Task Breakdown

Task 按可独立交付和验证的工程结果拆分，不按文件数量机械拆。

每个 Task 至少明确：Goal、Scope、禁止范围、依赖、Baseline、Required Work、Validation、Evidence、Stop Conditions、Owner、Executor 和当前 Slice 关系。

### E. Execution

Executor 在授权边界内连续工作。普通失败优先修复、重试或返回 Owner，不直接升级 Human。

### F. Validation / Evidence

结果需要真实 Evidence，例如 commit / diff、build / test、runtime / device result、screenshot / recording、provider readback、structured result 或 Human observation。

Agent summary 可以解释 Evidence，但不能代替 Evidence。

### G. Owner Review / REWORK

负责人检查 Design Baseline、Scope、Validation、Evidence、回归、项目架构和完整用户场景。

普通 REWORK 在负责人和 Executor 之间闭环。

### H. Engineering Acceptance

负责人确认工程结果已经达到可交付条件，但这还不是 Human 最终验收。

### I. Delivery

负责人把多个 Task / Execution / Review / Evidence 组织成 Human 可以直接理解和体验的交付结果。

### J. Human Product Acceptance

Human 判断“这是不是自己真正要的产品结果”，而不是检查底层工程过程。

### K. Experience

真实工作中的 Skill / Pattern / Validation Recipe / Failure Signature / Experience 先进入 Candidate，经 Replay / 再验证后才允许进入长期资产。

---

## 12. 核心产品对象

| 对象 | 作用 |
| --- | --- |
| Project | 一个长期产品 / 工程项目，不等于单一 Repository |
| Product Slice | 当前阶段用户真正可以得到的完整价值 |
| Goal | Human 最终关心和验收的完整结果 |
| Requirement Evidence | Human / Project / Runtime 等来源的需求证据 |
| Design Baseline | 当前有效的产品 / Feature / 问题设计事实 |
| Decision | 影响产品、Scope、架构、风险或 Acceptance 的重要决定 |
| Task | 负责人拆出的可执行工程单元 |
| Execution | Task 的一次实际执行尝试 |
| Change | 实际发生的工程变更 |
| Validation | 对结果进行验证的过程 |
| Evidence | 支持 Review / Acceptance 的真实证据 |
| Review | 负责人对工程结果的判断 |
| Delivery | Goal 提交 Human 验收时的完整交付视图 |
| Acceptance | 工程 / Human 对结果是否达到交付条件的确认 |
| Domain | 长期稳定的专业工程领域 |
| Scenario | 某个领域内的具体工程情境 |
| Skill | 可复用、可验证、带适用范围的专业工程能力 |
| Pattern | 经验证的设计 / 处理方式 |
| Validation Recipe | 怎样证明一类结果正确 |
| Failure Signature | 怎样识别已知失败模式并快速排查 |
| Experience | 从真实工程实践中沉淀、经过验证的长期经验 |
| Project Profile | 项目差异、规则、环境和能力的项目事实契约 |

稳定边界：

`Goal != Task != Execution`

`Validation != Evidence`

`Review != Acceptance`

`Delivery != Artifact`

`Engineering Acceptance != Human Product Acceptance`

`Merge != Completed`

`Skill != Prompt`

`Experience != Chat History`

---

## 13. ADS 工程治理内核

ADS 负责确定性治理，包括：

- Authority / Capability separation；
- Task / Execution / Change / Review / Acceptance 等治理语义；
- Execution Contract；
- Assignment 与 bounded execution；
- Claim / Lease / writer / workspace safety（具体模式需要时）；
- Gate / Policy；
- Validation / Evidence provenance；
- Review / Acceptance authorization；
- Release / Successor / completion integrity；
- idempotency / exactly-once 约束；
- Provider-neutral engineering semantic；
- Project Profile contract；
- Version / Compatibility / Conformance；
- Knowledge asset identity / lifecycle / provenance。

Requirement Evidence、Design Baseline、HyAgent Owner Capability 和 Delivery 属于 HyAgent 上层产品能力；它们使用 ADS 已验证的 provenance、supersession、Authority 等原则，但不应被塞回 ADS Core 形成新的大一统内核。

---

## 14. 领域解决方案

HyAgent 的专业能力组合模型保持：

`Domain × Scenario × Project × Task`

### Domain

长期专业工程能力，例如 Qt / QML、C++ / CMake、Embedded Linux、Rockchip、Multimedia、Streaming Media、Web、Digital Twin、Industrial Edge。

### Scenario

某个 Domain 内的具体工程情境，例如 Qt Embedded、QML Performance、Device Tree Debugging、Rockchip Multimedia、Streaming Diagnostics。

### Project

当前项目自己的架构、版本、规则、环境、安全、设备、兼容和代码外发边界。

### Task

决定本次真正需要哪些知识、Skill、Failure Signature、Validation Recipe 和工具能力。

领域解决方案首先服务负责人。负责人需要知道推荐了什么、为什么匹配、适用于什么版本、与 Project Facts 是否冲突、经验来自哪里、怎样验证。

Executor 只得到当前 Task 的最小充分上下文，不默认加载整个组织知识库。

---

## 15. Project Intelligence 与 Project Onboarding

HyAgent 必须长期理解“当前项目真实是什么”，不能每次让 Human 重新解释。

Project Intelligence 至少包含：

- 产品定位与 Scope；
- 主要用户与当前 Slice；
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
- 安全与源码外发边界。

Project Facts 不是一段不断增长的 System Prompt，而是一组可追溯、可更新、可区分当前 / Candidate / Superseded 的项目事实。

长期产品还需要 Project Onboarding：创建 / 导入 Project，连接 Repository、文档、CI、设备和其他事实源，建立初始 Project Facts、安全规则、Authority、执行能力，然后创建第一个 Goal。

Slice 0 可以以前置“项目已接入”为条件，因此完整 Project Onboarding 不阻塞首个真实可用版本。

---

## 16. Engineering Workspace

Engineering Workspace 是 HyAgent 的主要产品入口。它首先是工程工作空间，其次才是聊天入口。

### 16.1 顶层入口

最终产品主要围绕：Home、Projects、Goals、Domains & Skills、Experience、Administration 组织。Slice 0 可以合并页面，但业务对象不应因此合并。

### 16.2 Human 首页

优先显示：

- 需要我决定；
- 等待我验收；
- 我关注的 Goal；
- 最近完成；
- 当前 Slice 的真实使用反馈。

Human 默认不看几十个底层 Task 和日志。

### 16.3 负责人首页

优先显示：

- 当前负责 Goal；
- 新进入但尚未综合的 Requirement Evidence；
- 当前 Design Baseline / Risk；
- 可执行 Task Pool；
- 正在执行；
- 等待 Review；
- REWORK；
- Human Decision；
- 当前 Slice 端到端完成情况；
- 重复 Failure Signature。

### 16.4 Executor 首页

优先显示：

- 当前授权 Task；
- Scope / Constraints；
- 必要 Project Context；
- Validation / Evidence；
- Workspace / Environment；
- Stop Conditions；
- Result 提交入口。

没有当前授权工作时，Executor 不因为“空闲”就获得消费 future backlog 的 Authority。

### 16.5 Goal Workspace

Goal Workspace 是 Human 与负责人最重要的共享页面。

推荐业务结构：

`概览 → 需求与设计 → 工程方案 → 任务与执行 → Review / REWORK → Delivery → Human Acceptance → Experience`

概览直接比较 Human 原始需求、HyAgent 当前理解、目标用户场景、Scope / Non-goals、Risk、当前状态和 Human Decision。

需求与设计展示 Evidence、当前理解、场景、Design Baseline 和影响协调。

工程方案展示方案、关键取舍、影响范围、验证和风险。

任务与执行展示 Task 依赖、Executor、Validation、Evidence 和是否阻塞 Goal。

Delivery 与 Human Acceptance 让 Human 直接体验和验收完整结果。

### 16.6 Task Workspace

Task Workspace 固定展示 Task Contract，不能把 Goal、Scope、Baseline、Required Work、Validation、Evidence、Stop Conditions、Owner、Executor 和 Workspace 状态藏在聊天评论里。

---

## 17. Human Decision

Human Decision 不是 continue button。

只有以下问题才应中断 Human：

- 产品定位变化；
- 用户价值或 Scope 需要取舍；
- 两个合理方案存在长期架构差异；
- 高风险或不可逆操作；
- 安全 / 合规边界；
- 最终 Acceptance 标准发生冲突；
- Human 明确保留决策权的事项。

结构化 Decision 应包含：问题、为什么现在必须决定、选项、每个选项的影响、负责人建议、不决策的后果。

不是所有 Design Baseline 都要求 Human 审批。低风险细化由负责人继续；只有高影响变化才升级 Human。

---

## 18. Review、REWORK、Delivery 与两层验收

### 18.1 Owner Review

负责人检查：是否符合 Design Baseline、Scope 是否正确、Validation 是否充分、Evidence 是否可信、是否存在回归、是否符合项目架构、完整用户场景是否成立。

### 18.2 REWORK

普通 REWORK 在负责人和 Executor 之间完成。负责人给出问题、Evidence、期望修正和再验证条件，不要求 Human 转述。

### 18.3 Engineering Acceptance

负责人确认当前结果工程上已经达到可交付条件，但不替代 Human 最终价值判断。

### 18.4 Delivery

Delivery 至少包含：

- 原始目标；
- 实际做成了什么；
- 已成立的用户场景；
- 可直接体验入口 / 环境 / 设备 / Demo / 验证步骤；
- 与原始需求对应关系；
- 关键设计决定；
- 主要验证事实；
- 已知限制；
- 剩余 Risk；
- Human 最值得检查的验收点。

Delivery 不等于构建 Artifact，而是完整 Goal 的 Human-facing 交付视图。

### 18.5 Human Product Acceptance

Human 判断：

- 这是不是自己真正要的结果；
- 实际使用方式是否符合预期；
- 产品价值是否成立；
- 当前限制是否可以接受；
- 是否愿意接受进入下一阶段。

即使 Build / Test / PR 全部 PASS，只要真实产品效果不对，Goal 就没有完成。

Human Reject 后，负责人先区分需求理解错误、设计问题、实现缺陷、Scope 变化、Acceptance 变化还是新需求，再决定回到 Design Baseline、直接 REWORK 或创建新 Goal。

---

## 19. Knowledge、Experience 与 Failure Attribution

HyAgent 不把聊天历史当组织经验。

长期工程资产包括 Rule、Skill、Pattern、Validation Recipe、Failure Signature、ADR / Decision、Task Template、Reference Task、Experience。

一次成功只能形成 Candidate。

经验晋升前至少要说明：

- Project-specific 还是 Generic；
- 适用版本和环境；
- 是否 Replay；
- 是否在第二个 Task / Project 中再次成立；
- 是否存在反例；
- 应更新已有资产还是新增资产。

生命周期保持：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

并允许 `REJECTED`。

失败也不能全部归因于“模型不够聪明”。至少区分 Requirement / Contract、Owner / Design、Executor / Agent、System / Governance、Project Fact / Context、Tool / Environment、Provider、Knowledge 等类别，并保留 Evidence 与 corrective layer。

---

## 20. 三个 Reference Case

### 20.1 HyAgent 自身

持续 Human 输入跨产品定位、ADS Heritage、业务优先级、责任模型、文档、语言和视觉。当前产品设计要求负责人把它们综合为一套当前有效 Design Baseline，并让旧的 migration-first、technology-first 和 Candidate/Accepted 混淆明确 superseded。

验证：Requirement Evidence、Impact Reconciliation、Owner continuity、canonical output、Product Design Delivery。

### 20.2 Huayan Designer

Goal：模型组件拖入后自动形成实例、绑定和默认动作，同时保持模型驱动、可编辑、自定义和旧工程兼容。

负责人必须主动覆盖首次使用、继续编辑、复制 / 删除 / 撤销、自定义模型、Designer / Runtime 一致性、老工程兼容和 Human 最终体验。

最终 Human 验收真实 Designer 使用结果，而不是 Schema / QML / Runtime Task 列表。

### 20.3 HyRemoteView

Goal：定位并修复工业设备远程画面偶发停滞，不能破坏正常设备稳定性。

负责人维护现象、复现、假设、Evidence、已排除方向、修复约束、回归和长稳。一个假设被 Evidence 证伪也是有效结果，不要求 Human 决定下一步“再试哪个模块”。

最终 Delivery 面向原问题、已确认原因、修复效果、目标设备验证和剩余边界。

三个案例证明：业务内容不同，但 Human → 负责人 → ADS 治理 → Executor → Delivery → Human Acceptance 的责任闭环可以复用。

---

## 21. 产品切片

系统设计面向最终愿景，但实现必须按真实可用垂直切片推进。

每个 Slice 同时满足：

- **Usable**：真实用户能够完成目标场景；
- **Repeatable**：第二次不需要重新发明流程；
- **Observable**：关键状态、失败和结果可观察；
- **Verifiable**：结果有 Validation / Evidence / Review；
- **Bounded**：当前明确不支持什么；
- **Learned**：已经从真实使用得到下一阶段输入。

### Slice 0：单项目完整交付闭环

前提：一个真实 Project 已经接入 HyAgent。

验证：

`Human Goal → HyAgent Owner → Design Baseline → Task → Executor → Evidence → Review / REWORK → Delivery → Human Acceptance`

至少完成一个真实 Feature、一个真实 Bug / 诊断、一次真实 REWORK、一次 Human 最终验收。

首版不要求完整 Project Onboarding、大规模自动任务池、多组织 / 多租户、自动经验晋升、多模型路由、分布式 Worker、完整 Domain Marketplace、多 Provider 全覆盖。

### Slice 1：多 Task / 多 Executor

验证中等复杂 Goal 可以由多个 Executor 协作完成，同时一个 Owner 对完整 Goal 负责。

### Slice 2：专业领域能力复用

验证 Skill / Pattern / Failure Signature / Validation Recipe 能真实提高同类任务质量和效率。

### Slice 3：跨项目复用

验证 Huayan、HyRemoteView 等不同项目共用核心产品语义，通过 Project Facts 表达差异，不修改 Core。

后续 Slice 由真实使用摩擦决定，不预先冻结。

---

## 22. 产品业务指标

产品指标围绕“Human 是否更少参与低价值协调、结果是否更可靠”设计。

### Human 视角

- 一个 Goal 中 Human 被中断次数；
- 不必要 Human Escalation；
- 从需求到第一次可实际体验结果的时间；
- Delivery 第一次提交后的 Human Acceptance 情况；
- Human 是否愿意继续用 HyAgent 完成下一 Goal。

### 负责人视角

- 因需求理解错误导致重新设计次数；
- 新输入发生后遗漏影响面的次数；
- 因 Task Contract 不清导致返工比例；
- Executor 首次结果通过 Review 的情况；
- REWORK 轮次；
- Scope Drift；
- 单 Task 都 PASS 但 Goal 组合失败次数。

### Executor / System 视角

- 有效 Contract 下执行成功情况；
- Required Evidence 完整率；
- Validation Failure 是否能正确归因；
- 可恢复 Retry；
- Environment / Provider Block。

### Knowledge / Experience 视角

- Skill 复用情况；
- Failure Signature 是否缩短诊断；
- Candidate 最终接受 / 拒绝；
- Cross-project reuse 是否成功。

不使用没有真实依据的“AI 自评 90%”“智能度 95%”作为产品指标。

---

## 23. 当前明确不做

当前产品设计不把以下内容写成首版必须具备或已经具备的能力：

- 完全无人值守的软件研发；
- Agent 自主改变产品方向；
- Agent 自主修改 Human Acceptance；
- 所有任务默认自动领取；
- 一次任务成功自动晋升组织经验；
- 把所有工程知识塞进单个 Prompt；
- 把聊天历史当正式事实库；
- 把 GitHub / GitLab 某个平台字段当通用产品模型；
- 为了“先进”提前绑定数据库、消息总线、模型 SDK、前端框架或微服务架构；
- 为了角色形式强制 Human、Owner、Executor 必须是三个不同主体。

---

## 24. 对下一阶段技术架构的业务输入

Human Product Design Gate 通过后，Architecture Design 必须回答，但当前文档不提前选择技术：

- canonical facts 如何持久化并支持 supersession；
- Owner continuity 如何脱离单次 Session；
- Requirement Evidence / Design Baseline 如何版本化、比较和追溯；
- HyAgent Owner Capability 如何跨模型 / Session 持续工作；
- Execution Contract / Result / Evidence 如何可靠传递和校验；
- Accepted / Candidate / stale facts 如何机器区分；
- bounded execution 与 future Worker acquisition 如何共享统一 Contract；
- Project Facts 如何组织、更新和 fresh-read；
- Project Onboarding 如何建立初始 facts / authority / capabilities；
- Domain / Skill / Experience 如何做版本、适用范围和 provenance；
- Provider-neutral semantic 与 GitHub / GitLab Binding 如何隔离；
- machine validation 与 semantic review 如何分层；
- telemetry provenance 如何区分 tool / provider / agent / human；
- Human Workspace 如何隐藏底层治理复杂度；
- Delivery 如何聚合事实而不复制底层 canonical state；
- Local source / device / external model 的 trust boundary 如何建立；
- 单机版本如何演进到团队 / 企业级使用。

技术架构必须逐项追溯到这些业务要求，不能用框架名称替代问题回答。

---

## 25. 文档、语言与项目事实规则

HyAgent 后续所有给 Human 看的正式内容以中文为主；必要英文只保留品牌、稳定 canonical term、代码 / 协议 / 状态标识和原始 Evidence。

代码实现和机器字段以英文为主；代码注释以中文为主，优先解释设计意图、边界和为什么这样实现，而不是逐行翻译代码。

Chat 用于需求、业务讨论和 Human Decision。正式设计、视觉素材、ADR、Review、Evidence、Acceptance 和项目结论必须落入 GitHub / Project Facts，Chat-only 内容不算正式交付。

当前文档主次见 [`product-design-document-map.md`](product-design-document-map.md)。

---

## 26. Product Design Gate

当前产品设计已经完成：

- 三轮 HyAgent / Huayan / HyRemoteView 真实案例回放；
- ADS Heritage 系统复盘；
- ADS Core 与 HyAgent 产品对象逐项语义映射；
- 需求与设计工作区；
- HyAgent 负责人能力；
- Delivery 与 Human Product Acceptance；
- Goal 生命周期整改；
- 唯一主设计文档与 supporting 文档状态收敛；
- Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive 七类质量 Gate。

质量 Gate 结论：**PASS CANDIDATE**。

这不表示软件已经实现，也不表示技术架构已经通过；只表示当前产品设计已经达到值得 Human 正式验收的状态。

Human Product Design Gate 通过后，下一阶段才进入：

`技术架构设计 → 技术选型 → Capability Map → Slice 0 WBS → 实现`
