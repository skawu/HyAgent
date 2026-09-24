# HyAgent Product Design Documents

> 当前阶段：**LONG-TERM PRODUCT REWORK**  
> Human Gate：**REWORK**  
> Internal Architecture / Technology / Detailed Design / WBS：**HOLD**

## 当前主基线

HyAgent 当前正式上游按以下顺序阅读：

1. **Requirement Evidence**  
   `docs/product/requirements/requirement-evidence-ledger-v1.md`
2. **Target Product Requirements V2**  
   `docs/product/hyagent-product-requirements-v2.md`
3. **Target Product Design V3**  
   `docs/product/hyagent-product-design-v3.md`
4. **Product Realization Roadmap V1**  
   `docs/product/product-realization-roadmap-v1.md`
5. **Requirements ↔ Product ↔ Realization Traceability**  
   `docs/product/requirements/target-requirements-product-design-map-v2.json`

核心事实链：

`Requirement Evidence → Target Product Requirements → Target Product Design → Realization Profile → Internal Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

Architecture 目前没有解锁。

---

## 本轮 Human Correction

### RE-HUM-009

长期 Product Requirements / Product Design 不能被当前 Slice、当前实现难度或当前代码边界反向定义。

### RE-HUM-010

HyAgent / ADS 必须从自身开发、Human 沟通纠偏和真实 REWORK 中逐步进化；当前问题修正后，还要把可复用学习反哺后续 Goal。

---

## Product Learning / Self-hosting

Product Learning 已经物理收敛进主 PRD 与 Product Design，不再依赖平行 extension 作为 current fact source。

当前关键资产：

- `docs/product/ads-hyagent-learning-loop-v1.md`
- `docs/product/product-learning-review-v1.md`
- `docs/product/product-learning-consolidation-review-v1.md`
- `docs/product/hyagent-self-hosting-learning-candidates-v1.md`
- `docs/product/requirements/ads-human-alignment-guard-v1.md`
- `docs/product/requirements/human-alignment-guard-replay-v1.md`
- `docs/product/requirements/human-alignment-guard-replay-fixtures-v1.json`
- `docs/product/requirements/product-learning-integration-plan-v1.md`

当前经过 semantic replay 的 Candidate：

- `FS-HORIZON-COLLAPSE-001`；
- `G-HORIZON-SEPARATION-001`；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`；
- `EXP-HYAGENT-SELF-001`。

它们仍然是 Candidate，不因为一次自研经验自动 Promotion。

---

## 当前 Human Review 状态

`docs/product/human-requirements-product-joint-review-summary-v1.md`

目前该文档是 **REWORK 状态说明**，不是 Human PASS 请求。

Human Long-term Product Gate 前仍需：

1. deterministic validators 真正运行并保存 machine evidence；
2. 收敛后的主 PRD / Product Design / Roadmap 做最终 Owner Semantic Review；
3. Guard / Pattern 按 Authority 完成 Promotion Gate（若满足）；
4. 更新 Joint Review Summary 为 Human Review Candidate。

---

## 当前 Validation 阻塞

GitHub Actions Runner 当前仍在 workflow step 启动前失败（`steps=null`），见 #34。

因此必须保持：

`Machine Validation != Semantic Review`

当前 semantic review / replay 成立，不代表 Overall Owner Gate PASS。

---

## Supporting Product Documents

以下文档用于深化主基线，不拥有独立的产品定义 Authority：

- Desktop / Workbench / Usage：`hyagent-desktop-*`、`workspace-*`、`user-*`；
- Requirement / Design Method：`requirement-*`；
- Owner / Delivery：`hyagent-owner-capability.md`、`delivery-and-human-acceptance.md`；
- Domain / Capability：`domain-solution-model.md`；
- Team / Enterprise：`long-term-team-enterprise-product-detail-v1.md`；
- Reference / Validation：`reference-*`、`long-term-product-reference-cases-v1.md`、`product-design-validation-*`；
- ADS Heritage：`ads-heritage-and-hyagent-absorption.md`、`ads-core-object-semantic-mapping.md`。

旧版本若已标记 `SUPERSEDED`，只能用于历史与 provenance，不能继续驱动 current Requirement / Product / Architecture。

---

## 当前 Gate

- Target Product Requirements：**REWORK / CANDIDATE**；
- Target Product Design：**REWORK / CANDIDATE**；
- Product Learning Semantic Replay：**PASS**；
- Main Baseline Consolidation：**PASS**；
- Deterministic Validation：**BLOCKED BY #34**；
- Overall Owner Gate：**REWORK**；
- Human Decision：**NOT REQUIRED**；
- Internal Architecture：**HOLD**。
