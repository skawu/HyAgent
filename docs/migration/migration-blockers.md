# M1 Core Extraction Blockers

> **Task ID**: ADS-M0-001
> **Execution mode**: READ-ONLY AUDIT（本文件只记录，不修复）
> **Source**: `skawu/huayan` @ `83400279c97dc90a654419764ed333caf7639f08`（branch `main`）
> **Target**: `skawu/ADS` @ `b7a5d642dddc0fe90d7de2c49361f66685a02fb8`（任务分支 `audit/ads-m0-001-huayan-portability`）
> **Companions**: `docs/migration/huayan-source-inventory.md`、`docs/migration/portability-audit.md`、`migration/huayan-extraction-manifest.yaml`
> **Freeze state**: ADS V4.0 尚未 Freeze。本文件不改变 closure scope，不构成新的 Core 定义。

---

## 0. 什么才算 M1 Blocker（判定口径）

**注意**：本文件**只收录真正阻止 M1 Core Extraction 的问题**。普通优化项、可并行的重构项、以及"抽取之后才需要处理"的项目取值，一律不列为 blocker。

一条问题成为 M1 blocker，当且仅当满足下列**任一**条件：

| 编号 | 判定条件 | 含义 |
|---|---|---|
| C1 | **不可能抽取** | 目标 Core 文件在物理上无法从源文件切出（同一文件同时承载 Core 与 Provider/Project 职责，且边界未定） |
| C2 | **抽取后无法运行** | 抽取出的代码/检查器在 ADS 仓库内无法执行，违反 M1 Exit Criteria（"ADS 独立仓库可以运行核心测试"） |
| C3 | **会把假设固化为 Core** | 不先建立抽象就抽取，会把 Provider/Project 假设写进 ADS Core 的语义定义中 |

**不构成 blocker 的情形**（即使它是 P0 优先级）：

- 只影响某个 Provider Binding 的**内部实现**，且该实现本来就要重写；
- 只影响 Project Profile 的**取值**（例如仓库名、Project 编号、字段标题、CI 策略取值）；
- 只影响 Huayan 侧测试或 Huayan 侧冻结矩阵（这些本来就不迁移）；
- 抽取前不需要任何决策即可先做"行为等价搬运"的部分。

**统计口径**：`portability-audit.md` 记录 **56 项耦合**，其中 **31 项为 P0**。
本文件的 **14 个 blocker** 覆盖这 31 项 P0 中的 **27 项**；
剩余 **4 项 P0** 属"P0 但不阻断首批抽取"，列于 §4，与 M1 并行解决即可。

---

## 1. M1 Blockers（14 项）

每条给出：关联耦合 → 现状（含证据）→ 为什么阻断 M1 → 目标抽象 → Exit Condition → 受影响的 manifest 条目数。

### BL-01 — 不存在可替换的 Provider 抽象

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-001、PA-PV-004、PA-PV-005、PA-EX-003 |
| **现状** | 生产 GitHub I/O 收口于 `tools/ai-governance/agent_governance/github_store.py`（45KB），但该 Store 的 `transport=` 注入点自述只服务"确定性测试"（`:458-460`），不是 Provider seam。同时 `gh api` / GraphQL 文本散落在约 15 个模块：`agent_governance/native_v2.py:53-209`、`native_v2_owner.py:69-124,355-514,1006-1159`、`owner_dispatcher.py:575,623-629`、`owner_dispatcher_orchestrator.py:420-423`、`owner_disposition.py:237-239`、`native_v2_result.py:292-365`、`agent_governance/ready_admission.py:250-260`、`prepare_ready.py:53-177`、`prepare_ready_v2.py:42-187`、`sync_project_options.py:34-230`、`bootstrap_remote_main.py:104-131`、`self_discovery_core.py:379+`、`runtime_gate.py:362-370,1008-1067`。 |
| **为什么阻断 M1** | 符合 **C3**。ADS Core 的第一层语义（WorkItem / ChangeRequest / Evidence）无法在 Provider 未知的前提下定义。GitHub 端点、`gh` 子命令与 GraphQL 操作文本内联在业务层，意味着"Provider 语义"与"传输实现"不可分——直接把 `github_store.py` 搬进 ADS 会把 GitHub 变成 Core 的隐含前提。 |
| **目标抽象** | `ProviderStore` 语义接口（`read_work_item` / `read_change_request` / `read_branch_head` / `append_evidence` / `compare` / `patch_work_item_body`）+ `GitHubBinding` 参考实现 + `ProviderCapability` 声明（含 capability gap）。 |
| **Exit Condition** | ADS 侧存在 `ProviderStore` 接口定义；`ads-core/**` 中不出现 `gh`、`api.github.com`、GraphQL 文本；新增 `check_provider_isolation.py` conformance 并可在 ADS 仓库内运行。 |
| **影响条目** | **19** 条（manifest 中 `dependencies` 含 `bl:BL-01`） |

### BL-02 — Provider 对象形状进入 Core 模型

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-002、PA-PV-012 |
| **现状** | `agent_governance/work_control_v2.py:67` `issue` 被强校验为正整数（`:125-126`）；`:78` `dependencies = {issues: [...], prs: [...]}`；`:82,157-160` `correction.pr`；`agent_governance/ready_admission.py:104,285-289` `github_parent_number` 与 `parent { number }`。 |
| **为什么阻断 M1** | 符合 **C3**。`int issue number` 把 Core 的 Work 身份绑定到单一平台的编号空间；GitLab IID / GitCode id / 内部工单号都不是"正整数 Issue number"。 |
| **目标抽象** | `WorkItemRef { provider, namespace, key, url }`、`ChangeRequestRef`、`WorkItem.parent_ref: WorkItemRef \| null`。 |
| **Exit Condition** | Core 模型不含 `issue: int` / `.pr` / `github_parent_number`；Provider Binding 负责 `int ↔ WorkItemRef` 往返映射。 |
| **影响条目** | **1** 条（`HY-GT-002`；`HY-WS-001`/`HY-GT-009` 亦涉及但主因归 BL-05） |

### BL-03 — GitHub Markdown 文本形状成为 Core 的事实解析器

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-003、PA-SEM-003 |
| **现状** | `agent_governance/runtime_gate.py:349-740` 内含 `_strip_label:425`、`_parse_body_facts:478`、`_parse_coordinator_comment:621`、`_latest_effective:726`、`_parse_convergence:743`；`:590-600` 直接匹配**全角冒号**行 `- Work Goal ID：` 与 `Round N/M`。 |
| **为什么阻断 M1** | 符合 **C1 + C3**。Runtime Gate 是 Core 判定路径上的最高价值资产，但事实解析与判定写在同一个文件里且依赖"事实以中文 Markdown 特定排版存在"。不先切分就无法抽取 Runtime Gate。 |
| **目标抽象** | Core 只消费 `WorkState` DTO；Markdown 形状解析下沉为 `provider-binding/github/fact_parser.py`；`Work Goal ID` / `Round` 改为结构化事实字段，消除语言与排版依赖。 |
| **Exit Condition** | `runtime_gate.py` 的判定区（`:1148-1534`、`:1547-1957`）可独立导入且不引用任何 Markdown 解析符号；事实来源改为结构化字段。 |
| **影响条目** | **4** 条 |

### BL-04 — 证据/认领/结果/验收的载体被固定为 GitHub comment

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-008、PA-SEM-002 |
| **现状** | Claim = `<!-- huayan-claim:v2 -->`（`check_claim_arbitration.py:386-387`）；Result = `<!-- agent-result/v1 -->`（`agent_governance/agent_result.py:14,129-132`）；Acceptance = `<!-- huayan-acceptance:v2 -->`（`acceptance_decision.py:22-23`）；Work Control = Issue body 内 JSON 块（`agent_governance/work_control_v2.py:22-23`）；executor identity = `.git/huayan-local-executor-identity.json` + schema `huayan.local-executor-identity/v1`（`agent_governance/workspace_entry.py:414-415`）。 |
| **为什么阻断 M1** | 符合 **C3**。"不可变追加事实"是通用原则，"载体必须是 Issue comment"是 Provider 实现；且 marker 字面量携带项目名，一旦 Consumer 数据中存在 `huayan-*` marker，改名成本随数据增长——**必须在 M1 抽取前一次性决定命名与别名策略**。 |
| **目标抽象** | `EvidenceSink` 接口（`append_immutable_fact(kind, marker, payload)` / `read_facts(kind, scope)`）；写入统一使用 `ads-*` marker，读取同时接受 `ads-*` 与 `huayan-*` 别名表；identity store 抽象化。 |
| **Exit Condition** | 4 类 marker 的命名策略与别名接受表冻结；`EvidenceSink` 接口存在且 GitHub 实现可在 ADS 内替换。 |
| **影响条目** | **10** 条 |

### BL-05 — ProjectV2 是准入的必要条件

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-PV-009、PA-PV-010、PA-PV-011 |
| **现状** | `agent_governance/ready_admission.py:59-61` 硬编码字段标题 `WorkType` / `ProductStage` / `产品版本`，`:63-82` 内联别名 GraphQL `fieldValueByName`；`:341-445` Ready 准入矩阵直接消费 Project facts；`agent_governance/work_control_v2.py:227-295` 的 `structural_admission` 把 Project facts 与 Issue 静态声明比对并产出 `SA-*`；GATE168 要求 `state=ready`；`prepare_ready.py:227-233,284`、`prepare_ready_v2.py:33-41`、`sync_project_options.py:24-26` 继续写同一批字段。 |
| **为什么阻断 M1** | 符合 **C3**。它使"存在一个 Project 看板"成为进入 ready 的必要条件，没有 ProjectV2 的 Provider 在结构上无法通过 Ready 准入；同时字段标题带中文与产品语义（Product Stage / Product Version）进入 Core 判定输入。 |
| **目标抽象** | `AdmissionFacts`（Provider-neutral 语义键：`classification` / `planning_slot` / `declared_version`）；ProjectV2 只是 facts source 之一；字段标题映射进 `profile/providers/github/project-fields.yml`；缺失 facts source 不构成 fail-closed。 |
| **Exit Condition** | Ready 准入矩阵不引用任何 Project 字段标题或 Project 编号；无 Project 的 Provider 可注入等价 `AdmissionFacts` 并通过准入。 |
| **影响条目** | **9** 条 |

### BL-06 — 单仓库假设 + 固定 `origin` / 固定 `main` / 固定控制面 ref / 固定控制面路径

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-TOP-001、PA-TOP-003、PA-TOP-004、PA-TOP-005、PA-TOP-006、PA-SEM-004 |
| **现状** | 身份层：`agent_governance/repository_profile.py:29-33` `DEFAULT_REPOSITORY="skawu/huayan"`、`DEFAULT_PROJECT_NUMBER=2`，`:56-61` 强制 `owner/name` 形状。路径层：`control_plane_guard.py:10` `CONTROL_PATHS=("AGENTS.md",".agents","tools/ai-governance")`；`agent_governance/registry.py:12`、`native_v2_owner.py:258`、`local_execution_bootstrap.py:104-106` 均硬编码 `.agents/registry.json`；`local_execution_adapter.py:52-54` 把 `tools/ai-governance` 注入 `sys.path`。remote/branch 层：`bootstrap_remote_main.py:83`、`agent_governance/workspace_entry.py:128-129`、`native_v2_workspace.py:60,98`、`local_execution_bootstrap.py:496` 固定 `origin`；`native_v2.py:201,352`、`work_control_v2.py:350`、`native_v2_owner.py:514`、`owner_dispatcher_orchestrator.py:128,429`、`agent_governance/runtime_gate.py:1096-1098`（`{"main"}` 白名单）、`local_execution_adapter.py:166`（`refs/remotes/origin/main`）、`control_plane_guard.py:96` 固定 `main`。 |
| **为什么阻断 M1** | 符合 **C1 + C3**。控制面谓词（`CONTROL_PATHS`）、注册表定位与身份注入点同时被 Core 逻辑直接引用，无法在不改 Core 的前提下参数化；且 Huayan 自身已违反单仓库假设（5 个 submodule，`.gitmodules`），`main` 常量也正在被 Git Flow 推翻（`AGENTS.md:34`）。 |
| **目标抽象** | `ProjectProfile.repositories[] {id, provider, namespace, name, role, remote_name, default_branch, topology}`；`authority.control_plane_paths`、`knowledge_registry.path`、`execution.adapter_root`；`authority.accepted_control_plane_selector` 接口（stage-aware）。 |
| **Exit Condition** | Profile V1 schema 存在且被 Core 消费；`ads-core/**` 内不出现 `"main"`、`"origin"`、`"skawu/"`、`".agents/"` 字面量（由 conformance 强制）。 |
| **影响条目** | **13** 条 |

### BL-07 — `1 Task = 1 branch = 1 ChangeRequest` 被冻结为 Core 不变量

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-GL-001、PA-GL-003 |
| **现状** | registry `git_policy` 冻结 `one_issue_one_active_branch: True` / `one_issue_one_open_pr: True` / `draft_pr_required: True`（`check_git_delivery_boundaries.py:282-284`）；代码级强制：`owner_dispatcher_orchestrator.py:121-123`（`len(open_prs) != 1 → "expected at most one"`）、`agent_governance/work_control_v2.py:564-575`（`B-PR-DUPLICATE` / `B-PR-WRONG-BASE`）、`owner_dispatcher.py:199-204,279-299`。 |
| **为什么阻断 M1** | 符合 **C3**。ADS 技术架构 §15 要求通用模型支持 `1 Atomic Task → N ChangeSets → N ChangeRequests`，单仓库项目可通过 Profile **收紧**；把收紧后的项目策略写成 Core 的 `!= 1` 断言，等于把 Huayan 交付流程固化为所有 Consumer 的默认语义。 |
| **目标抽象** | Core：`Task 1:N ChangeSet 1:1 ChangeRequest`；Profile：`git.constraints {one_active_branch_per_work_item, one_open_change_request_per_work_item}`；由 Policy Evaluator 求值，而非代码断言。 |
| **Exit Condition** | Core 中不存在对 ChangeRequest 数量的硬断言；约束可由 Profile 开关驱动并由 conformance 用例证明两种取值都合法。 |
| **影响条目** | **9** 条 |

### BL-08 — 组织角色码进入 Core 授权判定

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-EX-006、PA-SEM-005 |
| **现状** | `native_v2_roles.py:42` `_ROLE_CODE_RE = HR-(?:0[0-6]|DEV-01)`；`check_owner_delegation_gate.py:21-22` `OWNER_ROLES={HR-01..HR-06}`、`EXECUTOR_PROFILE="HR-DEV-01"`；`native_v2.py:407`、`native_v2_migrate.py:37`、`native_v2_production_session.py:350`、`bootstrap_remote_main.py:549` 默认 `--executor-profile HR-DEV-01`；`native_v2_roles.py:122-153` 的 N/A 豁免回溯逻辑以角色码为键。 |
| **为什么阻断 M1** | 符合 **C3**。ADS Authority Model 应表达 Work / Execution / Mutation / Change / Review / Validation / Acceptance / Release Authority 语义，而不是固定角色码。豁免与委派判定直接绑定角色码，抽取即固化组织模型。 |
| **目标抽象** | Core：`Authority` 枚举 + `Role` 引用；Profile：`authorities.roles[] {id, label, authorities[], owner_outcome_accountable, bounded_execution}`。同时保留三条通用不变量：Outcome Accountability、Bounded Execution、Capability ≠ Authority。 |
| **Exit Condition** | Core 判定中不出现 `HR-*` 字面量；N/A 豁免仍必须回溯到既有 Authority 事实（该设计必须保留）。 |
| **影响条目** | **9** 条 |

### BL-09 — Core Skill 正文被产品构建栈绑定

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-QT-001、PA-TS-004 |
| **现状** | `check_core_skill_boundaries.py:1034-1095` 强制 `coding` / `validation` / `code-review` 三个 **Core Skill** 必须保留 `build.cmd` 契约与"统一构建入口 / 窄例外 / 禁止绕过构建体系缺陷 / `./build.cmd` / `build.cmake`"锚点；`:53-58` CSB090 语义为"`build.cmd` 是唯一公开产品入口，移除或反向改写即失败"。同文件同时冻结 4 个 Core Skill 的 `ownership/produces/handoff_to`（AT-07A，`:1052-1095`）。 |
| **为什么阻断 M1** | 符合 **C1 + C3**。这是**最隐蔽**的耦合：它以"Core Skill 契约"的名义把 Huayan 构建命令固化，使非 CMake 技术栈的 Consumer 无法在不修改 Core Skill 的情况下通过 conformance；同一 60KB 检查器同时承载 Core 契约与产品构建栈两种职责，边界未定即无法抽取。 |
| **目标抽象** | Core Skill 只声明 `build_entry_contract`（存在唯一入口、禁止绕过）；具体入口由 Profile `toolchain.build.entry` 提供；CSB090 改为"Core Skill 必须引用 `profile.toolchain.build.entry` 且不得硬编码命令"；检查器拆为 `conformance/checks/check_skill_contract.py` 与 `profile/toolchain` 校验两部分。 |
| **Exit Condition** | Core Skill 正文不含任何具体构建命令；非 CMake 的 Profile 可零修改 Core 通过 Skill 契约检查。 |
| **影响条目** | **8** 条 |

### BL-10 — Knowledge 对象缺少统一 Schema 与 Provenance / Portability

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-002、PA-KB-003 |
| **现状** | `.agents/rules/*.md` 使用非统一 YAML front matter（`ai-collaboration.md:1-11` 等）；Rule 的 `id/path/status/owner/risk/conflicts_with` 定义在 `.agents/registry.json` 而非 Rule 自身；Skill 有 `status/category/risk/owner_gate/ownership/produces/handoff_to`，但 **无 `provenance`、无 `portability_level`、无 `applicability`、无跨项目验证标记**。35 个 Skill 中 Huayan/Qt 专属与通用技能在机器上无法区分。 |
| **为什么阻断 M1** | 符合 **C3**。技术架构 §8.3 要求 Knowledge 对象必须携带 provenance 与 portability；缺失时无法机器防御"把 Huayan 局部做法固化成全局 Skill"，也无法把 `.agents/registry.json` 的 route/skill 契约搬成 ADS 的一等对象。 |
| **目标抽象** | 七类知识对象统一 Schema（`id/version/applicability/provenance/validation/lifecycle/portability`）；`provenance {source_project, source_refs[], portability_level, validated_consumers[]}` 强制。 |
| **Exit Condition** | 统一 Schema 存在于 `schemas/` 并可校验 `knowledge/**`；每个知识对象在机器上可判定 `portability_level`。 |
| **影响条目** | **5** 条 |

### BL-11 — Rule 强制覆盖缺口（未登记 Rule + Prompt 代替 Policy）

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-001、PA-KB-004 |
| **现状** | `.agents/rules/` 有 13 个文件，`.agents/registry.json` 的 `rules[]` 只登记 10 个；缺 `local-execution-hygiene.md`、`owner-execution-delegation.md`、`result-publication.md`——恰好是 Owner Authority / Local Execution Hygiene / Result Publication 三条核心规则，因此**无法进入 `check_policy_enforcement_coverage.py:141-164` 的 `rule:<id>` 覆盖绑定**。13 个 Rule 中仅 4 个真正被机器强制（`git-review` / `evidence-format` / `wbs-governance` / `ai-collaboration`），2 个纯 Prompt，3 个仅运行时强制但不在 governance profile。 |
| **为什么阻断 M1** | 符合 **C3**。架构红线 #3 为"不用 Prompt 代替强制 Policy"。若直接迁移 `check_policy_enforcement_coverage.py` 与其测试，会把"核心规则可以无强制"的现状复制成 ADS 的 Policy 契约。 |
| **目标抽象** | Rule Registry 统一 Schema，每个 Rule 必须显式声明 `enforcement {mode, executors[], profile_membership}`；覆盖检查器扩展为"禁止 advisory-only 的核心规则"。 |
| **Exit Condition** | Rule 集合与 Registry 集合一致（由 conformance 强制）；每条 Rule 有显式 enforcement 状态。 |
| **影响条目** | **3** 条 |

### BL-12 — Conformance 无法在 Huayan 仓库布局之外运行

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-TS-003、PA-TS-002、PA-CI-003 |
| **现状** | 每个 `check_*.py` 头部 `SCRIPT_DIR = Path(__file__).resolve().parent; sys.path.insert(0, str(SCRIPT_DIR))`（如 `check_agent_tool_neutrality.py:15-17`）；`local_execution_adapter.py:52-54` 同；`.github/workflows/ai-governance-smoke.yml:37` 设 `PYTHONPATH: tools/ai-governance`。测试侧：`tools/ai-governance/tests/` **无 `conftest.py`**，59 个测试文件里 48 个导入 `unittest`、6 个直接导入 `pytest`，靠 `ai-governance-smoke.yml:37-63` 两段显式枚举运行；同时包内已有 `validation_tiers.py` + `validation_runner.py` 构成**第二条**验证路径（`:71-254` 再直接调用 40+ `check_*.py`）。 |
| **为什么阻断 M1** | 符合 **C2**。M1 Exit Criteria 明确要求"ADS 独立仓库可以运行核心测试"。在仓库相对路径 + `sys.path` 注入 + 双框架双路径的现状下，把任何检查器/测试搬进 ADS 后都无法用单一命令运行。 |
| **目标抽象** | 正式 Python 包结构 + 可安装 entry points（`ads check ...`）；单一测试框架（建议 pytest）+ `conftest.py`；`ValidationSuite` 声明 + 多个 `ValidationExecutor`（runner 与 CI workflow 都只是 executor）。 |
| **Exit Condition** | ADS 仓库内存在单一命令可运行全部 Core conformance；不依赖 `PYTHONPATH` 或仓库相对路径。 |
| **影响条目** | **20** 条 |

### BL-13 — Route / Validation Profile 集合携带项目技术栈

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-007、PA-QT-004、PA-CI-002 |
| **现状** | `.agents/registry.json` 的 `task_routes[]` 8 条（`governance.agent-assets` / `code.cpp` / `ui.qml` / `build.cmake` / `docs.formal` / `architecture.design` / `review.pr` / `release.delivery`）；`validation_profiles[]` 7 条（含 `build.cmd verify --scope ...` 与 `docs/zh-CN/07-开发指南/统一构建使用指南.md` 路径）；`authority.machine_facts = ["schemas/","src/","apps/","services/","tests/","CMakeLists.txt","CMakePresets.json","cmake/"]`；`deprecated_references` 含 `SCADARuntime`、`huayan_build.py`、`FETCHCONFIG_SOURCE_DIR_SPDLOG`、`cmake --build build`。ADS gate 由 9 个 workflow 承载（6 个 `ai-*.yml` + `project-state-sync.yml` + `owner-gate-wecom-notify.yml` + `text-encoding-check.yml`，如 `ai-governance-check.yml:22-77`），执行环境固定为 GitHub-hosted runner + setup-python + pwsh。 |
| **为什么阻断 M1** | 符合 **C3**。Route 的**装配机制**通用，但 route **集合**是技术栈取值；把 registry 与 checks 一并迁移，会让非 Qt 项目只能"新增 route（改 Core schema）"或"语义错位复用 `code.cpp`"。 |
| **目标抽象** | Core 只定义 Route 数据形状与装配求值器，并提供 `governance.*`（元治理）route；route 集合与 validation profile 集合由 Profile 提供；CI 作为 `binding.kind: github-actions` 的一种 Execution Binding。 |
| **Exit Condition** | Core 的 route/profile 求值器可在注入任意 route 集合时工作；非 Qt Profile 零修改 Core 通过。 |
| **影响条目** | **4** 条 |

### BL-14 — Work Closure 存在两个互相冲突的 canonical 定义

| 字段 | 内容 |
|---|---|
| **关联耦合** | PA-KB-005（同时是 **HD-01**） |
| **现状** | `.agents/rules/autonomous-execution.md:3` 自述 "redirected compatibility rule"，声明旧自治语义失效；同一文件 `:81-137` 是 **Work Closure A~D 的唯一事实源**（`Max Rounds=5`、`CLOSING→CLOSED`、退出态含 `needs-decision`），并被 `check_agent_root_contract.py:134-163` 以 28 个 marker 冻结为不变量。 |
| **为什么阻断 M1** | 符合 **C1 + C3**，且直接命中任务定义的 Stop Condition"发现两个互相冲突的 canonical definitions"。在身份冲突解决前，无法判定 Work Closure 语义应从哪个对象抽取，也无法判定 `Max Rounds=5` 是 Core 不变量还是 Profile 取值。 |
| **目标抽象** | 拆分为 `rule.work-closure`（Core 权威：有界轮次 + DoD 硬停止 + 收敛判据 + 退出态枚举）与 `rule.autonomous-execution`（LEGACY，纯 redirect）；`max_rounds` 取值与 `CLOSING/CLOSED` 命名进 Profile。 |
| **Exit Condition** | 两个定义被物理拆分，且只有一个被声明为 Work Closure 的权威来源。 |
| **影响条目** | **2** 条 |

---

## 2. 阻断项影响汇总

| blocker | 关联耦合 | P0 命中 | 受影响 manifest 条目数 |
|---|---|---:|---:|
| BL-01 Provider 抽象缺失 | PA-PV-001/004/005、PA-EX-003 | 是 | 19 |
| BL-02 Provider 形状进入 Core 模型 | PA-PV-002/012 | 是 | 1 |
| BL-03 Markdown 形状解析在 Gate 内 | PA-PV-003、PA-SEM-003 | 是 | 4 |
| BL-04 证据载体固定为 comment | PA-PV-008、PA-SEM-002 | 是 | 10 |
| BL-05 ProjectV2 为准入必要条件 | PA-PV-009/010/011 | 是 | 9 |
| BL-06 单仓库 / origin / main / 控制面常量 | PA-TOP-001/003/004/005/006、PA-SEM-004 | 是 | 13 |
| BL-07 `1:1:1` 冻结为 Core 不变量 | PA-GL-001/003 | 是 | 9 |
| BL-08 组织角色码进入 Core 判定 | PA-EX-006、PA-SEM-005 | 是 | 9 |
| BL-09 Core Skill 绑定产品构建栈 | PA-QT-001、PA-TS-004 | 是 | 8 |
| BL-10 Knowledge 无统一 Schema / Provenance | PA-KB-002/003 | 是 | 5 |
| BL-11 Rule 强制覆盖缺口 | PA-KB-001/004 | 是 | 3 |
| BL-12 Conformance 无法在 ADS 内运行 | PA-TS-002/003、PA-CI-003 | 是 | 20 |
| BL-13 Route/Profile 集合携带技术栈 | PA-KB-007、PA-QT-004、PA-CI-002 | 是 | 4 |
| BL-14 Work Closure 双 canonical 定义 | PA-KB-005 | 是 | 2 |

> 条目可同时依赖多个 blocker，故"受影响条目数"合计（116）大于 manifest 中 `status: blocked` 的条目数（83）。

**M1 blocker 总数：14**
**31 项 P0 中被 blocker 覆盖：27 项**

---

## 3. 阻断项之外：P0 但不阻断首批抽取（4 项）

以下 4 项在 `portability-audit.md` 中为 **P0 优先级**，但**不满足 §0 的 C1/C2/C3**——它们只影响特定条目的抽取方式或 Huayan 侧资产，可在 M1 期间与首批抽取并行解决。**不列为 blocker。**

| 编号 | 耦合 | 为什么不是 blocker |
|---|---|---|
| PA-CI-001 | 私有仓库 CI 政策文本（`AGENTS.md:72`、`tests/test_private_repo_ci_status_policy.py:13-16`） | 原则（"CI 状态不构成验收 Authority"）本身通用，取值与证据文本属 Profile；相关条目（`HY-EV-012`）已被判定为 `profile-only`，不进入 Core 抽取路径 |
| PA-GL-002 | 分支命名正则（`check_git_delivery_boundaries.py:264-269`、`native_v2.py:181-182`） | Core 只需定义 branch class / edge 语义与求值器；正则取值进 Profile。相关条目 `HY-GL-002`/`HY-GL-004` 为 `profile-only` |
| PA-SEM-001 | 术语表（`Work Closure` / `Owner Gate` / `packet` / `carrier branch` / `writer fence` / `ready` 等 13 项） | 该项是**术语索引**，不是独立缺陷。其可操作部分已分别由 BL-04（marker）、BL-07（1:1:1）、BL-08（角色码）、BL-09（构建入口）、BL-14（Work Closure）覆盖 |
| PA-TS-001 | 约 1/3 测试是 Huayan 冻结矩阵（16 个文件） | 这些测试**本来就不迁移**（`HY-TS-003` 已按职责拆分并标记 blocked）；需要迁移的是冻结机制本身，属可并行项 |

---

## 4. Freeze 后的最小 Exact Provenance Extraction 集

**定义**（与 `migration/huayan-extraction-manifest.yaml` 的 `extraction_set_definition` 一致，可机器判定）：

1. `status == ready`
2. `provenance.confidence == exact`（source_path 在 `source_head` 可精确定位，且已通过存在性校验）
3. `target_layer` 不含 `provider-binding` / `project-profile`

**结果：54 条**

| 目标层 | 条数 | 内容概要 |
|---|---:|---|
| `ads-core` | 25 | 状态机状态集与转移表、result-rebind / convergence-correction、claim 仲裁、lease、workspace entry gate、local workspace authority、temp workspace guard、execution contract 序列化、packet precheck、context 装配、projection、markdown util、Gate 码表、纯门判定器、gate receipt/fingerprint、machine-state record、evidence manifest、接受侧复评、N/A 豁免、validation tier、observable process、repository util |
| `knowledge` | 29 | Rule：`ai-collaboration`、`evidence-format`、`work-breakdown`；Skill：`planning`、`audit`、`branch-cleanup`、`context-pruning`、`docs-migration`、`docs-whisperer`、`change-request-narrative`、`retrospective`、`spec-aligner`、`wbs-planner`、`wbs-reviewer`；Template：`work-contract`、`bounded-relay`、`review-evidence`、`review-checklist`、`work-package`、`work-package-review`、`root-contract-minimal`、`retrospective`、`technical-proposal`；Pattern/Recipe：`implementation-is-not-completion`、`historical-evidence-is-not-authority`、`failure-classification`、`review-fast-path`、`workspace-hygiene`、`text-encoding`；Memory Contract 声明语义 |

> `HY-EV-013`（text-encoding recipe）同时标注 `conformance` 层、`HY-SK-012`（context-pruning）同时标注 `hyagent-backlog` 层，两者已计入 `knowledge`，因此分项之和等于 54。

**最小集不包含**（必须先完成 §1 抽象，或永不迁移）：

- `agent_governance/runtime_gate.py` 整体（只取 `:1148-1534` 与 `:1547-1957` 分区，需先完成 BL-03）
- `agent_governance/work_control_v2.py` 整体（只取 `:62-224`、`:405-732`，需先完成 BL-02/BL-05）
- `agent_governance/github_store.py` 整体（需先完成 BL-01）
- `self_discovery_core.py`（105KB，Provider 判定未决，`HY-UK-004`）
- `local_execution_adapter.py` / `local_execution_bootstrap.py`（121KB，`HY-UK-003`）
- 16 个 Huayan 冻结矩阵测试（`HY-TS-003`）
- `.github/workflows/ai-*.yml` 与其余 ADS 承载 workflow（`HY-PV-010/011`、`HY-TS-007`）
- 全部 v1 契约面与 7 个 dry-run skeleton

**规模估算**：最小集约 `tools/ai-governance/` 中 **约 3,900 行**生产代码（25 条 ads-core 条目）+ `.agents/` 中 **29 个知识资产文件**；相较完整 `tools/ai-governance/**`（79 个顶层 Python 文件 + 18 个包模块 + 59 个测试文件），最小集约 **15%** 体量。

> **修正说明**：本文件初稿曾引用"34 条 / 21 个知识资产文件"。按上述可机器判定口径重算为 **54 条 / 29 个知识资产文件**；`huayan-source-inventory.md` §17 与 `portability-audit.md` Q9 已同步修正。此修正**不改变 closure scope**，仅修正统计口径。

---

## 5. 需要 Human Decision 的事项

**注意**：以下两项是 Contract 明确定义的 Stop Condition（`HD-01`）或影响抽取方式的真实冲突（`HD-02`）。除这两项外，本任务不存在需要人工介入的阻塞。

### HD-01（Stop Condition）— Work Closure 的 canonical 定义冲突

| 字段 | 内容 |
|---|---|
| **触发条件** | "发现两个互相冲突的 canonical definitions" |
| **冲突** | `.agents/rules/autonomous-execution.md:3` 声明自身是 "redirected compatibility rule"；同一文件 `:81-137` 却是 Work Closure A~D 的唯一事实源，并被 `check_agent_root_contract.py:134-163` 以 28 个 marker 冻结为不变量 |
| **为什么必须由人裁决** | 裁决结果决定 `rule.work-closure` 这个 ADS Core 对象是否存在、其内容取自何处，以及 `Max Rounds=5` / `CLOSING/CLOSED` 是 Core 不变量还是 Profile 取值。属"错误分类会影响未来架构"的情形 |
| **建议裁决项** | (1) 是否把 Work Closure 语义拆为独立 Core Rule；(2) `max_rounds` 默认值归属；(3) `CLOSING/CLOSED` 命名是否保留 |
| **影响条目** | `HY-KB-013`、`HY-DP-004`、BL-14 |

### HD-02 — `git worktree` 与"禁止嵌套 worktree"的边界裁决

| 字段 | 内容 |
|---|---|
| **触发条件** | 抽取方式存在真实冲突（非 canonical definition 冲突，故不构成 Stop Condition，但需 M1 前明确） |
| **冲突** | `bootstrap_remote_main.py` / `_bootstrap_remote_main_impl.py:460-461` 使用 `git worktree add` 创建外部工作区；`agent_governance/workspace_entry.py:307-310` 的 GATE156 规定"repo 内嵌套 worktree 一律禁止"。两者是否冲突取决于"外部 vs 嵌套"的判据定义 |
| **为什么必须裁决** | 决定 `WorkspaceEntryGate` 与 remote-main bootstrap 是否可共用一个 `GitExecutor` 契约，以及外部 worktree 是否合法 |
| **影响条目** | `HY-CL-005`、`HY-CL-008`、`HY-PV-009` |

---

## 6. 本文件不做的事（Scope Boundary）

- 不修改 Huayan 中任何 ADS Core、状态机、GitHub Project、Issue/PR 流程；
- 不把任何 Huayan 实现复制为 ADS Core Source of Truth；
- 不对上述 14 项 blocker 或 4 项 P0 顺手修复；
- 不实现 HyAgent、不新增 LLM / Agent Runtime；
- 不改变 ADS V4.0 closure scope；
- 不创建 PR、不合并 `main`。
