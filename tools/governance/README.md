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

## 当前验证状态（如实，Phase 2 / G2-G4）

边界修复（库层，已提交）：per-route 相位矩阵、条件相位窗口、互斥所有权对、必需资产 id 集
（core/delivery/frozen skills、必需 scope、必需 memory 层）全部改为**由被校验 registry 声明**；
未声明时保留来源默认值（使来源项目的门禁不变），声明为空表示"本项目不需要"。

已泛化并通过的检查器（对 HyAgent `.agents/registry.json`，errors=0）：

```text
check_agent_assets.py            check_agent_references.py
check_agent_routes.py  (T010 改为 registry 声明的必需横切规则 + T011 结构不变量)
check_agent_tool_neutrality.py   (无 adapters 声明时如实报告不适用，不再要求 manifest)
check_agent_memory.py            (M001 由 registry 声明驱动；未声明则报告不适用)
check_agent_instruction_scopes.py (S026 必需 scope 集改为 registry 声明)
```

分类细化（已移出 Core，见 `reference/README.md`）：

```text
reference/runtime-dependent/   local_execution_bootstrap.py, check_local_execution_bootstrap.py,
                               check_packet_executable.py, _bootstrap_remote_main_impl.py
                               （依赖未激活的 owner/executor 运行时族，无法独立运行）
reference/                     check_agent_root_contract.py（7 张来源项目锚点表）,
                               check_agent_context.py（ui.qml / apps/designer 场景）,
                               check_local_ai_tooling.py（来源项目文件清单）
```

尚未泛化完（每项都已定位到具体硬编码表，属下一步 G2 工作，非 HyAgent 数据缺陷）：

```text
check_agent_skill_lifecycle.py   SLC005 Core/delivery Skill 集（次级表）
check_core_skill_boundaries.py   CSB019 redirect Skill 集、CSB026 governance profile 自引用
check_git_delivery_boundaries.py GDB019 redirect Skill 集、GDB025 branch-cleanup
check_agent_phase_loading.py     P014/P024/P029 AT-05 场景表（按来源 route id 固定）
check_agent_collaboration.py     AC001 资产词表（要求特定 rules/templates 文件与术语）
check_agent_adapter_render.py    A101/A120… adapter manifest + ui.qml fixture 场景
check_pr_writeback.py            P013 要求 .agents/templates/PR_TEMPLATE.md
check_policy_enforcement_coverage.py PC001 要求 enforcement_coverage
control_plane_guard.py           CONTROL_PLANE_UNREADABLE：accepted control-plane ref 需项目声明
```

其余 13 个 CLI 需要显式参数（`--issue` / `--claims` / `--tests` 等），无参数运行返回 usage（exit 2），
属工具接口而非缺陷。`check_agent_projection.py` 在本机报 `WinError 10106`（环境问题，非代码问题）。

G4 语料运行（如实）：`python -m unittest discover -s tools/governance/tests` =
**516 tests / 73 failures / 149 errors / 2 skipped / 21.8s**。语料同样按来源项目资产面与运行时族编写，
必须随检查器一并重新编写后才能作为独立符合性证据。

**在上述完成之前：不得声称 standalone PASS；不得据此删除 Huayan 侧任何资产。**
