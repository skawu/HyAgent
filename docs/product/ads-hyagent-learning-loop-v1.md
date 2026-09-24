# ADS × HyAgent Product Learning Loop V1

> 状态：**CANDIDATE / SELF-HOSTING REWORK INPUT**  
> Human Evidence：`RE-HUM-010`  
> 目的：把 HyAgent 自身开发、Human 沟通纠偏、REWORK、真实失败和真实成功，持续转化为 ADS 治理改进与 HyAgent 产品能力，而不是只修当前文档。

---

## 1. 为什么需要这一层

本轮产品需求设计暴露了一个具有代表性的失败：

Human 的长期产品意图并没有改变，但 Owner 在收敛 Requirement 时，把 `当前 Slice / 当前实现顺序` 与 `长期 Target Product Requirement` 混在一起，导致 Human 必须再次纠偏：

> 产品需求设计按照长远发展规划，不是只局限于眼前。

如果处理方式只是：

`Human 指出问题 → 修改 PRD → 继续`

那么 ADS 与 HyAgent 并没有真正进化，下一个 Project / Goal 仍可能重复出现同类问题。

正确闭环应是：

`Human Correction / Failure → Failure Classification → Root Cause → Guard / Pattern Candidate → Replay → Validation → Accepted Experience → ADS/HyAgent 更新 → 后续 Goal 自动受益`

---

# 2. 本次失败的正式归因

## 2.1 Failure Signature Candidate

`FS-HORIZON-COLLAPSE-001`

名称：**目标产品层与当前实现层坍缩（Target–Realization Horizon Collapse）**

### 可观察现象

- Human 讨论的是“最终产品应该是什么”；
- Owner 文档大量使用当前 Slice、近期版本、当前开发能力来决定 Requirement importance；
- Team / Enterprise / Ecosystem / Distributed Execution 等长期能力因当前不实现而被降级或省略；
- Human 必须提醒“不要只看眼前”；
- Roadmap 事实反向污染 Requirement Truth。

### 根因

不是单纯“理解错一句话”，而是缺少**语义层级与时间视界分离机制**：

- Target Product Truth；
- Current Product Slice；
- Current Task Scope；
- Implementation Constraint。

这些层次在人类自然语言中经常同时出现；如果 Owner 没有显式建模，就容易用“眼前可实现性”替代“长期产品真值”。

### 当前归因

- Primary：`Owner / Design Failure`；
- Secondary：`System / Governance Failure`；
- 非 Human Failure；
- 非 Executor Failure。

原因：Owner 应该发现这种层级污染，但 ADS 当前没有足够强的前置 Guard 去稳定阻止。

---

# 3. ADS 后续怎样避免同类问题

ADS 需要增加一层 **Human Intent Alignment Guard**。它不是新的复杂流程，而是在 Requirement / Product / Architecture 类工作进入稳定 Baseline 或 Human Gate 前，强制检查几个高价值问题。

## 3.1 每个高影响 Human 输入必须先分类

至少记录四个维度：

### A. Authority Type

- `CORRECTION`：Human 在纠正当前系统理解；
- `DECISION`：Human 在做产品/范围/风险取舍；
- `REQUIREMENT`：Human 在提出必须满足的目标；
- `PREFERENCE`：偏好，可被更高事实覆盖；
- `EXAMPLE`：例子，不能自动泛化；
- `QUESTION`：探索，不自动产生 Requirement。

### B. Semantic Layer

- `VISION`；
- `TARGET_PRODUCT`；
- `PRODUCT_SLICE / RELEASE`；
- `ARCHITECTURE`；
- `DETAILED_DESIGN`；
- `TASK / EXECUTION`；
- `EVIDENCE / REVIEW`。

### C. Time Horizon

- `LONG_TERM_TARGET`；
- `CURRENT_STAGE`；
- `CURRENT_TASK`；
- `TEMPORARY_CONSTRAINT`。

### D. Impact Scope

- 当前 Artifact；
- 当前 Goal；
- 当前 Project；
- Product-wide；
- ADS Governance-wide；
- Domain / Organization-wide。

这四个维度不要求 Human 填表，由 Owner / 系统自动判断；只有存在真正高影响歧义时才询问 Human。

---

## 3.2 默认规则：产品级输入使用 Target-first

当 Human 讨论：

- 产品愿景；
- 产品需求；
- 用户工作方式；
- 产品形态；
- 长期架构边界；

而没有明确限定“只设计 MVP / 当前 Release”时，ADS 的默认解释必须是：

> **先定义 Target Product Truth，再独立定义当前 Realization。**

禁止默认：

`当前实现困难 → Requirement 不重要`

禁止默认：

`Slice 0 不做 → Target Product 不需要`

---

## 3.3 Human Gate 前增加 Target-vs-Realization Guard

在 Requirement/Product/Architecture Human Gate 前，Owner 必须回答：

1. 如果当前实现成本为零，我们仍会这样定义目标产品吗？
2. 有哪些能力仅因为“当前做不到”而从 Target Product 中消失？
3. 哪些 `Priority` 实际表达的是 implementation order，而不是 product importance？
4. Roadmap 是否正在拥有修改 Requirement Truth 的隐性 Authority？
5. 当前设计从 Local 扩到 Team/Enterprise 时，会不会推翻核心语义？
6. 是否把示例场景、宣传片、现有代码、Provider 能力误当成产品上限？
7. 是否存在 Human 之前已经说过、但当前 Baseline 没有体现的长期意图？

其中任意一项回答“是”，Gate 不得 PASS。

---

## 3.4 Correction 不能只关闭当前 REWORK

Human 发生高影响 Correction 后，ADS 必须自动触发：

`Correction Evidence → Impact Reconciliation → Failure Attribution → Failure Signature Candidate → Guard Candidate → Replay Candidate`

也就是说，本次修完文档还不算真正闭环。

只有同类错误在后续 Replay 中能够被 Guard 提前发现，才算治理能力有所进化。

---

# 4. HyAgent 产品怎样避免同类问题

ADS 解决治理规则；HyAgent 需要把它产品化，不能依赖 Owner“记得这次教训”。

## 4.1 Requirement / Design Workspace 增加“语义视界”

Human 不需要看到复杂标签，但 Owner Workspace 应能解析：

- 这条输入是长期产品要求，还是当前 Release 约束；
- 是 Human Correction，还是 Owner inference；
- 是 Target Requirement，还是 Realization Profile；
- 当前新输入会 supersede 哪些旧结论。

对于 Human 可见界面，可以使用自然语言提示：

> 这条要求影响长期产品定义，而不只是当前版本。

或：

> 当前实现计划与长期产品目标存在偏差，正在重新协调。

---

## 4.2 建立 Product Learning Candidate

HyAgent 在以下事件发生后，应有能力提出 Learning Candidate：

- Human REWORK / Correction；
- Owner Review 发现系统性设计错误；
- Executor 反复出现同一失败；
- CI / Device / Runtime 产生高价值 Failure Pattern；
- Human Reject Delivery；
- 一个 Pattern 在多个 Goal 中反复成功；
- Project / Provider / Model 迁移暴露系统假设；
- HyAgent 自身 dogfooding 暴露产品缺口。

Candidate 至少包含：

```text
LearningCandidate
- trigger_evidence
- failure_or_success_signature
- affected_layer
- root_cause
- proposed_guard_or_pattern
- scope
- counterexamples
- replay_cases
- validation_result
- promotion_state
- provenance
```

这只是产品语义，不是当前技术 Schema。

---

## 4.3 Learning Scope 防止错误泛化

任何经验先判断作用域：

- `PROJECT`：只对当前 Project 成立；
- `DOMAIN`：对某个技术/业务领域成立；
- `SCENARIO`：只在某类工程场景成立；
- `PRODUCT`：属于 HyAgent 产品工作方式；
- `GOVERNANCE`：属于 ADS 通用治理；
- `ORGANIZATION`：属于特定组织策略。

例如本次问题不是 Huayan/HyRemoteView 特例，而是 Requirement/Product Design 的通用 `GOVERNANCE + PRODUCT` Failure Candidate。

---

## 4.4 单次成功/失败不能自动晋升

稳定规则继续沿用：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

Human Correction 发生一次，可以：

- 立即形成 Evidence；
- 立即触发当前 Impact Reconciliation；
- 立即形成 Failure Signature Candidate；

但不能仅凭一次事件就自动把一个通用规则变成 Accepted Experience。

Promotion 需要至少满足：

- root cause 清楚；
- guard/pattern 可执行；
- 有正反例；
- 对多个历史/真实场景 replay；
- 不与更高 Authority 冲突；
- 有明确适用范围；
- 通过 Owner Review；
- 高影响治理规则必要时进入 Human/Organization Acceptance。

---

# 5. 本次经验怎样反哺 HyAgent

这次不能只留下“以后需求要看长远”一句话。

正式 Candidate 资产应该是：

### Failure Signature

`FS-HORIZON-COLLAPSE-001`

识别 Requirement Truth 被当前 Slice / implementation convenience 污染。

### Guard Candidate

`G-HORIZON-SEPARATION-001`

在 Requirement/Product Human Gate 前执行 Target Product vs Realization Separation Review。

### Pattern Candidate

`P-TARGET-FIRST-REALIZATION-SECOND-001`

处理长期产品设计时先建立完整 Target Model，再建立独立 Realization Profile。

### Experience Candidate

`EXP-HYAGENT-SELF-001`

HyAgent 自身开发证明：只强调“垂直 Slice、从简单到复杂”而没有同时保护完整 Target Product Model，会造成短期实现边界污染长期产品需求。

这四类资产不能全部混成一条“经验”。它们承担不同责任。

---

# 6. Self-hosting：HyAgent 开发本身就是训练场，但不是自动真理

HyAgent 项目后续每次出现以下情况，都应作为 self-hosting evidence：

- Human 产品纠偏；
- ADS Gate 发现流程缺陷；
- Artifact 漂移；
- Candidate 被误写成 Accepted；
- Architecture 反向污染 Requirement；
- 工具/Provider/CI 失败暴露运行问题；
- 用户态原型与产品设计不一致；
- 宣传资产暴露产品价值表达问题；
- 长时间推进中 Owner continuity 失效。

但 dogfooding 只能产生高价值 Evidence，不能让 HyAgent 自己的特殊情况自动成为所有用户项目的规则。

因此：

> **Self-hosting Evidence 很重要，Promotion 仍需 Scope + Replay + Validation。**

---

# 7. 后续 ADS 的标准学习闭环

```text
Real Goal / Human Interaction
        ↓
Evidence / Correction / Failure / Success
        ↓
Current Goal Impact Reconciliation
        ↓
Failure Attribution
        ↓
Learning Candidate
        ↓
Failure Signature / Guard / Pattern / Experience Candidate
        ↓
Replay on historical + different scenarios
        ↓
Validation / Counterexample Review
        ↓
PASS / REWORK / HUMAN_DECISION
        ↓
Accepted scoped asset
        ↓
ADS Rule / HyAgent Product / Domain Capability update
        ↓
Future Goal automatically benefits
```

这条闭环必须区别两个层次：

### 当前 Goal 修复

目标是尽快把当前错误修正确。

### 系统学习

目标是降低同类错误未来再次到达 Human 的概率。

当前 Goal 修好了，不代表系统已经学会。

---

# 8. 如何判断“真的进化了”

未来不能用“又新增了一篇经验文档”证明进化。

至少观察：

- 同类 Failure Signature 是否再次发生；
- 是 Owner 自己在 Gate 前发现，还是仍由 Human 发现；
- Human Correction 到全部受影响 Artifact 的传播是否完整；
- Guard 的 false positive / false negative；
- Candidate 经验在不同 Project/Scenario replay 是否成立；
- 同类 REWORK 的 Human interruption 是否下降；
- 已 Accepted Pattern 是否长期仍有效，还是需要 deprecated/superseded。

最关键的指标是：

> **同类错误从“Human 发现”逐步前移到“Owner/系统在提交 Human 前发现”。**

---

# 9. 对当前 HyAgent REWORK 的影响

当前长期 Product Requirements / Product Design REWORK 继续执行，但新增一项退出条件：

> 不能只修正 `RE-HUM-009` 的长期产品范围，还必须证明 `RE-HUM-009` 已经形成可复用的 Failure Signature / Guard / Experience Candidate，并进入后续 replay 机制。

Internal Architecture 继续 HOLD。

本文件当前是 Candidate，不因为一次 Human Correction 就自动成为完整 Accepted 治理规范；但 `RE-HUM-010` 已明确要求“开发实践需要逐步反哺 HyAgent”，因此**Self-evolution / Product Learning Loop 本身属于长期产品需求方向**。