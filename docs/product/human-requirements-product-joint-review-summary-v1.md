# HyAgent Requirements + Product Design Human Joint Review Summary V1

> 当前状态：**REWORK / NOT YET SUBMITTED FOR HUMAN PASS**  
> Human Evidence：`RE-HUM-009`、`RE-HUM-010`  
> Internal Architecture：HOLD

---

## 1. Human 已经明确的两次关键纠正

### RE-HUM-009 — 需求与产品必须面向长期目标

Human 明确：

> 产品需求设计按照长远发展规划，不是只局限于眼前。

因此当前正式模型已经从“当前 Slice 能做什么”调整为：

`Target Product Truth → 独立 Realization Roadmap`

当前实现顺序、实现难度、已有代码、Provider 能力不能反向决定长期 Requirement Truth。

### RE-HUM-010 — 开发过程必须反哺 ADS / HyAgent

Human 进一步明确：

> HyAgent/ADS 必须从自身开发、沟通校对和真实 REWORK 中逐步进化，并反哺 HyAgent，而不是只修当前问题。

因此本轮不能以“PRD 修改正确”结束，还必须证明同类错误未来能够更早被 Owner/系统发现。

---

## 2. 当前长期目标产品

当前 Target Product 仍保持以下核心定义：

> **HyAgent 是持续对完整软件工程 Goal 负责的 Desktop-first 智能工程工作台，并从 Local 逐步演进到 Team、Enterprise 与专业工程能力平台。**

用户核心心智：

`Project → Goal → Design → Engineering → Decision → Delivery`

长期扩展：

`Portfolio / Program / Organization / Capability / Policy / Audit / Remote Execution / Integration`

这些扩展不能推翻普通用户的核心工作方式。

当前单一正式 Candidate 主基线：

- `docs/product/hyagent-product-requirements-v2.md`
- `docs/product/hyagent-product-design-v3.md`
- `docs/product/product-realization-roadmap-v1.md`

Requirement Registry 与 Product Design Mapping 也已恢复 single canonical source，不再依赖 Product Learning extension 作为 current fact source。

当前仍为 REWORK/CANDIDATE，不是 Human Accepted Baseline。

---

## 3. 本轮 Self-hosting 真正让 HyAgent 增加了什么

本轮不是只得到一句“以后注意长期规划”，而是形成了新的 Product Learning 能力方向。

### Failure Signature

`FS-HORIZON-COLLAPSE-001`

识别 Target Product Truth 被 Current Slice / Task / Implementation Constraint 污染。

### Guard

`G-HORIZON-SEPARATION-001`

在 Requirement / Product / Architecture Gate 前同时检查：

- 当前实现是否错误缩小长期目标；
- 长期考虑是否错误扩大明确 bounded task。

### Pattern

`P-TARGET-FIRST-REALIZATION-SECOND-001`

产品级工作默认先定义完整 Target Product，再独立定义 Realization。

### Experience Candidate

`EXP-HYAGENT-SELF-001`

HyAgent 自身开发证明：只有“从简单到复杂、垂直 Slice”而没有 Target Product protection，会让实现边界污染长期产品需求。

---

## 4. Product Learning 已进入长期产品 Candidate

`PR-LEARN-*` 与 `PR-ALIGN-*` 已经**物理合入主 PRD**，不再停留在 parallel extension：

- `PR-LEARN-*`：真实开发/使用、Human Correction、Dogfooding、Learning Scope、Promotion；
- `PR-ALIGN-*`：高影响输入的 Semantic Layer / Time Horizon / Impact Scope 判断，以及 Target-vs-Realization Guard。

对应产品行为也已经**物理合入 Product Design V3 Section 28**。

Former extension 文件已经标记 `SUPERSEDED / PROVENANCE ONLY`。

产品行为不是“自动修改自己”，而是：

`Human Correction / Failure / Success → Impact Reconciliation → Learning Candidate → Scope → Replay / Validation → Review → Accepted scoped asset → Future Goal reuse`

单次失败/成功不会自动成为全局规则。

---

## 5. Replay Evidence

Alignment Guard 已在五类不同场景做 semantic replay：

1. HyAgent 长期 Product Requirements；
2. Huayan 长期产品目标 vs frozen current implementation；
3. HyRemoteView 长期产品 vs bounded G3 PoC；
4. 当前版本 build-system hardening；
5. frozen contract 下的 current implementation。

当前结论：

- 未发现明显 Myopia false negative；
- 未发现明显 Over-expansion false positive；
- 没有制造不必要 Human Decision。

因此 Guard / Pattern 已达到 **VALIDATED CANDIDATE**，但尚未 Promotion。

---

## 6. 主基线一致性与收敛 Review

`product-learning-consolidation-review-v1.md` 已完成 Requirement / Product / Provenance / Traceability 去重和物理收敛检查。

结论：

- Product Learning 不与 `PR-REQ-003`、`PR-CAP-003/008` 重复，而是补齐“当前 Goal 修复 → 跨 Goal 学习”的缺口；
- Alignment Guard 补齐 Semantic Layer / Time Horizon 判断；
- Learning 不新增第二套首页或平行产品；
- Product Learning Requirement 已进入主 PRD；
- Product Learning 产品行为已进入主 Product Design；
- former extensions 已退出 current Authority；
- Registry / Mapping / Validator 已切回 single-source baseline；
- Architecture / Technology / WBS 继续 HOLD。

因此：

> **Main Baseline Physical Consolidation = PASS**

---

## 7. 为什么现在还不能再次请求 Human PASS

ADS 要求：

`Machine Validation != Semantic Review`

当前 semantic replay、duplicate review、provenance、traceability 和主基线物理收敛都已成立；但是 GitHub Actions Runner 仍然在任何 step 前失败，最新可确认症状仍为 `steps=null`。

因此当前：

- Semantic Review：PASS；
- Learning Replay：PASS；
- Duplicate / Provenance / Traceability：PASS；
- Main Baseline Consolidation：PASS；
- Machine Validation：BLOCKED BY #34；
- Guard/Pattern Promotion：HOLD；
- Overall Owner Gate：REWORK；
- Human Decision：NOT REQUIRED；
- Internal Architecture：HOLD。

---

## 8. 下一次提交 Human 时应该看到什么

下一次 Human Gate 不再只问“这份 PRD 是否通过”。

应该同时展示四个对象：

1. **最终 HyAgent 长期 Target Product**：最终要成为什么；
2. **Realization Roadmap**：从简单到复杂怎么实现，但不反向改变目标；
3. **Requirement → Product → Architecture obligation 的事实追溯**；
4. **本轮开发怎样让 HyAgent 自身进化**：什么失败被识别、什么 Guard 被验证、未来如何让同类错误更早被系统发现。

只有 machine evidence 与最终 Owner Semantic Review 都成立后，才重新请求 Human Long-term Product Gate。