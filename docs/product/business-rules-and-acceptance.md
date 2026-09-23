# HyAgent 业务规则、Review 与验收设计

> 状态：Business Design Draft  
> 关联：#17、#19、#20、#21  
> 本文定义业务规则，不指定规则引擎、状态机实现、数据库或 API。

## 1. 目的

HyAgent 要实现高自动化，但不能把“自动化”理解成“系统里没人负责”。越是自动执行，越需要把哪些事情可以自行推进、哪些事情必须 Review、哪些事情必须 Human Decision 说清楚。

本文把这些边界写成业务规则，作为后续 Workspace、权限、任务调度、运行时 Gate 和技术架构的输入。

---

## 2. 责任优先于自动化

HyAgent 的第一条业务规则是：任何关键结果都必须有明确责任主体。

| 事项 | 默认责任主体 |
| --- | --- |
| 业务目标与最终价值 | Human |
| Engineering Goal | Owner |
| 工程方案 | Owner |
| Task Breakdown | Owner |
| Task 执行 | Executor |
| Task Result | Executor |
| 工程 Review | Owner |
| REWORK | Owner |
| Human Decision | Human |
| 最终产品验收 | Human |
| Experience Candidate | Owner / System |
| Experience Promotion | 具有治理责任的维护者 |

自动化可以代替机械动作，但不能消除这些责任关系。

---

## 3. 负责人 Direct First

负责人在具备能力、权限和工具时，可以直接完成一部分工作，不要求为了“角色齐全”强行委派给 Executor。

业务原则是：

- 负责人能直接完成且风险可控的工作，可以直接完成；
- 只有存在执行能力、环境、权限、专业技能或工作量上的实际原因时，才需要委派；
- 是否委派不改变负责人对 Goal 的最终工程责任。

因此 Owner 和 Executor 不是必须物理分离的两个进程，也不是固定两种 Agent 产品。它们首先是责任边界。

---

## 4. Task 准入规则

Task 进入可执行状态前，负责人必须确认以下事实。

### 4.1 Goal 可追溯

Task 必须能追溯到一个明确 Goal / Feature，说明为什么需要它。不能存在“因为技术上最好顺便做一下”而进入当前任务池的工作。

### 4.2 Scope 可判断

执行者能够判断哪些工作属于当前 Task，哪些不属于。Scope 不清时，执行者应返回 Owner，而不是自行扩大工作。

### 4.3 依赖可判断

上游依赖已经满足，或者负责人明确允许并行。依赖不能只存在于聊天记忆中。

### 4.4 Validation 可执行

至少有一种方式验证 Task 是否达到要求。完全无法验证的任务不应该进入执行状态，除非它本身就是探索性 Spike，并明确探索完成条件。

### 4.5 权限与环境具备

执行者实际具备完成任务所需的权限、工作区、设备、工具或外部系统访问条件。缺少这些条件时应标记阻塞，不应通过“先做能做的部分”掩盖任务不可执行。

### 4.6 无未解决关键 Decision

如果存在一个决定会实质改变实现方向，就不能让不同 Executor 基于不同假设并行做出不可合并的结果。

---

## 5. Executor 连续执行规则

执行者一旦开始执行当前 Task，应在 Task 边界内尽量连续推进。

执行者可以自行处理：

- 普通编译失败；
- 已有测试失败后的局部修正；
- 明确 Validation 要求下的重试；
- 局部代码或配置错误；
- 已知 Failure Signature 可以解释的问题；
- 不改变 Goal / Scope 的小范围实现调整。

执行者必须返回 Owner 的情况包括：

- 发现原 Scope 无法完成 Goal；
- 实现需要突破当前架构边界；
- 需要修改验收标准；
- 需要高风险或不可逆操作；
- 发现项目事实与 Task Contract 明显冲突；
- 继续工作会与其他活动产生写入冲突；
- 当前任务实际已经变成另一个 Goal。

返回 Owner 不等于请求 Human。大多数情况仍由 Owner 重新规划或 REWORK。

---

## 6. Review Gate

Owner Review 是每个可交付结果的工程责任 Gate。

### 6.1 PASS

PASS 表示当前结果满足当前层级的工程条件，并不自动表示 Human 已经完成最终验收。

Task PASS 至少要求：

- Scope 内工作完成；
- Required Validation 执行；
- Evidence 足够；
- 没有已知的阻断性问题；
- 没有未解释的偏离；
- 变更符合项目架构和规则。

Goal PASS（Engineering Acceptance）还要求多个 Task 的组合效果满足整体工程目标。

### 6.2 REWORK

REWORK 表示 Owner 已经能明确指出为什么当前结果不够，以及下一轮需要改什么。它是工程流程的一部分，不需要 Human 重新批准。

一个有效的 REWORK 应包含：

- 不通过的具体条件；
- 相关 Evidence；
- 需要修正的范围；
- 需要新增或重新执行的 Validation；
- 是否沿用原 Task 或需要重新拆分 Task。

### 6.3 HUMAN_DECISION

HUMAN_DECISION 只表示现有项目事实和 Owner 授权不足以决定下一步。它不是错误状态，也不是常规 Review 结果。

---

## 7. Human Decision 规则

### 7.1 需要 Human Decision

典型情况：

- 两个产品行为都合理，但价值取舍不同；
- Scope 需要扩大到原需求之外；
- 架构选项涉及长期成本、兼容或业务路线；
- 操作可能丢失数据、破坏兼容或造成不可逆影响；
- Human 的两个验收期望互相冲突；
- 当前 Slice 资源或优先级冲突需要业务侧重新选择。

### 7.2 不需要 Human Decision

典型情况：

- 需要补一个测试；
- 代码 Review 发现 bug；
- 构建失败需要修复；
- 负责人要求按既定架构重写；
- 某个 Task 需要第二轮执行；
- 当前任务可以按已有 ADR 或规则直接判断；
- 执行者的局部方案不理想但负责人能给出明确 REWORK。

### 7.3 决策请求格式

Human 应看到的是“真正的选择”，而不是大量工程过程。

一个 Decision Card 应显示：

| 字段 | 示例 |
| --- | --- |
| 问题 | 是否允许为了兼容旧工程保留双格式 2 个版本周期？ |
| 背景 | 新格式简化实现，但直接切换会导致既有工程无法打开 |
| 选项 A | 直接切换，当前实现最简单，但破坏旧工程 |
| 选项 B | 双格式兼容 2 个版本，成本更高但迁移平滑 |
| Owner 建议 | B |
| 理由 | 当前产品定位优先保证项目连续性 |
| 不决策后果 | 当前迁移 Task 保持阻塞，其他无关工作可继续 |

---

## 8. Acceptance 分层

### 8.1 Task Acceptance

判断某个 Task 是否按定义完成。责任主体通常是 Owner。

### 8.2 Goal Engineering Acceptance

判断多个 Task 组合后是否形成完整工程结果。责任主体是 Owner。

### 8.3 Human Product Acceptance

判断最终结果是否真正解决需求。责任主体是 Human。

三者不能合并成一个“Done”。

例如：

- Task A/B/C 都 PASS；
- Goal Engineering Acceptance 发现实际用户路径不完整，因此 REWORK；
- 完成 REWORK 后 Owner 通过；
- Human 实际体验后认为交互仍然不符合预期；
- Goal 回到 Understood / Planned，再次调整。

这不是流程失败，而是正常产品开发事实。

---

## 9. Evidence 规则

Evidence 是支持判断的事实，不是长篇自述。

可以作为 Evidence 的内容包括：

- 构建和测试结果；
- CI 状态；
- 代码 diff；
- 运行日志；
- 截图或实际界面结果；
- 设备返回值；
- 性能数据；
- 版本与 commit；
- 可重复的验证步骤；
- 外部 Provider 的真实状态。

“Executor 表示测试已通过”不算充分 Evidence。执行者的总结可以帮助阅读，但结论必须能回到真实事实。

---

## 10. Scope Drift 规则

执行过程中发现额外问题是常态，但不是所有额外问题都应该立即修复。

负责人需要把发现的问题分为：

| 类型 | 处理方式 |
| --- | --- |
| 当前 Goal 必须处理 | 纳入当前 Scope 或新建依赖 Task |
| 不处理会导致当前结果不可用 | hard-prerequisite |
| 与当前 Goal 相关但不阻塞 | 记录为后续 WorkItem |
| 纯长期优化 | future-slice / architecture-only |
| 与当前工作无关 | 不纳入本轮 |

这样可以避免“顺手优化”不断扩大任务，导致每个版本都无法形成可用结果。

---

## 11. 并发与冲突的业务规则

即使后续技术上支持大量并行执行，业务上仍需限制并发。

- 同一 Goal 可以并行多个 Task；
- 任务并行前必须确认依赖与写入范围；
- 对同一不可合并对象的并行修改必须由 Owner 串行化或明确协调；
- 一个物理工作区在同一时刻只能有一个明确写入责任主体；
- Executor 不因为空闲就自行从 future-slice 抢工作；
- Owner 可以因新事实暂停、撤销或重排任务。

并发服务于交付速度，而不是追求“Agent 数量”。

---

## 12. 经验沉淀规则

任务结束后，系统可以生成 Experience Candidate，但不能自动把一次成功变成组织标准。

Candidate 至少要保留：来源 Task、Project、适用条件、使用过的 Skill、Validation、Outcome 和已知限制。

晋升为 ACCEPTED 需要额外验证，例如：

- 在同一项目重复使用；
- 在另一个项目复用；
- Replay 通过；
- Domain Maintainer Review；
- 没有与新版本架构或规则冲突。

被证明只适用于特定项目的经验，可以保留为 Project-local，而不是勉强提升成 Generic Knowledge。

---

## 13. 对产品界面的要求

业务规则最终必须能被用户看见，而不是只存在于后台。

Human 应看到：Goal、当前状态、真实 Decision、最终结果和 Acceptance。

Owner 应看到：方案、Task Pool、依赖、Executor、Execution、Validation、Evidence、Review 和 REWORK。

Executor 应看到：当前 Task、Scope、Constraints、Context、Validation 和 Evidence 要求。

任何页面如果要求 Human 反复点击“继续”来驱动普通执行，都与本文业务规则冲突。
