# Huayan ADS Portability Audit

> **Task ID**: ADS-M0-001
> **Execution mode**: READ-ONLY AUDIT
> **Source**: `skawu/huayan` @ `83400279c97dc90a654419764ed333caf7639f08`
> **Target (baseline)**: `skawu/ADS` @ `b7a5d642dddc0fe90d7de2c49361f66685a02fb8`
> **Companion documents**: `docs/migration/huayan-source-inventory.md`（条目清单）、`migration/huayan-extraction-manifest.yaml`（机器可读迁移清单）、`docs/migration/migration-blockers.md`（M1 阻断项）
> **Freeze state**: ADS V4.0 尚未 Freeze；本文件是审计结论，不是新的 Core 定义。
> **Revision**: A4 — 修正 AdmissionFacts fail-closed 语义、marker 命名空间、Human Decisions 投影与抽取集口径。

---

## 0. 结论摘要

Huayan 的 ADS 实现**不是"带少量 huayan 字面量的通用内核"**。真实形态是：

> **一个已经相当成熟的确定性工程治理内核，被一层完整的 GitHub + ProjectV2 + 单仓库 + Qt/CMake + 私有仓库政策 + 组织角色/通知的"项目外壳"紧密包裹，且两层在同一批文件内交错。**

具体量化结论（详见 `huayan-source-inventory.md` §15）：

| 维度 | 判定 |
|---|---|
| 是否存在真正可抽取的 Provider-neutral Core | **是**，且质量高于预期（纯函数门判定器、状态转移表、claim 仲裁、evidence manifest、observable process、policy coverage） |
| 是否存在 Provider 抽象层 | **否**。只有测试注入点，无 SCM 接口 |
| 是否存在单仓库假设 | **是**，但已有一个身份注入点（`repository_profile`）作为正确方向 |
| 是否存在 `1 Task = 1 PR` 假设 | **是**，且在 registry 中被冻结为机器契约 |
| 是否存在 Executor 中立性 | **部分**。`Agent 数量/位置/宿主/模型中立` 已显式声明并测试，但执行基座仍假设本地 Windows/PowerShell/Python/git/gh |
| 是否存在 Qt/CMake 耦合进入 Core Skill | **是**。`coding`/`validation`/`code-review` 三个 Core Skill 正文被强制保留 `build.cmd` 契约 |
| 总耦合条目 | **56 项**（本文件 PA-* 条目）；其中 **31 项为 P0**，**14 项升级为 M1 阻断**。A4 起 blocker 按 **M1A / M1B / M1C wave** 分层：**M1A entry blocker = 0**，见 blockers 文档 §2 |

一句话结论：**M1 Core Extraction 在技术上可行，但必须先把"通用语义对象"从"GitHub 对象形状"与"Huayan 项目取值"中物理拆出；在拆出之前直接复制会导致把 GitHub 假设固化为 ADS Core。**

---

## 1. 审计口径

每条耦合必须给出五个字段：

| 字段 | 含义 |
|---|---|
| **current behavior** | 现在实际怎么做的（含文件:行号证据） |
| **why it is non-generic** | 为什么这不能直接进入 ADS Core（是 Provider 假设？项目取值？组织流程？） |
| **target abstraction** | 应该抽象成什么（语义对象 / 接口 / Profile 字段 / Contract） |
| **target layer** | 目标层：`ads-core` / `provider-binding` / `project-profile` / `knowledge` / `conformance` / `hyagent-backlog` / `excluded` |
| **migration priority** | `P0`（阻止 M1 Core Extraction）/ `P1`（阻止 M2 Huayan Consumerization）/ `P2`（阻止 M3/M4 Conformance）/ `P3`（Standalone 前） |

---

## 2. Provider Coupling（GitHub）

### PA-PV-001 — 没有可替换的 Provider 抽象

| 字段 | 内容 |
|---|---|
| **current behavior** | 全部生产 GitHub I/O 收口在 `agent_governance/github_store.py`（45KB）：`GhTransport._run:399-452`、`_api():521-522` 硬编码 argv `["gh","api",endpoint]`；端点字符串全部内联（`read_issue:521-532`、`fetch_comments:537-545`、`list_open_issues:547-560`、`fetch_open_prs_for_branch:562-581`、`read_pr:583-587`、`read_branch_head:589-615`、`compare:617-622`、`repository_visibility:624-626`、`create_comment:743-764`、`patch_issue_body:790-825`）。构造器 `__init__(transport=...)`:467-493 的注入点自述"single injection point for deterministic tests"（`:458-460`）。 |
| **why it is non-generic** | 该 seam 的目的是**测试确定性**，不是 **Provider 可替换性**。把 GitLab/GitCode 映射进来需要重写整个 Store，而不是实现一个接口。ADS 的技术架构文档要求"Provider Runtime 可替换"，而当前实现无法在 Core 侧表达这一要求。 |
| **target abstraction** | `ProviderStore` 接口（read_work_item / read_change_request / read_branch / create_evidence_comment / compare / patch_work_item_body）+ GitHub Reference Binding 实现 + Gap 记录（capability gaps）。 |
| **target layer** | `ads-core`（接口定义）+ `provider-binding`（GitHub 实现） |
| **migration priority** | **P0** |

### PA-PV-002 — Provider 对象的字段直接变成 Core 模型字段

| 字段 | 内容 |
|---|---|
| **current behavior** | `WorkControlV2.issue`（`work_control_v2.py:67`，`_validate:125-126` 强制 `int > 0`）；`dependencies = {"issues":[...], "prs":[...]}`（`:78`）；`correction = {pr, reviewed_head, instruction_ref}`（`:82,157-160`）；`ready_admission` 的 `github_parent_number`（`:104,285-289`）与 `parent { number }` GraphQL（`:68`）。 |
| **why it is non-generic** | 这些是 GitHub 数字 ID 形状，不是"工作标识"。GitLab 的 IID、GitCode 的 id、内部平台的工单号都不是"正整数 Issue number"。把它们放进 Core 意味着 Core 的 identity 语义被单一平台的编号空间绑定。 |
| **target abstraction** | `WorkItemRef { provider, namespace, key, url }`、`ChangeRequestRef`、`WorkItem.dependencies: WorkItemRef[]`。Provider 绑定负责 `int issue number ↔ WorkItemRef` 的往返。 |
| **target layer** | `ads-core`（Ref 类型）+ `provider-binding`（往返映射） |
| **migration priority** | **P0** |

### PA-PV-003 — GitHub Markdown 形状成为 Core 的事实解析器

| 字段 | 内容 |
|---|---|
| **current behavior** | `runtime_gate.py:349-740` 一整套 GitHub/Markdown 形状解析：`_strip_label:425`、`_parse_body_facts:478`、`_parse_coordinator_comment:621`、`_latest_effective:726`、`_parse_convergence:743`；并在 `:590-600` 直接匹配**全角冒号** `- Work Goal ID：` 与 `Round N/M` 文本行。 |
| **why it is non-generic** | 它把"事实以 GitHub Issue 正文的特定中文 Markdown 文本形状存在"写进了 Runtime Gate。这是三重耦合（GitHub + 中文 + 文本排版）叠加在 Core 判定路径上。 |
| **target abstraction** | 事实来源重构为**结构化事实块 + 显式 parser 边界**：Core 只消费 `WorkState` DTO；Markdown 形状解析下沉为 `provider-binding.github.markdown-parser`。同时把"Work Goal ID / Round"改为结构化字段而非文本行。 |
| **target layer** | `provider-binding`（解析）+ `ads-core`（DTO） |
| **migration priority** | **P0** |

### PA-PV-004 — `gh` CLI 与 GitHub REST/GraphQL 路径散落在多个 Core 模块

| 字段 | 内容 |
|---|---|
| **current behavior** | 除 Store 外，仍有多处直接 `gh api`：`native_v2.py:53-64,67-69,109-125,128-162,165-178,185-209`；`native_v2_owner.py:69-79,82-84,99-124,355-356,428-429,482-514,1006,1056-1068,1122,1158-1159`；`owner_dispatcher.py:575,623-629`；`owner_dispatcher_orchestrator.py:420-423`；`owner_disposition.py:237-239`；`native_v2_result.py:292-293,362-365`；`native_v2_continuation.py:74-76`；`ready_admission.py:250-260`；`prepare_ready.py:53-57,89-115,174-177`；`prepare_ready_v2.py:42-50,99-121,182-187`；`sync_project_options.py:34-46,61-66,151-156,229-230`；`_bootstrap_remote_main_impl.py:104-131`；`self_discovery_core.py:379+,524-526`；`runtime_gate.py:362-370,1008-1067`。 |
| **why it is non-generic** | "唯一 I/O 边界"的声明（`github_store.py:1-23`）在事实上不成立。Provider 决策逻辑分散在 ~15 个模块中，无论换哪个 Provider 都要改这些模块。 |
| **target abstraction** | 强制 I/O 收敛：所有 Provider 调用经 `ProviderStore`；引入 **`check_provider_isolation.py`** conformance（禁止 `ads-core/**` 出现 `gh`/`api.github.com`/GraphQL 文本）。 |
| **target layer** | `ads-core`（约束）+ `provider-binding`（实现）+ `conformance`（隔离检查） |
| **migration priority** | **P0** |

### PA-PV-005 — Provider 语义与传输语义未分离

| 字段 | 内容 |
|---|---|
| **current behavior** | `github_store.py:828-848` `transport_json`、`:963-988` `make_gh_cmd` 是 transport seam；但同时 `prepare_ready_v2.py:33-41` 的 GraphQL 片段、`sync_project_options.py:239-249` 的 `updateProjectV2Field` mutation 直接进入业务层。 |
| **why it is non-generic** | ADS 架构要求 `Semantic → Binding → Transport` 三层（见技术架构 §6.1）。当前是"两层且错位"：GraphQL 细节在 binding 之上暴露。 |
| **target abstraction** | 显式三层：`WorkItem/ChangeRequest` 语义 → `GitHubBinding` → `GhCliTransport`（可替换为 REST/SDK/MCP）。 |
| **target layer** | `provider-binding` |
| **migration priority** | P1 |

### PA-PV-006 — 只有 GitHub，没有 capability gap 表达

| 字段 | 内容 |
|---|---|
| **current behavior** | `native_v2.py:128-162` 使用 `search/issues` 自由文本查询实现"找 open PR"；`github_store.py:589-615` 为 slash 分支名做 GitHub 兼容处理。这些是 **GitHub 特有的便捷能力**，被当作理所当然的前提使用。 |
| **why it is non-generic** | 非 GitHub Provider **可能没有** 自由文本搜索、可能没有"一个分支对应一个 PR"的隐含关系。Core 若假设这些能力存在，就必然在第二个 Provider 上失败。 |
| **target abstraction** | `ProviderCapability` 声明（`supports_text_search`、`branch_to_change_request: 1:1|N:M`、`supports_native_sub_item`、`supports_project_board`）+ 缺失时的降级路径。 |
| **target layer** | `ads-core`（capability contract）+ `provider-binding` |
| **migration priority** | P1 |

### PA-PV-007 — Provider 错误语义未归一化

| 字段 | 内容 |
|---|---|
| **current behavior** | `GH_TIMEOUT`/`GH_MAX_ATTEMPTS` 等重试策略在 `github_store.py:94-125`；fail-closed 判定散落（`runtime_gate.py:1148-1163 _fail_on_source_error`）；`gh` 的退出码/错误文本被直接解释。 |
| **why it is non-generic** | "Provider 不可用"与"事实不存在"与"权限不足"必须成为 Provider-neutral 语义（`SOURCE_UNAVAILABLE` / `NOT_FOUND` / `FORBIDDEN`），否则 Gate 的 fail-closed 行为依赖 Platform 的报错格式。 |
| **target abstraction** | `ProviderError` 归一化枚举 + Gate 侧统一 `_fail_on_source_error` 策略。 |
| **target layer** | `ads-core`（错误语义）+ `provider-binding`（映射） |
| **migration priority** | P1 |

### PA-PV-008 — evidence/claim/acceptance 的载体被固定为 GitHub comment

| 字段 | 内容 |
|---|---|
| **current behavior** | Claim = `<!-- huayan-claim:v2 -->` GitHub comment（`check_claim_arbitration.py:386-387`）；Result = `<!-- agent-result/v1 -->` comment（`agent_result.py:14,129-132`）；Acceptance = `<!-- huayan-acceptance:v2 -->` comment（`acceptance_decision.py:22-23`）；Work Control = Issue body JSON（`work_control_v2.py:22-23`）。 |
| **why it is non-generic** | "证据必须作为不可变追加事实存在"是通用原则；"载体必须是 Issue comment"是 Provider 实现。GitLab 的 Discussion/Note、Jira 的 Comment、内部工单系统的附件都可以承载同一语义。 |
| **target abstraction** | `EvidenceSink` 接口（`append_immutable_fact(kind, marker, payload)` + `read_facts(kind, scope)`）；GitHub 实现使用 comment，其他 Provider 各自映射。 |
| **target layer** | `ads-core`（接口）+ `provider-binding`（实现） |
| **migration priority** | **P0** |

---

## 3. ProjectV2 Coupling

### PA-PV-009 — ProjectV2 字段名硬编码为默认值

| 字段 | 内容 |
|---|---|
| **current behavior** | `ready_admission.py:59-61`：`FIELD_WORK_TYPE="WorkType"`、`FIELD_PRODUCT_STAGE="ProductStage"`、`FIELD_PRODUCT_VERSION="产品版本"`；`prepare_ready.py:227-233` 同名字段写入；`sync_project_options.py:24-26` 仅允许这两个 SINGLE_SELECT 字段 + 显式排除 `产品版本`（TEXT）。 |
| **why it is non-generic** | 字段标题带中文、带 Huayan 产品语义（Product Stage / Product Version）。Project 看板是**项目治理工具**，不是 ADS 语义对象。 |
| **target abstraction** | Project Profile 声明 `providers.github.project.fields: {work_type: {...}, product_stage: {...}}`；Core 只认识 `admission_facts.classification` / `admission_facts.planning_slot` 等语义键。 |
| **target layer** | `project-profile`（字段映射）+ `provider-binding`（读写） |
| **migration priority** | **P0** |

### PA-PV-010 — ProjectV2 被当作准入事实源（而非 Provider 投影）

| 字段 | 内容 |
|---|---|
| **current behavior** | `ready_admission.py:341-445` 的 Ready 准入矩阵直接消费 Project facts；`structural_admission`（`work_control_v2.py:227-295`）把 Project facts 与 Issue 静态声明比对并产出 `SA-*` 码；`GATE168` 要求 `state=ready`。 |
| **why it is non-generic** | 这使**Project 看板的存在成为进入 ready 的必要条件**。没有 ProjectV2 的 Provider（例如 GitLab + 无 Project 的仓库）在结构上无法通过 Ready 准入。 |
| **target abstraction** | 把"准入事实"抽象为 `AdmissionFacts`（Provider-neutral）；ProjectV2 只是其中一种 facts source。**A6-R1 修正**：facts source 可以不存在，但 **required facts 缺失必须 fail-closed**。必需性由四层 tier 决定——`core_required_facts`（universal，仅 `work_item_identity` / `work_item_state`）、`policy_required_facts`（由 Gate/Policy/Contract 声明）、`profile_required_facts`（由 Project Profile 声明）、`optional_facts`。`planning_slot` / `declared_version` / `work_classification` **不得**上升为 universal core required；`admission_authority` 是 generic authorization fact，可满足来源为 deterministic policy / existing authority evidence / automated gate / human decision，**只有 active Gate/Policy 显式要求时 Human Decision 才成为 required**。完整策略见 `docs/migration/migration-blockers.md` §4。 |
| **target layer** | `ads-core`（AdmissionFacts 语义）+ `provider-binding`（ProjectV2 facts source） |
| **migration priority** | **P0** |

### PA-PV-011 — ProjectV2 GraphQL 查询形状内联

| 字段 | 内容 |
|---|---|
| **current behavior** | `ready_admission.py:63-82` 定义带别名 `w/s/v` 的 `fieldValueByName` GraphQL 查询；`prepare_ready_v2.py:33-41` 内联 `ProjectV2SingleSelectField{id name dataType options{id name}}` 片段。 |
| **why it is non-generic** | GraphQL 查询是传输层资产，出现在准入判定模块内，使 platform 细节与治理语义同层。 |
| **target abstraction** | 全部 GraphQL 文本移入 `provider-binding/github/graphql/*.graphql`，以 capability 方法暴露。 |
| **target layer** | `provider-binding` |
| **migration priority** | P1 |

### PA-PV-012 — 项目看板 ID 与 native sub-issue 拓扑被硬编码

| 字段 | 内容 |
|---|---|
| **current behavior** | 默认 `project_number = 2`（`check_ready_admission.py:59`、`prepare_ready.py:284`）；`github_parent_number`（`ready_admission.py:104`、`:285-289`）；`prepare_ready.py:105-115` `gh issue edit --add-sub-issue`；`prepare_ready_v2.py:167-207` `addSubIssue` mutation。 |
| **why it is non-generic** | "父-子工作项拓扑"是通用 Work Model 概念，但"用 GitHub native sub-issue 表达"是 Provider 实现。Project 编号更是单实例常量。 |
| **target abstraction** | `WorkItem.parent_ref: WorkItemRef \| null`（Core）；Provider capability `supports_native_sub_item`；Project 编号进 Profile。 |
| **target layer** | `ads-core` + `provider-binding` + `project-profile` |
| **migration priority** | **P0** |

---

## 4. CI / Validation Coupling

### PA-CI-001 — 私有仓库政策把"不查询 CI"写成 Core 级证据文本

| 字段 | 内容 |
|---|---|
| **current behavior** | `AGENTS.md:72`：私有仓库 `skawu/huayan` 不读取/查询/轮询 CI/Actions/Checks，也不以其作为验收证据；正式证据写 `CI status not inspected by private-repository policy.`。由 `tests/test_private_repo_ci_status_policy.py:13-16`（`POLICY_MARKER="**私有仓库 CI 状态冻结**"`、`EVIDENCE_TEXT=...`）冻结，并被 `tests/test_governance.py:637-640` 作为负向夹具。 |
| **why it is non-generic** | **政策原则通用、取值与文本 Huayan 专属**。"CI 状态不是验收 Authority"是通用工程原则；"因为仓库是 private 所以禁止查询"是 Huayan 的部署现实。把这段文本写进 Core 会把单一组织的仓库可见性当作通用前提。 |
| **target abstraction** | Profile 字段 `providers.github.ci_policy: {mode: not-inspected-by-policy \| observed, evidence_text_template: "..."}`；Core 只保留"CI 不构成 Acceptance Authority"这一原则。 |
| **target layer** | `project-profile`（取值）+ `knowledge`（原则） |
| **migration priority** | **P0** |

### PA-CI-002 — ADS gate 的承载被绑定到 GitHub Actions

| 字段 | 内容 |
|---|---|
| **current behavior** | ADS gate 由 8 个 workflow 承载：`ai-governance-check.yml:22-77`（PR 字段门禁）、`ai-governance-smoke.yml:28-254`（全套 checker + unittest + pytest + fail-closed 汇总）、`ai-branch-lifecycle.yml`（分支删除 gate）、`project-state-sync.yml`、`owner-gate-wecom-notify.yml`、`text-encoding-check.yml:46-80`、`ai-post-merge-sync.yml`、`ai-baseline-snapshot.yml`、`ai-pr-batch-review.yml`。 |
| **why it is non-generic** | 治理 gate 的**执行环境**被固定为 GitHub-hosted runner + setup-python + pwsh。GitLab CI / Jenkins / 本地 CI 无法复用，且 ADS 无法声明"我的 gate 需要在哪运行"。 |
| **target abstraction** | `ValidationProfile` 抽象（已有雏形：`registry.validation_profiles[]`）+ Provider-neutral runner contract（`ValidationRunner` 已存在，见 HY-EV-009）；CI workflow 只是该 profile 的一种"执行绑定"（`binding.kind: github-actions`）。 |
| **target layer** | `ads-core`（profile/runner contract）+ `provider-binding`（CI binding） |
| **migration priority** | P1 |

### PA-CI-003 — `runner` 与 `workflow` 双轨并行

| 字段 | 内容 |
|---|---|
| **current behavior** | `validation_tiers.py`（focused/impacted/full）+ `validation_runner.py`（deterministic argv-list runner, `CHECK_TIMEOUT_SECONDS=1800`, 心跳 <3s）是 ADS 包内路径；`ai-governance-smoke.yml:37-63` 是仓库级路径（`unittest discover` + 显式 pytest 列表），`:71-254` 再直接调用 40+ `check_*.py`。 |
| **why it is non-generic** | 两条路径的存在使"验证"有两套事实源。抽取时若只搬 runner 会丢 CI 覆盖；若只搬 workflow 会把 Actions 带进 Core。 |
| **target abstraction** | 统一为"`ValidationSuite` 声明 + 多个 `ValidationExecutor`"；runner 与 workflow 都是 executor。 |
| **target layer** | `ads-core` + `conformance` |
| **migration priority** | P1 |

### PA-CI-004 — 双测试框架并行（unittest + pytest）

| 字段 | 内容 |
|---|---|
| **current behavior** | 58 个 `test_*.py` 中 48 个 `import unittest`、6 个 `import pytest`（`ai-governance-smoke.yml:37-63` 显式枚举）。无 `conftest.py`。 |
| **why it is non-generic** | 不是"非通用"，而是**Conformance 可携带性缺陷**：Consumer 必须同时具备两套 runner 才可运行 ADS conformance。 |
| **target abstraction** | 统一单一框架（建议 pytest-only）+ 统一 `validation_tiers` 入口。 |
| **target layer** | `conformance` |
| **migration priority** | P1 |

---

## 5. Repository Topology Coupling

### PA-TOP-001 — 单仓库假设（owner/name）

| 字段 | 内容 |
|---|---|
| **current behavior** | `repository_profile.py:29-33` `DEFAULT_REPOSITORY="skawu/huayan"`、`DEFAULT_PROJECT_NUMBER=2`；`_validate:56-61` 强制 `owner/name` 形状；`github_store.py:475-478` 构造时校验；`native_v2.py:27 REPO = repository_profile.repository()`；`owner_v2.py:28` 同。 |
| **why it is non-generic** | 模型只能表达**恰好一个**根仓库。ADS 架构要求支持多 repo topology（`WorkItem` 可跨 repo），且当前 Huayan 自身已经违反"纯单仓库"（见 PA-TOP-002）。 |
| **target abstraction** | `ProjectProfile.repositories: [{id, provider, namespace, name, role: primary\|dependency, topology}]`；`WorkItemRef.repository_id`。 |
| **target layer** | `ads-core`（模型）+ `project-profile`（取值） |
| **migration priority** | **P0** |

### PA-TOP-002 — Huayan 实际不是单仓库，但代码假设它是

| 字段 | 内容 |
|---|---|
| **current behavior** | `.gitmodules:1-15` 声明 5 个 submodule（`depends/libmodbus`、`depends/spdlog`、`depends/paho.mqtt.c`、`depends/open62541`、`depends/rapidjson`）；`depends/open62541/.gitmodules`、`depends/rapidjson/.gitmodules` 为嵌套；`root-directory-manifest.json:36-41` 记录 `depends` 为 "controlled third-party dependency sources"；`tools/architecture/boundaries.json:320-327` 显式把 `depends` 加入 `excluded_path_names`（且重复两次，疑似笔误）。 |
| **why it is non-generic** | ADS 的全树快照类不变量（`check_core_skill_boundaries.py:47-49` 的 tree snapshot 不变量）在 submodule 未初始化时行为不同；任何"单仓库 = 单 checkout"的推理都是错的。 |
| **target abstraction** | Profile 显式声明 `repositories.topology: {kind: mono-repo\|multi-repo\|repo-with-submodules, submodules: [...], excluded_subtrees: [...]}`；快照/边界类不变量必须消费该声明。 |
| **target layer** | `project-profile` + `ads-core`（不变量契约） |
| **migration priority** | P1 |

### PA-TOP-003 — 仓库路径硬编码在 Core 逻辑中

| 字段 | 内容 |
|---|---|
| **current behavior** | `control_plane_guard.py:10` `CONTROL_PATHS=("AGENTS.md",".agents","tools/ai-governance")`；`local_execution_adapter.py:52-54` `ROOT=.../tools/ai-governance` 入 `sys.path`；`native_v2_owner.py:258 REGISTRY_PATH=".agents/registry.json"`；`local_execution_bootstrap.py:104-106 REGISTRY_SOURCE_PATH=".agents/registry.json"`；`registry.py:12 REGISTRY_PATH`；`root-directory-manifest.json` 作为硬门禁（`git-review-rules.md:55-62`）。 |
| **why it is non-generic** | ADS 的"控制面"概念是通用的，但"控制面文件是这些具体路径"是项目形状。Consumer 若想用 `ads/` 或 `.ads/` 作为根，必须改 Core。 |
| **target abstraction** | Profile 字段：`authority.control_plane_paths`、`knowledge_registry.path`、`execution.adapter_root`。 |
| **target layer** | `project-profile` |
| **migration priority** | **P0**（与 PA-TOP-001 同批） |

### PA-TOP-004 — 固定 remote 名 `origin`

| 字段 | 内容 |
|---|---|
| **current behavior** | `bootstrap_remote_main.py:83`（`git ls-remote origin refs/heads/main`）；`workspace_entry.py:128`（`remote: str = "origin"`）；`native_v2_workspace.py:60,98`；`local_execution_bootstrap.py:496`；`_bootstrap_remote_main_impl.py:82-101`。 |
| **why it is non-generic** | 多 remote（upstream/fork）或多 remote 拓扑下 `origin` 不是权威来源。 |
| **target abstraction** | `repositories[].remote_name`（Profile）+ `authority.accepted_ref` 由 Profile 选择器解析。 |
| **target layer** | `project-profile` |
| **migration priority** | P1 |

### PA-TOP-005 — 固定默认分支 `main`

| 字段 | 内容 |
|---|---|
| **current behavior** | 12+ 处硬编码：`native_v2.py:201`（`.../branches/main`）、`:352`（`default_branch="main"`）；`work_control_v2.py:350`（`ResolverInput.default_branch="main"`）；`workspace_entry.py:129`；`native_v2_owner.py:514`（`truth_branch="main"`）；`owner_dispatcher_orchestrator.py:128,429`；`runtime_gate.py:1096-1098`（`{"main"}` 白名单）；`local_execution_adapter.py:166`（`refs/remotes/origin/main`）；`control_plane_guard.py:96`；`Sync-ProjectState.ps1:35,100`。 |
| **why it is non-generic** | 默认分支名是仓库属性，不是 ADS 常量。且 Huayan 自身正在从 `main` 单控制面迁移到 Git Flow（`develop`/`main` 双层 truth，见 `AGENTS.md:34`、`test_main_completion_baseline.py`），说明该常量已经在被推翻。 |
| **target abstraction** | 唯一权威 selector：Profile 的 `git.development_truth_branch` / `git.release_truth_branch` / `repositories[].default_branch`；Core 禁止出现 `"main"` 字面量（新增 conformance 检查）。 |
| **target layer** | `project-profile` + `ads-core`（禁止字面量的约束） |
| **migration priority** | **P0** |

### PA-TOP-006 — 控制面 ref 硬编码为 `refs/remotes/origin/main`

| 字段 | 内容 |
|---|---|
| **current behavior** | `local_execution_adapter.py:166 DEFAULT_ACCEPTED_REF="refs/remotes/origin/main"`；`local_execution_bootstrap.py:49` 同值；`control_plane_guard.py:96` argparse 默认；`_bootstrap_remote_main_impl.py:82-101` 强一致校验。 |
| **why it is non-generic** | "accepted control-plane 与 work branch 分离"是通用原则（`AGENTS.md:94`）；"哪个 ref 是 accepted control-plane"必须由 stage-aware selector 决定（`AGENTS.md:34` 已声明该要求），而不是常量。 |
| **target abstraction** | `authority.accepted_control_plane_selector` 接口；实现放在 Profile/Provider 侧。 |
| **target layer** | `project-profile` + `ads-core`（selector 契约） |
| **migration priority** | **P0** |

---

## 6. Branch / PR Assumptions

### PA-GL-001 — `1 Task = 1 branch = 1 ChangeRequest` 被冻结为机器契约

| 字段 | 内容 |
|---|---|
| **current behavior** | registry `git_policy` 冻结 `one_issue_one_active_branch: True`、`one_issue_one_open_pr: True`、`draft_pr_required: True`（`check_git_delivery_boundaries.py:282-284`）；代码级强制：`owner_dispatcher_orchestrator.py:121-123`（`len(open_prs) != 1 → "expected at most one"`）、`work_control_v2.py:564-575`（`B-PR-DUPLICATE` / `B-PR-WRONG-BASE`）、`owner_dispatcher.py:199-204`（"exactly-one existing canonical OPEN carrier PR"）、`:279-299`；文档级 `.agents/rules/git-review-rules.md:7`。 |
| **why it is non-generic** | ADS 技术架构 §15 明确要求通用模型支持 `1 Atomic Task → N ChangeSets → N ChangeRequests`，单仓库项目可通过 Profile **收紧**，但 Core 不得默认 `1:1:1`。当前实现把"收紧后的项目策略"写成了 Core 不变量。 |
| **target abstraction** | Core：`Task 1:N ChangeSet 1:1 ChangeRequest`；Profile 声明 `git.constraints: {one_active_branch_per_work_item: bool, one_open_change_request_per_work_item: bool}`；由 Policy Evaluator 执行，而非代码 `!= 1` 断言。 |
| **target layer** | `ads-core`（模型）+ `project-profile`（约束）+ `conformance`（策略求值） |
| **migration priority** | **P0** |

### PA-GL-002 — 分支命名规则硬编码

| 字段 | 内容 |
|---|---|
| **current behavior** | `native_v2.py:181-182`：`canonical_branch_for(control) = f"governance/{control.issue}-{control.work_goal_id}"`；冻结正则（`check_git_delivery_boundaries.py:264-269`）：`feature: ^feature/[1-9][0-9]*-...`、`hotfix`、`release_product: ^release/[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$`、`release_ads: ^release/ads-v[0-9]+\.[0-9]+$`；legacy 前缀白名单 `ai-branch-lifecycle.yml:216-229`（**与 registry 冻结 patterns 重复两套**）。 |
| **why it is non-generic** | 分支命名是团队约定。`release/ads-vN.M` 更是 ADS 自身版本轴被写进交付策略。且两套定义并存（见 UNKNOWN HY-UK-012）。 |
| **target abstraction** | Profile：`git.branch_patterns: {classes: [{id, pattern, base, allowed_edges}]}`；Core 只定义 class/edge 语义与求值器。 |
| **target layer** | `project-profile` + `ads-core`（求值器） |
| **migration priority** | **P0** |

### PA-GL-003 — Carrier PR 与分支的绑定被当作 Core 事实

| 字段 | 内容 |
|---|---|
| **current behavior** | `owner_dispatcher_orchestrator.py:112-138`（`expected_branch`/`expected_base`/`live_base != "main"`）；`owner_dispatcher.py:350-383`；`native_v2_result.py:100-117`（Result 绑定 `active_pr`/`head_sha`）；`github_store.py:69-71`（F12 carrier source-write lease）。 |
| **why it is non-generic** | "work-context 与分支的临时绑定"是通用概念（`AGENTS.md:92` 已声明 terminal 后 binding 残留 0），但"carrier = PR"是 GitHub 形状。 |
| **target abstraction** | Core：`WorkContext.active_change_requests: ChangeRequestRef[]`（终态必须为空）；Provider 绑定负责 PR/MR 映射。 |
| **target layer** | `ads-core` + `provider-binding` |
| **migration priority** | P1 |

### PA-GL-004 — `release/ads-v*` 与 `ads-v4.0` tag 把 ADS 自身版本轴写进交付策略

| 字段 | 内容 |
|---|---|
| **current behavior** | `.agents/registry.json` → `governance_policies.git_policy.release_ads` 与 `tag_policy`；`check_git_delivery_boundaries.py:264-269`；测试夹具 `test_git_delivery_boundaries.py:421,1237-1264`、`test_main_completion_baseline.py:38,87`、`test_native_v2_owner.py:1316,1430-1498` 全部使用 `ads-v4.0`。 |
| **why it is non-generic** | 这是"ADS 治理体系自身的发布版本轴"，属于 **ADS 自举** 而非通用交付策略。作为 Core 硬编码会把 ADS 的版本史固化进所有 Consumer。 |
| **target abstraction** | ADS 自身版本轴由 ADS 自己的 Project Profile 表达（self-hosting），不作为 Core 默认值。 |
| **target layer** | `ads-core`（self-profile） |
| **migration priority** | P1 |

### PA-GL-005 — tag 不变量里混入"release truth branch"假设

| 字段 | 内容 |
|---|---|
| **current behavior** | registry `tag_policy`：`tag.release_truth_branch`、`tag.exact_main_target_required`、`tag.fresh_absence_required_before_create`；`native_v2_owner.py:482-514` 校验 annotated tag 与 target。 |
| **why it is non-generic** | tag 的**通用不变量**（annotated、immutable、不接受隐式 latest、不可移动）可保留；但"target 必须是 main"是 Git Flow 策略取值。 |
| **target abstraction** | 拆分：Core（tag 通用不变量）+ Profile（truth branch 与目标分支策略）。 |
| **target layer** | `ads-core` + `project-profile` |
| **migration priority** | P1 |

---

## 7. Executor / Local Execution Assumptions

### PA-EX-001 — 执行环境被假定为 Windows + PowerShell

| 字段 | 内容 |
|---|---|
| **current behavior** | `tools/project/Sync-ProjectState.ps1:1-10`（`param()` + `Set-StrictMode`）；`project-state-sync.yml:22` `shell: pwsh`；`test_local_execution_adapter.py:846-848` 识别 `.ps1` / `powershell -EncodedCommand`；`local_execution_adapter.py:181-193` 可执行 basename 白名单（python/powershell/cmd/bash）+ helper 后缀 `.py/.ps1/.sh/.cmd/.bat`。 |
| **why it is non-generic** | ADS 声明 Executor 中立（`AGENTS.md:88` `Local execution adapter = 1`，`adapter 数量 ≠ Agent 实例数量`），但基座守卫的可执行白名单与 `pwsh` 绑定使 Linux-only Consumer 无法直接复用。 |
| **target abstraction** | `ExecutorProfile` 声明（shell、可执行白名单、helper 后缀、路径分隔符策略）；Core 只定义"必须可观测 + 必须有 wall deadline + 必须无隐藏长静默"。 |
| **target layer** | `ads-core`（契约）+ `project-profile`（executor 取值） |
| **migration priority** | P1 |

### PA-EX-002 — 假设 Python 3 可用且以 `sys.executable` 驱动子进程

| 字段 | 内容 |
|---|---|
| **current behavior** | `_bootstrap_remote_main_impl.py:316,341,423`（`sys.executable` 运行 `self_discovery_core.py` / `prepare_ready_v2.py`）；`observable_process.py:25-28,73-77,115-144`（Python 子进程注入 `PYTHONUNBUFFERED=1`）；`ai-baseline-snapshot.yml:21-23`、`ai-post-merge-sync.yml:26-28`（`python-version: '3.x'`）。 |
| **why it is non-generic** | 若 ADS Core 以 Python 分发，这是合理前提；但"以 `sys.executable` 拉起同仓库脚本"假设了脚本与 Core 同仓同发行。Standalone Packaging（M5）后这一假设不成立。 |
| **target abstraction** | 显式 `CoreRuntime` 边界 + 入口由 packaging 提供（`ads` CLI），不依赖相对仓库路径。 |
| **target layer** | `ads-core`（packaging） |
| **migration priority** | P1 |

### PA-EX-003 — 假设 `gh` CLI 存在且已认证

| 字段 | 内容 |
|---|---|
| **current behavior** | `github_store.py:521-522` 全部 REST 走 `gh api`；`AGENTS.md:20-26` 规定 GitHub connector/MCP 首选、`gh api` 为"强制的第二通道"；`owner_dispatcher_orchestrator.py:420-423` 直接 `gh_json(["gh","api",...])`。 |
| **why it is non-generic** | `gh` 是 GitHub 专属且需要交互式/环境凭据。Provider-neutral 的 executor 不应假定某个 CLI 存在。 |
| **target abstraction** | Transport 可插拔（MCP / REST / SDK / CLI），并通过 `ProviderCapability.transports` 声明；CLI 只是一种实现。 |
| **target layer** | `provider-binding` |
| **migration priority** | P1 |

### PA-EX-004 — 假设 `git` CLI 存在且可在仓库内执行破坏性操作

| 字段 | 内容 |
|---|---|
| **current behavior** | `control_plane_guard.py:17-33`；`workspace_entry.py:113-122,139-217`；`native_v2_workspace.py:21-138`；`local_execution_bootstrap.py:484-548`；`_bootstrap_remote_main_impl.py:82-101,460-461`（`git worktree add`）。 |
| **why it is non-generic** | `_bootstrap_remote_main_impl.py:460-461` 的 `git worktree add` 与 `workspace_entry.py:307-310` GATE156"repo 内嵌套 worktree 一律禁止"存在**潜在冲突**。**HD-02 = DECIDED**（`skawu/ADS#4`）：V4/M1 **不把 external worktree 声明为 Generic execution workspace**；`bootstrap_remote_main.py` 的 worktree 行为**不进入 M1A**。 |
| **target abstraction** | Generic Core 只定义 **Workspace Contract**（工作区身份、单一 source writer、repo 内禁止嵌套 worktree 的判据），不规定工作区实现方式；统一 `GitExecutor` 契约；worktree 生命周期未来作为 **Workspace Provider / Capability implementation** 再评估。 |
| **target layer** | `ads-core` |
| **migration priority** | P1 |

### PA-EX-005 — Executor 身份落盘在 `.git/` 元数据目录

| 字段 | 内容 |
|---|---|
| **current behavior** | `workspace_entry.py:414-415` 身份文件名 `huayan-local-executor-identity.json`；schema `huayan.local-executor-identity/v1`；`validate_executor_identity:553-583` 拒绝拷贝/重放。 |
| **why it is non-generic** | 把身份放在 `.git/` 是一个**有意的**防拷贝设计（`git` 元数据不随 clone 传播），但文件名与 schema 带项目名，且该设计在"非 git VCS / 无 `.git` 的 Provider"下不成立。 |
| **target abstraction** | `WriterIdentity` 契约 + `identity_store` 抽象（默认实现：`.git/ads-local-executor-identity.json`）；schema 命名去项目化。 |
| **target layer** | `ads-core` |
| **migration priority** | P1 |

### PA-EX-006 — HR-DEV-01 / HR-01..HR-06 组织角色码进入 Core 判定

| 字段 | 内容 |
|---|---|
| **current behavior** | `native_v2_roles.py:42` `_ROLE_CODE_RE = HR-(?:0[0-6]|DEV-01)`；`check_owner_delegation_gate.py:21-22` `OWNER_ROLES={HR-01..HR-06}`、`EXECUTOR_PROFILE="HR-DEV-01"`；`native_v2.py:407`、`native_v2_migrate.py:37`、`native_v2_production_session.py:350`、`_bootstrap_remote_main_impl.py:549` 默认 `--executor-profile HR-DEV-01`。 |
| **why it is non-generic** | 角色码是 Huayan 组织模型（`AGENTS.md:87,95`）。ADS 的 Authority Model 应表达 **Role/Authority 语义**（Work/Execution/Mutation/Change/Review/Validation/Acceptance/Release Authority），而不是固定角色码。 |
| **target abstraction** | Core：`Authority` 枚举 + `Role` 由 Profile 定义（`authorities.roles: [{id, label, authorities[], owner_outcome_accountable, bounded_execution}]`）；角色码只在 Profile 中出现。 |
| **target layer** | `ads-core`（Authority Model）+ `project-profile`（角色定义） |
| **migration priority** | **P0** |

---

## 8. Qt / CMake / Project-Specific Coupling

### PA-QT-001 — Core Skill 正文被产品构建栈绑定

| 字段 | 内容 |
|---|---|
| **current behavior** | `check_core_skill_boundaries.py:1034-1095` 强制 `coding` / `validation` / `code-review` 三个 **Core Skill** 必须保留 `build.cmd` 契约与"统一构建入口/窄例外/禁止绕过构建体系缺陷/`build.cmd`/`./build.cmd`/`build.cmake`"锚点（`:1034-1050` 校验 `qt-cmake-qml-rules.md`）。CSB090（`:53-58`）语义为"`build.cmd` 为唯一公开产品入口，移除/反向改写即失败"。 |
| **why it is non-generic** | 这使 ADS 的 Core Skill 实际上携带 Huayan 构建语义。第二个 Consumer（非 CMake 技术栈）无法在不修改 Core Skill 的情况下通过 conformance。这是**最隐蔽也最严重**的耦合：它以"Core Skill 契约"的名义把项目构建命令固化。 |
| **target abstraction** | Core Skill 只声明 `build_entry_contract`（存在唯一入口、禁止绕过）；具体入口（`build.cmd` / `make` / `npm` / `cargo`）由 Profile 的 `toolchain.build.entry` 提供；CSB090 改为"Core Skill 必须引用 `profile.toolchain.build.entry` 且不得硬编码命令"。 |
| **target layer** | `ads-core`（Skill 契约）+ `project-profile`（命令） |
| **migration priority** | **P0** |

### PA-QT-002 — QML 色值散值门禁属产品资产

| 字段 | 内容 |
|---|---|
| **current behavior** | `check_qml_style_scatter.py:29-48`：token 源 `HyTokens.qml`、白名单前缀 `apps/common/qml/components/equipment/` 等；`qml_style_scatter_baseline.json` 按 Huayan 文件冻结存量基线。 |
| **why it is non-generic** | 纯 Huayan 产品 UI 资产治理。虽然位于 `tools/ai-governance/`，但与 ADS 语义无关（判据 A/B/C 皆不满足）。 |
| **target abstraction** | 不作为 ADS 对象；可作为"项目自定义 Validation Recipe"范例（`recipe.qml-token-discipline`，`domain: qt-ui`）。 |
| **target layer** | `project-profile`（项目 recipe）+ `knowledge`（可选 Pattern） |
| **migration priority** | P3 |

### PA-QT-003 — 产品版本权威链与 ADS 版本声明链互不引用

| 字段 | 内容 |
|---|---|
| **current behavior** | 构建侧权威：`CMakeLists.txt:2-11`（`project(HuayanSCADA VERSION ...)` → `HUAYAN_PRODUCT_VERSION`）、`CHANGELOG.md:3`、由 `cmake/scripts/tests/test_product_version.cmake:3-32` 三重校验。ADS 侧权威：`ready_admission.py:61,156`（Issue 文本 `Product Version:` → Project 字段 `产品版本`）→ `prepare_ready.py:148-159`（receipt）。两链**无代码引用关系**。 |
| **why it is non-generic** | 这不是"非通用"，而是**双事实源风险**：ADS 的 `product_version` 是"Owner 在 Issue 里声明的版本"，与构建实际版本可以漂移而不被任何机器检查发现。 |
| **target abstraction** | Profile 声明 `product_facts.version { source: cmake-project-version \| changelog-header \| declared-in-work-item \| external }`；若声明为可验证源，则 Core 必须提供一致性检查（当前缺失）。 |
| **target layer** | `project-profile` + `ads-core`（一致性检查 contract） |
| **migration priority** | P2 |

### PA-QT-004 — machine_facts 绑定产品目录

| 字段 | 内容 |
|---|---|
| **current behavior** | `.agents/registry.json` → `authority.machine_facts = ["schemas/","src/","apps/","services/","tests/","CMakeLists.txt","CMakePresets.json","cmake/"]`；`authority.product_entry = "docs/README.md"`。 |
| **why it is non-generic** | "机器事实来源列表"是通用概念（Core 需要它来判断"什么是事实"）；具体列表是项目形状。 |
| **target abstraction** | Core：`facts_sources` 契约（类型 + 优先级 + 冲突解决）；Profile：具体路径与类型。 |
| **target layer** | `ads-core` + `project-profile` |
| **migration priority** | P1 |

### PA-QT-005 — 目录结构门禁把 Huayan 布局写成治理不变量

| 字段 | 内容 |
|---|---|
| **current behavior** | `tools/ci/structure_guard.py:30-109`：`FORBIDDEN_ROOT_DIRS`（`designer/runtime/core/design-system/charts`）、`FORBIDDEN_PATHS`（`src/i18n` → `apps/common/i18n`）、`REQUIRED_DIRS`（`apps/designer`、`apps/runtime`、13 个 `services/hy-service-*`、`src/**`、`schemas/**`、`assets/foundation`…）、`SERVICE_DIR_PATTERN=^hy-service-[a-z0-9-]+$`；`tools/architecture/boundaries.json:16-327`（Huayan 分层目录、`#973…#1036` 迁移议题号、`qt_forbidden_roots`）；`tools/docs/rules.json:9-327`（四语言 × 13 类目录名、14 个角色名、退役根）；`root-directory-manifest.json:5-141`（一级目录白名单 + `baseline_commit`）。 |
| **why it is non-generic** | 这些文件是**"治理形式通用 + 内容 100% Huayan"的典型**。它们位于治理工具树中，容易被误判为 ADS Core。 |
| **target abstraction** | 形式下沉为 Core（`RepositoryStructurePolicy` 求值器 + Profile 数据契约）；内容全部进 Profile（`repository.structure.{required_dirs, forbidden_paths, naming_patterns}`）。 |
| **target layer** | `project-profile`（内容）+ `ads-core`（求值器，可选） |
| **migration priority** | P1 |

---

## 9. Naming / Semantic Coupling（"看似通用、实含假设"）

### PA-SEM-001 — `Work Closure` / `Owner Gate` / `packet` / `carrier branch` / `writer fence` / `ready`

| 术语 | current behavior（证据） | why non-generic | target abstraction / layer | priority |
|---|---|---|---|---|
| **Work Closure** | `AGENTS.md:32-33`、`rules/autonomous-execution.md:81-137`（`Max Rounds=5`、`CLOSING→CLOSED`、退出态含 `needs-decision`）；由 `check_agent_root_contract.py:134-163` 以 28 个 marker 冻结 | 通用部分：有界轮次、DoD 硬停止、收敛判据、退出态。非通用部分：**固定 5 轮**、`CLOSING/CLOSED` 命名、假设"单一执行者能自行收敛" | Core：`BoundedExecution{max_rounds: from Profile, on_exhaustion: human-decision}` / `convergence criteria` / `exit states` 枚举；取值进 Profile | **P0** |
| **Owner Gate** | `AGENTS.md:18`；`skills/owner-gate/SKILL.md:34-38`；`work_control_v2.py:325 EXECUTABLE_GATES=("not-required","approved")`；`prepare_ready.py:196-198` 强制 `approved` | 通用部分：**Human Decision Gate** 必须存在且 AI 不可自批。非通用部分：假定存在"真人 Owner/PO"作为**唯一**裁决者；假定 Owner 是组织角色而非 Authority | Core：`HumanDecisionGate{decision_source, authority, record_format, cannot_be_self_granted}`；"Owner" 改为可配置角色 → Profile | **P0** |
| **HR-DEV-01** | `native_v2_roles.py:42`、`check_owner_delegation_gate.py:22` | 见 PA-EX-006 | 同 PA-EX-006 | **P0** |
| **Atomic Task Gate** | `AGENTS.md:18`；`skills/atomic-task-gate/SKILL.md:39-52` | 通用部分：任务准入（可执行/唯一 route/唯一 owner）。非通用部分：假定"单分支/单 PR/单验证闭环"是原子的判据 | Core：`Atomicity` 判据 = 单一 ownership + 单一 produces + 可判定的 DoD；交付形状（branch/PR 数量）由 Profile 约束，不参与 atomicity | **P0** |
| **packet**（Local Execution Packet） | `rules/ai-collaboration.md:14,41-51`、`rules/owner-execution-delegation.md:354-367` | 通用部分：一次有界执行 = 一个 contract。非通用部分：假定"本地 Agent 只能消费唯一包"、"包是 Issue 内的 JSON 块" | Core：`ExecutionContract`；序列化载体中立（JSON/YAML/Provider comment 皆可） | **P0**（已部分达成：HY-EC-001） |
| **ready / Ready Queue** | `rules/result-publication.md:59-67`、`rules/ai-collaboration.md:78-87`、`native_queue()`（`work_control_v2.py:405-456`） | 通用部分：可消费工作集合。非通用部分：假定 Owner→Developer 存在**唯一派发事件**；假定队列位于 GitHub Ready Queue | Core：`WorkQueue` 求值器（已有）；队列**存储**归 Provider Binding；派发模型由 Profile 定义 | P1 |
| **carrier branch** | `rules/owner-execution-delegation.md:273-296`、`rules/git-review-rules.md:107-114` | 通用部分：work-context ↔ branch 的临时绑定。非通用部分：命名与"必须绑定唯一 carrier PR" | 见 PA-GL-003 | P1 |
| **accepted control-plane** | `AGENTS.md:11,34,94`、`rules/owner-execution-delegation.md:271-298` | 通用部分：**"工作分支上的治理文件不构成 Authority"**——这是 ADS 最有价值的原则之一。非通用部分：假定它是 `origin/main` | Core：`ControlPlaneSelector` 契约 + "只有 selector 的输出是 Authority" 不变量；取值进 Profile | **P0**（见 PA-TOP-006） |
| **writer fence** | `AGENTS.md:67`、`rules/local-execution-hygiene.md:86`、`workspace_entry.py:414-415` | 通用部分：同一 mutable workspace 同时只允许一个 source writer，用机械 fence 强制。非通用部分：fence 载体固定为 `.git/` 下特定文件 | Core：`WriterFence` 契约；实现可由 identity_store 提供 | P1 |
| **Role-first Authority** | `AGENTS.md:80,84-100`、`rules/owner-execution-delegation.md:16-44` | **本身即为通用原则**（Authority 只来自角色分配，不由 location/model/provider 派生）。需要从 Huayan 文档中提升为 ADS Authority Model | Core：`AuthorityModel` | **P0** |
| **`N >= 1`（Agent 数量中立）** | `AGENTS.md:89`、`rules/owner-execution-delegation.md:260-269` | 通用原则 | Core：`Executor` 基数为 1..N，不从 location/provider 派生 Affinity | P1 |
| **`RESULT0` / `agent-result/v1`** | `rules/result-publication.md:8,24-47` | 通用部分：canonical result 必须发布 + readback 验证。非通用部分：receipt 码名与 marker 字面量 | Core：`ResultPublication` 契约 + `ReceiptCode`；字面量可 Profile 化 | P1 |
| **private-repository CI freeze** | `AGENTS.md:72` | 见 PA-CI-001 | 同 PA-CI-001 | **P0** |

### PA-SEM-002 — wire marker 与 identity schema 携带项目名

| 字段 | 内容 |
|---|---|
| **current behavior** | `huayan-work-control:v2` / `huayan_work_control_v2`（`work_control_v2.py:22-23`）；`huayan-claim:v2`（`check_claim_arbitration.py:386-387`）；`huayan-acceptance:v2`（`acceptance_decision.py:22-23`）；`huayan-execution:v1`（`agent_result.py:24,67-72`）；`huayan-local-executor-identity.json` + schema（`workspace_entry.py:414-415`）；`HUAYAN-MANAGED:`（`adapter_render.py:77`）；`<!-- huayan:owner-gate-wecom-notified:v1 -->`（`scripts/ai/update_owner_gate_audit.py:11`）。 |
| **why it is non-generic** | marker 是**跨版本兼容锚点**，一旦 Consumer 数据中已有 `huayan-*` marker，改名会产生 schema 迁移成本。因此**必须在 M1 抽取前决定命名策略**，而不是抽取后再改。 |
| **target abstraction** | **A4-R5 修正**：canonical write marker = `hyagent-*`；legacy read alias = `huayan-*`；**禁止把 `ads-*` 作为新的长期 canonical**（ADS 是阶段名，不是协议名）。显式别名接受表 + schema/version（`hyagent-marker-namespace/v1`）；迁移机制记入 Version/Compatibility。见 `docs/migration/migration-blockers.md` §5。 |
| **target layer** | `ads-core`（命名与别名契约）+ `conformance` |
| **migration priority** | **P0** |

### PA-SEM-003 — 中文成为默认元数据语言

| 字段 | 内容 |
|---|---|
| **current behavior** | `check_github_metadata_language.py:16-46`（`CJK_RE`/`LATIN_RE` 比例判定，要求 CJK ≥ Latin/2）；`AGENTS.md:72` 的中文证据文本；`ready_admission.py:145-157` 解析中文事实行（`Work Type:` / `Product Stage:` / `Product Version:` / `Owner Gate:` 用**全角冒号**）；`runtime_gate.py:590-600` 匹配中文 Markdown 行。 |
| **why it is non-generic** | "元数据语言应有策略"是通用的；"必须中文"是组织取值。而**全角冒号 + 中文字段标题成为解析依赖**是更深的耦合。 |
| **target abstraction** | Profile：`i18n.metadata_language: {primary, allowed_scripts, ratio_rule}`；事实行改为结构化字段（消除语言依赖）。 |
| **target layer** | `project-profile` + `ads-core`（结构化事实） |
| **migration priority** | **P0**（因涉及 parser 重写，与 PA-PV-003 同批） |

### PA-SEM-004 — `.agents/` 与 `tools/ai-governance/` 被假定为知识/实现根

| 字段 | 内容 |
|---|---|
| **current behavior** | `registry.py:12 REGISTRY_PATH=".agents/registry.json"`；`control_plane_guard.py:10`；`local_execution_bootstrap.py:104-106`；`README.md:9`（"`.agents/registry.json` 是机器事实源"）。 |
| **why it is non-generic** | 目录名与位置是项目形状；ADS 需要允许 Consumer 使用 `.ads/` 或包内路径（M2 目标目录即 `.ads/{project-profile,rules,skills,integration}`）。注意：M2 规划的 `.ads/` 与当前 `.agents/` **语义不同但名字近似**，迁移时存在混淆风险。 |
| **target abstraction** | Profile：`knowledge.root` / `authority.control_plane_paths` / `core.install_path`。 |
| **target layer** | `project-profile` |
| **migration priority** | **P0** |

### PA-SEM-005 — 组织流程术语（Owner outcome-accountable、bounded execution、HR 收口）

| 字段 | 内容 |
|---|---|
| **current behavior** | `AGENTS.md:80-100`（11 条收敛目标）、`rules/owner-execution-delegation.md:74-80,216-258`（HR-01..HR-06 职责域、HR-DEV-01 有界执行）。 |
| **why it is non-generic** | `HR-01..HR-06` 是组织职责划分。但其中三条原则是**通用的**：(1) Owner 对结果负责；(2) 委派执行必须 bounded；(3) capability 不产生 Authority。 |
| **target abstraction** | Core：`OutcomeAccountability` / `BoundedExecution` / `CapabilityVsAuthority` 三条不变量；`HR-*` 职责域进 Profile。 |
| **target layer** | `ads-core`（不变量）+ `project-profile`（职责域） |
| **migration priority** | **P0** |

### PA-SEM-006 — `check_agent_root_contract.py`（56KB）把 Huayan 根契约冻结为不变量

| 字段 | 内容 |
|---|---|
| **current behavior** | `FROZEN_RULES`（`:237-247`）、`MIGRATION_GROUPS`（`:214-227`）、`WORK_CLOSURE_RULE_ANCHORS`（`:119-163`）、`RULE_ANCHORS`（`:976-984`）、`FROZEN_ROUTES`（`:251`）；57KB 的冻结矩阵。 |
| **why it is non-generic** | 该检查器的**机制**（"根契约体积上限 + 锚点存在性 + route/scope 冻结快照"）是通用的治理自保护设计；**内容**（Huayan 的 102 行契约与 8 个 route）是项目形状。 |
| **target abstraction** | 机制下沉为 `conformance` 通用检查器；内容（anchors、frozen routes）由 Profile/Registry 数据提供。 |
| **target layer** | `conformance` + `project-profile` |
| **migration priority** | P1 |

### PA-SEM-007 — 组织通知渠道（企业微信）进入治理链

| 字段 | 内容 |
|---|---|
| **current behavior** | `scripts/ai/notify_wecom_owner_gate.py:65-105`（webhook 环境变量 `WECOM_OWNER_GATE_WEBHOOK`/`WECHAT_WORK_BOT_WEBHOOK`/`WECOM_WEBHOOK_URL`）、`send_wecom_notification.py:13-55`、`classify_owner_gate.py:103`（`【Huayan｜…】` 通知体、自实现 YAML 子集解析）、`owner-gate-wecom-notify.yml:185`（`--project "Huayan"`）、`.github/ai-governance/owner-gate-policy.yml`（标签/严重度）。 |
| **why it is non-generic** | 通知渠道是组织集成。且该层与 `owner-gate-policy.yml` 的 Huayan 专有 owner-gate 语义耦合，需要同时抽象"通知渠道"与"policy 标签本体"两个维度。 |
| **target abstraction** | Profile：`integrations.notifications: [{kind, target_ref, template}]`；Core 只定义"Human Decision 必须可达"的契约；自实现 YAML 子集解析器应替换为标准 YAML 库。 |
| **target layer** | `project-profile` |
| **migration priority** | P2 |

---

## 10. 工程知识资产耦合（Knowledge 平面）

### PA-KB-001 — 3 个 Rule 未登记 registry，导致无法被 policy 强制

| 字段 | 内容 |
|---|---|
| **current behavior** | `.agents/rules/` 有 13 个文件，registry `rules[]` 只登记 10 个；缺 `local-execution-hygiene.md`、`owner-execution-delegation.md`、`result-publication.md`。`check_policy_enforcement_coverage.py:141-164` 通过 `rule:<id>` 绑定，因此这 3 个 Rule **无法进入 enforcement coverage**。 |
| **why it is non-generic** | 不是"非通用"，而是**治理完整性缺口**：这 3 个 Rule 恰好是 ADS 的核心（Owner Authority / Local Execution Hygiene / Result Publication），却最缺乏机器强制。 |
| **target abstraction** | 统一 Rule Registry schema（Core），要求**每个 Rule 必须有覆盖状态**（`enforced` / `partially-enforced` / `advisory-only` 显式声明），禁止"未登记即存在"。 |
| **target layer** | `ads-core`（Rule 契约）+ `conformance` |
| **migration priority** | **P0**（否则迁移后会复制"无强制的核心规则"） |

### PA-KB-002 — Rule 契约只有 YAML front matter，无统一 Schema

| 字段 | 内容 |
|---|---|
| **current behavior** | `.agents/rules/*.md` 使用非统一 YAML front matter（`ai-collaboration.md:1-11`；`git-review-rules.md`；`owner-execution-delegation.md`）；Rule 的 `id/path/status/owner/risk/conflicts_with` 定义在 registry 中，而非 Rule 自身。Skill 的 `ownership/produces/handoff_to` 定义在 Skill front matter（AT-07A/07B 已机器化）。 |
| **why it is non-generic** | ADS 的 Knowledge 平面要求 Rule/Skill/Pattern/Recipe/FailureSignature/ADR/TaskTemplate 都有统一 `id/version/applicability/provenance/validation/lifecycle/portability`（技术架构 §8）。当前 Rule 缺 Schema，Skill 有部分 front matter。 |
| **target abstraction** | 六类知识对象统一 Schema（Core）；front matter 迁移为统一字段名；`provenance` 强制（`source_project`、`source_task`、`portability_level`）。 |
| **target layer** | `ads-core`（Knowledge Schema）+ `knowledge`（内容） |
| **migration priority** | **P0** |

### PA-KB-003 — Skill `provenance` / `portability` 缺失

| 字段 | 内容 |
|---|---|
| **current behavior** | Skill front matter 有 `status/category/risk/owner_gate/ownership/produces/handoff_to`（registry `skills[]`），但**无 `provenance`（来源项目/任务）、无 `portability_level`、无 `applicability`、无跨项目验证标记**。 |
| **why it is non-generic** | 技术架构 §8.3 明确要求 provenance 与 portability，否则"把 Huayan 局部做法固化成全局 Skill"的风险无法机器防御。当前 35 个 Skill 中，Qt/Huayan 专属与通用技能**在机器上无法区分**（只能靠人读正文）。 |
| **target abstraction** | 每个知识对象强制 `provenance{source_project, source_refs[], portability_level: project\|org\|generic, validated_consumers[]}`。 |
| **target layer** | `ads-core` |
| **migration priority** | **P0** |

### PA-KB-004 — 用 Prompt 代替强制 Policy（覆盖缺口）

| 字段 | 内容 |
|---|---|
| **current behavior** | 13 个 Rule 的强制状态：强强制 4 个（`git-review` / `evidence-format` / `wbs-governance` / `ai-collaboration`）；部分 4 个（`autonomous-execution` 仅 marker 存在性、`documentation-governance` 仅 marker + docs 工具、`qt-cmake-qml` 仅构建入口、`security` 仅外部能力 owner-gate + checker 零副作用单测）；**纯 Prompt 2 个**（`huayan-project`、`documentation-rules`）；运行时强制但**未纳入 governance profile** 3 个（`local-execution-hygiene` / `owner-execution-delegation` / `result-publication`）。 |
| **why it is non-generic** | 架构红线 #3："不用 Prompt 代替强制 Policy"。当前 13 个 Rule 中只有 4 个真正被机器强制。 |
| **target abstraction** | Rule 声明 `enforcement: {mode, executors[], profile_membership}`；`check_policy_enforcement_coverage.py` 扩展为"禁止 advisory-only 的核心规则"。 |
| **target layer** | `ads-core` + `conformance` |
| **migration priority** | **P0** |

### PA-KB-005 — `autonomous-execution.md` 身份自相矛盾

| 字段 | 内容 |
|---|---|
| **current behavior** | `rules/autonomous-execution.md:3` 自述 "redirected compatibility rule"，声明旧自治语义失效；但同一文件 `:81-137` 是 **Work Closure A~D 的唯一事实源**，被 `check_agent_root_contract.py:134-163` 以 28 个 marker 冻结。 |
| **why it is non-generic** | 一个文件同时声明"我已重定向"与"我是唯一权威"，属于**两个互相冲突的 canonical 定义**（Stop Condition 之一）。这直接影响 M1：无法判定 Work Closure 语义应从哪里抽取。 |
| **target abstraction** | 拆分：`rule.work-closure`（Core，权威）+ `rule.autonomous-execution`（LEGACY，纯 redirect）。 |
| **target layer** | `ads-core`（拆分后） |
| **migration priority** | P0 —— **HD-01 = DECIDED**（`skawu/ADS#4`）：拆出独立 `rule.work-closure`，`autonomous-execution.md` 降级为纯 compatibility redirect；`max_rounds` 属 Work Contract / Goal Envelope；V4 保留 `CLOSING/CLOSED`；state 语义名不得由 Project Profile 重定义。剩余为 M1B 实现工作。 |

### PA-KB-006 — 文档治理双轨（产品文档 vs Agent 资产）

| 字段 | 内容 |
|---|---|
| **current behavior** | 第一套：`docs/README.md:16-21`、`docs/manifest.yaml`、`tools/docs/rules.json:9-327`、`tools/docs/inventory.py:60-118`（14 个 Huayan 角色）、`tools/docs/validate_docs.py`。第二套：`AGENTS.md` + `.agents/registry.json`。接口只有 `docs.formal` route + `scope.formal-docs` + `formal-docs` profile。`tools/ai-governance/` 下**又有一套** `check_doc_links.py` / `check_doc_metadata.py` / `check_doc_status.py`。 |
| **why it is non-generic** | 三处实现同一能力（文档检查），且 `rules/documentation-rules.md`（`needs-review`）与 `docs/manifest.yaml` 的 frontmatter 契约格式不一致 → 治理漂移。 |
| **target abstraction** | Core：`KnowledgeObject` 包含文档治理对象；文档检查能力唯一化；两套事实源的边界写入 Profile（`knowledge.documentation_root`）。 |
| **target layer** | `ads-core` + `project-profile` |
| **migration priority** | P2 |

### PA-KB-007 — registry 的 route 定义携带产品技术栈

| 字段 | 内容 |
|---|---|
| **current behavior** | `registry.task_routes[]` 8 条：`governance.agent-assets`、`code.cpp`、`ui.qml`、`build.cmake`、`docs.formal`、`architecture.design`、`review.pr`、`release.delivery`；`validation_profiles[]` 7 条：`governance/formal-docs/cpp-code/qml-ui/cmake-build/review/release`（含 `build.cmd verify --scope ...` 命令与 `docs/zh-CN/07-开发指南/统一构建使用指南.md` 路径）；`deprecated_references` 含 `SCADARuntime`、`huayan_build.py`、`FETCHCONTENT_SOURCE_DIR_SPDLOG`、`cmake --build build`。 |
| **why it is non-generic** | Route 的**装配机制**通用；`ui.qml`/`build.cmake`/`cpp-code` **是技术栈取值**。第二个 Consumer（非 Qt）要么新增 route（修改 Core Registry schema）要么复用 `code.cpp`（语义错位）。 |
| **target abstraction** | Core：Route 只是 `{id, rules[], skills[], profile, facts_sources[], stop_conditions[], phase_skills{}}` 的数据；Route **集合**由 Profile 提供（`profiles.routes[]`）。Core 提供 `governance.*`（元治理）route 与装配求值器。 |
| **target layer** | `ads-core`（装配）+ `project-profile`（route 集合） |
| **migration priority** | **P0** |

---

## 11. Conformance 资产耦合

### PA-TS-001 — 约 1/3 测试是 Huayan 冻结矩阵

| 字段 | 内容 |
|---|---|
| **current behavior** | 59 个测试中约 16 个断言 `.agents/` 冻结矩阵（`test_agent_root_contract.py` 722 行、`test_agent_phase_loading.py` 528、`test_agent_skill_lifecycle.py` 437、`test_agent_context.py` 477、`test_agent_projection.py` 413、`test_agent_adapter_render.py` 529、`test_core_skill_boundaries.py` 940、`test_git_delivery_boundaries.py` 1351、`test_instruction_scopes.py` 532、`test_policy_enforcement_coverage.py` 261、`test_governance.py` 682、`test_preflight_registry.py` 198、`test_wbs_governance_contracts.py` 137、`test_developer_generic_trigger.py` 174、`test_private_repo_ci_status_policy.py` 51、`test_sync_project_options.py` 128）。 |
| **why it is non-generic** | 冻结矩阵的**机制**（"治理资产不可无声漂移"）是 ADS 最有价值的通用设计之一；**内容**（Huayan 的 route/skill/scope 矩阵与 8 个 route）是项目形状。 |
| **target abstraction** | 拆成两个套件：`ads-core-conformance`（注入 fixture）与 `<project>-frozen-matrix`（项目侧）。后者**不迁移**，但**冻结机制**迁移。 |
| **target layer** | `conformance`（机制）+ `project-profile`（矩阵数据） |
| **migration priority** | **P0** |

### PA-TS-002 — 无 `conftest.py`，双框架并行

| 字段 | 内容 |
|---|---|
| **current behavior** | `tools/ai-governance/tests/` 无 `conftest.py`；58 个 `test_*.py` 中 48 个导入 `unittest`、6 个导入 `pytest`（另有 `__init__.py`，目录共 59 个 `.py`），靠 `ai-governance-smoke.yml:37-63` 两段显式枚举运行。 |
| **why it is non-generic** | Consumer 无法用单一命令运行 ADS conformance。 |
| **target abstraction** | 统一 pytest + `conftest.py` + 单一 `validation_tiers` 入口。 |
| **target layer** | `conformance` |
| **migration priority** | P1 |

### PA-TS-003 — conformance 检查器依赖仓库内相对路径与 `sys.path` 注入

| 字段 | 内容 |
|---|---|
| **current behavior** | 每个 `check_*.py` 头部 `SCRIPT_DIR = Path(__file__).resolve().parent; sys.path.insert(0, str(SCRIPT_DIR))`（如 `check_agent_tool_neutrality.py:15-17`）；`local_execution_adapter.py:52-54` 同；`ai-governance-smoke.yml:37` 设 `PYTHONPATH: tools/ai-governance`。 |
| **why it is non-generic** | Standalone Packaging（M5）要求 ADS 作为独立包安装；相对路径 + `sys.path` 注入在安装后失效。 |
| **target abstraction** | 正式 Python 包结构（`ads/`）+ 可安装 entry points（`ads check ...`）。 |
| **target layer** | `ads-core`（packaging）+ `conformance` |
| **migration priority** | **P0**（否则 M1 抽取后无法运行核心测试——M1 Exit Criteria 明确要求这一点） |

### PA-TS-004 — `check_core_skill_boundaries.py` 同时冻结 Core 契约与产品构建栈

| 字段 | 内容 |
|---|---|
| **current behavior** | 同一 60KB 文件既冻结 4 个 Core Skill 的 `ownership/produces/handoff_to`（AT-07A，`:1052-1095`），又冻结 CSB090 `build.cmd` 唯一入口（`:53-58`）与 `qt-cmake-qml-rules.md` 锚点（`:1034-1050`）。 |
| **why it is non-generic** | 见 PA-QT-001。 |
| **target abstraction** | 拆为 `conformance/skill-contract-check`（Core）与 `project/toolchain-entry-check`（Profile）。 |
| **target layer** | `conformance` + `project-profile` |
| **migration priority** | **P0** |

---

## 12. Platform-Neutrality 正向资产（应保留并提升）

审计同样发现 Huayan 已经做出了**若干真正通用且质量高的设计**，这些是 M1 的主要抽取价值：

| 资产 | 位置 | 为何是真正的通用能力 |
|---|---|---|
| 纯门判定器（无 I/O） | `runtime_gate.py:1148-1534` | 门判定与事实获取彻底分离；可直接注入 fixture 测试 |
| 稳定门码带（GATE0/101-147、151-158、161-168、ODG0/101-106、PACKET-*、EVIDENCE-*、SA-*、CSB090） | 多处 | 机器可判定的失败签名词汇表，是可跨项目复用的 Failure Signature 基础 |
| Gate receipt + 请求指纹（exactly-once） | `runtime_gate.py:1547-1675` | 解决"同一请求重复放行"的通用问题 |
| machine-state record（中立 schema） | `runtime_gate.py:1705-1957` | 把"权威状态"从平台字段中解耦 |
| Claim 确定性仲裁（append-only，无本地 DB） | `check_claim_arbitration.py:190-226,462-488` | 无需中心化锁的通用并发治理 |
| Lease 语义（过期只释放资格，不授权删除远端工作） | `check_claim_arbitration.py:168-294` | 有意的安全设计，通用性强 |
| Evidence manifest + 接受侧复评（防漂移） | `work_control_v2.py:628-732` | "记录需求 ≠ 规范投影"是通用防漂移模式 |
| N/A 豁免必须回溯到既有 authority 事实 | `native_v2_roles.py:122-153` | 防止自批豁免 |
| Policy-as-Code 覆盖检查 | `check_policy_enforcement_coverage.py` | 直接对应"不用 Prompt 代替 Policy"红线 |
| Tool-neutrality 检查器 | `check_agent_tool_neutrality.py` | 明确禁止 canonical Rule/Skill 依赖工具私有根；**本身就是 ADS 需要的 conformance** |
| Observable process 契约 | `observable_process.py` + `AGENTS.md:36-48` | START→PROGRESS→DONE 与 <3s heartbeat，通用性强 |
| Validation tier + 确定性 runner | `validation_tiers.py`、`validation_runner.py` | 无 shell、逐检查 rc、wall deadline |
| 控制面与工作分支分离 | `AGENTS.md:94`、`local_execution_*` | ADS 最有价值的不变量之一 |
| Role-first Authority / capability ≠ authority | `AGENTS.md:80,84-100` | 通用 Authority 原则 |
| 知识资产生命周期枚举 | `registry.status_values` + `README.md:106-115` | `active/restricted/manual-only/redirected/retired/needs-review` 可直接演进为 ADS 的 `LOCAL→CANDIDATE→ACCEPTED→DEPRECATED/REJECTED` |
| 冻结矩阵自保护机制 | 多个 `check_agent_*.py` | 防治理资产无声漂移，通用机制 |
| Adapter projection（canonical=false + dry-run） | `projection.py`、`render_agent_adapter.py`、`.agents/adapters/manifest.json` | 工具适配与规范源分离，通用性强 |
| REDIRECT 模式（`replaced_by`，禁止环） | registry `skills[]`、`check_agent_skill_lifecycle.py` | 知识资产迁移的通用机制 |

---

## 13. 必须回答的 9 个问题

### Q1. 哪些是真正 Generic ADS Core？

见 `huayan-source-inventory.md` 中 `classification = ADS_CORE` 的 **82 条**（分类累加口径）。按价值排序的前 10 个模块：

1. **纯门判定器** `runtime_gate.py:1148-1534`（含 `evaluate_dispatch_round` / `evaluate_switch_work` / `evaluate_create_branch` / `evaluate_create_pr` / `evaluate_scope_mutation` / `evaluate_convergence` / `evaluate_enter_task`）
2. **状态机转移表** `work_control_v2_owner.py:252-608`（含 result-rebind、convergence-correction、终态不可逆）
3. **WorkControl v2 模型与解析** `work_control_v2.py:62-224`（去 Provider 字段后）
4. **Claim/Lease 仲裁** `check_claim_arbitration.py:168-294,386-488`
5. **Evidence manifest + 复评** `work_control_v2.py:628-732` + `native_v2_roles.py:122-153`
6. **Gate receipt + fingerprint** `runtime_gate.py:1547-1675`
7. **machine-state record** `runtime_gate.py:1705-1957`
8. **Policy-as-Code 覆盖 + tool-neutrality 检查器** `check_policy_enforcement_coverage.py`、`check_agent_tool_neutrality.py`
9. **Observable process + validation runner/tier** `observable_process.py`、`validation_runner.py`、`validation_tiers.py`
10. **控制面/工作分支分离 + workspace entry gate + writer identity** `workspace_entry.py`、`control_plane_guard.py`、`temp_workspace_guard.py`

### Q2. 哪些只是 Huayan Project Profile？

**39 条 `HUAYAN_ONLY` + 25 条 `PROJECT_PROFILE`**，典型：

- 仓库/项目身份（`skawu/huayan`、Project #2）、`.agents/` 与 `tools/ai-governance/` 路径、`root-directory-manifest.json`
- 分支命名（`governance/{issue}-{work_goal_id}`、`feature/*`、`release/ads-v*`）、`develop`/`main` 双层 truth
- Qt/CMake/QML 规则、`build.cmd` 唯一入口、`HUAYAN_REQUIRED_QT_VERSION 6.8.3`、QML token discipline
- 角色码 `HR-01..HR-06` / `HR-DEV-01`、Owner Gate 标签策略、企业微信通知
- 产品领域：`schemas/**`、`.hy` ProjectDocument、IEC 61499 边界、行业套件
- 私仓 CI 政策取值、元数据中文策略取值
- registry 的 8 个 route 与 7 个 validation profile 的**内容**（机制属 Core）

### Q3. 哪些是 GitHub Provider 实现？

**25 条 `PROVIDER_BINDING`**，核心是：

- `github_store.py`（唯一生产 I/O 边界，45KB）
- `prepare_ready.py` / `prepare_ready_v2.py` / `sync_project_options.py` / `Sync-ProjectState.ps1`（ProjectV2 读写）
- `ready_admission.py:59-82,240-302`（ProjectV2 GraphQL 读）
- `runtime_gate.py:349-740, 956-1142`（GitHub + Markdown 形状解析与 resolver）
- 各 `native_v2*` / `owner_dispatcher*` 中的 `gh api` 调用点
- `.github/workflows/ai-*.yml`（Actions 作为 gate 执行绑定）
- `native_v2.py:128-162`（`search/issues` 自由文本查询）

### Q4. 哪些是未来 HyAgent Engineering Knowledge？

按目标知识类型归类（来源见 `huayan-source-inventory.md` §12）：

| 知识类型 | 候选来源 | 迁移形态 |
|---|---|---|
| **Rule** | `evidence-format.md`、`git-review-rules.md`、`security-rules.md`、`documentation-governance.md`、`ai-collaboration.md`、`local-execution-hygiene.md`、`result-publication.md`、`wbs-governance.md` | `knowledge/rules/<id>.md` + 统一 front matter |
| **Skill** | 12 个通用 Skill：`audit`、`code-review`、`git-commit`、`pr`、`pr-narrator`、`planning`、`validation`、`context-pruning`、`docs-migration`、`docs-whisperer`、`retrospective-bot`、`spec-aligner`（+ `coding`/`debug-radar`/`repo-cartographer` 需技术栈参数化） | `knowledge/skills/<id>/SKILL.md` |
| **Pattern** | `.agents/examples/wbs/*`（好/坏 WBS 模式）、`memory/topics/architecture.md:20-24`（"已有实现 ≠ 已完成"）、`memory/MEMORY.md:21`（收尾纪律） | `knowledge/patterns/<id>.md` |
| **Validation Recipe** | `evidence-format.md` 四态、`validation_tiers`、`observable_process` 契约、`check_text_encoding.py`、失败分类 Recipe（`known-defects.md:35`） | `knowledge/recipes/<id>.md` |
| **Failure Signature** | 全部门码带（GATE*、SA-*、CSB*、ODG*、PACKET-*、EVIDENCE-*、`B-PR-*`、`R0xx`）+ `memory/topics/known-defects.md` | `knowledge/failure-signatures/<code>.md` |
| **ADR** | `.github/architecture/adr-registry.json` 的**注册表机制** + `ADR-HY-016`（只读接口面/不新增部署单元/独立契约版本轴） | `knowledge/adr/` + Registry |
| **Task Template** | `atomic-task-plan.md`、`issue-intake.md`、`WBS_ISSUE_TEMPLATE.md`、`WBS_REVIEW_TEMPLATE.md`、`agent-result.md`、`agent-task-relay.md`、`review-evidence.md`、`PR_TEMPLATE.md`、`pr-writeback.md`、`AGENTS.template.md`、`RETROSPECTIVE_TEMPLATE.md`、`TECHNICAL_PROPOSAL_TEMPLATE.md` | `knowledge/templates/<id>.md` |

### Q5. 哪些应该废弃？

- **7 个 dry-run skeleton 单元（8 个文件；`generate_action_plan.py` / `apply_action_plan.py` 合并为同一单元）**：`check_merge_gate.py`、`validate_issue.py`、`write_audit_record.py`、`sync_current_state.py`、`collect_baseline.py`、`classify_pr.py`、`generate_action_plan.py` / `apply_action_plan.py`（全部 `"status":"skeleton"`）
- **v1 契约面**：`check_execution_contract.py` 整体、`runtime_gate.py:1959-2489`（legacy bootstrap）、`prepare_ready.py:132,199` 的 `defined`/`admission-pending`
- **7 个 redirect Skill**（`ui-ux-pro-max`、`ci-workflow-review`、`issue-splitter`、`issue-triage`、`local-validation`、`pr-review`、`security-buddy`）作为 ADS 概念
- **6 条 DEPRECATED**：`documentation-rules.md`、`huayan-project-rules.md`（降级为 Profile）、`product_task.yml:70-76` 死链、`autonomous-execution.md` 的身份冲突、`merge-gate-report.schema.json` 的 `ci_status` 假设、`openspec-change.md`
- **`tools/ai-governance/README.md`**（自述 "Huayan AI Project OS"，与现行语义冲突）
- `check_native_v2_cutover.py` / `native_v2_migrate.py`（cutover 完成后无长期价值）

### Q6. 哪些概念名称看似 Generic、实际仍带 Huayan 假设？

**13 个**（详见 PA-SEM-001）：`Work Closure`（固定 5 轮 + `CLOSING/CLOSED`）、`Owner Gate`（假定真人 Owner 是唯一裁决者）、`HR-DEV-01`/`HR-01..06`、`Atomic Task Gate`（atomicity 判据含单分支/单 PR）、`packet`（假定唯一包 + Issue JSON 载体）、`ready`（假定唯一派发事件 + GitHub 队列）、`carrier branch`、`accepted control-plane`（假定 = `origin/main`）、`writer fence`（假定载体为 `.git/` 特定文件）、`Role-first Authority`（原则通用但绑定 HR 角色码）、`N >= 1`、`RESULT0`/`agent-result/v1`（字面量）、`private-repository CI freeze`（政策原则通用、取值项目化）。

另加 2 个机制名：`instruction_scopes`（全部 `shadow`，语义未定，见 UNKNOWN）、`temporary_helper_budget = 0`（取值项目化）。

### Q7. 当前是否存在阻止未来 GitLab/GitCode consumer 的设计？

**存在，且是硬阻断：8 类 / 15 项耦合**（下文逐项枚举；件数按 PA-* 去重计数）：

1. **无 Provider 抽象**：`GitHubStore` 无法替换（PA-PV-001）；`gh` CLI 与 REST/GraphQL 端点内联（PA-PV-004/005）；`gh` 存在性成为前提（PA-EX-003）。
2. **Provider 对象进入 Core 模型**：`issue: int`、`dependencies.prs`、`github_parent_number`、`correction.pr`（PA-PV-002/012）。
3. **ProjectV2 成为准入必要条件**：Ready 准入直接消费 Project facts（PA-PV-010）；字段名含中文与产品语义（PA-PV-009）。
4. **GitHub Markdown 形状成为事实解析依赖**：全角冒号 + `Work Goal ID：` + `Round N/M` 文本行（PA-PV-003）；中文元数据策略（PA-SEM-003）。
5. **证据载体固定为 GitHub comment**：claim/result/acceptance/work-control 四种 marker 全部是 comment（PA-PV-008）。
6. **CI 绑定 GitHub Actions**：9 个 workflow 承载 gate（6 个 `ai-*.yml` + `project-state-sync` / `owner-gate-wecom-notify` / `text-encoding-check`），且 private-repo CI 政策把 "不查 CI" 写成 Core 证据文本（PA-CI-001/002）。
7. **`search/issues` 自由文本搜索被当作理所当然**（PA-PV-006）。
8. **分支/PR 1:1:1 契约**（PA-GL-001）。

### Q8. 当前是否存在阻止非 Qt、非单仓库项目的设计？

**存在，硬阻断：6 类 / 11 项耦合**（下文逐项枚举；件数按 PA-* 去重计数；`补充` 段的 PA-TOP-002 为旁证，不计入）：

1. **非 Qt 阻断**：`coding`/`validation`/`code-review` 三个 Core Skill 被强制保留 `build.cmd` 契约（PA-QT-001 / PA-TS-004）——这是**最严重的**，因为它以 Core 契约的名义固化产品构建命令。
2. **非单仓库阻断**：`repository_profile` 只能表达一个 `owner/name`（PA-TOP-001）；`origin`/`main`/`refs/remotes/origin/main` 三处常量（PA-TOP-004/005/006）；`CONTROL_PATHS`/`REGISTRY_PATH` 硬编码（PA-TOP-003）。
3. **`1 Task = 1 PR` 阻断**：registry 冻结 `one_issue_one_open_pr`，代码断言 `len(open_prs) != 1`（PA-GL-001）。
4. **route/validation profile 集合阻断**：8 个 route 与 7 个 profile 是技术栈取值，非 Qt 项目要么改 Core schema 要么语义错位复用（PA-KB-007）。
5. **目录/结构不变量阻断**：`structure_guard.py` / `boundaries.json` / `docs/rules.json` / `root-directory-manifest.json` 的内容被当作治理不变量（PA-QT-005）。
6. **术语阻断**：`Atomic Task Gate` 的 atomicity 判据含"单分支/单 PR"（PA-SEM-001）。

**补充**：Huayan 自身已经违反单仓库假设（5 个 submodule，PA-TOP-002），说明"单仓库假设"甚至无法描述其宿主项目。

### Q9. Freeze 后最小 Exact Provenance Extraction 集是什么？

**定义**（与 `migration/huayan-extraction-manifest.yaml` 的 `extraction_set_definition` 完全一致，可机器判定）：

1. `status == ready`（所有 prerequisite 已解决、不存在 unresolved dependency、不依赖未建立的 Schema/Contract/Decision）；
2. `provenance.confidence == exact`（source_path 在 `source_head` 可精确定位，且已通过存在性校验）；
3. `normalization == normalized`（**不得**把只能原始留档的知识文件计入）。

**结果：23 条**——全部为 `ads-core` 层（`knowledge` 层 0 条，原因见下）。

**另一个必须区分的结果：raw capture 集 = 69 条**
（`raw_capture_ready == true` ∧ `confidence == exact`）——可立即把源文件**逐字留档**到 ADS 的 provenance 区，
但**不得**成为正式 Knowledge Object，也不计入 minimal_exact。

> **口径修正说明（A4）**：本节在 A1/A2 写作"34 条"、在 A3 写作"54 条"，两者都建立在"只要没有 `bl:*` 即算 ready"的宽松口径上。
> A4 按 dependency closure 重算后为 **23 条**。**29 个知识资产 unit 全部降级为 `ready-raw`**，原因是它们依赖尚未建立的
> Knowledge Object 统一 Schema（BL-10）——可以先留档，但不能成为一等对象。该修正**不改变 ADS V4.0 closure scope**。

**由 `ready` 降级的 unit（A3 → A4）**：

| unit | 降级原因 |
|---|---|
| `HY-EC-007`（`agent_governance/context.py`） | 依赖 `schema:knowledge-registry`（Context 装配消费 registry 的 route/scope） |
| `HY-EV-011`（`agent_governance/observable_process.py`） | 依赖 `profile:executor`（可执行/壳层约束依赖尚未建立的 Executor Profile 键） |

**29 个 `ready-raw` 的来源**：A3 中 27 个 `ready` 的 KNOWLEDGE unit + `HY-EV-013` + `HY-GL-008`。

**规模估算**：minimal_exact 的 23 个 unit 全部落在 `ads-core` 层，对应源文件为 `tools/ai-governance/` 中的纯函数 / 模型 / 契约片段（按 manifest `source_selector` 区间累计）；raw capture 集的 69 个 knowledge unit 对应 `.agents/` 下的知识资产文件，仅做逐字留档，不计入体量估算。

**最小集不包含**（必须等 M1 重构后再抽取，或永不迁移）：

- `runtime_gate.py` 整体（只取 `:1148-1534` 与 `:1547-1957` 分区）
- `work_control_v2.py` 整体（只取 `:62-224`、`:405-732`，需先去 Provider 字段）
- `github_store.py` 整体（先定义 `ProviderStore` 接口）
- `self_discovery_core.py`（105KB，Provider 判定未决，UNKNOWN HY-UK-004）
- `local_execution_adapter.py` / `local_execution_bootstrap.py`（121KB，UNKNOWN HY-UK-003）
- 所有 16 个 Huayan 冻结矩阵测试
- 所有 `.github/workflows/ai-*.yml`

---

## 14. 移植性风险热力图（按目标层）

| target layer | 条目数 | 其中 P0 | 主要风险 |
|---|---:|---:|---|
| `ads-core` | 34 | 18 | Provider 对象进入模型；`1:1:1` 契约；`main`/`origin` 常量；Authority 角色码；marker 改名成本 |
| `provider-binding` | 19 | 5 | 无 Provider 接口；`gh` 深耦合；GraphQL/Markdown 形状内联 |
| `project-profile` | 17 | 6 | 项目取值目前散落在 Core 代码中，需先设计 Profile V1 schema |
| `knowledge` | 16 | 5 | Rule 无统一 Schema；Skill 无 provenance/portability；Rule 未登记 |
| `conformance` | 9 | 4 | 冻结矩阵与产品绑定；双框架；`sys.path` 依赖；无 packaging |
| `hyagent-backlog` | 3 | 0 | token budget、model pricing、自动经验提炼 |
| `excluded` | 6 | 0 | 产品 CI、文档治理、设计语料、openspec |

**P0 层出现次数合计 38**（同一耦合可影响多个目标层），对应 **31 个唯一 P0 耦合条目**。

其中 **27 项被 14 个 M1 blocker 覆盖**，另 **4 项为 P0 但不阻断首批抽取**（`PA-CI-001`、`PA-GL-002`、`PA-SEM-001`、`PA-TS-001`）。完整裁决口径与 Exit Condition 见 `docs/migration/migration-blockers.md`。

---

## 15. Stop Conditions 触发情况

按任务定义的四类停止条件检查：

| 停止条件 | 是否触发 | 说明 |
|---|---|---|
| 无法确定某项是否属于 ADS Core，且错误分类会影响未来架构 | **否**（记录为 UNKNOWN 后继续） | 12 项 UNKNOWN，均不影响"哪些能抽取"的判断，只影响"怎么拆" |
| 发现两个互相冲突的 canonical definitions | **是（1 项，已裁决）** | PA-KB-005：`rules/autonomous-execution.md` 同时自述 "redirected compatibility rule" 与"Work Closure 唯一事实源"。→ **HD-01 = DECIDED**（`skawu/ADS#4`），见 `docs/migration/migration-blockers.md` §6 |
| 需要改变当前 ADS V4.0 closure scope | **否** | 本审计未发现需要扩大或缩小 closure scope 的证据 |
| 需要写入或修改 Huayan canonical state | **否** | 全程只读 |

另发现 1 项**潜在冲突**，已一并裁决：

- **HD-02 = DECIDED**（`skawu/ADS#4`）：V4/M1 不把 external worktree 声明为 Generic execution workspace；`bootstrap_remote_main.py` 的 worktree 行为不进入 M1A；Generic Core 只定义 Workspace Contract；worktree 未来作为 Workspace Provider / Capability 再评估。见 `docs/migration/migration-blockers.md` §6.2。

**A4 结论：本审计已无未决 Human Decision。**

---

## 16. 专项核查：Packet / Carrier 是否被错误当成 Core

**问题**：`packet`、`claim`、`work control`、`acceptance` 这些"载体对象"是否被当成 ADS Core 的一等概念？

**结论：部分成立，且必须显式纠正。**

### 16.1 事实

| 载体 | 证据 | 真实性质 |
|---|---|---|
| Local Execution Packet | `agent_governance/work_control_v2.py:108-113,181-224`：marker `<!-- huayan-work-control:v2 -->` + fenced JSON + `sort_keys=True` | **序列化 encoding**，但被写入 GitHub Issue body（`work_control_v2.py:22-23` 的 payload key 亦绑定载体） |
| Packet 预检 | `agent_governance/packet_precheck.py:15-24,44-142`（`PACKET-*` 码）、`check_packet_executable.py` | 纯函数式契约校验，**与载体无关** |
| Claim | `check_claim_arbitration.py:386-387` marker `huayan-claim:v2` + Issue comment | 语义（唯一 winner / lease）是 Core；comment 载体不是 |
| Result | `agent_governance/agent_result.py:14,129-132` marker `agent-result/v1` + comment | 信封语义是 Core；comment 载体不是 |
| Acceptance | `acceptance_decision.py:22-23` marker `huayan-acceptance:v2` + comment | 验收语义是 Core；comment 载体不是 |

### 16.2 为什么这是错误分类风险

1. **文档层已经给出正确判据**：`docs/architecture/technical-architecture.md` §5.4 明确——
   > "当前阶段如果仍使用 JSON/YAML Packet，它应被视为 Execution Contract 的**一种序列化载体**，而不是 ADS 的核心概念。"

   但当前实现没有区分二者：`WorkControlV2` 同时是**状态模型**、**契约对象**与**Issue body 序列化器**（`work_control_v2.py:62-91` 是模型，`:108-224` 是 codec，`:22-23` 是载体布局）。**同一份代码承担三种身份**，直接抽取会把"契约"与"某种载体布局"一起固化。

2. **`packet` 一词在 Rule 层已被实质等同为执行契约的载体**：`rules/ai-collaboration.md:14,41-51` 与 `rules/owner-execution-delegation.md:354-367` 使用 "Local Execution Packet" 指代"本地 Agent 可消费的唯一包"。若该措辞被搬进 ADS 而不加限定，会隐含"一次执行 = 一个包 = 一段 JSON 块"这一**载体假设**（PA-SEM-001 的 `packet` 行）。

3. **载体假设已经在 Gate 路径上产生影响**：`runtime_gate.py:349-740` 直接解析 Issue body 文本形状（PA-PV-003 / BL-03），说明"载体布局"确实渗入了 Core 判定。

### 16.3 正确的目标分层

| 层 | 对象 | 说明 |
|---|---|---|
| `ads-core` | `ExecutionContract`（语义：task identity、execution identity、allowed mutation、required validation/evidence、policy、timeout/lease、human-decision conditions） | **这才是 Core 概念** |
| `ads-core` | `PacketCodec`（`encode/decode` 接口） | 可替换的编码器，**不是 Core 语义** |
| `provider-binding` | 载体实现：Issue body / comment / 附件 / 文件 / 平台自定义字段 | Provider 决定载体 |
| `knowledge` | "一次有界执行 = 一个契约" 的 Rule 措辞，须改为 contract-first 表述 | 措辞纠正 |

### 16.4 对 manifest 的影响

- `HY-EC-001`（render/parse）与 `HY-EC-002`（`PACKET-*` 预检）**仍为 `status: ready`**——因为纯序列化/校验函数本身与载体无关，可行为等价搬运；
- `HY-EC-005`（packet 绑定 issue/pr/branch/head_sha）、`HY-WS-002`（wire marker/payload key）、`HY-TP-006`（Result Envelope 与 marker）**为 `blocked`**——它们把契约与 GitHub 载体绑在一起（归因 BL-04 / BL-01）；
- **不得固化清单**：`<!-- huayan-work-control:v2 -->` 字面量、"契约必须存在于 Issue body"、"一次执行必须只有一个包文件"，这三项**不得**成为 ADS Core 的约束条件。

### 16.5 一句话判定

> Packet 是 **carrier**，不是 Core；`ExecutionContract` 才是 Core。当前实现把两者写在同一个模块里，属于 BL-04 证据载体耦合的一个具体面貌，抽取时必须先用 `ExecutionContract` + `PacketCodec` 把载体剥离。
