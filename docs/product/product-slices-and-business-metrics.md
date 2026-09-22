# 产品切片与业务指标

## 1. 演进原则

HyAgent 的系统设计面向最终产品，但产品实现按可用垂直切片推进。

每个 Slice 必须让真实用户完成一个真实工程目标，而不是只完成某个内部模块。

```mermaid
flowchart LR
    V[产品愿景] --> S1[Slice 0]
    S1 --> U1[真实使用]
    U1 --> F1[问题与数据]
    F1 --> S2[下一 Slice]
    S2 --> U2[真实使用]
    U2 --> F2[下一轮决策]
```

Roadmap 是当前假设。真实使用结果可以改变后续顺序。

## 2. Slice 完成 Gate

一个产品阶段只有同时满足以下条件才算完成：

- **Usable**：真实用户能从明确入口完成目标任务；
- **Repeatable**：第二次不需要重新发明流程；
- **Observable**：关键过程和失败可观察；
- **Verifiable**：结果可通过 Validation/Evidence/Review 验证；
- **Bounded**：当前不支持什么是明确的；
- **Learned**：已经从真实使用形成下一阶段输入。

## 3. Slice 0 — 单项目真实任务闭环

### 用户价值

用户可以进入一个真实项目，选择或创建一个真实 Task，让 HyAgent 使用项目事实和领域能力完成有界工程工作，并形成 Change、Validation、Evidence 和 Review/Acceptance。

### 目标用户

- 项目 Owner；
- 技术负责人；
- 一线工程师。

### 端到端场景

```mermaid
flowchart LR
    A[进入 Project] --> B[选择/创建 Task]
    B --> C[理解目标与上下文]
    C --> D[执行工程工作]
    D --> E[Validation]
    E --> F[Evidence]
    F --> G[Review/Acceptance]
    G --> H[完成/返工/决策]
```

### 必需业务能力

- Project Overview；
- Task Workspace；
- Project facts / rules；
- 一种真实 Domain/Scenario 能力；
- 有界 Execution；
- Change tracking；
- Validation + Evidence；
- Review / Acceptance；
- HUMAN_DECISION；
- 基础历史记录。

### Non-goals

- 多组织；
- 大规模并发 Worker Pool；
- 完整 Domain Marketplace；
- 自动经验晋升；
- 多模型智能调度；
- 企业级复杂权限矩阵；
- 完整设备管理平台；
- 完整知识编辑器。

### 业务验收

至少用一个真实 Consumer Project 完成一个真实 Task，要求：

- 用户入口清晰；
- 目标和边界清晰；
- 执行过程不依赖用户反复复制上下文；
- 结果有 Evidence；
- Review 能判断 PASS / REWORK / HUMAN_DECISION；
- 完成后可以从 Project 回溯完整事实；
- 第二个任务可以沿用同一 Project 工作方式。

## 4. Slice 1 — 可重复项目工作流

是否进入本 Slice，由 Slice 0 的真实摩擦决定。

当前假设优先解决：

- Project onboarding 成本；
- Task 创建与目标冻结；
- 项目事实维护；
- Execution/Review 的可重复性；
- 常见失败的自动恢复；
- 基础 Skill/Recipe 复用。

## 5. Slice 2 — 领域能力深化

目标不是增加“Agent 数量”，而是让至少一个专业 Domain 形成足够深的工程能力。

候选领域：Qt/C++ Cross-platform 或 Embedded Engineering。

业务验收应体现：

- 同一 Domain 在多个 Task 中复用；
- 已验证 Skill/Recipe/Failure Signature 明显减少重复分析；
- 项目规则不会被 Domain 默认经验覆盖。

## 6. Slice 3 — Cross-project

目标：同一 HyAgent 产品和同一领域能力服务至少两个真实项目。

重点验证：

- 项目事实与通用能力分离；
- 一个项目的特殊规则不会污染另一个项目；
- 经验能带着适用范围跨项目复用。

候选 Reference Consumers：Huayan、HyRemoteView。

## 7. Slice 4 — Multi-domain / Complex Engineering

目标：一个 Task 组合多个 Domain/Scenario 完成复杂工程工作。

示例：

`Qt Embedded + Rockchip Debugging + Multimedia`

业务上需要证明组合后的结果比“分别调用三个 Agent”更连贯、更少上下文丢失、更容易验证。

## 8. 后续方向

只有真实使用出现明确需求后再考虑：

- 多 Worker 并发；
- 复杂组织权限；
- 经验自动发现与晋升；
- 大规模 Domain/Skill 分发；
- 企业级审计/合规；
- 多模型成本/质量路由；
- 大规模设备和环境调度。

## 9. 业务指标

### 9.1 结果质量

- Task completion rate；
- First-pass acceptance rate；
- Rework rounds；
- Regression rate；
- Invalid completion rate。

### 9.2 人机协作质量

- Human Decision rate；
- Unnecessary human escalation rate；
- 用户作为“消息中转”的次数；
- 需要重复说明项目背景的次数；
- Scope drift。

### 9.3 证据与可验证性

- Evidence completeness；
- 缺失关键 Validation 的比例；
- Agent self-report 与可观察事实冲突次数；
- Review 可在不重跑全部执行过程情况下完成判断的比例。

### 9.4 使用效率

- Time / steps to usable result；
- Project onboarding friction；
- Task 从创建到进入有效执行的时间；
- 可恢复失败自动处理率；
- 用户中断/等待次数。

### 9.5 经验复用

- Skill reuse；
- Validation Recipe reuse；
- Failure Signature reuse；
- 同类问题重复诊断时间；
- Candidate -> Accepted 的真实复用证据。

## 10. 每个 Slice 结束必须回答的问题

1. 用户真正完成了什么？
2. 哪个环节最费时间？
3. 哪些地方仍依赖聊天或人工搬运事实？
4. 哪些自动化没有带来价值？
5. 哪些 Human Decision 是必要的，哪些是系统缺陷导致的？
6. 哪些错误重复出现？
7. 哪些能力已经值得产品化，哪些应该延后？
8. 原来的产品假设有哪些被证伪？
9. 下一 Slice 最小应该解决什么？
