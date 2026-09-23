# HyAgent Goal 交付生命周期

> 状态：SUPPORTING DESIGN  
> 上位主设计：[`HyAgent 产品设计文档 V1`](hyagent-product-design-v1.md)  
> 目的：定义一个真实 Goal 从 Human 提出需求到最终验收完成的业务阶段、责任主体、退出条件和回退规则。本文不指定未来技术状态机实现方式。

## 1. 设计原则

HyAgent 的最终交付对象是 Goal，不是 Task、Execution、PR、Build 或某次 Agent 运行。

Goal 生命周期必须同时容纳需求理解、Design Baseline、工程方案、执行、负责人 Review、Delivery 和 Human 最终验收。

顶层阶段用于帮助用户理解“当前 Goal 走到哪里”，不能把所有内部状态强塞进一个字段。Task、Execution、Change、Review、Decision、Acceptance 等保持各自独立生命周期。

## 2. 正常主链路

一个 Goal 的正常业务链路为：

`需求进入 → 需求已理解 → 设计基线成立 → 工程方案就绪 → 执行中 → 负责人审查 → 工程验收通过 → Delivery 就绪 → Human 最终验收 → 完成`

过程中允许进入：

- `REWORK`：负责人已经知道问题和修正方向；
- `HUMAN_DECISION`：现有事实、规则和 Authority 无法合法推导下一步；
- `BLOCKED`：受环境、权限、外部依赖或必需事实阻塞；
- `DEFERRED`：当前 Goal 合法延期；
- `CANCELLED`：Goal 被明确取消。

这些业务状态不等于未来必须使用相同英文枚举。

## 3. 需求进入

责任：Human + 负责人。

需要保留：

- Human 原始表达；
- 背景；
- 明确约束；
- 已给出的验收期望；
- 来源与时间。

这一步只表示“需求已进入”，不能直接把 Human 原话当成 Task Contract。

退出条件：负责人已经收集到足够证据，可以开始系统理解，而不是立即进入实现。

## 4. 需求已理解

责任：负责人。

负责人至少需要明确：

| 项目 | 要求 |
| --- | --- |
| 真实问题 | Human 为什么提出这个需求 |
| 目标用户 | 谁真正使用、谁受影响 |
| 当前状态 | 用户现在怎样工作、痛点在哪里 |
| 目标状态 | 做成以后用户怎样工作 |
| 核心场景 | 至少一个端到端场景 |
| 当前范围 | 这次必须完成什么 |
| 非目标 | 当前明确不做什么 |
| 关键约束 | 兼容、安全、业务、环境等边界 |
| 工程验收 | 负责人怎样判断工程结果可交付 |
| Human 验收 | Human 最后怎样判断产品做成 |
| 风险与未知 | 哪些假设可能改变当前设计 |

Human 可以随时看到当前理解，但不要求所有 Goal 都增加机械“确认理解”步骤。

如果存在会显著改变产品价值、范围、关键行为、长期架构或最终验收的歧义，形成 Human Decision；其他低风险未知项可以作为明确假设继续推进。

## 5. 设计基线成立

责任：负责人。

Design Baseline 是当前可用于工程方案的有效设计事实，不是聊天摘要。

至少包含：

- 当前整体理解；
- 核心场景；
- 业务规则与边界；
- 关键对象；
- 范围 / 非目标；
- 工程验收 / Human 验收；
- Decision；
- 风险和未知；
- 对工程方案的约束。

新 Human 输入进入后，如果影响这些内容，负责人执行影响协调，形成新的当前 Design Baseline，并让失效结论明确 superseded。

退出条件：剩余未知项不会让当前工程方向失去意义，或者已经有明确验证路径。

## 6. 工程方案就绪

责任：负责人。

核心结果：

- 工程方案；
- 影响范围；
- 复用与新增边界；
- 兼容与风险；
- Validation 策略；
- Task Breakdown；
- Task 依赖；
- 与当前 Slice 的关系；
- 需要的 Executor Capability；
- 必需的 Human Decision。

只有满足 Task Admission 要求的 Task 才进入可执行状态。

退出条件：至少一个当前必须执行的 Task 已经具备执行条件，或者负责人具备能力直接完成下一步。

## 7. 执行中

责任：负责人对 Goal 负责；Executor 对当前 Task 负责。

允许：

- 多个 Task 按依赖执行；
- 一个 Task 存在多次 Execution；
- Executor 在 Task 范围内处理普通可恢复失败；
- 负责人依据新 Evidence 调整后续 Task；
- 新发现问题被分类为当前必须处理、后续 Goal / WorkItem 或明确不处理。

不允许：

- Executor 因为空闲自行决定 future backlog；
- Executor 修改 Goal、扩大范围或修改 Human Acceptance；
- Machine PASS 自动宣布 Goal 完成。

退出条件：当前必须完成的 Task 已经达到可以做 Goal 级工程 Review 的程度。

## 8. 负责人审查

责任：负责人。

Review 对象不是 Executor 的自然语言自报，而是：

- 当前 Design Baseline；
- 工程方案；
- Task Result；
- Change；
- Validation；
- Evidence；
- Project Rules；
- 风险；
- 完整用户场景。

可能结果：

### PASS

工程上达到可交付条件，进入工程验收通过。

### REWORK

负责人已经知道具体哪里不满足要求，并能够形成明确返工范围与再验证条件。

### HUMAN_DECISION

下一步涉及真正的产品、范围、架构、高风险或验收取舍，负责人无权在现有规则内决定。

### BLOCKED

缺少必需事实、权限、环境或外部能力，当前不能继续合法执行。

## 9. REWORK

REWORK 是正常工程循环，不是异常终止。

负责人需要明确：

- 哪个验收条件没有满足；
- 哪项 Evidence 支持这一判断；
- 需要改什么；
- 需要补什么 Validation；
- 沿用原 Task 还是创建新的 bounded Task；
- 是否影响 Goal Scope 或 Design Baseline。

如果只是实现缺陷，直接回到执行；如果发现设计本身有问题，回到需求与设计工作区重新形成 Design Baseline；如果涉及高影响取舍，再进入 Human Decision。

## 10. 工程验收通过

责任：负责人。

负责人确认：

- 当前实现符合 Design Baseline；
- Required Work 已完成；
- Evidence 可信；
- Validation 足够；
- 没有不可接受回归；
- 完整用户场景达到可交付状态；
- 已知限制已经明确。

工程验收通过仍不等于 Goal 完成，它只是说明“负责人认为现在值得提交 Human 验收”。

## 11. Delivery 就绪

责任：负责人。

Delivery 是 Goal 提交 Human 最终验收时的完整交付视图，不等于压缩包或构建 Artifact。

至少包含：

- 原始目标；
- 实际做成了什么；
- 已成立的用户场景；
- 可直接体验入口、环境、设备、Demo 或验证步骤；
- 与原始需求的对应关系；
- 主要设计决定；
- 关键验证事实；
- 已知限制；
- 剩余风险；
- Human 最值得检查的验收点。

只有 Delivery 就绪，Human 才不需要自己从底层 Task / PR / Build 中重新拼接产品结果。

## 12. Human 最终验收

责任：Human。

Human 判断：

- 这是不是自己真正要的结果；
- 真实使用方式是否符合预期；
- 产品价值是否成立；
- 当前限制是否可以接受；
- 是否愿意接受进入下一阶段。

可能结果：

### ACCEPT

Goal 进入 Completed。

### REJECT

负责人先分类：需求理解错误、设计问题、实现缺陷、Scope 变化、Acceptance 变化或新需求，然后决定回到设计、REWORK 或创建新 Goal。

### NEW REQUIREMENT

当前 Goal 可以正常完成，新需求作为新的 Requirement Evidence / Goal 候选，不把已经完成的 Delivery 永久保持未完成。

## 13. Human Decision

Human Decision 不是普通 continue button。

只在以下问题出现时中断 Human：

- 产品定位变化；
- 用户价值或范围需要取舍；
- 两个合理方案存在长期架构差异；
- 高风险或不可逆操作；
- 安全 / 合规边界；
- 最终验收标准冲突；
- Human 明确保留决策权的事项。

结构化 Decision 至少包含：问题、为什么现在必须决定、选项、各选项影响、负责人建议、不决策的后果。

## 14. Goal 与其他生命周期的关系

Goal 生命周期只表达“完整交付走到哪里”。以下对象不能折叠进 Goal 状态：

- Task：可执行工作单元；
- Execution：某次实际执行；
- Change：发生的工程变更；
- Validation：验证过程；
- Evidence：证据；
- Review：负责人判断；
- Delivery：Human 验收前的完整交付视图；
- Acceptance：工程 / Human 验收事实；
- Decision：高影响决策事实。

稳定边界：

`Goal != Task != Execution`

`Validation != Evidence`

`Review != Acceptance`

`Delivery != Artifact`

`Engineering Acceptance != Human Product Acceptance`

`Merge != Completed`

## 15. Slice 0 验证要求

Slice 0 至少要在真实项目中完整走过：

1. Human 创建真实 Goal；
2. 负责人形成 Design Baseline；
3. 形成工程方案和至少一个 Task；
4. Executor 真实执行；
5. 产生 Validation / Evidence；
6. 发生一次真实 Owner Review；
7. 至少一次普通 REWORK 不打断 Human；
8. 负责人形成 Delivery；
9. Human 最终验收。

只有这条链能够重复完成，Goal 生命周期才算产品上成立。
