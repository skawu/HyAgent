# HyAgent Product Learning Integration Plan V1

> 状态：ACTIVE / REWORK SUBTASK / MAIN BASELINE CONSOLIDATED  
> Parent：#82 / #83  
> 目标：把 self-hosting 学习资产正式并入长期 Target Product Requirements / Product Design，而不是形成旁路文档。

## 已完成

1. `RE-HUM-010` durable evidence；
2. Failure Signature / Guard / Pattern / Experience Candidate；
3. ADS Human Alignment Guard Candidate；
4. Product Learning Requirement Candidates；
5. 五类 semantic replay；
6. Replay Owner Semantic Review：PASS；
7. Product Learning Requirements 进入 Target Requirement Candidate baseline；
8. Product Learning 产品行为进入 Product Design V3 Candidate baseline；
9. traceability 增加 `PR-LEARN-* / PR-ALIGN-*`；
10. deterministic replay fixtures + validator 已落库；
11. GitHub Actions workflow 已接入两个 validator；
12. duplicate semantics / provenance / traceability Review：PASS；
13. `PR-LEARN-* / PR-ALIGN-*` 已物理收敛到 `hyagent-product-requirements-v2.md`；
14. Product Learning / Human Alignment 已物理收敛到 `hyagent-product-design-v3.md`；
15. former requirement/design extensions 已标记 `SUPERSEDED / PROVENANCE ONLY`；
16. Requirement Registry / Product Design Map 已恢复 single canonical main source；
17. `validate_long_term_product_requirements.py` 已切换为验证收敛后的单一主基线；
18. Human Joint Review Summary 已更新，能够解释“本轮开发如何让 HyAgent 自身进化”。

## 当前主基线

- Target Requirements：`docs/product/hyagent-product-requirements-v2.md`；
- Target Product Design：`docs/product/hyagent-product-design-v3.md`；
- Realization：`docs/product/product-realization-roadmap-v1.md`；
- Registry：`docs/product/requirements/target-product-requirements-registry-v2.json`；
- Traceability：`docs/product/requirements/target-requirements-product-design-map-v2.json`。

Former extensions：

- `target-product-learning-requirements-v1.md`：SUPERSEDED / provenance only；
- `hyagent-product-design-v3-learning-extension.md`：SUPERSEDED / provenance only。

## 当前学习资产

- `FS-HORIZON-COLLAPSE-001`：VALIDATED CANDIDATE；
- `G-HORIZON-SEPARATION-001`：VALIDATED CANDIDATE / PROMOTION READY AFTER MACHINE EVIDENCE；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`：VALIDATED CANDIDATE / PROMOTION READY AFTER MACHINE EVIDENCE；
- `EXP-HYAGENT-SELF-001`：VALIDATED CANDIDATE。

## 当前 Gate

- Semantic Replay：PASS；
- Duplicate / Provenance / Traceability Review：PASS；
- Main Baseline Consolidation：PASS；
- Deterministic Validation：BLOCKED BY GitHub Actions Runner (#34)；
- Promotion：HOLD；
- Overall Owner Gate：REWORK；
- Human Decision：NOT REQUIRED；
- Internal Architecture：HOLD。

最新可确认 GitHub Actions 仍表现为 job 在任何 step 前失败，`steps=null`。因此不能将 Semantic PASS 写成 Machine PASS。

## Runner 恢复后的唯一关键路径

1. 执行 `validate_long_term_product_requirements.py`；
2. 执行 `validate_human_alignment_guard_replays.py`；
3. 保存 machine validation evidence；
4. 对收敛后的主 PRD / Product Design / Roadmap 做最终 Owner Semantic Review；
5. machine + semantic 均 PASS 后，进入 Guard/Pattern Promotion Gate；
6. 更新 Human Joint Review Summary 为正式 Human Review Candidate；
7. 再提交 Human Long-term Product Gate。

## Exit Criteria

- Human Correction 不再只停留在聊天/复盘；
- Product Learning requirements 已进入 canonical long-term baseline；
- `FS-HORIZON-COLLAPSE-001` 有跨项目 replay evidence；
- Guard 同时避免 Myopia 与 Over-expansion；
- 单一主 PRD / Product Design 已恢复；
- machine validation 与 semantic review 均有正式 Evidence；
- 后续 Human Gate 能明确看到“本次开发如何让 HyAgent 本身变得更好”。
