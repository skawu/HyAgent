# HyAgent Goal Stewardship 与负责人交接

> 状态：Architecture Design V1 / P0 CANDIDATE  
> 目的：明确“完整 Goal 始终有人负责”在系统架构中的责任、事实、并发和交接语义，不绑定具体 Agent Runtime、Workflow Engine 或 Session 实现。

---

## 1. 为什么需要单独设计

HyAgent 最核心的产品承诺之一是：

> Human 不负责在多个执行者之间搬运信息和维持项目上下文；一个完整 Goal 始终有明确负责人持续理解、组织、审查并交付。

如果负责人只存在于某次对话或某个模型实例里，会出现：

- Session 结束后重新理解需求；
- 新模型不知道当前 Accepted Design；
- 多个“负责人”同时给 Executor 不一致指令；
- Review 责任不清；
- Human 被迫重新充当上下文中转；
- Owner 切换后 Authority 被静默放大或缩小。

因此需要稳定的 Goal Stewardship 语义。

---

## 2. 一个 Goal 默认只有一个 Accountable Stewardship

Architecture V1 采用：

> **一个 Goal 在同一时刻只有一个可解析的 Accountable Stewardship。**

这里的“一个”指责任归属，不等于只有一个 Agent 可以参与工作。

负责人可以调用：

- Requirement specialist；
- Architecture specialist；
- Coding Agent；
- Test/Validation Executor；
- Domain expert；
- Human engineer；
- 多个并行执行者。

但这些参与者不会因此自动获得完整 Goal 的 Owner responsibility。

这样可以避免：

- 多个 Owner 各自定义 Scope；
- 多个 Owner 各自做 Acceptance；
- Human 不知道最终该听谁；
- Executor 收到互相冲突的任务。

未来如果需要真正的多负责人协作，应通过明确的 Responsibility Partition / Delegation 表达，而不是允许多个平级 Accountable Owner 静默并存。

---

## 3. Stewardship 不是 Principal

需要区分：

- **Owner Responsibility**：对 Goal 的持续责任；
- **Owner Principal**：当前承担该责任的 Human / Agent / Service identity；
- **Owner Runtime Instance**：当前实际运行的一次进程、Session、模型调用或 Human 工作会话。

稳定关系：

`Goal → Owner Responsibility → Current Principal → Runtime Instance(s)`

Runtime Instance 可以变化，而 Responsibility 不自动变化。

---

## 4. Stewardship Assignment

一个有效的 Stewardship Assignment 至少表达：

```text
StewardshipAssignment
- goal_ref
- responsibility_type = ACCOUNTABLE_OWNER
- principal_ref
- authority_ref
- effective_from
- current = true/false
- predecessor_ref(optional)
- handoff_ref(optional)
```

这是概念模型，不是最终 Schema。

Assignment 解决的是：

- 当前谁负责；
- 其 Authority 从哪里来；
- 何时生效；
- 上一个负责人是谁；
- 是否通过正式 handoff 接管。

---

## 5. Owner Continuity Snapshot

负责人接管 Goal 时，不需要恢复上一实例的私有思维过程，但需要足够事实恢复责任。

最小 continuity set：

- Goal identity / intent；
- current Accepted Design Baseline；
- Human Acceptance expectations；
- active Decisions；
- current Engineering Solution；
- Work / Task graph；
- active Actions / Executions；
- latest Review / REWORK；
- risks / unknowns；
- current Slice / release target；
- current Authority；
- important Project Facts and freshness；
- selected Domain / Skill / Experience；
- next responsibility。

这些内容可以来自多个 fact owner，不要求复制成一份大 JSON。

Snapshot 的本质是：

> 某次 handoff / resume 时，系统能够解析“当前完整责任状态”。

---

## 6. 交接 Handoff

### 6.1 什么时候发生

例如：

- 模型 Provider 不可用；
- 当前 Agent Session 结束；
- Human 主动接管；
- 从 AI Owner 切换到 Human Owner；
- 从一个专业 Owner 实例切换到另一个；
- 团队成员职责调整；
- 系统升级/重启后重新激活。

### 6.2 Handoff 不是自由文本总结

Handoff 至少需要确认：

- outgoing responsibility；
- incoming principal；
- continuity facts are resolvable；
- current Design Baseline；
- open Decisions；
- active Actions；
- latest Review / REWORK；
- current Authority；
- next responsibility；
- stale/high-risk facts requiring refresh。

自然语言 summary 可以帮助 incoming Owner 理解，但不替代 durable facts。

### 6.3 原子性要求

对同一 Goal 的 Accountable Stewardship 交接必须避免出现：

- 两个 current Accountable Owner；
- 零 Owner 长时间无人负责；
- 新 Owner 已开始高风险 mutation，但旧 Authority 仍被认为 current。

因此 Handoff 需要具有原子或等价一致性语义：

`old current → handoff accepted → new current`

具体通过事务、compare-and-swap、version precondition 或其他机制实现，后续技术选型决定。

---

## 7. Owner Runtime 并发

一个 Accountable Stewardship 可以有多个运行实例参与，但它们不能各自独立改变 Owner facts。

### 7.1 允许的并发

例如：

- 一个实例做需求分析；
- 一个实例做代码研究；
- 一个实例做验证资料整理。

这些属于 delegated reasoning / sub-work。

### 7.2 必须受控的动作

以下通常需要 current-fact/version guard：

- Accept 新 Design Baseline；
- 改变 Goal Scope；
- 创建高影响 Decision；
- 发布互相冲突的 Work；
- Engineering Acceptance；
- Delivery 发布；
- Owner Handoff。

目标不是把 Owner 强制单线程，而是防止两个并行实例同时提交互相冲突的“当前事实”。

---

## 8. Human Owner 与 AI Owner 使用同一责任模型

Human Owner 不应该走一套绕过系统的旁路。

Human 作为 Owner 时，同样使用：

- current Design Baseline；
- Decision；
- Work；
- Review；
- Delivery；
- Handoff。

区别是 Human 可能拥有更高 Authority，且其判断来源类型不同。

这样 AI → Human → AI 的接管才不会丢失 Goal continuity。

---

## 9. Delegation 不等于 Handoff

### Delegation

Owner 仍然对 Goal 负责，只把某个 Work / Analysis / Execution 交给别人。

### Handoff

Accountable Stewardship 本身发生变化。

这两个概念不能混淆。

否则每次委派 Coding Agent 都会看起来像“Owner 换人”，破坏责任连续性。

---

## 10. Owner Authority 的变化

Handoff 不自动复制旧 Owner 的全部 Authority。

Incoming principal 的有效 Authority 应重新解析：

`Organization / Project Policy + Goal Assignment + Human Decision + Principal Capability/Permission`

例如：

- AI Owner 可以形成设计和组织 Task，但不能做 Human Product Acceptance；
- Human Owner 可以批准某个高风险产品 Decision；
- 某个 remote Owner runtime 没有本地源码读取 capability；
- 某个模型不允许接触敏感源码。

Responsibility 连续不等于 Authority 永远完全相同。

---

## 11. Handoff 前后的 Freshness

接管方不能机械信任所有旧 Snapshot。

需要按事实类别刷新：

- stable facts：通常无需重新读取；
- version-bound facts：确认版本仍 current；
- runtime-fresh facts：重新 readback；
- ephemeral telemetry：仅作为参考。

尤其在高风险 mutation 前，需要 fresh-read：

- current Design Baseline；
- active execution/action；
- current Authority；
- execution target state；
- Provider/device state（如果动作依赖）。

---

## 12. Failure / Recovery

### 12.1 Owner 实例突然消失

Goal Stewardship 本身不应丢失。

系统根据 current Assignment + durable facts 重新激活其他实例。

### 12.2 Handoff 一半失败

如果无法确定 current owner，相关高影响 Owner mutation fail-closed。

只读查看、Evidence 收集等低风险行为可以继续，具体按 Policy 判断。

### 12.3 incoming Owner 无法恢复足够上下文

不是让 Human 重新讲一遍全部需求。

系统应先指出缺失的 canonical facts / stale Project Facts，再只请求真正无法恢复且会影响决策的信息。

---

## 13. 对 Slice 0 的最小要求

Slice 0 不需要复杂 Owner cluster。

只需证明：

1. 一个 Goal 有明确 current Owner responsibility；
2. Owner facts 不依赖聊天 Session；
3. 应用重启后可以恢复；
4. 切换到另一个模型/Agent 后可以继续；
5. Human 可以接管再交回；
6. active Work / Review / Decision 不丢；
7. 不需要 Human 重复说明已经成为正式事实的内容。

---

## 14. Architecture Gate 结论

当前 Goal Stewardship / Handoff 设计结论：**PASS CANDIDATE**。

仍需在下一轮 Reference Case 中验证：

- 两个 Owner runtime 并行 proposal；
- Human Owner takeover；
- Owner 在 Provider outage 中 handoff；
- Owner handoff 时存在 active destructive Device Action；
- Team 模式跨机器 Owner handoff。

具体存储、事务、workflow、session manager 和 model runtime 继续 HOLD 到 Technology Selection。
