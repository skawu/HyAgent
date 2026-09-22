# HyAgent 业务功能设计 V1

> 状态：REWORK  
> 当前阶段：业务功能设计  
> 说明：本文是 HyAgent 当前唯一业务设计主基线。专项文档用于展开细节，但不得形成第二套产品定义。Business Design Gate 通过前，技术架构、技术选型和大规模迁移继续 HOLD。

![HyAgent 产品总览](../assets/marketing/hyagent-product-overview-v1.svg)

## 1. 产品定义

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

HyAgent 解决的不是“让模型多写一些代码”，而是把 Human 用业务语言表达的需求，稳定地转化为可以实际使用、可以验证、可以审查、可以最终验收的软件工程结果。

它关注的是需求到交付之间整段工程过程：

`Human 提出需求 → 负责人系统理解 → 形成设计与工程方案 → 分解任务 → 执行者落地 → 负责人审查和返工 → Human 最终验收 → 经验沉淀`

其中最关键的差异不是“有多少 Agent”，而是 **完整 Goal 始终有一个明确负责人，Human 不需要充当负责人和执行者之间的消息中转，也不需要为普通工程步骤反复点击继续。**

---

## 2. HyAgent 要改变的工作方式

### 2.1 当前常见工作方式

在通用 Coding Agent 或多人协作中，Human 往往要自己承担大量中间工作：

- 反复解释项目背景；
- 把业务需求翻译成技术 Task；
- 告诉 Agent 下一步做什么；
- 在多个 Agent / 工程师之间搬运消息；
- 判断执行者自报“完成”是否可信；
- 手工决定测试失败后是否继续；
- 自己整合多个 Task 的结果；
- 最后才发现“代码完成了，但产品不是自己要的”。

这些工作不是编码本身，却消耗了大量产品、架构、项目管理和 Review 成本。

### 2.2 目标工作方式

HyAgent 希望形成这样的体验：

> Human 说明要解决的问题、希望得到的功能和最终效果。负责人先理解业务、用户和项目事实，形成完整设计和工程方案，再组织任务和执行。普通实现、构建、测试、返工和证据收集由负责人和执行者之间持续推进。只有真正需要业务取舍、范围调整、架构方向、高风险或不可逆操作时才请求 Human。最后 Human 直接面对完整产品结果并验收。

Human 得到的不是“Agent 输出”，而是一项完整交付。

---

## 3. 三类责任主体

### 3.1 Human

Human 对“为什么做、最终结果有没有价值”负责。

主要责任：

- 描述需求、问题、背景和期望；
- 明确不能接受的结果和重要约束；
- 处理真正需要人工判断的产品 / 范围 / 架构 / 风险 Decision；
- 对最终真实产品效果做验收。

Human 不负责：

- 手工拆技术 Task；
- 在负责人和执行者之间转发消息；
- 对普通构建失败、补测试、局部返工逐项确认；
- 替负责人做工程 Review。

### 3.2 负责人（Owner）

负责人对一个完整工程目标（Goal）的端到端工程交付负责，是 HyAgent 的核心责任主体。

负责人必须承担四类责任。

#### 业务理解责任

- 理解 Human 的真实目标，而不是复述原话；
- 结合项目事实判断当前问题发生在哪里；
- 主动发现 Human 没有逐条说明但成熟设计必须考虑的边界；
- 区分 Human 已确认事实、负责人推断、待验证假设和真正未知；
- 维护当前完整业务理解，而不是按聊天轮次追加零散结论。

#### 设计责任

- 描绘目标用户场景；
- 形成业务规则、对象、Scope / Non-goals 和验收条件；
- 对当前 Design Baseline 的完整性、一致性和可追溯性负责；
- Human 新输入到来后执行影响协调，删除或重写已经失效的旧设计；
- 形成工程方案和关键取舍。

#### 交付责任

- 分解 Task；
- 管理优先级、依赖和任务准入；
- 选择合适执行者；
- 处理执行阻塞和 Scope Drift；
- 组织普通 REWORK；
- 汇总多个 Task 的结果形成完整 Goal。

#### 审查责任

- 基于真实 Change、Validation 和 Evidence 做工程 Review；
- 不接受“执行者说完成了”作为完成证明；
- 对完整用户场景做 Goal 级审查；
- 工程条件满足后形成可以提交 Human 的完整 Delivery。

负责人可以自己执行简单任务，也可以委派多个执行者，但 Goal 责任不能一起委派掉。

### 3.3 执行者（Executor）

执行者负责已经明确、已经授权的具体 Task。

执行者可以是 Coding Agent、本地 Agent、CI、构建 Worker、设备 Worker、测试 Worker，也可以是 Human 工程师。

执行者负责：

- 在明确 Scope 内完成实现、调试、构建、测试、验证或设备操作；
- 按要求产生可追溯 Evidence；
- Task 内普通失败自行修复和重试；
- 发现 Scope、项目事实或架构边界冲突时返回负责人。

执行者不负责：

- 自行改变产品 Goal；
- 自行扩大 Scope；
- 修改 Acceptance；
- 从全部 backlog 中自行决定产品优先级；
- 跳过负责人直接宣布完整 Goal 完成。

---

## 4. 需求理解：Conversation 是证据，不是需求模型

Human 不会一次性把产品设计需要的所有信息说完。需求可能以一句功能描述、一个现场现象、一张截图、对某版原型的不满意或对术语的纠正出现。

因此 HyAgent 不能采用：

`Human 说一点 → 负责人理解一点 → 文档补一点`

而应采用：

`需求证据 → 整体业务理解 → 用户场景综合 → Design Baseline → 工程目标与方案`

### 4.1 需求证据

包括：

- Human 明确要求；
- Human 明确纠正；
- Human 使用反馈；
- Human 给出的真实示例；
- 当前项目事实；
- 已接受设计和 ADR；
- 真实运行结果；
- 负责人推断和待验证假设。

这些来源不能混为一谈。Human 明确纠正不能被旧文档或负责人推断覆盖；负责人自己的假设也不能写成 Human 已确认事实。

### 4.2 整体业务理解

负责人持续维护当前完整解释，至少回答：

- 产品最终想改变什么；
- 谁真正使用；
- 用户现在怎样工作；
- 痛点发生在哪里；
- 做完以后工作方式怎样变化；
- 用户从哪里进入；
- 主要场景怎样完成；
- 有哪些稳定业务对象；
- 有哪些业务规则；
- 异常和失败怎样处理；
- 当前 Scope 和 Non-goals；
- 兼容和生命周期如何影响设计；
- Owner 和 Human 分别怎样验收；
- 当前有哪些假设、未知和风险。

Human 不需要自己填写一张大表。负责人先从已有事实和专业能力中主动推导，只把真正影响产品方向的问题升级给 Human。

### 4.3 静默维度发现

负责人必须主动检查 Human 没有逐条描述但会影响产品完整性的维度。

不同场景检查重点不同：

- 新功能：首次使用、继续使用、编辑、删除/撤销、空状态、失败、权限、兼容、自定义扩展、保存恢复；
- Bug / 诊断：复现、正常对照、影响范围、假设、最小验证、长时间运行、环境差异、回归；
- 迁移：旧数据、旧项目、回滚、双版本窗口、不可逆变化、迁移路径；
- 多平台 / 多设备：共同业务行为、允许差异、验证矩阵、设备差异和维护成本；
- 系统级设计：用户、责任、场景、对象、规则、产品边界、Workspace、切片、验收和长期演进。

静默维度不是万能问卷。负责人只纳入真正影响当前产品和场景的内容。

### 4.4 Impact Reconciliation

Human 新输入进入后，负责人要检查它是否改变：

- 产品定位；
- 用户与责任；
- 核心场景；
- 业务对象；
- 业务规则；
- Scope / Non-goals；
- Acceptance；
- Workspace；
- 当前 Slice；
- 已有文档和视觉表达。

如果旧结论失效，应直接删除或重写，不长期堆“补充说明”。

详细设计见：

- [需求理解与设计综合模型](requirement-understanding-and-design-synthesis.md)
- [需求证据与设计基线模型](requirement-evidence-and-design-baseline.md)

---

## 5. 从业务理解到 Design Baseline

对一个复杂 Feature 或系统级需求，负责人最终要形成当前唯一设计基线，而不是聊天摘要。

Design Baseline 至少包含：

1. 产品 / Feature 定义；
2. 当前真实问题；
3. 目标用户与责任；
4. 核心用户场景；
5. 端到端用户旅程；
6. 业务规则；
7. 主要业务对象；
8. Scope / Non-goals；
9. 工程验收；
10. Human 最终产品验收；
11. 风险、假设、未知和真正 Decision；
12. 当前可用 Slice；
13. 对下一阶段技术架构的业务输入。

Design Baseline 是当前完整设计的唯一解释。专项文档可以展开细节，但不能形成第二套主设计。

---

## 6. 核心用户场景

HyAgent 不从“功能列表”开始，而从真实工程场景验证产品模型。

### 6.1 新功能开发

Human 用业务语言提出一个完整功能目标。

负责人先理解用户问题和目标体验，形成设计、Acceptance 和 Task Breakdown。多个执行者可以分别承担不同 Task。负责人最后不是检查“所有 Task 都关闭”，而是验证完整用户路径是否真实可用，再提交 Human 验收。

### 6.2 Bug 修复

Human 可以只描述现象。

负责人先建立复现条件、正常对照和影响范围，再组织诊断和修复。Evidence 足够后才进入修改，修复后覆盖原问题和正常路径回归。

### 6.3 复杂工程诊断

适用于性能退化、视频花屏、设备异常、依赖冲突和长时间运行问题。

负责人维护当前已知事实、主要假设、每个假设的最小验证和已排除路径，避免执行者无限发散。被排除的路径同样属于有价值的工程事实。

### 6.4 跨平台 / 多环境适配

负责人先定义哪些业务行为必须一致、哪些实现允许平台差异、怎样验证新增环境没有破坏既有环境。不同执行者可以在不同平台工作，但最终回到同一 Goal 做组合 Review。

### 6.5 多 Task / 多 Executor 交付

一个复杂 Goal 可以拆成多个 Task 并行推进，但执行者不能自行决定 future backlog。负责人控制依赖、写入冲突、共享对象和组合验收。

### 6.6 Human Decision

Human Decision 应低频但高价值。

只有产品行为取舍、范围变化、重大架构方向、高风险不可逆操作、互相冲突的 Acceptance 或既有规则无法解决的优先级问题才升级给 Human。

构建失败、补测试、普通返工、已有规则可以解决的问题都不属于 Human Decision。

---

## 7. 交付主流程

完整 Goal 从需求到完成可概括为：

`需求进入 → 已理解 → 已规划 → 执行中 → 负责人审查 → 工程可交付 → Human 最终验收 → Completed`

过程中可以进入：

- REWORK；
- HUMAN_DECISION；
- BLOCKED；
- DEFERRED；
- CANCELLED。

这些是业务阶段，不要求未来技术实现使用一个万能状态字段。Goal、Task、Execution、Review、Decision 和 Acceptance 应拥有独立生命周期。

### 7.1 REWORK

REWORK 是正常工程闭环。

负责人必须说明：

- 哪个 Acceptance 未满足；
- 哪项 Evidence 证明当前结果不够；
- 下一轮需要改什么；
- 需要补什么 Validation；
- 是否继续原 Task 还是重新拆分。

普通 REWORK 不打断 Human。

### 7.2 两层验收

HyAgent 明确区分：

**工程验收**：负责人确认完整 Goal 已经达到可以交给 Human 看真实效果的工程状态。

**最终产品验收**：Human 判断这是不是自己真正想要的功能、体验和业务结果。

PR 合并、Task PASS、Execution 成功都不能自动推出 Goal Completed。

---

## 8. 核心业务对象

以下对象需要保持长期稳定边界。

| 对象 | 业务含义 |
| --- | --- |
| Project | 一组持续演进的软件工程目标、代码、环境、规则和历史事实的业务边界，不等于 Repository |
| Project Profile | 项目长期结构化事实，包括产品、架构、模块、环境、规则、构建验证方式和当前 Slice |
| Slice | 当前阶段准备交付给真实用户的可用产品结果，不等于 Sprint |
| Goal | Human 最终关心和验收的完整结果 |
| Task | 负责人从 Goal 分解出的可执行工程单元 |
| Execution | 某个 Task 的一次实际执行尝试 |
| Change | Execution 产生的工程变更集合 |
| Change Request | 变更进入评审/集成的 Provider-neutral 对象，PR/MR 是具体绑定 |
| Validation | 为判断结果是否满足条件而执行的验证活动 |
| Evidence | 支持判断的可追溯事实 |
| Review | 负责人基于 Goal、Change、Validation、Evidence 和规则进行的工程判断 |
| Decision | 需要明确责任主体选择的真实事项 |
| Acceptance | 对当前层级结果是否满足要求的确认 |
| Domain | 长期专业工程领域 |
| Scenario | Domain 下具体工程情境 |
| Skill | 可复用、可验证的工程方法或操作能力，不等于 Prompt |
| Pattern | 多次真实实践验证有效的稳定处理模式 |
| Validation Recipe | 可复用的验证方法 |
| Failure Signature | 已知失败模式的识别特征、验证和处理经验 |
| Experience | 从真实任务形成并经过治理后可复用的工程经验 |

必须保持：

`Goal ≠ Task ≠ Execution`

`Validation ≠ Evidence`

`Review ≠ Acceptance`

`工程验收 ≠ Human 最终产品验收`

`Merge ≠ Goal Completed`

`Skill ≠ Prompt`

`Experience ≠ Chat History`

---

## 9. 任务池与执行规则

任务池是负责人已经完成理解、分解和准入的工作集合，不是全部 Open Issue，也不是执行者自行扫描得到的产品 backlog。

一个 Task 进入可执行状态之前至少要满足：

- Goal 和 Scope 明确；
- 依赖可判断；
- 当前 Slice 确实需要；
- Validation 和 Evidence 要求可执行；
- 执行环境和 Authority 具备；
- 没有未解决的关键 Human Decision；
- 不存在会造成破坏性冲突的并行工作。

执行者可以连续消费负责人已经准入的 READY Task，但这只是机械执行效率，不代表执行者获得产品规划权。

---

## 10. Evidence 与 Review

Evidence 是支持判断的事实，不是执行者的长篇自述。

可以包括：

- 构建 / 测试结果；
- CI 状态；
- diff / commit；
- 运行日志；
- 截图或真实界面；
- 设备结果；
- 性能数据；
- 可重复验证步骤；
- 外部 Provider 的真实状态。

负责人 Review 需要回答：

- 结果是否真的服务 Goal；
- Scope 是否正确；
- Validation 是否足够；
- Evidence 是否可信；
- 是否有回归；
- 是否违反项目架构和规则；
- 多 Task 组合后是否形成完整用户场景。

Review 结果只使用：

- PASS；
- REWORK；
- HUMAN_DECISION。

---

## 11. Engineering Workspace

Workspace 是工程工作空间，不是聊天窗口的包装。

### Human 视角

优先看到：

- 当前项目 / Slice 在交付什么；
- 我提出的 Goal 被怎样理解；
- 是否有真正需要我判断的 Decision；
- 哪些完整结果正在等待验收；
- 当前风险和已知限制。

Human 不默认看到大量底层执行日志。

### 负责人视角

优先看到：

- Goal；
- 当前 Design Baseline 和方案；
- Task Breakdown / Task Pool；
- 依赖和阻塞；
- Executor / Execution；
- Validation / Evidence；
- Review / REWORK；
- Risk / Decision；
- 当前 Slice 完整场景是否跑通。

### 执行者视角

只看到当前需要的最小充分上下文：

- 当前 Task；
- Scope / Constraints；
- 相关 Project Facts；
- 所需 Domain / Scenario / Skill；
- Validation / Evidence；
- 当前工作基线和允许操作边界。

三个视角共享同一套事实，不建立三套任务系统。

---

## 12. 领域解决方案模型

HyAgent 的专业能力不依赖固定“架构师 Agent / 开发 Agent / 测试 Agent”。

能力围绕：

`Domain × Scenario × Project × Task`

组合。

- Domain：长期专业知识；
- Scenario：当前具体工程情境；
- Project：当前项目的架构、规则、环境和限制；
- Task：本次具体要做成什么、验证什么。

组合结果包括：

- 相关专业知识；
- 可复用 Skills；
- Patterns；
- Validation Recipes；
- Failure Signatures；
- 历史 Experience；
- 工具和设备能力要求；
- 当前项目的真实约束。

这些能力首先帮助负责人形成方案和 Review，执行者只获得当前 Task 所需的最小充分上下文。

---

## 13. 知识和经验

一次任务成功不自动等于组织级经验。

Experience 生命周期至少包括：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

并保留 `REJECTED`。

经验晋升需要回答：

- 来源是什么；
- 适用什么项目、版本和环境；
- 是否 Replay；
- 是否在第二个 Task / Project 中再次成立；
- 是否存在反例；
- 应该更新现有 Skill / Pattern / Failure Signature，还是新增对象。

目标是形成可复用的专业工程能力，而不是积累越来越多未经验证的“AI 经验”。

---

## 14. 产品切片

系统设计面向最终愿景，但实现必须采用真实可用的垂直切片。

### Slice 0：单项目完整闭环

必须让真实用户完成：

`Human 需求 → 负责人理解与设计 → Task → 真实执行 → Evidence → 负责人 Review / REWORK → Human 最终验收`

不以复杂多 Agent、自动经验晋升、多租户或大规模分布式 Worker 为前置条件。

Slice 0 至少真实覆盖：

- 一个 Feature；
- 一个 Bug / 复杂诊断；
- 一次真实 REWORK；
- 一次 Human 最终验收。

### 后续 Slice

后续可以进入：

- 多 Task / 多 Executor；
- 专业 Domain / Skill 复用；
- 跨项目复用；
- 更自动的任务池；
- 团队和企业治理。

顺序由真实使用中的最大摩擦决定，不提前锁死。

---

## 15. 产品价值指标

HyAgent 不以代码行数、Agent 调用次数或“自动执行步骤数”作为核心价值指标。

更重要的是：

- Human 每个 Goal 被打断多少次；
- 是否存在不必要的 Human Escalation；
- 负责人第一次需求理解是否偏差；
- Executor 第一次结果通过工程 Review 的比例；
- 平均 REWORK 轮次；
- Scope Drift；
- Evidence 完整性；
- 从需求到第一次可实际使用结果的时间；
- Human 第一次最终验收是否通过；
- 已验证 Skill / Failure Signature 是否真正复用；
- 用户是否愿意继续用 HyAgent 完成下一个真实 Goal。

不使用“文档自评 95 分”这类没有可靠意义的数字替代 Human Acceptance。

---

## 16. 当前 Non-goals

Business Design V1 当前不定稿：

- 后端语言和框架；
- 前端框架；
- 数据库；
- API / RPC / Event 协议；
- 工作流 / 消息中间件；
- 微服务拆分；
- Kubernetes / 云部署方式；
- Model / Agent SDK；
- 大规模 Huayan ADS Core 迁移。

这些内容只有在业务设计通过后，才能根据真实架构要求逐项选择。

---

## 17. 对技术架构的业务输入

Business Design Gate 通过后，技术架构至少要解决以下问题：

- Human、负责人和执行者如何共享同一事实；
- Owner 切换后如何保持责任和 Design Baseline 连续；
- Goal、Task、Execution、Review、Acceptance 如何保持独立生命周期；
- Accepted、Candidate、Superseded 等事实状态如何清楚区分；
- 项目事实怎样可追溯、可更新；
- 多 Executor 如何并行而不获得产品规划 Authority；
- Evidence 怎样来自真实工具、代码、CI、设备和运行环境；
- Domain / Skill / Experience 怎样版本化并声明适用范围；
- 本地源码、设备和企业内网怎样安全使用；
- Human-facing 中文表达与内部英文机器语义怎样分层；
- 单机可用版本怎样演进到团队和企业形态，而不破坏核心业务语义。

这里仅定义业务要求，不提前决定技术答案。

---

## 18. 当前 Business Design Gate

当前 Gate：**REWORK**。

当前仍需完成：

1. 继续收敛 supporting 文档，消除重复 canonical 定义；
2. 用 HyAgent 自身设计过程完成递归自验证；
3. 对存量 Human-facing 文档进行中文主称 Editorial Rework；
4. 检查“需求证据 → 整体理解 → Design Baseline”是否能在真实新需求中稳定执行；
5. 检查宣传素材是否需要增加“从一句需求到可验收产品结果”的第二张场景视觉；
6. 重新通过 Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive Gates；
7. 形成一份简洁 Human Design Review Summary 后，再进入正式 Business Design Gate。

在此之前继续保持：

**Architecture HOLD / Technology Selection HOLD / Migration HOLD。**
