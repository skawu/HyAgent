# ADS AI 开发临时资产治理设计 V1

> **Status: OWNER DESIGN CANDIDATE / NOT IMPLEMENTED / NOT ENGINEERING ACCEPTED**
> Issue #126 · Human Evidence HRE-20261008-001/002/003 · Analysis `.agents/requirements/analysis/ads-ai-development-scratch-ownership-v1.md`.
>
> Authority boundary: root `AGENTS.md` is canonical; this file is a **design proposal** for extending the current versioned ADS Execution Contract / Result-Evidence / conformance. This file itself confers NO execution, deletion or acceptance authority.

## 1. 系统边界与所有权

- **Git / Project**: 管项目源代码、正式项目资产和提交历史。`GitWorkingTreeStatus` 只反映这些对象。
- **ADS / AI Execution**: 管 AI 开发过程产生且确认由 ADS 控制的临时脚本、测试探针、临时 patch、一次性转换、执行过程输出、诊断日志、临时构建辅助文件等；记录和清理其生命周期。
- **External / Human / IDE / toolchain**: 所有权仍属于外部，不能由路径、相邻关系、localhost、编写语言或相似文件名推断为 ADS-owned。对它们既不写清理策略，也不执行删除。
- **Durable Evidence**: 任何需要供 Owner Review、故障恢复、审计的资料，先存入现有执行 Result/Evidence 持久层或明确保留的工件位置，再允许删除唯一临时副本。
- **Remote and local agents**: 相同 ownership、retention 和 truthfulness 规则；具体物理路径、隔离权限和可用能力由各自 Executor/Provider binding 提供。发布 GitHub Issue comment ≠ 调用本地 Agent。

## 2. 工作区布局与 binding

候选逻辑布局（名称在实施前按当前既有 workspace profile 验证）：

```text
<PhysicalWorkspaceRoot>/
├─ .ads/
│  └─ scratch/
│     ├─ <safe-execution-id-A>/
│     │  ├─ scripts/
│     │  ├─ logs/
│     │  ├─ outputs/
│     │  └─ scratch-manifest.json  # 当前本地目录清单，非唯一审计事实
│     └─ <safe-execution-id-B>/
├─ HyAgent/                      # 一个独立 Git project
└─ huayan/                       # 另一个独立 Git project
```

前置要求：
- `PhysicalWorkspaceRoot`、`ProjectRepoRoot[]`、`ADSScratchRoot`、`ExecutionID`、`ExecutionScratchDir` 必须显式绑定；不得用 CWD、仓库名称、IDE 项目标签或 Git root 自动推导 ADS ownership。
- `ExecutionScratchDir = ADSScratchRoot / safe(ExecutionID)`；安全片段必须由实现确定性生成且不可逃逸、冲突或覆盖另一个执行。跨进程允许多个 Execution，但每个目录只有明确写入拥有者。
- 宿主或 Agent 运行环境无法取得受控 scratch binding 时，创建临时文件的操作 `BLOCKED`，不能默默落到工作区根目录。纯连接器操作（只读 GitHub、Issue comment）不要求凭空创建临时文件。
- 远程有自己的暂存 filesystem 时同样必须使用所属 Executor binding；**不能**声称远程工作区与本地 Windows 路径共享、远程已清理本地路径。

目录安全：
- canonicalize 路径且校验限制在指定 `ADSScratchRoot` 下；禁止绝对路径绕过、`..`、Windows reparse points/junctions、symbolic links 的越界逃逸。
- 清理必须采用明确归属登记和边界内文件逐项校验；目录级 `Remove-Item -Recurse` / `git clean -fdx` / wildcard 删除不作为所有权证明。
- 不能将 `.agents/`（canonical durable facts）和 `.ads/scratch/`（短时本地资产）混同，也不自动把 scratch 纳入 Git tracking。

## 3. 生命周期、运行时状态与结果

```text
ALLOCATED → ACTIVE → { CLEANUP_ELIGIBLE | RETAINED | REUSABLE_CANDIDATE | IN_USE | UNKNOWN_OWNER }
                     CLEANUP_ELIGIBLE → CLEANED | CLEANUP_FAILED
                     RETAINED → ACTIVE | CLEANUP_ELIGIBLE | REUSABLE_CANDIDATE
                     REUSABLE_CANDIDATE → MAINTAINED_TOOL | PROJECT_ASSET | RETAINED | CLEANUP_ELIGIBLE
```

这些为**设计建议的局部资产状态**，不是新的 Agent Loop Execution State，不覆盖当前 #88 状态机。

- `ACTIVE`: 执行仍在进行；不得后验标成过期。
- `CLEANUP_ELIGIBLE`: 执行已完结，归属与必要 Evidence 已确认，既无运行中使用，也无恢复依赖，允许精确回收。
- `RETAINED`: 继续开发/重试/故障恢复需要；必须注明 `owner`、`reason`、`release_condition`、`next_review_event`。时间 TTL 可以辅助提醒，但不是唯一自动删除依据。
- `REUSABLE_CANDIDATE`: 重复使用或预期长期维护时进入评估；不是自动提升产品权限。选出归属（项目正式资产 / ADS 维护工具 / HyAgent Product Candidate / 不再需要），分别进行设计和 Review。
- `UNKNOWN_OWNER`: 缺失证明，严禁自动删除。
- `IN_USE`: 有活动引用或无法排除运行占用，延迟清理并说明下一检查触发条件。
- `CLEANUP_FAILED`: 清理指令、路径验证或权限等失败，必须有真实错误和后续恢复条件；禁止报告 `CLEAN`。
- `CLEANED`: ADS 所有并获准清理的文件已清除；需留 durable Manifest/Result provenance，避免删除审计链。

### Postflight ADSScratchStatus（区别于 lifecycle）
- `CLEAN` — 无未解释的 ADS-owned 临时残留。
- `RETAINED_WITH_REASON` — 保留的 ADS-owned 资产已登记所有者、理由、解除条件。
- `REUSABLE_CANDIDATE` — 候选需要评估，不宣称已经 Productized。
- `IN_USE` — 活动使用阻止清理。
- `UNKNOWN_OWNER` — 所有权无法证明。
- `CLEANUP_FAILED` — 已允许的回收没有成功。

Postflight 可以带每类文件数及明细；单一汇总取最保守状态。**允许带理由的 RETAINED 被认定为任务阶段性合规，但绝不能将其报为 CLEAN**。Project Git clean 与 ADS status 是两份独立证据。

## 4. 已有 Execution Contract 的延伸方式

`docs/implementation/execution-contract-v1.md` 和 `result-evidence-contract-v1.md` 已确立 namespace、版本化 Schema 和 validator。建议：
- 不给旧 v1 artifact 静默加入新强制字段；保留历史可审查性。引入明确的 **v2 contract projection**（breaking extension），在同一个 `execution-artifacts-schema` known version table 内兼容 v1 historical。新执行 packet 应引用 v2，历史回放保留 v1，不把 v1 混用为新任务的规避通道。
- `execution_contract` 新增 `ads_scratch_binding`：`execution_id`、`workspace_root`、`scratch_root`、`execution_dir`、`owner`、`allowed_writes`、`cleanup_policy`；无 scratch 需求时允许显式 `not_applicable` + 理由（纯只读无生成资产）。
- `execution_result` 新增 `ads_scratch_report`：`postflight_status`、`manifest_evidence_ref`、`owned_count`、`cleaned_count`、`retained`、`unknown`、`cleanup_failures`；不假定 `changed_paths=[]` 就没有临时资产。
- 不复制 #104/#105 命令结果真实性判定；仍通过已接受 Result validation command truthfulness 规则。
- `tools/requirements/validate_execution_artifacts.py` 扩展 deterministic 检查字段、状态自洽、必要保留理由与清理状态；实际物理文件的 ownership/path/in-use/cleanup 由**当地 Executor binding + 受控执行层**提供有界可验证操作，不由 JSON 文本自述形成权威。
- 初期允许在 #126 维护的同一 conformance 测试集中证明规范与检查行为；不建立第二 Validator/Policy DSL/独立运行时 Agent 模块。

### 最小逻辑 API（设计候选，不要求照搬名字）

```text
BindScratch(execution, physicalWorkspaceRoot, explicitExecutorPolicy) -> ScratchBinding | BLOCK
RegisterArtifact(binding, createdPath, purpose, owner) -> OwnedArtifact | DENY
RetainArtifact(artifact, reason, releaseCondition, nextReview) -> RETAINED
Postflight(execution) -> ScratchReport
RecoverOrphanedScratch(binding) -> ClassifiedManifest  # 不默删未知/在用文件
ProposeReuse(artifact) -> Candidate                   # 仅进入评估，不自动进 HyAgent
```

外部 OS 文件写入应经允许的 bounded execution adapter 约束；仅在报告末尾扫描目录不构成强制约束，不能把 **后验发现** 伪称为 **事前阻断**。

## 5. 端到端场景

### A. 临时脚本成功后清理
执行开始：创建专属 `scratch/execution-A/scripts/probe.py` 并登记；运行时留取必要 Result、stdout/stderr digest；执行结束后确认没有恢复/使用依赖，逐项删除；postflight `CLEAN`；Git 状态独立报告。

### B. 失败/中断后保留
执行时工具进程仍在读取 `scratch/execution-B/scripts/repair.py`；取消或崩溃时不能删除；登记 `IN_USE` 或 `RETAINED`，明确恢复条件；重启后 reconcilation，再清理或继续保留。不得以取消命令完成为资产清理成功证据。

### C. 长期工具复用
多个执行反复生成等价 fix 脚本 → 检查已有 maintained tool → 创建 `REUSABLE_CANDIDATE`；按照跨项目共性、可维护性、测试/版本、权限、产品边界评估。如果只有某项目需要，成为项目正式资产由 Git 管；若普遍的 ADS 开发工具，进入 ADS maintained-tool；只有具备独立产品价值才考虑 HyAgent 能力。

### D. 远程 Owner 自律可审计
远程 Agent 在当前连接器环境直接更新 #126 文档：在操作前核对 root AGENTS.md、Issue scope 和目标分支；确认修改后实际返回的 remote HEAD；只说 `PR opened`、`Issue updated`，不能说 `Local Agent dispatched`、`Go tests PASS`。若远程在临时容器中生成中间数据，则绑定自己被授权的 scratch workspace，不触碰用户 Windows 物理工作区。

## 6. Conformance proof plan（必须是 deterministically executable）

| Test ID | 场景 | 强制期望 |
|---|---|---|
| ADS-SC-01 | 未绑定 ScratchRoot 而产生临时文件 | BLOCK，不能退回当前目录 |
| ADS-SC-02 | bound execution 在 workspace 父目录直接生成临时脚本 | DENY 或发现后显式 FAIL，不能 PASS |
| ADS-SC-03 | `..`、绝对路径、Windows junction/symlink 越界 | DENY，不访问越界文件 |
| ADS-SC-04 | 结束后保留唯一 Evidence 的临时输出 | 先 durability，再 cleanup，否则 BLOCK/RETAINED |
| ADS-SC-05 | 仍在运行的脚本、进程句柄或恢复依赖 | IN_USE / RETAINED，不能自动删除 |
| ADS-SC-06 | 已登记 RETAINED 且有理由及解除条件 | 合规保留但不是 CLEAN |
| ADS-SC-07 | 缺失 owner/provenance、属于 IDE/toolchain/Human 的文件 | UNKNOWN_OWNER / 非 ADS-owned，不做删除 |
| ADS-SC-08 | 删除失败或部分成功 | CLEANUP_FAILED，留下清理清单和错误 |
| ADS-SC-09 | Git 工作树干净，但 ADS 临时脚本泄漏 | Git clean 与 ADS not clean 并存，不产生 false PASS |
| ADS-SC-10 | Agent/进程崩溃后重启发现旧 scratch | 重新分类而非无条件清除 |
| ADS-SC-11 | 同脚本反复生成和复用 | 转复用评估，不自动修改 HyAgent Core |
| ADS-SC-12 | 远程只读/connector-only 且不产生文件 | 明示 not_applicable；不虚构本地文件清理 |
| ADS-SC-13 | 未执行本地测试 / 未调用本地 Agent | NOT_RUN / NOT_DISPATCHED，不得宣称 PASS / DISPATCHED |
| ADS-SC-14 | v1 historical 与 v2 new packet 混用 | 保留历史 v1，拒绝用 v1 逃避新 scratch binding |

Review Gate：命令真实执行、启动/退出/断言证明齐全；本地 Machine PASS 只是 Evidence。Owner 还须核对目录路径、所有权、清理前后 manifest、安全例外和产品边界，才能 Engineering Accept。

## 7. 实施分割、Stop 条件与非目标

**Gate D0 — 本设计**：Owner Analysis + Design Candidate，尚未变更 canonical `AGENTS.md` 或旧 contract，尚未运行本地 conformance。只证明方案设计可审查。

**Gate D1 — ADS contract / deterministic enforcement**：独立 #126 implementation branch，在复核权威和兼容性后最小扩展 canonical 规范、versioned contract、Result/schema/validator 与本地拦截/cleaner，严格 scope + tests；不可只添加建议而缺硬约束。

> **D1 状态（2026-10-20）：已实现并本地验证，未做 Engineering Acceptance。**
> 落地物：`runtime/hyagentd/internal/adsscratch`（绑定/路径边界/登记/保留/清理/postflight/orphan 分类，10 项测试）、
> `docs/implementation/execution-contract-v2-ads-scratch.md` + schema `known_versions:[1,2]` 的 `ads_scratch_binding`/`ads_scratch_report`
> （v1 历史实例继续有效且不得携带 v2 字段）、validator 的 6 条语义规则与 5 个 conformance 用例、`hyagentctl draft --scratch`、
> `run --scratch`（执行前 bind、执行后自动 postflight、并写入已登记的 run-record.json）与 `hyagentctl scratch` 的真实接入。机器 PASS 只是 Evidence；Owner Review、Requirement Realization 与 Human Authority 未给出。
>
> 注（与 D0 §2 的差异）：实际绑定根取 `<workspace>/.ads/scratch/`（`workspace` 即 Git 仓库根，非仓库父目录），并通过 `.git/info/exclude` 本地排除，不与 D0 草图的 `PhysicalWorkspaceRoot/.ads/` 冲突；D0 仅为设计候选，未获 Authority。
>
> **D2 状态（2026-10-20）：历史资产安全清理已执行（Human `HRE-20261020-001` 批准）。** 只读盘点后，物理根仅剩 `HyAgent`/`huayan`、仓库无未跟踪 scratch、`%TEMP%` 中仅余前序空目录 `ads-89`/`ads-r3-88` 与本轮回合越界残留 `hyagent-lf-*`/`commit-msg*`，均经 Human 确认删除；删除后工作空间内 ADS-scratch 资产零残留，`ADSScratchStatus` 转 `CLEAN`（scratch 维度）。10-08 报告中的 58 根脚本 / `.tmp-g4` 当前不可定位，记 `HISTORICAL_UNVERIFIED`。

**Gate D2 — 历史 assets 盘点与安全清理**：在 `#88` 当前本地工作结束或不再占用时，只读扫描、所有权清单、必要的可逆归档或明确已授权删除、保留 in-use 和 unknown。不得以本治理指令要求覆盖/删除活动工作。

**Stop**：无法证明某文件是 ADS-owned，或可能抹掉唯一 Evidence，或权威冲突：不删，记录 blocker。只有需要不可逆操作未知 Human 资产或真实 accepted-authority 冲突时才请求 Human 决策。

**NON-GOALS**：通用电脑垃圾清理软件；Git 代码管理替代；IDE/toolchain 管理器；CI/workflow 默认依赖；新的 `.agents` 领域 Schema；为此扩大 #88 Native Agent Loop、#89 Provider Router、#90 MCP、#91 Scheduler 的实现范围。
