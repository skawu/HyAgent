# HyAgent Product Learning Integration Plan V1

> 状态：ACTIVE / REWORK SUBTASK  
> Parent：#82 / #83  
> 目标：把 self-hosting 学习资产正式并入长期 Target Product Requirements / Product Design，而不是形成旁路文档。

## 已完成

1. `RE-HUM-010` durable evidence；
2. Failure Signature / Guard / Pattern / Experience Candidate；
3. ADS Human Alignment Guard Candidate；
4. Product Learning Requirement Candidates；
5. 五类 semantic replay；
6. Replay Owner Semantic Review：PASS；
7. Product Learning Requirements 已作为受控 canonical extension 纳入 Target Requirement Registry；
8. Product Design V3 已增加受控 Product Learning extension；
9. traceability 已增加 `PR-LEARN-* / PR-ALIGN-*`；
10. deterministic replay fixtures + validator 已落库；
11. GitHub Actions workflow 已接入两个 validator；
12. 旧 `product-learning-requirement-candidates-v1.md` 已标记 superseded，避免双 current source。

## 当前资产

- `docs/product/requirements/human-alignment-guard-replay-v1.md`
- `docs/product/requirements/human-alignment-guard-replay-fixtures-v1.json`
- `docs/product/product-learning-replay-review-v1.md`
- `docs/product/requirements/target-product-learning-requirements-v1.md`
- `docs/product/hyagent-product-design-v3-learning-extension.md`
- `tools/requirements/validate_human_alignment_guard_replays.py`

## 当前状态

- `FS-HORIZON-COLLAPSE-001`：VALIDATED CANDIDATE；
- `G-HORIZON-SEPARATION-001`：VALIDATED CANDIDATE / PROMOTION READY AFTER MACHINE EVIDENCE；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`：VALIDATED CANDIDATE / PROMOTION READY AFTER MACHINE EVIDENCE；
- `EXP-HYAGENT-SELF-001`：VALIDATED CANDIDATE；
- Semantic Replay：PASS；
- Canonical Candidate Integration：PASS；
- Deterministic Validation：BLOCKED BY GitHub Actions Runner；
- Promotion：HOLD；
- Internal Architecture：HOLD。

最新 workflow run `35941466428` 的 validate job `107450034381` 仍在 runner step 之前失败，`steps=null`，与 #34 已记录基础设施症状一致。

## 下一步

当前唯一仍可继续的非 Runner 工作：

1. Human Gate 前把受控 extension 合并回 PRD/Product Design 主文档，避免长期多主基线；
2. 再做一次主基线 duplicate semantics / provenance / traceability Review；
3. 更新 Human Joint Review Summary，明确本轮 self-hosting 让 HyAgent 新增的长期产品能力；
4. 保持所有 Guard/Pattern 为 scoped Candidate，不提前 Promotion。

Runner 恢复后：

1. 执行 `validate_long_term_product_requirements.py`；
2. 执行 `validate_human_alignment_guard_replays.py`；
3. 保存 machine validation evidence；
4. 再做最终 Owner Semantic Review；
5. machine + semantic 均 PASS 后，才进入 Promotion / Human Long-term Product Gate。

## Exit Criteria

- Human Correction 不再只停留在聊天/复盘；
- Product Learning requirements 已进入 canonical long-term baseline；
- `FS-HORIZON-COLLAPSE-001` 有跨项目 replay evidence；
- Guard 同时避免 Myopia 与 Over-expansion；
- machine validation 与 semantic review 均有正式 Evidence；
- 最终 Product Requirements / Product Design 文档在 Human Gate 前重新收敛成清晰主基线；
- 后续 Human Gate 能明确看到“本次开发如何让 HyAgent 本身变得更好”。
