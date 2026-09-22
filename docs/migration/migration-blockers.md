# M1 Core Extraction Blockers

> **Task ID**: ADS-M0-001（Artifact Rework A4）
> **Revision**: A4（重写于 Remote Artifact Review + `skawu/ADS#4` Human Decisions 之后）
> **Execution mode**: READ-ONLY AUDIT / ARTIFACT-ONLY REWORK（本文件只记录与分类，不修复）
> **Source**: `skawu/huayan` @ `83400279c97dc90a654419764ed333caf7639f08`（branch `main`，工作树 clean，本任务未产生 mutation）
> **Target**: `skawu/ADS` @ `b7a5d642dddc0fe90d7de2c49361f66685a02fb8`（reviewed head `8a9c550`）
> **Companions**: `docs/migration/huayan-source-inventory.md`、`docs/migration/portability-audit.md`、`migration/huayan-extraction-manifest.yaml`
> **Freeze state**: ADS V4.0 尚未 Freeze。本文件不改变 closure scope。

---

## 0. 判定口径

### 0.1 什么才算 blocker

一条问题成为 blocker，当且仅当满足**任一**条件：

| 编号 | 判定条件 | 含义 |
|---|---|---|
| C1 | **不可能抽取** | 目标 Core 文件在物理上无法从源文件切出（同一文件同时承载多类职责且边界未定） |
| C2 | **抽取后无法运行** | 抽取出的代码/检查器无法在 ADS 仓库内运行 |
| C3 | **会把假设固化为 Core** | 不先建立抽象就抽取，会把 Provider/Project/组织假设写进 ADS Core 语义 |

**不构成 blocker**：只影响某 Provider Binding 内部实现、只影响 Project Profile 取值、只影响 Huayan 侧测试、抽取前不需要决策的行为等价搬运。

### 0.2 Wave 模型（R3：取消"所有 blocker 清零后才能开始"的串行模式）

| Wave | 名称 | 目标 | Entry 门槛 |
|---|---|---|---|
| **M1A** | Exact Ready Extraction / package bootstrap | 迁移 dependency-closure 完整的 migration unit；建立 ADS 包骨架与单一验证入口 | **该 wave 至少存在 1 个 closure 完整的 unit**（不要求任何 blocker 清零） |
| **M1B** | Core Semantic Decoupling | Provider / Profile / Authority / Route / Work-Closure 语义解耦 | 同上 |
| **M1C** | Knowledge + Conformance Normalization | Knowledge Schema、Rule enforcement coverage、Conformance 可移植性 | 同上 |

### 0.3 `blocks_*` 字段语义

| 字段 | 语义 |
|---|---|
| `blocks_entry` | 该 blocker 是否**阻止对应 wave 开始**（true = 未解决前该 wave 不能启动） |
| `blocks_completion` | 该 blocker 是否**阻止对应 wave 声明完成**（true = 未解决前该 wave 的 Exit Criteria 不可达成） |
| `blocks_wave` | 该 blocker 影响哪些 wave |
| 影响范围 | 该 blocker 实际阻塞**哪些 migration unit**（逐条可追溯到 manifest `dependencies` 的 `blocker:BL-xx`） |

> **重要**：BL-* 不再统一表示"阻止 M1 开始"。绝大多数 BL-* **只阻塞声明了该依赖的 migration unit**，而不阻塞 wave 启动。

统计口径：`portability-audit.md` 记录 **56 项耦合**，其中 **31 项为 P0**（38 为按目标层的出现次数）。14 个 blocker 覆盖其中 **27 项**；余 **4 项 P0 不阻断首批抽取**（§3）。

---

## 1. M1 Blockers（14 项）

### BL-01 — 不存在可替换的 Provider 抽象

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-001、PA-PV-004、PA-PV-005、PA-EX-003 |
| **现状** | 生产 GitHub I/O 收口于 `tools/ai-governance/agent_governance/github_store.py`（45KB），但 `transport=` 注入点自述只服务"确定性测试"（`:458-460`），不是 Provider seam。`gh api` / GraphQL 文本散落在约 15 个模块：`agent_governance/native_v2.py:53-209`、`native_v2_owner.py:69-124,355-514,1006-1159`、`owner_dispatcher.py:575,623-629`、`owner_dispatcher_orchestrator.py:420-423`、`owner_disposition.py:237-239`、`native_v2_result.py:292-365`、`agent_governance/ready_admission.py:250-260`、`prepare_ready.py:53-177`、`prepare_ready_v2.py:42-187`、`sync_project_options.py:34-230`、`_bootstrap_remote_main_impl.py:104-131`、`self_discovery_core.py:379+`、`runtime_gate.py:362-370,1008-1067`。 |
| **为什么阻断（C3）** | GitHub 端点、`gh` 子命令与 GraphQL 操作文本内联在业务层，Provider 语义与传输实现不可分；直接搬运会把 GitHub 变成 Core 隐含前提。 |
| **目标抽象** | `ProviderStore` 语义接口（`read_work_item` / `read_change_request` / `read_branch_head` / `append_evidence` / `compare` / `patch_work_item_body`）+ `GitHubBinding` 参考实现 + `ProviderCapability` 声明（含 capability gap）。 |
| **Exit Condition** | `ads-core/**` 不出现 `gh` / `api.github.com` / GraphQL 文本；新增 `check_provider_isolation.py` 并可在 ADS 仓库内运行。 |
| **影响 unit** | 19 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false**（M1B 可从未声明 Provider 依赖的 unit 启动） |
| `blocks_completion` | **true** |

### BL-02 — Provider 对象形状进入 Core 模型

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-002、PA-PV-012 |
| **现状** | `agent_governance/work_control_v2.py:67` `issue` 强制正整数（`:125-126`）；`:78` `dependencies = {issues, prs}`；`:82,157-160` `correction.pr`；`agent_governance/ready_admission.py:104,285-289` `github_parent_number` 与 `parent { number }`。 |
| **为什么阻断（C3）** | `int issue number` 把 Core 的 Work 身份绑定到单一平台编号空间。 |
| **目标抽象** | `WorkItemRef { provider, namespace, key, url }`、`ChangeRequestRef`、`WorkItem.parent_ref`。 |
| **Exit Condition** | Core 模型不含 `issue: int` / `.pr` / `github_parent_number`；Provider Binding 负责 `int ↔ WorkItemRef` 往返。 |
| **影响 unit** | 1（`HY-GT-002`） |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-03 — GitHub Markdown 文本形状成为 Core 的事实解析器

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-003、PA-SEM-003 |
| **现状** | `agent_governance/runtime_gate.py:349-740` 含 `_strip_label:425`、`_parse_body_facts:478`、`_parse_coordinator_comment:621`、`_latest_effective:726`、`_parse_convergence:743`；`:590-600` 匹配**全角冒号**行 `- Work Goal ID：` 与 `Round N/M`。 |
| **为什么阻断（C1+C3）** | 事实解析与 Core 判定同处一文件且依赖"事实以中文 Markdown 特定排版存在"，不先切分无法抽取 Runtime Gate。 |
| **目标抽象** | Core 只消费 `WorkState` DTO；Markdown 形状解析下沉 `provider-binding/github/fact_parser.py`；`Work Goal ID` / `Round` 改为结构化字段。 |
| **Exit Condition** | 判定区（`:1148-1534`、`:1547-1957`）可独立导入且不引用任何 Markdown 解析符号。 |
| **影响 unit** | 4 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-04 — 证据/认领/结果/验收的载体被固定为 GitHub comment

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-008、PA-SEM-002 |
| **现状** | Claim = `<!-- huayan-claim:v2 -->`（`check_claim_arbitration.py:386-387`）；Result = `<!-- agent-result/v1 -->`（`agent_governance/agent_result.py:14,129-132`）；Acceptance = `<!-- huayan-acceptance:v2 -->`（`acceptance_decision.py:22-23`）；Work Control = Issue body 内 JSON 块（`agent_governance/work_control_v2.py:22-23`）；executor identity = `.git/huayan-local-executor-identity.json` + schema `huayan.local-executor-identity/v1`（`agent_governance/workspace_entry.py:414-415`）。 |
| **为什么阻断（C3）** | "不可变追加事实"是通用原则，"载体必须是 Issue comment"是 Provider 实现；且 marker 字面量携带项目名，**命名策略必须在 M1 抽取前一次决定**。 |
| **目标抽象** | `EvidenceSink` 接口（`append_immutable_fact` / `read_facts`）+ **marker 命名策略见 §5**：canonical 写入 `hyagent-*`，读取同时接受 legacy alias `huayan-*`；**禁止**把 `ads-*` 作为新的长期 canonical。 |
| **Exit Condition** | 4 类 marker 的 canonical 名与 alias 接受表冻结；`EvidenceSink` 接口存在且 GitHub 实现可在 ADS 内替换。 |
| **影响 unit** | 10 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-05 — ProjectV2 是准入的必要条件

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-009、PA-PV-010、PA-PV-011 |
| **现状** | `agent_governance/ready_admission.py:59-61` 硬编码字段标题 `WorkType` / `ProductStage` / `产品版本`，`:63-82` 内联别名 GraphQL `fieldValueByName`；`:341-445` Ready 准入矩阵直接消费 Project facts；`agent_governance/work_control_v2.py:227-295` `structural_admission` 产出 `SA-*`；GATE168 要求 `state=ready`；`prepare_ready.py:227-233,284`、`prepare_ready_v2.py:33-41`、`sync_project_options.py:24-26` 继续写同批字段。 |
| **为什么阻断（C3）** | 它使"存在 Project 看板"成为进入 ready 的必要条件；字段标题带中文与产品语义进入 Core 判定输入。**注意**：正确的通用化目标**不是**"facts 缺失即放行"，而是 **required facts 缺失必须 fail-closed**（见 §4）。 |
| **目标抽象** | `AdmissionFacts`（Provider-neutral 语义键）+ facts source 可替换 + **四层 tier 分级**（`core_required_facts` / `policy_required_facts` / `profile_required_facts` / `optional_facts`，见 §4）；ProjectV2 只是 facts source 之一；字段标题进 `profile/providers/github/project-fields.yml`。 |
| **Exit Condition** | Ready 准入不引用任何 Project 字段标题或 Project 编号；无 ProjectV2 时由其他 source 提供等价 **required** facts 可通过；**被 active Core / Policy / Profile 声明为 required 的事实缺失不得通过**；`planning_slot` / `declared_version` / `work_classification` 不出现在 `core_required_facts`。 |
| **影响 unit** | 9 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-06 — 单仓库假设 + 固定 `origin` / 固定 `main` / 固定控制面 ref / 固定控制面路径

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-TOP-001、PA-TOP-003、PA-TOP-004、PA-TOP-005、PA-TOP-006、PA-SEM-004 |
| **现状** | 身份：`agent_governance/repository_profile.py:29-33` `DEFAULT_REPOSITORY="skawu/huayan"`、`DEFAULT_PROJECT_NUMBER=2`，`:56-61` 强制 `owner/name`。路径：`control_plane_guard.py:10` `CONTROL_PATHS`；`agent_governance/registry.py:12`、`native_v2_owner.py:258`、`local_execution_bootstrap.py:104-106` 硬编码 `.agents/registry.json`；`local_execution_adapter.py:52-54` 注入 `sys.path`。remote/branch：`bootstrap_remote_main.py:83`、`agent_governance/workspace_entry.py:128-129`、`native_v2_workspace.py:60,98`、`local_execution_bootstrap.py:496` 固定 `origin`；`native_v2.py:201,352`、`work_control_v2.py:350`、`native_v2_owner.py:514`、`owner_dispatcher_orchestrator.py:128,429`、`agent_governance/runtime_gate.py:1096-1098`（`{"main"}` 白名单）、`local_execution_adapter.py:166`、`control_plane_guard.py:96` 固定 `main`。 |
| **为什么阻断（C1+C3）** | 控制面谓词、注册表定位与身份注入点被 Core 逻辑直接引用，无法在不改 Core 的前提下参数化；Huayan 自身已违反单仓库假设（5 个 submodule），`main` 常量亦正被 Git Flow 推翻。 |
| **目标抽象** | `ProjectProfile.repositories[] {id, provider, namespace, name, role, remote_name, default_branch, topology}`；`authority.control_plane_paths`、`knowledge_registry.path`、`execution.adapter_root`；`authority.accepted_control_plane_selector`（stage-aware）。 |
| **Exit Condition** | Profile V1 schema 存在并被 Core 消费；`ads-core/**` 内不出现 `"main"`、`"origin"`、`"skawu/"`、`".agents/"` 字面量（conformance 强制）。 |
| **HD 关联** | **HD-02 = DECIDED**：M1 不把 external worktree 声明为 Generic execution workspace；`bootstrap_remote_main.py` 的 worktree 行为不进入 M1A；Generic Core 只定义 Workspace Contract（§6）。 |
| **影响 unit** | 13 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-07 — `1 Task = 1 branch = 1 ChangeRequest` 被冻结为 Core 不变量

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-GL-001、PA-GL-003 |
| **现状** | registry `git_policy` 冻结 `one_issue_one_active_branch: True` / `one_issue_one_open_pr: True` / `draft_pr_required: True`（`check_git_delivery_boundaries.py:282-284`）；代码级：`owner_dispatcher_orchestrator.py:121-123`（`len(open_prs) != 1`）、`agent_governance/work_control_v2.py:564-575`（`B-PR-DUPLICATE` / `B-PR-WRONG-BASE`）、`owner_dispatcher.py:199-204,279-299`。 |
| **为什么阻断（C3）** | ADS 技术架构 §15 要求支持 `1 Task → N ChangeSets → N ChangeRequests`；把收紧后的项目策略写成 Core 的 `!= 1` 断言，等于把 Huayan 交付流程固化为所有 Consumer 的默认语义。 |
| **目标抽象** | Core：`Task 1:N ChangeSet 1:1 ChangeRequest`；Profile：`git.constraints {one_active_branch_per_work_item, one_open_change_request_per_work_item}`；由 Policy Evaluator 求值。 |
| **Exit Condition** | Core 中不存在对 ChangeRequest 数量的硬断言；约束可由 Profile 开关驱动，两种取值均有 conformance 用例。 |
| **影响 unit** | 9 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-08 — 组织角色码进入 Core 授权判定

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-EX-006、PA-SEM-005 |
| **现状** | `native_v2_roles.py:42` `_ROLE_CODE_RE = HR-(?:0[0-6]|DEV-01)`；`check_owner_delegation_gate.py:21-22` `OWNER_ROLES={HR-01..HR-06}`、`EXECUTOR_PROFILE="HR-DEV-01"`；`native_v2.py:407`、`native_v2_migrate.py:37`、`native_v2_production_session.py:350`、`_bootstrap_remote_main_impl.py:549` 默认 `--executor-profile HR-DEV-01`；`native_v2_roles.py:122-153` N/A 豁免以角色码为键。 |
| **为什么阻断（C3）** | ADS Authority Model 应表达 Work/Execution/Mutation/Change/Review/Validation/Acceptance/Release Authority 语义，而非固定角色码。 |
| **目标抽象** | Core：`Authority` 枚举 + `Role` 引用；Profile：`authorities.roles[]`。保留三条通用不变量：Outcome Accountability、Bounded Execution、Capability ≠ Authority。 |
| **Exit Condition** | Core 判定中不出现 `HR-*` 字面量；N/A 豁免仍必须回溯到既有 Authority 事实。 |
| **影响 unit** | 9 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-09 — Core Skill 正文被产品构建栈绑定

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-QT-001、PA-TS-004 |
| **现状** | `check_core_skill_boundaries.py:1034-1095` 强制 `coding` / `validation` / `code-review` 三个 Core Skill 保留 `build.cmd` 契约与"统一构建入口 / 窄例外 / 禁止绕过构建体系缺陷 / `./build.cmd` / `build.cmake`"锚点；`:53-58` CSB090 语义为"`build.cmd` 是唯一公开产品入口"；同文件 `:1052-1095` 又冻结 4 个 Core Skill 的 `ownership/produces/handoff_to`（AT-07A）。 |
| **为什么阻断（C1+C3）** | 以"Core Skill 契约"的名义固化 Huayan 构建命令，使非 CMake Consumer 无法在不修改 Core Skill 时通过 conformance；同文件承载 Core 契约与产品构建栈两种职责，边界未定即无法抽取。 |
| **目标抽象** | Core Skill 只声明 `build_entry_contract`；具体入口由 Profile `toolchain.build.entry` 提供；CSB090 改为"Core Skill 必须引用 profile 入口且不得硬编码命令"；检查器拆为 `conformance/checks/check_skill_contract.py` 与 Profile 校验两部分。 |
| **Exit Condition** | Core Skill 正文不含任何具体构建命令；非 CMake Profile 零修改 Core 通过。 |
| **影响 unit** | 8 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-10 — Knowledge 对象缺少统一 Schema 与 Provenance / Portability

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-002、PA-KB-003 |
| **现状** | `.agents/rules/*.md` 使用非统一 front matter；Rule 的 `id/path/status/owner/risk/conflicts_with` 定义在 `.agents/registry.json` 而非 Rule 自身；Skill 有 `status/category/risk/owner_gate/ownership/produces/handoff_to`，但**无 `provenance`、无 `portability_level`、无 `applicability`**。35 个 Skill 中 Huayan/Qt 专属与通用技能在机器上无法区分。 |
| **为什么阻断（C3）** | 技术架构 §8.3 要求 Knowledge 对象必须携带 provenance 与 portability；缺失时无法机器防御"把 Huayan 局部做法固化成全局 Skill"。 |
| **目标抽象** | 七类知识对象统一 Schema（`id/version/applicability/provenance/validation/lifecycle/portability`）。 |
| **Exit Condition** | 统一 Schema 存在于 `schemas/` 并可校验 `knowledge/**`；每个对象可机器判定 `portability_level`。 |
| **与 raw capture 的关系** | **R2**：知识文件可以先做**原始 provenance 留档**（manifest `raw_capture_ready: true`），但**不得**标记为 normalized ready，也不得计为正式 Knowledge Object。 |
| **影响 unit** | 5 |
| `blocks_wave` | `[M1C]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-11 — Rule 强制覆盖缺口（未登记 Rule + Prompt 代替 Policy）

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-001、PA-KB-004 |
| **现状** | `.agents/rules/` 13 个文件，registry `rules[]` 只登记 10 个；缺 `local-execution-hygiene.md`、`owner-execution-delegation.md`、`result-publication.md`——恰是 Owner Authority / Local Execution Hygiene / Result Publication 三条核心规则，因此无法进入 `check_policy_enforcement_coverage.py:141-164` 的 `rule:<id>` 覆盖绑定。13 个 Rule 中仅 4 个真正被机器强制。 |
| **为什么阻断（C3）** | 架构红线 #3 为"不用 Prompt 代替强制 Policy"；直接迁移会复制"核心规则可以无强制"的现状。 |
| **目标抽象** | Rule Registry 统一 Schema，每个 Rule 必须声明 `enforcement {mode, executors[], profile_membership}`；覆盖检查器扩展为"禁止 advisory-only 的核心规则"。 |
| **Exit Condition** | Rule 集合与 Registry 集合一致（conformance 强制）；每条 Rule 有显式 enforcement 状态。 |
| **影响 unit** | 3 |
| `blocks_wave` | `[M1C]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-12 — Conformance 无法在 Huayan 仓库布局之外运行

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-TS-003、PA-TS-002、PA-CI-003 |
| **现状** | 每个 `check_*.py` 头部 `SCRIPT_DIR = Path(__file__).resolve().parent; sys.path.insert(0, str(SCRIPT_DIR))`（如 `check_agent_tool_neutrality.py:15-17`）；`local_execution_adapter.py:52-54` 同；`.github/workflows/ai-governance-smoke.yml:37` 设 `PYTHONPATH: tools/ai-governance`。测试侧：`tools/ai-governance/tests/` **无 `conftest.py`**，58 个 `test_*.py` 中 48 个导入 `unittest`、6 个导入 `pytest`，靠 `ai-governance-smoke.yml:37-63` 两段显式枚举运行；同时包内已有 `validation_tiers.py` + `validation_runner.py` 构成**第二条**验证路径（`:71-254` 直接调用 40+ `check_*.py`）。 |
| **为什么阻断（C2）** | M1 Exit Criteria 要求"ADS 独立仓库可以运行核心测试"。仓库相对路径 + `sys.path` 注入 + 双框架双路径下，任何检查器/测试搬进 ADS 后都无法用单一命令运行。 |
| **目标抽象** | 正式 Python 包 + 可安装 entry points（`ads check ...`）；单一测试框架（建议 pytest）+ `conftest.py`；`ValidationSuite` 声明 + 多个 `ValidationExecutor`（runner 与 CI workflow 都只是 executor）。 |
| **Exit Condition** | ADS 仓库内存在单一命令可运行全部 Core conformance；不依赖 `PYTHONPATH` 或仓库相对路径。 |
| **wave 拆分** | **M1A 部分**：包骨架与单一验证入口（M1A Exit Criteria 依赖此部分）；**M1C 部分**：双框架归一、CI binding、checker 全量可移植。 |
| **影响 unit** | 20 |
| `blocks_wave` | `[M1A, M1C]` |
| `blocks_entry` | **false**（M1A 可以先做 closure 完整的 unit 抽取，同步建设入口） |
| `blocks_completion` | **true**（M1A 与 M1C 均需该 blocker 解决） |

### BL-13 — Route / Validation Profile 集合携带项目技术栈

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-007、PA-QT-004、PA-CI-002 |
| **现状** | `.agents/registry.json` `task_routes[]` 8 条（`governance.agent-assets` / `code.cpp` / `ui.qml` / `build.cmake` / `docs.formal` / `architecture.design` / `review.pr` / `release.delivery`）；`validation_profiles[]` 7 条（含 `build.cmd verify --scope ...` 与 `docs/zh-CN/07-开发指南/统一构建使用指南.md` 路径）；`authority.machine_facts = ["schemas/","src/","apps/","services/","tests/","CMakeLists.txt","CMakePresets.json","cmake/"]`；`deprecated_references` 含 `SCADARuntime`、`huayan_build.py`、`cmake --build build`。ADS gate 由 9 个 workflow 承载（6 个 `ai-*.yml` + `project-state-sync.yml` + `owner-gate-wecom-notify.yml` + `text-encoding-check.yml`，如 `ai-governance-check.yml:22-77`），执行环境固定为 GitHub-hosted runner + setup-python + pwsh。 |
| **为什么阻断（C3）** | Route 的装配机制通用，但 route **集合** 是技术栈取值；一并迁移会让非 Qt 项目只能"新增 route（改 Core schema）"或"语义错位复用 `code.cpp`"。 |
| **目标抽象** | Core 只定义 Route 数据形状与装配求值器并提供 `governance.*` route；route/profile 集合由 Profile 提供；CI 作为 `binding.kind: github-actions` 的 Execution Binding。 |
| **Exit Condition** | Core route/profile 求值器在注入任意 route 集合时工作；非 Qt Profile 零修改 Core 通过。 |
| **影响 unit** | 4 |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

### BL-14 — Work Closure 的 canonical 定义冲突（已被 HD-01 裁决）

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-005 |
| **现状** | `.agents/rules/autonomous-execution.md:3` 自述 "redirected compatibility rule"；同一文件 `:81-137` 却是 Work Closure A~D 的唯一事实源（`Max Rounds=5`、`CLOSING→CLOSED`、退出态含 `needs-decision`），并被 `check_agent_root_contract.py:134-163` 以 28 个 marker 冻结。 |
| **裁决状态** | **RESOLVED by HD-01（`skawu/ADS#4`，DECIDED）**。裁决结果见 §6。 |
| **剩余工作（M1B）** | 按 HD-01 把 Work Closure 语义物理拆分为独立 `rule.work-closure`，`autonomous-execution` 降级为纯 compatibility redirect；`max_rounds` 移入 Work Contract / Goal Envelope；V4 保留 `CLOSING/CLOSED`。 |
| **为什么仍计入 blocker 表** | 冲突本身已裁决，但**拆分工作未完成**前，声明了该依赖的 unit 不能迁移；因此 `blocks_completion: true`、`blocks_entry: false`。 |
| **Exit Condition** | 两个定义被物理拆分，且只有一个被声明为 Work Closure 权威来源；`autonomous-execution.md` 不含任何 Work Closure 语义。 |
| **影响 unit** | 2（`HY-KB-013`、`HY-DP-004`） |
| `blocks_wave` | `[M1B]` |
| `blocks_entry` | **false** |
| `blocks_completion` | **true** |

---

## 2. 阻断项 × Wave 汇总

| blocker | 关联耦合 | 影响 unit | `blocks_wave` | `blocks_entry` | `blocks_completion` |
|---|---|---|---:|---|---|
| BL-01 Provider 抽象缺失 | PA-PV-001/004/005、PA-EX-003 | 19 | M1B | false | true |
| BL-02 Provider 形状进入 Core 模型 | PA-PV-002/012 | 1 | M1B | false | true |
| BL-03 Markdown 形状解析在 Gate 内 | PA-PV-003、PA-SEM-003 | 4 | M1B | false | true |
| BL-04 证据载体与 marker 命名 | PA-PV-008、PA-SEM-002 | 10 | M1B | false | true |
| BL-05 AdmissionFacts / ProjectV2 | PA-PV-009/010/011 | 9 | M1B | false | true |
| BL-06 单仓库 / origin / main / 控制面常量 | PA-TOP-001/003/004/005/006、PA-SEM-004 | 13 | M1B | false | true |
| BL-07 `1:1:1` 冻结为 Core 不变量 | PA-GL-001/003 | 9 | M1B | false | true |
| BL-08 组织角色码进入 Core 判定 | PA-EX-006、PA-SEM-005 | 9 | M1B | false | true |
| BL-09 Core Skill 绑定产品构建栈 | PA-QT-001、PA-TS-004 | 8 | M1B | false | true |
| BL-10 Knowledge Schema / Provenance | PA-KB-002/003 | 5 | M1C | false | true |
| BL-11 Rule 强制覆盖缺口 | PA-KB-001/004 | 3 | M1C | false | true |
| BL-12 Conformance 不可移植 | PA-TS-002/003、PA-CI-003 | 20 | M1A, M1C | false | true |
| BL-13 Route/Profile 集合携带技术栈 | PA-KB-007、PA-QT-004、PA-CI-002 | 4 | M1B | false | true |
| BL-14 Work Closure 双 canonical 定义 | PA-KB-005 | 2 | M1B | false | true |

> unit 可同时依赖多个 blocker，故"影响 unit"合计（`blocker:` 令牌出现 116 次）大于声明了 blocker 依赖的 unit 数（**102**）；manifest 中 `status: blocked` 的 unit 为 **85**（另有部分 blocker 依赖落在 `deferred` / `unknown` / `profile-only` unit 上）。

### 2.1 分层结论

| 问题 | 答案 |
|---|---|
| **哪些真正阻止 M1A 开始？** | **0 个**。M1A 的 entry 门槛是"至少 1 个 closure 完整的 unit"，Freeze 后立即满足（当前 23 个 normalized-ready + 29 个 raw-capture-ready）。 |
| **哪些只阻止某一 migration unit？** | 全部 14 个。具体阻塞范围逐条可追溯到 manifest `dependencies` 中的 `blocker:BL-xx`；未被声明的 unit 不受影响。 |
| **哪些只阻止 M1 最终完成？** | BL-10 / BL-11 / BL-12（M1C）。它们不 gate M1A / M1B 启动。 |
| **M1A 完成门槛** | BL-12 的"M1A 部分"（包骨架 + 单一验证入口） |
| **M1B 完成门槛** | BL-01 … BL-09、BL-13、BL-14（11 项） |
| **M1C 完成门槛** | BL-10、BL-11、BL-12（3 项） |
| **M1 整体完成门槛** | 14 项全部解决（并集） |

**串行模式已被取消**：M1A 不等待任何 blocker，M1B 不等待 M1C，M1C 不等待 M1B。

---

## 3. P0 但不阻断首批抽取（4 项）

以下 4 项在 `portability-audit.md` 中为 **P0 优先级**，但不满足 §0.1 的 C1/C2/C3，**不列为 blocker**。

| 编号 | 耦合 | 为什么不是 blocker |
|---|---|---|
| PA-CI-001 | 私有仓库 CI 政策文本（`AGENTS.md:72`、`tests/test_private_repo_ci_status_policy.py:13-16`） | 原则（"CI 状态不构成验收 Authority"）本身通用，取值与证据文本属 Profile；受影响 unit（`HY-EV-012`）为 `profile-only`，不进入 Core 抽取路径 |
| PA-GL-002 | 分支命名正则（`check_git_delivery_boundaries.py:264-269`、`native_v2.py:181-182`） | Core 只需定义 branch class / edge 语义与求值器；正则取值进 Profile，受影响的 `HY-GL-002`/`HY-GL-004` 为 `profile-only` |
| PA-SEM-001 | 术语表（`Work Closure` / `Owner Gate` / `packet` / `carrier branch` / `writer fence` / `ready` 等 13 项） | 该项是**术语索引**而非独立缺陷；其可操作部分已分别由 BL-04（marker）、BL-07（1:1:1）、BL-08（角色码）、BL-09（构建入口）、BL-14（Work Closure）覆盖 |
| PA-TS-001 | 约 1/3 测试是 Huayan 冻结矩阵（16 个文件） | 这些测试本来就不迁移（`HY-TS-003` 已按职责拆分并标记 blocked）；需迁移的是冻结机制本身，属可并行项 |

---

## 4. AdmissionFacts Tiering Policy（A6-R1）

**原则**：**facts requirement 与 facts source 完全分离**；任何被 active Core / Policy / Profile 声明为 required 的事实缺失时，一律 **fail-closed**。

**本节取代 A4-R4 的旧设计**：取消"六项全部为 universal required facts"，改为四层 tier。

### 4.1 四个 tier

| tier | 定义 | facts | universal？ |
|---|---|---|---|
| **`core_required_facts`** | 所有 ADS Consumer 都不可缺少的语义事实 | `work_item_identity`、`work_item_state` | **是** |
| **`policy_required_facts`** | 由当前 Gate / Policy / Execution Contract 声明的必需事实 | `work_classification`、`admission_authority` | 否 |
| **`profile_required_facts`** | 由当前 Project Profile 声明的项目级必需事实 | `planning_slot`、`declared_version`、`authority_role_assignment` | 否 |
| **`optional_facts`** | 缺失不影响基础准入，只降低附加验证能力 | `parent_ref`、`labels`、`notification_metadata`、`source_metrics` | 否 |

**显式排除（不得上升为 universal core required）**：

| fact | 为什么不进 core |
|---|---|
| `planning_slot` | 它是项目治理落点（Huayan 的 `ProductStage` 即项目取值），不是所有 Consumer 都需要的语义事实；只能由 Profile 声明 |
| `declared_version` | 版本对齐策略是项目决策；无版本轴的项目不存在该事实 |
| `work_classification` | **不得因 Huayan `WorkType` 自动上升为 Core**。按 ADS 语义，它只在"当前 route / policy 选择依赖分类"时才成为必需，因此属 `policy_required_facts` |

### 4.2 `admission_authority` 与 Human Decision（关键修正）

`admission_authority` 是 **generic authorization / admission authority fact**，**不等同于 Human Decision**：

| 字段 | 值 |
|---|---|
| 语义 | "该工作项当前是否被授权进入执行 / 准入" |
| 可满足来源 | `deterministic_policy`、`existing_authority_evidence`、`automated_gate`、`human_decision` |
| Human Decision 何时成为 required fact | **只有**当 active Gate / Policy 显式要求 `HUMAN_DECISION` 作为 `admission_authority` 的来源时 |
| universal Human Decision requirement | **false** |

即：**Human Decision 是一种 decision source，不是一个 universal fact tier**。

### 4.3 facts source 替换链（与 requirement 无关）

| 优先级 | source |
|---|---|
| 1 | Provider project board（ProjectV2 等） |
| 2 | Work item 结构化字段（fenced facts block） |
| 3 | Project Profile 静态声明 |

约束：

1. 替换只改变 **source**，**绝不改变 requiredness**；
2. 替换关系必须在 Profile 显式声明（`admission.facts_sources[]`），不得隐式回退；
3. 多 source 同时可用且冲突、且无优先级声明 → **fail-closed**；
4. `optional_facts` 不参与替换链优先级。

### 4.4 fail-closed 判定矩阵

| 情形 | 行为 |
|---|---|
| `core_required_facts` 缺失 | **fail-closed** |
| `policy_required_facts` 被 active policy 声明且缺失 | **fail-closed** |
| `profile_required_facts` 被 active profile 声明且缺失 | **fail-closed** |
| `optional_facts` 缺失 | 降级为"未验证"，不改变准入结论 |
| **某个具体 facts source 不存在**（如无 ProjectV2） | **本身不构成 fail-closed**；只要 required facts 能由其他 source 提供即可通过 |
| 所有 source 均不可用且 required facts 因此缺失 | **fail-closed** |

### 4.5 与当前实现的关系（只记录，不修复）

当前实现（`agent_governance/ready_admission.py:341-445`）把 ProjectV2 字段直接作为准入输入，等价于把 `provider:github-projectv2` 写成隐式 required source，且完全不区分 tier。BL-05 的目标是把 **tier 归属（Core / Policy / Profile 决定必需性）** 与 **source 选择（Provider / Profile 决定出处）** 彻底分离。

机器可读版本见 `migration/huayan-extraction-manifest.yaml` 的 `admission_facts_policy`。

---

## 5. External Marker Namespace Policy（R5）

**原则**：不得把当前阶段项目名 `ADS` 固化成未来的长期 external marker。

| 项 | 值 |
|---|---|
| **canonical write marker** | `hyagent-*` |
| **legacy read aliases** | `huayan-*` |
| **禁止作为新长期 canonical** | `ads-*` |
| **schema / version** | `hyagent-marker-namespace/v1` |

### 5.1 设计约束

1. **写入只写 canonical**：新产生的 claim / result / acceptance / work-control 事实一律使用 `hyagent-*`；
2. **读取接受 alias**：解析时同时接受 `hyagent-*` 与 `huayan-*`，alias 表示为显式表（不得隐式前缀替换）；
3. **不得出现 `ads-*` canonical**：`ads-*` 既不作为 canonical，也不作为 alias —— 避免在协议命名空间里再引入一个阶段名；
4. **迁移与兼容**：alias 接受表必须带"计划退役版本"字段；退役前不得删除 alias 读取；
5. **identity schema 同理**：`.git/huayan-local-executor-identity.json` 与 schema `huayan.local-executor-identity/v1` 在新实现中改为 `hyagent-local-executor-identity.json` + `hyagent.local-executor-identity/v1`，读取兼容旧名。

### 5.2 当前实现中需要改名的 marker（只记录）

| 载体 | 当前 | 目标 canonical | legacy alias |
|---|---|---|---|
| Work Control | `<!-- huayan-work-control:v2 -->` / `huayan_work_control_v2` | `hyagent-work-control:v2` | 保留 `huayan-*` |
| Claim | `<!-- huayan-claim:v2 -->` | `hyagent-claim:v2` | 保留 `huayan-*` |
| Result | `<!-- agent-result/v1 -->`（已中立，仅需归属命名空间） | `hyagent-result:v1` | 保留 `agent-result/v1` |
| Acceptance | `<!-- huayan-acceptance:v2 -->` | `hyagent-acceptance:v2` | 保留 `huayan-*` |
| Adapter 投影 | `HUAYAN-MANAGED:` | `HYAGENT-MANAGED:` | 保留 `HUAYAN-MANAGED:` |
| Owner Gate 通知审计 | `<!-- huayan:owner-gate-wecom-notified:v1 -->` | `hyagent:owner-gate-notified:v1` | 保留旧值 |
| Executor identity | `huayan-local-executor-identity.json` | `hyagent-local-executor-identity.json` | 保留旧文件名读取 |

> **注意**：`hyagent-*` 是**协议命名空间**，不是"HyAgent 阶段才开始生效"的标志。ADS 阶段即按此写入，避免未来再做一次全量 marker 迁移。

---

## 6. Human Decisions — DECIDED（R6）

来源：`skawu/ADS#4`。

**HD-01 = DECIDED**；**HD-02 = DECIDED**。
decision source = `skawu/ADS#4`。

A4 起本文件不再包含任何未决 Human Decision 状态；下方两条为裁决内容向四份产物的完整投影。

### 6.1 HD-01 — Work Closure canonical 定义冲突

| 字段 | 内容 |
|---|---|
| **status** | **DECIDED** |
| **decision_source** | `skawu/ADS#4` |
| **blocks_migration_unit** | false（裁决已完成；剩余为 M1B 的拆分实现工作，由 BL-14 承载） |

**裁决内容（必须投影到四份产物）**：

1. **独立 `rule.work-closure`**：Work Closure 语义（有界轮次、DoD 硬停止、收敛判据、退出态枚举）成为独立 Core Rule；
2. **`autonomous-execution` 仅 compatibility redirect**：不再是任何含义的事实源，只保留 `replaced_by: rule.work-closure`；
3. **`max_rounds` 属 Work Contract / Goal Envelope**：不是全局固定常量，由 Contract 载体声明（V4 现状取值 5 作为默认值记录，不上升为 Core 不变量）；
4. **V4 保留 `CLOSING` / `CLOSED`**：本轮不改名；
5. **Standalone Core 后续可做一次性 generic rename 评估**：是否把 `CLOSING/CLOSED` 改为通用命名，留到 Standalone 阶段一次性评估，**不在 M1 内做**；
6. **不允许通过 Project Profile 任意改 Work Closure state semantic names**：state 语义名属 Core，Profile 只能引用，不能重定义。

**受影响产物位置**：`huayan-source-inventory.md`（HY-KB-013 / HY-DP-004）、`portability-audit.md`（PA-KB-005、§15）、`migration/huayan-extraction-manifest.yaml`（`human_decisions.HD-01` 与 `HY-KB-013`/`HY-DP-004` 的 `dependencies`）。

### 6.2 HD-02 — `git worktree` 与"禁止嵌套 worktree"的边界

| 字段 | 内容 |
|---|---|
| **status** | **DECIDED** |
| **decision_source** | `skawu/ADS#4` |
| **blocks_migration_unit** | false |

**裁决内容（必须投影到四份产物）**：

1. **V4 / M1 不把 external worktree 声明为 Generic execution workspace**；
2. **`bootstrap_remote_main.py`（facade）与其 `_bootstrap_remote_main_impl.py` 的 worktree 行为不进入 M1A**；
3. **Generic Core 只定义 Workspace Contract**（工作区身份、单一 source writer、禁止在 repo 内嵌套 worktree 的判据），不规定工作区的实现方式；
4. **worktree 未来作为 Workspace Provider / Capability implementation 再评估**，不属于 M1 范围。

**受影响产物位置**：`huayan-source-inventory.md`（HY-CL-005 / HY-CL-008 / HY-PV-009 / HY-UK-003）、`portability-audit.md`（PA-EX-004、§15）、`migration/huayan-extraction-manifest.yaml`（`human_decisions.HD-02`；`HY-PV-009` 的 `wave` 与 `dependencies`）。

---

## 7. Extraction Sets（R2 重算结果）

### 7.1 定义

| 集合 | 条件 | 含义 |
|---|---|---|
| **minimal_exact** | `status == ready` ∧ `provenance.confidence == exact` ∧ `normalization == normalized` | Freeze 后可直接抽取、且不引入 Provider / 项目 / 未建 Schema 假设的最小集 |
| **raw_capture_set** | `raw_capture_ready == true` ∧ `provenance.confidence == exact` | 可立即**原始 provenance 留档**，但**不得**成为正式 Knowledge Object |
| **M1A 范围** | `wave == M1A` | 23 个 normalized-ready + 29 个 raw-capture-ready |

### 7.2 结果（由 manifest 机器重算）

| 指标 | A3（reviewed） | **A4（重算）** |
|---|---:|---:|
| migration unit 总数 | 247 | **247** |
| source object 总数 | —（未区分） | **185** |
| `ready`（normalized） | 54 | **23** |
| `ready-raw`（仅原始留档） | —（未区分） | **29** |
| `blocked` | 83 | **85** |
| `deferred` | 26 | **26** |
| `profile-only` | 21 | **21** |
| `excluded` | 47 | **47** |
| `unknown` | 16 | **16** |
| minimal_exact | 34 → 54 | **23** |
| raw_capture_set | —（未区分） | **69** |
| M1A / M1B / M1C / none | —（无 wave） | **52 / 80 / 31 / 84** |

### 7.3 由 `ready` 降级的 2 个 unit（A3 → A4）

| unit | A3 status | A4 status | 降级原因（`downgrade_reason`） |
|---|---|---|---|
| `HY-EC-007` | ready | blocked | `unresolved:schema:knowledge-registry` —— `agent_governance/context.py` 装配 Effective Context 时消费 registry 的 route/scope，而 Knowledge Registry Schema 尚未建立（BL-10 / BL-06） |
| `HY-EV-011` | ready | blocked | `unresolved:profile:executor` —— `agent_governance/observable_process.py` 的可执行/壳层约束依赖尚未建立的 Executor Profile 键 |

**29 个 `ready-raw` 的来源**：A3 中 27 个 `ready` 的 KNOWLEDGE unit + 2 个 `ready` 但 principal layer 为 `knowledge` 的 unit（`HY-EV-013`、`HY-GL-008`）→ 全部改为 `ready-raw`，因为它们尚不能成为正式 Knowledge Object（缺统一 Schema）。

> **口径修正说明**：A3 的 54 与 A1/A2 的 34 均建立在"只要没有 `bl:*` 即可 ready"的口径上；A4 按 §0/R2 的 dependency closure 口径重算为 **23**。该修正**不改变 ADS V4.0 closure scope**，只修正判定口径与统计。

---

## 8. 本文件不做的事（Scope Boundary）

- 不修改 Huayan 中任何 ADS Core、状态机、GitHub Project、Issue/PR 流程；
- 不把任何 Huayan 实现复制为 ADS Core Source of Truth；
- 不对上述 14 项 blocker 或 4 项 P0 顺手修复；
- **不根据 HD-01 / HD-02 直接开始修复**（裁决只做投影记录）；
- 不实现 HyAgent、不新增 LLM / Agent Runtime；
- 不开始 M1、不创建 PR、不合并 `main`；
- 不改变 ADS V4.0 closure scope。
