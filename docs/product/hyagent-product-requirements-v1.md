# HyAgent 产品需求文档 V1

> 文档状态：**CANDIDATE PRODUCT REQUIREMENTS BASELINE / REWORK**  
> 关联：#82  
> 下游产品设计：`hyagent-product-design-v2.md`  
> ADS 复盘：`ads-governance-review-requirements-product-v1.md`  
> Internal Architecture：HOLD  
> Technology Selection：HOLD  
> Implementation WBS：HOLD  
> 事实地位：本文定义 HyAgent 当前候选产品需求集合。当前产品方向有效，但 Requirement Evidence provenance、逐项 lifecycle/status、Acceptance Contract 和 deterministic validation 尚需 REWORK；在完成 ADS Gate 前不得视为 Accepted Requirement Baseline。

---

## 0. 文档目的与事实层级

HyAgent 的正式事实链固定为：

`Requirement Evidence → Product Requirements → Product Design → Internal Technical Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

各层职责不同：

| 层级 | 回答的问题 | 不应该回答的问题 |
| --- | --- | --- |
| Requirement Evidence | Human / Project 实际表达了什么、观察到了什么 | 不直接成为产品方案 |
| Product Requirements | 用户为什么需要、必须具备什么、怎样算满足 | 不决定具体 UI / Framework / Database |
| Product Design | 产品如何让用户完成工作、产品对象与工作面是什么 | 不提前冻结内部实现技术 |
| Technical Architecture | 系统如何组织责任、事实、运行时、信任和扩展 | 不重新定义用户需求 |
| Detailed Design | 组件、接口、数据、交互、状态、异常怎样具体实现 | 不扩大需求范围 |
| Implementation | 代码、配置、部署、迁移 | 不反向修改产品事实 |
| Validation / Evidence | 实际结果是否满足设计和需求 | 不以执行者自报替代证据 |
| Acceptance | Engineering / Human 是否接受 | 不等于单个 Task PASS |

如果下游发现需求不可实现、代价不可接受或存在重大冲突，必须形成 Decision / Impact Reconciliation，再修改上游正式事实；不允许通过实现细节静默改变需求。

> ADS REWORK 注：以下 Requirement 内容继续作为当前候选需求输入，但在 `Requirement Evidence Ledger + metadata normalization + deterministic validator` 完成前，不把整份文档视为 Accepted Baseline。Human 已明确确认的单项产品决策仍保持其原有 Authority，后续将通过逐项 provenance/status 明确记录，而不是被文档整体 Candidate 状态覆盖。

---

# 第一部分：需求背景

## 1. 背景与问题

现代 Coding Agent、IDE Copilot、自动测试和 CI 已经显著提高单点执行效率，但复杂软件工程中仍存在大量没有被产品化的中间责任：

- Human 需要持续补项目上下文；
- Human 把业务目标翻译成技术 Task；
- Agent 做完一个 Task 后等待 Human 指示下一步；
- 多个 Agent、工程师、CI、设备和 Repository 之间靠 Human 搬运结果；
- Build/Test 失败后频繁请求 Human “继续”；
- Agent 自报完成与真实工程 Evidence 混淆；
- Task、PR、Build 都 PASS，但完整用户场景仍可能不可用；
- Session、Agent、Model 切换后，目标理解和工程责任容易丢失；
- 同类问题反复试错，经验难以积累为可复用专业能力；
- 用户最终要自己重新整合设计、代码、测试、设备状态和风险才能判断是否可交付。

核心问题可以概括为：

> **现有 Agent 普遍擅长完成局部任务，但完整工程 Goal 的持续责任仍主要由 Human 承担。**

HyAgent 的产品需求来自这一责任断裂，而不是来自“还需要一个更强的聊天机器人”。

---

## 2. 产品目标

### PR-G-001：从真实 Goal 开始工作

**需求：** Human 应能够直接表达真实产品目标、工程问题、现象、约束和期望结果，而不需要先拆解为技术 Task。

**优先级：** P0  
**来源：** HUMAN_CONFIRMED / PRODUCT_VISION  
**验收语义：** 至少在 Feature 与 Bug/Diagnosis 两类真实场景中，Human 可以从业务/工程语言创建 Goal，后续 Task 由 HyAgent 负责人组织。

### PR-G-002：持续对完整工程结果负责

**需求：** HyAgent 必须对一个完整 Goal 从理解、设计、工程组织、验证、Review、REWORK、Delivery 到 Human 最终验收保持持续责任，而不是只完成一次 Prompt 或单个 Task。

**优先级：** P0  
**来源：** HUMAN_CONFIRMED / PRODUCT_VISION  
**验收语义：** Goal 在跨 Session、失败、返工和多个 Execution 后仍保持同一责任链，直到进入 Human Product Acceptance 或合法终止。

### PR-G-003：Human 从普通调度中退出

**需求：** Human 不应承担普通任务调度、消息中转、重复上下文补充、普通失败重试和“继续”按钮职责。

**优先级：** P0  
**来源：** HUMAN_CONFIRMED  
**验收语义：** Build/Test/局部实现失败等普通工程问题可在 Owner↔Executor 闭环内继续推进；仅满足 Human Decision 条件时请求 Human。

### PR-G-004：最终回到真实产品结果

**需求：** 产品完成度必须以真实可体验结果和用户场景为中心，而不是以 Task 数量、PR Merge 或 Build PASS 为中心。

**优先级：** P0  
**来源：** HUMAN_CONFIRMED  
**验收语义：** Delivery 必须优先提供真实 Product / Runtime / Device / Preview / Demo / Before-After 等验收入口。

---

# 第二部分：目标用户与核心工作

## 3. 目标用户

### PR-U-001：产品/项目负责人

需要快速知道：

- 当前 Goal 是否仍符合产品目标；
- 什么真的需要自己决定；
- 什么已经可以验收；
- 真实产品结果是什么；
- 已知风险和限制是什么。

不应要求该角色阅读底层 Task、Worker、Build Log 才能理解产品状态。

### PR-U-002：技术/架构负责人

需要：

- 查看 Current Understanding 与 Design Baseline；
- 处理架构、兼容、安全、长期演进类 Decision；
- Review 关键 Evidence；
- 识别实现是否破坏产品或系统一致性。

### PR-U-003：一线工程师

需要：

- 清楚知道当前 Work/Task 的范围和目标；
- 获得最小充分项目上下文；
- 使用本地源码、IDE、Build、Test、Terminal、Device；
- 理解失败原因和 REWORK；
- 在需要人工接管时自然进入工程现场。

### PR-U-004：领域能力维护者

需要管理 Domain、Scenario、Skill、Pattern、Validation Recipe、Failure Signature、Experience 的适用范围、版本、来源和生命周期。

### PR-U-005：平台/组织管理员

需要管理 Team/Enterprise 的身份、策略、Provider、共享 Project、审计和组织级能力，但不应改变普通用户的 Desktop 产品心智。

---

## 4. 用户核心 Job-to-be-Done

### PR-J-001：接入一个真实工程项目

用户希望把本地目录、Repository、设计资料、Build/Test、Device/Runtime 等真实工程环境交给 HyAgent 理解，而不是手工填写大量配置表。

### PR-J-002：提出一个真实 Goal

用户希望直接描述功能目标、Bug、诊断问题、重构、发布或其他工程目标，并看到系统如何理解它。

### PR-J-003：尽早纠正理解偏差

用户需要随时对照 Human 原始表达、HyAgent Current Understanding 和 Current Design Baseline，避免“开发完成后才发现理解错了”。

### PR-J-004：让系统持续推进

用户希望普通拆解、执行、验证和返工由系统持续组织，只有真正高影响问题才被打断。

### PR-J-005：在真实工程环境中工作

工程人员需要直接访问本地源码、文件、Terminal、Build、Test、Device、Runtime、Diff、Logs 和 Evidence，而不是被限制在浏览器聊天窗口。

### PR-J-006：对关键 Decision 做高质量判断

用户需要看到问题、为什么必须决定、选项、影响、Evidence 和 Owner Recommendation。

### PR-J-007：直接验收真实结果

用户希望最终直接操作产品、设备或运行结果，并对照原始 Goal 和验收条件做 Accept / Reject / Scope Change。

---

# 第三部分：产品形态需求

## 5. 正式产品入口

### PR-FORM-001：Desktop-first

**需求：** HyAgent 的正式用户入口必须是 Desktop 软件工程工作台，而不是 Web Chat。

**优先级：** P0  
**来源：** HUMAN_CONFIRMED  
**验收语义：** Slice 0 的完整主路径可在 HyAgent Desktop 中完成，不要求用户打开浏览器产品。

### PR-FORM-002：Chat 是辅助能力

Chat 用于输入需求、补充背景、解释、追问和临时探索；不能承担 Project、Goal、Design、Decision、Evidence、Delivery、Acceptance 的唯一事实职责。

**优先级：** P0

### PR-FORM-003：Local 模式不依赖中央服务器

个人用户应能在本机完成核心产品闭环；源码、Build/Test、设备和敏感项目事实可以完全留在本机。

**优先级：** P0

### PR-FORM-004：前台关闭不等于责任消失

主窗口关闭、重开或崩溃后，已经授权的长期工作和正式事实不能随 UI Session 消失。

**优先级：** P0

### PR-FORM-005：Team / Enterprise 保持同一 Desktop 心智

Team/Enterprise 可以增加 Shared Service，但正式工作入口仍是 HyAgent Desktop；不能迫使用户学习第二套 Web 产品。

**优先级：** P1

### PR-FORM-006：充分利用桌面原生工作能力

产品应能够利用多窗口、多显示器、本地文件系统、拖拽、快捷键、Command Palette、系统通知、Terminal、IDE、Device、Workspace Layout 等桌面工作优势。

**优先级：** P0（核心工作台能力）/ P1（高级多窗口细节）

---

# 第四部分：Project 与 Onboarding 需求

## 6. Project

### PR-PROJ-001：Project 是长期工程环境

Project 必须承载比 Repository 更完整的长期工程上下文，包括产品定位、当前 Slice、Repos/Modules、Docs/ADR、Build/Test、Toolchain、Runtime/Device、Rules/Policy、Security Boundary、Domains/Skills、Known Failures/Risks。

**优先级：** P0

### PR-PROJ-002：Project 不等于单一 Repository

必须支持多 Repository、非代码资料、设备和运行环境；产品模型不能被 Git 仓库边界限制。

**优先级：** P0

### PR-PROJ-003：自动发现优先

Project Onboarding 应优先自动发现可机器识别的信息，只把高影响 Unknown 交给 Human 确认。

**优先级：** P0

### PR-PROJ-004：Project Facts 可修正、可失效、可追溯

用户或系统必须能够修正错误事实，并知道哪些事实 current、stale 或 superseded。

**优先级：** P0

### PR-PROJ-005：本地敏感边界

Onboarding 必须明确源码、凭证、设备数据、外部模型与 Provider 的数据边界；不能默认把所有项目内容上传外部服务。

**优先级：** P0

---

# 第五部分：Goal 与需求理解需求

## 7. Goal

### PR-GOAL-001：Goal 是 Human 可理解的顶层工作对象

Goal 表示 Human 真正想完成的产品/工程结果，而不是单个 Task、PR、Execution 或 Session。

**优先级：** P0

### PR-GOAL-002：Goal 保留原始 Intent

必须长期保留 Human 原始需求、纠正、关键约束和验收期望，不能被后续总结完全覆盖。

**优先级：** P0

### PR-GOAL-003：Goal 跨 Session 持续

关闭窗口、Agent/Model/Session 切换后，同一个 Goal 必须可恢复并继续。

**优先级：** P0

### PR-GOAL-004：Goal 支持不同工程类型

至少覆盖 Feature 与 Bug/Diagnosis；产品模型不应只适用于新功能开发。

**优先级：** P0

---

## 8. Requirement Evidence 与理解

### PR-REQ-001：Conversation 是 Evidence，不是最终模型

Human 的聊天、截图、文件、反馈、运行现象等作为 Requirement Evidence 保存和引用；不能将一段聊天历史本身当作当前产品设计。

**优先级：** P0

### PR-REQ-002：Current Understanding 必须可见

用户必须能看到 HyAgent 当前如何理解问题、目标用户、Current State、Desired State、场景、范围和约束。

**优先级：** P0

### PR-REQ-003：理解必须整体综合而非增量补丁

新输入到来后，应重新评估受影响的场景、范围、设计、Acceptance 和现有 Work，而不是简单向旧设计末尾追加一条。

**优先级：** P0

### PR-REQ-004：事实、推断、Assumption、Unknown 必须可区分

Human 明确事实、Project Fact、Owner inference、Assumption 和 Unknown 不得混为同一可信级别。

**优先级：** P0

### PR-REQ-005：Human Correction 优先

Human 对已有理解的明确纠正必须能覆盖旧推断或旧 Candidate 设计，并触发影响协调。

**优先级：** P0

---

# 第六部分：Design 需求

## 9. Design Baseline

### PR-DES-001：每个复杂 Goal 必须有 Current Design Baseline

Design Baseline 需要表达当前整体设计、用户场景、范围、Non-goals、约束、兼容、Acceptance、关键 Decision 与 Unknown。

**优先级：** P0

### PR-DES-002：Design 可版本化与 Supersede

Candidate、Accepted、Superseded 必须可区分；旧设计不能继续作为 current execution 依据。

**优先级：** P0

### PR-DES-003：原始需求、当前理解、设计可对照

用户应能清楚看到：Human 原始需求 → Current Understanding → Current Design Baseline → 当前真实交付状态。

**优先级：** P0

### PR-DES-004：Design 与正式设计文档保持同源

Workbench 中的结构化 Design 与导出的正式 Design Document 不能成为两套漂移事实。

**优先级：** P1

### PR-DES-005：下游变更必须可追溯到 Design

工程 Work、Review、Delivery 必须知道自己基于哪个 current Design Baseline。

**优先级：** P0

---

# 第七部分：责任模型需求

## 10. Human / Owner / Executor

### PR-ROLE-001：Human 保留产品价值与最终验收责任

Human 主要负责目标、关键约束、高影响 Decision 和 Human Product Acceptance。

**优先级：** P0

### PR-ROLE-002：HyAgent 默认提供 Owner Capability

普通 Goal 默认由 HyAgent 负责人承担完整工程交付责任，而不是要求 Human 自己做 Owner。

**优先级：** P0

### PR-ROLE-003：Owner Responsibility 不等于 Agent Instance

Owner responsibility 必须能够跨模型、Agent、Session 或人员切换持续存在。

**优先级：** P0

### PR-ROLE-004：Executor 只在授权边界内执行

Executor 不能自行改变 Goal、扩大 Scope、修改 Human Acceptance 或宣布完整 Goal Completed。

**优先级：** P0

### PR-ROLE-005：Human 可以显式接管 Owner

在高风险、极小任务或组织策略要求下，Human/Engineer 可以承担 Owner responsibility，HyAgent 仍提供事实、Evidence 和工作台支持。

**优先级：** P1

---

# 第八部分：Engineering 需求

## 11. Work / Task / Execution

### PR-ENG-001：Task 不等于 Execution

产品必须区分“要交付什么工程结果”和“一次具体执行尝试”。

**优先级：** P0

### PR-ENG-002：Goal 不等于 Task 集合

即使所有 Task 已关闭，Goal 仍必须经过完整场景 Review 与 Engineering Acceptance。

**优先级：** P0

### PR-ENG-003：受控执行

任何有副作用的工程动作必须有明确目标、范围、允许/禁止动作、验证要求、Evidence 要求和停止/升级条件。

**优先级：** P0

### PR-ENG-004：支持多类 Executor

至少支持 Owner Direct、Human Engineer、Coding Agent、Build/Test/CI、Device/Runtime 工具等执行方式，且不改变核心 Goal/Acceptance 语义。

**优先级：** P0

### PR-ENG-005：真实工程工具一等集成

Desktop 必须能围绕当前 Goal 连接 Terminal、Build、Test、Device、Logs、Diff、Preview 和 Evidence；不要求复制完整 IDE，但不能把这些能力降为外部手工步骤。

**优先级：** P0

### PR-ENG-006：普通失败自动进入工程闭环

Build fail、Test fail、局部实现问题等默认进入 Owner Review / REWORK，不请求 Human 决定是否继续。

**优先级：** P0

### PR-ENG-007：支持人工接管与外部 IDE

当专业工程师需要深度调试时，可以 Open in IDE / 接管 Action，但结果和 Evidence 必须重新回到 Goal。

**优先级：** P1

---

## 12. Validation / Evidence / Review

### PR-VER-001：Result 不等于 Acceptance

Executor 返回 done、命令成功或 Agent 自报均不能直接完成 Task/Goal Acceptance。

**优先级：** P0

### PR-VER-002：Machine PASS 不等于 Semantic PASS

Build/Test/CI PASS 只能作为 Validation Evidence，不能替代 Owner 对完整场景和需求的语义 Review。

**优先级：** P0

### PR-VER-003：Evidence 必须有来源

Evidence 至少需要知道来源、关联 Goal/Work/Execution、观察时间、可用性和必要的完整性信息。

**优先级：** P0

### PR-VER-004：Review 顶层结果稳定

负责人 Review 顶层结论保持：`PASS / REWORK / HUMAN_DECISION`。

**优先级：** P0

### PR-VER-005：REWORK 必须有可执行纠正信息

REWORK 至少应说明失败条件、Evidence、影响范围、期望纠正和下一次验证要求，不能只返回“再改一下”。

**优先级：** P0

---

# 第九部分：Human Decision 需求

## 13. Decision

### PR-DEC-001：Human Decision 必须稀缺

只有产品价值/范围、长期架构取舍、高风险/不可逆操作、安全合规、Acceptance 冲突或 Human 保留事项才应请求 Human。

**优先级：** P0

### PR-DEC-002：Decision 必须有完整判断上下文

每个 Decision 必须展示：问题、为什么现在必须决定、选项、影响、Evidence/Preview、Owner Recommendation、不决定的后果。

**优先级：** P0

### PR-DEC-003：Decision 结束后回到原 Goal

Human 做出决定后，系统应更新受影响的 Design/Scope/Acceptance/Work，并恢复 Goal 推进；不把 Decision 变成独立孤岛。

**优先级：** P0

---

# 第十部分：Delivery 与 Acceptance 需求

## 14. Delivery

### PR-DEL-001：Delivery 是 Goal 的 Human-facing 完整交付视图

Delivery 不是压缩包、PR、构建产物或报告文档本身，而是组织完整 Goal 结果供 Human 验收的工作面。

**优先级：** P0

### PR-DEL-002：真实结果优先

Delivery 第一优先级展示 Target Product、Runtime、Device、interactive Preview、Demo、Before/After 或其他真实可体验结果。

**优先级：** P0

### PR-DEL-003：Delivery 必须对照原始 Goal

必须能看到原始目标、Accepted Design、已完成场景、Non-goals、Known Limitations、Remaining Risks 和关键 Evidence。

**优先级：** P0

### PR-DEL-004：两层 Acceptance

必须区分 Owner Engineering Acceptance 与 Human Product Acceptance。

**优先级：** P0

### PR-DEL-005：Human Reject 可回到正确层级

Human Reject 后，系统应分类为需求理解、设计、实现缺陷、Scope Change、Acceptance Change 或 New Requirement，并回到对应层级，而不是默认继续修代码。

**优先级：** P0

---

# 第十一部分：Professional Capability 需求

## 15. Domain / Skill / Experience

### PR-CAP-001：专业能力按实际工程上下文组合

专业能力组织遵循：`Domain × Scenario × Project × Task/Work`，而不是把所有知识永久塞进 Prompt。

**优先级：** P1（模型稳定）/ Slice 0 最小支持

### PR-CAP-002：Skill 不等于 Prompt

Skill 必须具备稳定 identity、适用范围、版本、来源、输入/输出边界和必要验证。

**优先级：** P1

### PR-CAP-003：Experience 一次成功不自动 Accepted

真实 Goal 可以产生 Candidate Experience，但必须经过 Review/Validation/Promotion 才成为 Accepted 可复用能力。

**优先级：** P1

### PR-CAP-004：Failure Signature 可复用

同类失败、诊断路径和已知反模式应能积累为可复用的 Failure Signature，而不是只留在聊天历史。

**优先级：** P1

### PR-CAP-005：专业能力不污染治理核心

增加新的 Domain/Skill 不应要求重新定义 Goal、Evidence、Review、Acceptance 等核心产品语义。

**优先级：** P0 架构约束

---

# 第十二部分：Desktop 工作体验需求

## 16. Home 与导航

### PR-UX-001：Home 聚焦 Human Attention

打开 HyAgent 后，用户应快速知道：需要我决定什么、什么可以验收、哪些 Goal 正在推进、后台是否异常、如何开始新 Goal。

**优先级：** P0

### PR-UX-002：用户从 Project/Goal 开始，不从 New Chat 开始

New Chat 不应成为产品首页主入口。

**优先级：** P0

### PR-UX-003：同一 Goal 上下文贯穿 Design/Engineering/Decision/Delivery

用户切换工作面时不能失去当前 Goal 上下文。

**优先级：** P0

### PR-UX-004：多窗口/多显示器

Preview、Device、Evidence、Diff 等专业工作面应可在后续支持 Detach / Secondary Window / Multi-monitor，并保持同一 Goal Context。

**优先级：** P1

### PR-UX-005：Workspace Layout 可恢复

重开 Desktop 后应恢复 Project、Goal、正式工作上下文和必要布局，不依赖旧 Chat Session。

**优先级：** P0（上下文恢复）/ P1（高级布局）

---

# 第十三部分：Local / Team / Enterprise 需求

## 17. Local

### PR-LTE-001：Local 完整闭环

一个 Human + 一台工程机 + HyAgent Desktop + Local Background Capability，应能完成 Slice 0 全闭环。

**优先级：** P0

### PR-LTE-002：本地源码不出网

Project policy 必须允许源码、凭证、设备数据和 Evidence payload 留在本地；外部模型/Provider 仅获得允许的数据。

**优先级：** P0

## 18. Team

### PR-LTE-003：共享语义而非强制共享所有工程资产

Team 可共享 Project/Goal/Design/Decision/Review/Delivery/Evidence metadata，但源码、Build 环境和 Device 可以保持各自本地。

**优先级：** P1

### PR-LTE-004：多人协作不能重新让 Human 成为消息中转

跨工程师/Executor 协作应由系统组织事实和责任，不依赖 Human 手工搬运 Agent 结果。

**优先级：** P1

## 19. Enterprise

### PR-LTE-005：企业能力是扩展，不改变产品核心

企业身份、策略、审计、隔离、HA、私有模型和远程执行可以后置增加，但不能重新定义 Goal / Design / Evidence / Acceptance。

**优先级：** P1/P2

---

# 第十四部分：非功能需求

## 20. Continuity / Recoverability

### PR-NFR-001：Owner Continuity

Agent、Model、Session、进程切换后，系统必须能够恢复 Goal Intent、Current Design、Decision、Work、Review、Risk、Delivery State 和 Next Responsibility。

**优先级：** P0

### PR-NFR-002：Crash/Restart Recoverability

Desktop 或本地后台异常重启后，不能依赖模型记忆恢复正式项目事实。

**优先级：** P0

### PR-NFR-003：Background Continuity

已授权的长任务可以独立于前台窗口继续；用户必须能清楚区分关闭窗口、最小化后台、暂停和完全退出。

**优先级：** P0

---

## 21. Trust / Security / Privacy

### PR-NFR-004：Authority 与 Capability 分离

工具、Agent、Token 或运行位置具有能力不等于拥有当前 Goal 的 Authority。

**优先级：** P0

### PR-NFR-005：敏感数据最小外发

Secret/Credential 默认不得进入模型普通 Context；源码、设备数据和内部资料按 Project policy 控制外发。

**优先级：** P0

### PR-NFR-006：高风险 ambiguity fail-closed

当 Authority、Target、Current Design、高风险前置事实或安全边界无法确定时，应阻止危险 mutation，而不是猜测执行。

**优先级：** P0

### PR-NFR-007：局部故障支持 Degraded Mode

Optional Model、Provider、Search/Index、Telemetry 局部失败时，不应无条件阻塞整个 Goal；只停止依赖相关 fresh facts 或 capability 的动作。

**优先级：** P0

---

## 22. Traceability / Explainability

### PR-NFR-008：事实可追溯

高影响产品、设计、Decision、Evidence、Acceptance 需要可追溯到来源和当前状态。

**优先级：** P0

### PR-NFR-009：需求到交付端到端追溯

每条 P0 产品需求必须能追溯到 Product Design、Architecture、Detailed Design、Validation/Evidence；尚未形成的下游层必须明确标记 HOLD/TBD，不得伪造完成度。

**优先级：** P0

### PR-NFR-010：Human 不依赖 chain-of-thought

系统应通过正式事实、Evidence、Decision 和 Review 解释结果，不要求保存或展示模型私有推理链才能恢复项目。

**优先级：** P0

---

## 23. Usability / Attention

### PR-NFR-011：Human Attention 稀缺化

默认只在 Decision、Acceptance、显式纠正和真正异常接管时打断 Human。

**优先级：** P0

### PR-NFR-012：Human 默认看场景而非底层 Task

产品进度应优先表达用户场景/Acceptance 的完成状态，底层 Work/Execution 可下钻。

**优先级：** P0

### PR-NFR-013：专业工程师可下钻到底层事实

产品不能为了“简洁”把源码、Diff、Build/Test、Device、Logs、Evidence 变成黑盒。

**优先级：** P0

---

## 24. Extensibility / Portability

### PR-NFR-014：Provider-neutral

GitHub/GitLab/CI/Device/Model/Tool 等具体 Provider 不应定义 HyAgent Core product semantic。

**优先级：** P0

### PR-NFR-015：Model-neutral

产品不依赖单一模型供应商；模型选择不能改变 Owner Authority 或正式事实。

**优先级：** P0

### PR-NFR-016：Local → Team → Enterprise 语义连续

规模演进不得要求重新定义核心产品对象和用户主闭环。

**优先级：** P0

---

# 第十五部分：产品边界与 Non-goals

## 25. 当前明确不是

HyAgent 当前产品需求不要求：

- 成为一个通用聊天机器人；
- 成为完整 IDE 的替代品；
- 自动替 Human 做所有产品决策；
- 追求“无人软件开发”；
- 用多 Agent 数量体现产品价值；
- 把所有 Project 数据上传云端；
- 把所有 Knowledge 一次性塞进模型 Context；
- 将 GitHub Issue/PR 作为唯一 canonical state；
- 让每个 Task 都经过 Human 审批；
- 在 Slice 0 实现完整多租户、Marketplace、分布式 Scheduler、企业 HA、全自动 Experience Promotion。

---

# 第十六部分：阶段需求

## 26. Slice 0 — 单项目真实闭环

Slice 0 必须是用户真的可以使用的最小产品，而不是基础设施 Demo。

### 必须满足

- PR-FORM-001/002/003/004；
- PR-PROJ-001~005 的最小闭环；
- PR-GOAL-001~004；
- PR-REQ-001~005；
- PR-DES-001~005 的核心部分；
- PR-ROLE-001~004；
- PR-ENG-001~006；
- PR-VER-001~005；
- PR-DEC-001~003；
- PR-DEL-001~005；
- PR-UX-001~003/005 的核心恢复；
- PR-LTE-001/002；
- PR-NFR-001~016 中所有 P0。

### 至少验证的真实场景

1. 一个真实 Feature Goal；
2. 一个真实 Bug / Diagnosis Goal；
3. 至少一次普通 REWORK；
4. 至少一次真正 Human Decision；
5. 至少一次真实 Delivery 与 Human Product Acceptance；
6. 至少一次 Desktop/Session 重开后的 Goal Continuity。

## 27. Slice 1 — 多 Work / 多 Executor

增加：

- 同一 Goal 多 Work/Executor；
- 更完整的并发与隔离；
- Team collaboration 初步能力；
- 更成熟的 multi-window；
- remote/CI Executor。

## 28. Slice 2 — 专业能力复用

增加：

- Domain/Scenario/Skill Resolver；
- Validation Recipe；
- Failure Signature；
- Candidate Experience Promotion；
- 跨 Goal 复用验证。

## 29. Slice 3+ — 跨项目与组织

增加：

- 跨 Project 能力复用；
- Team/Enterprise Shared Service；
- Organization Policy；
- Audit/Identity/Remote Runtime；
- 企业级能力治理。

---

# 第十七部分：产品验收指标

## 30. 成功不是“Agent 调用了多少次工具”

产品成功至少关注：

### 30.1 Goal Completion Quality

- 完整用户场景是否可用；
- Human 最终验收是否通过；
- Reject 是否能正确回退到需求/设计/实现层。

### 30.2 Human Attention Cost

- 普通工程失败是否无需 Human；
- Human Decision 是否保持稀缺；
- Human 是否仍承担消息搬运和结果汇总。

### 30.3 Continuity

- Session/Model/Desktop 重启后是否恢复；
- Current Design / Decision / Work 是否保持一致；
- stale/superseded facts 是否被误用。

### 30.4 Engineering Trust

- Result 是否有 Evidence；
- Review 是否覆盖完整场景；
- Delivery 是否真实可体验；
- 高风险 mutation 是否受控。

### 30.5 Reuse Value

- 领域 Skill / Recipe / Failure Signature / Experience 是否减少重复试错；
- 复用是否有明确适用范围和来源。

当前阶段不在没有真实使用数据前虚构固定提升百分比。

---

# 第十八部分：需求变更治理

## 31. Requirement Lifecycle

正式 Product Requirement 使用：

`DRAFT → CANDIDATE → ACCEPTED → SUPERSEDED / REJECTED`

当前文档处于治理 REWORK。后续必须逐项标记 Requirement 当前 lifecycle；不能仅靠整份文档状态推断单条 Requirement 是否 Accepted。

Human 明确纠正优先于 Owner inference 和旧 Candidate 设计。

## 32. 新需求进入方式

任何新 Human 输入先成为 Requirement Evidence，然后执行：

1. 判断是否改变现有正式 Requirement；
2. 判断影响哪些 Product Design；
3. 判断影响哪些 Architecture / Detailed Design / Work；
4. 形成 Impact Reconciliation；
5. 只有需要 Human 取舍时进入 Decision；
6. 更新 PRD 与 Traceability；
7. Supersede 受影响旧事实。

禁止长期采用“补充说明 V1.1 / V1.2”堆叠而不收敛当前事实。

---

# 第十九部分：当前 Gate

## 33. Product Requirements Gate

ADS 复盘后的顶层结论：

> **REWORK**

进入 Human Requirements + Product Design 联合 Acceptance 前，必须先完成：

- Requirement Evidence Ledger 与 exact provenance；
- 每条 P0 Requirement lifecycle/status；
- 每条 P0 Requirement Acceptance Semantic；
- canonical priority normalization；
- Traceability baseline/version binding；
- deterministic requirement/traceability validation；
- Owner Semantic Review。

详细 REWORK Contract：

- `ads-governance-review-requirements-product-v1.md`

在 Owner Review 给出 `PASS` 前：

- Human Requirements/Product Acceptance：HOLD；
- Internal Architecture：HOLD；
- Technology Selection：HOLD；
- Technical Detailed Design：HOLD；
- Implementation WBS：HOLD。
