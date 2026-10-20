# ADS Execution Contract v2 — ADS Scratch 扩展（#126 Gate D1）

> Status: **v2 / CURRENT**（对 v1 的增量扩展，不取代 v1）
> Authority: root `AGENTS.md`、`docs/implementation/execution-contract-v1.md`、`docs/implementation/result-evidence-contract-v1.md`、`docs/implementation/ads-ai-scratch-governance-design-v1.md`（设计候选，本文是其 Gate D1 的落地投影）
> 机器可读：`docs/implementation/execution-artifacts-schema-v1.json`（`known_versions: [1, 2]`）
> Fail-closed validator：`tools/requirements/validate_execution_artifacts.py`
> 本地强制实现：`runtime/hyagentd/internal/adsscratch`

## 1. 为什么需要 v2

v1 管「执行必须有界、可校验、可举证」，但不管「执行过程中产生的临时工件落在哪、归谁、何时清理」。本轮自举中反复出现同一类问题：探针落在 `%TEMP%`、worktree 建在仓库外、运行时数据库落进 `.agents/`——每一次都不是恶意，而是**没有强制边界，只有倡议**。

v2 把倡议变成强制：没有绑定的 scratch，就不允许落盘。

## 2. v2 新增字段（对 v1 只增不改）

| 工件 | 字段 | 必填键 |
|---|---|---|
| `execution_contract` | `ads_scratch_binding` | `execution_id`、`workspace_root`、`scratch_root`、`execution_dir`、`owner`、`allowed_writes`、`cleanup_policy` |
| `execution_result` | `ads_scratch_report` | `postflight_status`、`manifest_evidence_ref`、`owned_count`、`cleaned_count`、`unknown`、`cleanup_failures`（`retained` 可空，为空即"无保留"） |

历史 v1 实例继续有效，且**不得**携带这两个字段：v1 不是绕过绑定的通道（`V1_WITH_V2_FIELD`）。

## 3. 语义规则（validator 强制）

1. `execution_dir` 必须在 `scratch_root` 之内（`SCRATCH_BINDING_OUTSIDE_ROOT`）。
2. 绑定的 `execution_id` 必须与工件一致（`SCRATCH_BINDING_ID_MISMATCH`）。
3. `cleanup_policy` 取值受限；`NOT_APPLICABLE` 必须给出非空理由。
4. `postflight_status` 必须是已知状态。
5. `CLEAN` 与 `unknown`/`cleanup_failures`/`missing` 并存即 `FALSE_PASS`。
6. `retained` 每条必须带 `reason` 与 `release_condition`，否则 `EMPTY_FIELD`。

## 4. 本地强制（Go）

`internal/adsscratch` 提供同一套语义的可执行面：

- `Bind`：execution id 必须是单个安全路径段；绑定目录创建后必须仍解析在 scratch root 内。
- `Path`：拒绝绝对/根路径/卷名/`..`/符号链接逃逸——**写不出绑定之外**。
- `Register`：只登记已存在、已声明用途与所有者的常规文件；未登记的文件在 postflight 中记为 `UNKNOWN_OWNER`。
- `Retain` / `MarkInUse` / `MarkReusableCandidate`：保留必须同时有理由和解除条件。
- `Clean`：按具名 artifact 逐项删除，拒绝通配、拒绝目录级递归、拒绝未登记/保留/在用/已清理项；失败报 `CLEANUP_FAILED`。
- `Postflight`：对普通文件逐个比较（不是顶层条目），并报告「登记了但不在盘上」的 missing；汇总取最保守状态。
- `RecoverOrphanedScratch`：只读列出无 manifest 的目录，永不删除。

## 5. 明确不做

- 不做通用垃圾清理，不碰 IDE/工具链/Human 的文件；
- 不把 `.agents/`（canonical 事实）与 `.ads/scratch/`（短时本地资产）混同，不自动纳入 Git；
- 不替代 Git 代码管理，不因本扩展放宽任何 v1 规则。

## 6. 验收

- `python tools/requirements/validate_execution_artifacts.py --root . --conformance` → PASS（含 5 个新增 v2 用例：1 合法、4 负向）
- `go test ./internal/adsscratch/... -count=1` → PASS（10 项，覆盖 ADS-SC-01/06/07/10 与上述语义）
