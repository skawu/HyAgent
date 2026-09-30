# ADS Result / Evidence Contract v1

> 状态：**v1 / CURRENT**
> 权威关系：本文件是 `AGENTS.md` 已接受治理语义的**版本化、可引用投影**，**不是**第二权威源。
> 上游权威：`AGENTS.md` § Executor dispatch / handoff policy（Result Packet 必须能被 Owner Review 引用）；`AGENTS.md` § Validation execution policy / Validation command result truthfulness（Issue #105）
> 姊妹契约：`docs/implementation/execution-contract-v1.md`
> 机器可读形式：`docs/implementation/execution-artifacts-schema-v1.json`
> Fail-closed validator：`tools/requirements/validate_execution_artifacts.py`

## 1. 目的

把每次有界执行的**终端结果与证据**落成可版本化、可机器校验的结构，使 Owner Review 能引用 durable packet，而不是依赖聊天自报。

本契约不新增语义；它把既有 packet 实践（`AGENTS.md` handoff policy 要求的 result format）投影为可校验结构。

## 2. v1 必填字段（machine-enforced）

| 字段 | 类型 | 规则 |
|---|---|---|
| `artifact_kind` | string | 必须为 `execution_result` |
| `contract_version` | int | 必须是已知版本（当前 `1`） |
| `execution_id` | string | 非空，且应与对应 Contract 实例一致 |
| `contract_ref` | string | 非空；形如 `<path>#v<version>`，指向被执行的 Execution Contract |
| `baseline` | object | `{repository, branch, head}` 或 `{not_applicable: <非空原因>}` |
| `final` | object | `{repository, branch, head}` 或 `{not_applicable: <非空原因>}` |
| `actions` | array[string] | 可空数组但必须存在 |
| `changed_paths` | array[string] | 必须存在（无改动时为 `[]`） |
| `validation` | array[object] | 每条见 §3；必须存在 |
| `evidence_refs` | array[string] | 必须存在（无外部引用时可为 `[]`） |
| `deviations` | array[string] | 必须存在 |
| `blockers` | array[string] | 必须存在 |
| `human_decisions` | array[string] | 必须存在（无则 `[]`） |
| `verification_claim` | string | `PASS` / `REWORK` / `HUMAN_DECISION` / `NOT_RUN` |
| `terminal_status` | string | 非空 |
| `recommendation` | string | 非空 |

## 3. 每条 validation 记录

| 字段 | 类型 | 规则 |
|---|---|---|
| `command` | string | 非空，需能定位到实际执行的命令 |
| `state` | string | 必须是 §4 的已知状态之一；**未知状态 fail closed** |
| `exit_code` | int / null | `state=PASS` 时必须是可接受退出码（`0`）；`NOT_RUN`/`TOOL_NOT_FOUND` 时必须为 `null` |
| `assertion` | string | 非空，说明语义断言是什么 |
| `pass_claim` | bool | 见 §4 真值规则 |
| `evidence_ref` | string | 非空 |

## 4. 验证状态与 PASS 真值（引用 #105，不重复实现）

本节只是对 `AGENTS.md` § Validation command result truthfulness（Issue #105）的**投影**；语义定义以 `AGENTS.md` 为准。

状态集合（互斥）：

```text
PASS
ASSERTION_FAILED        （含 formatter 子类型 FORMAT_DIRTY）
COMMAND_FAILED
TOOL_NOT_FOUND
NOT_RUN                 （该验证根本没有执行）
```

真值规则（validator **fail closed**）：

1. `pass_claim = true` 仅在 `state = PASS` 时合法；其他任何状态下的 `pass_claim = true` 都是 **false PASS**，必须被拒绝；
2. `verification_claim = PASS` 当且仅当 `validation` 中存在**至少一条**记录且**全部**为 `PASS`；空数组 + `verification_claim=PASS` 视为把 `NOT_RUN` 折叠成 PASS，必须被拒绝；
3. `TOOL_NOT_FOUND` / `COMMAND_FAILED` **不得**被降级为普通断言失败（`ASSERTION_FAILED`），更不得成为 `PASS`；
4. 输出派生判据（含"输出为空"）只有在 `binary resolved ∧ process started ∧ exit status accepted` 成立后才允许参与判定（`AGENTS.md` 原文；本 validator 通过状态自洽性间接强制，不重跑命令）。

## 5. Executor 自报不是 Acceptance 权威

- Result / Evidence 是 **evidence input**，不是 Acceptance authority；`AGENTS.md` 已确立 "Local machine PASS is machine Evidence only"。
- validator **拒绝** Result 实例中出现任何自我声明 Acceptance 的字段（例如 `acceptance`、`engineering_acceptance`、`accepted`）——接受与否只能由 Owner/Human 在 Review 中给出。
- 因此 `recommendation` 只能是建议（`PASS` / `REWORK` / `HUMAN_DECISION` 推荐），不得表述为已接受。

## 6. Procedural → Deterministic enforcement frontier（Result 侧）

| 类别 | 归属 | 说明 |
|---|---|---|
| 结构/必填/版本/自洽性/自报 Acceptance 拒绝 | **deterministic** | 本 validator |
| 验证状态与 PASS 声明的真值一致性 | **deterministic** | 见 §4（引用 #105 语义） |
| Evidence 是否足以支撑结论、偏差是否可接受、blocker 是否成立 | **Owner-reviewed** | 语义 Review |
| 环境前置条件（toolchain 等） | **procedural / 非产品范围** | 只作为 provenance 记录（#108） |
| Provider / Project 绑定 | **Provider/Profile 层** | 不进入 Core 语义 |
| Acceptance | **Human / Owner** | 机器校验通过不等于接受 |

## 7. 非目标

- 不重新实现命令结果分类器（#104 的实现位于集成分支 `tools/execution/validation_result.py`，被引用而非复制）；
- 不定义产品运行时对象（#100/#93/#101 HOLD）；
- 不引入 Slice-0 字段；
- 不把本契约变成强制 Gate、CI 依赖或 merge 前置条件（local-first 政策不变）。
