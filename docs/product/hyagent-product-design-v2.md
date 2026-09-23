# HyAgent 产品设计文档 V2

> 文档状态：**CANDIDATE PRODUCT DESIGN / BLOCKED BY REQUIREMENTS REWORK**  
> 当前阶段：需求基线治理 REWORK  
> 正式用户入口：**HyAgent Desktop**  
> 上游需求：`hyagent-product-requirements-v1.md`  
> ADS 复盘：`ads-governance-review-requirements-product-v1.md`  
> Internal Architecture：HOLD  
> Technology Selection：HOLD  
> Implementation WBS：HOLD  
> 事实地位：本文仍是 Desktop-first 决策后的当前集成产品设计 Candidate。当前未发现需要推翻产品方向的 P0 冲突，但在 Product Requirements provenance/lifecycle/validator REWORK 完成前，不进入 Human Product Acceptance Gate。V1 及其他专项文档继续作为设计来源、历史证据和细节展开；如与本文冲突，以本文当前 Candidate Design 为产品设计工作基线。  
> 关联：#81、#82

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

> ADS Gate 注：本轮只修正文档状态与上游依赖关系；产品正文保持上一轮 Candidate Design 不变。需求治理 REWORK 完成后，再基于 current accepted/candidate requirement set 重新执行 Product Semantic Review。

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

这些能力不应该永远作为浏览器...