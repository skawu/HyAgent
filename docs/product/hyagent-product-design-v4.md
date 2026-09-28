# HyAgent 产品设计文档 V4 — Target Product Design

> 状态：**CURRENT TARGET PRODUCT DESIGN / PRE-PRODUCT-GATE**  
> 上游：`docs/product/hyagent-product-requirements-v3.md`  
> Requirements Analysis：`.agents/requirements/analysis/`  
> 上一版：`hyagent-product-design-v3.md`（由本版替代为当前目标产品设计主基线）  
> Internal Architecture：HOLD  
> Technology / Detailed Design / WBS：HOLD

---

# 0. 设计目的

本文设计 HyAgent 的长期目标产品形态，回答：

> **Human 每天如何使用 HyAgent，把模糊想法或已有软件持续变成正确、可验证、可交付的产品结果？**

本文只设计产品对象、用户心智、工作流、信息架构、单机 / 团队 / 企业产品边界和关键交互，不定义内部技术架构和实现技术。

产品主线保持：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Human Product Gate`

---

# 1. 最终产品定义

HyAgent 是：

> **持续对完整软件工程目标负责的 Desktop-first 智能工程工作台。**

它不是：

- 更强的 AI Chat；
- 单一 Coding Agent；
- Agent 管理控制台；
- GitHub/GitLab 的 AI 壳；
- 云端远程开发主机；
- 只管理任务的项目管理工具。

它的核心价值是：

> **让 Human 把注意力放在产品目标、产品能力、关键取舍和最终结果上；HyAgent 负责把复杂的软件工程过程持续组织、执行、验证和收敛，并始终让 Human 能理解当前产品到底是什么。**

---

# 2. 核心产品心智

V4 的核心产品心智统一为：

```text
Workspace
  ↓
Product
  ↓
Goal
  ↓
Product Change / Outcomes
  ↓
HyAgent Delivery
  ↓
Validation / Engineering Acceptance
  ↓
Delivery
  ↓
Human Product Acceptance
  ↓
New Product Baseline
```

稳定语义：

- **Workspace 承载事实；**
- **Product 承载长期意图；**
- **Goal 承载阶段变化；**
- **Engineering Work / Tasks 承载实现。**

Human 日常主要面对 Product + Goal，而不是 Workspace 内部 Schema、Task Pool 或 Agent Session。

---

# 3. Desktop 是正式产品入口

HyAgent Desktop 是单机版、团队版和企业版共同的主要专业工作端。

长期产品布局不锁死视觉实现，但责任布局应类似：

```text
┌────────────────────────────────────────────────────────────────────┐
│ HyAgent Desktop    Home / Product / Goal / Search / Command / User │
├──────────────┬─────────────────────────────────────┬───────────────┤
│ Navigator    │ Product Workbench                   │ Context       │
│              │                                     │               │
│ Home         │ Current Product                     │ Assistant     │
│ Workspaces   │ Capability / Goal / Progress        │ Conversation  │
│ Products     │ Decisions / Delivery / History      │ Traceability  │
│ Goals        │                                     │ Evidence      │
│ Delivery     │                                     │               │
│ Capability   │                                     │               │
├──────────────┴─────────────────────────────────────┴───────────────┤
│ Engineering Detail: Source / Terminal / Build / Test / Device ... │
└────────────────────────────────────────────────────────────────────┘
```

这只是产品责任布局，不是最终页面数或组件结构。

关键设计原则：

> **Product Workbench 是中心；Conversation 是可随时使用的交互入口；Engineering Detail 是按需展开的专业层。**

---

# 4. Home：Human Attention Center

Home 不是最近聊天，也不是传统 KPI 大屏。

它回答：

> **今天有什么事情真正值得 Human 注意？**

默认聚合优先级：

1. 必须 Human Decision；
2. 等待 Human 产品验收；
3. 产品语义冲突；
4. 高风险 / 不可逆 / 安全 / 合规事项；
5. 真实 Goal Blocker；
6. Human 负责或关注的 Goal 的重要产品变化；
7. 最近重要 Delivery；
8. 其他低优先级状态。

普通 Agent retry、模型超时、Build fail、内部 REWORK、Executor 完成等，只要 HyAgent 仍能合法处理，就不应占据 Home 高优先级。

Home 的设计承诺：

> **HyAgent 主动打扰 Human 时，必须解释为什么这件事需要 Human Authority。**

---

# 5. Workspace：产品事实与开发环境容器

Workspace 是 HyAgent 的长期事实边界，但不是 Human 最主要的产品心智。

每个 Workspace：

- 初始化 `AGENTS.md`；
- 初始化 `.agents/`；
- 可以在没有代码仓库时存在；
- 可以从一个模糊想法开始；
- 可以关联多个 Repository、目录、设备、文档源和环境；
- 承载 Requirement Evidence、Analysis、后续 Goal / Decision / Review / Validation 等事实。

Human 创建 Workspace 的两类主要入口：

### 5.1 从零开始

```text
“我有一个想法”
→ 自动创建 Workspace
→ Requirement Evidence
→ 讨论 / 研究 / 产品探索
→ 产品雏形
→ Product Baseline
```

### 5.2 接入已有软件

```text
选择已有目录 / Repository / 工程
→ 初始化或恢复 Workspace
→ 自动理解代码、文档、测试、配置、运行行为
→ 重建 Product Model
→ 标记 Confirmed / Inferred / Conflict / Unknown
→ Human 查看 / 纠正
→ Product Baseline
```

原则：

> **自动发现优先，Human 只处理真正影响产品语义的 Unknown / Conflict。**

---

# 6. Product：Human-facing 长期中心

Product Workspace 是 Human 对一个长期软件产品的主工作空间。

其本质：

> **当前产品事实 + 当前产品变化 + Human Attention + Delivery / Acceptance。**

打开 Product 后，Human 应立即能够回答七个问题：

1. 产品现在是什么？
2. 用户现在能做什么？
3. 当前正在改变什么？
4. 离期望结果还有多远？
5. 当前有没有偏离需求？
6. 什么需要我？
7. 什么已经可以交付 / 验收？

---

# 7. Product Workspace 的八个信息域

当前只定义信息域，不强制一一映射为 Tab。

## 7.1 产品概览

呈现：

- 一句话产品定位；
- 主要用户；
- 主要场景；
- 关键产品能力；
- 当前产品基线；
- 重要边界 / 约束；
- 主要风险 / 未确认项。

0→1 早期可明确标记为“产品雏形 / 当前理解”，避免让推断看起来像正式事实。

## 7.2 产品能力

产品能力是 Human-facing 语义中枢。

每项能力表达：

- 能力是什么；
- 为谁解决什么问题；
- 用户得到什么结果；
- 当前状态；
- 当前是否被 Goal 改变；
- 来源与追溯入口。

不按代码模块组织产品能力。

## 7.3 Goal / 产品变化

呈现：

- 当前 Goal；
- 产品从 A 到 B 的期望变化；
- 受影响能力；
- 必须保持不变的能力 / 边界；
- Scope；
- 重要取舍；
- Scope Change。

## 7.4 进度与对齐

同时呈现：

- Product Progress；
- Engineering Progress；
- Requirement Alignment。

默认以 Product Outcomes 为主，工程进度按需展开。

## 7.5 Human Attention / Decision

聚合当前 Product 内真正需要 Human 的：

- Decision；
- Conflict；
- 高风险事项；
- 关键歧义；
- 待产品验收结果。

## 7.6 Delivery / Acceptance

呈现：

- 当前可交付 Goal；
- Product Before / After；
- 已兑现能力；
- Evidence Summary；
- 限制 / 风险；
- Human 怎样验证；
- Acceptance 状态。

## 7.7 History / Traceability

允许 Human 查看：

- 某能力为什么存在；
- 哪条 Requirement 导致；
- Human 原始 Evidence；
- 哪次 Decision 改变；
- 哪个 Goal / Delivery 形成当前状态。

## 7.8 Engineering Detail

面向技术用户按需展开：

- Design；
- Architecture；
- Owner / Executor；
- Work / Task；
- Source / Diff；
- Build / Test；
- Log；
- Device / Runtime；
- Raw Evidence。

默认不污染 Product 主视图。

---

# 8. Conversation / Assistant

Conversation 的角色是：

- 表达想法与 Goal；
- 提出 Requirement；
- 纠正 Product Model；
- 询问“为什么”；
- 讨论方案与取舍；
- 作 Human Decision；
- 对 Delivery 给出产品反馈。

所有具有工程意义的结果应落入持久事实。

稳定原则：

> **对话可以消失，产品事实不能消失。**

因此重新进入 Product 时，不需要恢复某个 Chat Thread 才能理解当前状态。

---

# 9. Requirement Evidence 与当前产品意图

产品设计对 Human 呈现两层不同事实：

### 9.1 历史层

Human 曾经表达过什么，永久保留。

### 9.2 当前层

经过补充、澄清、纠正、范围细化、冲突消解后，目前 Product 应该是什么。

Product 默认显示当前层；当 Human 对某功能有疑问时，可按需反向追溯历史层。

当出现矛盾时：

- 不采用最后一句覆盖；
- 先判断是否补充、细化、例外、纠正或真正冲突；
- 低风险歧义可推导后主动展示；
- 会改变产品目标 / 范围 / 行为 / 验收的歧义升级给 Human Authority。

---

# 10. Goal Focus：阶段性产品变化工作区

Goal Focus 不是任务面板。

默认结构：

```text
Goal：产品要发生什么变化
│
├─ Expected Outcomes
├─ Affected Capabilities
├─ Preserved Boundaries
├─ Product Progress
├─ Requirement Alignment
├─ Decision / Risk
├─ Delivery / Acceptance
└─ Engineering Detail（按需）
```

Human 默认不直接面对：

- Task 31 / 48；
- Agent A running；
- Agent B done；
- PR #123；
- Test 427 / 430。

这些是下层 Engineering Detail。

---

# 11. Goal 的 Human-facing 生命周期

高层不暴露过多内部状态，使用六类产品责任语义：

1. **结果正在形成** — 目标结果还有实质歧义；
2. **持续交付中** — HyAgent 正在负责推进；
3. **需要 Human** — 真正需要 Authority；
4. **可交付** — Engineering Acceptance 已通过；
5. **REWORK** — Review / Validation / Human 反馈要求继续修改；
6. **完成** — 产品结果满足 Acceptance 并进入新 Product Baseline。

另有真实 Blocked 作为异常状态。

Human 不需要因内部 Agent 生命周期频繁改变而操作 Goal 状态。

---

# 12. Product Progress：拒绝假百分比

Progress 默认围绕 Product Outcomes / Capability Change。

例如 Bug Goal：

> “摄像头运行 1–2 天后离线”

Human-facing Outcome 可以是：

- 长时间运行保持在线；
- 短时网络异常后恢复；
- 状态与真实流一致；
- 原有实时播放不受影响；
- 达到约定持续验证时间。

Task 数量与这些 Outcome 无直接等价关系。

Product Progress 至少区分：

- 尚未兑现；
- 部分兑现；
- 已实现待验证；
- 已验证；
- 可交付待 Human 验收；
- 已接受。

是否最终显示数值百分比由 Product Design 后续细化决定，但百分比不得直接来自 Task 完成率。

---

# 13. Alignment：HyAgent 必须持续回答“有没有走偏”

Requirement Alignment 与 Progress 同等重要。

Human 可看到：

- 当前对齐；
- 偏离风险；
- 明确冲突；
- 关键需求待确认。

系统需要特别识别：

- Task 假进度；
- Code 假进度；
- Validation 假进度；
- Scope Drift；
- Completion Illusion。

Alignment 必须能够解释影响哪个 Product Capability、哪个 Requirement、哪项当前变化。

---

# 14. Delivery：面向产品结果，而不是工程变更清单

Delivery 默认回答：

1. 这个 Goal 原来要解决什么；
2. Product Before；
3. Product After；
4. 哪些 Capability 改变；
5. 哪些边界保持不变；
6. 为什么 HyAgent认为结果成立；
7. 核心 Evidence；
8. 已知限制 / 风险；
9. Human 怎样实际判断；
10. 当前需要显式 Acceptance 还是无异议规则。

Commit / PR / Test 等作为 Evidence 下钻。

---

# 15. Acceptance：Engineering 与 Product 分离

## 15.1 Engineering Acceptance

Owner / HyAgent 负责专业工程正确性：

- 实现是否正确；
- Validation 是否覆盖 Product Outcomes；
- Evidence 是否足够；
- 工程风险是否处理；
- 是否存在未解释失败；
- 是否与 Requirement / Product Baseline 对齐。

Human 不被迫成为代码 Reviewer。

## 15.2 Human Product Acceptance

Human 判断：

> **“这是不是我想要的产品结果？”**

普通低风险变化可真实展示后按无异议规则接受；核心范围、重大版本、高风险 / 不可逆、安全 / 合规、关键冲突必须显式 Decision / Acceptance。

Human Reject 后 Goal 进入 REWORK，不因 Engineering PASS 而终止。

---

# 16. HyAgent Delivery：多 Owner / Executor 在产品内部工作

Human 面向的是 HyAgent。

```text
Human
  ↕
HyAgent
  ↓
Owner A / Owner B / ...
  ↓
Executor A1 / A2 / B1 / ...
```

HyAgent 负责：

- 理解 Goal；
- 保持 Workspace / Product Facts；
- 判断所需 Delivery Capability；
- 分配 Owner responsibility；
- 监控失败 / REWORK / drift；
- 更换 Agent / Model；
- 聚合结果；
- 只在 Authority-sensitive 事项提升 Human。

稳定原则：

> **Agent 是可替换工作实例，Product Fact、Goal Responsibility 和 Delivery Continuity 不是。**

---

# 17. 模型体验

模型不是用户的主要产品心智。

普通用户只需要知道：

- 当前模型能力是否满足所需角色；
- 是否存在降级；
- 某 Goal 是否因模型能力需要额外 Review / 更细拆分；
- 是否存在当前无法可靠承担的 Capability。

HyAgent 可以切换模型，但切换后 Product / Goal / Decision / Validation / Experience 不丢失。

不向用户承诺能力不同的模型产生完全相同质量。

---

# 18. Development Capability Center

HyAgent 应有一个 Human 可理解的“开发能力”概念，而不是简单“支持语言列表”。

一个 Development Capability 描述：

- 软件类型 / 工程范式；
- 适用场景；
- 所需工具 / SDK / 环境；
- 构建 / 运行 / 部署方式；
- Validation 方法；
- 已知约束；
- 可信等级；
- 来源与适用范围。

Human-facing 可信等级至少有：

- HyAgent 已验证；
- Enterprise / User 已验证；
- 实验 / 适配中；
- 当前无法可靠支持。

稳定原则：

> **可运行不等于已支持。**

---

# 19. 未知开发类型与能力形成

当 Human 使用 HyAgent 开发一个未支持的软件类型：

```text
识别未知类型
→ 识别缺失 Tool / Method / Validation
→ 判断能否安全形成新 Capability
→ Human / 企业补充必要条件
→ 真实 Goal 实践
→ Validation
→ Workspace Scoped Capability
→ 多次复用
→ Team / Enterprise Capability
```

若缺失关键条件导致无法可靠闭环，HyAgent 应明确说明当前不能承担，而不是假装万能。

用户扩展的是“枝杈”；Requirement / Goal / Authority / ADS / Validation / Acceptance 等主干不变。

---

# 20. Experience：越做越有经验，而不是越做越自以为是

HyAgent 从：

- Success；
- Failure；
- REWORK；
- Review；
- Validation；
- Human Correction；
- 重复问题

提炼 Candidate Experience。

Experience 具有：

- 来源；
- Evidence；
- 适用范围；
- 可信状态；
- 生命周期；
- 反例。

Experience 可以影响“怎么做”，不能未经 Authority 修改“要做什么”。

重要 Experience 在实际影响工程路径时可以解释为什么适用；不要求把所有内部经验使用都通知 Human。

---

# 21. 单机版：像 Git 一样本地完整

HyAgent 单机版是完整产品：

```text
Human
 ↕
HyAgent Desktop
 ├─ Workspace Facts
 ├─ Product / Goal
 ├─ Owner / Executor Agents
 ├─ Local Tools / Source / Device
 ├─ Validation
 ├─ Delivery / Acceptance
 └─ Experience
```

不连接 Team Server 仍可完成软件工程闭环。

这就是“HyAgent 单机版像 Git”的产品含义：

> **本地本身成立，不依赖中心服务才能成为真正产品。**

---

# 22. 团队版：多个完整 Desktop + 协作中心

团队版整体类比 GitHub/GitLab 与 Git 的关系，但协作对象升级为工程语义。

```text
Desktop A ─┐
Desktop B ─┼── Team Server ── Web
Desktop C ─┘
```

关键原则：

> **协作集中，开发分布。**

### Desktop

负责实际产品开发和 Agent Delivery。

### Team Server

负责：

- Shared Product Truth；
- Membership；
- Authority；
- Candidate Changes；
- Review / Decision；
- Semantic Conflict；
- Goal collaboration state；
- Team Experience；
- Audit / History。

### Web

用于：

- Product / Team 看板；
- 查看重要变化；
- Review；
- Decision；
- Acceptance；
- Team / Authority 管理；
- Audit。

当前产品基线下，Server / Web 不直接调度 Agent 做产品开发。

---

# 23. Team Shared Truth

团队里：

- 任何有权限的成员 / Agent 可贡献 Evidence；
- 可以提出 Candidate Change；
- 不是任何成员都能改变 Shared Current Fact。

高层过程：

```text
Evidence / Local Finding
→ Candidate Change
→ Impact + Authority
→ Review / Decision
→ Accept / Reject / Conflict
→ Shared Current Fact
```

稳定原则：

> **意见可以很多，候选可以很多，团队正式当前事实必须明确。**

不采用：

- 最后发言者优先；
- 最新文件优先；
- 简单多数票；
- 任意成员沉默即认可。

---

# 24. Team Authority

Authority 按语义范围定义，而不是写死职位。

可能的 Authority scope：

- Product Goal / Scope；
- 业务领域；
- User Experience；
- Architecture；
- Security / Compliance；
- Release；
- Engineering Acceptance；
- Product Acceptance；
- Enterprise Policy。

成员协作能力至少区分：

- Contribute Evidence；
- Propose Change；
- Review；
- Accept ordinary change in scope；
- Authority-sensitive Decision；
- Engineering Acceptance；
- Product Acceptance。

团队无异议 Acceptance 必须覆盖相关 Authority；高风险事项始终显式决定。

---

# 25. 团队产品语义冲突

HyAgent 必须发现 Git 看不到的冲突。

例如：

> Product Requirement：个人模式离线完整可用。  
> Candidate Engineering Change：启动必须连接中心服务。

HyAgent 应：

- 保留双方 Evidence；
- 标记受影响 Product Capability；
- 识别 Authority；
- 用 Human 语义解释冲突；
- 给出选项、影响和推荐；
- 冲突解决前保持当前已接受事实有效。

---

# 26. 企业版：沉淀企业核心软件工程能力

企业版不是“更大的团队版”。

核心价值：

> **让企业长期研发实践沉淀成该企业独有、跨产品、跨组织可复用的软件工程能力。**

企业能力可包含不同性质：

- Policy / 制度；
- Standard / 规范；
- Method；
- Experience；
- Skill / Capability；
- Domain Knowledge；
- Development Mode；
- Validation Recipe。

这些不是同一种“知识条目”，其 Authority 和约束强度不同。

---

# 27. 企业能力成长与再利用

典型路径：

```text
Workspace Practice
→ Team Candidate
→ Team Validation
→ Enterprise Candidate
→ Cross-product Validation
→ Enterprise Authority Acceptance
→ Enterprise Capability
→ Automatically Applied to Future Product / Goal
→ New Evidence
→ Continue Evolving
```

原则：

> **沉淀不是终点，再使用才产生价值。**

企业能力不得因为一次项目成功自动成为全公司规则，也不得跨企业泄漏或错误泛化。

---

# 28. Team / Enterprise 不改变 Desktop 核心工作方式

无论 Local、Team、Enterprise：

Human 仍主要围绕：

```text
Product
→ Goal
→ Product Change
→ Progress / Alignment
→ Decision
→ Delivery / Acceptance
```

团队和企业只增加：

- Shared Truth；
- Authority；
- Collaboration；
- Capability Governance；
- Enterprise Policy / Experience；
- Portfolio / organization-level visibility。

不把普通开发者心智改造成“服务器 / 组织配置 / Agent 集群管理”。

---

# 29. 关键用户旅程 A：0→1 产品

```text
1 Human：我想做一个……
2 HyAgent 创建 Workspace，保存原始 Evidence
3 对话 / 研究 / 澄清 / 合理扩展
4 Product Workspace 出现“当前产品雏形”
5 Human 查看并纠正
6 形成 Product Baseline
7 Human 提出第一个 Goal
8 HyAgent 内部组织 Owner / Executor 持续交付
9 Product Workspace 持续显示 Product Progress + Alignment
10 真正需要 Authority 时进入 Human Attention
11 Engineering Acceptance
12 Delivery 呈现 Product Before / After + Evidence
13 Human Acceptance
14 更新 Product Baseline
15 下一 Goal
```

Human 不需要先填写技术栈、Task Breakdown 或 Agent Plan。

---

# 30. 关键用户旅程 B：已有产品

```text
1 Human 打开现有工程
2 HyAgent 初始化 / 恢复 Workspace
3 自动阅读代码、文档、测试、配置和运行事实
4 Product Workspace 显示“当前理解”
5 区分 Confirmed / Inferred / Conflict / Unknown
6 Human 查看 / 纠正
7 形成可信 Product Baseline
8 Human：增加功能 / 修 Bug / 重构 / 升级
9 Goal 形成 Product A→B 变化
10 HyAgent Delivery
11 Progress / Alignment / Attention
12 Delivery / Acceptance
13 更新 Product Baseline
```

稳定原则：

> **从零场景帮助 Human 发现产品是什么；已有产品场景先恢复产品是什么，再帮助 Human 改变它。**

---

# 31. 关键用户旅程 C：团队协作

```text
1 Product 已有 Shared Baseline
2 Desktop A 的 Human / Agent 产生新 Evidence
3 形成 Candidate Product Change
4 Team Server 判断影响范围 / Authority
5 相关成员异步 Review / Decision
6 Accept 后进入 Shared Current Fact
7 各 Desktop 获得与自己工作相关的新事实
8 Owner / Executor 在各自 Desktop 开发
9 Validation / Delivery 汇合回 Shared Goal
10 Product Acceptance 更新 Team Product Baseline
```

Human 不需要阅读所有成员和 Agent 的消息流。

---

# 32. 关键用户旅程 D：企业能力形成

```text
1 某 Product 反复出现同类问题
2 HyAgent 提炼 Candidate Experience / Capability
3 Team 复用并获得更多 Evidence
4 形成 Enterprise Candidate
5 多产品验证 + Enterprise Authority
6 成为 Enterprise Capability
7 新 Product 自动识别并使用
8 新 Evidence 持续修正 / 升级 / 废弃
```

企业使用 HyAgent 越久，企业自己的软件工程能力应越强。

---

# 33. 当前产品设计的一致性检查

## 33.1 Product 与 Workspace 不冲突

Workspace 是事实容器；Product 是 Human-facing 长期意图。早期只有想法时 Workspace 可先存在，Product 雏形随后形成。

## 33.2 Desktop-first 与 Team / Enterprise 不冲突

Team / Enterprise 增加共享和治理，不接管 Desktop 的实际开发中心地位。

## 33.3 自动推进与 Human Authority 不冲突

普通工程过程由 HyAgent持续推进；只有 Authority-sensitive 事项提升 Human。

## 33.4 历史 Evidence 与干净当前产品视图不冲突

默认显示 Current Intent；按需追溯完整历史。

## 33.5 官方验证与用户扩展不冲突

Capability 具有可信等级；扩展开放但不伪装成官方已验证。

## 33.6 学习与稳定规则不冲突

Experience 影响“怎么做”，Policy / Requirement / Decision 控制“要做什么”。

---

# 34. Product Gate 前仍需 Human 判断的内容

V4 已形成完整、可连贯使用的长期产品形态。进入 Internal Architecture 前，Human Product Gate 应判断的不是页面像素或技术实现，而是：

1. `Workspace → Product → Goal` 是否是正确长期心智；
2. Product 是否应成为 Desktop Human-facing 核心；
3. Home 是否应是 Human Attention Center；
4. Product Capability 是否是 Requirement / Goal / Progress / Delivery 的语义中枢；
5. Goal / Product Progress / Acceptance 是否按 Product Outcomes 建模；
6. Team 是否坚持“多个完整 Desktop + Collaboration Center”；
7. Team Server / Web 当前是否不承担产品开发 Agent 调度；
8. Team Shared Truth + Authority 是否是正确协作核心；
9. Enterprise 是否以沉淀跨产品、跨组织企业能力为核心价值；
10. “主干稳定、枝杈开放”和可信等级是否是正确扩展原则。

这些方向若通过，才允许进入 Internal Technical Architecture。

---

# 35. V4 结论

HyAgent V4 Target Product Design 可浓缩为：

> **Human 通过 Desktop 围绕 Product 与 Goal 工作；HyAgent 将所有需求表达沉淀为可追溯产品事实，自动组织多个 Owner / Executor 完成工程交付，用 Product Outcomes 表达真实进度，用 Alignment 防止走偏，用 Engineering Acceptance 保证专业正确性，用 Human Product Acceptance 保证最终结果。单机版本地完整；团队版在多个完整 Desktop 上增加 Shared Truth 与 Authority 协作；企业版继续把跨产品、跨组织实践沉淀为可复用企业能力。模型、Agent 和开发范式都可替换或扩展，但核心交付主干保持稳定。**

当前状态：**READY FOR HUMAN PRODUCT GATE。**
