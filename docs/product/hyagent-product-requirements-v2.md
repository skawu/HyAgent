# HyAgent 产品需求文档 V2 — 长期目标产品基线

> 文档状态：**REWORK / TARGET PRODUCT REQUIREMENTS CANDIDATE**  
> Human Correction：`RE-HUM-009`、`RE-HUM-010`、`RE-HUM-011`  
> 上一版：`hyagent-product-requirements-v1.md`（不再作为长期目标 Requirement 主基线）  
> Product Design：`hyagent-product-design-v3.md`  
> Internal Architecture：HOLD  
> Technology / Detailed Design / WBS：HOLD

---

# 0. 文档定位

本文回答的是：

> **从长远看，HyAgent 最终必须成为什么产品，才能兑现其产品愿景？**

本文**不回答**：

- 第一个版本具体先做多少；
- 哪一项必须在 Slice 0 完成；
- 使用什么框架、数据库、IPC、Agent SDK；
- 当前已有代码最容易实现什么。

实现阶段、验证阶段和成熟度由独立的 `Product Realization Profile / Roadmap` 管理。

因此正式关系调整为：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Product Design → Realization Profile → Internal Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

关键规则：

> **长期 Product Requirement 的真值不能被当前 Release 的资源、实现难度、Slice 边界或某个 Gate blocker 反向削弱。**

---

# 1. 产品使命与长期价值

## PR-G-001 — 从真实 Goal 开始工作

**State：ACCEPTED**  
**Importance：CORE**  
**Horizon：FOUNDATIONAL**  
**Provenance：RE-DEC-001**

Human 应能够直接从真实产品目标、工程问题、诊断现象、约束和期望结果开始，而不是先手工拆成 Agent Task。

**Target Acceptance：** Feature、Bug/Diagnosis、Refactor、Migration、Release、Device/Runtime Investigation 等不同工程类型都可以用 Goal 表达，HyAgent 负责后续工程组织。

## PR-G-002 — 持续对完整工程结果负责

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

HyAgent 的核心产品责任覆盖 Goal 从理解、设计、执行组织、验证、Review、REWORK、Delivery 到 Human Product Acceptance 的完整过程。

**Target Acceptance：** Goal 可以跨天、跨 Session、跨模型、跨 Executor、跨 Repository、跨设备持续推进，直到合法完成、取消或转交。

## PR-G-003 — Human 从普通调度中退出

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

Human 不承担普通任务调度、消息搬运、失败后的“继续”按钮、重复上下文补充和多 Executor 结果人工汇总。

## PR-G-004 — 最终回到真实产品结果

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

HyAgent 的完成度最终以真实产品、设备、Runtime、部署结果和用户场景为中心，而不是 Task 数量、PR Merge、Build PASS 或 Agent 自报。

## PR-G-005 — 从单次 Agent 能力升级为长期工程系统

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

HyAgent 长期必须支持持续存在的 Project、Goal、Design、Decision、Evidence、Experience 和 Organization Context，不把产品生命周期绑定到某一次聊天或 Agent Session。

## PR-G-006 — 从单项目闭环发展为组织级工程能力

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

HyAgent 长期不仅帮助一个 Human 完成一个 Goal，还应支持团队和组织在多个 Project 中复用治理、专业能力、项目经验、工程规则和验证方法。

---

# 2. 目标用户与组织范围

## PR-U-001 — 产品 / 项目负责人

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-OWN-001**

能够从 Goal、Decision、Risk、Delivery、Acceptance 视角理解项目，不要求阅读底层执行日志。

## PR-U-002 — 技术 / 架构负责人

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-OWN-001**

能够审查 Current Understanding、Design Baseline、Architecture Decision、Compatibility、Evidence 与长期技术影响。

## PR-U-003 — 一线工程师

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-OWN-001**

能够在真实工程环境中下钻源码、终端、Build/Test、Device、Runtime、Logs、Diff 和 Evidence，并在需要时人工接管。

## PR-U-004 — Domain / Capability Maintainer

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-OWN-004**

能够维护 Domain、Scenario、Skill、Pattern、Recipe、Failure Signature、Experience 的版本、适用范围、验证和兼容。

## PR-U-005 — Team / Organization Administrator

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

能够管理组织身份、Project、Policy、Provider、执行能力、权限、审计、共享专业能力和组织级治理。

## PR-U-006 — Reviewer / Approver / Auditor

**State：CANDIDATE / EXTENSION / SCALE / RE-HUM-009**

长期产品应支持只承担 Review、Approval、Audit 或 Compliance 责任的人，而不要求其成为工程执行者。

---

# 3. 产品形态与用户工作环境

## PR-FORM-001 — Desktop-first 正式入口

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-HUM-003**

HyAgent 的主要专业工作入口是 Desktop 软件工程工作台。

## PR-FORM-002 — Chat 是辅助能力

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-HUM-003 + RE-DEC-001**

Chat 用于表达、解释、探索和补充，不拥有 Project / Goal / Design / Decision / Evidence / Delivery / Acceptance 的唯一事实职责。

## PR-FORM-003 — Desktop 是专业工作台，不是 Web 壳

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-003**

长期 Desktop 应充分利用本地文件、拖拽、快捷键、多窗口、多显示器、Terminal、IDE、Build/Test、Device、系统通知、后台任务、Deep Link、原生凭证和 Workspace 恢复。

## PR-FORM-004 — 前台 UI 与长期工程责任解耦

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

关闭、崩溃或重开 Desktop 不应导致正式 Goal、Design、Evidence 或已授权长期工作随 UI Session 消失。

## PR-FORM-005 — Web/移动端只作为 Companion

**State：CANDIDATE / EXTENSION / SCALE / RE-HUM-003**

未来可提供轻量 Web/Mobile Companion 用于通知、只读、简化 Decision/Approval 或远程查看，但不能反向限制 Desktop 工作能力，也不能形成第二套产品事实模型。

## PR-FORM-006 — Desktop First-run / Environment Readiness

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-003 + RE-HUM-009 + RE-HUM-011**

HyAgent Desktop 安装并首次打开后，应以最低 Human 负担建立一个可开始真实工程工作的本地产品环境；Local 路径不要求中央 HyAgent Server、Team membership 或预先配置全部 Provider/Model。

**Target Acceptance：** 第一次打开只处理真正必要的 OS permission、local runtime、credential/data boundary 与环境 readiness；Provider/Model/Team sign-in 可在 Goal 需要时后置连接；用户可理解 source access、terminal/toolchain hints、background capability 和 local security boundary 的 readiness；optional capability 缺失不阻止用户创建/导入本地 Project；first-run 完成标准是“可以开始真实 Project/Goal”，不是“所有 integration 已配置”。

---

# 4. Project / Portfolio / Organization

## PR-PROJ-001 — Project 是长期工程环境

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

Project 承载产品定位、代码、资料、架构、Build/Test、Runtime/Device、Rules、Policy、Security、Decision、Domains/Skills、Known Risks 等长期事实，不等于单一 Repository。

## PR-PROJ-002 — 多 Repository / 多资产 / 多环境

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

一个 Project 可关联多个 Repository、文档源、设计资产、CI、设备、Runtime、部署环境和外部 Provider。

## PR-PROJ-003 — Project Intelligence 持续演进

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

Project Facts 必须可发现、修正、失效、版本化、追溯，并能在项目演进中持续维护。

## PR-PROJ-004 — 多 Project Portfolio

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

长期用户应能在一个 HyAgent 环境中管理多个 Project，查看跨项目 Goal、Decision、Risk、Release 和共享能力，而不把各 Project 混成一个全局上下文。

## PR-PROJ-005 — Project Template / Profile / Policy 复用

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

组织可复用项目模板、工程规则、Provider Binding、Security Profile、Build/Test/Validation Profile 和 Domain Capability 配置。

## PR-PROJ-006 — Project Import / Export / Migration

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

Project 的核心 facts、bindings、design history、knowledge refs 和 governance metadata 应能备份、迁移和恢复，避免平台锁定。

---

# 5. Goal / Program / Long-running Work

## PR-GOAL-001 — Goal 是 Human 顶层工作对象

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

Goal 表达 Human 真正关心和最终验收的完整结果。

## PR-GOAL-002 — Goal 保留原始 Intent 和 Correction

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

Human 原始表达、关键纠正、约束和 Acceptance expectation 必须长期保留。

## PR-GOAL-003 — Goal 跨 Session / Executor / Time 持续

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

Goal 不依赖一个聊天 Session 或一个 Agent Instance。

## PR-GOAL-004 — Goal 支持不同工程类型

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

至少包括 Feature、Bug/Diagnosis、Refactor、Migration、Upgrade、Release、Performance、Security、Device/Runtime Investigation、Documentation/Design Change 等。

## PR-GOAL-005 — Goal 组合与 Program 视图

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

长期大型交付可由多个相关 Goal 构成 Program/Initiative 视图，同时每个 Goal 保持独立责任、Evidence 和 Acceptance。

## PR-GOAL-006 — Goal Dependency / Cross-project Work

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

支持 Goal 之间依赖、阻塞、共享 Decision 和跨 Project 协同，但不能退化为 Human 手工搬运状态。

## PR-GOAL-007 — Human-legible Goal Operating View

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-011 + RE-OWN-001 + RE-DEC-001**

Human 无需下钻 Task / Execution，即可理解原始 Goal、Current Understanding、当前设计/解决路径、场景级 Progress、主要 Risk/Blocker、下一产品事件、Decision 与 Delivery readiness。

**Target Acceptance：** 产品负责人面对 Feature、Diagnosis、Product Design 等不同 Goal 时，都能回答“最初要什么、现在怎样理解、当前怎样解决、做到哪里、下一件有意义的事是什么、是否需要我决定/验收”，而无需先阅读 Agent 日志、Task Pool、PR 或聊天历史。

## PR-GOAL-008 — Goal Type-aware Workspace / Projection

**State：CANDIDATE / CORE / PLATFORM / RE-OWN-001 + RE-HUM-009**

Feature、Diagnosis、Refactor、Migration、Release、Security 等 Goal 共享同一核心生命周期，但应拥有适合该类型的默认 Design / Progress / Validation / Delivery projection，不要求 Human 用同一种工程视图理解所有工作。

**Target Acceptance：** Diagnosis 可自然呈现 Symptom/Hypothesis/Experiment/Root Cause，Feature 可自然呈现 User Scenario/Interaction/Compatibility，Migration 可自然呈现 Current/Target State/Migration/Rollback；这些差异不复制出平行 Goal 模型。

## PR-GOAL-009 — Human-visible Goal Priority / Commitment / Focus

**State：CANDIDATE / CORE / PLATFORM / RE-OWN-001 + RE-HUM-011**

当多个 Goal / Program 并存时，Human 必须能够表达产品级相对优先级、commitment、target milestone/time window、pause/defer/focus，Owner 据此持续组织 Work，而不是要求 Human 退化成 Task scheduler。

**Target Acceptance：** Goal priority change 不自动修改 Scope/Design/Acceptance；Work/Task priority 默认由 Goal priority、dependency、risk 和 validation obligation 推导并可解释；多个 Goal 竞争 constrained resource 时 Owner 能说明 sequencing rationale；只有产品级 priority 本身存在 Authority 冲突时才请求 Human Decision。

---

# 6. Requirement / Design / Decision

## PR-REQ-001 — Conversation 是 Evidence，不是 Model

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

聊天、截图、文件、Issue、现场反馈、运行现象都可以成为 Requirement Evidence，但当前产品事实必须经过综合和治理。

## PR-REQ-002 — Current Understanding 可见、可纠正

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-OWN-001**

Human 可以看到系统对目标、用户、现状、目标状态、场景、规则、Scope、Acceptance 的当前理解并及时纠正。

## PR-REQ-003 — Impact Reconciliation

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

新 Evidence 到来时重新评估受影响的产品定位、场景、对象、规则、Scope、Acceptance、Design 和 Work，不做长期补丁式追加。

## PR-DES-001 — Current Design Baseline

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

复杂 Goal 必须有当前有效设计基线，表达用户场景、对象、规则、边界、Non-goals、兼容、Acceptance、Decision 和 Unknown。

## PR-DES-002 — Design Version / Candidate / Accepted / Superseded

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

旧设计失效时必须明确 supersede，不能继续驱动新 Execution。

## PR-DES-003 — 设计资产多形态同源

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

Workbench Design、正式设计文档、图、Prototype、Decision 和 machine-readable design facts 应保持同源关系，避免多套漂移设计。

## PR-DEC-001 — Human Decision 稀缺

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

只在产品价值/范围、长期架构、高风险不可逆操作、安全合规、Acceptance 冲突或 Human 保留事项时请求 Human。

## PR-DEC-002 — Decision 可追溯和影响可传播

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

Decision 必须记录问题、上下文、选项、影响、Evidence、Recommendation、Authority、结论，并能更新受影响 Design/Work/Acceptance。

**Target Acceptance：** Decision 具有明确 effective scope、validity/status 与 Authority；前提变化时可 revisit；新 Decision 可以 supersede 旧 Decision，但必须保留历史 Evidence/rationale/Authority；已 superseded/expired Decision 不继续静默驱动新 Work；Decision validity 变化会触发下游 Design/Acceptance Impact Reconciliation。

---

# 7. Owner / Responsibility / Collaboration

## PR-ROLE-001 — Human 保留产品价值与最终验收

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-ROLE-002 — HyAgent 默认提供 Owner Capability

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-ROLE-003 — Owner Responsibility 不等于 Agent Instance

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-ROLE-004 — Executor 只能在授权边界执行

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-ROLE-005 — Owner Handoff / Delegation

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

负责人可以在 Human、AI Owner、专业 Reviewer/Engineer 之间显式 Handoff 或 Delegation，责任变化必须可恢复、可追溯。

## PR-COLLAB-001 — 多人协作共享事实而不是共享聊天

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

团队成员基于共享 Project/Goal/Design/Decision/Review/Delivery facts 协作，而不是依赖复制聊天和口头同步。

**Target Acceptance：** shared fact 同步保留 provenance/version/authority；非冲突变化可受控合并，semantic conflict 必须显式 reconciliation；不得用 silent last-write-wins 覆盖 Accepted Design/Decision/Acceptance；只有缺 Authority/semantic knowledge 时才升级 Human；Local-only/private fact 不因同步被隐式提升 visibility。

## PR-COLLAB-002 — 评论、Review 与 Approval 不篡改 canonical fact

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

Discussion 是输入，正式 Decision/Acceptance 仍需明确 Authority 和生命周期。

---

# 8. Engineering Execution

## PR-ENG-001 — Goal != Task != Execution

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-ENG-002 — 受控执行

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

有副作用的动作必须具有明确 target、scope、allowed/forbidden actions、validation、evidence、stop/escalation conditions。

## PR-ENG-003 — 多 Executor

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

长期支持 Human Engineer、Owner Direct、Coding Agent、Local Agent、CI/Builder/Tester、Device Worker、Deployment Worker、Remote Executor 和 specialized tool。

## PR-ENG-004 — Execution Target 不局限于 Git Repository

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

Execution Target 可以是 source、document、build env、runtime、device、provider object、deployment、diagnostic target 或 composite target。

## PR-ENG-005 — 本地与远程执行并存

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

长期允许本地执行、团队远程执行、组织共享执行资源和受控设备/部署执行，且不改变核心 Goal/Review/Acceptance 语义。

## PR-ENG-006 — 并发与 Mutation Isolation

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-ADS-001 + RE-HUM-009**

冲突 mutation 必须隔离；非冲突工作允许并行。具体 one-writer/lock/lease/worktree 不是产品前提。

## PR-ENG-007 — 人工接管和外部 IDE/Tool Handoff

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

Human Engineer 可接管复杂工程现场，外部 IDE/Tool 结果必须回到 Goal/Evidence/Review。

## PR-ENG-008 — Automation / Trigger / Scheduled Work

**State：CANDIDATE / EXTENSION / SCALE / RE-HUM-009**

长期支持由 CI、Provider Event、Device Event、Schedule、Policy 或 Human Intent 触发受控工程工作，但自动触发不能跳过 Authority。

---

# 9. Validation / Evidence / Review / Delivery / Acceptance

## PR-VER-001 — Result != Acceptance

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-VER-002 — Machine PASS != Semantic PASS

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-VER-003 — Evidence 有身份、来源和可用性

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-VER-004 — Review Gate 稳定

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

顶层结论保持 `PASS / REWORK / HUMAN_DECISION`。

## PR-VER-005 — 多类型 Validation

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

长期支持 build/test/static analysis/runtime/device/performance/security/UX/manual observation/provider readback 等验证方式。

## PR-DEL-001 — Delivery 是 Goal 的 Human-facing 交付工作面

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-DEL-002 — 真实结果优先

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-DEL-003 — Engineering Acceptance 与 Human Product Acceptance 分离

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-DEL-004 — Release / Deployment / Acceptance 可关联但不混同

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

长期产品应能表达 Delivery 已通过但尚未部署、已部署但未 Human Accepted、已 Accepted 但尚未发布等不同状态。

## PR-DEL-005 — Human Reject 返回正确层级

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

---

# 10. Project Intelligence / Context

## PR-PI-001 — Project Facts 是长期事实，不是 Prompt

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-PI-002 — Context 按工作最小充分选择

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

Owner/Executor 只加载当前工作真正需要的 facts、skills、evidence、source refs，并保留 freshness/provenance/sensitivity。

## PR-PI-003 — 自动发现与 Human correction

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

可机器发现的 Project Facts 应自动发现；高影响 unknown 和错误事实允许 Human 纠正。

## PR-PI-004 — Cross-project Knowledge 与 Project-specific Fact 分离

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

长期经验可以跨项目复用，但项目事实、安全边界和特定决策不能被错误泛化。

---

# 11. Professional Capability / Experience

## PR-CAP-001 — Domain × Scenario × Project × Work

**State：ACCEPTED / STRATEGIC / PLATFORM / RE-DEC-001**

HyAgent 的专业能力必须在真实 Goal/Work 中按 Domain、Scenario、Project Context 与当前责任组合使用，而不是只存在独立“能力商城”或 Prompt 列表。

**Target Acceptance：** Owner 能自动或半自动选择适用 Skill/Pattern/Recipe/Experience；普通 Goal 用户可理解当前应用了什么、为什么适用以及版本/来源；Capability 不适用或暂时不可用只影响依赖它的 Work；Maintainer 负责版本/Promotion，普通用户不承担治理负担；Capability update 不得静默改写正在执行 Goal 的 Accepted Design/Validation contract。

## PR-CAP-002 — Skill != Prompt

**State：ACCEPTED / STRATEGIC / PLATFORM / RE-ADS-001**

## PR-CAP-003 — Experience Candidate → Accepted 生命周期

**State：ACCEPTED / STRATEGIC / PLATFORM / RE-ADS-001**

## PR-CAP-004 — Failure Signature / Validation Recipe 可复用

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

## PR-CAP-005 — Capability Package / Version / Compatibility

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

长期 Skill/Recipe/Pattern/Domain Solution 需要可版本化、可依赖、可兼容检查、可升级/回退。

## PR-CAP-006 — Organization Private Capability

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

组织可以拥有私有 Domain/Skill/Pattern/Experience，不要求上传公共云。

## PR-CAP-007 — Capability Distribution / Marketplace-ready Boundary

**State：CANDIDATE / EXTENSION / ECOSYSTEM / RE-HUM-009**

长期允许受治理的 Capability 分发、发现、安装和更新；是否建设公开 Marketplace 属于后续产品决策，但核心模型不得阻断。

## PR-CAP-008 — Experience 从真实结果中持续增长

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

系统应能从真实 Goal 的 Evidence、Review、Failure/Success 中提出 Experience Candidate，经验证后复用。

---

# 12. Local / Team / Enterprise

## PR-LTE-001 — Local 是完整产品形态

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

个人/单机环境应能使用 HyAgent 的核心工作方式，不要求中央 Server 才“算产品”。

## PR-LTE-002 — Local-sensitive / restricted-egress

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

源码、secret、设备数据、Evidence payload 可按 Policy 留本地。

## PR-LTE-003 — Team 共享产品事实与协作责任

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

Team 模式可共享 Project/Goal/Design/Decision/Review/Delivery、协作状态、Policy 和适当 Evidence，而工程资产可继续分布在本地或远程环境。

## PR-LTE-004 — Enterprise 增加组织能力但不重写核心语义

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

企业身份、权限、审计、隔离、HA、私有模型、远程 Executor、组织 Policy 不能要求重新定义 Goal/Design/Evidence/Acceptance。

## PR-LTE-005 — Hybrid / Distributed Engineering

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

Desktop、本地 Runtime、共享服务、远程执行环境和设备可以形成混合拓扑，用户仍保持统一 Project/Goal 心智。

---

# 13. Security / Trust / Compliance

## PR-SEC-001 — Authority != Capability

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-SEC-002 — Sensitive Data Minimal Egress

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

## PR-SEC-003 — Secret 不进入普通模型 Context

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

## PR-SEC-004 — Policy 层级

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

长期至少支持 Organization → Project → Goal/Slice → Work/Execution 的策略继承与收紧。

## PR-SEC-005 — Audit / Provenance / Retention

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

能够回答谁、基于什么 Authority、对什么 Target、做了什么、产生什么 Evidence、谁 Review/Accepted，并支持组织保留策略。

## PR-SEC-006 — Compliance Extension Boundary

**State：CANDIDATE / EXTENSION / ECOSYSTEM / RE-HUM-009**

长期可以接入行业/组织 Compliance 规则和审批，不把特定合规系统写死在 Core Product Semantic 中。

---

# 14. Provider / Model / Tool / Integration Ecosystem

## PR-ECO-001 — Provider-neutral

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-ECO-002 — Model-neutral

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-ECO-003 — Tool/Plugin 不天然拥有 Authority

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-ADS-001**

## PR-ECO-004 — Provider Binding 可替换

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

GitHub/GitLab/CI/Artifact/Device/Deployment/IDE/Model 等通过 Binding 集成，外部 Provider 不拥有 HyAgent Core product object identity。

## PR-ECO-005 — Public Integration API / Automation Boundary

**State：CANDIDATE / STRATEGIC / ECOSYSTEM / RE-HUM-009**

长期应允许企业系统、IDE、CI、DevOps、Device Platform、Knowledge Source 与 HyAgent 通过稳定 API/Event/Plugin Boundary 集成。

## PR-ECO-006 — Custom Tool / Connector SDK-ready

**State：CANDIDATE / EXTENSION / ECOSYSTEM / RE-HUM-009**

未来可让组织扩展自有工具、Provider 和设备能力，但必须遵守 Capability/Authority/Provenance 规则。

---

# 15. Reliability / Continuity / Operations

## PR-NFR-001 — Owner Continuity

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-NFR-002 — Crash / Restart Recoverability

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

## PR-NFR-003 — Background Continuity

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

## PR-NFR-004 — Degraded Mode

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-009**

局部 Model/Provider/Search/Telemetry/Remote Executor 故障只阻塞依赖它的工作，不无条件阻断整个 Goal。

## PR-NFR-005 — Offline / Intermittent Network Mode

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

长期应支持本地工程环境在离线或间歇网络下保持可用，并在恢复后进行受控同步。

**Target Acceptance：** 离线期间 Local Project/Goal/Design/Engineering 能按可用 facts 继续；恢复连接后 shared fact 同步保留 version/provenance/authority，非冲突变化可受控合并，semantic conflict 不允许 silent overwrite，且 Local-only/private fact 不因 reconnect 被隐式提升 visibility。

## PR-NFR-006 — Partial Degradation / Recovery 可理解

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-011 + RE-OWN-002**

局部 Provider、Runner、Device、Network、Executor 或数据源故障时，产品必须明确什么被阻塞、什么仍可继续、哪些事实可能 stale、哪些工作需要重新授权或重新验证；恢复后用户能够理解恢复状态，而不是只看到模糊的“失败/同步异常”。

**Target Acceptance：** 单一支撑能力不可用时不会无条件冻结整个 Goal；Human 能知道影响范围、替代路径和恢复后需要重新完成的工作。

## PR-OPS-001 — Product Observability

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

用户和管理员能够理解 Goal/Execution/Provider/Background Runtime 的健康和异常，但 Observability 不替代正式 Evidence/Acceptance。

## PR-OPS-002 — Backup / Restore / Disaster Recovery

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

Project、Goal、Design、Decision、Knowledge metadata 等正式事实应具备适当备份、恢复和灾难恢复能力。

## PR-OPS-003 — Upgrade / Migration / Backward Compatibility

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

HyAgent 自身升级不得静默破坏 Project、Requirement、Design、Evidence、Skill/Experience 等长期资产。

---

# 16. Human Experience / Attention

## PR-UX-001 — Human Attention 是稀缺资源

**State：ACCEPTED / CORE / FOUNDATIONAL / RE-DEC-001**

## PR-UX-002 — Project / Goal-first，而不是 New Chat-first

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-003 + RE-HUM-009**

## PR-UX-003 — Goal Context 贯穿主要工作面

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

## PR-UX-004 — Multi-window / Multi-monitor / Detach

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-003**

## PR-UX-005 — Workspace 恢复

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009**

## PR-UX-006 — Role-aware View / Progressive Disclosure

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-009**

默认信息深度应由 `Project × Goal × Responsibility × Authority × current context` 决定，而不是由账号固定 Persona 决定；同一 Human 可以在不同 Goal/Work 中承担不同责任，所有 projection 仍基于同一事实模型。

**Target Acceptance：** Product Owner / Architect / Engineer / Reviewer / Capability Maintainer / Admin 只是常见 responsibility bundle；切换 responsibility 不复制 Goal/Design/Evidence；用户可按需 drill-down，但默认注意力受当前 Authority/Responsibility 保护。

## PR-UX-007 — Command / Keyboard / Automation-friendly

**State：CANDIDATE / EXTENSION / PLATFORM / RE-HUM-003**

专业用户可以通过 Command Palette、快捷键、Deep Link、脚本/API 等高效操作，不强迫所有工作走鼠标和 Chat。

## PR-UX-008 — Human Interruption 必须可解释

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-011 + RE-DEC-001**

当 HyAgent 主动打断 Human 时，必须说明发生了什么、为什么 Owner/System 不能合法自行继续、需要什么 Authority/Knowledge/Risk acceptance、影响哪个 Goal/Delivery、是否存在合法替代路径，以及暂不处理的后果。

**Target Acceptance：** 普通 Build failure、Agent retry、局部 Provider/Runner failure 或已授权 REWORK 不会被伪装成产品决策；真正需要 Human 的事项具有清晰且可验证的打断理由。

## PR-UX-009 — Human-facing Progress 以结果/场景为中心

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-011 + RE-OWN-001**

Human 默认进度必须优先表达用户场景、目标结果、Evidence、Risk/Decision 与 Delivery maturity；Task/PR/Agent/CI 状态作为工程下钻事实存在，不成为 Human 判断产品是否做成的主要代理指标。

**Target Acceptance：** Feature、Diagnosis、Migration、Product Design 等 Goal 均能以符合其工作性质的结果成熟度表达进展，而不是统一显示“任务完成百分比”。

---

# 17. Portability / Ownership / No Lock-in

## PR-PORT-001 — 用户拥有自己的工程事实

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

核心 Project/Goal/Design/Decision/Knowledge metadata 应支持导出、备份和迁移，避免被单一云服务锁死。

## PR-PORT-002 — Local / Team / Enterprise 语义连续

**State：CANDIDATE / CORE / SCALE / RE-HUM-009**

规模变化不重写核心对象和主闭环。

## PR-PORT-003 — Deployment-neutral Core Semantics

**State：CANDIDATE / STRATEGIC / SCALE / RE-HUM-009**

单机、局域网、企业私有环境、混合部署都应复用核心产品语义。

---

# 18. 长期产品成功标准

HyAgent 长期成功不能只看“代码生成量”或“Agent 调用次数”。

目标指标包括：

- Human 从 Goal 到 Acceptance 的总认知负担是否下降；
- Human 被普通失败/继续请求打断的次数是否显著减少；
- Human 能否不依赖 Task/PR/Agent 日志理解 Goal 的真实进展；
- Design 与实现偏差是否更早发现；
- Goal 跨 Session/Executor 的连续性是否可靠；
- 局部能力退化时是否仍能继续不受影响的产品工作；
- 真实 Delivery 是否更容易验收；
- 工程 Evidence 是否更可信；
- Domain/Skill/Experience 是否能跨 Goal/Project 复用；
- Local/Team/Enterprise 是否共享同一产品心智；
- Provider/Model 更换是否不破坏产品事实；
- 组织知识与工程规则是否能稳定积累，而不依赖个人记忆。

---

# 19. Non-goals

HyAgent 长期也不追求：

- 替 Human 做所有产品价值判断；
- 以无人监督为卖点；
- 让所有代码和数据必须上传云端；
- 取代所有 IDE、CI、Git Provider、Device Tool；
- 把所有工程过程压缩成一个大状态机；
- 让所有 Domain 使用同一固定 Prompt；
- 用“自动化”绕过 Authority / Review / Acceptance；
- 用 Task/PR/Agent/CI 状态替代 Goal 的产品进展；
- 因为某个支撑 Gate blocker 暂不可用而冻结所有仍可合法推进的产品工作；
- 为了实现容易而把长期产品边界锁死在当前 Slice。

---

# 20. Requirement 与 Roadmap 的分离规则

从 V2 开始：

- `CORE / STRATEGIC / EXTENSION` 表示长期产品重要性；
- `FOUNDATIONAL / PLATFORM / SCALE / ECOSYSTEM` 表示目标成熟层次；
- `Slice 0 / 1 / 2 / 3+` 只在独立 Realization Profile 中表达首次实现和成熟度；
- 一个 `STRATEGIC/SCALE` Requirement 可能当前完全未实现，但仍是正式长期产品要求；
- 一个 `CORE/FOUNDATIONAL` Requirement 也可能先只实现 Minimum，而非一次完成；
- Architecture 必须兼容 Accepted Target Requirements，即使部分功能后置实现；
- Implementation 不得用当前 Scope 反向删除长期 Requirement；
- Validation / Gate blocker 只阻塞其证明责任，不自动获得修改 Requirement Truth 或产品主线的 Authority。

---

# 21. Product Learning / Human Alignment

本节将 HyAgent 自身开发和 Human 沟通纠偏正式纳入长期产品责任。它扩展既有 `PR-REQ-003`、`PR-CAP-003/004/008`，不创建第二套 Requirement/Experience 生命周期。

## PR-LEARN-001 — 真实开发与使用持续反哺 HyAgent

**State：ACCEPTED / STRATEGIC / PLATFORM / RE-HUM-010**

HyAgent 长期必须能够从真实 Goal、Human Correction、REWORK、Failure、Success、Evidence 与 Product Acceptance 中形成受治理的 Learning Candidate，并将验证后的经验反哺 Product、Governance、Domain Capability 和 Project Practice。

**Target Acceptance：** 任一已 Accepted 的 Guard / Pattern / Failure Signature / Experience 都能追溯来源、Replay、适用范围与 Promotion Authority，并能让后续 Goal 实际使用。

## PR-LEARN-002 — Human Correction 是一级学习事件

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-010 + RE-ADS-001**

Human 明确纠正系统理解、产品方向、范围或 Acceptance 时，HyAgent 不能只修改当前文档或 Task；必须先完成当前 Goal 的 Impact Reconciliation，并判断是否触发 Failure Attribution 与 Learning Candidate。

**Target Acceptance：** 高影响 Correction 能传播到受影响 Requirement / Design / Decision / Work，并明确是否产生可复用 Candidate。

## PR-LEARN-003 — Learning 必须有作用域

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-010 + RE-ADS-001**

Learning Candidate 至少区分 `PROJECT / SCENARIO / DOMAIN / PRODUCT / GOVERNANCE / ORGANIZATION` 作用域，防止单项目特殊情况被错误提升成全局规则。

**Target Acceptance：** Promotion 前必须明确 scope、counterexample 与适用边界。

## PR-LEARN-004 — 单次成功或失败不能自动 Promotion

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-010 + RE-ADS-001**

本 Requirement 继承 `PR-CAP-003` 的 `LOCAL → CANDIDATE → ACCEPTED → DEPRECATED` 生命周期，允许 `REJECTED`；Promotion 额外要求检查 provenance、root cause、作用域、正反例、Replay、Validation 与 Review Authority。

**Target Acceptance：** 单次 self-hosting 经验默认只能形成 Candidate；没有足够验证时不会成为后续 Goal 的默认治理规则。

## PR-LEARN-005 — HyAgent 自身开发持续 Dogfooding

**State：ACCEPTED / STRATEGIC / PLATFORM / RE-HUM-010**

HyAgent 自身开发长期使用与用户项目同一套 Requirement、Design、Execution、Evidence、Review、Delivery 与 Learning 语义。

**Target Acceptance：** 本产品开发中的沟通错误、治理失败、Provider/CI 故障、用户态设计偏差可以进入 self-hosting Evidence，并形成受治理 Candidate，而不是只留在聊天或复盘文本。

## PR-ALIGN-001 — 高影响输入识别语义层与时间视界

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009 + RE-HUM-010**

Owner/HyAgent 在理解高影响 Human 输入时，应区分：

- Authority：Correction / Decision / Requirement / Preference / Example / Question；
- Semantic Layer：Vision / Target Product / Release / Architecture / Detailed Design / Task / Evidence；
- Time Horizon：Long-term Target / Current Stage / Current Task / Temporary Constraint；
- Impact Scope：Artifact / Goal / Project / Product / Governance / Domain / Organization。

这些分类默认由系统静默完成，只在真正高影响歧义时请求 Human。

**Target Acceptance：** Product-level 输入不会因为附近正在讨论当前 Slice 而自动降为当前版本 Requirement；明确的 current task 也不会被自动扩展成长期产品重构。

## PR-ALIGN-002 — Target Product 与 Realization 有显式 Guard

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-009 + RE-HUM-010**

Requirement / Product / Architecture Gate 前必须验证：长期目标是否被当前实现顺序、当前技术能力、现有代码或当前 Provider 污染，同时检查是否把长期考虑错误扩张到明确 bounded task。

**Target Acceptance：** Gate 能在提交 Human 前发现“当前不做 → 长期不需要”“当前难做 → Requirement 降级”“长期目标 → 当前 Task 必须全部实现”等错误推导，并进入 REWORK。

Product Learning 的目标不是“自动修改自己”，而是让真实工程实践形成**受治理、可验证、可淘汰、可复用**的学习资产。

---

# 22. Role Journey-derived Target Requirements

本节来自 `role-journey-review-v1.md` 的六角色日常使用 Review。Supporting Review 不拥有 Product Authority；以下稳定行为进入主 PRD 后，才成为长期 Target Product Candidate。

## PR-PROJ-007 — Low-burden Project Onboarding / Usable Project Baseline

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-011**

Project Onboarding 必须以自动发现和最小 Human 确认为默认：Human 不重新填写机器可发现的 Repository、Docs、Build/Test、CI、Runtime/Device 等事实，只处理高影响 Unknown、Conflict 与 Security/Egress Boundary。

**Target Acceptance：** Onboarding 完成不是“表单提交成功”，而是形成可工作的 `Usable Project Baseline`：Project 身份、主要 source/docs/build-test/environment/device/policy 已发现或明确 unknown，provenance/confidence/conflict 可见，安全边界已建立，并可开始真实 Goal。

## PR-REQ-004 — Goal Intake Synthesis-first

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-011**

Human 可以用自然语言、附件、截图、Issue、现场现象等直接表达真实 Goal；HyAgent 必须先综合 Current Understanding，仅针对会改变价值/范围/风险/Acceptance 的高影响 Unknown 请求补充，再形成 Design / Solution Path 和 Work。

**Target Acceptance：** 默认流程是 `Raw Intent/Evidence → Current Understanding → high-impact unknown/conflict only → Design/Solution Path → Work`，而不是 `Prompt → Task list → Agents start`。

## PR-DES-004 — Design Impact Lens

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-011**

Design 发生变化时，产品必须把语义影响投影为可理解链路，而不是让技术负责人从全文 diff、PR 或聊天中自行推断。

**Target Acceptance：** 至少能够从 Design Change 追溯到 impacted Requirement、Scenario/Object/Rule、Decision、Compatibility、Work/Validation、Acceptance/Delivery，并明确 superseded fact 与 unresolved unknown。

## PR-ENG-009 — Human Takeover Work Package

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-011**

Human Engineer 接管某个工程工作时，HyAgent 必须提供 bounded Work Package，而不是仅打开终端、仓库或交付聊天历史。

**Target Acceptance：** Takeover Package 至少表达 why now、parent Goal、expected result、relevant Design、Scope/Non-goals、Allowed/Forbidden actions、target/environment、required Validation/Evidence、Stop/Escalation condition、previous attempts 与 Owner return path；Human 产生的修改/观察/Evidence 回到同一 Work/Execution/Evidence 链，Owner 仍负责 Goal。

## PR-VER-006 — Authority-aware Review Package

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-011**

Product Acceptance、Technical Review、Security Approval、Compliance Approval 等不同 Authority 应共享同一底层 facts/Evidence，但默认 Review Package 必须按请求的 Authority 裁剪。

**Target Acceptance：** Reviewer 首先能看到 why me、review target、requested authority、scope、Evidence、known deviation、impact、allowed conclusions、validity/expiry 与 downstream effect，不要求重走完整工程历史。

## PR-CAP-009 — Capability Candidate Inbox / Promotion Queue

**State：CANDIDATE / STRATEGIC / PLATFORM / RE-HUM-011**

Capability Maintainer 需要专业的 Candidate Inbox / Promotion Queue；普通 Goal 用户只需知道本次是否产生可复用 Candidate，不承担 Promotion 治理负担。

**Target Acceptance：** Candidate 可追溯 source Goal、provenance、root cause、proposed scope、counterexample、replay matrix、validation、compatibility、target package/version、Promotion Authority 与后续 adoption/deprecation signal。

## PR-SEC-007 — Fact Visibility / Ownership 可理解

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-011**

Local / Team / Enterprise 中重要 Fact/Evidence 的可见性、归属和 source of truth 必须可理解，不能用“团队模式”隐含所有内容上传共享。

**Target Acceptance：** 用户至少能区分 `Project Shared / Local-only / Private / Organization-controlled / External/provider-owned`，并理解谁可读、谁可写、同步/导出边界和当前 freshness/provenance。

## PR-SEC-008 — Policy Explainability

**State：CANDIDATE / CORE / PLATFORM / RE-HUM-011**

当 Action、Provider、Data Egress、Model Context、Deployment、Evidence Storage 等受 Policy 限制时，产品必须解释限制而不是只返回“禁止”。

**Target Acceptance：** 说明 Policy 来源层级、当前动作为何不允许、实际受影响 Work/Fact、合法 fallback、exception/approval 是否可用、谁拥有 Authority；局部 Policy block 不自动扩大成整个 Project/Goal failure。

## PR-UX-010 — Goal Cognitive Resume / Since-last-visit

**State：CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-011**

Workspace 恢复不仅要恢复窗口位置，还必须帮助 Human 恢复持续数天/数周 Goal 的产品认知。

**Target Acceptance：** 用户重新进入 Goal 时能看到自上次查看后的 meaningful change digest，包括重要 Evidence/Correction、Current Understanding、Design Baseline、关键 Validation、Risk/Decision、blocker、Delivery readiness 与 Background/Recovery 变化；不得退化为 Timeline/Agent log 全量摘要。

这些新 Requirement 与既有能力关系：

- Background continuity / recovery 继续由 `PR-FORM-004`、`PR-NFR-001..006` 承担；
- Multi-window / multi-monitor 继续由 `PR-FORM-003`、`PR-UX-004..007` 承担；
- Local / Team / Enterprise 语义连续继续由 `PR-LTE-*`、`PR-PORT-002/003` 承担；
- Scenario-first Progress / Goal Type 继续由 `PR-GOAL-007/008`、`PR-UX-009` 承担；
- Human Interruption explainability 继续由 `PR-UX-008` 承担。

因此 Role Journey Review 没有通过重复造 Requirement 扩张产品模型。

---

# 23. Coverage Review Reconciliation

`target-requirements-coverage-review-v1.md` 对完整长期 Requirement 范围进行了 User Jobs / Journey / Exception / Local-Team-Enterprise / Capability / Acceptance 覆盖检查。

本轮新增两个稳定 Target Requirement：

1. `PR-FORM-006` — Desktop First-run / Environment Readiness；
2. `PR-GOAL-009` — Human-visible Goal Priority / Commitment / Focus。

同时只深化、不新增 ID 的已有 Requirement：

- `PR-DEC-002` — Decision validity / revisit / supersession；
- `PR-COLLAB-001` + `PR-NFR-005` — shared fact sync / conflict reconciliation；
- `PR-CAP-001` — capability applied in real Goal；
- `PR-UX-006` — responsibility-aware / authority-aware projection。

Search/Command、Multi-window、Background/Recovery、Review/Audit、Delivery/Acceptance、Backup/Migration、Integration API 等已确认由现有 Requirement 足够覆盖，不重复造 ID。

---

# 24. 当前 Gate

本 V2 当前仍是 `CANDIDATE / REWORK`，产品主线继续是 Requirements Analysis / Product Design，而不是等待支撑性 Machine Gate。

已完成：

1. Target Product Model 与 Realization Roadmap 分离；
2. Long-term Requirement Registry V2；
3. Target Requirement ↔ Product Design V3 ↔ Realization Profile traceability；
4. Local / Team / Enterprise / Professional Capability / Distributed Engineering Reference Cases；
5. Product Learning / Human Alignment Requirement 收敛回主 PRD；
6. Product Learning / Human Alignment Product Design 收敛回主 Product Design V3；
7. Registry / Mapping / Validator 恢复单一 canonical main source；
8. Human Alignment Guard 五类 semantic replay；
9. Requirement/Product duplicate semantics、provenance、traceability Review；
10. Main Baseline Physical Consolidation：PASS；
11. `RE-HUM-011` 已进入 Evidence Ledger，明确 support work 不拥有 Product Mainline Authority；
12. Huayan Feature / HyRemoteView Diagnosis / HyAgent Self-hosting 三类 replay 已验证 Goal Operating View、Goal Type-aware Projection、Human Interruption Explainability、Scenario-first Progress、Partial Degradation / Recovery；
13. `PR-GOAL-007/008`、`PR-UX-008/009`、`PR-NFR-006` 已作为长期 Candidate Requirement 收敛进主 PRD；
14. 六类 Role Journey Review 已深化为真实 User Operating Model；
15. RJ-G01..RJ-G09 已完成 Gap reconciliation，其中 9 项稳定缺口回收为 `PR-PROJ-007`、`PR-REQ-004`、`PR-DES-004`、`PR-ENG-009`、`PR-VER-006`、`PR-CAP-009`、`PR-SEC-007/008`、`PR-UX-010`；
16. Background/Recovery、Multi-window、LTE continuity 已确认由既有 Requirement 覆盖，没有重复扩张 Requirement；
17. Role Journey reconciliation Owner Semantic Review V4：PASS；
18. Supporting Journey 旧 `PASS CANDIDATE` / Resume judgement drift 已清理；
19. 130 条 Requirement Coverage Review 已完成第一轮，并新增 `PR-FORM-006`、`PR-GOAL-009`，Requirement 总数进入 132；
20. `PR-DEC-002`、`PR-COLLAB-001`、`PR-NFR-005`、`PR-CAP-001`、`PR-UX-006` 已按 coverage gap 深化，不新建平行对象。

当前继续推进的 Product Mainline：

1. 将 `PR-FORM-006`、`PR-GOAL-009` 及 4 类 deepen behavior 收敛进 Product Design V3；
2. 更新 Registry 130→132 与 Traceability；
3. 对 First-run / Goal Priority / shared fact conflict / Decision validity / Capability-in-Goal 做跨角色与 Local/Team/Enterprise replay；
4. 对完整 Product Design V3 做 final pre-Human semantic review；
5. 继续抽查 Supporting Product Detail 的 Browser-first / Slice-centric / Task-centric / stale Gate Authority drift；
6. Product Model 与真实使用方式均收敛后，再判断是否达到 Human Long-term Product Review Candidate。

并行但不抢主线：GitHub Actions deterministic validation / Product Learning Promotion。它们可以阻塞最终 Gate Evidence，但不能冻结仍可继续的 Requirements / Product Design 工作。

Internal Architecture、Technology Selection、Detailed Design、Implementation WBS 在 Human Product Gate 前继续 HOLD。