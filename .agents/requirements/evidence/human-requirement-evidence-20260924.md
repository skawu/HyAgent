# HyAgent Human Requirement Evidence — 2026-09-24

> 状态：ACTIVE / RAW EVIDENCE
>
> 用途：按发生顺序保存本轮 Human 关于 HyAgent 产品需求的原始表达。这里记录的是事实证据，不等同于需求分析、Target Product Requirement 或 Product Design。
>
> 原则：先保存 Human 原始需求事实，再进行需求分析、归纳、设计和工程化；后续派生结论必须能够追溯回本文件中的原始 Evidence。

---

## HRE-20260924-001 — 两类一级使用场景

Human 原始表达：

> “得分开看，使用场景上有两个，一个是从零开始，用户有一个想法或者需求要落地成一个产品，一个是在现有产品或者项目中添加需求、重构或者修bug”

记录说明：仅保存原始需求事实；尚不在本记录中推导产品模型、入口、页面或内部架构。

---

## HRE-20260924-002 — 从零开始时先讨论想法，再形成 Project

上下文：Owner 提出两种候选使用方式：

- A：先创建 Project，再在 Project 中逐步澄清想法；
- B：先直接向 HyAgent 表达想法，经过讨论、研究和初步产品定义后，再正式沉淀为 Project。

Human 原始表达：

> “B”

记录说明：Human 明确选择 B；该选择的产品含义留到需求分析阶段处理。

---

## HRE-20260924-003 — 用户需求必须事实记录，不能只存在聊天上下文

Human 原始表达：

> “等一下，我要确认的是我和你聊的产品需求都会事实记录，而不是在聊天的上下文，这也是HyAgent以后必须这样做的，所有用户聊的需求必须事实记录，原始需求记录下再进行需求分析、设计”

记录说明：这是对 HyAgent 需求获取与事实治理方式的直接 Human 要求。原始表达已先记录；不得用后续摘要、分析或设计替代这条原始 Evidence。

---

## HRE-20260924-004 — HyAgent 工作空间应初始化 ADS 工作上下文

Human 原始表达：

> “我不这样看，ADS定义了.agents目录，HyAgent是否在工作时必须依赖.agents目录，我认为是的，所以每一个工作空间HyAgent都需要初始化，放入AGENTS.md和.agents目录，可以设计在.agents目录中”

记录说明：Human 明确提出 HyAgent 工作时应依赖 ADS 定义的 `.agents` 目录；每一个 HyAgent 工作空间都需要初始化 `AGENTS.md` 与 `.agents/`，并建议从零开始阶段的需求事实承载可以设计在 `.agents/` 中。该产品含义、目录结构和生命周期尚待 Requirements Analysis，不在本 Evidence 中提前定型。

---

## HRE-20260924-005 — `.agents` 与工作区当前事实可类比 Git 的 `.git` 与工作树

Human 原始表达：

> “我突然觉得现有的设计和git很像，过程的内容存在在.git中，仓库中放的是用户需要用的最新的事实，和HyAgent的理念一样”

记录说明：Human 提出 HyAgent 工作空间可参考 Git 的分层思路：过程性内容放入类似 `.git` 的内部区域，而工作区对用户呈现当前需要使用的最新事实。该类比目前作为需求/产品模型 Evidence 保存，具体边界与是否完全类比 Git 留待需求分析。

---

## HRE-20260924-006 — HyAgent 团队协作应沿 Git 类比进一步定义

Human 原始表达：

> “同样的，git也支持团队协作，那HyAgent的团队协作需求应该是怎样的呢”

记录说明：Human 要求在 `.agents` / 当前事实分层类比基础上继续分析 HyAgent 的团队协作需求。该问题目前作为需求分析输入保存，不在 Raw Evidence 中提前固化具体团队架构、同步协议或服务形态。

---

## HRE-20260924-007 — Human 需要以可视化的人类语义需求理解产品目的与验收结果

Human 原始表达：

> “继续讨论需求，基于.agents的讨论，HyAgent如果不把用户需求以可视化的方式呈现出来，是不是无法让所有用户明白的知道产品或者项目开发的目的，因为一旦使用HyAgent进行开发，很多技术细节是用户不关心的，或者就不掌握的，反而是人类的语义所表达的需求才是HyAgent与Human沟通的事实桥梁，用户可以知道运行的结果是不是他想要的，但用户不一定知道技术实现的细节对不对”

记录说明：Human 明确指出，HyAgent 需要把用户以自然语言表达的需求作为 Human 与 HyAgent 沟通和理解产品目的的事实桥梁，并以可视化方式向用户呈现；不能要求所有用户通过技术实现细节判断开发是否正确。Human 能够判断运行结果是否符合预期，但可能不具备验证内部技术实现正确性的专业能力。具体可视化形式、Human/专业 Review 边界与验收模型留待 Requirements Analysis。

---

## HRE-20260924-008 — Human 确认“产品目的透明、工程复杂度下沉”的核心原则

上下文：Owner 将上一条 Human Evidence 归纳为核心产品原则：

> “Human 不应该因为使用 AI 开发而失去对产品的理解和控制；恰恰相反，HyAgent 应该把复杂工程隐藏在下面，同时让产品目的、当前行为和验收结果比传统开发更加透明。”

Human 原始表达：

> “这个核心的产品原则说的和我想要的一致”

记录说明：Human 明确确认该核心产品原则与其目标一致。该确认可作为后续 Requirement Analysis 与 Product Design 的 Human Authority 输入，但具体界面、可视化形式和工程实现仍需后续分析，不能由本 Evidence 直接锁定。

---

## 本文件的事实边界

1. 本文件保存 Human 原始需求 Evidence，不把 Owner 的解释伪装成 Human 原话。
2. 原始 Evidence 与后续 Requirements Analysis、Target Product Requirement、Product Design 必须分层保存并可追溯。
3. 后续 Human 对需求的补充、纠正、否定或 supersede 也应先记录事实，再更新派生分析。
4. 聊天上下文可以帮助实时交互，但不能作为唯一需求事实源。
