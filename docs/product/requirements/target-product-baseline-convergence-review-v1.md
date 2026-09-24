# HyAgent Target Product Baseline Convergence Review V1

> 状态：REWORK / SEMANTIC REVIEW PASS / MACHINE EVIDENCE PENDING  
> Baseline Manifest：`target-product-baseline-manifest-v3.json`  
> Human Evidence：`RE-HUM-009`、`RE-HUM-010`

## 1. Review 目的

检查长期 Target Product Requirements、Product Design、Product Learning 是否已经形成**一个受治理候选基线**，而不是三个互相漂移的文档集合。

本 Review 不把文档数量当问题本身。关键问题是：

- 是否只有一个 Baseline Authority；
- Extension 是否只是受控 Section，而不是第二套产品；
- 是否存在重复 Requirement 语义；
- Product Learning 是否与既有 Experience / Failure Signature 语义冲突；
- Provenance 是否足够区分 Human Accepted、ADS Accepted 和 Owner Candidate；
- Target Product Truth 是否仍与 Roadmap/Current Slice 分离；
- Architecture 是否仍保持 HOLD。

---

## 2. Baseline Authority

当前 Baseline Authority 统一绑定到：

`HYAGENT-TARGET-PRODUCT-V3-CANDIDATE`

由 `target-product-baseline-manifest-v3.json` 解析：

- Requirement Primary：`hyagent-product-requirements-v2.md`；
- Requirement Controlled Section：`target-product-learning-requirements-v1.md`；
- Product Design Primary：`hyagent-product-design-v3.md`；
- Product Design Controlled Section：`hyagent-product-design-v3-learning-extension.md`；
- Realization Profile：`product-realization-roadmap-v1.md`。

结论：**一个 candidate baseline，多个物理文档；不存在多个并列产品真值源。**

最终 Human Gate 前可以再做物理合并以改善可读性，但物理文件数量不再拥有 Authority。

---

## 3. Duplicate Semantics Review

### 3.1 PR-REQ-003 vs PR-LEARN-002

- `PR-REQ-003 Impact Reconciliation`：解决新 Evidence 到来后当前 Goal/Design/Work 如何重算影响；
- `PR-LEARN-002 Human Correction 是一级学习事件`：解决当前纠偏修完以后，是否还应进入 Failure Attribution / Learning Candidate。

不是重复。

边界：

`Current Goal Correctness != Reusable System Learning`

### 3.2 PR-CAP-003 vs PR-LEARN-004

- `PR-CAP-003`：定义 Experience lifecycle；
- `PR-LEARN-004`：把 Human Correction / self-hosting / real failure 纳入该 lifecycle，并明确单次事件不能自动 Promotion。

不是重复；后者补足 trigger 与 promotion guard。

### 3.3 PR-CAP-004 vs Learning Candidate Types

- `PR-CAP-004`：要求 Failure Signature / Validation Recipe 可复用；
- Product Learning：进一步区分 Failure Signature、Guard、Pattern、Validation Recipe、Experience 的职责。

不是重复；属于既有 capability semantic 的产品化深化。

### 3.4 PR-CAP-008 vs PR-LEARN-001

- `PR-CAP-008`：从真实 Goal 提炼 Experience Candidate；
- `PR-LEARN-001`：扩大为完整 Product Learning Loop，来源包括 Human Correction、REWORK、Failure、Success、Acceptance、dogfooding，并可反哺 Product/Governance/Domain。

存在包含关系，但不是重复。

建议长期收敛方式：保留 `PR-CAP-008` 为 Experience 专项，`PR-LEARN-001` 为跨资产 Product Learning 总体责任。

### 3.5 PR-PI-004 vs PR-LEARN-003

- `PR-PI-004`：Cross-project Knowledge 与 Project-specific Fact 分离；
- `PR-LEARN-003`：Learning Candidate 必须声明 PROJECT/SCENARIO/DOMAIN/PRODUCT/GOVERNANCE/ORGANIZATION scope。

相互支撑，不重复。

### 3.6 PR-ALIGN-* 与 RE-HUM-009

`PR-ALIGN-*` 不是重复保存 Human 原话，而是把这次纠偏抽象为未来产品能力：

- 识别 Semantic Layer / Time Horizon；
- Human Gate 前执行 Target-vs-Realization Guard。

Provenance 仍指向 `RE-HUM-009 + RE-HUM-010`，没有伪造独立 Human Decision。

---

## 4. Provenance Review

当前 Product Learning 相关对象分为：

### Human Accepted Direction

- `RE-HUM-010`：真实开发与沟通校对应反哺 HyAgent / ADS；
- 因此 `PR-LEARN-001` 与 `PR-LEARN-005` 可以标为 Accepted direction。

### Candidate Product Semantics

- `PR-LEARN-002/003/004`；
- `PR-ALIGN-001/002`；
- `FS-HORIZON-COLLAPSE-001`；
- `G-HORIZON-SEPARATION-001`；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`；
- `EXP-HYAGENT-SELF-001`。

这些虽然经过 Semantic Replay，但 machine evidence 未成立，因此不能自动 Promotion。

结论：**Accepted 与 Candidate 未混淆。**

---

## 5. Replay Coverage Review

当前 Guard 已 Replay：

1. HyAgent 长期产品需求 —— 防 Myopia；
2. Huayan 长期产品 vs frozen implementation task —— 同时防 Myopia / Over-expansion；
3. HyRemoteView 长期产品 vs G3 PoC —— 防把 PoC 当终态，同时保护 PoC scope；
4. Huayan current-version build hardening —— 防当前 Bug 被无限扩张；
5. frozen canonical contract implementation —— 防“为了未来更好”绕过当前 Accepted Contract。

这些场景覆盖：

- Product long-term；
- Project long-term vs Task；
- PoC；
- current bug；
- frozen implementation contract。

Semantic replay 当前未发现明显 false positive / false negative。

---

## 6. Target Product vs Realization Review

当前 Requirement Model 已明确分离：

- Product Importance；
- Target Horizon；
- Realization Maturity。

Product Learning 也遵守同样规则：

- Product Learning 是长期产品能力；
- Slice 0 只要求 Minimum；
- Cross-project / Organization Promotion 后置；
- Roadmap 不拥有删除或降级 Target Requirement 的 Authority。

结论：`FS-HORIZON-COLLAPSE-001` 当前没有在 Product Learning 自身设计中复发。

---

## 7. Architecture Contamination Review

当前新增内容只定义产品责任：

- Human Correction capture；
- Learning Candidate；
- Scope；
- Replay；
- Promotion；
- Guard 行为；
- user-facing placement。

没有决定：

- database；
- event bus；
- vector database；
- rule engine；
- workflow engine；
- LLM framework；
- storage topology；
- service decomposition。

结论：Internal Architecture 仍可从 Requirement/Product truth 后续反推，未被本轮 implementation convenience 污染。

---

## 8. 当前未闭合项

### P0-BLOCKED

Machine Validation 仍因 GitHub Actions Runner `steps=null` 阻塞（#34）。

因此不能给出 Overall PASS。

### P1 / 非阻塞于当前语义收敛

- Human Gate 前是否把 Controlled Section 物理拼入主 Markdown，只影响可读性，不改变 baseline Authority；
- 后续 Accepted Learning Asset 的 UI/UX 细节还需要 Detailed Product/UX Design；
- false-positive/false-negative 指标需要真实运行数据逐步建立。

---

## 9. ADS Gate 结论

`BASELINE AUTHORITY = PASS`

`DUPLICATE SEMANTICS REVIEW = PASS`

`PROVENANCE REVIEW = PASS`

`REPLAY COVERAGE = PASS`

`TARGET/REALIZATION SEPARATION = PASS`

`ARCHITECTURE CONTAMINATION = PASS`

`MACHINE VALIDATION = BLOCKED`

`OVERALL OWNER GATE = REWORK`

`HUMAN_DECISION = NOT REQUIRED`

`INTERNAL ARCHITECTURE = HOLD`

下一责任：继续更新 Human Joint Review Summary 和 Gate evidence；Runner 恢复后立即执行 deterministic validators。