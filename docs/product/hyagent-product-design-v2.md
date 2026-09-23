# HyAgent 产品设计文档 V2

> 文档状态：**INTEGRATED PRODUCT DESIGN BASELINE / HUMAN REVIEW CANDIDATE**  
> 当前阶段：产品设计 V2 收敛  
> 正式用户入口：**HyAgent Desktop**  
> Internal Architecture：HOLD  
> Technology Selection：HOLD  
> Implementation WBS：HOLD  
> 事实地位：本文是 Desktop-first 决策后的**集成产品设计主基线**。V1 及其他专项文档继续作为设计来源、历史证据和细节展开；如与本文冲突，以本文为当前产品事实。  
> 关联：#81

---

## 0. 文档目的

本文不是“功能清单”，也不是“把已有几十份专项文档拼在一起”。

它要从一个用户能够理解和实际使用的产品出发，系统回答：

1. HyAgent 是什么；
2. 为什么需要它；
3. 谁使用它；
4. 用户安装以后看到什么、怎样开始、每天怎样工作；
5. 为什么正式入口是 Desktop，而不是 Web Chat；
6. Project、Goal、Design、Engineering、Decision、Delivery 怎样组成一套产品；
7. Human、Owner、Executor 各自负责什么；
8. 需求怎样从一句自然语言变成 Current Design Baseline；
9. 工程任务怎样执行、失败、验证、返工和验收；
10. 为什么 Human 不再是 Agent 的项目经理和“继续”按钮；
11. 专业领域知识、Skill 和 Experience 怎样真正进入工程工作；
12. Local / Team / Enterprise 怎样演进而不改变用户心智；
13. 哪些能力属于 Slice 0，哪些后置；
14. 后续内部技术架构必须支撑哪些不可妥协的产品事实。

本文的设计顺序固定为：

`最终产品愿景 → 用户工作方式 → 产品对象与工作面 → 完整产品闭环 → 产品边界 → 后续内部技术架构`

不允许再采用：

`已有 ADS / Agent / Web / Backend 有什么 → 产品就长成什么样`

---

# 第一部分：产品战略

## 1. 产品定义

HyAgent 是基于 ADS 工程治理语义，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

对用户而言，更直接的定义是：

> **HyAgent Desktop 是一个持续对完整软件工程 Goal 负责的智能工程工作台。**

它不是单纯的 Coding Agent，不是聊天式 Copilot，不是 Agent 编排 Dashboard，也不是把多个工具堆到一个桌面壳中。

它解决的是从真实目标到可验收工程结果之间的责任断裂问题。

Human 不再需要持续承担：

- 把业务需求拆成技术 Task；
- 每次重新补项目上下文；
- 在多个 Agent 之间搬消息；
- 一个任务做完以后告诉系统“下一步”；
- Build/Test 失败以后反复决定是否继续；
- 自己汇总 PR、日志、测试和设备结果；
- 最后再判断“所有 Task 都完成了，但产品到底能不能用”。

HyAgent 的主闭环固定为：

`Human Goal → 系统理解 → Design Baseline → Engineering Solution → Work / Execution → Validation / Evidence → Owner Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

### 1.1 一句话品牌价值

> **普通 Agent 完成一次任务；HyAgent 持续对工程结果负责。**

这句话不是广告层独立发明的口号，而是产品设计必须真正成立的事实。

---

## 2. 产品愿景

HyAgent 的终点不是“让 AI 自动写完所有软件”。

目标是让 Human 可以从真实产品目标和工程问题开始工作，并把大量低价值协调、上下文搬运、重复决策、结果汇总和普通返工交给系统承担。

理想状态下，Human 主要做四件事：

1. 说明真实目标；
2. 纠正系统对目标的理解；
3. 做真正影响产品价值、范围、安全和长期方向的 Decision；
4. 对真实产品结果完成最终验收。

HyAgent 负责人持续承担：

- fresh-read 项目事实；
- 理解 Human 意图；
- 补齐用户场景和边界；
- 形成和维护 Design Baseline；
- 组合领域能力；
- 形成工程方案；
- 拆解和组织 Work；
- 协调 Executor；
- 处理普通失败和 REWORK；
- 检查 Validation / Evidence；
- 形成 Engineering Acceptance；
- 组织 Delivery；
- 在合适时机把完整结果交给 Human。

---

## 3. 产品要解决的核心问题

现代 Agent 已经能够写代码、改文件、调用工具、运行测试，但复杂软件工程的主要问题逐渐从“单次执行能力不足”变成“工程责任没有被产品化”。

典型断裂包括：

### 3.1 Session 断裂

每次会话知道一部分，下一次又需要重新解释。

### 3.2 Goal 与 Task 断裂

一句真实需求被快速拆成多个 Task，但系统缺少对完整用户目标的持续责任。

### 3.3 Design 与执行断裂

Agent 能执行，但没有一个可持续维护的 Current Design Baseline。

### 3.4 Execution 与 Evidence 断裂

Executor 说“完成了”，但没有可信证据证明真实工程状态。

### 3.5 Task 完成与产品验收断裂

所有 Task 关闭、PR Merge、CI PASS，都不能保证用户真正想要的产品已经成立。

### 3.6 多工具与多执行者断裂

代码 Agent、CI、设备、测试、IDE、Git Provider 各自拥有局部事实，Human 被迫成为中间总线。

### 3.7 经验断裂

一次问题解决后经验留在聊天、日志和个人脑中，下一次重新试错。

HyAgent 的核心价值是把这些断裂重新连成稳定工程闭环。

---

## 4. 产品原则

### 4.1 Project 是长期工程环境

用户不是“新建一个聊天”，而是进入自己的工程项目。

### 4.2 Goal 是工作中心

Task 只是工程工作单元，不能替代 Goal。

### 4.3 Design 先于执行

Human 需求不能直接翻译成任务池。系统要先形成 Current Understanding 和 Current Design Baseline。

### 4.4 Chat 是交互能力，不是产品中心

聊天可以用于输入、澄清、解释和探索；正式工程事实必须进入 Project / Goal / Design / Decision / Evidence / Delivery。

### 4.5 Human 不做普通调度

Human 不是负责人和执行者之间的消息中转，也不是失败后的“继续”按钮。

### 4.6 Owner 对完整 Goal 负责

负责人必须持续承担从理解到 Delivery 的完整责任，不能只负责“生成下一条 Prompt”。

### 4.7 Authority 与 Capability 分离

Agent 能做某件事，不等于当前被允许做。

### 4.8 Result 不等于 Acceptance

Executor 完成、Build PASS、PR Merge 都不能自动完成 Goal。

### 4.9 Evidence 优先于自报

系统必须以真实工具、Provider、CI、设备、文件和 Human Observation 为证据来源。

### 4.10 普通失败内部闭环

普通 Build/Test/实现问题由 Owner Review / REWORK 继续推进；只有真正影响产品方向和风险边界的问题请求 Human。

### 4.11 Delivery 回到真实结果

最终先让 Human 看真实产品、设备、Runtime 或可运行结果，再看 Task 和 Evidence。

### 4.12 Desktop 是工作环境

HyAgent 的用户入口必须利用桌面专业工作方式，而不是让桌面客户端变成 Web Chat 壳。

---

## 5. 与 ADS 的关系

ADS 是 HyAgent 的工程治理前身、设计遗产和真实实验场，但不是目标产品架构模板。

HyAgent 继承的是 ADS 已经验证的稳定语义：

- Human / Owner / Executor；
- Authority != Capability；
- Goal != Task != Execution；
- Result != Acceptance；
- Machine Validation != Semantic Review；
- Executor Self-report != Evidence；
- PASS / REWORK / HUMAN_DECISION；
- Accepted / Candidate / Superseded；
- Provider-neutral；
- Project Profile；
- Knowledge / Skill / Experience lifecycle；
- stale / wrong workspace / ambiguous authority 时 fail-closed；
- provenance；
- real-use-driven vertical slice。

但以下历史实现不构成产品约束：

- Chat 搬运 Contract / Authority；
- 长 Prompt bootstrap；
- GitHub Issue 作为统一 canonical store；
- 固定 Worker Loop；
- universal Claim / Lease；
- 固定 branch 模型；
- 以单一状态机覆盖整个工程过程；
- 任何特定 ADS 目录、代码或服务形态。

稳定关系是：

`HyAgent = Desktop 产品体验 + 持续负责人能力 + Project Intelligence + 专业领域能力 + 真实工程执行 + Evidence / Delivery + ADS 治理语义`

---

# 第二部分：用户与产品形态

## 6. 目标用户

### 6.1 产品 / 项目负责人

需要知道：

- 当前产品目标是否被正确理解；
- 哪些 Goal 真正在推进；
- 哪些问题必须由自己决定；
- 什么已经可以体验和验收。

不希望看大量 Worker、Agent、Build Log 和底层 Task。

### 6.2 技术 / 架构负责人

需要深入：

- Design Baseline；
- compatibility；
- architecture impact；
- engineering risk；
- Evidence；
- Decision；
- Review。

### 6.3 一线工程师

需要：

- 当前 Work 做什么；
- Scope；
- Project Context；
- Validation；
- Evidence；
- Terminal / Build / Test / Device；
- 失败原因；
- 如何接管某个 Action。

### 6.4 领域能力维护者

维护 Domain、Scenario、Skill、Pattern、Validation Recipe、Failure Signature、Experience。

### 6.5 平台 / 企业管理员

面向 Team / Enterprise，负责身份、策略、安全边界、共享能力、审计和组织级专业资产。

---

## 7. 产品形态决策

Human 已确认 HyAgent 的正式用户入口采用 Desktop-first。

产品形态固定为：

> **Desktop-first Engineering Workspace + Local Background Runtime + Team / Enterprise Optional Shared Service**

### 7.1 Local

用户只安装 HyAgent Desktop。

个人模式不要求中央 HyAgent Server。

本地源码、凭证、Build/Test、设备、原始 Evidence 可以全部留在本机。

### 7.2 Team

每个正式用户仍然使用 HyAgent Desktop。

团队可以增加 Shared Service，同步允许共享的 Project / Goal / Design / Decision / Review / Delivery / Evidence metadata，并提供身份、权限、审计和远程执行协调。

### 7.3 Enterprise

仍然是同一个 Desktop 产品心智。

增加企业 Identity、Policy、Isolation、Private Model、HA、Remote Runtime 和组织级专业能力。

### 7.4 Web

Web 不属于当前主产品入口。

未来可以作为 Companion，用于：

- 通知；
- 轻量 Chat；
- 只读 Goal 概览；
- 简单 Decision；
- 简单 Acceptance；
- 组织 Dashboard。

但 Web 不能限制 Desktop 工作体验，也不能形成第二套产品语义。

---

## 8. 为什么必须是 Desktop-first

HyAgent 解决的是工作，不只是沟通。

真实软件工程同时涉及：

- 本地源码；
- 多 Repository；
- 文件系统；
- Terminal；
- Build / Test；
- IDE / Editor；
- Device / Runtime；
- Logs；
- Screenshot / Recording；
- Diff；
- 本地凭证；
- 多窗口；
- 多显示器；
- 长时间后台任务；
- Workspace Layout；
- Local Model；
- 离线 / 内网环境。

这些能力不应该永远作为浏览器外部的 Bridge。

产品原则：

> **Chat 更适合轻交互；HyAgent 要成为用户每天打开工作的工程软件。**

---

# 第三部分：用户心智与完整旅程

## 9. 用户对 HyAgent 的心智模型

用户不应该首先理解：

- Agent；
- Worker；
- Prompt；
- Workflow Engine；
- Scheduler；
- Token；
- Model Routing。

用户首先理解六个工作概念：

`Project → Goal → Design → Engineering → Decision → Delivery`

其中：

- **Project**：长期工程环境；
- **Goal**：这次真正要完成的产品/工程结果；
- **Design**：当前系统对目标的正式理解和方案；
- **Engineering**：真实工程执行与验证；
- **Decision**：必须由 Human 处理的高价值选择；
- **Delivery**：可以真实体验并最终验收的结果。

Chat、Task、Agent、Execution、Evidence 是支撑这些工作对象的能力。

---

## 10. 用户日常主路径

```mermaid
flowchart LR
    A[打开 HyAgent Desktop]
    B[进入 Project]
    C[提出真实 Goal]
    D[查看 / 纠正 Current Understanding]
    E[形成 Current Design Baseline]
    F[HyAgent 持续组织 Engineering]
    G{需要 Human Decision?}
    H[Decision]
    I[Owner Review / REWORK]
    J[Engineering Acceptance]
    K[Delivery]
    L[Human Product Acceptance]

    A --> B --> C --> D --> E --> F --> G
    G -- 否 --> I
    G -- 是 --> H --> F
    I --> F
    I --> J --> K --> L
```

Human 默认不参与 `F → I` 中的大量普通循环。

---

## 11. 第一次使用

### 11.1 启动

用户从 Windows / Linux 桌面启动 HyAgent Desktop。

不是打开浏览器，也不是看到一个空白聊天框。

### 11.2 Home

用户应在 5 秒内知道：

- 现在有什么需要我决定；
- 什么已经可以验收；
- 哪些 Goal 正在推进；
- 后台是否仍有工作；
- 哪个 Project 有风险；
- 怎样打开 Project / 创建 Goal。

### 11.3 打开项目

可以：

- 打开本地目录；
- 拖入工程目录；
- Clone 远程 Repo 到本地；
- 打开最近项目；
- 加入 Team Project 并绑定自己的本地 Workspace；
- 导入设计资料；
- 绑定 Runtime / Device。

### 11.4 Project Onboarding

HyAgent 主动发现：

- 产品定位和已有文档；
- Repository / Module；
- Build system；
- Test entry；
- Toolchain；
- Runtime / Device；
- Git Provider；
- ADR / Rules；
- Security boundary；
- Existing Goal / Design；
- 适用 Domain / Skill。

用户看到：

- 已发现；
- 需要你确认；
- 暂未发现 / 以后可补。

系统不能把可机器发现的事实全部转化为表单，让 Human 手工填写。

---

# 第四部分：Desktop Workspace

## 12. 主窗口总体结构

稳定产品职责如下：

```text
Native Title Bar
Global Context / Search / Command
Activity Rail + Workbench Tabs
┌──────────────────────┬──────────────────────────────┬────────────────────┐
│ Context Navigator    │ Main Work Surface            │ Inspector          │
│ Project / Goal       │ Goal / Design / Diff /       │ Assistant / Facts  │
│ optional/collapsible │ Preview / Decision / Delivery│ Skills / Evidence  │
└──────────────────────┴──────────────────────────────┴────────────────────┘
Bottom Engineering Panel
Terminal | Build | Test | Device | Logs | Problems | Evidence | Background
Status Bar
```

这是一套专业工程 Workbench，不是 Dashboard + Chat。

---

## 13. Home

### 13.1 目的

Home 负责分配 Human 注意力，而不是展示系统内部忙碌程度。

### 13.2 默认区域

- 需要我决定；
- 等待我验收；
- 正在推进的 Goals；
- 后台高价值状态；
- Project Risk / Blocker；
- 最近 Delivery；
- Recent Project；
- New Goal / Open Project。

### 13.3 不应出现为主视图的内容

- Agent 在线数量；
- Worker Queue；
- Token 使用；
- Task 完成率；
- PR 数量；
- CI 次数；
- “AI 正在思考”动画。

这些可以下钻，但不是 Human 主页价值。

---

## 14. Project Workspace

Project Workspace 回答：

> **这个工程现在真实是什么，我正在什么环境中工作？**

至少包含：

- Product / Current Slice；
- Goals；
- Accepted Design / ADR；
- Repositories / Modules；
- Local Workspace；
- Build / Test；
- Toolchain；
- Device / Runtime；
- Project Rules；
- Security Boundary；
- Domains / Skills；
- Known Risks / Failure Signatures；
- Team Sync 状态。

Project 不等于 Repository。

一个 Project 可以有多个 Repo、设备、运行环境和 Provider。

---

## 15. Goal Workspace

Goal Workspace 是 HyAgent 的核心产品页面。

Human 必须随时能够看到四层对照：

1. Human 原始需求；
2. HyAgent 当前理解；
3. Current Design Baseline；
4. 当前真实交付状态。

### 15.1 Goal 主要区块

- Original Intent / Requirement Evidence；
- Current Understanding；
- User / Problem / Desired State；
- User Scenarios；
- Scope；
- Non-goals；
- Constraints；
- Compatibility；
- Acceptance；
- Current Design Baseline；
- Scenario Progress；
- Risks；
- Open Decision；
- Engineering Readiness / Delivery Readiness。

### 15.2 Goal 不应该直接展示

用户刚输入一句需求后，不应该立即看到“已生成 23 个 Task”。

第一步必须是系统理解。

---

## 16. Requirement & Design 工作面

### 16.1 Requirement Evidence

需求不是一次聊天消息，而是一组持续积累的证据：

- Human 明确需求；
- Human correction；
- Screenshot；
- File；
- Prototype；
- Existing behavior；
- Project Facts；
- Runtime / Device Observation；
- Accepted Decision；
- Owner inference；
- Assumption / Unknown。

### 16.2 Conversation is Evidence, not Model

聊天记录可以成为证据，但不能等于当前需求模型。

系统必须持续把 Evidence 综合成 Current Understanding 和 Design Baseline。

### 16.3 四层理解

负责人至少理解：

1. Human 字面表达；
2. 真正问题；
3. Desired workflow / state；
4. 对产品其他部分的系统性影响。

### 16.4 Silent Dimension Discovery

系统根据场景主动检查可能遗漏的维度，例如：

- 第一次使用 vs 继续使用；
- 新项目 vs 旧项目；
- 正常路径 vs 异常；
- 单机 vs Team；
- compatibility；
- permissions；
- local-only data；
- failure recovery；
- acceptance。

但不把所有维度机械问给 Human。

### 16.5 Impact Reconciliation

Human 新输入到来后，系统不是“补一个段落”，而是检查它对以下对象的影响：

- product intent；
- users；
- scenarios；
- rules；
- objects；
- scope；
- acceptance；
- current Design；
- current Work；
- Delivery；
- stale documents / visuals。

被新结论取代的旧设计要明确 supersede / rewrite，而不是长期并存。

---

## 17. Design Baseline

Design Baseline 是当前 Goal 的正式产品/工程设计事实。

它必须：

- 有 Current / Candidate / Superseded 语义；
- 可以版本化；
- 可追溯 Requirement Evidence；
- 表达用户场景；
- 表达 Scope / Non-goals；
- 表达约束和兼容；
- 表达 Acceptance；
- 标明 Unknown / Decision；
- 可被 Owner、Executor 和 Review 恢复使用。

### 17.1 Desktop 表达

用户可以：

- 原始需求与 Current Understanding 并排；
- Current / Previous Design Diff；
- Design 与真实 Preview 并排；
- Drag & Drop 文件到 Evidence；
- 在同一 Goal 中切换 Design / Engineering / Delivery，而不丢 Context。

### 17.2 Design 文档

正式 Design Document 是 Design Facts 的 Human-readable representation，不应成为唯一存储模型。

---

## 18. Assistant / Chat

Chat 存在，但必须降为辅助交互面。

适合：

- 输入新需求；
- 补充背景；
- 解释设计理由；
- 追问当前状态；
- 解释 Evidence；
- 临时探索；
- 请求 Owner 说明下一步。

Chat 不负责：

- 保存 Goal lifecycle；
- 替代 Design Baseline；
- 充当 Task Database；
- 保存 Decision；
- 成为 Evidence Authority；
- 表达最终 Delivery；
- 维护 Owner continuity。

产品原则：

> **Conversation 可以浮动；工程事实必须落在 Workspace。**

---

# 第五部分：持续负责人能力

## 19. Human / Owner / Executor

### 19.1 Human

负责：

- 真实目标；
- 关键约束；
- 高影响 Decision；
- 最终 Product Acceptance。

不负责：

- 普通 Task Breakdown；
- 调度 Agent；
- 消息中转；
- 普通失败后的“继续”；
- 工程结果汇总。

### 19.2 Owner

对完整 Goal 的工程交付负责。

负责：

- Understanding；
- Design；
- Engineering Solution；
- Work Breakdown；
- Execution Organization；
- Review；
- REWORK；
- Engineering Acceptance；
- Delivery；
- Experience proposal。

### 19.3 Executor

只完成已经授权的有界工作。

可以是：

- Human Engineer；
- Coding Agent；
- Local Agent；
- CI；
- Builder；
- Tester；
- Device Worker；
- Provider Action；
- 专业 Tool。

Executor 无权扩大 Goal 或宣布 Human Acceptance。

---

## 20. Owner Continuity

Owner responsibility 不能等于某个 Agent / Model / Session。

当模型切换、Agent 重启、Desktop 重开、人员接管时，新的 Owner runtime 必须恢复：

- Goal intent；
- Current Understanding；
- Current Design Baseline；
- Decisions；
- Engineering Solution；
- Work / Task；
- Active Execution；
- Latest Review / REWORK；
- Risks / Unknowns；
- Delivery status；
- Acceptance expectations；
- Project Facts freshness；
- current Authority；
- next responsibility。

不要求恢复上一会话的 chain-of-thought。

---

# 第六部分：Engineering

## 21. Engineering Workspace

HyAgent 不试图复制一个完整 IDE。

它要把真实工程事实和执行嵌入 Goal Context。

Engineering 的核心链路：

`Work Intent → Authorized Action / Execution → Change / Observation → Validation → Evidence → Owner Review`

Human 默认看场景级进展，工程师可以下钻到 Work / Execution / Diff / Log / Evidence。

---

## 22. Engineering Panel

Bottom Engineering Panel 是 Desktop 核心能力。

建议包含：

- Terminal；
- Build；
- Test；
- Device；
- Runtime Logs；
- Problems；
- Evidence Capture；
- Background Tasks。

能力要求：

- Expand / Collapse；
- Resize；
- Dock；
- Detach；
- Second Monitor；
- 从失败跳到对应 Work；
- 从 Device 状态跳到对应 Goal；
- Human Engineer 可以接管指定 Action。

---

## 23. Task / Work / Execution 边界

### Goal

Human 最终验收的完整目标。

### Task / Work

Owner 定义的可交付工程工作。

### Execution

一次真实执行尝试。

稳定关系：

`Goal != Task != Execution`

同一个 Task 可以有多次 Execution。

Execution 成功也不代表 Goal 成功。

---

## 24. 有界执行

Executor 必须知道：

- Goal / Work；
- Scope；
- Current Baseline；
- Allowed actions；
- Forbidden actions；
- Expected outcome；
- Validation；
- Evidence；
- Stop condition；
- Escalation condition；
- Target environment。

具体内部 Contract 格式后置到架构阶段，但产品语义不能退化成“把一句自由 Prompt 发给 Worker”。

---

## 25. Validation 与 Evidence

### Validation

回答“怎样判断某个工程结果是否满足工程条件”。

### Evidence

回答“有什么真实证据证明发生了什么”。

Evidence 可以来自：

- Build/Test tool；
- CI；
- Git Provider；
- Runtime；
- Device；
- Screenshot / Recording；
- File hash / Diff；
- Human Observation。

Agent self-report 只能作为解释，不是高可信 Evidence。

---

## 26. Owner Review / REWORK

### 26.1 Review 输入

Owner fresh-read：

- Goal；
- Current Design；
- actual Change；
- Validation；
- Evidence；
- Project Facts；
- Decision；
- Risk。

### 26.2 顶层结果

保持：

- PASS；
- REWORK；
- HUMAN_DECISION。

### 26.3 普通失败

例如：

- Build fail；
- unit test fail；
- missing test；
- local implementation defect；
- lint / compile error；
- 可恢复 Provider error。

默认：

`FAIL → Owner Review → REWORK → Executor → Validation`

Human 不被打断。

---

# 第七部分：Human Decision

## 27. Decision Center

Human Decision 是稀缺资源入口。

只用于：

- 产品价值 / Scope；
- 用户体验方向冲突；
- 长期架构取舍；
- 安全 / 合规；
- 高风险不可逆操作；
- Acceptance 标准冲突；
- Human 明确保留的决策。

不用于：

- Build fail；
- 普通 retry；
- 增加测试；
- Executor 失败；
- 普通局部实现选择。

### 27.1 每个 Decision 必须显示

- 问题；
- 为什么现在必须决定；
- 为什么 Owner 无权或不应该自行决定；
- Options；
- 每个 Option 的用户/Scope/Compatibility/Risk 影响；
- Owner Recommendation；
- Evidence / Preview；
- 不决定的后果。

Human 做出结论后，Decision 成为正式 Project / Goal Fact，而不是停留在 Chat。

---

# 第八部分：Delivery 与验收

## 28. Engineering Acceptance

Owner 判断当前完整 Goal 已经达到可以交给 Human 的工程条件。

它不是 Human Acceptance。

---

## 29. Delivery

Delivery 是 Human-facing 完整交付视图，不是 ZIP / Build Artifact 的同义词。

### 29.1 第一优先级：真实结果

优先展示：

- Target Product；
- Runtime；
- Device；
- Interactive Preview；
- Demo；
- Before / After；
- Screenshot / Recording；
- Performance / Diagnostic result。

### 29.2 第二优先级：Goal 对照

- Original Goal；
- Accepted Design；
- Completed User Scenarios；
- Non-goals；
- Known Limitations。

### 29.3 第三优先级：工程证据

- Changes；
- Validation；
- Evidence；
- Owner Review；
- Engineering Acceptance；
- Remaining Risks。

Human 不需要先读 20 个 Task 才知道“做成了什么”。

---

## 30. Human Product Acceptance

Human 可以：

- Accept；
- Reject + Feedback；
- Scope Change；
- Postpone。

Reject 后 Owner 负责分类：

- requirement misunderstanding；
- design problem；
- implementation defect；
- acceptance mismatch；
- scope change；
- new requirement。

然后回到正确层级，而不是把 Human 原话直接变成 Executor Prompt。

---

# 第九部分：Project Intelligence 与专业能力

## 31. Project Intelligence

HyAgent 必须长期知道“这个项目现在真实是什么”。

包括：

- Product positioning；
- Scope；
- Current Slice；
- Repositories / Assets；
- Architecture / Module map；
- Technology facts；
- Build / Test / Validation；
- Runtime / Device；
- Rules / Policy；
- ADR / Decision；
- Domains / Skills；
- Compatibility；
- Known Issues / Failure Signatures；
- Security / Source boundary。

Project Facts 不等于把所有内容永久塞进 System Prompt。

---

## 32. Context

Context 是当前 Owner / Executor 执行某一步工作所需的最小充分信息。

原则：

> **Project Intelligence 是长期事实；Context 是按需选择的工作视图。**

Context 需要明确：

- 来源；
- freshness；
- scope；
- sensitivity；
- omitted data；
- selected Skills / Evidence。

---

## 33. Domain / Scenario / Skill / Experience

专业能力组合模型保持：

`Domain × Scenario × Project × Task`

### Domain

长期专业能力边界，例如 Qt/QML、Embedded、IEC 61499、Industrial Video、Remote Diagnostics。

### Scenario

具体工程场景，例如“Qt Designer 拖入模型组件后形成实例和绑定”“RK3588 Device 长稳诊断”。

### Skill

可复用专业能力，不等于 Prompt。

### Pattern

经过验证的工程模式。

### Validation Recipe

如何验证该类结果。

### Failure Signature

历史真实失败及识别线索。

### Experience

由真实工作产生的可复用经验。

生命周期：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

一次成功不能自动晋升 Accepted。

---

# 第十部分：Desktop-native 能力

## 34. 多窗口与多显示器

Desktop V1 产品设计保留：

- Split View；
- Detached Preview；
- Detached Engineering Panel；
- Secondary Window；
- Multi-monitor；
- Layout Save / Restore。

典型双屏：

- 主屏：Goal / Design / Decision；
- 第二屏：Target Product / Device / Logs / Evidence。

---

## 35. Command / Keyboard / Drag & Drop

P1 但属于明确产品方向：

- Command Palette；
- Global Search；
- Keyboard-first navigation；
- Deep Link；
- Drag & Drop local file / screenshot / log；
- Native clipboard；
- Open in IDE；
- File association；
- System notifications。

---

## 36. Background Continuity

关闭主窗口不等于停止 Owner responsibility。

产品必须区分：

- Close Window；
- Minimize to Tray；
- Continue Background Work；
- Pause Risky Work；
- Stop Runtime；
- Exit HyAgent。

用户重开后恢复：

- Project；
- Goal；
- Design；
- Background Work；
- Evidence；
- Notifications；
- Workspace Layout。

而不是恢复一段 Chat Summary。

---

# 第十一部分：Local / Team / Enterprise

## 37. Local Experience

用户心智：

> “HyAgent 就是我开发机上的软件工程工作台。”

要求：

- 不依赖中央 Server；
- Source 可以不出网；
- Build/Test/Device 本地运行；
- External Model 可选；
- Local Model 可选；
- Project / Goal / Design 可完整本地存在；
- Desktop 关闭后 Runtime 可继续已授权工作。

---

## 38. Team Experience

用户心智：

> “每个人都在自己的 HyAgent Desktop 中工作，但共享同一个 Project / Goal / Design / Decision / Review / Delivery。”

共享服务负责协作事实和允许共享的 Evidence，而不是强制上传所有源码和设备数据。

团队负责人不再通过群聊、Issue 和口头同步拼接完整状态。

---

## 39. Enterprise Experience

产品心智仍然不变。

增加：

- Organization Identity；
- Policy；
- Project Isolation；
- Private Model / Gateway；
- Remote Runtime / Executor；
- Audit；
- HA；
- Retention；
- Organization Knowledge / Skill governance。

Enterprise 不应产生第二套用户产品。

---

# 第十二部分：安全与用户信任

## 40. 数据与权限产品原则

### 40.1 Source Boundary

Project 可以明确：

- source 不出本机；
- 允许发送摘要；
- 允许发送指定目录；
- 只允许 Local Model。

### 40.2 Secret

Credential / Secret 不进入普通模型 Context。

### 40.3 Tool / Plugin

安装能力 != 执行 Authority。

### 40.4 High-risk Action

Device flash、Production deploy、destructive mutation 等可以要求更高 Authority 和 Human Decision。

### 40.5 Provenance

用户可以知道关键事实来自：

- Human；
- Project Accepted Fact；
- Provider；
- Tool；
- Device；
- Owner inference；
- Agent self-report。

---

# 第十三部分：通知与注意力管理

## 41. 通知原则

HyAgent 的价值之一是减少 Human 注意力负担。

因此通知只用于：

- Human Decision；
- Delivery Ready；
- High-risk blocked；
- Background work significant result；
- Security / credential action；
- User-configured watched Goal。

不应该因为每个 Task 开始、结束、Build fail 都弹通知。

---

# 第十四部分：异常与降级

## 42. Provider 不可用

如果 GitHub / GitLab 临时不可用：

- Project / Goal / Design 仍存在；
- Provider-dependent facts 标记 stale；
- 依赖 fresh provider state 的 mutation 停止；
- 不相关的本地 Design / Build / Test / Device 工作可以继续。

---

## 43. Model 不可用

可：

- retry；
- alternate model；
- local model；
- Human Owner takeover；
- 等待恢复。

不能让 Goal / Design / Project Facts 随模型不可用一起消失。

---

## 44. Executor 失败

普通失败不自动升级 Human。

Owner 根据 Evidence 决定：

- Retry；
- Replan；
- Replace Executor；
- REWORK；
- HUMAN_DECISION。

---

## 45. Desktop 崩溃 / 重启

必须恢复：

- Project；
- Goal；
- current Design；
- Background Work；
- Evidence；
- Layout；
- next responsibility。

---

# 第十五部分：产品对象模型

## 46. 核心对象

### Human-facing

- Project；
- Product Slice；
- Goal；
- Requirement Evidence；
- Design Baseline；
- Decision；
- Delivery；
- Acceptance。

### Engineering

- Task / Work；
- Execution；
- Change；
- Validation；
- Evidence；
- Review。

### Professional Capability

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience。

### Project Intelligence

- Project Fact；
- Rule / Policy；
- ADR；
- Provider Binding；
- Runtime / Device Target。

稳定边界：

`Goal != Task != Execution`  
`Validation != Evidence`  
`Review != Acceptance`  
`Delivery != Artifact`  
`Engineering Acceptance != Human Product Acceptance`  
`Skill != Prompt`  
`Experience != Chat History`

---

## 47. Goal Lifecycle

Human-facing 主阶段：

`需求进入 → 需求已理解 → Design Baseline 成立 → 工程方案就绪 → 执行中 → Owner Review → Engineering Acceptance → Delivery Ready → Human Acceptance → 完成`

旁路状态：

- REWORK；
- HUMAN_DECISION；
- BLOCKED；
- DEFERRED；
- CANCELLED。

Goal 状态是聚合视图，不要求所有底层对象共享一个大状态机。

---

# 第十六部分：真实参考场景

## 48. Huayan Feature

Goal：Designer 拖入模型组件后形成默认实例、绑定和动作，同时保持模型与界面解耦。

用户旅程：

`Human Goal → Current Understanding → Design Baseline → Engineering → Build FAIL → Owner REWORK → PASS → Compatibility Decision → Designer Target Preview → Human Acceptance`

它验证：

- Requirement 不能直接变 Task；
- Design 必须保持整体产品一致性；
- Build fail 不需要 Human；
- Compatibility 才值得 Human Decision；
- Delivery 要看真实 Designer 行为，而不是只看 PR。

---

## 49. HyRemoteView Diagnosis

Goal：处理偶发 RemoteView 故障。

用户旅程：

`Symptom → Evidence → Hypotheses → Experiments → Rule-out → Candidate Fix → Long-run Validation → Delivery → Human Acceptance`

它验证：

- HyAgent 不只是 Feature Generator；
- “证伪一个假设”也是有效工程进展；
- Human 不需要每次决定下一模块查什么；
- Device / Runtime / Evidence 必须进入 Workspace；
- 最终验收基于真实长稳结果。

---

# 第十七部分：产品切片

## 50. Slice 0

目标：在一个已经 Onboard 的真实项目中，完整证明：

`Human Goal → Design → Execution → Evidence → Review / REWORK → Delivery → Human Acceptance`

至少包括：

- 一个真实 Feature；
- 一个真实 Bug / Diagnosis；
- 一次真实 REWORK；
- 一个真正 Human Decision；
- 一个 Human 最终 Acceptance；
- Desktop restart 后恢复；
- Local Background Work；
- 本地源码 / Build / Test；
- 一个真实 Target Product / Runtime / Device Delivery。

Slice 0 不要求：

- full Team Server；
- distributed scheduler；
- marketplace；
- multi-tenant；
- advanced model routing；
- automatic experience promotion；
- full Web Companion；
- 完整 IDE replacement。

---

## 51. Slice 1

重点：

- multi Task；
- multi Executor；
- stronger background continuity；
- richer project onboarding；
- Team collaboration basic；
- Multi-window / keyboard productivity。

---

## 52. Slice 2

重点：

- Domain / Skill reuse；
- Experience candidate lifecycle；
- cross-goal failure signature；
- professional validation recipes。

---

## 53. Slice 3+

根据真实使用结果决定：

- cross-project reuse；
- organization capability；
- Remote Runtime；
- Enterprise policy；
- knowledge federation；
- Web Companion；
- advanced scheduling；
- multi-model orchestration。

产品原则：

> **系统按最终愿景设计，实现从简单到复杂演进；每一阶段都必须是用户可以真正使用的产品。**

---

# 第十八部分：产品成功指标

## 54. 不用什么指标评价 HyAgent

不以以下指标直接代表用户价值：

- Agent 调用次数；
- Token；
- Task 数量；
- PR 数量；
- 自动修改行数；
- “自动化率”；
- 宣称 N 倍效率。

---

## 55. 更重要的指标

### Goal Outcome

- Human Goal 到 Delivery 的完成率；
- Human Acceptance rate；
- Reject 分类；
- 真实用户场景覆盖。

### Human Attention

- 每个 Goal Human Decision 次数；
- 普通失败是否被内部闭环；
- Human 作为消息中转的次数；
- Human 需要手工补 Context 的频率。

### Continuity

- Owner / Model / Session 切换后恢复成功率；
- Desktop restart 后恢复完整度；
- Project Facts freshness。

### Engineering Trust

- Evidence completeness；
- false completion；
- stale mutation prevented；
- Review → REWORK effectiveness。

### Professional Reuse

- Accepted Skill / Recipe 的真实复用；
- Failure Signature 命中；
- Experience promotion quality。

---

# 第十九部分：明确 Non-goals

## 56. 当前不是

HyAgent 当前不承诺：

- 完全无人值守软件研发；
- 替代所有工程师；
- 所有问题自动修复；
- 自动替 Human 决定产品方向；
- 一开始替代完整 IDE；
- 强制所有源码上云；
- 个人模式依赖中央服务；
- Web 为正式主工作空间；
- 每个 Agent 都可以自由领取全局 Backlog；
- 所有经验一次成功自动晋升；
- 任何模型永远正确。

---

# 第二十部分：从产品设计反推内部架构的硬约束

## 57. 后续架构必须满足

在 Human 正式通过本 V2 前，不恢复 Internal Architecture Gate。

通过以后，架构必须从以下产品事实反推：

1. Desktop 是正式入口；
2. Local 模式不依赖中央 Server；
3. 前台窗口生命周期 != Owner / Background Work 生命周期；
4. Project / Goal / Design / Decision / Evidence / Delivery 必须 durable；
5. Chat / Model Session 不能作为唯一事实库；
6. Owner responsibility 与 Agent / Model / Session 解耦；
7. 本地源码可以完全不出网；
8. Build/Test/Device 必须可以成为本地真实工程能力；
9. Team Shared Service 可选且不能强迫源码中心化；
10. Goal / Task / Execution 等对象保持分离；
11. Evidence / Review / Acceptance 保持分离；
12. Provider / Tool 不能定义核心产品语义；
13. Desktop 多窗口共享同一个 current product facts；
14. Human Decision 必须稀缺且可追溯；
15. Delivery 必须能组织真实产品 / Device / Runtime 结果；
16. Local → Team → Enterprise 不改变用户对 Project / Goal / Design / Delivery 的理解。

### 57.1 当前仍不决定

产品设计阶段不锁定：

- Desktop Framework；
- UI Toolkit；
- 编程语言；
- Local Runtime 进程模型；
- Database；
- IPC；
- Event Bus；
- Workflow Engine；
- Agent SDK；
- Model Gateway；
- Scheduler；
- Shared Server Stack；
- Deployment Platform。

这些必须在用户态产品 Gate 通过以后再选。

---

# 第二十一部分：Human Review

## 58. 本次 V2 Review 应判断什么

Human 不需要逐项确认所有按钮。

应重点判断：

1. **产品定位**：HyAgent 是否确实是“持续对完整工程结果负责”的软件工程工作台；
2. **正式入口**：Desktop-first 是否正确；
3. **用户工作方式**：Project / Goal / Design / Engineering / Decision / Delivery 是否符合实际软件工程工作；
4. **Human 责任**：Human 是否真正从普通调度和消息中转中退出；
5. **Owner 责任**：是否覆盖理解、设计、执行组织、Review、REWORK、Delivery；
6. **Chat 边界**：是否已经从产品中心降为辅助交互；
7. **工程真实性**：Build/Test/Device/Evidence 是否成为一等产品能力；
8. **Decision 稀缺性**：是否只在真正需要 Human 的地方打断；
9. **Delivery**：是否以真实结果和 Human Acceptance 为终点；
10. **Local / Team / Enterprise**：是否保持同一产品心智；
11. **ADS 继承方式**：是否保留治理语义而不被历史实现绑架；
12. **演进方式**：是否可以从 Slice 0 逐步发展到最终愿景而不重写产品。

---

## 59. 当前结论

HyAgent 产品设计 V2 已经从“平台愿景 + 分散专项设计”收敛为一套以 Desktop 用户工作方式为主线的完整产品模型。

最核心的产品判断是：

> **HyAgent 不以一次 Agent 会话为工作单位，而以长期 Project 和完整 Goal 为工作单位。系统通过 Current Design Baseline 保持目标一致，通过持续 Owner 责任组织真实 Engineering，通过真实 Evidence 支撑 Review 和普通 REWORK，只在真正高影响 Decision 时打断 Human，最终把真实产品 / Device / Runtime 结果组织成 Delivery 交给 Human 验收。**

正式用户入口是 HyAgent Desktop。

Chat 是其中一种交互方式；不是产品本身。

Local Background Runtime 是产品连续性能力；不是要求用户理解和维护的“服务器”。

Team / Enterprise Shared Service 是协作扩展；不是个人使用前提。

产品设计完成后，内部技术架构的唯一职责是实现这套产品，而不是重新定义它。
