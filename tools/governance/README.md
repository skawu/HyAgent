# `tools/governance` — ADS governance core (extracted from Huayan)

> 状态：**MIGRATED / PARTIALLY GENERICIZED**（Issue #116 Phase 2, dependency group 1）
> 来源：`skawu/huayan @ 2bc6f2dd242e21a9a051d5a62d14ae1f9d9af249`，逐文件 provenance 见
> `docs/implementation/huayan-extraction-provenance-v1.json`
> 归属：HyAgent ADS Core（generic, multi-project）；Huayan 侧仅保留项目画像

## 这是什么

HyAgent 从 Huayan 抽取的**通用 ADS 治理核心**：一个 registry 驱动的确定性检查器工具集。

- `agent_governance/` —— 共享库（registry 解析、repository/normalize、diagnostics、projection、
  observable process、markdown、packet precheck 等）；
- `*.py`（44 个）—— registry 驱动的 CLI 检查器/闸门；
- `tests/` —— 迁移时配套的符合性语料（非规范权威）。

## 与 HyAgent 既有权威的关系（REUSE 而非复制）

HyAgent 已拥有等价权威、因此**未复制** Huayan 的重复实现：

| 领域 | HyAgent 既有权威 | Huayan 侧重复实现（不迁入） |
|---|---|---|
| Execution Contract / Result-Evidence | `docs/implementation/execution-contract-v1.md`、`result-evidence-contract-v1.md`、`tools/requirements/validate_execution_artifacts.py`（#8） | `check_execution_contract.py`、`publish_agent_result.py`、`acceptance_decision.py`、`owner_disposition.py`、`write_audit_record.py`、`discover_agent_results.py`、`task_evaluation.py` |
| 验证命令结果真值 | `AGENTS.md` § Validation execution policy（#104/#105） | `validation_runner.py` |

## 项目数据 vs 核心代码（本次迁移的关键边界）

库**不再硬化项目基线**：per-route 冻结相位矩阵改由被校验的 registry 声明
（`phase_skills_frozen`），`agent_governance/registry.py` 提供 `frozen_phase_skills()` /
`has_declared_frozen_matrix()`；未声明时回落到来源默认值。HyAgent 自己的实例是
`.agents/registry.json`。

## 当前验证状态（如实）

```text
通过（对 HyAgent .agents/registry.json 运行，0 errors）:
  check_agent_assets.py
  check_agent_references.py

未通过（原因均为检查器内仍残留 Huayan 期望，属 Phase 2 剩余泛化项，非 HyAgent 数据缺陷）:
  check_agent_routes.py         T010  期望 cross-cutting security Rule 覆盖全部任务
  check_agent_root_contract.py  RD07  期望根契约指针到 .agents/rules/git-review-rules.md 等 Huayan 规则集
  check_agent_tool_neutrality.py N003 期望 .agents/adapters/manifest.json（HyAgent 无 adapters）
  check_agent_context.py        C015 条件 Skill 闭包引用 Huayan route id（如 ui.qml）与冻结矩阵
```

剩余泛化项应当把"项目期望"（必需规则集、适配器清单、route/skill 集合）全部改为由 registry 声明，
与本文件所述边界一致。在此之前不得声称独立 PASS，也不得据此删除 Huayan 侧资产。
