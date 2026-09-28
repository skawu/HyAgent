# HyAgent P0-1 Human-facing 当前产品工作区 V1

> 类型：Requirements Analysis / P0-1 Human-facing 产品工作区
>
> 状态：CURRENT ANALYSIS BASELINE
>
> 前置：`hyagent-level1-product-model-convergence-v1.md`、`hyagent-level2-product-requirement-decomposition-v1.md`
>
> 范围：定义 Human 在 HyAgent Desktop 中围绕一个产品应看到、理解、操作和验收什么；不定义最终 UI 视觉稿、不定义前端技术架构、不定义服务端实现。

---

## 1. 核心判断

HyAgent Desktop 不应以“聊天”作为产品中心，而应以“当前产品”作为产品中心。

聊天、语音、命令、表单等都只是 Human 与 HyAgent 交互和产生 Requirement Evidence / Decision / Correction 的入口；它们不能取代持久、可追溯、可恢复的产品模型。

Human 打开一个产品后，默认应能回答七个问题：

1. 这个产品现在是什么？
2. 用户现在能用它做什么？
3. 当前正在改变什么？
4. 离期望结果还有多远？
5. 当前实现是否仍与需求对齐？
6. 有什么事情真正需要我处理？
7. 哪些结果已经达到可交付 / 可验收状态？

因此 Human-facing 产品工作区的本质不是“项目管理面板”，而是：

**当前产品事实 + 当前产品变化 + Human Attention + Delivery / Acceptance。**

---

## 2. 产品工作区不是聊天工作区

### 2.1 聊天的正确角色

聊天用于：

- 提出想法；
- 提出需求；
- 纠正 HyAgent 理解；
- 询问产品状态；
- 讨论方案与取舍；
- 作出 Human Decision；
- 对交付结果提出意见。

这些交互应被转化为 Requirement Evidence、当前需求、产品变化、Decision、Goal 等持久产品事实。

### 2.2 不允许的产品形态

不能让用户重新打开 HyAgent 后必须通过阅读历史聊天才能恢复：

- 产品是什么；
- 当前需求是什么；
- 为什么这样设计；
- 当前 Goal 做到哪；
- 还有什么没完成。

也不能把聊天窗口旁边增加几个状态卡片就称为“产品工作区”。

### 2.3 稳定原则

**Conversation is Evidence, not the Product Workspace.**

聊天可以始终容易访问，但当前产品模型必须独立存在。

---

## 3. Product Workspace 的三个层次

Human-facing 产品工作区建议按三个语义层次理解，而不是一开始按页面 / Tab 固化。

### 3.1 当前产品层

回答：“截至现在，这个产品到底是什么？”

包含：

- 产品目的；
- 目标用户 / 使用者；
- 核心场景；
- 当前产品能力；
- 重要产品边界；
- 当前有效约束；
- 已知缺口 / 风险。

### 3.2 当前变化层

回答：“我们现在希望把产品变成什么？”

包含：

- 当前 Goal；
- Goal 期望产品结果；
- 本轮将新增 / 修改 / 修复 / 保持不变的产品能力；
- 当前 Scope；
- 产品变化摘要；
- 与当前基线的差异。

### 3.3 当前责任层

回答：“现在什么需要 Human 关心？”

包含：

- Human Decision；
- 产品语义冲突；
- 高风险偏离；
- 需求不明确且会影响产品边界的事项；
- 可交付结果等待验收；
- 重要 Scope 变化；
- 当前真实 Blocker（仅限需要 Human 处理的）。

Human 默认不需要看到 Agent retry、内部 task、普通 Review、工具失败等工程噪音。

---

## 4. 七个 Human 核心问题对应的产品能力

### Q1：这个产品现在是什么？

需要“当前产品概览”。

Human 应看到：

- 一句话产品定位；
- 当前主要用户；
- 主要场景；
- 关键产品能力；
- 当前版本 / 当前产品基线状态；
- 重要边界和约束。

如果产品仍在 0→1 探索阶段，则应明确显示为“产品雏形 / 当前理解”，而不是伪装成已经确定的正式产品。

### Q2：用户现在能用它做什么？

需要“产品能力模型”。

产品能力应按 Human 能理解的功能 / 场景组织，而不是按代码模块组织。

每项能力至少需要表达：

- 能力名称；
- 为谁解决什么问题；
- 用户能得到什么结果；
- 当前状态；
- 是否正在被 Goal 改变；
- 必要时追溯来源。

### Q3：当前正在改变什么？

需要“当前 Goal / 产品变化”。

Human 不应先看到几十个 task，而应看到：

- 当前 Goal 要把产品从 A 变成 B；
- 受影响的产品能力；
- 明确保持不变的能力 / 边界；
- 新增 Scope；
- 重要设计取舍；
- 当前是否出现需求变化。

### Q4：离期望结果还有多远？

需要“产品兑现进度”。

默认首先展示产品结果层的进度：

- 已兑现；
- 部分兑现；
- 尚未兑现；
- 等待验证；
- 等待 Human 产品验收。

工程实现进度可以展开查看，但不能取代产品兑现进度。

### Q5：有没有走偏？

需要“需求对齐状态”。

应让 Human 能看到：

- 当前是否仍与已确认需求一致；
- 是否出现实现与需求冲突；
- 是否出现 Scope creep；
- 是否存在“工程完成很多但产品目标没有前进”的异常；
- 哪些产品能力因新需求被重新定义。

需求对齐不是简单红绿灯，必须能解释原因。

### Q6：什么需要我？

需要“Human Attention”。

所有需要 Human 参与的事情应聚合，而不是散落在聊天、Issue、Agent 日志和通知里。

应优先呈现：

1. 必须 Human Decision；
2. 产品语义冲突；
3. 高风险 / 不可逆事项；
4. 安全 / 合规事项；
5. 影响产品范围的重要歧义；
6. 可交付结果等待产品验收。

Human 不应成为“继续执行”按钮。

### Q7：什么已经可以交付？

需要“Delivery / Acceptance”。

Human 应看到：

- 哪个 Goal / 产品能力达到可交付；
- 原来是什么；
- 现在变成什么；
- HyAgent 为什么认为可以交付；
- 有哪些 Evidence；
- 已知限制 / 风险；
- Human 如何实际体验 / 判断结果；
- 是否需要显式产品验收。

---

## 5. 产品能力模型是 Human-facing 的核心中枢

在 Product Workspace 中，产品能力模型应成为需求、Goal、进度、交付之间的共同锚点。

```text
Requirement Evidence
       ↓
当前有效需求
       ↓
产品能力 / 行为
   ↙     ↓      ↘
Goal   Progress  Delivery
   \      ↓      /
      当前产品基线
```

原因：

- 需求最终要落到“产品应该有什么能力”；
- Goal 实际改变一个或多个产品能力；
- 进度应该判断能力是否兑现；
- 验收应该判断产品能力是否达到期望结果；
- Human 对功能有疑问时可继续向下追溯 Requirement Evidence 和 Engineering Evidence。

因此 Product Function / Capability 不是一个附属列表，而应是 Human-facing 产品模型的核心连接层。

---

## 6. 从零场景与已有产品在同一工作区演进

不应给 0→1 和已有产品设计两套完全不同的 Human 工作区。

### 6.1 0→1 初期

工作区初始重点是：

- 当前想法；
- 已理解的问题；
- 目标用户；
- 场景；
- HyAgent 推导出的产品雏形；
- 仍未确认的重要问题。

随着理解成熟，产品雏形自然演进为当前产品基线。

### 6.2 已有产品

初始重点是：

- HyAgent 当前恢复出的产品理解；
- 哪些来自 Human / 正式文档；
- 哪些来自运行行为 / 代码推断；
- 哪些存在冲突或不确定性；
- 当前主要产品能力。

Human 查看 / 纠正后形成当前产品基线。

### 6.3 稳定原则

**工作区随着产品成熟而演进，不要求 Human 手工切换“需求模式 / 开发模式 / 运维模式”。**

---

## 7. Home、Product 与 Goal 的 Human 关系

### 7.1 Home

Home 的产品角色应是 **Human Attention Center**，而不是“最近打开的项目列表”或“聊天首页”。

跨 Workspace / Product 聚合：

- 需要 Human Decision；
- 等待产品验收；
- 高风险偏离；
- 真实 Blocker；
- 最近重要产品变化；
- Human 关心的进行中 Goal。

最近项目 / 最近打开可存在，但不应成为 Home 的核心价值。

### 7.2 Product Workspace

Product Workspace 是 Human 对某个长期产品的主工作空间，核心是：

**当前产品 + 当前变化 + 当前责任。**

### 7.3 Goal Focus

Goal 是 Product Workspace 内的阶段性聚焦对象。

Goal Focus 应围绕：

- 期望产品变化；
- 受影响能力；
- 产品兑现进度；
- 需求对齐；
- Decision / Risk；
- Delivery / Acceptance。

工程 task / PR / test / logs 属于向下展开的 Engineering Detail，不是 Goal 的 Human 默认主体。

---

## 8. Engineering Detail 的位置

HyAgent 不能假设所有 Human 都不懂技术，也不能强迫所有 Human 都看技术。

因此应采用渐进展开：

```text
Product Result
  ↓
Product Capability / Goal
  ↓
Requirement / Design
  ↓
Engineering Status
  ↓
Owner / Executor Work
  ↓
PR / Commit / Test / Log / Tool Evidence
```

技术用户可以一路下钻；非技术用户停留在上层也能完成产品判断。

Engineering Detail 不应污染默认产品视图，但必须完整可追溯。

---

## 9. “变化”比“通知”更重要

HyAgent 不应照搬传统协作软件的大量通知模式。

Human 真正需要的是：

**从上次真正查看以后，产品发生了哪些有意义的变化。**

变化应优先按产品语义聚合，例如：

- 新增一项产品能力；
- 某项能力验收通过；
- 某项需求被 Human 纠正；
- Goal Scope 发生变化；
- 某实现被发现与产品需求冲突；
- 一个关键风险被消除；
- 一个结果已经可交付。

不应主要表达：

- 新增 18 条 Agent 消息；
- 新增 7 个 commit；
- 关闭 12 个 task；
- 重试模型 3 次。

---

## 10. Product Workspace 的候选信息域

当前阶段先定义信息域，不固化成最终 Tab。

建议 Human-facing 核心信息域为：

1. **产品概览** — 当前产品是什么；
2. **产品能力** — 用户现在能做什么；
3. **Goal / 产品变化** — 当前正在改变什么；
4. **进度与对齐** — 离目标还有多远、是否走偏；
5. **Human Attention / 决策** — 什么需要 Human；
6. **交付与验收** — 什么已经可以交付；
7. **历史与追溯** — 为什么变成现在这样；
8. **工程详情** — 按需下钻到实现、Agent、代码与 Evidence。

最终 UI 可以合并、嵌套或按角色自适应，当前不把这 8 个信息域等同于 8 个固定页面。

---

## 11. 当前产品工作区的最小成功标准

若 Human 一段时间未打开某个产品，再次进入时，Product Workspace 应允许 Human 在不阅读历史聊天、不阅读工程日志的情况下较快恢复：

- 产品当前目的；
- 核心能力；
- 当前 Goal；
- 从上次以来的重要产品变化；
- 产品兑现程度；
- 需求是否仍对齐；
- 当前需要 Human 处理的事项；
- 已可交付 / 待验收结果。

如果必须通过问“现在做到哪了？”才能恢复上述信息，则 Product Workspace 尚未真正成立。

---

## 12. 与传统 IDE / GitHub / Agent Chat 的区别

### 传统 IDE

以文件、代码、调试和运行作为中心。

### GitHub / GitLab

以 Repository、Issue、PR、Pipeline 和团队开发流程作为中心。

### Agent Chat

以对话和当前会话上下文作为中心。

### HyAgent Product Workspace

应以：

**当前产品事实、当前 Goal、产品变化、真实进度、Human Authority 和产品交付结果**

作为中心。

代码、Git、PR、CI、Agent 对话都是实现这一目标的工程资源和 Evidence，而不是 Human-facing 产品模型本身。

---

## 13. 当前开放项

P0-1 已形成稳定的 Human-facing 信息模型，但以下内容需要在 Product Design 阶段继续确认：

1. Home / Product / Goal 三层的最终导航关系；
2. 产品能力如何以最适合不同产品类型的方式可视化；
3. Product Overview 默认信息密度；
4. Human Attention 的优先级与聚合方式；
5. “从上次查看以来”的语义变化摘要如何呈现；
6. 技术用户的 Engineering Detail 从哪里进入最自然；
7. Team / Enterprise 模式在同一 Product Workspace 中增加哪些共享与治理信息，而不破坏单机体验。

这些均为 Product Design / 二级需求细化问题，不需要进入技术架构。

---

## 14. P0-1 结论

Human-facing 当前产品工作区可以收敛为：

**以 Product 为中心，以 Capability 为语义中枢，以 Goal 表达当前变化，以 Product Progress + Alignment 表达真实进度，以 Human Attention 聚合 Authority 事项，以 Delivery / Acceptance 完成交付闭环，以 Traceability 保留完整来历，以 Engineering Detail 提供按需下钻。**

最重要的产品边界：

**HyAgent 不是一个“更强的 Agent 聊天窗口”；Human 应始终能够脱离聊天上下文直接理解当前产品。**

P0-1 当前判断：**READY FOR DERIVATION INTO TARGET PRODUCT REQUIREMENTS / PRODUCT DESIGN INPUT。**
