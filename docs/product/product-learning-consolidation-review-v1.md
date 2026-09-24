# HyAgent Product Learning 主基线收敛 Review V1

> 状态：**SEMANTIC CONSOLIDATION PASS / PHYSICAL CONSOLIDATION PASS / MACHINE VALIDATION BLOCKED**  
> 上游：`RE-HUM-009`、`RE-HUM-010`  
> Parent：#82 / #83  
> Internal Architecture：HOLD

---

## 1. Review 目标

本 Review 检查 Product Learning / Human Alignment 是否真正反哺 HyAgent，而不是形成一套旁路“复盘文档”；同时检查新 Requirement 是否与既有 Target Product Requirements 重复、冲突或错误扩大 Scope。

最终 current Review 对象：

- `hyagent-product-requirements-v2.md`；
- `hyagent-product-design-v3.md`；
- `product-realization-roadmap-v1.md`；
- `ads-hyagent-learning-loop-v1.md`；
- `human-alignment-guard-replay-v1.md`；
- `target-product-requirements-registry-v2.json`；
- `target-requirements-product-design-map-v2.json`。

Former controlled extensions：

- `target-product-learning-requirements-v1.md`；
- `hyagent-product-design-v3-learning-extension.md`。

二者已标记 `SUPERSEDED / PROVENANCE ONLY`，不再拥有 current Requirement / Product Design Authority。

---

## 2. Requirement 去重 Review

### PR-LEARN-001 vs PR-CAP-008

`PR-CAP-008` 关注 Experience 从真实结果持续增长。

`PR-LEARN-001` 新增的是更上游、更完整的学习触发面：Human Correction、REWORK、Failure、Success、Evidence、Acceptance，并要求验证后的资产可反哺 Product / Governance / Domain Capability / Project Practice。

结论：**互补，不重复。**

### PR-LEARN-002 vs PR-REQ-003

`PR-REQ-003` 规定新 Evidence 对当前 Goal 做 Impact Reconciliation。

`PR-LEARN-002` 规定高影响 Human Correction 在修复当前 Goal 之外，还必须判断是否形成 Failure Attribution / Learning Candidate。

结论：**当前 Goal 修复与跨 Goal 学习责任不同，不重复。**

### PR-LEARN-003 vs PR-PI-004 / PR-CAP-003

`PR-PI-004` 防止 cross-project knowledge 与 project-specific fact 混淆；`PR-CAP-003` 定义 Experience 生命周期。

`PR-LEARN-003` 新增 Promotion 前的显式适用 Scope：`PROJECT / SCENARIO / DOMAIN / PRODUCT / GOVERNANCE / ORGANIZATION`。

结论：**补充 Candidate 适用范围语义，不重复。**

### PR-LEARN-004 vs PR-CAP-003

`PR-CAP-003` 已规定 Candidate → Accepted 生命周期。

`PR-LEARN-004` 不重新发明生命周期，只补足 Promotion Contract：provenance、root cause、scope、counterexample、replay、validation、review authority。

结论：**保留，并已在主 PRD 中明确写成对 PR-CAP-003 的约束扩展。**

### PR-LEARN-005

HyAgent 自身开发持续 Dogfooding，此前长期需求中没有等价的明确产品责任。

结论：**新增有效长期 Requirement。**

### PR-ALIGN-001

既有 Current Understanding / Impact Reconciliation 没有稳定表达 `Authority × Semantic Layer × Time Horizon × Impact Scope` 的高影响输入分类。

结论：**新增有效 Guard requirement。**

### PR-ALIGN-002

既有 Requirement/Roadmap 分离规则保护 Target Requirement Truth，但没有要求 Gate 同时防止反向的 Over-expansion。

结论：**新增有效双向 Guard requirement。**

---

## 3. Product Design 去重 Review

Product Learning 与 Product Design V3 的关系：

- Section 8 Requirement & Design Workspace：已有 Evidence / Current Understanding / Design Baseline；Section 28 新增 Human Correction → Learning Candidate，不重复当前 Goal 设计职责；
- Section 12 Owner Review / REWORK：已有当前 Goal REWORK；Section 28 新增“当前 Goal 修复完成后是否值得形成可复用资产”；
- Section 15 Professional Capability：已有 Pattern / Failure Signature / Experience；Section 28 新增它们如何从真实事件形成、如何 Replay、何时 Promotion；
- Section 5 Home / Section 13 Decision Center：Learning 不新增独立主首页，只在真正需要 Human/Organization Authority 的 Promotion 时进入 Decision；
- Local/Team/Enterprise：Learning 作用域从 Project 逐步扩展到跨项目和 Organization，不改变核心用户心智。

结论：**Product Learning 是现有产品闭环缺失的一段“真实实践 → 受治理能力增长”，不是新的平行产品。**

---

## 4. Scope Review

本轮学习没有引入以下错误扩张：

- 没有把每个 Human 输入变成学习资产；
- 没有要求 Human 填 Alignment 分类表；
- 没有让简单 Bug 自动升级为长期产品重构；
- 没有允许 HyAgent 自动修改自身规则并立即生效；
- 没有把 Dogfooding 特例自动推广给所有 Project；
- 没有解锁 Architecture / Technology / Implementation。

Replay 已覆盖 Target Product 与 bounded current task 两端，当前 semantic evidence 同时防 Myopia 和 Over-expansion。

---

## 5. Provenance Review

Product Learning current provenance 链已经收敛为：

`RE-HUM-010 → 主 PRD PR-LEARN-* / PR-ALIGN-* → 主 Product Design Section 28 → Replay → Review`

本次具体 Failure 资产：

`RE-HUM-009 + RE-HUM-010 → FS-HORIZON-COLLAPSE-001 → G-HORIZON-SEPARATION-001 → P-TARGET-FIRST-REALIZATION-SECOND-001 → EXP-HYAGENT-SELF-001`

当前没有把 Owner inference 伪装为 Human-confirmed fact。

其中：

- Product Learning 作为长期产品方向：有 Human Authority；
- 具体 Guard / Pattern：仍为 VALIDATED CANDIDATE；
- Promotion：继续 HOLD，等待 machine evidence + 对应 Authority。

---

## 6. Traceability Review

`target-requirements-product-design-map-v2.json` 已直接映射单一主基线：

- `PR-LEARN` → Product Design V3 `Product Learning / Human Alignment` → Slice 0/1/2/3+；
- `PR-ALIGN` → Product Design V3 `Product Learning / Human Alignment / Human Intent Alignment Guard` → Slice 0/1。

Registry 当前 `canonical_extensions = []`；Requirement 与 Product Design extensions 均已退出 current Authority。

长期 Requirement Truth 与 Roadmap sequencing 仍保持分离。

Internal Architecture 仍没有获得 Authority，不允许根据这些 Candidate 提前冻结技术机制。

---

## 7. 文档物理收敛结果

此前 REWORK 中间态：

`主 PRD + controlled learning requirement extension`

`Product Design V3 + controlled learning design extension`

已经终止。

当前单一 Candidate Baseline：

`hyagent-product-requirements-v2.md`

`hyagent-product-design-v3.md`

`product-realization-roadmap-v1.md`

已完成：

1. `PR-LEARN-* / PR-ALIGN-*` 合并回主 Target PRD；
2. Learning / Alignment 产品行为合并回 Product Design 主文档；
3. extension 文件标记 `SUPERSEDED / PROVENANCE ONLY`；
4. registry/map 恢复单一 canonical 主来源；
5. long-term validator 已改为直接验证收敛后的主基线。

因此：

> **Main Baseline Physical Consolidation = PASS**

仍不能写 Overall PASS，因为 validator 尚未在可用 Runner 中真正执行。

---

## 8. ADS Gate 结论

- Requirement semantic duplication：**PASS**；
- Product semantic duplication：**PASS**；
- Provenance：**PASS**；
- Traceability：**PASS FOR CANDIDATE BASELINE**；
- Myopia/Over-expansion Replay：**PASS**；
- Main Baseline Physical Consolidation：**PASS**；
- Machine Validation：**BLOCKED BY #34**；
- Guard / Pattern Promotion：**HOLD**；
- Overall Owner Gate：**REWORK**；
- Human Decision：**NOT REQUIRED**；
- Internal Architecture：**HOLD**。

下一责任不再是继续扩展 Product Learning，而是：Runner 恢复后执行两个 deterministic validators，保存 machine evidence，然后对当前单一主 Requirements / Product Design / Roadmap 做最终 Owner Semantic Review。