# HyAgent Goal 交付生命周期

> 状态：Business Design Draft  
> 目的：定义一个真实 Goal 从 Human 提出需求到最终验收完成的业务阶段、责任主体、退出条件和回退规则。本文不指定状态机实现方式。

## 1. 为什么单独定义 Goal 生命周期

HyAgent 的最终交付对象是 Goal，不是 Task、Execution、PR 或某次 Agent 运行。

真实工程中经常出现以下情况：

- Task 都完成了，但完整用户场景仍然不能用；
- PR 已合并，但 Human 认为交互不是自己要的；
- Executor 自报成功，但缺少足够 Evidence；
- Owner 工程 Review 已通过，但真实设备结果仍未验收；
- Human 反馈导致 Goal 需要重新理解，而不是继续原 Task。

因此 Goal 必须拥有独立于 Task、Execution、Change、Review 的交付生命周期。

---

## 2. 生命周期总览

一个 Goal 的正常业务阶段如下：

`Intent Captured -> Understood -> Planned -> Executing -> Owner Review -> Engineering Accepted -> Human Acceptance -> Completed`

过程中允许进入：

- `REWORK`；
- `HUMAN_DECISION`；
- `BLOCKED`；
- `DEFERRED`；
- `CANCELLED`。

这些名称表达业务阶段，不要求未来技术实现用一个字段承载全部状态。Task、Execution、Review、Decision 和 Acceptance 应保持各自独立生命周期。

---

## 3. Intent Captured

### 责任主体

Human + Owner。

### 进入条件

Human 已经表达一个真实需求、问题或目标。

### 必须保留的事实

- 原始需求表达；
- 背景；
- 已知约束；
- Human 明确给出的验收期望；
- 提出时间与来源。

### 退出条件

Owner 已经理解到足以形成 Engineering Goal。

### 不允许的捷径

不能把原始 Human Prompt 直接当 Task Contract。

---

## 4. Understood

### 责任主体

Owner。

### 核心结果

形成稳定的 Engineering Goal。

至少需要明确：

| 内容 | 要求 |
| --- | --- |
| User Problem | 真实要解决的问题 |
| Expected Outcome | Human 最终能观察到的变化 |
| In Scope | 当前 Goal 必须完成什么 |
| Out of Scope | 当前明确不做什么 |
| Constraints | 架构、兼容、安全、环境、时间等边界 |
| Engineering Acceptance | Owner 如何判断工程上做成 |
| Human Acceptance | Human 最终如何判断产品上做成 |
| Known Risks | 当前已知不确定性 |

### Human 是否需要确认

Owner 应让 Human 能看到当前理解，但不要求所有 Goal 都增加一次机械“确认理解”步骤。

如果 Owner 的理解存在会显著改变产品行为、范围或验收标准的歧义，应发起 Human Decision；如果已有事实足够明确，可以继续规划。

### 退出条件

Owner 可以在不重新猜测目标的情况下形成工程方案。

---

## 5. Planned

### 责任主体

Owner。

### 核心结果

- 工程方案；
- 影响范围；
- 关键设计约束；
- Validation 策略；
- Task Breakdown；
- Task 依赖；
- Task 与当前 Slice 的关系；
- 需要的 Executor Capability；
- 关键风险和 Decision。

### 任务准入

只有满足 Task Admission 规则的 Task 才进入可执行池。

### 退出条件

至少一个当前必须执行的 Task 已具备可执行条件，或者 Owner 自己可以直接完成下一步。

---

## 6. Executing

### 责任主体

Owner 对 Goal 负责；Executor 对当前 Task 负责。

### 允许发生的事情

- 多个 Task 按依赖执行；
- 一个 Task 出现多次 Execution；
- Executor 在 Task 内处理普通可恢复失败；
- Owner 根据新事实调整后续 Task；
- 新发现问题被分类为当前必须处理、后续 WorkItem 或明确不处理。

### 重要约束

Executing 阶段不是“Owner 消失，Executor 自己跑完所有工作”。

Owner 需要持续掌握：

- Goal 是否仍然成立；
- 当前 Task 是否越界；
- 新 Evidence 是否改变原方案；
- 是否出现冲突、阻塞或真实 Decision；
- 当前工作是否仍服务本 Slice。

### 退出条件

当前需要执行的 Task 已完成到可以做 Goal 级工程 Review 的程度。

---

## 7. Owner Review

### 责任主体

Owner。

### Review 对象

不是 Executor 的文字总结，而是：

- Goal；
- Solution；
- Task Result；
- Change；
- Validation；
- Evidence；
- Project Rules；
- Risk；
- 完整用户场景。

### 可能结果

#### PASS

可以进入 Engineering Accepted。

#### REWORK

Owner 已经知道具体哪里不满足要求，并可以形成下一轮明确工作。

#### HUMAN_DECISION

Owner 无法在现有事实、Authority 和规则内决定下一步。

### 退出条件

Goal 工程上达到可交付状态，或者进入 REWORK / HUMAN_DECISION / BLOCKED。

---

## 8. REWORK

REWORK 是正常工程过程，不是异常终止。

### 责任主体

Owner 定义返工；Executor 执行返工。

### REWORK 必须回答

- 哪个 Acceptance 条件不满足；
- 哪项 Evidence 证明当前结果不够；
- 需要改什么；
- 需要补什么 Validation；
- 是否沿用原 Task；
- 是否需要重新拆 Task；
- 是否影响 Goal Scope。

### 回到哪里

- 如果只是 Task 实现问题，回到 Executing；
- 如果原方案错误，回到 Planned；
- 如果 Human 对产品目标理解发生变化，可能回到 Understood。

REWORK 不默认打断 Human。

---

## 9. HUMAN_DECISION

Human Decision 是 Goal 生命周期中的一个受控暂停点，而不是常规步骤。

### 触发条件

- 产品行为存在真实价值取舍；
- Scope 要实质扩大或缩小；
- 架构方向存在重大长期差异；
- 高风险或不可逆操作需要明确授权；
- 两个 Human Acceptance 条件冲突；
- 当前项目既有规则无法解决优先级冲突。

### Decision 完成后

Owner 把决策结果写回 Goal / Project Facts，并判断回到：

- Understood；
- Planned；
- Executing；
- Owner Review。

Human 不负责把 Decision 结果重新翻译成 Executor 指令。

---

## 10. BLOCKED

BLOCKED 表示当前 Goal 或关键 Task 因外部条件暂时无法推进。

典型原因：

- 必需设备不可用；
- 外部 Provider 不可用；
- 必需权限缺失；
- 上游项目依赖未完成；
- 无法获得必要复现条件；
- Human Decision 尚未解决。

BLOCKED 必须记录：

- 阻塞原因；
- 阻塞对象；
- 解除条件；
- 是否有不受影响的工作可以继续。

不能用 BLOCKED 掩盖“Owner 不知道下一步怎么做”。后者应先重新分析或形成 Decision。

---

## 11. Engineering Accepted

### 责任主体

Owner。

### 含义

Owner 已确认完整 Goal 达到可以提交 Human 真实验收的工程状态。

至少要求：

- Scope 内工作完成；
- Goal 级完整场景可以运行；
- Required Validation 已执行；
- Evidence 足够；
- 已知风险已明确；
- 项目规则和关键架构边界没有被破坏；
- 需要交付给 Human 的真实结果已经准备好。

### 重要边界

Engineering Accepted 不等于 Completed。

这是“工程上可以交付给 Human 看”的状态。

---

## 12. Human Acceptance

### 责任主体

Human。

### Human 应看到什么

Human 面对的是一个 Goal Delivery，而不是底层任务日志。

Delivery 至少应包含：

| 内容 | 说明 |
| --- | --- |
| Original Intent | Human 最开始想解决什么 |
| Owner Understanding | 最终如何理解 Goal |
| Delivered Outcome | 实际交付了什么 |
| Actual Experience | Demo、界面、设备结果、运行行为等真实效果 |
| Key Changes | Human 有必要知道的主要变化 |
| Validation Summary | 做过哪些关键验证 |
| Known Limits | 还有哪些明确限制 |
| Remaining Risks | 仍存在什么风险 |
| Owner Conclusion | 为什么 Owner 认为已经达到工程交付条件 |

Human 可以继续下钻到 Task、Change、Evidence，但不应该被迫先读这些内容才能验收。

### Human 的主要动作

- **Accept**：产品结果满足当前 Goal；
- **Reject with Feedback**：结果不满足真实需求；
- **Request Scope Change**：发现需求本身需要调整；
- **Defer**：暂不决定，但保留当前交付事实。

---

## 13. Human Reject 之后怎样处理

Human Reject 不直接生成一个给 Executor 的“修改任务”。

Owner 首先重新理解反馈，判断属于哪一种：

- 当前方案实现错误 -> REWORK；
- 当前 Engineering Goal 理解错误 -> 回到 Understood；
- Human 新增了需求 -> 调整 Scope 或建立新 Goal；
- Human Acceptance 本身改变 -> 重新定义 Acceptance；
- 当前 Slice 不应继续投入 -> Deferred / Cancelled。

只有 Owner 重新形成清楚的工程定义后，才进入新的 Task Breakdown。

---

## 14. Completed

Goal 只有同时满足以下条件才能进入 Completed：

- Owner Engineering Acceptance 已通过；
- Human Product Acceptance 已通过；
- 最终 Delivery 已记录；
- 关键 Evidence 与 Decision 可追溯；
- Known Limits / Remaining Risks 已记录；
- 需要形成的后续 WorkItem 已独立记录；
- Experience Candidate 已生成或明确判断无需生成。

Completed 不等于“以后永远不再变化”。如果 Human 后续提出新需求，应形成新 Goal 或明确重新打开当前 Goal，而不是篡改已完成交付的历史事实。

---

## 15. Deferred 与 Cancelled

### Deferred

Goal 仍然有价值，但当前 Slice、资源、依赖或时机不允许继续。

必须记录：

- 为什么延期；
- 重新进入的触发条件；
- 当前已有方案和 Evidence 是否仍有效。

### Cancelled

Goal 不再继续，例如：

- 产品方向变化；
- 需求被替代；
- 真实使用证明价值不足；
- 成本/风险不再合理。

取消不是删除。原始 Intent、Decision 和已经发生的执行事实仍应保留。

---

## 16. Goal 与 Task / Execution 生命周期的关系

Goal 生命周期只表达完整交付进度。

不能用一个 Goal 状态替代所有底层对象。

例如：

- Goal 处于 Executing；
- Task A 已通过；
- Task B 正在第二次 Execution；
- Task C Blocked；
- Task D 尚未准入；
- 一个 Human Decision 已完成；
- 当前 Goal 仍然属于 Executing。

这类情况很正常。

同样：

- 某个 Task Completed；
- 某次 Execution Success；
- 某个 PR Merged；

都不能推出 Goal Completed。

---

## 17. Goal Reopen 规则

已经 Completed 的 Goal 只有在需要修改其原始交付事实时才考虑 Reopen。

优先建立新 Goal 的情况：

- 新增功能；
- 新版本兼容；
- 后续优化；
- 新环境适配；
- 新发现但不属于原 Acceptance 的问题。

可以 Reopen 的情况：

- 原交付事实被证明错误；
- 原 Acceptance 实际未满足但被误判；
- 交付后立即发现原 Goal 范围内的阻断性缺陷。

Reopen 必须保留之前的 Acceptance 和重新打开原因，不能覆盖历史。

---

## 18. 对 Workspace 的要求

Goal Workspace 必须让用户一眼看到：

- 当前处于哪个交付阶段；
- 当前 Owner；
- Human 原始 Intent；
- 当前 Engineering Goal；
- 当前 Solution；
- Task Breakdown；
- 当前阻塞；
- 最近一次 Review；
- 是否存在 Human Decision；
- 是否已经 Engineering Accepted；
- 是否等待 Human Acceptance；
- 最终 Delivery 与 Acceptance 历史。

状态展示应围绕用户理解设计，不要求 Human 理解底层控制平面的所有内部状态。

---

## 19. 对后续 Architecture Design 的输入

技术架构必须能够表达：

- Goal、Task、Execution、Review、Decision、Acceptance 的独立生命周期；
- 生命周期之间的可追溯关系；
- REWORK 可以回到不同业务阶段；
- Human Reject 之后先回 Owner 重新理解，而不是直接发给 Executor；
- Completed 的历史事实不可静默覆盖；
- Goal Owner 可以交接但责任上下文连续；
- Human Acceptance 和 Engineering Acceptance 必须独立记录；
- Delivery 是 Human 验收入口，而不是简单 Task 汇总。
