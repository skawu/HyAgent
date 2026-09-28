# HyAgent Detailed Design V1

> 状态：**ACTIVE / PRE-DETAILED-DESIGN-GATE**  
> 上游：Accepted Target Product Requirements V3 / Product Design V4 / Internal Architecture V2  
> Technology Selection：HOLD  
> Implementation WBS：HOLD

---

## 1. 设计目标

Detailed Design V1 负责回答：

> **Architecture V2 的九个责任域，怎样通过稳定对象、状态、关系和契约协同，既支撑单机完整交付，又能平滑扩展到 Team / Enterprise，而不让某种具体技术实现成为产品语义。**

本阶段稳定“语义接口”，不稳定“技术 API”。

---

## 2. 稳定对象体系

### 2.1 Human-facing 主对象

```text
Workspace
└─ Product
   ├─ Current Product Baseline
   ├─ Product Capability / Constraint / Acceptance Expectation
   └─ Goal
      ├─ Product Outcome
      └─ Engineering Work
```

### 2.2 治理与运行对象

```text
Requirement Evidence
Requirements Analysis
Current Requirement
Decision
Responsibility Assignment
Work Package
Authorized Action
Execution
Result
Evidence
Validation Claim
Engineering Acceptance
Delivery
Human Product Acceptance
Semantic Change
Authority Grant
Development Capability
Model Qualification
Experience
Policy
```

这些对象的身份必须独立于文件名、UI 页面、聊天 Session、Git Commit、Agent Instance 和具体数据库主键实现。

---

## 3. 稳定身份与引用原则

所有长期事实对象都需要稳定逻辑身份。

最小逻辑要求：

- `id`：对象稳定身份；
- `type`：对象语义类型；
- `scope`：Workspace / Product / Goal / Team / Enterprise 等生效范围；
- `subject`：该事实描述谁 / 什么；
- `provenance`：来源；
- `created_by`：Human / Agent / Service Principal；
- `created_at`：发生时间；
- `lifecycle`：当前生命周期；
- `relations`：与其他事实对象的显式关系；
- `authority_context`：若事实需要 Authority，其 Authority 来源；
- `visibility`：Local-only / Shared / Enterprise 等可见范围。

具体字段编码、ID 算法、文件或数据库结构后置。

---

## 4. Fact 与 Projection 分离

### 4.1 Canonical / authoritative facts

包括但不限于：

- Raw Requirement Evidence；
- accepted Current Requirement；
- Product Capability / Constraint；
- Goal / Outcome；
- Decision；
- Authority Grant；
- Engineering Acceptance；
- Human Product Acceptance；
- Accepted Experience / Capability / Policy。

### 4.2 Derived analysis

包括：

- Requirements Analysis；
- risk assessment；
- inferred product understanding；
- capability applicability assessment；
- model qualification assessment。

Derived Analysis 可被更高质量的新分析 supersede，但必须保持 provenance。

### 4.3 Projection / cache

包括：

- Product Workspace 卡片；
- Home Attention item；
- Progress 摘要；
- Agent Context；
- Search index；
- Web dashboard；
- since-last-visit digest。

Projection 必须可从事实重建，不拥有产品 Authority。

---

## 5. 跨域关系主链

```text
Raw Human Evidence
   ↓ analysis / clarify / supersede / conflict
Current Requirement
   ↓ realizes
Product Capability / Constraint
   ↓ changed_by
Goal
   ↓ requires
Product Outcome
   ↓ delivered_by
Work Package
   ↓ authorizes
Authorized Action
   ↓ executed_as
Execution
   ↓ produces
Result + Evidence
   ↓ supports
Validation Claim
   ↓ reviewed_by
Engineering Acceptance
   ↓ packages
Delivery
   ↓ accepted_by
Human Product Acceptance
   ↓ updates
Current Product Baseline
   ↓ may_generate
Experience Candidate
```

任何中间工程对象都不能跳过这条主链，直接把“执行成功”升级成“产品完成”。

---

## 6. Product Baseline 语义

Current Product Baseline 是“截至当前，Human 与 HyAgent 共同认可产品是什么”的 materialized semantic state。

Baseline 至少包含：

- Product purpose；
- target users / actors；
- key scenarios；
- Product Capabilities；
- important constraints；
- accepted product behaviors；
- acceptance expectations；
- known risks / unresolved ambiguity；
- provenance / traceability to Requirement Evidence。

Baseline 不是冻结 PRD，也不是代码快照。

产品变化通过 Goal + accepted Product Delta 更新 Baseline；历史 Baseline 与变化来源必须可追溯。

---

## 7. Goal 设计原则

Goal 不是任务容器，而是产品阶段变化。

一个 Goal 至少必须有：

- `intent`：为什么做；
- `from_state`：当前产品状态；
- `target_state`：期望产品状态；
- `affected_capabilities`；
- `outcomes`；
- `preserved_invariants`：必须保持不变的行为；
- `constraints`；
- `acceptance_expectations`；
- `stewardship`：HyAgent 持续负责人责任；
- `alignment_state`；
- `delivery_state`。

Work、Agent、PR、测试等都属于 Goal 的实现和 Evidence，不定义 Goal 本身。

---

## 8. Authority 与 Capability 正交

任何 Principal 的两类属性必须独立：

- **Capability**：能不能完成某件工作；
- **Authority**：有没有权改变某类事实、批准某类动作或验收某类结果。

因此必须允许：

- 高能力 Agent 无产品 Scope Authority；
- Product Authority Human 不具备源码修改 Capability；
- Reviewer 只有特定 Review Authority；
- Executor 可执行授权 Action，但不能扩大 Goal Scope；
- Enterprise Policy Authority 高于局部 Experience 建议。

---

## 9. Scope 层级

Detailed Design 统一使用以下逻辑 Scope：

```text
Local / Workspace
Product
Goal
Team
Enterprise
HyAgent Official
```

这些是语义作用域，不要求对应独立服务器、数据库或目录。

Capability、Experience、Policy、Authority、Evidence visibility 都必须显式声明适用 Scope，防止局部事实错误泛化。

---

## 10. Human Attention Contract

系统只有在以下类型事件发生时，才应主动提升给 Human：

- 需要 Human Authority 的产品范围 / 重要行为 / 风险 / 安全 / 合规决策；
- 不同合法解释会显著改变产品结果；
- Goal 真实 Blocked 且内部没有合法恢复路径；
- Delivery 已达到需要 Human Product Acceptance 的条件；
- 重要 Shared Truth conflict 需要有 Authority 的 Human 处理；
- Capability / Model 不足使交付可信度无法维持。

普通 Executor 完成、Review REWORK、换模型、重试、重新拆 Work 等不应把 Human 变成“继续按钮”。

---

## 11. Desktop / Team / Enterprise 边界

### Desktop

持有并执行：

- local Workspace facts；
- Product / Goal projection；
- Goal Delivery Runtime；
- Owner / Executor orchestration；
- model/context/tool access；
- source / build / test / device / deployment execution；
- Evidence capture；
- local Experience；
- optional collaboration sync。

### Team / Enterprise Collaboration Plane

持有并治理：

- Shared Semantic Truth；
- membership / Authority；
- semantic changes / conflicts；
- team review / decisions；
- shared capability / experience；
- enterprise policy / model / data governance；
- audit；
- web projection。

不默认持有或执行：

- 成员完整源码；
- 成员本地 secret；
- 本地设备操作；
- Coding Agent 对成员 Workspace 的直接 mutation。

---

## 12. 未来 Execution Node 接入原则

如果未来增加 CI Agent / Device Farm / Remote Runner：

- 它是独立 Execution Principal；
- 必须通过 Authorized Action / Work Contract 接入；
- 必须遵守 Authority / data / credential / Evidence 规则；
- Result 必须回到 Goal / Evidence / Review 主链；
- 不改变 Team Server 的协作治理职责；
- 不改变 Desktop-first 产品心智。

---

## 13. Technology Selection 输入约束

后续技术选型至少必须满足：

1. local-first Workspace 能独立成立；
2. canonical facts 与 projection 可分离；
3. stable identity 不依赖物理文件名；
4. append-preserving Evidence 与可演进 current truth 同时成立；
5. Product / Goal / Outcome / Acceptance 可独立建模；
6. local-only payload 与 shared semantic metadata 可分离；
7. Agent / Model / Provider 可替换；
8. side-effect Action 可授权、审计、重试与隔离；
9. Team semantic conflict 不退化为文件文本冲突；
10. Capability / Experience / Policy 可按 Scope 治理；
11. 单机不要求 Team Server；
12. Team/Enterprise 不把 Desktop 变成薄客户端。

---

## 14. 当前 Detailed Design 分解

- `semantic-fact-product-model-v1.md`
- `goal-delivery-ads-runtime-v1.md`
- `capability-model-execution-v1.md`
- `collaboration-authority-v1.md`
- `evidence-acceptance-learning-v1.md`

这些文档共同构成 Detailed Design V1，不允许其中任何一份单独改变 Accepted Product / Architecture Baseline。
