# HyAgent 用户与责任模型

> 状态：Business Design Draft  
> 目的：区分“谁在使用 HyAgent”与“谁在某个 Goal 中承担 Human / Owner / Executor 责任”，避免把业务责任角色错误设计成固定 Agent 类型或固定组织岗位。

## 1. 两套概念必须分开

HyAgent 同时存在两种角色概念。

第一种是**用户身份 / Persona**，描述一个人在组织中的长期工作位置，例如产品负责人、技术负责人、工程师、领域能力维护者、平台管理员。

第二种是**交付责任角色**，描述某个具体 Goal 中谁对什么结果负责，即 Human、Owner、Executor。

两者不能直接一一绑定。

例如，一名技术负责人在某个 Goal 中可以同时是 Human 和 Owner；一名高级工程师在一个 Goal 中可能是 Owner，在另一个 Goal 中可能只是 Executor；自动化 Agent 可以承担 Owner 或 Executor 的部分工作，但不能因为它叫“Planner Agent”就天然拥有 Owner Authority。

---

## 2. 主要用户 Persona

### 2.1 产品 / 项目负责人

这类用户关心产品版本是否真正解决用户问题，而不是底层 Task 是否都关闭。

主要需求：

- 描述或确认当前产品目标；
- 查看当前 Slice 是否可用；
- 查看真正需要自己判断的 Decision；
- 验收完整 Goal；
- 根据真实使用结果决定下一阶段。

在多数产品型 Goal 中，他们通常承担 Human 责任。

### 2.2 技术负责人 / 架构负责人

这类用户对系统长期技术方向和工程质量负责。

主要需求：

- 确认 Owner 对需求的工程理解；
- 维护项目架构、ADR 和关键技术边界；
- Review 高影响方案；
- 处理架构类 Human Decision；
- 观察多个 Goal 是否正在破坏系统一致性。

在实际项目中，他们可能承担 Human、Owner 或 Reviewer 责任，取决于 Goal 类型。

### 2.3 一线工程师

包括软件、嵌入式、Qt/C++、Linux、Web、流媒体、设备侧等工程师。

主要需求：

- 快速获得当前 Task 所需上下文；
- 清楚知道 Scope、Constraints 和 Validation；
- 让重复性工程动作自动完成；
- 看到真实失败原因和 Evidence；
- 在需要人工接管时能够接管，而不是被系统隐藏执行细节。

他们通常是 Executor，也可能在自己负责的 Feature 中承担 Owner。

### 2.4 Domain Maintainer

负责维护某个专业领域的长期工程能力，例如 Qt、Rockchip、Streaming Media。

主要需求：

- 管理 Domain / Scenario；
- Review Skill、Pattern、Validation Recipe、Failure Signature；
- 判断 Experience Candidate 是否值得晋升；
- 维护版本和适用范围；
- 处理领域能力过时、冲突和弃用。

Domain Maintainer 不是每个 Task 的审批人。只有涉及领域资产变更时才进入流程。

### 2.5 平台 / 工程系统管理员

负责 HyAgent 本身在组织中的可用性和治理边界。

主要需求：

- 项目和组织接入；
- Provider / Tool / Worker 能力登记；
- 权限和安全边界；
- 审计；
- 平台运行状态；
- 能力目录与版本治理。

平台管理员不应自动获得项目产品决策权。

---

## 3. 三个交付责任角色

### Human

Human 对“为什么做”和“最终结果是否有价值”负责。

Human 不一定是一个具体自然人岗位名称。某些组织中 Human 可能是产品负责人，某些内部技术任务中可能是技术负责人；关键在于谁拥有当前 Goal 的最终业务/技术价值判断权。

### Owner

Owner 对“怎样把 Goal 做成可交付工程结果”负责。

Owner 必须拥有足够的项目事实、领域理解和 Review 能力。Owner 可以把 Task 委派出去，但不能把 Goal 责任一起委派掉。

### Executor

Executor 对“把当前被授权 Task 按定义完成并提供真实 Evidence”负责。

Executor 可以是 Human 工程师，也可以是 Agent、CI、测试 Worker 或设备 Worker。

---

## 4. Persona 与责任角色映射

| Persona | 可承担 Human | 可承担 Owner | 可承担 Executor | 说明 |
| --- | --- | --- | --- | --- |
| 产品 / 项目负责人 | 常见 | 可选 | 少见 | 更关注目标与最终验收 |
| 技术 / 架构负责人 | 常见 | 常见 | 可选 | 技术型 Goal 中可能同时是 Human + Owner |
| 一线工程师 | 可选 | 常见 | 常见 | 小 Feature 可直接担任 Owner |
| Domain Maintainer | 特定情况 | 特定情况 | 可选 | 主要对领域资产负责 |
| 平台管理员 | 少见 | 平台类 Goal | 平台类 Task | 不天然拥有项目产品 Authority |
| Agent / Worker | 否 | 受授权时可以 | 可以 | 是否承担 Owner 取决于系统赋予的责任和 Authority，不取决于名字 |

---

## 5. 一个主体可以同时承担多个责任

HyAgent 不为了形式完整强制每个 Goal 都必须存在三个不同主体。

### Human + Owner

技术负责人提出一个内部重构 Goal，并且自己拥有最终技术验收权时，可以同时承担 Human 和 Owner。

### Owner + Executor

负责人具备本地修改能力，且任务简单、风险可控时，可以直接完成 Task，不需要为了“必须有 Executor”再启动另一个 Agent。

### Human + Owner + Executor

极小任务甚至可以由同一个 Human 工程师全部承担。HyAgent 仍然可以记录 Goal、Validation、Evidence 和 Acceptance，但不应把简单工作人为复杂化。

产品设计追求的是**责任清楚**，不是角色数量越多越好。

---

## 6. 多 Owner 问题

一个 Goal 默认只有一个当前 Owner。复杂项目可以有多个专业负责人参与，但需要有一个能够对完整 Goal 做最终 Engineering Acceptance 的主 Owner。

否则会出现：

- 每个子系统负责人都认为自己的部分完成；
- 没有人检查完整用户场景；
- 出现跨模块问题时互相等待；
- Human 被迫重新成为总协调者。

如果一个 Goal 过大到无法由一个 Owner 有效负责，应优先拆成多个有清晰产品边界的 Goal，而不是无限增加“共同 Owner”。

---

## 7. Owner 交接

长期运行中 Owner 可能需要切换，例如：

- Agent session 结束；
- 人员休假或职责变化；
- Goal 进入新的专业阶段；
- 需要更高 Authority 的负责人接管。

Owner 交接必须基于项目事实，而不是靠上一任 Owner 写一段聊天总结。

接管者至少需要能够读取：

- 原始 Human Intent；
- 当前 Engineering Goal；
- Scope / Constraints；
- 当前方案及重要 Decision；
- Task Pool 和依赖；
- 已有 Execution / Evidence；
- 当前 Review / REWORK；
- Known Risks；
- Human Acceptance 期望。

这也是后续技术架构必须支持“Owner responsibility continuity”的业务来源。

---

## 8. Human Authority 不等于所有操作审批权

Human 对最终价值负责，不代表每个操作都必须 Human 授权。

项目可以预先定义不同 Authority，例如：

- 普通源码修改由 Owner 授权；
- 受控测试环境部署由既有 Policy 自动允许；
- 删除生产数据需要 Human Decision；
- 某些架构边界修改需要技术负责人批准。

因此“Human”与“最高权限管理员”不是同义词。后续 Authority Design 需要根据业务风险建立更细的授权模型。

---

## 9. 对 Workspace 的要求

系统不能简单提供一个全员相同首页。

Human 需要看到 Goal、Decision 和 Acceptance；Owner 需要看到方案、Task Pool、Execution、Review 和 Risk；Executor 需要看到当前 Task 和必要上下文；Domain Maintainer 需要看到 Candidate 与 Replay；Admin 需要看到组织、项目、Provider 和审计。

这些视图共享同一事实，但按照责任过滤信息，避免用户被无关状态淹没。

---

## 10. 对后续技术架构的输入

Architecture Design 必须支持：

- Persona 与责任角色分离；
- 一个主体在不同 Goal 中承担不同责任；
- 一个主体同时承担多个责任；
- Goal 有且只有一个当前主 Owner；
- Owner 可交接且责任上下文连续；
- Agent / Worker 的能力与 Authority 分离；
- Human Product Authority 与系统操作权限分离；
- Workspace 根据责任角色展示不同视图但共享同一事实。
