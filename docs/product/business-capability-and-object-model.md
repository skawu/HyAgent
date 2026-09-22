# HyAgent 业务能力与对象模型

> 状态：Business Design Draft  
> 本文定义产品业务能力和稳定业务对象，不决定软件模块、服务拆分、数据库表、API 或消息协议。

## 1. 设计原则

HyAgent 的业务能力必须服务同一条主链路：

`Human Intent -> Owner Engineering Translation -> Task / Execution -> Owner Review -> Human Acceptance -> Experience`

能力域的划分依据是业务责任和用户工作方式，而不是未来代码目录。后续技术架构可以把一个业务域实现成多个模块，也可以把多个业务域放在同一服务中。

---

## 2. 业务能力域

### 2.1 Engineering Workspace

Engineering Workspace 是用户进入 HyAgent 后的统一工作入口，负责把 Project、Goal、Task、Execution、Review、Decision、Acceptance 和 Knowledge 组织在同一事实体系中。

核心能力：

- 项目总览；
- 当前产品 Slice；
- Goal / Feature 工作台；
- Task Pool 与依赖；
- Execution 和 Result；
- Change / Validation / Evidence；
- Owner Review 和 REWORK；
- Human Decision；
- Human Final Acceptance；
- 历史交付和 Experience。

Workspace 不以聊天会话作为一级业务对象。

### 2.2 Project Intelligence

Project Intelligence 负责保存项目长期事实，使 Owner 和 Executor 不需要每次重新阅读整个仓库和历史聊天。

核心能力：

- Project 定位与产品范围；
- 当前 Slice / Version；
- 主要 Repository / Asset；
- 架构与模块；
- 构建、测试、打包、部署方式；
- 运行环境与设备；
- 开发、Review、发布和安全规则；
- ADR / Decision；
- 已启用 Domain / Scenario / Skill；
- 已知 Failure Signature 和限制；
- 关键历史变更与兼容关系。

### 2.3 Goal & Requirement Management

该能力域负责从 Human 的业务表达形成 Engineering Goal。

核心能力：

- Intent Capture；
- Goal Clarification；
- Scope / Out of Scope；
- Constraints；
- Engineering Acceptance；
- Human Acceptance；
- Risk；
- Decision；
- Goal 生命周期。

它解决的是“到底要做成什么”，不是“怎么写代码”。

### 2.4 Owner Planning & Orchestration

该能力域承载负责人的工程转化和组织执行责任。

核心能力：

- 工程方案；
- Task Breakdown；
- Priority / Dependency；
- Task Admission；
- Task Pool；
- Executor Matching；
- Execution monitoring；
- REWORK；
- Human Decision escalation；
- Goal-level integration review；
- Delivery Summary。

这里的“Orchestration”是业务上的组织执行，不预设后续一定使用某种工作流引擎。

### 2.5 Task & Execution

该能力域负责具体任务落地。

核心能力：

- Task Contract；
- Executor identity / capability；
- Execution attempt；
- Workspace / environment；
- Change；
- Validation；
- Result；
- Evidence；
- Retry / recoverable failure；
- Blocking condition。

Task 与 Execution 必须分离：同一个 Task 可以有多次 Execution，例如首次实现、REWORK 或不同环境验证。

### 2.6 Change & Delivery

该能力域负责把“执行过修改”和“形成可交付变更”区分开。

核心能力：

- Change Set；
- 多文件 / 多仓库变更；
- Change Request；
- Review status；
- Integration；
- Artifact；
- Release / Delivery；
- 与 Goal / Task / Execution 的追溯关系。

PR / MR 只是 Change Request 的 Provider 表现，不是业务模型本身。

### 2.7 Validation, Evidence & Review

该能力域负责回答“有没有真的做成”。

核心能力：

- Validation Plan；
- Validation Run；
- Evidence collection；
- Evidence provenance；
- Owner Review；
- PASS / REWORK / HUMAN_DECISION；
- Goal Engineering Acceptance；
- Human Product Acceptance；
- Known Risk / Remaining Issue。

### 2.8 Domain Engineering

Domain Engineering 负责组织专业软件工程能力。

核心能力：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- 适用范围；
- 版本与兼容；
- Provenance；
- Project enablement。

它围绕专业工程问题组织能力，不围绕“架构师 / 开发 / 测试”这种人格化角色组织。

### 2.9 Knowledge & Experience

该能力域负责从真实任务形成可治理的经验资产。

核心能力：

- Experience Candidate；
- Replay；
- Cross-project reuse；
- Promotion；
- Rejection；
- Deprecation；
- Provenance；
- Confidence / applicability。

### 2.10 Organization & Administration

用于团队和企业级使用场景。

核心能力：

- Organization / Project；
- Member / Role；
- Authority；
- Capability Catalog；
- Provider connection；
- Audit；
- Policy / boundary；
- Usage / governance view。

这些能力不是 Slice 0 的全部前置条件，但业务模型需要保留扩展位置。

---

## 3. 核心业务对象

### Organization

组织级治理边界。表达项目归属、成员、组织级规则、能力资产和共享经验。

### Project

用户持续开展工程工作的业务边界。Project 可以关联多个仓库、设备、CI、文档和外部系统，但这些都只是 Project 的资源，不等于 Project 本身。

### Project Profile

项目长期结构化事实。至少描述项目目标、架构、模块、规则、环境、构建验证方式、当前 Slice、可用 Domain/Skill 和已知限制。

### Slice

当前阶段准备交付给真实用户的可用产品结果。Slice 不是 Sprint，也不是模块里程碑。

### Goal / Feature

Human 真正关心的完整结果。Goal 可以由多个 Task 共同完成，Human 最终验收 Goal，而不是验收孤立 Task。

### Task

Owner 为完成 Goal 定义的可执行工程单元。Task 必须具备清晰 Scope、Constraints、Validation 和 Evidence 要求。

### Execution

某个 Task 的一次实际执行尝试。一个 Task 可以因为 REWORK 或多环境验证产生多个 Execution。

### Executor

执行 Task 的责任主体或执行单元。Executor 可以是 Agent、Worker、CI、设备自动化或 Human 工程师。

### Change

Execution 产生的工程变更集合。它可能跨文件、仓库或外部工程对象。

### Change Request

Change 进入 Review / Integration 的 Provider-neutral 业务对象，例如 GitHub PR、GitLab MR。

### Validation

对 Goal、Task、Change 或行为是否满足条件进行验证的活动。

### Evidence

支持判断的可追溯事实。Evidence 必须可以回答“这个结论依据是什么”。

### Review

具有责任边界的工程判断。Owner Review 可以针对方案、Task Result、Change、Validation 或整个 Goal。

### Decision

需要明确责任主体选择的事项。Human Decision 是 Decision 的一种，不是所有流程的默认步骤。

### Acceptance

对结果是否满足当前层级要求的确认。至少区分 Task/Engineering Acceptance 与 Human Product Acceptance。

### Domain

专业技术能力的长期分类边界，例如 Qt、Rockchip、Streaming Media、Web。

### Scenario

Domain 中的具体工作情境，例如 Qt Embedded、Rockchip Debugging、Cross-platform Adaptation、Offline Deployment。

### Skill

可以复用、可以验证的工程方法或操作能力。Skill 不是一句 Prompt。

### Pattern

经过多次实践验证稳定有效的设计或处理模式。

### Validation Recipe

可以复用的验证方法，包括前置条件、步骤、结果判断和 Evidence 要求。

### Failure Signature

已知失败模式及其识别特征、验证方式和处理经验。

### Experience

从真实 Execution 和 Review 中产生、经过适用性和验证治理后可以复用的经验资产。

---

## 4. 关键关系

业务对象之间的核心关系如下。

| 上层对象 | 下层对象 | 关系 |
| --- | --- | --- |
| Organization | Project | 一个组织包含多个项目 |
| Project | Slice | 项目在某一时刻有当前产品 Slice |
| Project | Goal | 项目持续产生多个 Goal |
| Goal | Task | 一个 Goal 由一个或多个 Task 支撑 |
| Task | Execution | 一个 Task 可以有多次执行尝试 |
| Execution | Change | 执行可以产生变更 |
| Execution | Validation | 执行需要运行验证 |
| Validation | Evidence | 验证产生可追溯事实 |
| Goal / Task | Review | 负责人对结果进行 Review |
| Goal | Acceptance | Goal 最终经过工程和 Human 两层验收 |
| Domain / Scenario | Skill | Skill 在特定专业范围内适用 |
| Task / Execution | Skill | 实际任务可以使用多个 Skill |
| Execution | Experience Candidate | 真实执行可以产生经验候选 |

---

## 5. 必须保持的对象边界

以下边界后续技术架构不得重新混淆：

- Project ≠ Repository；
- Slice ≠ Sprint ≠ Milestone；
- Human Intent ≠ Engineering Goal；
- Goal ≠ Task；
- Task ≠ Execution；
- Execution ≠ Executor；
- Change ≠ Change Request；
- Validation ≠ Evidence；
- Evidence ≠ Executor 自报；
- Review ≠ Acceptance；
- Owner Engineering Acceptance ≠ Human Product Acceptance；
- Merge ≠ Goal Completed；
- Domain ≠ Agent Role；
- Skill ≠ Prompt；
- Experience ≠ Chat History。

这些区分不是术语洁癖，而是为了避免后续系统把“代码合并”“Agent 说完成”“某次执行成功”误判成完整产品目标完成。

---

## 6. Task 与当前 Slice 的关系

每个 Task 都应该说明它对当前可用版本的价值关系。

| 分类 | 定义 | 默认处理 |
| --- | --- | --- |
| slice-critical | 直接阻塞当前用户闭环 | 优先处理 |
| hard-prerequisite | 用户不直接感知，但不完成就不能安全/正确交付 | 必须处理 |
| slice-supporting | 支撑当前 Slice，但不直接阻塞主链路 | 根据资源安排 |
| future-slice | 明确属于后续版本 | 不进入当前可执行池 |
| architecture-only | 只服务长期设计或探索 | 不自动获得当前实现优先级 |

该分类帮助 Owner 控制范围，避免产品长期停留在“内部模块不断完成，但用户版本始终不可用”的状态。

---

## 7. Domain × Scenario × Project × Task

这四个维度共同决定当前任务需要什么专业能力。

| 维度 | 回答的问题 |
| --- | --- |
| Domain | 需要哪些长期专业知识 |
| Scenario | 当前属于什么工程情境 |
| Project | 本项目有哪些独有事实和约束 |
| Task | 这次具体要做成什么 |

例如：

`Qt + Rockchip + Embedded Debugging + RK3588 项目 + 修复 QML 视频长期运行后花屏`

它表示当前任务需要组合 Qt、Rockchip、多媒体和嵌入式调试相关能力，同时遵守该项目自己的架构、设备环境、构建方式和验证规则。

这套模型的目的，是让同一 Domain 能跨项目复用、同一项目能组合多个 Domain，而不是为每个项目复制一套固定 Agent。

---

## 8. Experience 生命周期

Experience 从真实任务中产生，生命周期至少包括：

`LOCAL -> CANDIDATE -> ACCEPTED -> DEPRECATED`

并保留 `REJECTED`。

业务规则：

- 一次成功最多证明方法在当前上下文有效；
- Candidate 必须保留来源 Project、Task、Execution 和 Evidence；
- 跨项目不一定比项目内经验“更高级”，关键在适用范围是否清楚；
- 新版本导致经验不再适用时必须能 Deprecated；
- 被证明错误或不可复用的 Candidate 应进入 REJECTED，而不是继续留在“知识库”污染后续任务。

---

## 9. 对后续技术架构的约束

后续 Architecture Design 必须能够保持上述业务对象和责任关系，不得为了某个框架方便把它们压缩成一个统一 Task 状态或一张万能表。

尤其要保留：

- Goal 与 Task 的层级关系；
- Task 与 Execution 的独立生命周期；
- Owner 与 Executor 的责任边界；
- Review 与 Acceptance 分层；
- Evidence 的可追溯性；
- Project facts 与 chat context 分离；
- Domain / Skill / Experience 的版本和适用范围；
- Provider 对象只是业务对象的 Binding，而不是核心语义本身。
