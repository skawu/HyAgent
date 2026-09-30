# ADS Execution Contract v1

> 状态：**v1 / CURRENT**
> 权威关系：本文件是 `AGENTS.md` 已接受治理语义的**版本化、可引用投影**，**不是**第二权威源。任何冲突以 `AGENTS.md` 为准。
> 上游权威：`AGENTS.md` § Executor dispatch / handoff policy；`AGENTS.md` § Validation execution policy（其中 Validation command result truthfulness 由 Issue #105 确立）
> 机器可读形式：`docs/implementation/execution-artifacts-schema-v1.json`
> Fail-closed validator：`tools/requirements/validate_execution_artifacts.py`
> 来源：Issue #8（由 #112 收窄）；形态立场遵循 `docs/architecture/target-first-architecture-charter.md` §7.5 与 `docs/architecture/architecture-clean-sheet-review-v1.md` P0-C

## 1. 目的

把"任何受控执行都必须有明确输入、允许范围、验证、Evidence 和停止条件"这一**已接受的有界执行语义**，落成**可版本化、可按路径+版本引用、可机器校验**的契约形式，使一个本地 Executor 不依赖聊天上下文即可恢复：

```text
AGENTS.md 治理策略 → 版本化契约工件/schema/template → 确定性 validator → 有界 packet/result 实例
```

本契约**不新增**任何治理语义：它只把既有 canonical 语义投影为可校验结构。

## 2. 最小执行治理语义

v1 采用 `architecture-clean-sheet-review-v1.md` P0-C 已接受的**最小**执行治理语义，不要求每个执行都拥有同一个巨型对象：

| 语义 | v1 字段 |
|---|---|
| work identity | `execution_id` |
| required outcome | `goal` |
| scope / allowed actions | `allowed_scope`、`allowed_mutation` |
| forbidden scope | `forbidden_scope` |
| target / baseline | `baseline` |
| responsibility / authority | `authority`（dispatch source） |
| validation | `validation.entrypoint`、`validation.required` |
| evidence | `evidence.required` |
| stop / escalation | `stop_conditions` |
| result contract | `result_format.required` |

`target-first-architecture-charter.md` §7.5 明确"是否所有执行都序列化成同一个巨大 Contract 对象，需要通过 Reference Case 验证，不由 ADS 历史 Packet 决定"。因此 v1 只固定**上述最小字段集**；未来形态变化通过**新版本**表达（见 §5），不通过放宽 v1 表达。

## 3. v1 必填字段（machine-enforced）

Validator 对缺项 **fail closed**（`gate=REWORK`），不把"未声明"解释为"不适用"。

| 字段 | 类型 | 规则 |
|---|---|---|
| `artifact_kind` | string | 必须为 `execution_contract` |
| `contract_version` | int | 必须是已知版本（当前 `1`）；未知版本 fail closed |
| `execution_id` | string | 非空 |
| `goal` | string | 非空 |
| `allowed_scope` | array[string] | 非空 |
| `forbidden_scope` | array[string] | 非空 |
| `baseline` | object | `{repository, branch, head}` 或 `{not_applicable: <非空原因>}` |
| `authority` | object | 必须含非空 `dispatch_source` |
| `allowed_mutation` | array[string] | 非空 |
| `validation` | object | 必须含非空 `entrypoint` 与非空 `required` |
| `evidence` | object | 必须含非空 `required` |
| `stop_conditions` | array[string] | 非空 |
| `result_format` | object | 必须含非空 `required` |
| `amendment` | object | 可选；如存在必须含非空 `supersedes` |

`owner_review_required`：v1 为 `true`（语义见 §6）。Executor 自报**不得**声明 Acceptance（见 Result/Evidence 契约 §4）。

## 4. 显式 NOT_APPLICABLE 语义

当某字段在当前执行中确实不适用时，必须**显式声明不适用及原因**，例如：

```json
"baseline": {"not_applicable": "read-only audit execution; no repository mutation and no branch baseline"}
```

空对象、空字符串、缺失字段**都不**等于不适用。

## 5. 版本与修订（supersession）

- 版本号是整数；**breaking 变更必须升主版本**，旧版本实例在新版本引入后仍可被 validator 按旧版本规则校验（validator 维护已知版本表）。
- 修订必须通过**新工件**表达，不原地改写既有实例。
- 若本契约被后续版本取代，必须记录 `supersedes` / `superseded_by` 引用（与 `docs/product/requirements/target-product-requirements-registry-v*.json` 的既有约定一致），不得留下两个"当前"定义。
- 本契约本身是 `AGENTS.md` 的投影：**`AGENTS.md` 变更优先**，本文件随之下调版本或修正，不得反向覆盖 `AGENTS.md`。

## 6. Procedural → Deterministic enforcement frontier

| 类别 | 归属 | 说明 |
|---|---|---|
| 机器检查的结构与不变量 | **deterministic** | 本契约必填字段/类型/版本/NOT_APPLICABLE 形式；Result 的验证状态与 PASS 声明一致性；自报 Acceptance 的拒绝。由 `tools/requirements/validate_execution_artifacts.py` 执行，fail closed |
| 命令结果真实性 | **deterministic（已存在，不重复实现）** | `AGENTS.md` § Validation command result truthfulness（#105）定义链条与状态；实现与符合性证据见 #104 `tools/execution/validation_result.py`（位于集成分支）。本 validator **只校验声明的状态是否自洽**，不重跑命令、不重新实现 shell 判定 |
| 语义 Review | **Owner-reviewed（procedural）** | 目标是否真正达成、范围是否越界、Evidence 是否充分、偏差是否可接受、blocker 分类是否成立 |
| 环境前置条件 | **procedural / 非产品范围** | 宿主/项目 toolchain 是否存在、环境修复（Issue #108 已确立：环境前置 != HyAgent-owned 子系统）。本契约只要求把环境修复记录为 Evidence provenance |
| Provider / Project 绑定 | **Provider/Profile 层** | 仓库/Provider 细节（GitHub、分支命名、字段名）不得进入本契约的 Core 语义 |
| Acceptance authority | **Human / Owner（非机器）** | Executor 自报、Local PASS、机器校验通过**都**不是 Engineering Acceptance |

## 7. 非目标

- 不把 GitHub / 某 Provider 硬编码为 Generic Core 权威（`baseline.repository` 是数据，不是语义）；
- 不引入 #112 已退休的 Slice-0 / product-slice / `slice_relation` 字段；
- 不重复 #104/#105 的命令结果真实性语义（引用，不复制）；
- 不定义 #100/#93/#101 或任何产品运行时对象（Goal Guard / Admission / Drift / Requirement Realization / Responsibility Attribution 均在该 HOLD 线内）；
- 不新增 `.agents` schema 层级；
- 不把本契约变成强制 Gate 或 CI 依赖（local-first 政策不变）。
