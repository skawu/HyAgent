# HyAgent Product Requirements 长周期 REWORK 影响协调 V1

> 顶层 Gate：**REWORK**  
> Human Evidence：`RE-HUM-009`  
> Internal Architecture：HOLD  
> Technology / Detailed Design / WBS：HOLD

---

## 1. Human Correction

Human 明确指出：

> 产品需求设计应按照长远发展规划，而不是只局限于眼前。

这不是一条局部补充，而是对当前 Requirement Baseline 建模方式的纠正。

当前 V1 Requirement Set 虽然覆盖了大量长期方向，但其 metadata、Priority、Slice、Human Gate 和 Review 组织仍明显受 `Slice 0 / 当前能否实现` 影响，导致三个系统性问题：

1. **长期产品需求与近期交付范围混在一起。**
2. **P1/P2 容易被误读成“长期不重要”，而不是“重要但较晚实现”。**
3. **Human Gate 过度围绕当前 Desktop/Local/Slice 0 兑现，而没有先审目标产品终态。**

因此此前 Owner Gate `PASS` 被 Human 正式推翻为 `REWORK`。

---

## 2. Root Cause

问题不是 Requirement 数量不够，而是 Requirement Model 把三个不同概念压在同一个 `priority + slice` 字段中：

- **Product Importance**：这个能力对 HyAgent 最终产品有多重要；
- **Target Horizon**：它属于长期终态、规模化能力还是基础不变量；
- **Realization Sequence**：在哪一个 Slice / Release 开始实现或达到什么成熟度。

这三者必须拆开。

例如：

- Team / Enterprise 不一定是当前 Slice，但它对长期产品边界非常重要；
- Professional Capability Marketplace/治理不一定近期实现，但 Domain/Skill/Experience 的长期产品模型不能因此缺失；
- Distributed/Remote Execution 可能后置，但核心 Execution semantic 必须从一开始允许演进；
- Desktop-first 是正式入口，但长期产品不能只按“一台本机 + 一个用户”建模。

---

## 3. REWORK 范围

### 3.1 Product Requirements

从“当前版本需求集合”重构为两层：

#### A. Target Product Requirements

回答：

> HyAgent 在长期目标状态下必须成为什么、必须支持哪些用户/组织/工程场景、必须保持哪些不变量？

Target Requirement 不因为当前不实现就被降级或删除。

#### B. Realization Profile / Roadmap

回答：

> 这些长期 Requirement 在 Slice 0、Slice 1、Slice 2、Slice 3+ 分别兑现到什么程度？

Roadmap 不改变 Requirement Truth，只改变实现顺序和成熟度。

### 3.2 Product Design V2

Product Design 需要拆清：

- **Target Product Model**：长期完整产品；
- **Current Product Slice**：近期先交付什么；
- **Evolution Rules**：从 Local 到 Team/Enterprise、从单 Executor 到分布式、从内置 Skill 到专业能力生态时，哪些核心心智和对象不变。

### 3.3 Traceability

追溯链改为：

`Requirement Evidence → Target Product Requirement → Product Design → Realization Profile → Architecture Obligation → Detailed Design → Implementation → Validation/Evidence → Acceptance`

其中 `Realization Profile` 是计划层，不拥有修改 Target Requirement 的 Authority。

### 3.4 Human Gate

Human 不再主要判断“26 条当前 P0 Candidate 是否同意”。

下一次 Human Gate 应回答：

> 这套长期 Target Product Requirements 和 Product Design，是否就是未来希望 HyAgent 最终成为的产品？

然后再单独判断首个产品 Slice 是否合理。

---

## 4. 受影响事实

### 必须 REWORK

- `docs/product/hyagent-product-requirements-v1.md`
- machine-readable Requirement Registry V1
- Requirement priority/slice schema
- Human Joint Review Summary V1
- Requirements ↔ Product Design consistency review
- requirements baseline manifest
- deterministic validator rules

### 需要重新审查

- `docs/product/hyagent-product-design-v2.md`
- Local / Team / Enterprise 边界
- Professional Capability 章节
- Project Onboarding 长期形态
- Multi-project / Multi-goal / Multi-executor / Cross-project reuse
- Enterprise / organization / identity / governance
- ecosystem / provider / plugin / tool integration
- Knowledge / Experience growth model
- remote/distributed execution
- collaboration / handoff / shared facts

### 暂不修改

以下已 Accepted 的产品/治理语义继续有效：

- Goal-first；
- Human / Owner / Executor；
- Human 不做普通调度；
- Design Baseline；
- Goal != Task != Execution；
- Authority != Capability；
- Result != Acceptance；
- Machine PASS != Semantic PASS；
- Evidence / Review / REWORK；
- Human Decision 稀缺；
- Delivery 回到真实结果；
- Engineering Acceptance / Human Product Acceptance；
- Owner Continuity；
- Provider-neutral / Model-neutral；
- Desktop-first 正式用户入口。

---

## 5. 新 Requirement Model

每条长期 Requirement 至少具有：

- `id`
- `title`
- `statement`
- `rationale / user value`
- `state`: ACCEPTED / CANDIDATE / SUPERSEDED / REJECTED
- `product_importance`: CORE / STRATEGIC / EXTENSION
- `target_horizon`: FOUNDATIONAL / PLATFORM / SCALE / ECOSYSTEM
- `provenance`
- `target_acceptance`
- `invariants`
- `product_design_refs`

阶段计划独立记录：

- `first_realization_slice`
- `slice_maturity`: NONE / MINIMUM / USABLE / COMPLETE
- `validation_plan`

`product_importance` 不等于 `first_realization_slice`。

---

## 6. 长期 Target Product 必须覆盖的责任域

下一版 PRD 至少系统覆盖：

1. Product Strategy / Value；
2. User Roles / Organization Roles；
3. Desktop Experience；
4. Project / Portfolio / Multi-project；
5. Goal / Program / Long-running work；
6. Requirement / Design / Decision；
7. Engineering Execution；
8. Evidence / Review / Delivery / Acceptance；
9. Owner Continuity / Handoff；
10. Human/Agent/CI/Device/Remote Executor；
11. Project Intelligence；
12. Domain / Scenario / Skill / Pattern / Recipe / Failure Signature / Experience；
13. Professional Capability lifecycle / distribution / compatibility；
14. Local / Team / Enterprise；
15. Collaboration / shared facts / permissions；
16. Security / Privacy / local-only / enterprise policy；
17. Provider / Model / Tool / Plugin ecosystem；
18. Offline / degraded operation；
19. Remote / distributed execution；
20. Audit / provenance / compliance；
21. Extensibility / APIs / automation / integration；
22. Observability / operations；
23. Portability / migration / backup / recovery；
24. Product evolution / backward compatibility；
25. Experience accumulation and cross-project reuse。

这些领域进入 Target Requirements，不代表 Slice 0 全部实现。

---

## 7. ADS Task Admission

当前允许：

- 重构 Product Requirements 为长期 Target Baseline；
- 重构 Product Design 的 Target vs Slice 表达；
- 建 Roadmap / Realization Profile；
- 重做 Requirement Registry / validator；
- 重新做 semantic review / traceability review。

当前禁止：

- Internal Architecture；
- Technology Selection；
- Technical Detailed Design；
- Implementation WBS；
- 因已有 architecture draft 而锁定 requirement；
- 因当前实现成本而删除长期 requirement。

---

## 8. REWORK Exit Criteria

下一次 Owner Gate 前必须满足：

1. Target Requirement 与 Release/Slice 计划完全分离；
2. 长期产品责任域覆盖完整；
3. 每条核心 Target Requirement 有 provenance / target acceptance；
4. Product Design 明确 Target Product Model 与 staged realization；
5. Roadmap 不反向修改 Product Requirement；
6. deterministic validator 能检查 Target Requirement contract 和 realization mapping；
7. Owner Semantic Review 不再围绕“Slice 0 是否够用”，而围绕“终态产品是否完整、一致、可演进”；
8. Human Review Summary 只呈现真正的长期产品取舍。

满足后顶层结果只能是 `PASS / REWORK / HUMAN_DECISION`。
