# Human / Owner / Executor 产品主运行模型

> 状态：Business Design Draft  
> 关联：#17、#19、#20、#21  
> 本文定义 HyAgent 的业务责任模型、任务组织方式、Review 与验收语义，不涉及 Agent Runtime、调度器、数据库或消息系统的实现。

## 1. 设计结论

HyAgent 的主运行模型不是“Human 给 Agent 一个 Prompt，Agent 返回代码”，而是一个有明确责任主体的工程交付过程：

> Human 表达需求、功能、约束和验收期望；负责人将业务意图转化为工程目标和方案，分解并组织 Task；执行者完成具体 Task 的实现与验证；负责人基于真实结果做工程 Review，并在需要时组织 REWORK；工程条件满足后，Human 对最终产品效果做验收。

主链路固定为：

`Human -> Owner -> Executor -> Owner Review -> Human Acceptance`

经验沉淀发生在这条主链路完成之后，为下一次工程工作提供输入。

这套模型有两个基本要求。第一，Human 不充当负责人和执行者之间的消息中转。第二，负责人必须对完整 Goal 的工程结果负责，不能把“执行者说完成了”当作自己的 Review。

---

## 2. 三个责任层级

### 2.1 Human：业务意图与最终价值

Human 决定为什么做、希望得到什么效果以及最后是否接受结果。

Human 可以使用自然业务语言提出需求。例如：

> “Designer 中拖入模型组件后，希望实例、数据绑定和默认动作可以自动形成，首次使用不要再手工配置一堆关系。”

Human 不需要先知道应该修改哪个模块，也不需要先拆成“Schema Task、Backend Task、QML Task、Test Task”。这些属于负责人的工程转化工作。

Human 的介入点应尽量稳定：开始时表达目标；中途只处理真正需要人工判断的 Decision；最后验收完整产品效果。

### 2.2 Owner：工程交付责任

负责人承接 Human 的业务意图，并把它变成可交付工程结果。

负责人最重要的责任不是“生成计划”，而是对结果负责。计划、任务拆分和调度只是手段。一个负责人即使把十个 Task 全部发出去了，如果最后功能不能用，仍然没有完成责任。

负责人需要长期掌握以下事实：

| 事实 | 负责人必须知道什么 |
| --- | --- |
| Goal | Human 真正想解决的问题是什么 |
| Scope | 当前工作做到哪里、明确不做到哪里 |
| Constraints | 哪些架构、兼容、安全、环境约束不能破坏 |
| Acceptance | 工程上和产品上分别怎样算做成 |
| Project Facts | 当前项目架构、模块、规则、历史决策和验证方式 |
| Task Pool | 当前有哪些工作、依赖什么、哪些可以执行 |
| Execution | 每个执行者实际做了什么、失败在哪里 |
| Evidence | 哪些事实支持“已经做成”的判断 |
| Risks | 还有哪些已知风险和未完成项 |
| Human Decisions | 哪些事项必须由 Human 选择 |

负责人可以由 Agent 承担，也可以由 Human 技术负责人承担，甚至可以在不同阶段由不同运行实例接管；但责任和事实必须连续。

### 2.3 Executor：有界任务执行

执行者的工作边界比负责人窄。执行者只对当前 Task 的落实和验证负责。

执行者应该得到一份足以直接开始工作的任务定义，而不是一句模糊“继续做”。至少需要明确：

- Goal：这项 Task 要达到什么结果；
- Scope：允许修改或操作的范围；
- Constraints：必须遵守的规则；
- Required Work：需要完成的实际工作；
- Validation：完成后必须执行什么验证；
- Evidence：需要返回哪些证据；
- Stop Conditions：什么情况下不能继续自行处理。

执行者在这些边界内应尽量连续工作。普通编译失败、测试补充、局部实现修正不应该频繁返回 Human。

---

## 3. 从 Human 需求到 Engineering Goal

### 3.1 Intent Capture

Human 的第一句话通常不是完整规格。负责人首先记录原始意图，不急于马上拆 Task。

负责人要识别：

- 用户真正想改善的行为；
- 当前痛点发生在哪里；
- 对谁有价值；
- 哪些结果明显不可接受；
- 是否有时间、兼容、安全或业务范围约束。

如果缺少信息不会影响方案方向，负责人可以先形成假设并在结果中明确。只有缺失信息会导致产品范围或架构方向明显不同，才需要立刻向 Human 提问。

### 3.2 Engineering Goal

负责人把 Intent 转成 Engineering Goal。Goal 是完整 Feature / WorkItem 的工程化表达，而不是 Task。

Goal 应包含：

| 字段 | 含义 |
| --- | --- |
| User Problem | 为什么要做 |
| Expected Outcome | Human 最终应该看到什么变化 |
| In Scope | 本次必须完成的范围 |
| Out of Scope | 明确不纳入本次工作的内容 |
| Constraints | 不得破坏的项目事实和边界 |
| Engineering Acceptance | 负责人 Review 时的工程条件 |
| Human Acceptance | Human 最终体验和结果判断 |
| Known Risks | 当前已知的不确定性 |

负责人只有在 Goal 足够清楚后才进入方案和任务拆分。

---

## 4. 方案形成

工程方案不是把所有细节一次性写死，而是固定需要统一控制的部分，并给执行者保留合理的局部实现空间。

负责人需要说明：

- 准备从哪个业务和系统边界切入；
- 哪些模块或对象会受到影响；
- 哪些既有设计必须保持；
- 哪些能力可以复用；
- 如何验证整体效果；
- 哪些风险需要在实现过程中重点观察。

如果存在多种实现方式，优先依据当前项目架构、既有 ADR、当前 Slice 目标和可维护性做选择。只有当选择会改变产品方向、长期架构、范围或风险承担时，才请求 Human Decision。

---

## 5. Task Breakdown

### 5.1 分解原则

任务分解的目的，是让执行者可以在明确边界内直接完成工作，同时让负责人能独立 Review 每个阶段结果。

Task 不应按“每个文件一个任务”机械拆分，也不应把整个 Feature 作为一个无边界巨型任务。合适的 Task 通常对应一个可以独立验证的工程结果。

例如一个功能可能被拆成：

| Task | 交付结果 | 独立验证方式 |
| --- | --- | --- |
| A | 数据模型支持新的业务关系 | Schema / model validation |
| B | Designer 可以创建和保存该关系 | UI / integration scenario |
| C | Runtime 可以正确解释并运行 | runtime verification |
| D | 既有项目兼容 | compatibility regression |

负责人负责判断这四个 Task 是否真的需要分开，以及哪些可以并行。

### 5.2 Task Admission

Task 只有在以下事实成立时才进入可执行任务池：

- Goal、Scope、Constraints 已明确；
- 上游依赖已经满足或允许并行；
- 当前 Slice 需要这项工作；
- 有可执行的 Validation；
- 执行环境与权限具备；
- 没有未解决的 Human Decision；
- 没有会造成破坏性冲突的并行工作。

“已经创建 Issue”不等于“已经可执行”。

---

## 6. Task Pool 与 Executor

### 6.1 Task Pool 的定义

Task Pool 是 Owner 已经完成理解、分解和准入的任务集合。它不是所有 backlog，也不是 Executor 自己扫描出来的候选工作列表。

负责人对任务池承担三项持续责任：

- 维护优先级和依赖；
- 判断任务何时进入可执行状态；
- 在 Goal 变化后及时撤销或重写不再适用的任务。

### 6.2 Executor 消费任务池

理想状态下，Executor 可以连续消费负责人已经准入的 READY Task。这里的“连续消费”只代表机械执行效率，不代表 Executor 获得产品规划权。

Executor 可以做：

- 领取已准入 Task；
- 在 Task 范围内连续执行；
- 运行 Validation；
- 产生 Result 和 Evidence；
- 普通失败时按既定规则重试；
- 完成后释放当前执行占用并等待下一个已准入 Task。

Executor 不可以做：

- 从整个 backlog 中自行选择“最有价值”的工作；
- 自己创造新的产品优先级；
- 因为某个技术点有兴趣就扩展 Scope；
- 修改 Goal 或 Acceptance；
- 跳过负责人 Review 直接把多个 Task 标记为 Goal 完成。

### 6.3 多 Executor

复杂 Goal 可以由多个 Executor 并行工作。例如一个嵌入式功能可能同时包含桌面配置工具、板端服务、协议适配和设备验证。

多 Executor 协作必须满足：

- 每个 Task 的写入范围和依赖明确；
- 同一物理工作区不会出现多个无协调写入者；
- 共享对象的修改顺序由负责人控制；
- 结果最终回到同一 Goal 下，由负责人做组合 Review。

多 Executor 提高的是执行吞吐，不改变责任归属。

---

## 7. Execution Result

Executor 完成 Task 后返回的不是一句“已完成”，而是一组可以被负责人 Review 的事实。

Result 至少包括：

| 内容 | 说明 |
| --- | --- |
| Baseline | 从什么项目状态开始执行 |
| Actions | 实际做了哪些操作 |
| Changes | 实际产生了哪些工程变更 |
| Validation | 跑了哪些构建、测试、设备或场景验证 |
| Evidence | 哪些日志、状态、产物或实际结果支持结论 |
| Failures | 遇到过哪些失败，是否已经处理 |
| Deviation | 是否偏离原方案，为什么 |
| Remaining Risk | 当前仍然存在什么已知风险 |

这些信息应该成为项目事实的一部分，便于负责人和后续任务使用。

---

## 8. Owner Review

### 8.1 Review 不是读汇报

负责人不能只阅读 Executor 的自然语言总结。Review 的对象是 Goal、Change、Validation、Evidence 和项目规则。

Review 结果只需要三类业务结论：

- **PASS**：当前结果满足工程条件，可以进入下一阶段；
- **REWORK**：工程结果不满足要求，但负责人已有足够事实给出下一轮明确工作；
- **HUMAN_DECISION**：负责人无法在现有授权和事实内自行决定，需要 Human 选择。

### 8.2 REWORK

REWORK 是正常工程闭环。负责人需要把问题转成清晰的返工要求，例如：

- 哪个 Acceptance 未满足；
- 哪个 Evidence 不足；
- 哪个变更违反了项目边界；
- 哪个回归仍然存在；
- 下一轮必须补什么验证。

只要这些问题可以由现有目标和规则推导，就不应该打断 Human。

### 8.3 多 Task 组合 Review

单个 Task 全部 PASS 仍然不等于 Goal PASS。负责人必须检查组合后的实际产品效果。

典型组合问题包括：

- 各 Task 分别正确，但接口不一致；
- 单元测试都通过，但真实用户流程无法完成；
- 多个平台分别能运行，但兼容策略已经分叉；
- 后端行为正确，但界面交互不符合 Human 的原始意图。

因此 Goal 级 Review 必须存在。

---

## 9. Human Decision

Human Decision 的设计目标是“少而必要”。

负责人应优先使用以下信息自行做工程判断：当前产品 Slice、项目规则、ADR、历史 Decision、风险等级、已授权范围和 Human 已表达的偏好。

只有这些事实不足以做出可靠决定时，才请求 Human。

一个合格的 Human Decision 请求必须明确：

| 项目 | 要求 |
| --- | --- |
| 决策问题 | 只描述真正需要 Human 选择的核心问题 |
| 背景 | 为什么现在必须决定 |
| 选项 | 现实可执行的有限选项 |
| 影响 | 每个选项对范围、风险、成本或产品行为的影响 |
| 建议 | 负责人给出建议选项和理由 |
| 默认后果 | 如果暂不决策，工作是否可以继续 |

Human 不应该面对“继续吗？”、“要不要修这个测试？”之类伪决策。

---

## 10. 两层验收

HyAgent 明确区分工程验收和产品验收。

### 10.1 Owner Engineering Acceptance

负责人确认：

- 实现符合工程方案；
- Scope 没有异常漂移；
- Validation 完成；
- Evidence 足以支持结果；
- 项目规则和架构没有被破坏；
- 已知风险已经达到可交付水平；
- 组合后的 Goal 已经具备让 Human 实际体验的条件。

### 10.2 Human Product Acceptance

Human 判断：

- 这个功能是不是我真正想要的；
- 真实使用是不是顺畅；
- 行为和业务边界是否正确；
- 关键效果是否达到预期；
- 已知限制是否可以接受；
- 是否愿意把当前结果投入下一阶段真实使用。

如果 Owner Engineering Acceptance 已通过，但 Human 不接受，Goal 仍然未完成。负责人需要重新理解反馈并调整方案，而不是把 Human 原话直接转发给 Executor。

---

## 11. Goal 生命周期

从产品视角，一个 Goal 可以按以下阶段理解：

| 阶段 | 主要责任主体 | 退出条件 |
| --- | --- | --- |
| Intent Captured | Human / Owner | 原始需求和验收期望已记录 |
| Understood | Owner | Engineering Goal、Scope、Constraints 清楚 |
| Planned | Owner | 方案与 Task Breakdown 可执行 |
| Executing | Executor / Owner | 当前 Task 执行中 |
| Owner Review | Owner | Result、Validation、Evidence 已提交 |
| Rework | Owner / Executor | 返工要求明确并重新执行 |
| Human Decision | Human / Owner | 关键决策已完成 |
| Human Acceptance | Human | 完整结果可实际体验 |
| Completed | Human / Owner | Human 验收通过，交付事实已记录 |

这些是业务阶段，不要求后续技术实现使用完全相同的单一状态机。Task、Execution、Review 和 Acceptance 可以拥有各自独立生命周期。

---

## 12. 产品必须避免的反模式

### Human 充当路由器

表现：负责人产出一段话，让 Human 转给 Executor；Executor 返回结果，又让 Human 转回负责人。

结果：HyAgent 没有形成完整产品，Human 仍在做中间协调。

### 负责人只会拆 Task，不负责结果

表现：所有 Task 都完成后，负责人直接宣布 Goal 完成，没有检查组合后的产品效果。

结果：任务管理完成了，产品可能仍然不可用。

### Executor 自主扩大目标

表现：Executor 发现一个相关问题后自行扩大 Scope，修改更多模块，甚至重构架构。

结果：局部技术判断取代了产品和项目责任。

### Human Decision 泛化

表现：任何普通异常都升级给 Human。

结果：自动化名义上存在，Human 实际仍是“继续”按钮。

### 只看聊天结论

表现：设计、Review、Decision 和 Evidence 只存在于对话中，没有进入项目事实。

结果：下一轮工作无法可靠复用，团队也无法审计。

---

## 13. 首个可用 Slice 对该模型的验证

Slice 0 必须真实验证以下过程：

1. Human 用自然语言描述一个真实项目需求；
2. Owner 给出需求理解、Scope、方案和验收条件；
3. Owner 分解至少一个边界清楚的 Task；
4. Executor 在真实仓库完成变更和验证；
5. Result 带有真实 Evidence；
6. Owner 能在不依赖 Human 中转的情况下 Review；
7. 如结果不满足要求，可以直接形成 REWORK 并再次执行；
8. 只有出现真正产品/架构/风险决策时才打断 Human；
9. Owner 最终提交完整产品结果；
10. Human 对真实效果做最终验收。

如果这条链路无法稳定重复，继续增加自动调度、多 Agent、复杂知识系统都没有产品意义。
