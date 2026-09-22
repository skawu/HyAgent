# HyAgent 业务术语表

> 状态：Business Design Draft  
> 目的：固定 Business Design V1 中的核心术语。后续 UX、技术架构、数据模型和 API 应优先沿用这些业务语义，除非新的 Human Decision 明确修改。

## 1. 产品与内核

### HyAgent

唯一产品名称。面向专业软件工程领域的智能软件工程平台。

### ADS

HyAgent 内部的工程治理内核概念，用于承载确定性工程控制、Authority、Execution、Evidence、Review、Acceptance 等能力来源。

ADS 不再作为与 HyAgent 并列的独立产品阶段，也不用于对外定义完整产品。

---

## 2. 责任主体

### Human

对当前 Goal 的业务意图、关键价值判断和最终产品验收负责的主体。

Human 不等于平台管理员，也不等于所有操作的审批人。

### Owner / 负责人

对当前 Goal 的端到端工程交付负责的主体。负责需求理解、方案、Task Breakdown、Task Pool、执行组织、Review、REWORK、Decision escalation 和 Engineering Acceptance。

### Executor / 执行者

对当前已授权 Task 的具体执行和验证负责的主体。

### Persona

用户在组织中的长期身份，例如产品负责人、技术负责人、一线工程师、Domain Maintainer、平台管理员。Persona 与 Human / Owner / Executor 责任角色不是一一对应关系。

---

## 3. 需求与工作对象

### Intent

Human 最初表达的需求、问题、期望和使用背景。Intent 保留原始业务语义，不等同于工程任务。

### Goal

Business Design V1 中表示“Human 真正希望做成的完整结果”的 canonical term。

Goal 是 Owner 承担端到端工程责任、Human 最终进行产品验收的对象。

### Feature

产品语境下的一类 Goal。文档可以用“Feature”描述功能型 Goal，但业务模型仍统一落到 Goal，不把 Feature 建成第二套平行顶层对象。

### WorkItem

通用工程治理或外部 Provider 中用于表达“待处理工作”的抽象概念。Business Design 不把 WorkItem 与 Goal 视为同义词。

一个外部 WorkItem 可以映射到 Goal、Task、缺陷、研究事项等不同对象。后续 Architecture Design 再确定映射规则。

### Task

Owner 从 Goal 分解出的可执行工程单元。Task 具有明确 Scope、Constraints、Validation 和 Evidence 要求。

### Task Pool

Owner 已完成理解、分解和准入管理的 Task 集合。不是全部 backlog，也不是全部 Open Issue。

### Execution

某个 Task 的一次实际执行尝试。一个 Task 可以有多次 Execution。

---

## 4. 结果与交付

### Change

Execution 产生的工程变更集合。

### Change Request

Change 请求进入评审、集成或合并的业务对象。GitHub PR、GitLab MR 是 Provider Binding，不是核心业务语义本身。

### Result

一次 Execution 对当前 Task 产生的结构化结果，包括实际动作、变更、Validation、Evidence、失败、Deviation 和 Remaining Risk。

### Artifact

构建、测试、发布或验证过程中产生的可交付/可引用产物，例如安装包、镜像、测试报告或运行快照。

### Delivery

Goal 经过 Owner Engineering Acceptance 后形成、可提交 Human 验收的完整交付结果。

---

## 5. 验证、证据与判断

### Validation

为了判断某个 Goal、Task、Change 或声明是否满足条件而执行的验证活动。

### Evidence

支持判断的可追溯事实，例如测试结果、日志、CI 状态、截图、设备结果、性能数据、commit/diff。

### Review

责任主体基于 Goal、Change、Validation、Evidence 和项目规则进行的工程判断。

### PASS

当前 Review 层级满足工程条件，可以进入下一阶段。PASS 不自动等于 Human 最终验收。

### REWORK

当前结果未满足要求，但 Owner 已经有足够事实给出下一轮明确工作。REWORK 是正常工程闭环。

### HUMAN_DECISION

Owner 无法在现有事实、规则和授权范围内决定下一步，必须由 Human 做真实选择。

### Engineering Acceptance

Owner 对完整 Goal 的工程结果是否达到可交付条件的确认。

### Human Product Acceptance

Human 对完整 Goal 的真实产品效果是否满足需求的最终确认。

### Completed

默认表示 Goal 已完成 Human Product Acceptance，并且最终交付事实已经记录。Task、Execution 或 Change 自身的“完成”不能自动推出 Goal Completed。

---

## 6. 项目与产品演进

### Project

一组持续演进的软件工程目标、代码、资产、环境、规则和历史事实的业务边界。Project 不等于 Repository。

### Project Profile

Project 的长期结构化事实。它描述项目是什么、怎样构建/验证、有哪些架构和规则、有哪些环境和能力。

### Slice

当前阶段准备交付给真实用户的可用产品结果。Slice 以用户价值和端到端场景定义，不等于 Sprint 或内部模块里程碑。

### Project Facts

可追溯的长期项目事实集合，包括架构、模块、ADR、规则、构建、设备、当前 Slice、已知限制等。

---

## 7. 专业能力与经验

### Domain

长期专业工程领域，例如 Qt、Rockchip、Streaming Media。

### Scenario

Domain 下更具体的工程情境，例如 Embedded Debugging、Cross-platform Adaptation。

### Skill

可复用、可验证的工程方法或操作能力。Skill 不等于 Prompt。

### Pattern

经过多次真实实践验证有效的设计或处理模式。

### Validation Recipe

可复用的验证方法，包含前置条件、步骤、结果判断和 Evidence 要求。

### Failure Signature

已知失败模式的识别特征、验证方式和处理经验。

### Experience Candidate

从真实任务中提炼、尚未证明具有稳定复用价值的经验候选。

### Experience

经过适用性和验证治理、可以在明确范围内复用的工程经验资产。

---

## 8. Authority 与 Capability

### Authority

主体被允许做什么、决定什么的责任和授权边界。

### Capability

主体实际上能够完成什么工作的能力，例如访问代码、运行构建、操作设备、进行专业分析。

Authority 与 Capability 必须分离。一个 Executor 有修改代码的 Capability，不代表它有权修改 Goal、架构方向或验收标准。

---

## 9. 推荐用词

正式业务文档优先使用：

- “负责人”作为 Owner 的中文主称；
- “执行者”作为 Executor 的中文主称；
- “Goal”表示 Human 最终验收的完整结果；
- “Task”表示可执行工程单元；
- “工程验收”表示 Owner Engineering Acceptance；
- “最终产品验收”表示 Human Product Acceptance。

避免把“Agent”“WorkItem”“Issue”“PR”“会话”直接当作这些业务对象的同义词。
