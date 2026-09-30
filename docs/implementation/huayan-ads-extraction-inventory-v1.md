# Huayan ADS extraction - migration inventory and classification (v1)

> 状态：CURRENT / ADS-STAGE MIGRATION INVENTORY（Issue #116 Phase 1）
> 目标仓库：`skawu/HyAgent` @ `docs/hyagent-architecture-design-v1`
> 来源仓库：`skawu/huayan`
> 上游：#116 `[ADS][MIGRATION][HUAYAN EXTRACTION]`；关联 `skawu/huayan#2960`

本文件是 Huayan ADS 抽取的权威清单：对 Huayan 当前 ADS 面逐文件/逐组分类，并记录依赖、调用者、
目标归属、删除安全性与所需验证。它不改变任何产品语义，也不授权产品运行时工作（#100/#93/#101 保持 HOLD）。

## 1. 来源基线与范围

```text
source repository : skawu/huayan
source branch     : main
source HEAD       : 2bc6f2dd242e21a9a051d5a62d14ae1f9d9af249 (== origin/main, fetched)
local clone state : fast-forwarded 83400279..2bc6f2dd before inventorying (worktree clean)
```

盘点范围（`AGENTS.md` + `.agents/**` + `tools/ai-governance/**`）：**280 个文件 / 3,634,154 字节**。

| 区域 | 文件数 | 字节 |
|---|---:|---:|
| `AGENTS.md` | 1 | 7,430 |
| `.agents` | 100 | 440,471 |
| `tools/ai-governance` | 179 | 3,186,253 |

## 2. 分类口径

| 分类 | 含义 |
|---|---|
| `MIGRATE_TO_HYAGENT_CORE` | 通用、多项目、确定性治理/控制能力，无 Huayan/Qt 产品假设 |
| `MIGRATE_AS_REFERENCE_CASE` | 有价值的 Huayan 实现/证据，可作为参考或评测用例，但不作为规范权威 |
| `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 可复用但属于宿主客户端/provider/executor 绑定层 |
| `HUAYAN_PROJECT_PROFILE` | Huayan 产品/构建/仓库/Qt/领域特定事实与约束，留在 Huayan |
| `HISTORICAL_PROVENANCE_ONLY` | 仅作历史来源保留，不在 HyAgent 激活 |
| `DROP_AFTER_EXTRACTION` | 重复/死代码/过渡机制，不应在任一侧继续存在 |
| `AUTHORITY_CONFLICT` | 两个已接受权威真正冲突，需要 Human 决策 |

核心不变量：`related to Huayan execution != belongs to Huayan`；`originated in Huayan != automatically belongs to HyAgent Core`。

## 3. 分组清单（含依赖 / 调用者 / 归属 / 删除安全性 / 验证）

| 组 | 组名 | 文件数 | 分类 | 为什么 | 直接依赖 | 调用者/引用 | 目标归属 | Huayan 删除安全 | 所需验证 |
|---|---|---:|---|---|---|---|---|---|---|
| G01 | Huayan root contract | 1 | `MIGRATE_TO_HYAGENT_CORE` | Root execution contract. Sections 1-3,6,7,9,11 carry generic ADS semantics (execution priority, startup protocol, role/authority pointer, Atomic Task Gate, Owner Gate, Work Closure, local-execution observability, maintained-tool-first, private-CI policy, ADS convergence invariants); the product identity paragraph and F28/Git-Flow/workspace-allow-set lines are Huayan-specific. | none (document); points at .agents/** and tools/ai-governance/** | read by every agent session, docs/README.md, README.md, .github templates | HyAgent: split into generic core contract (reuse AGENTS.md) + Huayan project entrypoint (Phase 4) | YES once the generic sections are owned by HyAgent and the project entrypoint exists | Phase 3 standalone bootstrap proof; Huayan link/consistency scan |
| G02 | .agents catalog | 2 | `MIGRATE_TO_HYAGENT_CORE` | Human index + machine catalog (schema_version, authority, status_values, phase_enum, rules[10], cross_cutting_rules[3], instruction_scopes[5], skills[35], memory_layers, validation_profiles[7], task_routes[8], adapters[6], external_assets[2], governance_policies[11], enforcement_coverage, native_v2[6]). Schema is generic; every entry points at a Huayan path. | paths of every governed asset | AGENTS.md startup protocol, check_agent_* checkers, tools/docs/inventory.py | HyAgent: generic schema + resolver; project entries stay in the Huayan profile | YES once the Huayan profile registers only its own assets | schema conformance + route resolution against the thin profile |
| G03 | .agents/rules (generic) | 13 | `MIGRATE_TO_HYAGENT_CORE` | Generic governance rules: ai-collaboration, autonomous-execution, documentation-governance, documentation-rules, evidence-format, git-review-rules, local-execution-hygiene, owner-execution-delegation, result-publication, wbs-governance, security-rules. No Huayan product assumptions beyond examples. | none | AGENTS.md pointers, registry rules[], instruction_scopes | HyAgent: docs/implementation governance rules (REUSE HyAgent AGENTS.md policy where equivalent) | YES after core migration + thin profile pointers | rule-reference scan; registry still resolves |
| G04 | .agents/rules (project) | 2 | `HUAYAN_PROJECT_PROFILE` | Huayan product/architecture constraints and Qt/CMake/QML engineering rules - project-owned facts, not generic ADS. | none | registry rules[] (huayan-project status=needs-review), skills qt-cmake-qml-debug | Huayan: keep under the project profile | N/A (retained) | profile completeness check |
| G05 | .agents/skills (generic, 30) | 36 | `MIGRATE_TO_HYAGENT_CORE` | Generic engineering governance skills (atomic-task-gate, owner-gate, validation, local-validation, code-review, pr, pr-review, git-commit, planning, branch-*, audit, context-pruning, issue-*, wbs-*, spec-aligner, docs-*, repo-cartographer, retrospective-bot, pr-narrator, ci-workflow-review, release-executor, security-buddy, coding, debug-radar). | none (markdown); some reference tools/ai-governance checkers | registry skills[], task_routes, host adapters | HyAgent: skill library owned by ADS core | YES after core migration | skill format/lifecycle conformance after migration |
| G06 | .agents/skills (project, 6) | 0 | `HUAYAN_PROJECT_PROFILE` | Huayan domain/UI/Qt skills that encode product-specific design-system and industry knowledge. | none | registry skills[], claude/opencode adapters | Huayan: keep under the project profile | N/A (retained) | profile completeness check |
| G07 | .agents/commands (5) | 5 | `MIGRATE_TO_HYAGENT_CORE` | Generic slash commands (debug, doc-review, mr-summary, review, test-plan) - multi-project. | none | host adapters | HyAgent: command library | YES after core migration | command freshness checker (check_agent_command_freshness) after migration |
| G08 | .agents/templates (15) | 15 | `MIGRATE_TO_HYAGENT_CORE` | Generic governance document templates (agent-result, agent-task-relay, atomic-task-plan, issue-intake, review-evidence, pr-writeback, WBS, retrospective, PR/ISSUE templates, AGENTS template, openspec-change). | none | rules and skills reference them | HyAgent: template library | YES after core migration | template reference scan |
| G09 | .agents/adapters (3) | 5 | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | Host-client / agent-provider adapter manifest and per-adapter agent templates (opencode, office-deliverable) - reusable but host-specific. | none | registry adapters[], render_agent_adapter.py | HyAgent: adapter/binding layer (not core) | YES after the binding layer exists | adapter render conformance |
| G10 | .agents/scripts (3) | 3 | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | Host/client asset sync scripts - bind the workspace to host clients. | filesystem + host client config | used by operators/adapters | HyAgent: binding layer | YES after binding layer exists | dry-run sync against a fixture tree |
| G11 | .agents/memory (8) | 8 | `HUAYAN_PROJECT_PROFILE` | Shared project memory content (architecture, env-build, known-defects, tooling-traps, user-preferences) - project facts; the layering pattern is generic but content is Huayan-owned. | none | AGENTS.md/registry memory_layers | Huayan: keep under the project profile | N/A (retained) | profile completeness check |
| G12 | .agents/examples (11) | 11 | `MIGRATE_AS_REFERENCE_CASE` | Worked examples and WBS antipattern/good-practice sets - evidence for evaluating generic behaviour, not normative authority. | none | skills/examples references | HyAgent: reference/eval corpus (non-normative) | YES after reference cases are archived | reference-case index entry |
| G13 | .agents/external (2) | 2 | `HISTORICAL_PROVENANCE_ONLY` | External skill/licence reference notes - provenance only. | none | none | HyAgent: provenance note (or drop) | YES | provenance record |
| G14 | ai-governance: agent-asset checkers | 16 | `MIGRATE_TO_HYAGENT_CORE` | Deterministic checkers over the governance asset surface (catalog/route/scope/skill/memory/projection integrity). Generic once the registry and paths are supplied by configuration. | stdlib + sibling modules | CI smoke, pre-commit style usage, tests/ | HyAgent: ADS core checkers | YES after migration + caller repair | run each checker against the HyAgent tree; conformance suite |
| G15 | ai-governance: gate/admission checkers | 10 | `MIGRATE_TO_HYAGENT_CORE` | Atomic Task Gate / Owner Gate / claim arbitration / admission / merge / runtime-action gates and delivery-boundary guards - the generic control-plane predicates. | stdlib + check_claim_arbitration/native_v2 siblings | .github workflows smoke, docs, tests/ | HyAgent: ADS core gates | YES after migration + caller repair | negative + positive conformance per gate (fail-closed) |
| G16 | ai-governance: execution + validation | 7 | `MIGRATE_TO_HYAGENT_CORE` | Local execution adapter/bootstrap, observable-execution guard, risk-proportional validation tiers. HyAgent already owns the execution-contract/result-evidence authority (#8) and validation-result truthfulness (#104/#105): REUSE that authority and migrate only the missing deterministic behaviour (tiers, observability guard, bootstrap). | stdlib + local_execution_adapter/check_execution_contract siblings | docs, CI smoke, native_v2 family | HyAgent: extend tools/execution (REUSE first) | YES after migration + caller repair | standalone execution of the reference loop |
| G17 | ai-governance: result/acceptance/disposition | 7 | `MIGRATE_TO_HYAGENT_CORE` | Result publication/discovery, acceptance decision, owner disposition and audit records - generic lifecycle bookkeeping; overlaps HyAgent Result/Evidence v1 (#8) which is authoritative. | stdlib + native_v2_roles/acceptance_decision siblings | owner flows, docs | HyAgent: REUSE #8 contracts, EXTEND missing pieces | YES after migration + caller repair | conformance against #8 schema |
| G18 | ai-governance: action plan + sync + repo checks | 6 | `MIGRATE_TO_HYAGENT_CORE` | Dry-run-first GitHub/Project action planning and sync helpers plus PR/Issue classification - generic, but `sync_project_options.py` targets a Huayan ProjectV2 field set. | stdlib + repo config | owner flows, CI | HyAgent: core (project-specific field sets move to the profile) | YES after migration + caller repair | dry-run conformance |
| G19 | ai-governance: owner/executor runtime family | 16 | `MIGRATE_AS_REFERENCE_CASE` | Owner/executor session, role, workspace, discovery and dispatch machinery - the largest module cluster. This is candidate future HyAgent product runtime, not deterministic ADS control tooling: preserve as reference/candidate and DO NOT activate (packet: do not start #100/#93/#101). | dense internal graph (native_v2_*, self_discovery_core, check_claim_arbitration, bootstrap_remote_main) | CLI entry points, publisher scripts, tests | HyAgent: reference corpus marked non-normative/candidate | YES for deletion IF the control-plane behaviour they provided is superseded by HyAgent ADS-stage tooling; otherwise retain until migrated | reference index; behaviour captured as cases, not activated |
| G20 | ai-governance: shared library + bindings | 23 | `MIGRATE_TO_HYAGENT_CORE` | Shared governance library package and the cross-version local-execution adapter/bootstrap facades. | stdlib + agent_governance | imported by ~104 modules and tests | HyAgent: core library | YES after migration of importers | import + unit conformance after migration |
| G21 | ai-governance: project doc/Qt/encoding gates | 12 | `HUAYAN_PROJECT_PROFILE` | Checks that encode Huayan repository/document/language/Qt conventions plus the config data they read. check_qml_style_scatter.py + qml_style_scatter_baseline.json are executed by CTest, check_doc_links.py is executed by CTest, root-directory-manifest.json is read by CTest: they must stay for the build graph to keep working. | repo config data | cmake/scripts/*.cmake (real COMMAND/file(READ) dependencies), tools/ci, tools/docs | Huayan: keep (re-owned as project tooling) | N/A (retained) | CTest entrypoints still resolve; project gate behaviour unchanged |
| G22 | ai-governance: conformance tests | 71 | `MIGRATE_AS_REFERENCE_CASE` | The extracted tooling's own test suite - the primary conformance evidence for the generic behaviour; non-normative for HyAgent but required input when migrating any module. | pytest + the modules under test | development and conformance runs | HyAgent: reference/conformance corpus per migrated module | YES after reference archival | case-level traceability to migrated modules |
| G23 | ai-governance: adapter rendering + context views | 8 | `MIGRATE_TO_HYAGENT_CORE` | Adapter rendering, context/projection views and the remaining generic readiness/writeback checkers plus the directory README. | stdlib + .agents assets | adapters, docs, operator usage | HyAgent: ADS core | YES after migration | render/scan against a fixture tree |
| G25 | ai-governance: executor host broker/launcher family | 4 | `MIGRATE_AS_REFERENCE_CASE` | Executor host broker/launcher plus the local-execution bootstrap implementation introduced at the current main baseline (~4,900 lines). This is host/session execution infrastructure - candidate future runtime material, preserved as reference and NOT activated in HyAgent (packet: migrated executor/bootstrap code is not authorization to start product runtime). | agent_governance (github_store, workspace_ownership), binder/terminal/process APIs | CLI entry points, tests/test_executor_host_*.py (9 files) | HyAgent: reference corpus (non-normative) | YES for deletion only after the project-side binding decision is explicit; retained with the reference corpus | reference index; behaviour captured as cases, not activated |
| G24 | ai-governance: native_v2 cutover checker | 1 | `MIGRATE_AS_REFERENCE_CASE` | Cutover checker for the owner/executor runtime family (G19); reference material for that candidate runtime, not deterministic ADS-stage control tooling. | native_v2 siblings | native_v2 flows | HyAgent: reference corpus | YES once G19 is resolved | reference index only |

### 3.1 分类合计

| 分类 | 文件数 |
|---|---:|
| `MIGRATE_TO_HYAGENT_CORE` | 138 |
| `MIGRATE_AS_REFERENCE_CASE` | 105 |
| `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 8 |
| `HUAYAN_PROJECT_PROFILE` | 27 |
| `HISTORICAL_PROVENANCE_ONLY` | 2 |
| `DROP_AFTER_EXTRACTION` | 0 |
| `AUTHORITY_CONFLICT` | 0 |
| **合计** | **280** |

## 附录 A. 逐文件分类（全部 261 个文件）

| # | 源路径 | 分类 | 字节 | 用途（首行/标题） |
|---:|---|---|---:|---|
| 1 | `.agents/README.md` | `MIGRATE_TO_HYAGENT_CORE` | 22,228 | Huayan AI Agent 资产索引 |
| 2 | `.agents/adapters/manifest.json` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 1,706 | keys: schema_version,canonical,adapters,projection_adapters |
| 3 | `.agents/adapters/opencode/agents/huayan-executor.md` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 2,338 | Huayan Executor（OpenCode 适配层，非事实源） |
| 4 | `.agents/adapters/opencode/agents/huayan-projection.md.tmpl` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 900 |  |
| 5 | `.agents/adapters/opencode/agents/office-deliverable.md` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 1,509 | OpenCode Office Deliverable Adapter |
| 6 | `.agents/adapters/opencode/tools/ads.ts` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 3,492 |  |
| 7 | `.agents/commands/debug.md` | `MIGRATE_TO_HYAGENT_CORE` | 672 | debug（调试命令） |
| 8 | `.agents/commands/doc-review.md` | `MIGRATE_TO_HYAGENT_CORE` | 671 | doc-review（文档审查命令） |
| 9 | `.agents/commands/mr-summary.md` | `MIGRATE_TO_HYAGENT_CORE` | 606 | mr-summary（PR 摘要命令） |
| 10 | `.agents/commands/review.md` | `MIGRATE_TO_HYAGENT_CORE` | 1,314 | review（当前 PR 审查命令） |
| 11 | `.agents/commands/test-plan.md` | `MIGRATE_TO_HYAGENT_CORE` | 822 | test-plan（测试计划命令） |
| 12 | `.agents/examples/pr-narrator-example.md` | `MIGRATE_AS_REFERENCE_CASE` | 522 | 示例：PR 描述生成 |
| 13 | `.agents/examples/qml-resource-check-example.md` | `MIGRATE_AS_REFERENCE_CASE` | 853 | 示例：新 QML 组件未在 resources.qrc 中注册 |
| 14 | `.agents/examples/qt-runtime-debug-example.md` | `MIGRATE_AS_REFERENCE_CASE` | 1,015 | 示例：Runtime 启动失败（rootObjects() 返回空） |
| 15 | `.agents/examples/retrospective-example.md` | `MIGRATE_AS_REFERENCE_CASE` | 859 | 示例：QML 加载 Bug 复盘 |
| 16 | `.agents/examples/security-review-example.md` | `MIGRATE_AS_REFERENCE_CASE` | 937 | 示例：PR 安全审查 |
| 17 | `.agents/examples/wbs/bad-wbs-antipatterns.md` | `MIGRATE_AS_REFERENCE_CASE` | 3,422 | 反例库：WBS 反模式 |
| 18 | `.agents/examples/wbs/boundary-same-topic-different-responsibility.md` | `MIGRATE_AS_REFERENCE_CASE` | 2,924 | 边界例：同主题不同责任 |
| 19 | `.agents/examples/wbs/good-adr-wbs.md` | `MIGRATE_AS_REFERENCE_CASE` | 1,753 | 正例：ADR WBS |
| 20 | `.agents/examples/wbs/good-gate-work-item.md` | `MIGRATE_AS_REFERENCE_CASE` | 1,604 | 正例：Gate Work Item |
| 21 | `.agents/examples/wbs/good-poc-wbs.md` | `MIGRATE_AS_REFERENCE_CASE` | 1,863 | 正例：PoC WBS |
| 22 | `.agents/examples/wbs/good-technical-design-wbs.md` | `MIGRATE_AS_REFERENCE_CASE` | 2,259 | 正例：Technical Design WBS |
| 23 | `.agents/external/external-skill-references.md` | `HISTORICAL_PROVENANCE_ONLY` | 5,978 | 外部 Skill / Plugin 评估快照 |
| 24 | `.agents/external/license-review.md` | `HISTORICAL_PROVENANCE_ONLY` | 3,740 | 外部资产许可证证据方法 |
| 25 | `.agents/memory/MEMORY.md` | `HUAYAN_PROJECT_PROFILE` | 2,306 | Huayan 跨 Agent 共享摘要 |
| 26 | `.agents/memory/README.md` | `HUAYAN_PROJECT_PROFILE` | 5,567 | Huayan 跨 Agent 共享记忆 |
| 27 | `.agents/memory/index.md` | `HUAYAN_PROJECT_PROFILE` | 2,827 | memory 内部归属索引 |
| 28 | `.agents/memory/topics/architecture.md` | `HUAYAN_PROJECT_PROFILE` | 2,025 | 架构与实现事实导航 |
| 29 | `.agents/memory/topics/env-build.md` | `HUAYAN_PROJECT_PROFILE` | 2,127 | 环境与构建入口导航 |
| 30 | `.agents/memory/topics/known-defects.md` | `HUAYAN_PROJECT_PROFILE` | 1,681 | 已知缺陷登记入口 |
| 31 | `.agents/memory/topics/tooling-traps.md` | `HUAYAN_PROJECT_PROFILE` | 2,100 | 工具适配与诊断入口 |
| 32 | `.agents/memory/topics/user-preferences.md` | `HUAYAN_PROJECT_PROFILE` | 3,566 | 用户协作偏好与制度入口 |
| 33 | `.agents/registry.json` | `MIGRATE_TO_HYAGENT_CORE` | 39,366 | keys: schema_version,name,authority,status_values,phase_enum,rules,cross_cutting_rules,instruction_scopes |
| 34 | `.agents/rules/ai-collaboration.md` | `MIGRATE_TO_HYAGENT_CORE` | 4,731 | 跨 AI 协作红线 |
| 35 | `.agents/rules/autonomous-execution.md` | `MIGRATE_TO_HYAGENT_CORE` | 6,616 | Local Execution Continuity — 兼容重定向 |
| 36 | `.agents/rules/documentation-governance.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,285 | 文档治理执行规则 |
| 37 | `.agents/rules/documentation-rules.md` | `MIGRATE_TO_HYAGENT_CORE` | 620 | 文档规则 |
| 38 | `.agents/rules/evidence-format.md` | `MIGRATE_TO_HYAGENT_CORE` | 10,673 | 验证证据记录规则 |
| 39 | `.agents/rules/git-review-rules.md` | `MIGRATE_TO_HYAGENT_CORE` | 9,984 | Git 与 Pull Request 治理规则 |
| 40 | `.agents/rules/huayan-project-rules.md` | `HUAYAN_PROJECT_PROFILE` | 2,053 | Huayan 项目规则 |
| 41 | `.agents/rules/local-execution-hygiene.md` | `MIGRATE_TO_HYAGENT_CORE` | 5,543 | Local Execution Hygiene — 临时 Helper / Script 零默认预算 |
| 42 | `.agents/rules/owner-execution-delegation.md` | `MIGRATE_TO_HYAGENT_CORE` | 28,810 | Owner Direct Execution First / Delegation Necessity |
| 43 | `.agents/rules/qt-cmake-qml-rules.md` | `HUAYAN_PROJECT_PROFILE` | 4,161 | Qt / QML / CMake 规则 |
| 44 | `.agents/rules/result-publication.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,322 | Canonical Result Publication / Owner Discovery Gate |
| 45 | `.agents/rules/security-rules.md` | `MIGRATE_TO_HYAGENT_CORE` | 6,216 | 安全、Git、测试与依赖规则 |
| 46 | `.agents/rules/wbs-governance.md` | `MIGRATE_TO_HYAGENT_CORE` | 9,468 | WBS 治理执行规则 |
| 47 | `.agents/scripts/sync-agent-assets.ps1` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 434 |  |
| 48 | `.agents/scripts/sync-agent-assets.sh` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 324 |  |
| 49 | `.agents/scripts/sync_agent_assets.py` | `HYAGENT_PROVIDER_OR_EXECUTOR_BINDING` | 14,068 | Synchronize explicitly registered Huayan tool-adapter assets. |
| 50 | `.agents/skills/TEMPLATE.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,912 | Huayan Skill 模板 |
| 51 | `.agents/skills/atomic-task-gate/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 5,666 | atomic-task-gate |
| 52 | `.agents/skills/audit/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 6,129 | audit |
| 53 | `.agents/skills/branch-cleanup/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 5,485 | Purpose |
| 54 | `.agents/skills/branch-lifecycle/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 11,778 | branch-lifecycle |
| 55 | `.agents/skills/ci-workflow-review/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 809 | ci-workflow-review |
| 56 | `.agents/skills/code-review/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 13,404 | code-review |
| 57 | `.agents/skills/coding/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 7,343 | coding |
| 58 | `.agents/skills/context-pruning/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 7,240 | Purpose |
| 59 | `.agents/skills/debug-radar/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,530 | Purpose |
| 60 | `.agents/skills/docs-migration/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,152 | Purpose |
| 61 | `.agents/skills/docs-whisperer/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 5,098 | Purpose |
| 62 | `.agents/skills/git-commit/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 5,623 | git-commit |
| 63 | `.agents/skills/huayan-ui-ux/SKILL.md` | `HUAYAN_PROJECT_PROFILE` | 6,635 | huayan-ui-ux |
| 64 | `.agents/skills/industry-suite/SKILL.md` | `HUAYAN_PROJECT_PROFILE` | 3,769 | Industry Suite Skill |
| 65 | `.agents/skills/issue-gardener/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 5,509 | issue-gardener |
| 66 | `.agents/skills/issue-splitter/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 759 | issue-splitter |
| 67 | `.agents/skills/issue-triage/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 753 | issue-triage |
| 68 | `.agents/skills/local-validation/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 485 | Redirected |
| 69 | `.agents/skills/owner-gate/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 4,478 | owner-gate |
| 70 | `.agents/skills/planning/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 5,736 | planning |
| 71 | `.agents/skills/pr-narrator/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 4,080 | Purpose |
| 72 | `.agents/skills/pr-review/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 619 | pr-review |
| 73 | `.agents/skills/pr/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 6,215 | pr |
| 74 | `.agents/skills/qt-cmake-qml-debug/SKILL.md` | `HUAYAN_PROJECT_PROFILE` | 6,528 | qt-cmake-qml-debug |
| 75 | `.agents/skills/release-executor/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 8,034 | release-executor |
| 76 | `.agents/skills/repo-cartographer/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,541 | Purpose |
| 77 | `.agents/skills/retrospective-bot/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,074 | Purpose |
| 78 | `.agents/skills/screen-recording/SKILL.md` | `HUAYAN_PROJECT_PROFILE` | 3,029 | Purpose |
| 79 | `.agents/skills/screenshot-capture/SKILL.md` | `HUAYAN_PROJECT_PROFILE` | 3,113 | Purpose |
| 80 | `.agents/skills/security-buddy/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 791 | security-buddy |
| 81 | `.agents/skills/spec-aligner/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 7,938 | Purpose |
| 82 | `.agents/skills/ui-ux-pro-max/SKILL.md` | `HUAYAN_PROJECT_PROFILE` | 889 | ui-ux-pro-max |
| 83 | `.agents/skills/validation/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 7,236 | validation |
| 84 | `.agents/skills/wbs-planner/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 7,784 | wbs-planner |
| 85 | `.agents/skills/wbs-reviewer/SKILL.md` | `MIGRATE_TO_HYAGENT_CORE` | 9,449 | wbs-reviewer |
| 86 | `.agents/templates/AGENTS.template.md` | `MIGRATE_TO_HYAGENT_CORE` | 382 | Huayan Agent 入口模板 |
| 87 | `.agents/templates/ISSUE_TEMPLATE.md` | `MIGRATE_TO_HYAGENT_CORE` | 66 | 背景 |
| 88 | `.agents/templates/PR_TEMPLATE.md` | `MIGRATE_TO_HYAGENT_CORE` | 950 | 范围 |
| 89 | `.agents/templates/RETROSPECTIVE_TEMPLATE.md` | `MIGRATE_TO_HYAGENT_CORE` | 187 | 复盘 |
| 90 | `.agents/templates/REVIEW_CHECKLIST.md` | `MIGRATE_TO_HYAGENT_CORE` | 2,278 | 当前 Pull Request 审查清单 |
| 91 | `.agents/templates/TECHNICAL_PROPOSAL_TEMPLATE.md` | `MIGRATE_TO_HYAGENT_CORE` | 94 | 技术方案 |
| 92 | `.agents/templates/WBS_ISSUE_TEMPLATE.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,149 | [WBS] <TD/Parent> WBS-<NN> <名称> |
| 93 | `.agents/templates/WBS_REVIEW_TEMPLATE.md` | `MIGRATE_TO_HYAGENT_CORE` | 2,546 | WBS Review Template |
| 94 | `.agents/templates/agent-result.md` | `MIGRATE_TO_HYAGENT_CORE` | 1,297 | Agent 结果回执信封 |
| 95 | `.agents/templates/agent-task-relay.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,077 | Agent 任务转发信封 |
| 96 | `.agents/templates/atomic-task-plan.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,483 | Atomic Task Plan 回写模板 |
| 97 | `.agents/templates/issue-intake.md` | `MIGRATE_TO_HYAGENT_CORE` | 3,520 | Issue Intake / Preflight 回写模板 |
| 98 | `.agents/templates/openspec-change.md` | `MIGRATE_TO_HYAGENT_CORE` | 1,087 | OpenSpec / Markdown Spec 判定模板 |
| 99 | `.agents/templates/pr-writeback.md` | `MIGRATE_TO_HYAGENT_CORE` | 975 | PR Write-back 回写模板 |
| 100 | `.agents/templates/review-evidence.md` | `MIGRATE_TO_HYAGENT_CORE` | 1,907 | Code Review Evidence 回写模板 |
| 101 | `AGENTS.md` | `MIGRATE_TO_HYAGENT_CORE` | 7,430 | Huayan AI Agent 根契约 |
| 102 | `tools/ai-governance/README.md` | `MIGRATE_TO_HYAGENT_CORE` | 587 | AI Governance Tools |
| 103 | `tools/ai-governance/_bootstrap_remote_main_impl.py` | `MIGRATE_AS_REFERENCE_CASE` | 25,259 | Remote-main bootstrap for Huayan Developer Self-discovery. |
| 104 | `tools/ai-governance/_executor_host_broker_core.py` | `MIGRATE_AS_REFERENCE_CASE` | 32,554 | Canonical ADS Executor Host Action Broker (#2776 Availability A0-A3). |
| 105 | `tools/ai-governance/_local_execution_bootstrap_impl.py` | `MIGRATE_AS_REFERENCE_CASE` | 47,615 | Stable cross-version entry into the accepted Local Execution Adapter. |
| 106 | `tools/ai-governance/acceptance_decision.py` | `MIGRATE_TO_HYAGENT_CORE` | 9,503 | Acceptance Decision — append-only PASS/FAIL evidence (RB-04, #2577). |
| 107 | `tools/ai-governance/agent_governance/__init__.py` | `MIGRATE_TO_HYAGENT_CORE` | 217 | Shared Huayan AI-governance validation primitives.""" |
| 108 | `tools/ai-governance/agent_governance/_github_store_core.py` | `MIGRATE_TO_HYAGENT_CORE` | 45,290 | The ONE GitHub canonical-facts Store boundary (#2687 R2). |
| 109 | `tools/ai-governance/agent_governance/adapter_render.py` | `MIGRATE_TO_HYAGENT_CORE` | 38,510 | Tool-neutral, read-only, deterministic Projection -> Adapter renderer (AT-04B2). |
| 110 | `tools/ai-governance/agent_governance/agent_result.py` | `MIGRATE_TO_HYAGENT_CORE` | 7,144 | Canonical Agent result contract for AI Development System V3 (#2377). |
| 111 | `tools/ai-governance/agent_governance/context.py` | `MIGRATE_TO_HYAGENT_CORE` | 28,591 | Tool-neutral, read-only, deterministic Agent Context resolution. |
| 112 | `tools/ai-governance/agent_governance/diagnostics.py` | `MIGRATE_TO_HYAGENT_CORE` | 3,136 |  |
| 113 | `tools/ai-governance/agent_governance/github_store.py` | `MIGRATE_TO_HYAGENT_CORE` | 7,271 | Root-bound public façade for the ONE GitHub canonical-facts Store. |
| 114 | `tools/ai-governance/agent_governance/markdown.py` | `MIGRATE_TO_HYAGENT_CORE` | 4,974 | The ONE reader for canonical ``<marker> + ```json + payload_key`` records. |
| 115 | `tools/ai-governance/agent_governance/observable_process.py` | `MIGRATE_TO_HYAGENT_CORE` | 16,305 | ONE observable long-running subprocess primitive (V3-RUNTIME #2692). |
| 116 | `tools/ai-governance/agent_governance/packet_precheck.py` | `MIGRATE_TO_HYAGENT_CORE` | 6,893 | #2673 R1/R3/R4: PACKET_EXECUTABLE_PRECHECK (machine-decidable, fail-closed). |
| 117 | `tools/ai-governance/agent_governance/projection.py` | `MIGRATE_TO_HYAGENT_CORE` | 31,520 | Tool-neutral, read-only, deterministic Context -> Adapter Projection (AT-04B1). |
| 118 | `tools/ai-governance/agent_governance/ready_admission.py` | `MIGRATE_TO_HYAGENT_CORE` | 17,625 | Ready Admission Gate (TD19-WBS08-01, Issue #2338). |
| 119 | `tools/ai-governance/agent_governance/registry.py` | `MIGRATE_TO_HYAGENT_CORE` | 60,398 | Return symmetric rule conflict adjacency derived from rules' conflicts_with.""" |
| 120 | `tools/ai-governance/agent_governance/repository.py` | `MIGRATE_TO_HYAGENT_CORE` | 2,192 |  |
| 121 | `tools/ai-governance/agent_governance/repository_profile.py` | `MIGRATE_TO_HYAGENT_CORE` | 3,364 | Repository/project identity profile (V3-REF R2 / #2687). |
| 122 | `tools/ai-governance/agent_governance/runtime_gate.py` | `MIGRATE_TO_HYAGENT_CORE` | 118,321 | Canonical Work State + Runtime Action Gate (fail-closed, machine-decidable). |
| 123 | `tools/ai-governance/agent_governance/work_control_v2.py` | `MIGRATE_TO_HYAGENT_CORE` | 32,363 | Work Control v2 — the ONE mutable execution Authority (Native-v2). |
| 124 | `tools/ai-governance/agent_governance/work_control_v2_owner.py` | `MIGRATE_TO_HYAGENT_CORE` | 29,656 | Owner-side Work Control v2 transitions (RB-01 frozen surface). |
| 125 | `tools/ai-governance/agent_governance/workspace_entry.py` | `MIGRATE_TO_HYAGENT_CORE` | 25,576 | Unified Workspace / Branch Entry Gate (TD14-WBS07-01, Issue #2333). |
| 126 | `tools/ai-governance/agent_governance/workspace_ownership.py` | `MIGRATE_TO_HYAGENT_CORE` | 13,183 | Session-wide atomic ownership for one mutable Huayan workspace. |
| 127 | `tools/ai-governance/apply_action_plan.py` | `MIGRATE_TO_HYAGENT_CORE` | 966 | Apply an AI governance action plan. Defaults to dry-run and requires --execute for real writes.""" |
| 128 | `tools/ai-governance/bootstrap_remote_main.py` | `MIGRATE_AS_REFERENCE_CASE` | 2,518 | Stable bootstrap facade for the Owner-centric ADS local execution plane. |
| 129 | `tools/ai-governance/check_agent_adapter_render.py` | `MIGRATE_TO_HYAGENT_CORE` | 26,074 | Fail-closed checker for the AT-04B2 Projection -> Adapter render layer. |
| 130 | `tools/ai-governance/check_agent_assets.py` | `MIGRATE_TO_HYAGENT_CORE` | 3,164 |  |
| 131 | `tools/ai-governance/check_agent_collaboration.py` | `MIGRATE_TO_HYAGENT_CORE` | 15,093 | Check the Agent collaboration relay/result contract (Issue #1497). |
| 132 | `tools/ai-governance/check_agent_command_freshness.py` | `MIGRATE_TO_HYAGENT_CORE` | 3,342 |  |
| 133 | `tools/ai-governance/check_agent_context.py` | `MIGRATE_TO_HYAGENT_CORE` | 12,979 | Fail-closed checker for the AT-04A Agent Context observability layer. |
| 134 | `tools/ai-governance/check_agent_instruction_scopes.py` | `MIGRATE_TO_HYAGENT_CORE` | 6,243 | Fail-closed validator for V2.1 Registry-driven Scoped Instruction assembly. |
| 135 | `tools/ai-governance/check_agent_memory.py` | `MIGRATE_TO_HYAGENT_CORE` | 7,184 |  |
| 136 | `tools/ai-governance/check_agent_phase_loading.py` | `MIGRATE_TO_HYAGENT_CORE` | 28,668 | AT-06 phase-aware Skill loading checker (Issue #1298). |
| 137 | `tools/ai-governance/check_agent_projection.py` | `MIGRATE_TO_HYAGENT_CORE` | 21,321 | Fail-closed checker for the AT-04B1 Agent Projection layer. |
| 138 | `tools/ai-governance/check_agent_references.py` | `MIGRATE_TO_HYAGENT_CORE` | 6,268 |  |
| 139 | `tools/ai-governance/check_agent_root_contract.py` | `MIGRATE_TO_HYAGENT_CORE` | 55,014 | Fail-closed checker for the AT-05 thinned root contract (Issue #1296). |
| 140 | `tools/ai-governance/check_agent_routes.py` | `MIGRATE_TO_HYAGENT_CORE` | 7,111 |  |
| 141 | `tools/ai-governance/check_agent_skill_format.py` | `MIGRATE_TO_HYAGENT_CORE` | 4,049 |  |
| 142 | `tools/ai-governance/check_agent_skill_lifecycle.py` | `MIGRATE_TO_HYAGENT_CORE` | 26,268 | AT-08 Skill lifecycle convergence checker (Issue #1309). |
| 143 | `tools/ai-governance/check_agent_tool_neutrality.py` | `MIGRATE_TO_HYAGENT_CORE` | 5,955 |  |
| 144 | `tools/ai-governance/check_ai_token_budget.py` | `HUAYAN_PROJECT_PROFILE` | 5,179 | DeepSeek TUI Token 预算闸门检查脚本 |
| 145 | `tools/ai-governance/check_archive_references.py` | `HUAYAN_PROJECT_PROFILE` | 2,403 | Check active docs for archive references without traceability context.""" |
| 146 | `tools/ai-governance/check_atomic_issue.py` | `MIGRATE_TO_HYAGENT_CORE` | 13,699 | Validate the auditable evidence fields copied from the real semantic precheck run.""" |
| 147 | `tools/ai-governance/check_claim_arbitration.py` | `MIGRATE_TO_HYAGENT_CORE` | 20,788 | Claim/Lease arbitration core for the huayan_claim v1 machine comment. |
| 148 | `tools/ai-governance/check_core_skill_boundaries.py` | `MIGRATE_TO_HYAGENT_CORE` | 59,036 | AT-07A core Core Skill boundaries checker (Issue #1303, R1..R6). |
| 149 | `tools/ai-governance/check_doc_links.py` | `HUAYAN_PROJECT_PROFILE` | 2,820 | Check local Markdown links in Huayan docs. |
| 150 | `tools/ai-governance/check_doc_metadata.py` | `HUAYAN_PROJECT_PROFILE` | 3,289 | Check Huayan markdown document metadata headers. |
| 151 | `tools/ai-governance/check_doc_status.py` | `HUAYAN_PROJECT_PROFILE` | 2,290 | Check Huayan markdown document Status values.""" |
| 152 | `tools/ai-governance/check_execution_contract.py` | `MIGRATE_TO_HYAGENT_CORE` | 16,216 | Ready Queue resolver for the huayan_execution v1 machine contract (read-only). |
| 153 | `tools/ai-governance/check_git_delivery_boundaries.py` | `MIGRATE_TO_HYAGENT_CORE` | 73,481 | AT-07B Git delivery boundaries checker (Issue #1307). |
| 154 | `tools/ai-governance/check_github_metadata_language.py` | `HUAYAN_PROJECT_PROFILE` | 1,915 | Check that GitHub metadata uses Chinese as the main language.""" |
| 155 | `tools/ai-governance/check_local_ai_tooling.py` | `MIGRATE_TO_HYAGENT_CORE` | 7,471 | Read-only readiness check for Huayan local Coding Agent work. |
| 156 | `tools/ai-governance/check_local_execution_bootstrap.py` | `MIGRATE_TO_HYAGENT_CORE` | 8,734 | Owner-side pre-publication check for Local Execution bootstrap compatibility. |
| 157 | `tools/ai-governance/check_local_workspace_authority.py` | `MIGRATE_TO_HYAGENT_CORE` | 8,991 | ADS V4.0 F25/F27 — role-neutral, path-private Local workspace authority. |
| 158 | `tools/ai-governance/check_merge_gate.py` | `MIGRATE_TO_HYAGENT_CORE` | 1,054 | Produce a merge gate skeleton report.""" |
| 159 | `tools/ai-governance/check_native_v2_cutover.py` | `MIGRATE_TO_HYAGENT_CORE` | 12,876 | Native-v2 production hard-cutover checker (RB-06, static / call-path). |
| 160 | `tools/ai-governance/check_owner_delegation_gate.py` | `MIGRATE_TO_HYAGENT_CORE` | 5,414 | Owner Direct Execution First / Delegation Necessity Gate (#2568). |
| 161 | `tools/ai-governance/check_packet_executable.py` | `MIGRATE_TO_HYAGENT_CORE` | 6,506 | #2673: read-only PACKET_EXECUTABLE_PRECHECK for one Issue. |
| 162 | `tools/ai-governance/check_policy_enforcement_coverage.py` | `MIGRATE_TO_HYAGENT_CORE` | 19,015 | Validate V2.1 hard-policy source -> fail-closed executor coverage (Issue #1498).""" |
| 163 | `tools/ai-governance/check_pr_writeback.py` | `MIGRATE_TO_HYAGENT_CORE` | 6,944 |  |
| 164 | `tools/ai-governance/check_qml_style_scatter.py` | `HUAYAN_PROJECT_PROFILE` | 5,709 | 无样式散值门禁（HR-06 `设计系统.md:98` 的实现；裁定 D105-b=A，2026-09-19）。 |
| 165 | `tools/ai-governance/check_ready_admission.py` | `MIGRATE_TO_HYAGENT_CORE` | 4,991 | Ready Admission Gate CLI (TD19-WBS08-01, Issue #2338). |
| 166 | `tools/ai-governance/check_runtime_action_gate.py` | `MIGRATE_TO_HYAGENT_CORE` | 12,036 | Unified Runtime Action Gate CLI (AI-HARDEN-WORKSTATE-GATE-01, #2294 / #2297). |
| 167 | `tools/ai-governance/check_text_encoding.py` | `MIGRATE_TO_HYAGENT_CORE` | 3,784 |  |
| 168 | `tools/ai-governance/classify_pr.py` | `MIGRATE_TO_HYAGENT_CORE` | 861 | Classify PR risk and changed path type.""" |
| 169 | `tools/ai-governance/collect_baseline.py` | `MIGRATE_TO_HYAGENT_CORE` | 879 | Collect a dry-run AI governance baseline.""" |
| 170 | `tools/ai-governance/control_plane_guard.py` | `MIGRATE_TO_HYAGENT_CORE` | 5,330 |  |
| 171 | `tools/ai-governance/discover_agent_results.py` | `MIGRATE_TO_HYAGENT_CORE` | 4,185 | Discover canonical ``agent-result/v1`` records without chat relay. |
| 172 | `tools/ai-governance/executor_host_broker.py` | `MIGRATE_AS_REFERENCE_CASE` | 18,491 | Canonical ADS Executor Host Action Broker (#2776 Availability A0-A3). |
| 173 | `tools/ai-governance/executor_host_launcher.py` | `MIGRATE_AS_REFERENCE_CASE` | 49,348 | Generic governed Executor Host launcher (#2776 Availability A0-A3). |
| 174 | `tools/ai-governance/generate_action_plan.py` | `MIGRATE_TO_HYAGENT_CORE` | 923 | Generate a dry-run action plan.""" |
| 175 | `tools/ai-governance/local_execution_adapter.py` | `MIGRATE_AS_REFERENCE_CASE` | 70,593 | Canonical Local Execution Adapter for the Owner-centric ADS (#2688 R3). |
| 176 | `tools/ai-governance/local_execution_bootstrap.py` | `MIGRATE_TO_HYAGENT_CORE` | 7,692 | Stable accepted ADS bootstrap facade with zero-pointer Executor Host entry. |
| 177 | `tools/ai-governance/model_pricing.example.json` | `HUAYAN_PROJECT_PROFILE` | 683 | keys: // 注意,model_pricing,// 汇率说明,usd_cny_rate |
| 178 | `tools/ai-governance/native_v2.py` | `MIGRATE_AS_REFERENCE_CASE` | 18,253 | Native-v2 live-fact adapters + pre/post-Claim resolver entry (RB-02).""" |
| 179 | `tools/ai-governance/native_v2_continuation.py` | `MIGRATE_AS_REFERENCE_CASE` | 12,894 | Developer execution context + fresh continuation + same-session loop (RB-03). |
| 180 | `tools/ai-governance/native_v2_execute.py` | `MIGRATE_AS_REFERENCE_CASE` | 10,493 | Mechanical closure engine after implementation (RB-03). |
| 181 | `tools/ai-governance/native_v2_migrate.py` | `MIGRATE_AS_REFERENCE_CASE` | 4,415 | Owner-side one-way v1 -> Native-v2 migration input (RB-06). |
| 182 | `tools/ai-governance/native_v2_owner.py` | `MIGRATE_AS_REFERENCE_CASE` | 68,756 | Native-v2 Owner adapter — authenticated mechanical WC mutations. |
| 183 | `tools/ai-governance/native_v2_production_session.py` | `MIGRATE_AS_REFERENCE_CASE` | 38,078 | Ordinary Native-v2 Developer session orchestration. |
| 184 | `tools/ai-governance/native_v2_result.py` | `MIGRATE_AS_REFERENCE_CASE` | 22,640 | Result v2 — immutable canonical Developer outcome records (RB-03). |
| 185 | `tools/ai-governance/native_v2_roles.py` | `MIGRATE_AS_REFERENCE_CASE` | 6,889 | Static task ownership + action Authority (RB-04, #2577 packet). |
| 186 | `tools/ai-governance/native_v2_workspace.py` | `MIGRATE_AS_REFERENCE_CASE` | 6,113 | Disposable isolated workspace materialization/recovery (RB-03). |
| 187 | `tools/ai-governance/owner_dispatcher.py` | `MIGRATE_AS_REFERENCE_CASE` | 28,663 | Owner-side Local Execution Packet dispatch projection (#2770). |
| 188 | `tools/ai-governance/owner_dispatcher_orchestrator.py` | `MIGRATE_AS_REFERENCE_CASE` | 46,088 | Thin Owner-side orchestration for the #2770 Local Execution dispatcher. |
| 189 | `tools/ai-governance/owner_disposition.py` | `MIGRATE_TO_HYAGENT_CORE` | 12,111 | Owner Disposition — append-only consumption evidence (RB-04, #2577). |
| 190 | `tools/ai-governance/owner_v2.py` | `MIGRATE_AS_REFERENCE_CASE` | 12,126 | Owner work-pool scanner + Pending Intake (RB-04, read-only). |
| 191 | `tools/ai-governance/prepare_ready.py` | `MIGRATE_AS_REFERENCE_CASE` | 11,161 | Owner-side Ready Preparation / Publication Gate. |
| 192 | `tools/ai-governance/prepare_ready_v2.py` | `MIGRATE_AS_REFERENCE_CASE` | 9,295 | Compatibility repair for Owner Ready ProjectV2/native-parent projection. |
| 193 | `tools/ai-governance/publish_agent_result.py` | `MIGRATE_TO_HYAGENT_CORE` | 4,887 | Publish one canonical ``agent-result/v1`` record and exact-read it back. |
| 194 | `tools/ai-governance/qml_style_scatter_baseline.json` | `HUAYAN_PROJECT_PROFILE` | 884 |  |
| 195 | `tools/ai-governance/render_agent_adapter.py` | `MIGRATE_TO_HYAGENT_CORE` | 5,479 | Tool-neutral CLI to render a Projection into a registered OpenCode adapter target. |
| 196 | `tools/ai-governance/root-directory-manifest.json` | `HUAYAN_PROJECT_PROFILE` | 4,508 | keys: schema_version,baseline_commit,addition_policy,directories |
| 197 | `tools/ai-governance/self_discovery.py` | `MIGRATE_AS_REFERENCE_CASE` | 7,827 | Stable Self-discovery entrypoint (#2688 R3 bounded-adapter cutover). |
| 198 | `tools/ai-governance/self_discovery_core.py` | `MIGRATE_AS_REFERENCE_CASE` | 103,082 | Self-discovery Mode orchestration + GitHub Ready Queue fetch adapter. |
| 199 | `tools/ai-governance/show_agent_context.py` | `MIGRATE_TO_HYAGENT_CORE` | 8,154 | Tool-neutral, read-only Agent Context observability CLI (AT-04A). |
| 200 | `tools/ai-governance/show_agent_projection.py` | `MIGRATE_TO_HYAGENT_CORE` | 8,774 | Tool-neutral, read-only Agent Projection observability CLI (AT-04B1). |
| 201 | `tools/ai-governance/sync_current_state.py` | `MIGRATE_TO_HYAGENT_CORE` | 860 | Check current-state sync in dry-run mode.""" |
| 202 | `tools/ai-governance/sync_project_options.py` | `MIGRATE_TO_HYAGENT_CORE` | 15,418 | Synchronize explicitly Owner-approved ProjectV2 single-select options. |
| 203 | `tools/ai-governance/task_evaluation.py` | `MIGRATE_TO_HYAGENT_CORE` | 6,263 | Task Evaluation — minimal bounded closure record (RB-05, #2578). |
| 204 | `tools/ai-governance/temp_workspace_guard.py` | `MIGRATE_TO_HYAGENT_CORE` | 3,410 | Q16 — temp workspace hygiene guard (RB-03). |
| 205 | `tools/ai-governance/tests/__init__.py` | `MIGRATE_AS_REFERENCE_CASE` | 0 |  |
| 206 | `tools/ai-governance/tests/conftest.py` | `MIGRATE_AS_REFERENCE_CASE` | 483 | Explicit repository-root binding for governance tests. |
| 207 | `tools/ai-governance/tests/fixtures/stage_aware_local_bootstrap_cases.json` | `MIGRATE_AS_REFERENCE_CASE` | 1,457 | keys: schema,authority_note,cases |
| 208 | `tools/ai-governance/tests/test_agent_adapter_render.py` | `MIGRATE_AS_REFERENCE_CASE` | 24,012 | B1: global ownership, single opencode projection, template path, strict flag.""" |
| 209 | `tools/ai-governance/tests/test_agent_collaboration.py` | `MIGRATE_AS_REFERENCE_CASE` | 14,859 | Tests for the Agent collaboration relay/result contract checker (Issue #1497).""" |
| 210 | `tools/ai-governance/tests/test_agent_context.py` | `MIGRATE_AS_REFERENCE_CASE` | 22,216 | Add richer task routes with rules, conditional rules, skills, sources.""" |
| 211 | `tools/ai-governance/tests/test_agent_phase_loading.py` | `MIGRATE_AS_REFERENCE_CASE` | 27,454 | Tests for check_agent_phase_loading (AT-06, Issue #1298). |
| 212 | `tools/ai-governance/tests/test_agent_projection.py` | `MIGRATE_AS_REFERENCE_CASE` | 20,917 |  |
| 213 | `tools/ai-governance/tests/test_agent_result.py` | `MIGRATE_AS_REFERENCE_CASE` | 2,341 | Focused tests for canonical Agent result contract (#2377).""" |
| 214 | `tools/ai-governance/tests/test_agent_root_contract.py` | `MIGRATE_AS_REFERENCE_CASE` | 32,863 | Tests for check_agent_root_contract (AT-05, Issue #1296). |
| 215 | `tools/ai-governance/tests/test_agent_skill_lifecycle.py` | `MIGRATE_AS_REFERENCE_CASE` | 18,998 | Tests for check_agent_skill_lifecycle (AT-08, Issue #1309). |
| 216 | `tools/ai-governance/tests/test_bootstrap_remote_main.py` | `MIGRATE_AS_REFERENCE_CASE` | 9,259 | Focused tests for the stable V2.x remote-main bootstrap.""" |
| 217 | `tools/ai-governance/tests/test_claim_arbitration.py` | `MIGRATE_AS_REFERENCE_CASE` | 11,815 | Focused tests for the Claim/Lease v1 arbitration core + protocol helpers. |
| 218 | `tools/ai-governance/tests/test_control_plane_guard.py` | `MIGRATE_AS_REFERENCE_CASE` | 4,915 |  |
| 219 | `tools/ai-governance/tests/test_convergence_correction.py` | `MIGRATE_AS_REFERENCE_CASE` | 14,980 | #2678: focused hermetic matrix for max-round Convergence reauthorization. |
| 220 | `tools/ai-governance/tests/test_core_skill_boundaries.py` | `MIGRATE_AS_REFERENCE_CASE` | 43,136 | Tests for check_core_skill_boundaries (AT-07A, Issue #1303, review R1..R6). |
| 221 | `tools/ai-governance/tests/test_developer_generic_trigger.py` | `MIGRATE_AS_REFERENCE_CASE` | 6,628 | Regression tests for the HR-DEV-01 generic Self-discovery entry (#2703).""" |
| 222 | `tools/ai-governance/tests/test_developer_work_session.py` | `MIGRATE_AS_REFERENCE_CASE` | 3,410 |  |
| 223 | `tools/ai-governance/tests/test_domain_contract_single_definition.py` | `MIGRATE_AS_REFERENCE_CASE` | 17,109 | #2686: the canonical V3 domain contract is defined EXACTLY ONCE. |
| 224 | `tools/ai-governance/tests/test_execution_contract.py` | `MIGRATE_AS_REFERENCE_CASE` | 13,499 | Focused tests for the v1 execution-block contract + ready queue resolver. |
| 225 | `tools/ai-governance/tests/test_executor_host_broker.py` | `MIGRATE_AS_REFERENCE_CASE` | 10,122 |  |
| 226 | `tools/ai-governance/tests/test_executor_host_broker_run.py` | `MIGRATE_AS_REFERENCE_CASE` | 12,098 |  |
| 227 | `tools/ai-governance/tests/test_executor_host_broker_terminal.py` | `MIGRATE_AS_REFERENCE_CASE` | 11,620 |  |
| 228 | `tools/ai-governance/tests/test_executor_host_launcher.py` | `MIGRATE_AS_REFERENCE_CASE` | 6,603 |  |
| 229 | `tools/ai-governance/tests/test_executor_host_launcher_hardening.py` | `MIGRATE_AS_REFERENCE_CASE` | 4,710 |  |
| 230 | `tools/ai-governance/tests/test_executor_host_maintenance_proof.py` | `MIGRATE_AS_REFERENCE_CASE` | 9,777 |  |
| 231 | `tools/ai-governance/tests/test_executor_host_runtime_isolation.py` | `MIGRATE_AS_REFERENCE_CASE` | 18,128 |  |
| 232 | `tools/ai-governance/tests/test_executor_host_terminal_runtime_binding.py` | `MIGRATE_AS_REFERENCE_CASE` | 2,721 |  |
| 233 | `tools/ai-governance/tests/test_git_delivery_boundaries.py` | `MIGRATE_AS_REFERENCE_CASE` | 65,699 | Tests for check_git_delivery_boundaries (AT-07B, Issue #1307). |
| 234 | `tools/ai-governance/tests/test_github_store.py` | `MIGRATE_AS_REFERENCE_CASE` | 37,139 | #2687 R2: the ONE GitHub Store boundary (deterministic fake transport only). |
| 235 | `tools/ai-governance/tests/test_github_store_root_binding.py` | `MIGRATE_AS_REFERENCE_CASE` | 1,708 |  |
| 236 | `tools/ai-governance/tests/test_github_store_transcript_isolation.py` | `MIGRATE_AS_REFERENCE_CASE` | 2,582 |  |
| 237 | `tools/ai-governance/tests/test_governance.py` | `MIGRATE_AS_REFERENCE_CASE` | 23,077 | REDIRECT_SKILL = """--- |
| 238 | `tools/ai-governance/tests/test_instruction_scopes.py` | `MIGRATE_AS_REFERENCE_CASE` | 25,631 | F28 (#2812): the branch-lifecycle workflow resolves the governance scope. |
| 239 | `tools/ai-governance/tests/test_local_execution_adapter.py` | `MIGRATE_AS_REFERENCE_CASE` | 71,803 | #2688 R3 acceptance regressions for the ONE canonical Local Execution Adapter. |
| 240 | `tools/ai-governance/tests/test_local_execution_bootstrap.py` | `MIGRATE_AS_REFERENCE_CASE` | 63,624 | #2768 cross-version bootstrap and trust-boundary regressions. |
| 241 | `tools/ai-governance/tests/test_local_workspace_authority.py` | `MIGRATE_AS_REFERENCE_CASE` | 3,892 |  |
| 242 | `tools/ai-governance/tests/test_local_workspace_contract.py` | `MIGRATE_AS_REFERENCE_CASE` | 7,309 | F27 (#2805) workspace-contract ownership test. |
| 243 | `tools/ai-governance/tests/test_machine_authority_receipt.py` | `MIGRATE_AS_REFERENCE_CASE` | 37,476 | AI-L4-AUTHORITY-RECEIPT-01 (#2297) — 冻结 8-case authority matrix. |
| 244 | `tools/ai-governance/tests/test_main_completion_baseline.py` | `MIGRATE_AS_REFERENCE_CASE` | 12,947 | F30: develop is Development Truth; main+Tag is Release Truth.""" |
| 245 | `tools/ai-governance/tests/test_mandatory_evidence.py` | `MIGRATE_AS_REFERENCE_CASE` | 16,245 | #2686 Required end-state #3 / #2674 R1-R5: required evidence is a CANONICAL |
| 246 | `tools/ai-governance/tests/test_native_v2.py` | `MIGRATE_AS_REFERENCE_CASE` | 30,851 | #2629: resolver and native_queue share ONE capability predicate.""" |
| 247 | `tools/ai-governance/tests/test_native_v2_cutover.py` | `MIGRATE_AS_REFERENCE_CASE` | 73,464 | #2688 R3: the generic Developer trigger enters the bounded adapter only. |
| 248 | `tools/ai-governance/tests/test_native_v2_owner.py` | `MIGRATE_AS_REFERENCE_CASE` | 72,709 | B: a non-dry-run transition must hand the CAS read basis to the write. |
| 249 | `tools/ai-governance/tests/test_native_v2_result.py` | `MIGRATE_AS_REFERENCE_CASE` | 34,784 | #2687 R2: the publication boundary must not append against stale facts. |
| 250 | `tools/ai-governance/tests/test_native_v2_roles.py` | `MIGRATE_AS_REFERENCE_CASE` | 17,774 | F28 (#2812): HR-06 is a machine-accepted Owner role (IA/UX/UI + |
| 251 | `tools/ai-governance/tests/test_observable_process.py` | `MIGRATE_AS_REFERENCE_CASE` | 18,154 | Deterministic tests for the ONE observable process primitive (#2692). |
| 252 | `tools/ai-governance/tests/test_observable_progress_contract.py` | `MIGRATE_AS_REFERENCE_CASE` | 4,198 | Contract tests for the current Human Owner <3s observability rule.""" |
| 253 | `tools/ai-governance/tests/test_owner_delegation_gate.py` | `MIGRATE_AS_REFERENCE_CASE` | 4,313 |  |
| 254 | `tools/ai-governance/tests/test_owner_dispatcher.py` | `MIGRATE_AS_REFERENCE_CASE` | 25,150 | Focused regressions for the Owner-side ADS dispatcher (#2770).""" |
| 255 | `tools/ai-governance/tests/test_owner_dispatcher_orchestrator.py` | `MIGRATE_AS_REFERENCE_CASE` | 58,792 | Focused tests for #2770 thin Owner dispatch orchestration.""" |
| 256 | `tools/ai-governance/tests/test_owner_intake_bounds.py` | `MIGRATE_AS_REFERENCE_CASE` | 8,125 | #2687 R2: Owner Pending Intake is bounded in TOTAL remote requests. |
| 257 | `tools/ai-governance/tests/test_packet_precheck.py` | `MIGRATE_AS_REFERENCE_CASE` | 13,776 | #2673: focused hermetic matrix for PACKET_EXECUTABLE_PRECHECK + exact PR facts. |
| 258 | `tools/ai-governance/tests/test_policy_enforcement_coverage.py` | `MIGRATE_AS_REFERENCE_CASE` | 12,500 | Tests for Policy-as-Code enforcement coverage checker (Issue #1498).""" |
| 259 | `tools/ai-governance/tests/test_preflight_registry.py` | `MIGRATE_AS_REFERENCE_CASE` | 8,859 |  |
| 260 | `tools/ai-governance/tests/test_prepare_ready.py` | `MIGRATE_AS_REFERENCE_CASE` | 2,684 | Focused contract tests for Owner Ready publication (#2377).""" |
| 261 | `tools/ai-governance/tests/test_prepare_ready_v2.py` | `MIGRATE_AS_REFERENCE_CASE` | 4,790 | Focused contract tests for gh 2.92 Ready adapters (#2385/#2395).""" |
| 262 | `tools/ai-governance/tests/test_private_repo_ci_status_policy.py` | `MIGRATE_AS_REFERENCE_CASE` | 2,207 | Fail-closed contract tests for Owner decision #2087. |
| 263 | `tools/ai-governance/tests/test_project_planning_route.py` | `MIGRATE_AS_REFERENCE_CASE` | 7,789 | Project-planning-operation / write-guard / re-anchor mechanical Gate tests (Issue #2206). |
| 264 | `tools/ai-governance/tests/test_ready_admission.py` | `MIGRATE_AS_REFERENCE_CASE` | 11,176 | Focused tests for the Ready Admission Gate (TD19-WBS08-01, Issue #2338). |
| 265 | `tools/ai-governance/tests/test_repository_profile.py` | `MIGRATE_AS_REFERENCE_CASE` | 3,744 | #2687 R2: repository/project identity is resolvable, injectable, and not |
| 266 | `tools/ai-governance/tests/test_result_rebind.py` | `MIGRATE_AS_REFERENCE_CASE` | 19,813 | #2672 Phase D: focused hermetic matrix for the correction Result rebind. |
| 267 | `tools/ai-governance/tests/test_role_authority_neutrality.py` | `MIGRATE_AS_REFERENCE_CASE` | 6,034 | F28 (#2812) corrects the stale expectation: #2745 D81-c already sank the |
| 268 | `tools/ai-governance/tests/test_runtime_action_gate.py` | `MIGRATE_AS_REFERENCE_CASE` | 38,786 | Tests for the Canonical Work State + Runtime Action Gate (Issue #2294, F1..F4). |
| 269 | `tools/ai-governance/tests/test_self_discovery.py` | `MIGRATE_AS_REFERENCE_CASE` | 101,777 | Focused tests for the Self-discovery Mode adapter + GitHub Ready Queue fetch. |
| 270 | `tools/ai-governance/tests/test_sync_project_options.py` | `MIGRATE_AS_REFERENCE_CASE` | 4,763 | Focused tests for Owner-approved ProjectV2 option evolution.""" |
| 271 | `tools/ai-governance/tests/test_task_evaluation.py` | `MIGRATE_AS_REFERENCE_CASE` | 12,771 |  |
| 272 | `tools/ai-governance/tests/test_wbs_governance_contracts.py` | `MIGRATE_AS_REFERENCE_CASE` | 6,758 | Offline deterministic contract validation for the wbs-reviewer Skill (#1462). |
| 273 | `tools/ai-governance/tests/test_work_control_v2.py` | `MIGRATE_AS_REFERENCE_CASE` | 13,834 | Ready-independent: PASS before any Work Control exists.""" |
| 274 | `tools/ai-governance/tests/test_workspace_entry.py` | `MIGRATE_AS_REFERENCE_CASE` | 31,333 | Focused tests for the unified Workspace/Branch Entry Gate (#2333). |
| 275 | `tools/ai-governance/tests/test_workspace_ownership.py` | `MIGRATE_AS_REFERENCE_CASE` | 7,443 |  |
| 276 | `tools/ai-governance/token_budget.example.json` | `HUAYAN_PROJECT_PROFILE` | 893 | keys: // 注意,budget_limits,model_pricing,usd_cny_rate |
| 277 | `tools/ai-governance/validate_issue.py` | `MIGRATE_TO_HYAGENT_CORE` | 864 | Validate Issue metadata shape.""" |
| 278 | `tools/ai-governance/validation_runner.py` | `MIGRATE_TO_HYAGENT_CORE` | 5,676 | Q17 — deterministic focused validation runner (RB-03). |
| 279 | `tools/ai-governance/validation_tiers.py` | `MIGRATE_TO_HYAGENT_CORE` | 2,105 | Validation tiers — risk-proportional plan selection (RB-03, Q17). |
| 280 | `tools/ai-governance/write_audit_record.py` | `MIGRATE_TO_HYAGENT_CORE` | 891 | Prepare an audit record in dry-run mode.""" |


## 4. 依赖与调用者证据（退役安全性判定的依据）

### 4.1 构建链边界：Huayan 自身禁止构建链执行治理资产

Huayan 的 CMake 侧已经存在"构建链不得执行 `tools/ai-governance`"的显式断言，因此**构建链与通用 ADS 是分离的**：

```text
cmake/scripts/HuayanGateInventory.cmake:16   #   C. **构建链不得执行治理侧资产**——`cmake/**` 非注释行中不得出现 `tools/ai-governance`；
cmake/scripts/HuayanGateInventory.cmake:186  # ── ③ 治理侧资产（`tools/ai-governance/*.py`；**不在**构建链）───
cmake/HuayanTestLabels.cmake:198            # 并**守住治理边界**——构建链不得依赖 Python、不得执行 `tools/ai-governance/*`
cmake/MIGRATION-MATRIX.md:186               # 保留：Python 可继续用于与构建无关的可选开发工具（如 `tools/ai-governance/`、`tools/ci/`），但不得被根 `build.cmd`、CTest、CI 构建流程或发布流程强制调用
```

例外（**真实**构建/测试依赖，必须保留或等价替换，否则构建图断裂）：

```text
cmake/scripts/HuayanQmlStyleScatter.cmake:141            file(READ) tools/ai-governance/qml_style_scatter_baseline.json
cmake/scripts/HuayanTokenMigrate.cmake:566               tools/ai-governance/qml_style_scatter_baseline.json
cmake/scripts/tests/test_qml_style_scatter_equivalence.cmake:32,33,132,134,140
                                                        COMMAND python tools/ai-governance/check_qml_style_scatter.py (+ baseline)
cmake/scripts/tests/test_doc_links.cmake:14              COMMAND python tools/ai-governance/check_doc_links.py --strict
cmake/scripts/tests/test_exception_registry_consistency.cmake:35   tools/ai-governance/root-directory-manifest.json
cmake/scripts/tests/test_doc_exception_vacuum.cmake:9    tools/ai-governance/root-directory-manifest.json
```

### 4.2 GitHub 与生命周期调用者（通用 ADS 侧）

```text
.github/workflows/ai-governance-smoke.yml     37 refs  通用 ADS 冒烟套件（抽取后 Huayan 不应再运行通用 ADS 检查）
.github/workflows/ai-baseline-snapshot.yml     2 refs
.github/workflows/ai-post-merge-sync.yml       2 refs
.github/workflows/text-encoding-check.yml      3 refs
.github/workflows/owner-gate-wecom-notify.yml  5 refs
.github/workflows/ci.yml                       2 refs
.github/ai-governance/owner-gate-policy.yml, owner-gate-readme.md, final-acceptance-template.md, wecom-notification-template.md
scripts/ai/classify_owner_gate.py, notify_wecom_owner_gate.py, send_wecom_notification.py, update_owner_gate_audit.py
```

### 4.3 其余生效引用（模板/工具/文档）

| 调用者 | 引用性质 |
|---|---|
| `.github/ISSUE_TEMPLATE/*.yml`（10 个模板） | 模板正文要求 Atomic Task Gate / Owner Gate / registry 事实 |
| `.github/PULL_REQUEST_TEMPLATE.md` | 同上 |
| `tools/ci/classify_changes.py`, `structure_guard.py`, `test_classify_changes.py` | 路径分类/结构守卫引用 `tools/ai-governance/` 与 `root-directory-manifest.json` |
| `tools/docs/inventory.py`, `validate_adr_registry.py` | 引用 `AGENTS.md`/`.agents/` 分类与 ADR 注册表 |
| `SECURITY.md`, `README.md`, `README_EN.md`, `THIRD-PARTY-NOTICES.md`, `docs/README.md`, `docs/manifest.yaml` | 指向根 `AGENTS.md` / `.agents/` 的入口描述 |
| `openspec/COMPATIBILITY.md`, `openspec/config.yaml`, `openspec/changes/**` | 治理资产兼容性说明 |
| `architecture-blueprint/SENIOR-DEV-TASK-PROMPTS.md` | Owner Gate 工作流描述 |
| `apps/runtime/qml/theme/HyDesignTokens.qml:17` | 注释指向 `.agents/skills/ui-ux-pro/`（注释，非执行依赖） |
| `tests/contracts/project-document/candidate-1.0.0/README.md` | 声明不修改 `.agents/**`（约束声明） |

### 4.4 仅历史记账（非生效，不参与删除安全性）

`.github/documentation-restructuring/**`（含 `migration-ledger/*.csv`，数百条路径记录）为文档重构迁移账本，属历史记账。

## 5. 处置清单

### 5.1 保留在 Huayan（项目画像，`HUAYAN_PROJECT_PROFILE`，27 个）

```text
.agents/rules/huayan-project-rules.md, .agents/rules/qt-cmake-qml-rules.md
.agents/skills/{huayan-ui-ux, industry-suite, qt-cmake-qml-debug, ui-ux-pro-max, screen-recording, screenshot-capture}
.agents/memory/** (8 files)
tools/ai-governance/{check_qml_style_scatter.py, qml_style_scatter_baseline.json, check_doc_links.py,
                   check_doc_metadata.py, check_doc_status.py, check_github_metadata_language.py,
                   check_ai_token_budget.py, check_archive_references.py, check_text_encoding.py,
                   root-directory-manifest.json, model_pricing.example.json, token_budget.example.json}
```

保留理由：编码 Huayan 仓库/文档/语言/Qt 约定或其配置数据；其中 5 个文件被 CTest/CMake 真实读取或执行（§4.1）。

### 5.2 绑定层（`HYAGENT_PROVIDER_OR_EXECUTOR_BINDING`，6 个）

```text
.agents/adapters/** (3), .agents/scripts/** (3)
```

### 5.3 参考用例（`MIGRATE_AS_REFERENCE_CASE`，90 个，非规范权威）

```text
tools/ai-governance/tests/** (60)          — 迁移任何模块时的符合性输入
tools/ai-governance/native_v2_*.py, owner_v2.py, owner_dispatcher*.py, prepare_ready*.py,
self_discovery*.py (16) + check_native_v2_cutover.py — owner/executor 运行时候选族，保持参考、不激活
.agents/examples/** (11)                    — 示例与 WBS 反模式集
```

### 5.4 仅历史来源（`HISTORICAL_PROVENANCE_ONLY`，2 个）

```text
.agents/external/external-skill-references.md, .agents/external/license-review.md
```

### 5.5 `DROP_AFTER_EXTRACTION`：0 个（盘点未发现重复/死代码/纯过渡机制）

## 6. 阶段计划与残余缺口

### 6.1 迁移原则（Phase 2）

- **REUSE first**：HyAgent 已拥有等价权威的领域不复制代码——
  - Execution Contract v1 / Result-Evidence v1 + fail-closed validator（Issue #8，`docs/implementation/execution-contract-v1.md`、`result-evidence-contract-v1.md`、`tools/requirements/validate_execution_artifacts.py`）；
  - 验证命令结果真值不变量（Issue #104/#105，`tools/execution/validation_result.py`、`AGENTS.md` § Validation execution policy）；
  - 产品基线绑定解析（Issue #113，`tools/requirements/accepted_product_baseline.py`）。
- **EXTEND only the missing behaviour**：Huayan 中可移植且 HyAgent 未拥有的确定性控制能力（G14/G15/G16/G17/G18/G20/G23）按组迁移，需先去 Huayan 路径/品牌假设；
- **参考保持**：G19/G22/G24 作为非规范参考语料，不激活（不得触碰 #100/#93/#101）；
- **适配层**：G09/G10 落在 binding 层，不进入 core。

### 6.2 残余缺口（诚实声明）

本轮（Phase 1）已完成全量盘点与分类、依赖/调用者证据与处置清单。
**Phase 2/3 的代码级迁移与独立证明尚未完成**，因此 **Huayan 侧通用 ADS 的全量退役（Phase 5）不成立**：

- G14/G15/G16/G17/G18/G20/G23（约 72 个 `tools/ai-governance` 核心模块 + `agent_governance/` 18 文件）尚未迁移；
- G22（60 个测试）是与迁移配套的符合性输入，需随模块一并处理；
- 这些模块的调用者（`.github/workflows/ai-governance-smoke.yml` 等 6 个 workflow、`scripts/ai/**`、`.github/ISSUE_TEMPLATE/**`、`tools/ci/**`）只有在模块迁移后才能安全解耦；
- **最小剩余迁移面**：`tools/ai-governance` 的通用模块闭包（含 `agent_governance/`）+ 其测试，迁移并取得独立证明后，Phase 5 才可删除；
- 与产品构建无关（§4.1）的正是在此闭包内，因此**产品构建不受本缺口阻塞**；受阻塞的是"删除通用 ADS"这一动作。

### 6.3 安全边界

```text
可以且已安全完成：全量分类、调用者证据、处置清单、项目画像边界识别
不可安全完成（需先完成迁移+独立证明）：删除 Huayan 通用 ADS 实现与其调用者
不触碰：Huayan 产品语义、Product V4/V5、#100/#93/#101、CI authority
```

## 附录 B. 生成方法与可复现性

本清单由 Huayan `HEAD` 提交树机械生成（只读）：文件清单与字节数来自 `git ls-tree -r -l`；
用途首行来自文件首个标题/模块 docstring；外部引用来自对 ADS 面之外全部 1,865 个跟踪文件的正则扫描；
分类由路径/名称规则 + `.agents/registry.json` 目录语义确定，并对项目画像项做了逐项复核。
生成脚本为一次性只读分析（未提交），不构成新的维护工具。

