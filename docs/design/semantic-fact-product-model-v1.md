# Semantic Fact & Product Model Detailed Design V1

> 状态：ACTIVE / PRE-DETAILED-DESIGN-GATE  
> 上游：Architecture V2 — Semantic Fact & Product Model

---

## 1. 设计目标

建立 HyAgent 中“历史事实、当前有效产品意图、产品能力、Goal 变化”之间的稳定语义关系，保证：

- Human 原始需求历史不丢失；
- 当前产品事实始终清晰；
- 新旧表达不采用“最后一句话赢”；
- 实现不能反向静默定义产品需求；
- 单机 / Team Shared Truth 共用同一语义模型。

---

## 2. Fact Record 通用语义

所有长期语义事实逻辑上具有：

- stable identity；
- fact type；
- subject；
- scope；
- provenance；
- principal；
- occurred / recorded time；
- lifecycle state；
- relations；
- authority context；
- visibility / sharing classification。

物理字段名和序列化后置。

---

## 3. Requirement Evidence

### 3.1 Raw Requirement Evidence

Raw Evidence 表示“某个来源在某个时点实际表达 / 发生了什么”。

常见来源：

- Human 原话；
- 附件 / 图片 /会议记录；
- Issue / 邮件 / 评论；
- 运行行为；
- 测试结果；
- 现场反馈；
- 现有正式文档；
- 源码行为（只能作为实现 Evidence）。

Raw Evidence 原则：

- append-preserving；
- 不静默改写；
- 可纠正，但纠正产生新 Evidence + relation；
- Evidence 本身不等于 Current Requirement。

### 3.2 Evidence relation

至少支持这些语义关系：

- `supplements`：补充；
- `clarifies`：澄清；
- `narrows_scope`：范围收窄；
- `extends_scope`：范围扩展；
- `adds_exception`：增加例外；
- `corrects`：纠正；
- `rejects`：明确否定；
- `supersedes`：替代；
- `conflicts_with`：真实冲突；
- `confirms`：明确确认；
- `supports` / `contradicts`：非 Human 证据支持 / 反证。

这是一组产品语义关系，不规定最终存储枚举名称必须完全相同。

---

## 4. Requirements Analysis

Analysis 是 Owner-derived fact，不是 Raw Human Evidence。

Analysis 输出可以包括：

- 当前理解；
- ambiguity classification；
- conflict analysis；
- inferred scope；
- candidate requirement；
- affected capability；
- acceptance implication；
- confidence / unknown；
- required Human Authority。

新的 Analysis 可以 supersede 旧 Analysis，但旧分析作为历史仍可追溯。

---

## 5. Current Requirement

Current Requirement 是“截至当前，在给定 Scope 内有效的产品需求”。

它必须能回答：

- 当前要求是什么；
- 对哪个 Product / Capability / Scenario 有效；
- 来源是什么；
- 哪些 Evidence 被综合；
- 是否 Human-confirmed / inferred / policy-constrained；
- 是否存在 unresolved conflict；
- 谁拥有修改 Authority；
- 当前 acceptance expectation 是什么。

Current Requirement 不是简单指向最后一条 Evidence，而是 Requirement Resolution 的 materialized result。

---

## 6. Requirement Resolution

输入：

- related Raw Evidence；
- Evidence relations；
- Scope；
- temporal context；
- Authority context；
- Product baseline；
- accepted Decision / Policy。

输出：

- effective requirement；
- unresolved ambiguity；
- semantic conflict；
- provenance graph；
- Human decision need。

Resolution 规则：

1. explicit Human correction 优先于被纠正的旧表达，但旧表达保留；
2. scope-specific statement 只在对应 scope 内生效；
3. 无 Authority 的意见可以成为 Evidence / proposal，但不能直接改变 accepted shared truth；
4. implementation evidence 不具有产品需求 Authority；
5. Policy 可以约束实现 /数据/安全，但不能伪装成 Human 产品需求；
6. 两个都具有合法 Authority 且互斥的结论必须显式 conflict，而不是按时间排序覆盖。

---

## 7. Product Capability

Product Capability 是 Human-facing 当前产品语义中枢。

它至少关联：

- purpose；
- user / actor；
- scenarios；
- current behavior；
- constraints；
- Current Requirements；
- active Goals；
- Product Outcomes；
- delivery / acceptance state；
- provenance。

Capability 的 identity 要跨版本稳定；Goal 通常改变 Capability 的状态或行为，而不是每次创建一个新“功能名字”。

---

## 8. Product Constraint / Invariant

Constraint / Invariant 表示 Goal 实现时必须保持的产品边界，例如：

- 单机模式不能依赖 Team Server；
- 某兼容行为必须保持；
- 某数据不能出网；
- 重构不得改变用户可见行为。

Goal 设计必须显式关联受影响的 Constraint / Invariant，避免“完成新功能但破坏旧产品事实”。

---

## 9. Product Baseline

Baseline 是 current product truth 的可恢复版本化快照 / materialization。

逻辑内容：

- Product identity / purpose；
- actors / scenarios；
- Capability set；
- Requirement set；
- Constraints / Invariants；
- acceptance expectations；
- known unresolved items；
- effective Decisions / Policies；
- provenance references。

Baseline 更新只能来自受控产品语义变化，例如：

- Human correction；
- accepted Requirement change；
- accepted Goal delivery；
- accepted product Decision。

代码 commit 本身不能更新 Product Baseline。

---

## 10. Product Delta

Goal 的产品变化采用 Product Delta 表达，至少区分：

- capability added；
- capability behavior changed；
- capability removed；
- constraint added / changed / removed；
- scenario changed；
- acceptance expectation changed；
- no product behavior change（典型重构）；
- defect correction restoring intended behavior。

这样 Feature、Bug Fix、Refactor、Migration 可以共用 Goal 主干，又保持产品语义差异。

---

## 11. 产品形成阶段

产品从 0→1 时逻辑成熟度：

1. `IDEA_EXPLORATION`：只有模糊需求与 Evidence；
2. `PRODUCT_PROTOTYPE`：已能稳定说明 purpose/users/scenarios/outcomes/capabilities/boundaries；
3. `CURRENT_BASELINE`：已真实呈现给 Human 并完成必要纠正，可作为后续 Goal 输入。

这不是软件发布版本状态，而是“产品理解成熟度”。

---

## 12. Existing Product Reconstruction

从已有工程恢复 Product 时，每项事实必须标识来源性质：

- Human confirmed；
- formal documented；
- observed runtime behavior；
- test-defined behavior；
- code-inferred；
- HyAgent inferred；
- conflict；
- unknown。

代码推断不能自动升级为 Human confirmed requirement。

---

## 13. Current Truth 与 History

Human 默认查看：

- 当前有效 Product Baseline；
- 当前 Capability；
- active Goal / Delta；
- unresolved conflict / decision。

按需追溯：

`Capability → Current Requirement → Analysis → Raw Evidence → provenance source`

稳定原则：

> **上层干净展示当前事实，下层完整保留为什么变成现在这样。**

---

## 14. Shared Truth 兼容要求

Team 模式下，Local Product facts 若要进入 Shared Truth，必须通过 Semantic Change / Authority 机制。

Local-only Fact 可保留在 Workspace，本地可向 Team 共享：

- semantic summary；
- hash / reference；
- validation metadata；
- provenance pointer；

而不要求上传敏感 payload。

---

## 15. Projection Contract

任何 UI / Agent Context / Search / Dashboard 都必须注明自身属于 Projection。

Projection 生成输入必须可追到 canonical / derived facts，并满足：

- 可重建；
- 不拥有修改 Authority；
- 不通过 UI 本地状态制造新的事实真值；
- stale 时必须可被检测或明确标识。
