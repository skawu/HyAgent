# HyAgent 长期需求与产品设计主线 Reconciliation V1

> 状态：**ACTIVE PRODUCT REWORK / CANDIDATE**  
> Human Authority：`RE-HUM-009`、`RE-HUM-011`  
> 主线：Requirements Analysis → Target Product Requirements → Target Product Design  
> Architecture / Technology / Detailed Design：HOLD

---

## 1. 为什么需要本轮 Reconciliation

当前 Long-term Product Requirements V2 / Product Design V3 已经解决了一个重要问题：

> Target Product Truth 不再被 Slice 0、当前实现成本或当前 Provider 能力反向定义。

但新的主线审查发现：**V3 已经比较完整地定义了“HyAgent 是什么”，还没有同等完整地把“用户每天究竟怎样使用 HyAgent”收敛进长期主基线。**

较具体的用户态设计仍散落在：

- `product-usage-architecture.md`；
- `role-based-user-journeys.md`；
- `workspace-information-architecture.md`；
- `workspace-page-blueprint-v1.md`；
- `project-onboarding-user-experience.md`；
- `hyagent-desktop-*`。

其中部分仍引用 Product Design V1 或 Slice 0 语境。

因此当前风险不是“没有产品设计”，而是：

1. **长期主基线偏抽象**：Human 能审产品理念，却不容易审真实使用方式；
2. **Supporting Detail 漂移**：具体页面/Journey 可能继续沿旧版假设演进；
3. **工程对象泄漏**：旧 Workspace 仍可能让 Task / Execution 成为普通 Human 的一级心智；
4. **Gate blocker 抢主线**：验证基础设施问题可能错误冻结仍可继续的产品工作。

本轮目标不是再写一份平行“产品文档”，而是确定哪些用户态事实必须回收进 Target Product 主设计。

---

## 2. 当前长期产品主心智保持不变

普通用户长期只需要建立一个稳定心智：

`Project → Goal → Design → Engineering → Decision → Delivery`

并由以下横向能力贯穿：

- Current Understanding；
- Project Facts；
- Evidence；
- Owner；
- Background Work；
- Search / Command；
- Notifications；
- Capability / Experience。

规模扩大时可以增加：

`Portfolio / Program / Organization / Policy / Audit / Remote Execution`

但不能把主心智改成：

`Issue → Task → Agent → PR → CI → Merge`

也不能改成：

`Chat → Prompt → Response → Continue`

底层 Task / Execution / CI / Provider 对工程人员可下钻，对普通 Human 默认只作为支撑事实存在。

---

## 3. 用户打开 HyAgent 后真正看到什么

### 3.1 Home 不是 Dashboard，也不是最近聊天

Home 是 **Human Attention Center**。

默认顺序：

1. 需要我决定；
2. 等待我验收；
3. 异常且需要我接管；
4. 我正在负责/关注的 Goal；
5. 重要 Project / Program 风险变化；
6. 最近完成 Delivery；
7. 后台工程状态。

关键规则：

> **系统只有在 Human 的 Authority、判断或验收真正不可替代时，才把事项提升到首页高优先级。**

Build fail、Runner fail、Agent retry、普通 REWORK、Provider temporary outage 等，如果 Owner/System 仍有合法处理路径，就不能被包装成“Human 下一步”。

### 3.2 Project 是长期工程环境

用户进入 Project 后先理解：

- 这是什么产品；
- 当前有哪些长期/阶段目标；
- 有哪些 Goal；
- 项目事实是否健康；
- 哪些环境/设备/Repository 当前可用；
- 哪些 Policy/安全边界正在生效；
- 哪些专业 Capability 已启用；
- 最近有哪些重要 Decision / Delivery / Risk。

Project 不是 Repository 列表，也不是设置页集合。

### 3.3 Goal 是日常工作的中心

Human 进入 Goal 后首先需要回答五个问题：

1. **我原来要什么？**
2. **HyAgent 现在怎样理解？**
3. **当前设计准备怎样解决？**
4. **现在做到什么程度，下一件有意义的事情是什么？**
5. **我现在是否需要做决定或验收？**

如果用户必须先读 Task Pool、Issue、PR 或聊天历史才能回答这些问题，Goal Workspace 就失败了。

---

## 4. Goal Workspace 需要从“对象集合”提升为“工作体验”

长期建议稳定七个逻辑工作面。它们可以是 Tab、Section、Split View 或上下文工作区，具体视觉不在本轮冻结。

### 4.1 Overview

显示：

- Original Intent；
- Current Understanding；
- Expected Outcome；
- Target User / Scenario；
- Scope / Non-goals；
- 当前阶段；
- 当前风险；
- Owner；
- 是否需要 Human。

### 4.2 Requirement & Design

显示：

- Requirement Evidence；
- Current Understanding；
- Current / Desired State；
- scenarios；
- rules；
- boundaries；
- acceptance；
- current Design Baseline；
- Design diff / history；
- assumptions / unknowns。

Human Correction 在这里进入 Impact Reconciliation，而不是直接变成 Executor Task。

### 4.3 Plan & Progress

这是当前长期主设计中需要显式加强的工作面。

Human 默认不看低层 Task 数量，而看：

- 当前解决路径；
- 场景/结果维度的完成情况；
- 当前正在证明什么；
- 下一件有产品意义的事件；
- 当前 blocker；
- 哪些项正在 REWORK；
- 哪些项会影响 Delivery。

`Plan & Progress` 是 Design / Work / Validation 的 Human-facing projection，不另造一套事实源。

### 4.4 Engineering

工程人员可下钻：

- Work / Task；
- Execution；
- source / diff；
- terminal；
- build / test；
- logs；
- device / runtime；
- CI；
- evidence capture；
- human takeover。

普通 Human 默认只看到场景级结果和异常摘要。

### 4.5 Decision

只显示真正需要 Human 或对应 Authority 的 Decision：

- 问题；
- 为什么现在必须决定；
- Authority；
- 选项；
- Owner Recommendation；
- 各选项影响；
- Evidence / Preview；
- 不决定的后果。

### 4.6 Delivery

以真实结果为中心：

- Product / Runtime / Device / Preview；
- 原始 Goal；
- Accepted Design；
- 完成场景；
- Before / After；
- Evidence；
- known limitations；
- remaining risks；
- Owner Engineering Acceptance；
- Human Product Acceptance。

### 4.7 Timeline & Learning

Timeline 只保存有产品/治理意义的事件：

- original intent；
- important correction；
- baseline change；
- Decision；
- major REWORK；
- acceptance；
- Delivery；
- Experience/Learning Candidate。

不是把完整 Agent log 搬进 Timeline。

Learning 对普通用户默认折叠，只在“这个结果是否值得成为以后默认经验”时出现；Capability Maintainer 可以进入完整 Promotion/Replay 工作面。

---

## 5. “进度”必须重新定义

软件工程 Agent 产品最容易把进度误写成：

- 完成了多少 Task；
- 开了多少 PR；
- Agent 是否正在运行；
- CI 是否绿色。

HyAgent 的 Human-facing Progress 应优先是：

`用户场景 / 目标结果 → 当前成熟状态 → Evidence → Risk / Decision`

例如 Feature Goal：

- 用户可创建对象：已验证；
- 默认绑定行为：REWORK；
- Runtime 消费：已验证；
- 旧工程兼容：验证中；
- 最终体验：未进入 Delivery。

Diagnosis Goal：

- 现象已复现；
- 原因假设 A 已排除；
- 原因假设 B 有 Evidence；
- 修复尚未开始；
- 回归验证未完成。

Migration Goal：

- 迁移规则已确定；
- 自动转换路径已验证；
- 失败回退未验证；
- 真实项目迁移尚未 Delivery。

同一个核心 Goal 模型，不同 Goal Type 可以有不同的默认 Progress Projection。

---

## 6. Goal Type 不应只是一个枚举

当前 Requirements 已列出 Feature、Diagnosis、Refactor、Migration、Release、Performance、Security、Device/Runtime Investigation 等 Goal 类型。

长期产品需要进一步明确：

> **Goal Type 决定默认工作提示、默认 Design 关注面、默认 Validation/Delivery Projection，但不创建不同的核心生命周期。**

例如：

### Feature

默认强调 User Scenario、Interaction、Compatibility、Product Acceptance。

### Diagnosis

默认强调 Symptom、Hypothesis、Observation、Experiment、Root Cause、Fix、Regression。

### Refactor

默认强调 Behavior Preservation、Architecture Boundary、Regression Evidence。

### Migration / Upgrade

默认强调 Current State、Target State、Compatibility、Migration Path、Rollback、Real Project Replay。

### Release / Deployment

默认强调 Release Candidate、Environment、Readiness、Rollout、Rollback、Post-deploy Verification。

这样 Domain/Scenario 能增强 Goal，而不会把 HyAgent 变成固定 Prompt 模板集合。

---

## 7. Human Attention 与 Explainability 必须成为产品体验，而不只是治理规则

本轮 `RE-HUM-011` 暴露的不是单纯操作失误，而是产品设计需要明确一种用户体验：

> **当 HyAgent 打断 Human 时，Human 应立刻知道为什么这件事值得自己处理。**

任何 Human-facing interruption / blocker / Decision 至少应能解释：

- 发生了什么；
- 为什么 Owner/System 不能自行继续；
- 需要什么 Authority / Knowledge / Risk acceptance；
- 影响哪个 Goal / Delivery；
- 有没有合法替代路径；
- 现在不处理会怎样。

相反，如果只是某个 validator runner 不可用，但 Requirements / Product Design 仍能继续，那么正确产品行为是：

- blocker 留在受影响的 Validation/Gate 上；
- 主 Goal 继续未被阻塞的工作；
- Human 首页只在确实需要账户权限/决策且当前 Goal 无其他有效推进路径时提醒。

这是 `Human Attention is scarce` 的实际产品化，而不只是口号。

---

## 8. Background / Recovery / Degraded Mode 的用户行为需要明确

长期用户必须能区分：

- Close Window；
- Minimize / Background；
- Pause Goal/Work；
- Cancel；
- Stop Runtime；
- Disconnect Provider；
- Offline Mode。

恢复后产品需要明确告诉用户：

- 哪些 Goal 已恢复；
- 哪些 Work 仍在执行；
- 哪些因 Provider/Device unavailable 暂停；
- 哪些 Evidence 可能 stale，需要 fresh-read；
- 哪些授权已失效，需要重新授权；
- 哪些事情完全不受影响。

不能只显示一个模糊“同步失败”。

---

## 9. Local → Team → Enterprise 必须是同一用户心智的扩展

### Local

用户感觉：

> “HyAgent 就是我工程机上的专业研发工作台。”

### Team

用户感觉：

> “我仍然在自己的 Desktop/Project/Goal 中工作，只是 Goal、Design、Decision、Review、Delivery 可以共享，工程资产可以继续分布在各自环境。”

### Enterprise

用户感觉：

> “核心工作方式没有变化，只是身份、Policy、Audit、Private Capability、Remote Executor 和组织治理由企业能力支撑。”

普通工程师不应该因为进入 Enterprise 版就先学习一套组织管理 Portal。

---

## 10. Supporting Documents 的处理原则

### 继续吸收

以下内容仍符合长期目标：

- Desktop-first；
- Home attention model；
- Project Onboarding 自动发现；
- Goal 中 Intent vs Current Understanding；
- Requirement/Design workbench；
- Engineering Panel / Human takeover；
- Decision Center；
- Delivery / Acceptance；
- Background continuity；
- multi-window/multi-monitor；
- role-aware progressive disclosure；
- Goal Timeline；
- Team Desktop collaboration。

### 需要改写

以下表达不能直接进入长期主基线：

- “Current Slice” 作为 Project/Goal 的长期首要组织方式；
- Human 顶层导航固定暴露 Task / Change / Review 等 ADS 工程对象；
- 用 Slice 0 页面数量定义最终 Workspace；
- 把 Task Pool 状态当成 Human 默认 Progress；
- 旧文档继续引用 Product Design V1 作为 current upstream。

### 需要保留为工程下钻

- Task Contract；
- Execution details；
- Result/Review；
- CI/build logs；
- Failure retry；
- mutation/workspace details。

它们是专业工程能力，不应消失，但不能抢占普通 Human 的产品心智。

---

## 11. 本轮 Requirements Analysis 的 Candidate Gaps

这些先作为分析结果，不在未 Replay 前直接晋升为正式 Accepted Requirement。

### GAP-MAIN-001 — Human-legible Goal Operating View

现有 `Goal Context` 要求还不足以保证 Human 能看到：当前理解、当前方案、场景级 Progress、下一产品事件、Blocker、Decision、Delivery readiness。

建议补强 `PR-GOAL / PR-UX`。

### GAP-MAIN-002 — Goal Type-aware Product Behavior

现有 `PR-GOAL-004` 只要求支持多种 Goal 类型，没有要求不同类型获得合适的默认 Design/Progress/Validation/Delivery projection。

建议补强 `PR-GOAL`。

### GAP-MAIN-003 — Human Interruption Explainability

`PR-DEC-001` 说明什么应成为 Human Decision，但还缺少“为什么当前事项值得打断 Human”的明确用户态要求。

建议补强 `PR-UX / PR-DEC`。

### GAP-MAIN-004 — Scenario-first Progress

当前要求没有足够明确禁止 Human-facing progress 退化成 Task/PR/Agent 状态。

建议补强 `PR-UX / PR-GOAL`。

### GAP-MAIN-005 — Degraded / Recovery Explanation

已有 NFR 说明故障不应阻塞整个 Goal，但缺少恢复后的用户可理解状态、stale fact / reauthorization / partial availability 说明。

建议补强 `PR-NFR / PR-OPS`。

### GAP-MAIN-006 — Supporting Detail Authority Drift

较多 Supporting Documents 仍引用旧 Product Design V1 / Slice 0 语境，需要统一改为“Supporting Candidate / V3 downstream”，避免它们继续独立演进。

这是文档治理与 Product Coherence Gap，不创造新产品对象。

---

## 12. 下一步主线

本 Issue 后续连续推进：

1. 对 `GAP-MAIN-001..006` 做 Requirement Impact Reconciliation；
2. 用 Huayan Feature、HyRemoteView Diagnosis、HyAgent Self-hosting 三类真实 Goal replay；
3. 通过 Replay 的 Gap 转成 `PR-*` Candidate 或直接收敛为 Product Design 行为；
4. 将有效用户态设计回收进 `hyagent-product-design-v3.md`，而不是保留永久 extension；
5. 将旧 Supporting Documents 标记清楚 upstream/authority/supersession；
6. 重做 Product Design Semantic Review；
7. 只有当 Requirements + Product Design 本身达到 Human Review Candidate，才提交 Human Gate。

#34 Machine Validation 保持并行，不再拥有主线调度权。