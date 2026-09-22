# Huayan ADS Source Inventory

> **Task ID**: ADS-M0-001
> **Execution mode**: READ-ONLY AUDIT
> **Source repository**: `https://github.com/skawu/huayan.git`
> **Source head**: `83400279c97dc90a654419764ed333caf7639f08` （branch `main`，2026-09-22 10:03:25 +0800）
> **Target repository**: `https://github.com/skawu/ADS.git`
> **Target head (audit baseline)**: `b7a5d642dddc0fe90d7de2c49361f66685a02fb8` （branch `main`，2026-09-22 10:04:34 +0800）
> **Audit date**: 2026-09-22
> **Freeze state**: Huayan 中 ADS V4.0 **尚未 Freeze**。本文件只是**清单**，不是新的 ADS Core Source of Truth。
> **Revision**: A4 — 引入 source_object / migration_unit 两层模型；**HD-01 = DECIDED**、**HD-02 = DECIDED**（decision source = `skawu/ADS#4`）。

---

## 0. 审计方法与证据口径

本清单不是文件列表。每个条目必须回答四件事：

1. **它现在是什么**（source path + 真实职责）；
2. **它属于哪一类**（见 §1 分类口径）；
3. **它依赖什么**（Provider / Project / Toolchain / Org）；
4. **它应该去哪里**（target layer + candidate path + migration mode）。

"ADS 相关对象"的判定不依赖字符串 `huayan` 命中，而依赖三个行为判据：

- **判据 A（Authority 判据）**：该对象是否参与"谁被允许执行、如何 claim、如何判定完成"的确定性裁决；
- **判据 B（事实判据）**：该对象是否定义 Work / Change / Evidence / Acceptance 的语义形状；
- **判据 C（知识判据）**：该对象是否承载可跨项目复用的工程规则、方法、失败签名或验收配方。

三者皆不满足者，即使目录位于 `.agents/` 或 `tools/ai-governance/` 之下，也不属于 ADS（例如 QML 色值门禁、服务目录门禁、文档目录门禁）。

### 0.1 ADS V4.0 的范围界定

"ADS V4.0" 是 Huayan 仓库内对当前一代 ADS 治理实现的内部称呼，证据：

| 证据 | 位置 |
|---|---|
| `ADS V4.0: the temporary-helper budget is exactly zero` | `tools/ai-governance/owner_dispatcher.py:317-321` |
| `"""ADS V4.0 F25/F27 — role-neutral, path-private Local workspace authority.` | `tools/ai-governance/check_local_workspace_authority.py:2` |
| `ADS V4.0: a non-zero temporary-helper budget must fail ...` | `tools/ai-governance/tests/test_owner_dispatcher.py:471` |
| Release Tag 命名 `ads-v4.0`（冻结在 git policy 与测试中） | `tools/ai-governance/tests/test_main_completion_baseline.py:38,87`；`.agents/registry.json` → `governance_policies.tag_policy` |
| `"V4.0 Freeze 后"只是工程调度条件` | `docs/zh-CN/04-系统架构/ADR/ADR-HY-016-产品侧Agent语义接口面与只读边界.md:302` |

因此本次审计对象 = **Huayan 仓库内由 `.agents/**` + `tools/ai-governance/**` + `.github/ai-*` + `scripts/ai/**` 构成的当前一代 ADS 实现（自称 V4.0）**。

机器事实锚点：`.agents/registry.json` → `schema_version: 4`、`native_v2.status: "production"`、`enforcement_coverage.version: 1`（54 条 policy）。

### 0.2 路径写法与解析规则（Exact Provenance 前置约定）

本清单中 `source path` 列存在两种写法，抽取时必须按下列规则解析为**仓库相对路径**：

| 写法 | 解析规则 | 示例 |
|---|---|---|
| 以 `.agents/`、`.github/`、`docs/`、`schemas/`、`scripts/`、`archive/`、`openspec/`、`depends/`、`tools/` 等仓库一级目录开头 | 已是仓库相对路径，直接使用 | `.agents/rules/evidence-format.md` |
| 裸文件名（如 `runtime_gate.py:69-116`、`check_claim_arbitration.py:38-47`） | 按"ADS 实现平面"解析：`agent_governance/` 包成员 → `tools/ai-governance/agent_governance/<file>`；其余顶层检查器/运行时模块 → `tools/ai-governance/<file>` | `runtime_gate.py` → `tools/ai-governance/agent_governance/runtime_gate.py` |

**包成员（18 个 `.py`，位于 `tools/ai-governance/agent_governance/`）**：
`__init__.py`、`adapter_render.py`、`agent_result.py`、`context.py`、`diagnostics.py`、`github_store.py`、`markdown.py`、`observable_process.py`、`packet_precheck.py`、`projection.py`、`ready_admission.py`、`registry.py`、`repository.py`、`repository_profile.py`、`runtime_gate.py`、`work_control_v2.py`、`work_control_v2_owner.py`、`workspace_entry.py`。

**顶层（`tools/ai-governance/`，79 个 `.py`，其中 39 个 `check_*.py`）**：
`acceptance_decision.py`、`bootstrap_remote_main.py`、`check_atomic_issue.py`、`check_claim_arbitration.py`、`check_execution_contract.py`、`check_git_delivery_boundaries.py`、`check_policy_enforcement_coverage.py`、`discover_agent_results.py`、`local_execution_adapter.py`、`local_execution_bootstrap.py`、`native_v2*.py`、`owner_*.py`、`prepare_ready*.py`、`publish_agent_result.py`、`self_discovery*.py`、`sync_project_options.py`、`task_evaluation.py`、`temp_workspace_guard.py`、`validation_runner.py`、`validation_tiers.py` 等。

机器可读的完整仓库相对路径见 `migration/huayan-extraction-manifest.yaml` 的 `items[].source_path`（247 条，已全部通过 source_head 存在性校验）。

### 0.3 两个层级：source_object 与 migration_unit（A4-R1）

本清单的条目是**审计层**记录。机器可执行的迁移粒度定义在
`migration/huayan-extraction-manifest.yaml`，两者必须分开：

| 层级 | 载体 | 字段 | 用途 |
|---|---|---|---|
| **source_object** | manifest `source_objects[]` | `source_path` + 多值 `facet_classifications` / `facet_target_layers` | 审计统计；回答"仓库里有哪些 ADS 相关对象" |
| **migration_unit** | manifest `migration_units[]` | 单一 `primary_classification` + 单一 `primary_target_layer` + 单一 `migration_mode`（其它语义记入只读 `facets`） | 执行；回答"这一块具体怎么迁移" |

**规则**：
1. 混合源对象必须已按职责拆成多个 unit（同一 `source_object` 对应多个 unit，以 `source_selector` 区分），
   或以 `primary_classification` + `primary_target_layer` + `facets` + `source_selector` 表达；
2. **多值 `classification` 不得被当作可执行 extraction unit**；
3. source-object 级统计与 migration-unit 级统计必须分别汇报（见 §15）。

**规模**：source object **185** 个（按 `source_path` 去重，含目录型对象）；migration unit **247** 个；
其中 **75** 个 unit 带 `facets`（多语义 facet 记录）；**35** 个 source object 被拆成 2 个及以上 unit。

### 0.4 wire marker 命名空间（A4-R5）

| 项 | 值 |
|---|---|
| canonical write marker | `hyagent-*` |
| legacy read aliases | `huayan-*` |
| 禁止作为新长期 canonical | `ads-*` |

理由：`ADS` 是当前阶段项目名，不是长期协议名。`hyagent-*` 是**协议命名空间**，ADS 阶段即按此写入，
以免未来再做一次全量 marker 迁移。详见 `docs/migration/migration-blockers.md` §5。

---

### 0.5 A6 补充约定（AdmissionFacts 分级 + selector grammar）

| 主题 | 约定 | 机器可读位置 |
|---|---|---|
| **AdmissionFacts 分层** | 事实必需性分四层：`core_required_facts`（universal：`work_item_identity`、`work_item_state`）/ `policy_required_facts`（`work_classification`、`admission_authority`）/ `profile_required_facts`（`planning_slot`、`declared_version`、`authority_role_assignment`）/ `optional_facts`。`planning_slot`、`declared_version`、`work_classification` **不得**作为 universal core required；`admission_authority` 为 generic authorization fact，**只在 active Gate/Policy 显式要求时** Human Decision 才成为 required fact | manifest `admission_facts_policy`；策略全文见 `docs/migration/migration-blockers.md` §4 |
| **selector grammar** | `source_selector` 必须为结构化对象：`{kind: whole}` / `{kind: lines, ranges: [[start, end], ...]}` / `{kind: files, files: [...]}`；禁止自由格式字符串 | manifest `selector_grammar` |
| **facts source 与 requirement** | 完全分离：替换 source 只改变 provenance，不改变必需性；required fact 缺失一律 fail-closed | manifest `admission_facts_policy.source_separation` |

---

## 1. 分类口径（Classification）

| 分类 | 定义 | 反例（不算本类） |
|---|---|---|
| `ADS_CORE` | 跨项目、跨 Provider、跨 Executor 都需要的确定性工程治理语义 | 只服务 GitHub 对象的实现 |
| `PROJECT_PROFILE` | 通用概念但取值来自具体项目（路径、命令、版本、字段名） | 硬编码在 core 里的项目常量 |
| `PROVIDER_BINDING` | 具体平台（GitHub / ProjectV2 / gh CLI）的语义绑定与传输实现 | Provider-neutral 语义对象 |
| `KNOWLEDGE` | 可复用的工程知识资产：Rule / Skill / Pattern / Recipe / Failure Signature / ADR / Task Template | 任务事实与状态 |
| `CONFORMANCE` | 证明"确实通用"的检查器与测试资产 | 仅冻结 Huayan 现状的断言 |
| `HUAYAN_ONLY` | 只对 Huayan 有效：产品定位、Qt 技术栈、组织流程、企业微信、角色码 | — |
| `LEGACY` | 历史兼容层、已失效语义、dry-run skeleton、v1 遗留 | 正常演进的当前实现 |
| `DEPRECATED` | 仍在仓库但与现行事实源冲突、应删除或降级 | — |
| `UNKNOWN` | 证据不足，无法在不影响架构的前提下定类 | — |

**冲突项处理**：一个文件可同时承载多类内容时，不整体定类，而是**按职责拆分条目**（例如 `check_core_skill_boundaries.py` 拆为 CONFORMANCE 与 HUAYAN_ONLY 两条），并在 `notes` 中写明拆分依据。

---

## 2. ADS 在 Huayan 仓库中的实际分布（Layout Map）

```text
huayan/
├── AGENTS.md                              # 根契约（混合：ADS 执行优先级 + Huayan 产品身份 + 私仓 CI 政策）
├── .agents/                               # 知识资产平面
│   ├── registry.json                      # 机器事实源（schema v4；route/rule/skill/profile/policy）
│   ├── README.md                          # 人类导航（含 Core Skill Contract）
│   ├── rules/*.md                         # 13 个 Rule
│   ├── skills/*/SKILL.md                  # 35 个 Skill + TEMPLATE.md
│   ├── templates/*.md                     # 17 个模板
│   ├── commands/*.md                      # 5 个命令入口
│   ├── memory/**                          # 跨 Agent 共享摘要（navigation-only）
│   ├── examples/**                        # 非规范示例
│   ├── adapters/**                        # 工具适配（canonical=false）
│   ├── external/**                        # 外部评估快照（non-canonical）
│   └── scripts/sync_agent_assets.py       # 适配资产同步器
├── tools/ai-governance/                   # ADS Core 实现平面（Python）
│   ├── agent_governance/*.py              # 18 个库模块
│   ├── check_*.py                         # 39 个 conformance 检查器
│   ├── native_v2*.py                      # 会话/编排/结果引擎
│   ├── owner_*.py                         # Owner 侧 dispatch/disposition
│   ├── local_execution_*.py               # 本地执行基座守卫
│   └── tests/test_*.py                    # 59 个测试文件 + fixtures
├── .github/
│   ├── workflows/*.yml                    # 15 个：6 个 ai-*.yml + 3 个 ADS 承载 + 6 个产品 CI
│   ├── ai-governance/**                   # Owner Gate policy / 模板
│   ├── architecture/adr-registry.json     # ADR 注册表（13 条）
│   ├── ISSUE_TEMPLATE/**, PULL_REQUEST_TEMPLATE.md, CODEOWNERS
├── scripts/ai/**                          # 组织集成（企业微信 Owner Gate 通知）
└── tools/project/Sync-ProjectState.ps1    # ProjectV2/仓库状态汇总（PowerShell）
```

**非 ADS 但常被误认为 ADS 的目录**（本清单中标注为 HUAYAN_ONLY / 排除）：

| 目录 | 真实归属 |
|---|---|
| `depends/**`（5 个 git submodule） | vendored 第三方源码，破坏"单仓库纯假设" |
| `schemas/**`（19 个 JSON Schema） | Huayan 产品领域 Schema（alarm/tag/gateway/runtime/storage/assets/project） |
| `tools/architecture/**`、`tools/ci/**`、`tools/validation/**` | Huayan 产品架构/结构/验收 CI |
| `tools/docs/**`、`docs/**` | Huayan 正式文档体系（第二套文档治理） |
| `src/**`、`apps/**`、`services/**`、`sdk/**`、`examples/**` | 产品源码与 `.hy` 工程样例 |
| `archive/ai-legacy/*.csv`（24 个） | UI/UX 设计语料，**与 ADS 无关** |
| `openspec/**` | 通用 spec-driven 工具，已显式降级为 `tool-adapter-noncanonical` |
| `architecture-blueprint/SENIOR-DEV-TASK-PROMPTS.md` | `Status: archive` 的历史任务包 |

---

## 3. Inventory — Section S1：Repository / Source Layout

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-LAY-001 | `huayan/AGENTS.md` | 根契约：执行优先级、启动协议、角色指针、红线 | 混合（ADS_CORE + HUAYAN_ONLY） | GitHub Issue/PR、`.agents/registry.json` | 拆分：ADS 通用根契约模板 + Huayan Profile | HEAD `83400279` | 102 行；§8/§11 为 Huayan 收敛目标（HUAYAN_ONLY）；§2 启动协议与 §9 GitHub 事实源为通用 |
| HY-LAY-002 | `.agents/registry.json` | 机器事实源：route/rule/skill/profile/policy | 混合（ADS_CORE + PROJECT_PROFILE） | Huayan 路径、`docs/`、`cmake/`、`develop/main` | Core：schema + 装配语义；Profile：取值 | HEAD `83400279` | `schema_version:4`；`name:"Huayan Coding Agent Governance Registry"`；`machine_facts` 绑定产品目录 |
| HY-LAY-003 | `.agents/README.md` | 人类导航 + Core Skill Contract | ADS_CORE + KNOWLEDGE | registry | Knowledge（保留为知识/导航） | HEAD `83400279` | §7 Scoped Instruction、§8 Core Skill Pack 是通用装配语义 |
| HY-LAY-004 | `tools/ai-governance/README.md` | 工具目录说明（4 行） | LEGACY | — | 不迁移或重写 | HEAD `83400279` | 自述 "Huayan AI Project OS"，与现行语义不一致 |
| HY-LAY-005 | `tools/ai-governance/root-directory-manifest.json` | 根目录白名单 + baseline_commit | PROJECT_PROFILE | 18 个 Huayan 一级目录 | Project Profile（`repositories.topology.allowed_roots`） | HEAD `83400279` | 内含 `baseline_commit: 13f60809…`，迁移时必须重算或参数化 |
| HY-LAY-006 | `.github/CODEOWNERS` | 文档治理受控路径 owner | HUAYAN_ONLY | `tools/docs/rules.json` | 不迁移 | HEAD `83400279` | 9 行，全部为文档治理路径，不含 ADS route |
| HY-LAY-007 | `.github/PULL_REQUEST_TEMPLATE.md` | PR 回写模板（ADS 语义 + 产品语义混合） | 混合 | Owner Gate、`build.cmd`、文档治理三段 | 拆分为 ADS PR/Result 模板 + Huayan 追加段 | HEAD `83400279` | 39-45/77-83 含 Qt/CMake/`build.cmd`；21-27/70-75 为通用 gate |
| HY-LAY-008 | `.github/ISSUE_TEMPLATE/*.yml`（11 个） | Issue 模板集合 | 混合 | `AGENTS.md`、`docs/manifest.yaml` | ADS Task Template（dev_task）+ Project 模板 | HEAD `83400279` | `product_task.yml:70-76` 指向已失效的 `docs/ai-governance/PROJECT_CONTEXT.md` → DEPRECATED 死链 |
| HY-LAY-009 | `.github/architecture/adr-registry.json` | ADR 注册表 | KNOWLEDGE（ADR） | Issue #1167、`docs/zh-CN/04-系统架构/ADR/` | Knowledge：ADR Registry 结构；项目：条目 | HEAD `83400279` | `number_format:"ADR-HY-%03d"`、`next_unassigned_number:17`、13 条记录 |
| HY-LAY-010 | `.github/documentation-restructuring/**`（14 个，含 9 个 ledger CSV ≈ 590KB） | 文档重构迁移台账 | HUAYAN_ONLY | `docs/**` | 不迁移 | HEAD `83400279` | 与 ADS 无关 |
| HY-LAY-011 | `openspec/config.yaml`、`COMPATIBILITY.md` | 通用 spec-driven 工具适配 | LEGACY / 外部 | — | 不迁移（可作 ADS Spec 模型的外部参考） | HEAD `83400279` | `COMPATIBILITY.md:6-14` 自述 `tool-adapter-noncanonical` |
| HY-LAY-012 | `archive/schemas-legacy/ai-governance/*.schema.json`（5 个） | 第一代 ADS/治理 schema（action-plan / audit-record / baseline / merge-gate-report / skill） | LEGACY | — | 不迁移（仅作历史参考） | HEAD `83400279` | 唯一与 ADS 直接相关的 legacy schema；`baseline.schema.json` 含 `ci_status`（GitHub/CI 绑定） |
| HY-LAY-013 | `archive/**` 其余内容（`ai-legacy/*.csv`、`services-legacy/**`、`tests-legacy/**`、`runtime-engine.json`、`runtime-monitor.json`） | Huayan 产品/AI 服务历史资产 | HUAYAN_ONLY（非 ADS） | — | 不迁移 | HEAD `83400279` | CSV 24 个为 UI/UX 设计语料 |
| HY-LAY-014 | `architecture-blueprint/SENIOR-DEV-TASK-PROMPTS.md` | 历史 T1–T9 任务包 | LEGACY | — | 不迁移 | HEAD `83400279` | `Status: archive`；自述"不是当前执行 Authority" |
| HY-LAY-015 | `tools/project/Sync-ProjectState.ps1` | ProjectV2/仓库状态汇总（PowerShell + gh） | PROVIDER_BINDING（GitHub）+ HUAYAN_ONLY（PowerShell） | `gh`、`repos/$Repository/commits/main` | Provider Binding（GitHub）参考实现；或废弃 | HEAD `83400279` | `:2` 默认 repo、`:35,100` 硬编码 `main`、`:158-175` 分支前缀分类 |
| HY-LAY-016 | `depends/**` + `.gitmodules` | 5 个 vendored submodule（spdlog/paho/open62541/rapidjson/libmodbus） | HUAYAN_ONLY | GitHub 上游 | 不迁移；但需成为 Project Profile 的 topology 事实 | HEAD `83400279` | **"单仓库假设"在此被证伪**；`boundaries.json:320-327` 显式豁免 |
| HY-LAY-017 | `schemas/**`（19 个 JSON Schema） | Huayan 产品领域 Schema | HUAYAN_ONLY | 产品模型 | 不迁移 | HEAD `83400279` | 无任何治理/ADS schema |
| HY-LAY-018 | `tools/validation/**`、`tools/architecture/**`、`tools/ci/classify_changes.py` | 产品验收/架构边界/CI 路由 | HUAYAN_ONLY | CMake/CTest/Qt | 不迁移 | HEAD `83400279` | `classify_changes.py:15-24` 把 `.agents/`、`tools/ai-governance/` 归类为 docs-governance-only |

---

## 4. Inventory — Section S2：Task / WorkItem Model（S2）

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-WS-001 | `agent_governance/work_control_v2.py:62-91` | `WorkControlV2` 数据模型（revision/work_goal_id/issue/package_id/state/dispatch_id/round/max_rounds/mode/priority/queue_order/executor_profile/route/dependencies/base_policy/owner_gate/planned_exit/correction/required_evidence） | ADS_CORE + PROVIDER_BINDING | GitHub Issue 号、PR 号 | Core：`WorkItem` 语义对象；Binding：`issue`/`dependencies.prs` → Provider ref | HEAD `83400279` | 通用字段占多数；`issue`、`dependencies.prs`、`correction.pr` 为 GitHub 形状 |
| HY-WS-002 | `agent_governance/work_control_v2.py:22-23` | wire marker 与 payload key（`<!-- huayan-work-control:v2 -->` / `huayan_work_control_v2`） | PROJECT_PROFILE（命名）+ ADS_CORE（机制） | — | Core：marker/payload 机制；Profile：字面量 | HEAD `83400279` | **"看似通用、实含 Huayan 假设"的典型** |
| HY-WS-003 | `agent_governance/work_control_v2.py:405-456` | `native_queue()`：可消费队列求值 | ADS_CORE | executor_profile | Core：`WorkQueue` | HEAD `83400279` | 纯函数，无 I/O |
| HY-WS-004 | `agent_governance/work_control_v2.py:227-295` | `structural_admission()`：Project facts vs Issue 静态声明比对（SA-* 码） | ADS_CORE（机制）+ PROVIDER_BINDING（facts 形状） | ProjectV2 字段 | Core：admission 机制；Binding：facts | HEAD `83400279` | 与 READY 解耦（RB-01），是可复用设计 |
| HY-WS-005 | `check_execution_contract.py:126-141` | v1 execution block required 字段表 | LEGACY | GitHub Issue body JSON | 不迁移（v2 取代） | HEAD `83400279` | `huayan_execution` v1 |
| HY-WS-006 | `check_execution_contract.py:35-47` | v1 状态枚举 + `EXIT_STATES` | LEGACY | — | 不迁移 | HEAD `83400279` | 与 v2 状态并存，属双代并存风险 |
| HY-WS-007 | `agent_governance/ready_admission.py:89-131` | `ProjectAdmissionFacts` / `ExpectedAdmission` | PROVIDER_BINDING | ProjectV2 GraphQL、`github_parent_number` | Binding（GitHub） | HEAD `83400279` | `github_parent_number` 是 GitHub native sub-issue 特有 |
| HY-WS-008 | `check_atomic_issue.py` | Atomic Task 判定（原子任务准入） | ADS_CORE | Issue 字段形状 | Core：`AtomicTaskGate` | HEAD `83400279` | 通用机制 + Issue 形状绑定 |
| HY-WS-009 | `native_v2_roles.py:42` | 角色码正则 `HR-(?:0[0-6]|DEV-01)` | HUAYAN_ONLY | — | Project Profile（`authorities.roles`） | HEAD `83400279` | 组织角色码 |
| HY-WS-010 | `agent_governance/registry.py:56-129` | route/rule/skill 冻结矩阵 | ADS_CORE（装配语义）+ PROJECT_PROFILE（route 名） | `.agents/registry.json` | Core：装配模型；Profile：route 定义（`ui.qml`/`build.cmake` 属项目） | HEAD `83400279` | `ui.qml`/`build.cmake` 是产品技术栈 route |
| HY-WS-011 | `agent_governance/registry.py:12` | `REGISTRY_PATH=".agents/registry.json"` | PROJECT_PROFILE | 路径 | Profile（`knowledge_registry.path`） | HEAD `83400279` | 已可参数化，未参数化 |

---

## 5. Inventory — Section S3：State Machine

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-SM-001 | `agent_governance/work_control_v2.py:25-47` | 状态全集（ready/blocked/needs-decision/completed/cancelled/superseded）+ TERMINAL + MODES | ADS_CORE | — | Core：`StateMachine` | HEAD `83400279` | 状态名通用；`needs-decision` 语义由 Owner Gate 注入 |
| HY-SM-002 | `agent_governance/work_control_v2_owner.py:252-608` | 全部状态转移（prepare_ready/blocked/needs_decision/resume/fresh_recovery/result_rebind/cancelled/superseded/correction/convergence_correction/completed） | ADS_CORE | Owner authority 事实 | Core：`Transition` 表 | HEAD `83400279` | 最干净的可抽取核心；终态不可逆由 `_require_non_terminal:135-138` 保证 |
| HY-SM-003 | `agent_governance/work_control_v2_owner.py:406-449, 539-586` | Result Rebind（#2672）/ Convergence Correction（#2678） | ADS_CORE | round 语义 | Core | HEAD `83400279` | 高价值通用治理能力（exactly-once + 有界轮次） |
| HY-SM-004 | `prepare_ready.py:132,199` | `defined` / `admission-pending` Huayan 生命周期状态 | LEGACY | — | 不迁移 | HEAD `83400279` | v1 遗留状态词，与 v2 状态集并存 |
| HY-SM-005 | `runtime_gate.py:92-96, 593` | `EXIT_STATUSES` / `ACTIVE_STATUSES` / `_KNOWN_STATUS` | LEGACY | — | 不迁移 | HEAD `83400279` | v1 状态面残留在通用门模块内 |

---

## 6. Inventory — Section S4：Claim / Lease / Writer / Workspace

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-CL-001 | `check_claim_arbitration.py:38-47` | v1 Claim 字段（claim_id/agent_id/package_id/claimed_at/lease_until/remote_main_sha/round） | ADS_CORE | `remote_main_sha`（Git 语义） | Core：`Claim` | HEAD `83400279` | — |
| HY-CL-002 | `check_claim_arbitration.py:386-401` | v2 Claim 字段（+ issue/dispatch_id/start_sha，wire marker `huayan-claim:v2`） | ADS_CORE + PROJECT_PROFILE（marker） | GitHub Issue | Core + Profile | HEAD `83400279` | marker 需要去 Huayan 化 |
| HY-CL-003 | `check_claim_arbitration.py:190-226, 462-488` | 确定性仲裁（单包 / 单 generation 唯一 winner，混包即 `ClaimError`） | ADS_CORE | — | Core：`ClaimArbitration` | HEAD `83400279` | 纯函数，可直接抽取 |
| HY-CL-004 | `check_claim_arbitration.py:168-294` | Lease：`lease_until`/`is_active`/`can_takeover`/`renew_lease`/`check_remote_main` | ADS_CORE | remote ref | Core：`Lease` | HEAD `83400279` | 过期只释放资格，不授权删除远端工作（`docstring:10-13`） |
| HY-CL-005 | `agent_governance/workspace_entry.py:46-58, 307-310, 365-369` | Workspace/Branch Entry Gate（GATE151-158），禁 repo 内嵌套 worktree | ADS_CORE | git CLI、`.git` 元数据 | Core：`WorkspaceEntryGate` | HEAD `83400279` | WS_MODE_PRIMARY / EXTERNAL_WORKTREE |
| HY-CL-006 | `agent_governance/workspace_entry.py:414-415, 431-457, 553-583` | `LocalExecutorIdentity` + `huayan-local-executor-identity.json`（schema `huayan.local-executor-identity/v1`）；拒绝拷贝/重放 | ADS_CORE + PROJECT_PROFILE（文件名/schema 字面量） | 写入 `.git/` 元数据目录 | Core：`WriterIdentity`；Profile：字面量 | HEAD `83400279` | **identity 落盘在 git 元数据目录**是重要设计决策，需在 ADS 中显式保留或重新论证 |
| HY-CL-007 | `agent_governance/github_store.py:69-71, 470-474` | `ActiveCarrierLease` 注入点 + F12 单写者证据（"another mutation-capable writer holds the carrier's active source-write lease"） | ADS_CORE（机制）+ PROVIDER_BINDING（数据源） | GitHub PR | Core：`WriterLease`；Binding：carrier PR 读取 | HEAD `83400279` | F12 是通用治理语义 |
| HY-CL-008 | `native_v2_workspace.py:21-138` | 工作区 fetch/占用实现 | ADS_CORE | git、`origin`、`main` | Core + Profile（remote/branch 名） | HEAD `83400279` | `:60,98` 硬编码 `origin` |
| HY-CL-009 | `temp_workspace_guard.py` | 临时工作区守卫 | ADS_CORE | — | Core | HEAD `83400279` | — |
| HY-CL-010 | `control_plane_guard.py:10, 17-33, 96` | 控制面边界守卫（CONTROL_PATHS、`refs/remotes/origin/main` 默认） | ADS_CORE（机制）+ PROJECT_PROFILE（路径/ref） | git CLI | Core + Profile | HEAD `83400279` | `CONTROL_PATHS=("AGENTS.md",".agents","tools/ai-governance")` 是项目形状 |
| HY-CL-011 | `check_local_workspace_authority.py` | ADS V4.0 F25/F27：role-neutral、path-private Local workspace authority | ADS_CORE | — | Core：`LocalWorkspaceAuthority` | HEAD `83400279` | 文件名自述 ADS V4.0 特性编号 |
| HY-CL-012 | `local_execution_adapter.py`（72KB） | 本地执行基座守卫：可执行白名单、helper 预算、observable runner | ADS_CORE | Windows/PowerShell/Python 假设 | Core（需 executor 参数化） | HEAD `83400279` | `:166` `DEFAULT_ACCEPTED_REF`；`:181-193` basename 白名单 |
| HY-CL-013 | `local_execution_bootstrap.py`（49KB） | 跨版本 bootstrap / 信任边界（#2768） | ADS_CORE | `origin/main`、`.agents/registry.json` | Core | HEAD `83400279` | `:104-106` `REGISTRY_SOURCE_PATH` 硬编码 |
| HY-CL-014 | `self_discovery.py` / `self_discovery_core.py`（105KB） | 任务自发现（GitHub Ready Queue 抓取 + 本地 bootstrap 编排） | ADS_CORE（机制）+ PROVIDER_BINDING（GitHub） | `gh`、OPEN PR 分页 | Core：`TaskDiscovery` seam；Binding：GitHub 实现 | HEAD `83400279` | **最大单文件**；含 provider I/O，必须拆分 |

---

## 7. Inventory — Section S5：Execution Contract / Packet

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-EC-001 | `agent_governance/work_control_v2.py:108-113, 181-224` | Packet render/parse（marker + fenced JSON, `sort_keys=True`；unknown/missing 字段 fail-closed） | ADS_CORE | — | Core：`ExecutionContract` 序列化 | HEAD `83400279` | 序列化载体清晰，可保留为 contract 的一种 encoding |
| HY-EC-002 | `agent_governance/packet_precheck.py:15-24, 44-142` | PACKET-* 可执行预检码 | ADS_CORE | — | Core：`ContractPrecheck` | HEAD `83400279` | 与 READY 解耦 |
| HY-EC-003 | `check_packet_executable.py` | Packet 可执行性 conformance | CONFORMANCE | — | Conformance | HEAD `83400279` | — |
| HY-EC-004 | `prepare_ready.py:148-159` | `ready-publication` 回执字段（含 `product_version`、`work_type`、`product_stage`、`parent_wbs_number`、`ready_epoch`） | PROVIDER_BINDING + PROJECT_PROFILE | ProjectV2 字段、GitHub Issue | Binding + Profile | HEAD `83400279` | `product_version` 来自 Issue 文本，不来自 CMake/CHANGELOG |
| HY-EC-005 | `owner_dispatcher.py:350-383` | Packet 绑定 issue/pr/branch/head_sha | ADS_CORE + PROVIDER_BINDING | carrier PR | Core + Binding | HEAD `83400279` | — |
| HY-EC-006 | `owner_dispatcher.py:316-321` | `temporary_helper_budget must be exactly 0 (ADS V4.0 helper budget)` | ADS_CORE（policy）+ PROJECT_PROFILE（取值 0） | — | Core：budget policy；Profile：取值 | HEAD `83400279` | 硬编码为 0 是 Huayan 决策，非通用 |
| HY-EC-007 | `agent_governance/context.py`（29KB） | Effective Context 装配（AT-04A） | ADS_CORE | registry route/scope | Core：`ContextAssembly` | HEAD `83400279` | 只读、确定性；是 HyAgent Context Engine 的 contract 前身 |
| HY-EC-008 | `agent_governance/projection.py`（32KB） | AgentProjection（AT-04B1）：三层分离 + payload 去重度量 | ADS_CORE | context | Core：`Projection` | HEAD `83400279` | 与 GitHub 无耦合（审计确认） |
| HY-EC-009 | `agent_governance/adapter_render.py:77` + `render_agent_adapter.py` | 模板渲染为工具 agent 文件（`HUAYAN-MANAGED:` marker） | ADS_CORE + PROJECT_PROFILE | `.agents/adapters/manifest.json` | Core：`AdapterProjection`；Profile：模板 | HEAD `83400279` | marker 字面量需去项目化 |
| HY-EC-010 | `agent_governance/markdown.py` | Markdown 元数据解析（`parse_metadata`） | ADS_CORE | — | Core（util） | HEAD `83400279` | — |

---

## 8. Inventory — Section S6：Gate / Review / Acceptance

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-GT-001 | `runtime_gate.py:69-116` | GATE0/GATE101-147 门码常量与动作集合 | ADS_CORE | — | Core：`GateCode` 词汇表 | HEAD `83400279` | 稳定码带设计良好 |
| HY-GT-002 | `runtime_gate.py:119-347` | DTO：`ConvergenceState`/`WorkState`/`ActionRequest`/`GateDecision`/`GateReceipt`/`WorkStateResolver` Protocol | ADS_CORE | — | Core：Gate DTO | HEAD `83400279` | `WorkState.canonical_branch:174-177` 含 GitHub 分支语义 |
| HY-GT-003 | `runtime_gate.py:1148-1534` | **纯门判定器**（`_check_round_and_convergence`/`evaluate_dispatch_round`/`evaluate_switch_work`/`evaluate_create_branch`/`evaluate_create_pr`/`evaluate_scope_mutation`/`evaluate_convergence`/`evaluate_enter_task`） | ADS_CORE | 无 I/O | Core：`RuntimeGate` 判定 | HEAD `83400279` | **最高价值抽取目标**：纯函数、无 Provider 依赖 |
| HY-GT-004 | `runtime_gate.py:1547-1675` | 请求指纹 + `resolve_runtime_gate` + `require_gate_receipt` + `RuntimeGateBlocked` | ADS_CORE | — | Core：`GateReceipt` | HEAD `83400279` | exactly-once gate 的机器证据 |
| HY-GT-005 | `runtime_gate.py:1705-1957` | machine-state 记录（fingerprint / serialize / parse / authority 校验） | ADS_CORE | — | Core：`MachineStateRecord` | HEAD `83400279` | schema 中立，可迁移 |
| HY-GT-006 | `runtime_gate.py:349-740` | GitHub/git I/O + **GitHub Markdown 形状解析**（`_strip_label`/`_parse_body_facts`/`_parse_coordinator_comment`/`_latest_effective`/`_parse_convergence`），含全角冒号 `- Work Goal ID：`、`Round N/M` 行 | PROVIDER_BINDING | GitHub Issue/comment Markdown | Binding（GitHub）：独立 parser 模块 | HEAD `83400279` | **最强的 Provider 耦合**；必须从 Core 拆出 |
| HY-GT-007 | `runtime_gate.py:956-1142` | `GitHubWorkStateResolver`：`gh api repos/{repo}/issues/{issue}`、`pulls/{pr}`、`git ls-remote origin`、`{"main"}` 白名单 | PROVIDER_BINDING + PROJECT_PROFILE | `gh`、`origin`、`main` | Binding（GitHub）+ Profile（default_branch） | HEAD `83400279` | `:1096-1098` 硬编码 `main`；对照 `github_store.py:472,484-486` 已做对（profile 注入） |
| HY-GT-008 | `runtime_gate.py:1959-2489` | legacy bootstrap（`MACHINE_STATE_ROLLOUT_TIMESTAMP`、`bootstrap_legacy_machine_state`） | LEGACY | — | 不迁移 | HEAD `83400279` | AI-L4-LEGACY-BOOTSTRAP-01（#2318），一次性迁移逻辑 |
| HY-GT-009 | `ready_admission.py:341-445` | GATE161-168 Ready 准入矩阵（项目项/WorkType/Stage-Version/Parent/owner-gate/state/exactly-once/字段漂移） | ADS_CORE（矩阵机制）+ PROVIDER_BINDING（facts） | ProjectV2 | Core + Binding | HEAD `83400279` | exactly-once 判定（GATE162/163）是通用能力 |
| HY-GT-010 | `check_ready_admission.py` | Ready Admission conformance | CONFORMANCE | — | Conformance | HEAD `83400279` | `:59-63` 默认 `skawu/huayan` + Project 2 |
| HY-GT-011 | `check_runtime_action_gate.py` | Runtime Action Gate conformance | CONFORMANCE | — | Conformance | HEAD `83400279` | — |
| HY-GT-012 | `acceptance_decision.py`（9.7KB） | Acceptance 决策：绑定 result_id/dispatch/pr/head；stale/冲突 BLOCK（`:128-144`）；发布（`:147-199`） | ADS_CORE | GitHub comment | Core：`Acceptance` | HEAD `83400279` | marker `<!-- huayan-acceptance:v2 -->`（`:22-23`）需去项目化 |
| HY-GT-013 | `check_owner_delegation_gate.py:21-22, 37-43` | ODG0/101-106：Owner 直执 vs 委派必要性门；`OWNER_ROLES={HR-01..HR-06}`、`EXECUTOR_PROFILE="HR-DEV-01"` | 混合（ADS_CORE 机制 + HUAYAN_ONLY 角色码） | — | Core：`DelegationNecessityGate`；Profile：角色码 | HEAD `83400279` | 机制可迁移，角色码必须 Profile 化 |
| HY-GT-014 | `owner_dispatcher.py`（29KB） | Owner 侧 dispatch：carrier 选择、exactly-one carrier、workspace 去重 | ADS_CORE | GitHub PR | Core：`Dispatch` | HEAD `83400279` | `:199-204` `WAITING_CARRIER`；`:279-299` 重复 carrier 为安全错误 |
| HY-GT-015 | `owner_dispatcher_orchestrator.py`（47KB） | 薄 Owner dispatch 编排（#2770） | ADS_CORE | GitHub | Core：`DispatchOrchestrator` | HEAD `83400279` | `:420-423` 直接 `gh api .../pulls/{pr}` |
| HY-GT-016 | `owner_disposition.py`（12KB） | Owner disposition 记录 | ADS_CORE | GitHub comment | Core | HEAD `83400279` | `:237-239` 追加 comment |
| HY-GT-017 | `task_evaluation.py` | 任务评估聚合 | ADS_CORE | acceptance_decision、native_v2_owner | Core | HEAD `83400279` | — |
| HY-GT-018 | `check_policy_enforcement_coverage.py` | Policy-as-Code 覆盖检查器（registry `enforcement_coverage` ↔ 真实 executor 绑定） | ADS_CORE | `.agents/registry.json` | Core：`PolicyCoverage` | HEAD `83400279` | **高价值通用机制**：防止"规则只写在 Prompt 里" |
| HY-GT-019 | `check_pr_writeback.py` / `check_merge_gate.py` | PR 回写检查；merge gate | CONFORMANCE / LEGACY | — | Conformance / 丢弃 | HEAD `83400279` | `check_merge_gate.py` 是 skeleton（`:16` `"status":"skeleton"`） |

---

## 9. Inventory — Section S7：Evidence

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-EV-001 | `agent_governance/work_control_v2.py:628-732` | required-evidence manifest 契约（`REQUIRED_EVIDENCE_KINDS=(runtime-proof,test,readback,diff)`、`MANDATORY_EVIDENCE_KEY`、投影/求值/复评） | ADS_CORE | — | Core：`EvidenceManifest` | HEAD `83400279` | #2686；**无 Huayan 专属 evidence kind** |
| HY-EV-002 | `agent_governance/work_control_v2.py:713-732` | 接受侧复评（`EVIDENCE-SOURCE-MISMATCH`） | ADS_CORE | — | Core | HEAD `83400279` | "记录需求 ≠ 规范投影"的防漂移设计 |
| HY-EV-003 | `native_v2_roles.py:122-153` | N/A 豁免必须回溯到已存在的 Owner/Acceptance authority 事实 | ADS_CORE | — | Core：`EvidenceWaiver` | HEAD `83400279` | 防止"自行声明 N/A" |
| HY-EV-004 | `agent_governance/agent_result.py:108-132` | Result 载荷（`evidence` ≤12 条、≤400 字符）+ marker `<!-- agent-result/v1 -->` | ADS_CORE | GitHub comment | Core + Binding | HEAD `83400279` | 载荷约束是通用设计 |
| HY-EV-005 | `publish_agent_result.py:67-88` | Result 发布 + 精确 readback + `RESULT0` receipt | ADS_CORE | GitHub | Core：`ResultPublication` | HEAD `83400279` | `:100` 默认 repo 硬编码 |
| HY-EV-006 | `discover_agent_results.py` | Owner 侧 Result 发现 | ADS_CORE | GitHub | Core | HEAD `83400279` | — |
| HY-EV-007 | `native_v2_result.py`（23KB） | Native v2 Result 生成/rebind | ADS_CORE | GitHub | Core | HEAD `83400279` | `:31-50` result v2 shape |
| HY-EV-008 | `.agents/rules/evidence-format.md`（149 行） | 工具中立证据格式：Validation Plan vs Executed Result 四态（PASS/FAIL/NOT-RUN/BLOCKED）+ 5 条 already-covered 复用条件 | KNOWLEDGE | — | Knowledge：Validation Recipe（**核心可提升资产**） | HEAD `83400279` | 已由 `check_core_skill_boundaries.py` policy `validation.four-state-evidence` 强制 |
| HY-EV-009 | `validation_runner.py`（135 行） | 确定性 focused 计划执行器（argv-list 无 shell、逐检查 rc、`CHECK_TIMEOUT_SECONDS=1800`、心跳 <3s） | ADS_CORE | Python | Core：`ValidationRunner` | HEAD `83400279` | #2692/#2688 |
| HY-EV-010 | `validation_tiers.py`（60 行） | tier 语义（focused/impacted/full）+ `focused_suite_plan()` | ADS_CORE | pytest | Core：`ValidationTier` | HEAD `83400279` | `full` tier 需 Owner 触发 |
| HY-EV-011 | `agent_governance/observable_process.py`（16KB） | 唯一可观测进程原语（START→PHASE/PROGRESS→DONE\|FAIL、<3s heartbeat、wall deadline） | ADS_CORE | Python/Shell | Core：`ObservableProcess` | HEAD `83400279` | Huayan §6 契约的机器实现；通用性高 |
| HY-EV-012 | `tests/test_private_repo_ci_status_policy.py:13-16` | 私仓 CI 豁免证据文本冻结（`CI status not inspected by private-repository policy`） | HUAYAN_ONLY | `AGENTS.md:72` | Profile（`providers.github.ci_policy`） | HEAD `83400279` | 政策本身通用（"CI 不可作验收证据"可参数化），取值 Huayan |
| HY-EV-013 | `check_text_encoding.py` | UTF-8 / 文本编码检查 | KNOWLEDGE（通用） | — | Knowledge：Validation Recipe | HEAD `83400279` | 通用性高 |

---

## 10. Inventory — Section S8：Git Lifecycle

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-GL-001 | `check_git_delivery_boundaries.py:258-290` | `GIT_POLICY_EXPECTED`：branch classes / patterns / edges / `one_issue_one_active_branch` / `one_issue_one_open_pr` / `draft_pr_required` | ADS_CORE（模型）+ PROJECT_PROFILE（取值） | Git | Core：`GitLifecyclePolicy`；Profile：patterns | HEAD `83400279` | **75KB，最大的 conformance 检查器** |
| HY-GL-002 | `check_git_delivery_boundaries.py:264-269` | 分支命名正则（`feature/` `hotfix/` `release/x.y.z.w` `release/ads-vN.M`） | PROJECT_PROFILE | — | Profile（`git.branch_patterns`） | HEAD `83400279` | `release/ads-v*` 是 ADS 自身版本轴 |
| HY-GL-003 | `.agents/registry.json` → `governance_policies.git_policy` / `tag_policy` | 分支/合并/tag 冻结策略 | 混合 | — | Core：policy 契约；Profile：取值 | HEAD `83400279` | tag 不变量（annotated/immutable/exact-main-target/fresh-absence）为通用治理设计 |
| HY-GL-004 | `native_v2.py:181-182` | `canonical_branch_for()` = `governance/{issue}-{work_goal_id}` | PROJECT_PROFILE | — | Profile（`git.branch_naming`） | HEAD `83400279` | 分支命名规则是项目决策 |
| HY-GL-005 | `native_v2_owner.py:355-356, 428-429, 482-514` | tag 身份读取 / matching-refs / annotated tag 校验 / `truth_branch="main"` | ADS_CORE（机制）+ 硬编码 `main` | `gh`、Git | Core + Profile | HEAD `83400279` | — |
| HY-GL-006 | `check_native_v2_cutover.py` | v1→v2 cutover 完成度（32 mapped / 0 unmapped） | LEGACY / CONFORMANCE | — | 一次性，迁移后废止 | HEAD `83400279` | cutover 完成即无长期价值 |
| HY-GL-007 | `.github/workflows/ai-branch-lifecycle.yml`（11KB） | 合并后源分支删除 gate（`git.delete_source_branch_after_merge`） | ADS_CORE（机制）+ PROVIDER_BINDING（Actions） | GitHub Actions | Core：`BranchCleanup`；Binding：Actions | HEAD `83400279` | `:216-229` legacy 前缀白名单 |
| HY-GL-008 | `.agents/skills/branch-lifecycle/`、`git-commit/`、`pr/`、`branch-cleanup/` | Git 交付技能 | KNOWLEDGE | Git | Knowledge：Skill | HEAD `83400279` | 见 S10 |
| HY-GL-009 | `check_local_execution_bootstrap.py` / `local_execution_bootstrap.py:104-106` | 控制面 bootstrap（accepted control-plane = `refs/remotes/origin/main`） | ADS_CORE + PROJECT_PROFILE | `origin/main` | Core + Profile | HEAD `83400279` | "控制面与工作分支分离"是通用原则；ref 名是项目取值 |

---

## 11. Inventory — Section S9：GitHub / ProjectV2 / CI Dependency

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-PV-001 | `agent_governance/github_store.py`（45KB，全文） | 唯一生产 GitHub I/O 边界：`GhTransport`、`_api`（`["gh","api",endpoint]`）、读端点（issue/comments/open-prs/pr/branch-head/compare/visibility）、写端点（create_comment/patch_issue_body CAS）、重试/超时/分页/readback 策略 | PROVIDER_BINDING | `gh` CLI、GitHub REST/GraphQL | Binding（GitHub Reference Implementation） | HEAD `83400279` | `:1-23` 自述 "single owner of production GitHub I/O"；`:458-460` transport 只用于测试注入，**不能替换 Provider** |
| HY-PV-002 | `agent_governance/repository_profile.py:25-33, 64-76` | 仓库/项目身份注入点（`HUAYAN_REPOSITORY` / `HUAYAN_PROJECT_NUMBER`，默认 `skawu/huayan` / Project `2`） | PROJECT_PROFILE | 环境变量 | Profile（`identity.repository` / `providers.github.project_number`） | HEAD `83400279` | **唯一已存在的身份抽象**，是去项目化的正确方向 |
| HY-PV-003 | `agent_governance/repository.py` | 路径解析/读取工具 | ADS_CORE | — | Core（util） | HEAD `83400279` | — |
| HY-PV-004 | `agent_governance/ready_admission.py:59-82, 240-302` | ProjectV2 GraphQL 读：`FIELD_WORK_TYPE="WorkType"`、`FIELD_PRODUCT_STAGE="ProductStage"`、`FIELD_PRODUCT_VERSION="产品版本"`；`fieldValueByName` 别名查询；`parent{number}` | PROVIDER_BINDING + PROJECT_PROFILE | ProjectV2 GraphQL | Binding（GitHub ProjectV2）+ Profile（field names） | HEAD `83400279` | 字段标题可经 `field_titles` 覆盖（`:240-246`），但默认值硬编码 |
| HY-PV-005 | `prepare_ready.py:53-57, 89-115, 174-177` | ProjectV2 写投影：`gh project item-add` / `item-edit` / `gh issue edit --add-sub-issue` / `gh api -X PATCH` | PROVIDER_BINDING | `gh`、ProjectV2 | Binding | HEAD `83400279` | — |
| HY-PV-006 | `prepare_ready_v2.py:33-50, 93-121, 167-207` | ProjectV2 ID-based 写适配（`--field-id` + `--single-select-option-id`）+ `addSubIssue` mutation | PROVIDER_BINDING | `gh` 2.92+、ProjectV2 GraphQL | Binding | HEAD `83400279` | 版本敏感的适配层（#2385/#2395） |
| HY-PV-007 | `sync_project_options.py:23-46, 151-230, 239-249` | ProjectV2 单选选项演进（仅 `WorkType` / `ProductStage`），`updateProjectV2Field` mutation | PROVIDER_BINDING | ProjectV2 | Binding | HEAD `83400279` | 选项演化无 ADS 状态映射语义 |
| HY-PV-008 | `owner_v2.py` / `native_v2.py` / `native_v2_owner.py` 中的 `gh api` 调用点 | live-fact 适配器 | PROVIDER_BINDING | `gh` | Binding | HEAD `83400279` | `owner_v2.py:91` 用 `pull_request` 键判定 PR；`native_v2.py:128-162` 用 `search/issues` 自由文本查询 |
| HY-PV-009 | `bootstrap_remote_main.py`（49 行 facade）/ `_bootstrap_remote_main_impl.py:82-131, 316-461`（真实承载文件） | remote-main bootstrap（`git ls-remote origin refs/heads/main`、`git fetch`、`git worktree add`、`sys.executable` 子进程） | ADS_CORE + PROJECT_PROFILE | git、`origin`、`main`、Python | Core + Profile | HEAD `83400279` | 使用 `git worktree`，与 workspace_entry GATE156 的禁嵌套 worktree 需交叉核对 |
| HY-PV-010 | `.github/workflows/ai-governance-check.yml` | PR 治理字段门禁（关联 Issue/变更范围/DoD Gate/Owner Review Gate/验证命令/验证结果） | ADS_CORE（字段契约）+ PROVIDER_BINDING（Actions） | GitHub Actions | Core：PR contract；Binding：Actions | HEAD `83400279` | `:22-77` |
| HY-PV-011 | `.github/workflows/ai-governance-smoke.yml`（10.5KB） | governance 冒烟：unittest discover + 显式 pytest 列表 + 40+ `check_*.py` + fail-closed 汇总 | CONFORMANCE + PROVIDER_BINDING | GitHub Actions、Python | Conformance：套件定义；Binding：Actions runner | HEAD `83400279` | `:37` PYTHONPATH；`:39` discover；`:53-63` pytest 列表；`:71-254` checker 链与汇总 |
| HY-PV-012 | `.github/workflows/project-state-sync.yml` | Project 状态汇总（pwsh + `Sync-ProjectState.ps1`） | PROVIDER_BINDING + HUAYAN_ONLY | `gh`、pwsh | Binding 或废弃 | HEAD `83400279` | `:22` `shell: pwsh` |
| HY-PV-013 | `.github/workflows/owner-gate-wecom-notify.yml`（6.4KB） | Owner Gate → 企业微信通知 | HUAYAN_ONLY | WeCom webhook | Profile（通知渠道）或废弃 | HEAD `83400279` | `:185` `--project "Huayan"` 硬编码 |
| HY-PV-014 | `.github/workflows/ai-post-merge-sync.yml` / `ai-baseline-snapshot.yml` / `ai-pr-batch-review.yml` | manual/dry-run 辅助 workflow | LEGACY | GitHub Actions | 合并或废弃 | HEAD `83400279` | 均为 dry-run/manual-only |
| HY-PV-015 | `.github/workflows/text-encoding-check.yml` | 编码检查（复用 ADS checker） | KNOWLEDGE + PROVIDER_BINDING | GitHub Actions | Knowledge recipe + Binding | HEAD `83400279` | `:46-80` |
| HY-PV-016 | `.github/workflows/ci.yml` / `nightly.yml` / `release.yml` / `architecture-baseline.yml` / `docs-quality.yml` / `structure-guard.yml` | Huayan 产品 CI（Qt/CMake、架构边界、文档质量、目录结构） | HUAYAN_ONLY | Qt 6.8.3、CMake、Ninja、MSVC/MinGW/GCC | 不迁移 | HEAD `83400279` | `ci.yml:23-24` `HUAYAN_QT_VERSION 6.8.3` |
| HY-PV-017 | `.github/ai-governance/owner-gate-policy.yml` | Owner Gate 标签/严重度策略 | HUAYAN_ONLY | — | Profile（`owner_gate.labels`） | HEAD `83400279` | `产品方向确认`、`发布阻塞`、`affects:v1.0.0.0` |
| HY-PV-018 | `.github/ai-governance/{final-acceptance,owner-decision,wecom-notification}-template.md`、`owner-gate-readme.md` | Owner Gate 模板与说明 | ADS_CORE（模板机制）+ HUAYAN_ONLY（内容） | — | Knowledge：Task/Decision Template | HEAD `83400279` | — |
| HY-PV-019 | `scripts/ai/classify_owner_gate.py:103-105` | Owner Gate 分类 + 通知体 `【Huayan｜…】`（解析 policy YAML 的子集） | HUAYAN_ONLY | — | Profile | HEAD `83400279` | 自实现 YAML 子集解析器是脆弱点 |
| HY-PV-020 | `scripts/ai/notify_wecom_owner_gate.py:65-122`、`send_wecom_notification.py:13-55` | 企业微信 webhook 通知 | HUAYAN_ONLY | WeCom webhook、urllib | Profile（`integrations.notification`）或废弃 | HEAD `83400279` | 项目名默认 `"Huayan"` |
| HY-PV-021 | `scripts/ai/update_owner_gate_audit.py:11-89` | Owner Gate 通知审计（marker `<!-- huayan:owner-gate-wecom-notified:v1 -->`） | HUAYAN_ONLY | `gh` | Profile 或废弃 | HEAD `83400279` | — |
| HY-PV-022 | `check_github_metadata_language.py` | GitHub metadata 中文化检查（CJK vs Latin 比例） | KNOWLEDGE + PROJECT_PROFILE | — | Knowledge（可参数化 language policy） | HEAD `83400279` | 通用性高，只需把"中文"参数化 |
| HY-PV-023 | `check_local_ai_tooling.py` | 本地 AI 工具配置守卫 | ADS_CORE | — | Core | HEAD `83400279` | — |

**Provider 抽象层结论（关键）**：审计确认**不存在可替换 GitHub 的 Provider 抽象**。仅有三处"弱抽象"：(1) `GitHubStore.__init__(transport=...)` 测试注入点；(2) `runtime_gate.WorkStateResolver` Protocol（resolver 协议，不是 SCM 接口）；(3) `repository_profile` 身份注入点。所有端点字符串、`gh` 子命令、GraphQL 操作文本均内联硬编码。

---

## 12. Inventory — Section S10：Knowledge Assets（Rule / Skill / Template / Registry / Memory / ADR / Command）

### 12.1 Rules（`.agents/rules/`，13 个文件，registry 登记 10 个）

| ID | source path | purpose | classification | dependency | migration destination | provenance | notes |
|---|---|---|---|---|---|---|---|
| HY-KB-001 | `rules/ai-collaboration.md` | 跨 AI/子 Agent 显式派发；事实源与转发职责分离 | ADS_CORE → KNOWLEDGE（Rule） | GitHub Issue/PR | Knowledge：`rule.multi-agent-relay` | HEAD `83400279` | 已由 `check_agent_collaboration.py` 强制 |
| HY-KB-002 | `rules/evidence-format.md` | 工具中立证据四态 + already-covered 复用条件 | KNOWLEDGE（Rule） | — | Knowledge：`rule.evidence-format` | HEAD `83400279` | 已由 `validation.four-state-evidence` 强制；**最高可迁移价值** |
| HY-KB-003 | `rules/git-review-rules.md` | Git Flow 双层事实 + 分支/PR/审查规则 + 根目录硬门禁 + writer fence 附录 | ADS_CORE → KNOWLEDGE（Rule） | Git、`origin/main` | Knowledge：`rule.git-lifecycle` | HEAD `83400279` | 概念通用，`develop/main` 取值属 Profile |
| HY-KB-004 | `rules/result-publication.md` | Canonical Result 发布门（`agent-result/v1` + `RESULT0` + Owner Discovery） | ADS_CORE → KNOWLEDGE | GitHub Issue comment | Knowledge：`rule.result-publication` | HEAD `83400279` | **registry 未登记**（登记缺口） |
| HY-KB-005 | `rules/owner-execution-delegation.md`（292 行） | Role-first Authority 角色模型 + Owner 直执优先 + 委托必要性 Gate + workspace/control-plane/writer 边界 | 混合：ADS_CORE（原则）+ HUAYAN_ONLY（HR-01..06 / HR-DEV-01） | — | Core：Authority Model；Profile：角色码 | HEAD `83400279` | **registry 未登记**（登记缺口） |
| HY-KB-006 | `rules/local-execution-hygiene.md` | 本地临时 helper 零默认预算；允许编辑路径；packet 卫生字段 | ADS_CORE → KNOWLEDGE | 本地执行 adapter | Knowledge：`rule.local-execution-hygiene` | HEAD `83400279` | **registry 未登记**；由运行时 adapter 强制（不在 governance profile） |
| HY-KB-007 | `rules/wbs-governance.md`（173 行） | WBS 语义冻结：Product Version≠WBS≠Task、四类边界（KEEP/MERGE/SPLIT/DEMOTE）、四问 Gate、Artifact Coverage | ADS_CORE → KNOWLEDGE | — | Knowledge：`rule.work-breakdown` + Task Template | HEAD `83400279` | 由 `test_wbs_governance_contracts.py` 强制 |
| HY-KB-008 | `rules/security-rules.md` | 凭据/代码安全/Git 红线/测试红线/外部权限/依赖许可证 | KNOWLEDGE（Rule） | — | Knowledge：`rule.security-baseline` | HEAD `83400279` | 主体靠 Prompt + owner-gate 人工 |
| HY-KB-009 | `rules/documentation-governance.md` | 文档治理边界、单一 canonical 源、Knowledge Preservation 三选一 | KNOWLEDGE（Rule） | `docs/manifest.yaml` | Knowledge（Documentation Governance） | HEAD `83400279` | 主体靠 Prompt + docs 工具 |
| HY-KB-010 | `rules/huayan-project-rules.md` | 项目身份（模型驱动工业平台）、架构目录边界、产品事实读取链 | HUAYAN_ONLY | — | Profile（`rules.project`） | HEAD `83400279` | `status: needs-review`，无 active executor（纯 Prompt） |
| HY-KB-011 | `rules/qt-cmake-qml-rules.md` | Qt/QML/CMake 规则；`build.cmd` 唯一构建入口 | HUAYAN_ONLY | Qt 6.8.3、CMake | Profile（`rules.toolchain`） | HEAD `83400279` | 构建入口契约被 `check_core_skill_boundaries.py` CSB090 强制 |
| HY-KB-012 | `rules/documentation-rules.md` | 旧式文档规则（YAML frontmatter、`_EN/_CN` 双语） | LEGACY | — | 不迁移 | HEAD `83400279` | `status: needs-review`；与 manifest/tools-docs 契约格式不一致 |
| HY-KB-013 | `rules/autonomous-execution.md` | 自述"redirected compatibility rule"，但同时是 Work Closure A~D 的唯一事实源（Max Rounds=5、`CLOSING→CLOSED`、退出态含 `needs-decision`） | 混合：LEGACY（自述 redirect）+ ADS_CORE（Work Closure 语义） | — | Core：`rule.work-closure`（需先拆分身份冲突） | HEAD `83400279` | `:3` 声明旧自治语义失效；`check_agent_root_contract.py:134-163` 以 28 个 marker 冻结。**HD-01 = DECIDED**（`skawu/ADS#4`）：拆出独立 `rule.work-closure`，本文件降级为纯 compatibility redirect；`max_rounds` 属 Work Contract / Goal Envelope；V4 保留 `CLOSING/CLOSED` |

### 12.2 Skills（`.agents/skills/`，35 个）

| ID | source path | purpose | classification | migration destination | notes |
|---|---|---|---|---|---|
| HY-SK-001 | `skills/atomic-task-gate/` | 执行资格唯一门（ownership=execution-eligibility → gate-record） | ADS_CORE → KNOWLEDGE（Skill） | Knowledge：`skill.atomic-task-gate` | Core Skill Contract |
| HY-SK-002 | `skills/owner-gate/` | Owner 裁决记录，六态冻结，禁 AI 自批 | 混合：ADS_CORE（决策门）+ HUAYAN_ONLY（Owner 概念） | Knowledge + Profile | — |
| HY-SK-003 | `skills/branch-lifecycle/` | 分支生命周期安全边界 + Git Flow 双层 truth + Closure Gate | KNOWLEDGE（Skill） | Knowledge：`skill.branch-lifecycle` | Core Skill Contract（AT-07B） |
| HY-SK-004 | `skills/planning/` | 非原子任务 → 无环 Atomic Task DAG | KNOWLEDGE（Skill） | Knowledge：`skill.planning` | Core Skill |
| HY-SK-005 | `skills/coding/` | 授权分支最小实现；正文含 `build.cmd` 硬门禁 | KNOWLEDGE（Skill）+ HUAYAN_ONLY（构建命令） | Knowledge：`skill.coding` + Profile | **Core Skill 正文携带 Huayan 构建语义** |
| HY-SK-006 | `skills/validation/` | 唯一 Validation Owner；profile 执行 + 四态证据回写 | KNOWLEDGE（Skill） | Knowledge：`skill.validation` | Core Skill |
| HY-SK-007 | `skills/git-commit/` | 形成 commit-record；禁 main 提交/force-push | KNOWLEDGE（Skill） | Knowledge：`skill.git-commit` | Core Skill |
| HY-SK-008 | `skills/pr/` | Draft PR 创建 + Ready/merge | KNOWLEDGE（Skill） | Knowledge：`skill.change-request` | Core Skill |
| HY-SK-009 | `skills/code-review/` | 单 PR 只读 pre-merge 审查 + 10 项 Gate envelope | KNOWLEDGE（Skill） | Knowledge：`skill.code-review` | Core Skill |
| HY-SK-010 | `skills/audit/` | 手动、只读治理审计 | KNOWLEDGE（Skill） | Knowledge：`skill.audit` | **本任务（ADS-M0-001）使用的技能原型** |
| HY-SK-011 | `skills/branch-cleanup/` | 合并后安全删除源分支 | KNOWLEDGE（Skill，restricted） | Knowledge | restricted |
| HY-SK-012 | `skills/context-pruning/` | 令牌预算下最小上下文裁剪 | KNOWLEDGE（Skill） | Knowledge：`skill.context-pruning` | 未来 HyAgent Context Engine 的输入 |
| HY-SK-013 | `skills/debug-radar/` | C++20/QML 结构化调试 | KNOWLEDGE（Skill）+ HUAYAN_ONLY（技术栈） | Knowledge：`skill.debug-radar`（需技术栈参数化） | — |
| HY-SK-014 | `skills/docs-migration/` | 限定范围文档迁移 | KNOWLEDGE（Skill） | Knowledge | — |
| HY-SK-015 | `skills/docs-whisperer/` | 文档清晰度/准确性/双语审查 | KNOWLEDGE（Skill） | Knowledge | 双语部分属 Profile |
| HY-SK-016 | `skills/issue-gardener/` | Issue 元数据卫生（advisory-first） | KNOWLEDGE（Skill） | Knowledge | — |
| HY-SK-017 | `skills/pr-narrator/` | 从 git 历史/Issue/证据生成 PR 描述 | KNOWLEDGE（Skill） | Knowledge：`skill.pr-narrative` | 通用性高 |
| HY-SK-018 | `skills/release-executor/` | 发布检查清单 + Owner Gate | KNOWLEDGE（Skill，restricted） | Knowledge：`skill.release` | grandfather 例外 |
| HY-SK-019 | `skills/repo-cartographer/` | 映射仓库/CMake target/QML-qrc 结构 | KNOWLEDGE（Skill）+ HUAYAN_ONLY（部件） | Knowledge（需技术栈参数化） | — |
| HY-SK-020 | `skills/retrospective-bot/` | 结构化复盘 + 治理改进 | KNOWLEDGE（Skill） | Knowledge：`skill.retrospective` | 对应 ADS 的 Experience 候选来源 |
| HY-SK-021 | `skills/spec-aligner/` | 模糊需求 → 结构化范围文档 | KNOWLEDGE（Skill，manual-only） | Knowledge | — |
| HY-SK-022 | `skills/wbs-planner/` | 基线 → 第一层 WBS/Gate 候选计划 | KNOWLEDGE（Skill） | Knowledge：`skill.wbs-planner` | `review_required=true` 设计可复用 |
| HY-SK-023 | `skills/wbs-reviewer/` | WBS/Gate 独立语义质量审核 | KNOWLEDGE（Skill） | Knowledge：`skill.wbs-reviewer` | — |
| HY-SK-024 | `skills/ui-ux-pro-max/` | Redirect → `huayan-ui-ux` | LEGACY（redirect） | 不迁移 | — |
| HY-SK-025 | `skills/huayan-ui-ux/` | Huayan Qt/QML 工业 UI/UX 设计 | HUAYAN_ONLY | Profile（`skills.project`） | 未来 Qt Domain Pack 候选 |
| HY-SK-026 | `skills/industry-suite/` | Huayan 行业套件放置与防膨胀 | HUAYAN_ONLY（manual-only） | Profile | — |
| HY-SK-027 | `skills/qt-cmake-qml-debug/` | Qt/QML/CMake 故障诊断 | HUAYAN_ONLY | Profile / 未来 Qt Domain Pack | — |
| HY-SK-028 | `skills/screen-recording/` | Huayan Runtime/Designer 录屏证据 | HUAYAN_ONLY | Profile | — |
| HY-SK-029 | `skills/screenshot-capture/` | Huayan UI 截图证据 | HUAYAN_ONLY | Profile | — |
| HY-SK-030 | `skills/ci-workflow-review/` | Redirect → `code-review` | LEGACY（redirect） | 不迁移 | — |
| HY-SK-031 | `skills/issue-splitter/` | Redirect → `planning` | LEGACY（redirect） | 不迁移 | — |
| HY-SK-032 | `skills/issue-triage/` | Redirect → `atomic-task-gate` | LEGACY（redirect） | 不迁移 | — |
| HY-SK-033 | `skills/local-validation/` | Redirect → `validation` | LEGACY（redirect） | 不迁移 | — |
| HY-SK-034 | `skills/pr-review/` | Redirect → `code-review` | LEGACY（redirect） | 不迁移 | — |
| HY-SK-035 | `skills/security-buddy/` | Redirect → `code-review` | LEGACY（redirect） | 不迁移 | — |
| HY-SK-036 | `skills/TEMPLATE.md` | Skill 模板 | KNOWLEDGE（Task/Asset Template） | Knowledge：Skill Schema/模板 | 对应 ADS 的 Skill Contract schema 来源 |

### 12.3 Templates（`.agents/templates/`，17 个）→ ADS 概念映射

| ID | source path | ADS 对应概念 | classification | migration destination | notes |
|---|---|---|---|---|---|
| HY-TP-001 | `templates/atomic-task-plan.md` | Task Contract（= Work Contract 落地） | KNOWLEDGE | Knowledge：Task Template（primary） | 含 Route/Profile/Gate/范围/stop conditions |
| HY-TP-002 | `templates/issue-intake.md` | WorkItem 模板（intake 段） | KNOWLEDGE | Knowledge：Task Template | Runtime/Profile 与 stop conditions 通用 |
| HY-TP-003 | `templates/ISSUE_TEMPLATE.md` | 最小 WorkItem 模板 | KNOWLEDGE | Knowledge：Task Template（minimal） | 10 行 |
| HY-TP-004 | `templates/PR_TEMPLATE.md` | ChangeRequest / Delivery 模板 | KNOWLEDGE | Knowledge：Result/Delivery Template | 含 Validation Profile 表 + Owner Gate |
| HY-TP-005 | `templates/pr-writeback.md` | Result 模板 | KNOWLEDGE | Knowledge：Result Template | 范围/不做/变更文件/验证/风险 |
| HY-TP-006 | `templates/agent-result.md` | Result Envelope（completed/partial/blocked/needs-decision） | ADS_CORE（契约）+ KNOWLEDGE（模板） | Core：Result Envelope；Knowledge：模板 | **信封语义是 Core** |
| HY-TP-007 | `templates/agent-task-relay.md` | 外部 bounded 协作派发 | KNOWLEDGE | Knowledge：Relay Template | 明确禁用于本地 ordinary dispatch |
| HY-TP-008 | `templates/review-evidence.md` | Review/Evidence 模板 | KNOWLEDGE | Knowledge：Review Template | review.pr 的 Gate envelope + findings |
| HY-TP-009 | `templates/REVIEW_CHECKLIST.md` | Evidence checklist | KNOWLEDGE | Knowledge：Review Checklist | — |
| HY-TP-010 | `templates/WBS_ISSUE_TEMPLATE.md` | WBS / Work Package 模板 | KNOWLEDGE | Knowledge：WorkPackage Template | Parent/Authority/Coverage/边界判定 |
| HY-TP-011 | `templates/WBS_REVIEW_TEMPLATE.md` | WBS Review 模板（12 项审查） | KNOWLEDGE | Knowledge：Review Template（WBS） | — |
| HY-TP-012 | `templates/openspec-change.md` | Spec 判定模板 | LEGACY | 不迁移 | 绑定已被降级的 openspec |
| HY-TP-013 | `templates/AGENTS.template.md` | 子仓库/项目根契约模板 | KNOWLEDGE | Knowledge：Root Contract Template | 16 行，入口顺序 + 快速规则 |
| HY-TP-014 | `templates/RETROSPECTIVE_TEMPLATE.md` | 复盘模板（6 列） | KNOWLEDGE | Knowledge：Retrospective Template | — |
| HY-TP-015 | `templates/TECHNICAL_PROPOSAL_TEMPLATE.md` | 技术方案模板 | KNOWLEDGE | Knowledge：Proposal Template | 12 行 |
| HY-TP-016 | `templates/owner-decision-template.md`（位于 `.github/ai-governance/`） | Human Decision 模板 | KNOWLEDGE | Knowledge：Decision Template | — |
| HY-TP-017 | `templates/final-acceptance-template.md`（位于 `.github/ai-governance/`） | Acceptance 模板 | KNOWLEDGE | Knowledge：Acceptance Template | — |

### 12.4 Commands（`.agents/commands/`，5 个）

| ID | source path | classification | notes |
|---|---|---|---|
| HY-CM-001 | `commands/review.md`（1.3KB） | KNOWLEDGE | 可选入口，不得覆盖 Skill |
| HY-CM-002 | `commands/debug.md` | KNOWLEDGE | — |
| HY-CM-003 | `commands/doc-review.md` | KNOWLEDGE | — |
| HY-CM-004 | `commands/mr-summary.md` | KNOWLEDGE | — |
| HY-CM-005 | `commands/test-plan.md` | KNOWLEDGE | — |

### 12.5 Memory（`.agents/memory/**`）

| ID | source path | classification | migration destination | notes |
|---|---|---|---|---|
| HY-MEM-001 | `memory/MEMORY.md`、`memory/index.md`、`memory/README.md` | ADS_CORE（机制）+ HUAYAN_ONLY（内容） | Core：Memory Contract；Profile：内容 | memory 层为 navigation-only，权威边界见 `README.md:19-84` |
| HY-MEM-002 | `memory/topics/user-preferences.md:11-38` | KNOWLEDGE | Pattern：PR 快速审核 6 要点；Validation Recipe：工作区收尾纪律 | 通用性高 |
| HY-MEM-003 | `memory/topics/architecture.md:20-24`、`known-defects.md:8` | KNOWLEDGE | Pattern："已有实现 ≠ 已完成"、"历史证据 ≠ 当前权威" | 通用 |
| HY-MEM-004 | `memory/topics/known-defects.md:35`、`tooling-traps.md:31-33` | KNOWLEDGE | Validation Recipe：失败必须按当前证据分类（regression/pre-existing/environment/infrastructure） | 通用 |
| HY-MEM-005 | `memory/topics/env-build.md:10-17` | KNOWLEDGE + HUAYAN_ONLY | Recipe（半通用）；`build.cmd` 部分属 Profile | — |
| HY-MEM-006 | `memory/topics/known-defects.md:22` | HUAYAN_ONLY | Failure Signature（项目专属）：`HUAYAN_BUILD_REALTIME` 悬空配置 | — |
| HY-MEM-007 | `memory/topics/tooling-traps.md:37` | ADS_CORE（契约） | Core：memory "无可保留稳定事实" 的显式声明语义 | 好设计 |

### 12.6 ADR / Registry / Adapters / External / Examples

| ID | source path | classification | migration destination | notes |
|---|---|---|---|---|
| HY-KB-014 | `.github/architecture/adr-registry.json` + `docs/zh-CN/04-系统架构/ADR/**`（13 条，ADR-HY-005..016） | KNOWLEDGE（ADR）+ HUAYAN_ONLY（条目） | Knowledge：ADR Registry 机制 + ADR-HY-016 作为跨系统边界先例 | `ADR-HY-016`（`lifecycle: in-review`）是唯一直接涉及 Agent 语义接口的 ADR，其"P0 只读/不新增部署单元/独立契约版本轴"三段可直接作为 ADS Provider/Contract 的 ADR 先例 |
| HY-KB-015 | `.agents/adapters/manifest.json` + `.agents/adapters/opencode/**` | ADS_CORE（机制）+ PROJECT_PROFILE（目标） | Core：Adapter Contract；Profile：目标根（`.opencode/`/`.claude/`/`.omo/`） | 全部 `canonical=false` |
| HY-KB-016 | `.agents/scripts/sync_agent_assets.py`（340 行）+ `.ps1`/`.sh` wrapper | ADS_CORE（同步机制） | Core：Asset Sync | 离线、不安装、不读凭据；`--check`/`--write` |
| HY-KB-017 | `.agents/external/{external-skill-references,license-review}.md` | KNOWLEDGE（外部评估快照） | Knowledge：External Asset Provenance | `manual-only`、`canonical=false`；README 不复述结论 |
| HY-KB-018 | `.agents/examples/**`（10 个：通用 5 + WBS 5） | KNOWLEDGE（示例） | Knowledge：Example（non-normative） | WBS 反模式示例是高价值 Pattern 素材 |
| HY-KB-019 | `architecture-blueprint/SENIOR-DEV-TASK-PROMPTS.md` | LEGACY | 不迁移 | `Status: archive` |

**Rule ↔ Checker 强制对照（关键缺口）**：13 个 Rule 中仅 4 个（`git-review`、`evidence-format`、`wbs-governance`、`ai-collaboration`）有对应 `check_*.py` 且纳入 governance profile；`huayan-project`、`documentation-rules` 完全无 checker（纯 Prompt）；`autonomous-execution`、`documentation-governance`、`qt-cmake-qml`、`security` 属"部分锚点/shadow + 主体靠 Prompt"；3 个 Rule 未登记 registry。

---

## 13. Inventory — Section S11：Tests / Conformance Assets

| ID | scope | classification | migration destination | notes |
|---|---|---|---|---|
| HY-TS-001 | `tests/test_work_control_v2.py`、`test_claim_arbitration.py`、`test_execution_contract.py`、`test_ready_admission.py`、`test_runtime_action_gate.py`、`test_machine_authority_receipt.py`、`test_mandatory_evidence.py`、`test_agent_result.py`、`test_result_rebind.py`、`test_convergence_correction.py`、`test_owner_delegation_gate.py`、`test_owner_intake_bounds.py`、`test_packet_precheck.py`、`test_task_evaluation.py`、`test_agent_collaboration.py`、`test_domain_contract_single_definition.py`（16 个；自 source HEAD 重算的唯一集合，五组互斥并集 = 58） | CONFORMANCE（generic） | Conformance：`ads-core` 主套件 | 注入 fixture、逻辑/契约断言 |
| HY-TS-002 | `tests/test_github_store.py`、`test_github_store_transcript_isolation.py`、`test_bootstrap_remote_main.py`、`test_prepare_ready.py`、`test_prepare_ready_v2.py`（5 个） | CONFORMANCE（Provider） | Conformance：`provider-github` | 确定性 fake transport |
| HY-TS-003 | `tests/test_private_repo_ci_status_policy.py`、`test_sync_project_options.py`、`test_governance.py`、`test_preflight_registry.py`、`test_agent_root_contract.py`、`test_agent_phase_loading.py`、`test_agent_skill_lifecycle.py`、`test_agent_context.py`、`test_agent_projection.py`、`test_agent_adapter_render.py`、`test_core_skill_boundaries.py`、`test_git_delivery_boundaries.py`、`test_instruction_scopes.py`、`test_policy_enforcement_coverage.py`、`test_wbs_governance_contracts.py`、`test_developer_generic_trigger.py`（约 16 个） | CONFORMANCE（Huayan-frozen） | 部分重写为 generic；冻结矩阵部分保留在 Huayan | 断言 `.agents/` 冻结矩阵 / AT-0x / registry / 项目板 |
| HY-TS-004 | `tests/test_workspace_entry.py`、`test_local_execution_adapter.py`、`test_local_execution_bootstrap.py`、`test_local_workspace_authority.py`、`test_local_workspace_contract.py`、`test_main_completion_baseline.py`、`test_developer_work_session.py`、`test_observable_process.py`、`test_observable_progress_contract.py`、`test_control_plane_guard.py`、`test_repository_profile.py`、`test_role_authority_neutrality.py`、`test_project_planning_route.py`（13 个） | CONFORMANCE（generic） | Conformance：`ads-core` / `executor-local` | — |
| HY-TS-005 | `tests/test_native_v2.py`、`test_native_v2_cutover.py`、`test_native_v2_owner.py`、`test_native_v2_result.py`、`test_native_v2_roles.py`、`test_owner_dispatcher.py`、`test_owner_dispatcher_orchestrator.py`、`test_self_discovery.py`（8 个） | CONFORMANCE（generic，Provider-mixed） | Conformance：`ads-core` + `provider-github` | cutover 测试为 LEGACY |
| HY-TS-006 | `tests/fixtures/stage_aware_local_bootstrap_cases.json` | CONFORMANCE（fixture） | Conformance | 41 行 |
| HY-TS-007 | `.github/workflows/ai-governance-smoke.yml:37-254` | CONFORMANCE（runner 编排） | Conformance：CI binding | 两条独立路径：runner（`validation_tiers`/`validation_runner`）与 workflow discover |
| HY-TS-008 | `tools/validation/**`、`tools/architecture/test_*.py`、`tools/ci/test_*.py`、`tools/docs/test_*.py` | HUAYAN_ONLY（产品 CI/文档治理） | 不迁移 | 根 `tests/`（123 个 Qt/C++ 文件）无任何 AI/ADS 测试 |
| HY-TS-009 | `tools/ai-governance/tests/*`（59 个 `.py` = 58 个 `test_*.py` + `__init__.py`；无 `conftest.py`；48 个导入 `unittest`、6 个导入 `pytest`；HY-TS-001..005 分组已按 source HEAD 重算，互斥且完整覆盖 58 个文件） | 见 HY-TS-001..005 拆分 | — | 双框架并行是迁移期负担 |

---

## 14. Inventory — Section S12：Legacy / Deprecated / Unknown

### 14.1 LEGACY（可证实的 dry-run skeleton 与历史兼容层）

| ID | source path | 证据 | 处置 |
|---|---|---|---|
| HY-LG-001 | `check_merge_gate.py` | `:16` `"tool":"check_merge_gate"..."status":"skeleton"`、`:17` `decision="manual-review-required"` | 丢弃 |
| HY-LG-002 | `validate_issue.py` | `:12` `"status":"skeleton"` | 丢弃（已有 `check_atomic_issue.py`） |
| HY-LG-003 | `write_audit_record.py` | `:12` `"status":"skeleton"` | 丢弃 |
| HY-LG-004 | `sync_current_state.py` | `:12` + `:13` `current_state_doc="docs/00-project/current-state.md"`（路径不存在） | 丢弃 |
| HY-LG-005 | `collect_baseline.py` | `:12` + `:13` 空 baseline 结构 | 丢弃 |
| HY-LG-006 | `classify_pr.py` | `:12` | 丢弃（真实分类在 `tools/ci/classify_changes.py`） |
| HY-LG-007 | `generate_action_plan.py` / `apply_action_plan.py` | `:12` `"status":"skeleton"`；`requires_user_confirmation=True` | 丢弃 |
| HY-LG-008 | `native_v2_migrate.py` | v1→v2 迁移工具 | 迁移期保留于 Huayan，不进入 ADS |
| HY-LG-009 | `check_native_v2_cutover.py` | cutover 完成度检查 | 同上 |
| HY-LG-010 | `runtime_gate.py:1959-2489` | AI-L4-LEGACY-BOOTSTRAP-01（#2318）+ rollout 时间戳常量 | 不迁移 |
| HY-LG-011 | `check_execution_contract.py` | v1 `huayan_execution` 契约整体 | 不迁移（v2 取代） |
| HY-LG-012 | `prepare_ready.py:132,199` | `defined` / `admission-pending` v1 生命周期词 | 不迁移 |
| HY-LG-013 | `tools/ai-governance/README.md` | 自述 "Huayan AI Project OS"，与现行语义不一致 | 重写或删除 |
| HY-LG-014 | 7 个 redirect Skill（HY-SK-024, 030-035） | `replaced_by` 字段 | 不迁移（redirect 是项目级兼容，不是 ADS 概念） |

### 14.2 DEPRECATED（存在但与现行事实源冲突）

| ID | source path | 冲突证据 | 处置 |
|---|---|---|---|
| HY-DP-001 | `rules/documentation-rules.md` | `registry.json` 中 `status: needs-review`；`_EN.md`/`_CN.md` 约定与 `docs/manifest.yaml` + `tools/docs/rules.json` frontmatter 契约不一致 | 删除或明确降级 |
| HY-DP-002 | `rules/huayan-project-rules.md` | `status: needs-review`，无 active executor | 降级为 Project Profile 数据 |
| HY-DP-003 | `.github/ISSUE_TEMPLATE/product_task.yml:70-76` | 引用 `docs/ai-governance/PROJECT_CONTEXT.md`（历史 AI OS 路径，非现行事实源） | 修复死链 |
| HY-DP-004 | `rules/autonomous-execution.md` | `:3` 自述 redirect，但 `check_agent_root_contract.py:134-163` 把它当 Work Closure 唯一事实源 | **HD-01 = DECIDED**：拆分身份，Work Closure 移入独立 Core Rule，本文件仅保留 redirect |
| HY-DP-005 | `archive/schemas-legacy/ai-governance/merge-gate-report.schema.json` | 含 `ci_status` 字段，与私仓 CI 政策（`AGENTS.md:72`）冲突 | 保持隔离，不得复用 |
| HY-DP-006 | `templates/openspec-change.md` | openspec 已被降级为 non-canonical | 删除或标记 |

### 14.3 UNKNOWN（记录后继续，不构成 stop condition）

| ID | source path / 问题 | 为何无法定类 | 待裁决问题 |
|---|---|---|---|
| HY-UK-001 | `runtime_gate.py` 整体（2489+ 行） | 单文件同时承载 Core 判定、Provider 解析、legacy bootstrap 三类职责；文件级分类必然错误，已按职责拆为 HY-GT-001..008 四条，但**拆分边界**仍需架构决策 | 拆分方案（Core/Provider/legacy）需在 M1 前由 Human 确认 |
| HY-UK-002 | `check_core_skill_boundaries.py`（60KB） | 同时冻结 Core Skill 契约（通用）与 CSB090 `build.cmd` 契约（Huayan） | 是否把 CSB090 移出 Core Skill 边界检查器 |
| HY-UK-003 | `local_execution_adapter.py` / `local_execution_bootstrap.py`（共 121KB） | 无法判定"本地执行基座守卫"在 ADS Core 中应属 `Execution Substrate` 还是应整体降为 `Executor Binding` | ADS Core 是否包含执行基座守卫，还是只定义 contract |
| HY-UK-004 | `self_discovery_core.py`（105KB） | 无法判定"任务自发现"是 ADS Core 能力还是 Provider Runtime 能力 | 需在 Provider Semantic Contract 中先定义 `WorkQueue` 消费者的归属 |
| HY-UK-005 | `.agents/registry.json` 的 `instruction_scopes[]`（5 条，全部 `enforcement: shadow`） | shadow scope 不进入有效装配，其未来形态未定 | shadow scope 是否进入 ADS Core 装配模型 |
| HY-UK-006 | `native_v2_production_session.py`（39KB） | 未深入审计其职责边界 | 需 M1 前补充审计 |
| HY-UK-007 | `check_ai_token_budget.py` / `token_budget.example.json` / `model_pricing.example.json` | 无法判定 token 预算属 ADS Core（Context contract）还是 HyAgent（Model Gateway） | 属 ADS Context Contract 还是 HyAgent Backlog |
| HY-UK-008 | `.agents/memory/**` 整体 | memory 层已被自身声明为 navigation-only（`tooling-traps.md:37`） | 是否保留 memory 概念，或改为纯 Provenance 索引 |
| HY-UK-009 | ADR-HY-016 的 MCP tool contract 草案（`design-draft-v1`，`canonical:false`） | 属 Huayan 产品接口，但其中"独立契约版本轴/默认拒绝/有界查询"可能成为 ADS Provider Capability 先例 | 是否提升为 ADS 的 Provider Capability Contract 参考 |
| HY-UK-010 | `check_owner_delegation_gate.py` 的 `ODG0/101-106` gate 码 | "委托必要性门"是否属 ADS Core Authority 模型 | 需在 Authority Model 定型时裁决 |
| HY-UK-011 | `validation_tiers.py` 的 `full` tier 需 Owner 触发 | 无法判定 tier 语义属 Core 还是 Profile | — |
| HY-UK-012 | `ai-branch-lifecycle.yml` 的 legacy 分支前缀白名单（`:216-229`） | 与 registry 冻结 patterns（`check_git_delivery_boundaries.py:264-269`）**两套定义** | 需确认为何两套并存 |

---

## 15. 分类统计（Classification Counts）

统计口径：唯一条目 ID 共 **247** 条（`HY-LAY-001` … `HY-UK-012`）；混合条目按职责计入每一类，因此分类累加值为 **309**。
下列数字由 `migration/huayan-extraction-manifest.yaml` 机器重算得出（见该文件 `summary.classification_counts`）。

| classification | count |
|---|---|
| ADS_CORE | 82 |
| KNOWLEDGE | 67 |
| PROVIDER_BINDING | 25 |
| CONFORMANCE | 15 |
| PROJECT_PROFILE | 25 |
| HUAYAN_ONLY | 39 |
| LEGACY | 37 |
| DEPRECATED | 7 |
| UNKNOWN | 12 |
| **合计条目（唯一 ID）** | **247** |
| **分类累加（多类条目计入每一类）** | **309** |

按**源对象**统计（文件/目录级）：

| 统计口径 | 数量 |
|---|---|
| 审计覆盖的 **source object** | **185**（manifest `source_objects[]`，按 `source_path` 去重，含目录型对象） |
| 审计覆盖的 **migration unit** | **247**（manifest `migration_units[]`；每条单一 `primary_classification` / `primary_target_layer` / `migration_mode`） |
| 其中：同一 source object 对应的多 unit | **35** 个 source object 被拆出 2 个及以上 unit（`runtime_gate.py` 拆出 11 个，`work_control_v2.py` 拆出 8 个，`tools/ai-governance/tests/` 拆出 9 个） |
| 带 `facets` 的 unit（多语义 facet 记录） | **75** |
| `tools/ai-governance/**` 生产 Python 文件 | 18（包）+ 79（顶层，含 39 个 `check_*.py`）= 97 |
| `.agents/**` 知识资产文件 | 约 120（13 Rule + 35 Skill + 17 Template + 5 Command + 5 Memory + 10 Example + 3 Adapter + 2 External + registry/README + scripts） |
| `.github/**` ADS 相关文件 | 约 35（9 个 ADS 承载 workflow：6 个 `ai-*.yml` + `project-state-sync` / `owner-gate-wecom-notify` / `text-encoding-check`；+ 5 ai-governance + 11 Issue Template + PR template + CODEOWNERS + adr-registry + documentation-restructuring 14） |
| `scripts/ai/**` | 4 |
| 测试文件 | **58** 个 `test_*.py`（+ `__init__.py` 共 59 个 `.py`） |
| 仅作为"排除项"记录的非 ADS 对象 | 18 类目录（§2 表） |
| 判定为 LEGACY 的 dry-run skeleton | 7 |
| 判定为 DEPRECATED 的冲突对象 | 6 |
| UNKNOWN | 12 |

按 **migration unit** 统计（A4 重算，`primary_*` 单值口径）：

| primary_classification | count |
|---|---|
| ADS_CORE | 74 |
| KNOWLEDGE | 67 |
| LEGACY | 36 |
| HUAYAN_ONLY | 23 |
| PROVIDER_BINDING | 12 |
| CONFORMANCE | 12 |
| UNKNOWN | 12 |
| DEPRECATED | 6 |
| PROJECT_PROFILE | 5 |
| **合计** | **247** |

| primary_target_layer | count |
|---|---|
| ads-core | 79 |
| knowledge | 70 |
| excluded | 48 |
| project-profile | 22 |
| conformance | 16 |
| provider-binding | 12 |
| **合计** | **247** |

| status | count |
|---|---|
| ready（normalized） | 23 |
| ready-raw（仅原始留档） | 29 |
| blocked | 85 |
| deferred | 26 |
| profile-only | 21 |
| excluded | 47 |
| unknown | 16 |
| **合计** | **247** |

| wave | count |
|---|---|
| M1A | 52 |
| M1B | 80 |
| M1C | 31 |
| none | 84 |
| **合计** | **247** |

---

## 16. 隐式假设速查（Implicit Assumption Index）

| 隐式假设 | 承载位置 | 对应 Portability Audit 条目 |
|---|---|---|
| GitHub-only | `github_store.py` 全文、`runtime_gate.py:1008-1067` | PA-PV-001..008 |
| GitHub Issue = WorkItem | `work_control_v2.py:67` | PA-WS-001 |
| ProjectV2 = 准入事实源 | `ready_admission.py:59-82` | PA-PV-009..012 |
| 单仓库 | `repository_profile.py:29-33` | PA-TOP-001..003 |
| 单 remote `origin` / 单默认分支 `main` | 12+ 处硬编码 | PA-TOP-004..006 |
| `1 Task = 1 branch = 1 ChangeRequest` | `check_git_delivery_boundaries.py:282-283`、`owner_dispatcher_orchestrator.py:121-123` | PA-GL-001..003 |
| 单写者（single writer） | `github_store.py:69-71`、`workspace_entry.py:365-369` | PA-CL-001 |
| 本地执行 = Windows/PowerShell/Python/git/gh | `local_execution_adapter.py:181-193` | PA-EX-001..004 |
| 固定控制面 = `refs/remotes/origin/main` | `local_execution_adapter.py:166` | PA-EX-005 |
| Qt/C++/CMake 技术栈 | `check_core_skill_boundaries.py:1034-1095`、`check_qml_style_scatter.py` | PA-QT-001..004 |
| 私有仓库不查 CI | `AGENTS.md:72`、`test_private_repo_ci_status_policy.py` | PA-CI-001 |
| 中文为默认元数据语言 | `check_github_metadata_language.py` | PA-SEM-003 |
| 组织角色码（HR-01..06 / HR-DEV-01） | `native_v2_roles.py:42` | PA-SEM-001 |
| 通知渠道 = 企业微信 | `scripts/ai/notify_wecom_owner_gate.py` | PA-ORG-001 |
| `.agents/` 为知识资产根 | `registry.py:12` | PA-SEM-004 |
| Huayan 产品版本 = Issue 文本声明的版本（≠ CMake 版本） | `ready_admission.py:61,156` | PA-TS-001 |
| marker 命名空间 = 项目名（`huayan-*`） | `work_control_v2.py:22-23`、`check_claim_arbitration.py:386-387`、`acceptance_decision.py:22-23`、`workspace_entry.py:414-415` | PA-SEM-002（A4-R5：canonical 改为 `hyagent-*`） |
| "source object = migration unit" | 清单层条目粒度不统一 | PA-SEM-001（A4-R1：两层模型分离） |

---

## 17. 本清单不做的事（Scope Boundary）

- 不修改 Huayan 中任何 ADS Core、状态机、GitHub Project、Issue/PR 流程；
- 不把任何 Huayan 实现复制为 ADS Core Source of Truth；
- 不对审计中发现的缺陷顺手修复；
- 不实现 HyAgent；
- 不新增 LLM / Agent Runtime；
- 不改变 ADS V4.0 closure scope。

**Freeze 之后的最小 Exact Provenance Extraction 集（normalized）**见 `migration/huayan-extraction-manifest.yaml` 中 `status: ready` ∧ `provenance.confidence: exact` ∧ `normalization: normalized` 的条目（共 **23** 条）；另有 **69** 条 `raw_capture_ready: true` 的 unit 可立即**原始 provenance 留档**，但不得成为正式 Knowledge Object。两组定义与逐条列表见 `docs/migration/migration-blockers.md` §7。
