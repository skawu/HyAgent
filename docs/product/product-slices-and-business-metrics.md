# 产品切片与业务指标

> 状态：Business Design Draft  
> 原则：系统设计面向最终目标，产品实现按真实可用垂直切片推进。每个 Slice 都必须让真实用户完成一个完整工程目标，并用实际使用结果决定下一步。

## 1. 为什么采用垂直切片

HyAgent 是一个完整工程系统，但实现不能按“先把治理内核做完、再把运行时做完、再把 UI 做完、最后才让用户使用”的方式推进。这样很容易形成大量内部模块，却长期没有真实用户闭环。

因此产品阶段按用户可完成的事情定义，而不是按内部模块定义。

一个有效 Slice 必须同时跨过必要的业务链路：Human 提需求、Owner 理解和拆分、Executor 落地、Owner Review、Human 最终验收。某一层可以很简单，但不能完全缺席。

---

## 2. Slice 完成条件

每个 Slice 只有同时满足以下条件才算完成。

| Gate | 判断标准 |
| --- | --- |
| Usable | 真实用户能够从明确入口完成目标场景 |
| Repeatable | 第二次使用不需要重新靠人工发明流程 |
| Observable | 关键状态、失败和结果可观察 |
| Verifiable | 结果可以由 Validation、Evidence 和 Review 支持 |
| Bounded | 当前明确知道不支持什么 |
| Learned | 已经从真实使用得到下一阶段输入 |

内部模块完成率、Issue 关闭数量、代码行数都不能代替这些 Gate。

---

## 3. Slice 0 — 单项目完整交付闭环

### 3.1 目标

证明 HyAgent 最核心的产品假设成立：Human 可以只描述真实需求，Owner 能完成工程转化，Executor 可以完成真实项目修改和验证，Owner 可以基于 Evidence 做 Review 和 REWORK，Human 最终面对的是完整可用结果，而不是一串执行日志。

### 3.2 目标用户

优先服务一个真实项目的 Human Owner / 技术负责人和实际 Executor。

### 3.3 用户入口

用户进入一个已经接入 HyAgent 的 Project Workspace，从“创建 Goal / 描述需求”开始。

### 3.4 必须贯穿的业务链路

1. Human 创建真实 Goal；
2. Owner 形成需求理解、Scope、Constraints、Engineering Acceptance 和 Human Acceptance；
3. Owner 形成工程方案；
4. Owner 至少分解一个可执行 Task；
5. Executor 在真实仓库/环境中完成 Task；
6. 真实 Validation 与 Evidence 被记录；
7. Owner 完成 Review；
8. 若 Review 不通过，Owner 直接形成 REWORK，Human 不做中转；
9. 如果确有关键歧义，形成结构化 Human Decision；
10. Owner Engineering Acceptance 通过后，Human 查看实际结果并最终验收；
11. 任务结果形成 Experience Candidate 或明确“不产生可复用经验”。

### 3.5 明确不做

Slice 0 不以以下能力作为完成前提：

- 大规模自动任务池；
- 多组织、多租户；
- 复杂角色权限矩阵；
- 自动经验晋升；
- 多模型路由；
- 大规模分布式 Worker；
- 完整 Domain Marketplace；
- 所有 Provider 同时支持。

### 3.6 业务验收

Slice 0 PASS 需要至少完成 3 次真实任务，且至少包含：

- 一个 Feature / 功能实现；
- 一个 Bug / 问题修复或诊断；
- 至少一次真实 REWORK；
- 至少一次 Human Final Acceptance。

同时记录：Human 中途被打断次数、Owner Review 返工轮次、Evidence 缺失情况和实际使用反馈。

### 3.7 下一 Slice 的决定方式

Slice 0 使用后不预设一定先做“自动任务池”或“更多 Domain”。下一步由主要摩擦决定。

例如：

- 如果 Human 仍频繁充当中转，优先完善 Owner/Executor 协作；
- 如果 Owner 写 Task Contract 成本过高，优先做任务生成和模板；
- 如果 Review 缺 Evidence，优先做 Evidence 采集；
- 如果项目上下文反复缺失，优先加强 Project Intelligence；
- 如果一个 Goal 明显需要并行多个 Executor，才进入 Slice 1 的多任务协作。

---

## 4. Slice 1 — 多 Task / 多 Executor 的 Goal 交付

### 4.1 目标

让一个中等复杂 Feature 可以由多个 Task 和多个 Executor 协作完成，同时保持一个 Owner 对完整 Goal 负责。

### 4.2 新增业务能力

- Task Pool；
- 依赖关系；
- READY / BLOCKED 等可执行投影；
- Executor 能力匹配；
- 多 Executor 并行；
- 写入/工作区冲突约束；
- Goal 级组合 Review；
- Task 完成与 Goal 完成分离。

### 4.3 验收场景

选择一个至少跨两个工程域的真实 Goal，例如：

- Huayan：Designer + Runtime + compatibility；
- HyRemoteView：protocol + Qt client + device validation。

Human 只提出一个完整 Goal。Owner 拆出多个 Task，多个 Executor 并行或串行落地，最终由 Owner 组合 Review 后提交 Human 验收。

### 4.4 业务验收重点

- Executor 是否会越权自行选择 future backlog；
- Task 依赖是否减少了人工协调；
- 并行是否真正缩短交付时间；
- Goal 级 Review 是否能发现“单 Task 都通过但整体不可用”的问题；
- Human 中途介入次数是否继续下降。

---

## 5. Slice 2 — 专业领域能力复用

### 5.1 目标

证明 Domain / Scenario / Skill 不只是文档分类，而是真的能让同类任务做得更稳定、更快。

### 5.2 首批候选

优先从真实使用频率高、验证方式明确的领域选择，例如：

- Qt / QML；
- CMake / cross-platform build；
- Rockchip system debugging；
- Streaming media diagnostics。

具体选择由 Slice 0/1 的任务数据决定，不在 Business Design 阶段强行固定。

### 5.3 验收

同类任务至少重复使用已验证 Skill / Validation Recipe，并比较：

- 上下文准备时间；
- First-pass Review Rate；
- 重试次数；
- Failure 定位时间；
- Human / Owner 手工补充步骤。

只有实际复用产生明显收益，Domain/Skill 模型才算产品价值成立。

---

## 6. Slice 3 — 跨项目复用

### 6.1 目标

证明 HyAgent 的核心业务模型不依赖某一个项目。

至少要求 Huayan 与 HyRemoteView 使用同一套 Goal / Task / Execution / Review / Acceptance 业务语义，同时通过各自 Project Intelligence 表达不同架构、规则和环境。

### 6.2 重点验证

- Generic 能力能否在不修改核心语义的情况下复用；
- Project-specific 规则是否自然隔离；
- 同一 Skill 是否有明确适用范围；
- 某项目的经验不会错误污染另一个项目；
- Owner 工作方式是否在两个项目都成立。

---

## 7. Slice 4 及以后

后续候选方向包括：

- 更自动的任务池连续消费；
- 更丰富的 Domain Packs；
- Experience Replay 与 Promotion；
- 多 Provider；
- 团队协作和组织治理；
- 更复杂的本地/远程执行环境；
- 企业级权限与审计；
- 更强的自动上下文组合。

这些都只是候选，不是固定 Roadmap。每一轮真实使用后的主要瓶颈决定下一轮优先级。

---

## 8. 核心业务指标

### 8.1 从 Human 视角

| 指标 | 说明 |
| --- | --- |
| Human Interruptions per Goal | 一个 Goal 中途需要 Human 处理多少次 |
| Unnecessary Human Escalation | 本可由 Owner / 规则解决却错误打断 Human 的次数 |
| Time to First Usable Result | 从需求提出到第一次得到可实际体验结果的时间 |
| Human First-pass Acceptance | Owner 提交后 Human 第一次直接验收通过的比例 |
| Repeat Usage | Human 是否愿意继续用 HyAgent 完成下一 Goal |

### 8.2 从 Owner 视角

| 指标 | 说明 |
| --- | --- |
| Requirement Re-interpretation | 因需求理解错误导致重新设计的次数 |
| Task Contract Rework | 因任务定义不清导致执行失败/返工的比例 |
| First-pass Engineering Review | Executor 第一次结果通过 Owner Review 的比例 |
| Rework Rounds | 平均返工轮次 |
| Scope Drift | 超出或偏离 Scope 的任务比例 |
| Goal Integration Failures | 单 Task 通过但 Goal 组合失败的次数 |

### 8.3 从 Executor / 系统视角

| 指标 | 说明 |
| --- | --- |
| Execution Success | 在有效 Task Contract 下成功完成执行的比例 |
| Evidence Completeness | Required Evidence 完整率 |
| Validation Pass / Fail Attribution | Validation 失败能否明确归因 |
| Recoverable Retry Count | 普通失败自动恢复次数 |
| Blocking Environment Failures | 因权限、设备、环境导致的阻塞 |

### 8.4 从知识复用视角

| 指标 | 说明 |
| --- | --- |
| Skill Reuse | 已验证 Skill 被重复使用情况 |
| Failure Signature Hit Rate | 已知失败模式命中并缩短诊断的情况 |
| Experience Candidate Quality | Candidate 最终被接受或拒绝的比例 |
| Cross-project Reuse | 能力跨项目复用成功情况 |

---

## 9. 失败归因

产品演进不能把所有失败都归咎于 Executor。至少区分：

- **Product / Requirement Failure**：需求本身不清或产品方向判断错误；
- **Owner / Contract Failure**：方案、Scope、Task、Acceptance 定义错误；
- **Executor Failure**：在有效任务定义下执行错误；
- **System Failure**：任务池、状态、权限、Evidence 等产品机制错误；
- **Tool / Environment Failure**：外部工具、设备、CI、网络或环境问题；
- **Knowledge Failure**：Skill / Pattern / Failure Signature 不适用或过时。

只有明确归因，真实使用数据才能指导下一 Slice。

---

## 10. Roadmap 管理规则

HyAgent 的 Roadmap 应表达“当前假设”，而不是预先承诺所有阶段顺序。

每个 Slice 结束后，Owner 应形成一次产品复盘：

- 哪些用户场景真实使用；
- 最耗时的环节是什么；
- Human 最常被打断在哪里；
- 哪些 REWORK 最常出现；
- 哪些功能用户根本没有使用；
- 哪些内部能力虽然完成但没有形成用户价值；
- 下一 Slice 如果只解决一个问题，应该解决什么。

下一阶段只在这些事实基础上进入 Planning。
