# HyAgent Product Requirements Deterministic Validation Report V1

> Validation Gate：**PASS**  
> 顶层 Owner Gate：**PENDING SEMANTIC REVIEW**  
> Requirements Baseline：`HYREQ-V1-CANDIDATE-2026-09-23`  
> Manifest：`requirements-baseline-manifest-v1.json`  
> Validator：`tools/requirements/validate_product_requirements.py`

## 1. 本次验证范围

本次只验证 ADS REWORK 中要求的确定性事实，不代替 Owner Semantic Review，也不代替 Human Requirements/Product Acceptance。

验证对象：

- Human PRD：`hyagent-product-requirements-v1.md`；
- Requirement Evidence Ledger；
- machine-readable Requirement Registry；
- Product Design V2 mapping；
- exact Git blob baseline binding；
- stale detection；
- P0 Requirement Contract completeness。

## 2. 结果

| Check | Result |
| --- | ---: |
| duplicate requirement ID | 0 |
| missing P0 provenance | 0 |
| missing P0 lifecycle | 0 |
| missing P0 acceptance | 0 |
| invalid priority | 0 |
| unmapped P0 requirement | 0 |
| unknown provenance ref | 0 |
| registry ID missing in PRD | 0 |
| PRD Requirement missing in registry | 0 |
| stale mapping / baseline binding | 0 |

Machine Validation 结论：**PASS**。

## 3. Requirement Set 当前事实

- Requirement 总数：97；
- P0：83；
- 全部 `ACCEPTED`：60；
- 全部 `CANDIDATE`：37；
- P0 `ACCEPTED`：57；
- P0 `CANDIDATE`：26。

这里故意保留 26 条 P0 Candidate，而不是为了让校验“全绿”把它们错误晋升 Accepted。

这些 Candidate 主要来自 Desktop-first 决策后的 Owner 综合，例如：目标用户/JTBD 的部分细化、Local Background Runtime、Local no-central-server、Desktop-native 工程工作面、Workspace/Crash Recovery、Team/Enterprise 语义连续性等。

它们已经具备：

- stable `PR-*` ID；
- canonical P0 priority；
- explicit `CANDIDATE` lifecycle；
- exact `RE-*` provenance；
- acceptance semantic；
- Slice applicability；
- Product Design mapping。

因此它们现在是**可提交 Human 判断的 Candidate Requirement**，但仍不是 Accepted Requirement。

## 4. Priority normalization

此前 PRD 中存在混合优先级表达，本轮 machine registry 做了 canonical normalization：

- `PR-FORM-006`：P0 只表示 Desktop core native integration；高级多窗口能力由 `PR-UX-004=P1` 承担；
- `PR-UX-005`：P0 只表示 Project/Goal/context restore；高级 layout restore 后置；
- `PR-CAP-001`：P1；Slice 0 只保留最小兼容，不将完整 capability resolver 伪装成 P0；
- `PR-LTE-005`：P2；Enterprise extension 不进入 Slice 0/1 admission。

Machine registry 是当前 canonical metadata；PRD 继续作为 Human-readable narrative。后续 Human Gate 通过后，再统一整理 PRD 表述，避免人为阅读时出现混合 priority。

## 5. Baseline / stale detection

`requirements-baseline-manifest-v1.json` 绑定：

- PRD blob；
- Product Design V2 blob；
- Human traceability blob；
- Evidence Ledger；
- Registry Index + 10 个 Registry Part；
- Product Design Mapping；
- Validator。

任何绑定文件内容变化后，其 Git blob SHA 会变化；Validator 将 `stale_mapping > 0` 并返回顶层机器结果 `REWORK`。

这解决了之前“Requirement 更新了，旧 Traceability 仍显示 MAPPED”的问题。

## 6. 不代表什么

Machine PASS 不代表：

- 26 条 P0 Candidate 已经被 Human 接受；
- Product Design V2 已正式 PASS；
- Architecture 可以开始；
- Slice 0 已实现；
- Requirement 的产品价值一定正确。

下一步必须执行 Owner Semantic Review。Owner 需要判断 Candidate Requirement 是否合理、是否由证据支持、是否有重复/过度设计、是否真的属于 P0，以及 Product Design V2 是否仍与 Requirement Set 一致。
