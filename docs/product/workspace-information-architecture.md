# Engineering Workspace 信息架构

> 状态：Business Design Draft  
> 本文定义用户在 HyAgent 中看到什么、从哪里进入工作、不同责任角色怎样共享同一套项目事实。本文不决定前端框架、页面组件库或后端服务结构。

## 1. 设计原则

Engineering Workspace 是 HyAgent 的主要产品入口。它首先是工程工作空间，其次才是对话入口。

用户打开 HyAgent 后，应该立即知道当前项目在做什么、有哪些重要 Goal、哪些工作正在执行、哪里被阻塞、是否有需要 Human 处理的 Decision，以及哪些结果已经可以验收。聊天可以作为创建 Goal、补充需求和解释结果的交互方式，但不能成为唯一的信息组织方式。

Workspace 必须围绕以下稳定对象组织：

`Project -> Slice -> Goal -> Task -> Execution -> Change / Validation / Evidence -> Review -> Acceptance -> Experience`

Human、Owner、Executor 使用同一套对象，只看到与自己责任相关的不同视图。

---

## 2. 顶层导航

推荐顶层信息架构包含：

| 一级入口 | 主要用途 | 主要用户 |
| --- | --- | --- |
| Home | 跨项目总览、待处理 Decision、待验收结果、风险 | Human / Owner |
| Projects | 项目、当前 Slice、项目事实、模块与环境 | 全部 |
| Goals | Feature / WorkItem 的端到端交付状态 | Human / Owner |
| Tasks | Task Pool、依赖、执行和阻塞 | Owner / Executor |
| Changes | 工程变更、Change Request、集成和交付状态 | Owner / Executor |
| Reviews | Owner Review、REWORK、Human Decision、Acceptance | Human / Owner |
| Domains & Skills | Domain、Scenario、Skill、Pattern、Recipe、Failure Signature | Owner / Maintainer |
| Experience | Experience Candidate、Replay、Promotion、历史经验 | Owner / Maintainer |
| Administration | 组织、成员、项目、权限、能力目录、审计 | Admin |

顶层导航可以随着 Slice 简化，但业务对象关系应保持稳定。例如 Slice 0 可以把 Goals、Tasks、Changes、Reviews 合并在一个项目工作台里，不必为了“架构完整”一次性做出全部页面。

---

## 3. Home：用户首先需要看到什么

Home 不以“最近聊天”作为主体，而以当前工程责任为主体。

### 3.1 Human 首页

Human 首页优先显示：

- **需要我决定**：真正的 Human Decision；
- **等待我验收**：已经通过 Owner Engineering Acceptance 的完整 Goal；
- **我关注的 Goal**：当前整体进展、风险和预计下一步；
- **最近完成**：已经验收的产品结果；
- **使用反馈**：当前 Slice 的真实使用反馈和待处理问题。

Human 不需要默认看到几十个底层 Task、执行日志和构建输出。

### 3.2 Owner 首页

Owner 首页优先显示：

- 当前负责的 Goal；
- 可执行 Task Pool；
- 正在执行和长时间无进展的 Task；
- 等待 Review 的 Result；
- REWORK 中的任务；
- 需要 Owner 判断但不需要 Human 的异常；
- 需要升级为 Human Decision 的事项；
- 当前 Slice 的端到端完成情况；
- 最近出现的重复 Failure Signature 或异常模式。

### 3.3 Executor 首页

Executor 首页不需要展示整个产品 backlog。重点是：

- 当前已授权 Task；
- 当前 Task 所需上下文；
- Scope / Constraints；
- 必需 Validation；
- Evidence 要求；
- 当前工作区/环境状态；
- 完成后 Result 提交入口。

如果 Executor 当前没有可执行 Task，应明确处于 AVAILABLE / WAITING 状态，而不是鼓励它自行浏览 future backlog。

---

## 4. Project Workspace

Project Workspace 是项目长期事实的主入口。

页面需要回答：

- 这个项目是什么产品；
- 当前用户是谁；
- 当前 Slice 交付什么真实价值；
- 主要架构和模块是什么；
- 代码、文档、设备和外部系统在哪里；
- 当前有哪些 Goal；
- 哪些 Domain / Scenario / Skill 已启用；
- 有哪些关键规则和 ADR；
- 构建、测试、设备验证怎么做；
- 最近有哪些重要风险、Decision 和变更。

### 4.1 Project Header

建议固定显示：

- Project Name；
- 当前 Slice / Version；
- Project Owner；
- 当前状态；
- 主要 Provider / Repository 摘要；
- 运行环境摘要；
- 当前风险数量；
- 待 Human Decision 数量。

### 4.2 Current Slice

当前 Slice 不是 Sprint 状态板，而是用户价值卡片。

必须显示：

| 字段 | 含义 |
| --- | --- |
| Target User | 这一版本服务谁 |
| User Value | 用户拿到什么实际结果 |
| End-to-end Scenario | 用户如何完成完整场景 |
| Required Capabilities | 这个场景成立需要哪些能力 |
| Non-goals | 当前明确不做什么 |
| Usability Acceptance | 怎样算真实可用 |
| Current Blockers | 哪些问题阻塞闭环 |
| Usage Feedback | 当前真实使用反馈 |
| Next Slice Trigger | 什么事实会决定下一阶段 |

### 4.3 Project Facts

Project Facts 不应是一篇很长的“项目 Prompt”，而是可浏览的长期事实集合。可以按以下分类组织：

- Product & Scope；
- Architecture & Modules；
- Repositories & Assets；
- Build / Test / Package；
- Runtime / Devices；
- Rules & Policies；
- ADR / Decisions；
- Domain / Skills；
- Compatibility；
- Known Issues / Failure Signatures。

---

## 5. Goal Workspace

Goal Workspace 是 Human 与 Owner 之间最重要的共享页面。

它应该以“这个目标有没有真正做成”为中心，而不是以 Task 数量为中心。

### 5.1 Goal Summary

顶部固定显示：

- 原始 Human Intent；
- Owner 对需求的当前理解；
- Expected Outcome；
- In Scope / Out of Scope；
- Constraints；
- Engineering Acceptance；
- Human Acceptance；
- 当前业务阶段；
- Owner；
- 当前风险。

Human 应能很容易比较“我原来怎么说的”和“负责人现在怎么理解的”，避免项目做了很久以后才发现方向偏了。

### 5.2 Solution

展示当前工程方案以及关键理由：

- 方案概览；
- 影响范围；
- 关键设计决定；
- 复用的现有能力；
- 主要风险和验证方式；
- 与项目架构/ADR 的关系。

方案发生变化时保留 Decision 和版本历史，不用聊天消息覆盖旧结论。

### 5.3 Task Breakdown

以树或依赖视图展示 Task，而不是只展示平铺 Issue 列表。

每个 Task 至少显示：

- Goal；
- Slice Relation；
- Scope；
- 依赖；
- 当前状态；
- Executor；
- Validation；
- 最近 Result / Review；
- 是否阻塞 Goal。

负责人可以在这里调整优先级、依赖、准入和执行者。

### 5.4 Goal Timeline

Timeline 记录重要业务事件：

- Human Intent；
- Owner Understanding；
- 方案确认；
- Task 创建/调整；
- Execution 开始/完成；
- Owner Review；
- REWORK；
- Human Decision；
- Engineering Acceptance；
- Human Acceptance；
- Experience Candidate。

Timeline 的目标是可追溯，而不是保存所有低价值日志。

---

## 6. Task Workspace

Task Workspace 服务 Owner 和 Executor。

### 6.1 Task Contract

页面上方固定展示：

- Goal；
- Scope；
- Constraints；
- Required Work；
- Validation；
- Evidence；
- Stop Conditions；
- Baseline；
- Owner；
- Executor；
- Dependency / Claim / Workspace 状态。

执行者不能因为 Contract 内容隐藏在评论或长聊天中而误解任务。

### 6.2 Execution Area

展示当前或历史 Execution：

- 使用的环境；
- 实际 Change；
- 执行命令和关键动作摘要；
- Validation 结果；
- 失败和重试；
- Evidence；
- Deviation；
- Result。

机械日志可以折叠，但必须可追溯。

### 6.3 Review Area

Owner 在同一 Task 页面完成 Review：

- Goal / Scope 对照；
- Change Summary；
- Validation；
- Evidence；
- Risks；
- PASS / REWORK / HUMAN_DECISION；
- Review Notes；
- 下一轮要求。

这样 Executor 返回结果后不需要 Human 再复制内容给 Owner。

---

## 7. Human Decision Center

Decision Center 只承载真正需要 Human 处理的问题。

Human 看到的每个 Decision 应采用清晰卡片形式：

- 决策问题；
- 为什么现在必须决定；
- 选项；
- 每个选项的影响；
- Owner 建议；
- 不立即决策的影响；
- 关联 Goal / Project。

Decision Center 不展示普通 REWORK、构建失败或 Executor 重试。

目标是让 Human 相信：只要 HyAgent 主动打断我，这件事就值得我判断。

---

## 8. Human Acceptance Workspace

Human Acceptance 页面应刻意隐藏不必要的内部复杂度。

Human 需要看到：

### 8.1 最初目标

- 原始需求；
- Owner 最终理解；
- 本次交付范围。

### 8.2 最终结果

根据项目类型展示真实结果，例如：

- 可操作界面；
- 运行中的功能；
- 设备实测结果；
- Before / After；
- 可下载构建产物；
- Demo / Screenshot / 视频；
- 性能对比。

### 8.3 工程摘要

只保留 Human 有必要知道的内容：

- 关键变更；
- 已完成验证；
- 已知限制；
- 风险；
- Owner Engineering Acceptance 结论。

### 8.4 Human 操作

Human 可以：

- Accept；
- Reject with Feedback；
- Request Scope Change；
- 暂不验收并保留反馈。

Reject 之后由 Owner 重新理解，不直接生成一个给 Executor 的原样转发任务。

---

## 9. Review Workspace

Review Workspace 面向 Owner，解决“怎么快速判断执行结果是否真的做成”。

推荐采用证据驱动布局，而不是聊天时间线：

| 区域 | 内容 |
| --- | --- |
| Goal | 当前 Task / Goal 要达到什么 |
| Change | 实际改了什么 |
| Validation | 跑了什么验证、结果如何 |
| Evidence | 支持结论的事实 |
| Deviation | 哪里与方案不同 |
| Risk | 还剩什么风险 |
| Decision | PASS / REWORK / HUMAN_DECISION |

Owner 应能直接从 Review Workspace 打开代码 diff、日志、截图、CI 或设备结果，而不依赖 Executor 手工描述。

---

## 10. Knowledge & Experience Workspace

### 10.1 Domain Catalog

按 Domain / Scenario 浏览可用专业能力，显示：

- 适用场景；
- Skills；
- Validation Recipes；
- Failure Signatures；
- 支持项目；
- 版本与兼容；
- Provenance。

### 10.2 Experience Candidate

每个 Candidate 显示：

- 来自哪个真实 Project / Task；
- 当时问题是什么；
- 使用了什么方法；
- 有什么 Evidence；
- 适用范围；
- 已 Replay / 复用次数；
- 当前状态。

避免出现一个看起来很专业但无法知道来源的“AI 经验库”。

---

## 11. Chat 在 Workspace 中的位置

Chat 是交互方式，不是事实模型。

适合使用 Chat 的地方：

- Human 描述新需求；
- Human 补充业务背景；
- Owner 解释方案；
- 用户追问某个 Decision；
- 用户让系统解释某个 Review 或 Evidence。

不应该只存在于 Chat 的内容：

- Goal；
- Task Contract；
- Decision；
- Review；
- Acceptance；
- 项目规则；
- ADR；
- Evidence；
- 最终设计文档。

一旦对话形成正式结论，就要进入相应业务对象或项目文档。

---

## 12. Slice 0 的最小 Workspace

首个可用版本不需要一次实现全部顶层页面。Slice 0 可以收敛为一个单项目工作台，但必须完整覆盖主闭环。

最小页面集合：

1. **Project Home**：当前 Slice、Goal、Decision、待验收；
2. **Goal Workspace**：Intent、Owner Understanding、Solution、Task Breakdown、整体状态；
3. **Task Workspace**：Task Contract、Execution、Validation、Evidence、Review；
4. **Decision Card**：真正 Human Decision；
5. **Human Acceptance**：最终结果和验收。

如果这五个入口能让一个真实项目完成 Human → Owner → Executor → Owner → Human 的完整闭环，就已经是可用产品。后续页面拆分由真实使用反馈决定。

---

## 13. UX 验收原则

Workspace 设计最终要满足以下体验要求：

- Human 不需要理解 ADS 内部状态才能用产品；
- Human 不需要频繁复制粘贴 Agent 输出；
- Owner 可以在一个 Goal 下管理方案、Task、Execution、Review 和 Acceptance；
- Executor 能在一个页面明确知道当前允许做什么；
- 任何“完成”都可以回到 Evidence；
- 任何真正 Human Decision 都能说明为什么必须由 Human 决定；
- 真实结果比过程日志更容易被找到；
- 项目再次打开时，不依赖之前聊天才能理解当前状态。
