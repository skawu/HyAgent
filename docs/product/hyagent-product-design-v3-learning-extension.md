# HyAgent Product Design V3 — Product Learning Extension

> 状态：REWORK / CONTROLLED DESIGN EXTENSION  
> 上游：`target-product-learning-requirements-v1.md`  
> 主产品设计：`hyagent-product-design-v3.md`  
> 说明：本文件补齐 Product Learning / Human Alignment。最终 Human Gate 前应并入 Product Design V3 主文档，避免长期形成两套产品设计。

---

## 1. 产品目的

HyAgent 不能只在一次 Goal 中把问题做对，还要能够从真实开发、Human Correction、REWORK、Failure、Success 和 Acceptance 中逐步形成更好的工程方法。

产品目标不是“自动修改自己”，而是：

> **把真实工程实践转化为受治理、可验证、可淘汰、可复用的专业经验。**

---

## 2. Product Learning 不等于 Memory

Memory 解决“系统记得什么”。

Product Learning 解决：

- 哪些真实事件值得提炼；
- 根因是什么；
- 是否可跨场景复用；
- 应形成 Failure Signature、Guard、Pattern、Recipe 还是 Experience；
- 经过哪些 Replay / Validation 才能 Promotion；
- 后续 Goal 什么时候应该自动应用。

因此：

`Chat History != Learning`

`一次成功 != Accepted Experience`

`一次失败 != Global Rule`

---

## 3. Human Correction 的产品行为

当 Human 明确说：

- “你理解错了”；
- “不是这个方向”；
- “不要局限当前版本”；
- “这个结果不符合原始需求”；

产品首先完成当前 Goal 的 Impact Reconciliation。

如果属于高影响 Correction，后台同时形成 Learning Candidate Proposal：

```text
Correction Evidence
      ↓
Current Goal Impact Reconciliation
      ↓
Failure Attribution
      ↓
Learning Candidate
      ↓
Scope / Counterexample / Replay
      ↓
Validation / Review
      ↓
Accepted scoped asset
```

Human 默认不需要额外填写“经验表单”。

---

## 4. Alignment Guard

Requirement、Product、Architecture 等高影响工作进入 Baseline / Human Gate 前，Owner Workspace 应静默执行 Alignment Guard。

Guard 至少判断：

- Human 当前在讨论哪个 Semantic Layer；
- 当前输入属于长期目标还是当前任务；
- 当前实现约束有没有反向污染 Target Product；
- 长期考虑有没有错误扩大当前 bounded task；
- Human 之前的 Correction 是否已经传播到受影响 Artifact。

只有不同解释会改变产品价值、范围、风险或 Acceptance 时才找 Human。

Human-facing 表达应是自然语言，例如：

> “当前实现计划与长期产品目标存在冲突，已进入 REWORK。”

而不是要求 Human 手工维护复杂标签。

---

## 5. Learning Candidate 类型

Product Learning 至少区分：

### Failure Signature

回答“怎样识别这类问题”。

### Guard

回答“怎样在 Gate 前阻止同类错误”。

### Pattern

回答“正确设计/治理方式是什么”。

### Validation Recipe

回答“怎样重复证明这类结论成立”。

### Experience

保存一次或多次真实工程实践形成的可复用结论与适用边界。

这些对象互相关联，但不能混成一个“经验文本”。

---

## 6. Scope

Candidate 必须有明确作用域：

- PROJECT；
- SCENARIO；
- DOMAIN；
- PRODUCT；
- GOVERNANCE；
- ORGANIZATION。

系统需要防止两种错误：

- 过度泛化：单项目特殊情况变成全局规则；
- 过度局部化：跨项目通用 Pattern 永远困在单个聊天或 Issue 中。

---

## 7. Promotion

长期产品采用：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

允许 `REJECTED`。

Promotion 至少检查：

- provenance；
- root cause；
- scope；
- counterexample；
- historical/real replay；
- deterministic validation（适用时）；
- semantic review；
- Authority。

Promotion 不要求 Human 逐条操作；只有产品/治理/组织级高影响规则需要相应 Authority。

---

## 8. Product Learning 在 Desktop 中的位置

Product Learning 不新增一个抢占主工作流的大首页。

普通用户仍围绕：

`Project → Goal → Design → Engineering → Decision → Delivery`

Learning 主要出现在：

- Goal Review 中的“可复用经验候选”；
- Capability Center；
- Project/Organization Failure Signature；
- Owner 的 Gate Guard；
- Domain Maintainer 的 Promotion Queue。

只有需要 Human/Organization 判断的高影响 Promotion 才进入 Decision Center。

---

## 9. Self-hosting

HyAgent 自身开发必须使用同一 Product Learning Loop。

典型 self-hosting evidence：

- Human 产品纠偏；
- Candidate 被误写成 Accepted；
- Architecture 反向污染 Requirement；
- Provider/CI 故障暴露治理缺口；
- 原型与正式产品事实漂移；
- Owner continuity 失效；
- 宣传/表达暴露产品价值不清。

Dogfooding 只产生 Evidence/Candidate，不自动成为所有用户项目的规则。

---

## 10. 本次真实实例

当前 HyAgent 项目已形成：

- `FS-HORIZON-COLLAPSE-001`；
- `G-HORIZON-SEPARATION-001`；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`；
- `EXP-HYAGENT-SELF-001`。

它们已完成 HyAgent / Huayan / HyRemoteView / current-task 语义 Replay，但在 machine evidence 恢复前仍保持 Candidate。

---

## 11. Realization 方向

### Slice 0

Minimum：

- Human Correction durable capture；
- Impact Reconciliation；
- Learning Candidate proposal；
- Project-level Failure Signature / Experience Candidate；
- Candidate 不自动 Promotion。

### Slice 1

Usable：

- Project 内 Replay；
- Owner Gate Guard；
- Candidate Queue；
- Team Review / Promotion。

### Slice 2

Usable / Repeatable：

- Cross-project replay；
- Domain / Scenario scope；
- Capability package integration；
- Validation Recipe；
- Accepted Pattern / Failure Signature 复用。

### Slice 3+

Scale-ready：

- Organization-level governance；
- private capability / experience；
- organization promotion policy；
- audit / retirement / compatibility；
- product/governance learning metrics。

Roadmap 只决定成熟顺序，不改变 Product Learning 是长期产品能力这一事实。

---

## 12. 成功指标

Product Learning 是否有效，不看“生成多少经验文档”，而看：

- 同类错误是否更早被 Owner/Guard 发现；
- Human 重复纠偏次数是否下降；
- Correction 是否完整传播到受影响 Artifact；
- Guard 的 false positive / false negative；
- Candidate 是否经过跨场景 Replay；
- Accepted Pattern 在后续 Goal 中是否真实生效；
- 失效经验是否能被 Deprecated / Superseded。

最重要的长期指标：

> **同类错误从 Human 在 Gate 后发现，逐步前移到 Owner/系统在提交 Human 前发现。**
