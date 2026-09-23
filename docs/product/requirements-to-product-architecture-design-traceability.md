# HyAgent 需求—产品—架构—设计端到端事实追溯矩阵

> 状态：**REWORK / TRACEABILITY CANDIDATE**  
> 上游：`hyagent-product-requirements-v1.md`  
> 当前产品设计：`hyagent-product-design-v2.md`  
> ADS 复盘：`ads-governance-review-requirements-product-v1.md`  
> Internal Architecture：**HOLD**  
> Technical Detailed Design：**HOLD**  
> 关联：#82

---

## 1. 目的

本文建立 HyAgent 的正式目标事实链：

`Requirement Evidence → Product Requirement → Product Design → Technical Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

当前 ADS 复盘发现：L1→L2 及 downstream obligation 映射已形成，但 L0 `Requirement Evidence → Product Requirement` 的 exact provenance 还未闭合，同时缺少 baseline/version binding 与 deterministic stale detection。

因此本文当前是有效 Candidate Traceability Artifact，但不是已经通过的完整端到端 Traceability Baseline。

它解决并继续完善四个问题：

1. 每一个产品能力为什么存在；
2. 每一个产品设计对应哪条正式需求；
3. 后续技术架构和详细设计必须满足什么，而不是凭技术偏好自由生长；
4. Human 新需求进入后，能够判断它影响哪些产品、架构、设计和实现事实。

本文不是技术架构本身。

当前 Architecture / Technical Detailed Design 仍处于 HOLD，因此相应列只记录**必须满足的下游义务**和已有 Candidate 参考，不把任何未通过架构伪装成 Accepted Fact。

---

## 2. 事实层级与 Authority

| Level | 正式对象 | Authority / 当前主文件 | 当前状态 |
| --- | --- | --- | --- |
| L0 | Requirement Evidence | Human 输入、Project Facts、Accepted Decisions、真实 Observation；后续落 `Requirement Evidence Ledger` | **REWORK：exact provenance 待闭合** |
| L1 | Product Requirements | `hyagent-product-requirements-v1.md` | CANDIDATE / REWORK |
| L2 | Product Design | `hyagent-product-design-v2.md` | CANDIDATE / blocked by L1 REWORK |
| L2.5 | Product/UX Detailed Design | Desktop/Workbench/Onboarding/Workspace 等专项文档 | SUPPORTING / CANDIDATE |
| L3 | Internal Technical Architecture | 后续 Architecture Baseline | HOLD |
| L4 | Technical Detailed Design | 后续 subsystem/interface/data/runtime design | HOLD |
| L5 | Implementation | source/config/runtime/device | HOLD |
| L6 | Validation / Evidence | build/test/device/demo/evidence | 仅已有产品原型/历史验证，不代表实现完成 |
| L7 | Acceptance | Engineering Acceptance / Human Product Acceptance | HOLD |

### 2.1 核心规则

- 下游不能静默改写上游；
- 一个 Architecture Boundary 如果找不到上游 Requirement，默认不进入核心架构；
- 一个 P0 Requirement 如果没有 Product Design 映射，Product Design Gate 不得 PASS；
- 一个 P0 Requirement 如果未来没有 Architecture / Detailed Design / Validation 映射，Release Gate 不得 PASS；
- Candidate 不能覆盖 Accepted；
- 宣传片、原型、Chat、Issue 评论只能提供 Evidence / Validation，不拥有独立产品定义权；
- `MAPPED != VALIDATED != ACCEPTED`；
- current mapping 必须绑定明确 baseline/version，后续 Requirement 更新时必须能够发现 stale mapping。

---

## 3. 状态标记

| 标记 | 含义 |
| --- | --- |
| `MAPPED` | 已有当前层语义映射；不等于 Validation/Acceptance |
| `CANDIDATE` | 已有候选设计，但未通过对应 Gate |
| `HOLD` | 当前阶段明确不设计/不冻结 |
| `TBD` | 后续必须补齐 |
| `N/A` | 该层不需要单独对象 |
| `SUPERSEDED` | 已被当前事实替代 |

---

# 第一部分：战略与产品形态追溯

## 4. 产品目标

| Requirement | Product Design V2 | Architecture Obligation（当前 HOLD） | Detailed Design Target | 当前一致性 |
| --- | --- | --- | --- | --- |
| PR-G-001 从真实 Goal 开始 | 产品定义、用户心智、Goal 创建、Requirement & Design | 必须支持 Goal-first，而不是 Task/Session-first 的事实与运行模型 | Goal Create / Goal Workspace | MAPPED |
| PR-G-002 持续对完整工程结果负责 | 主闭环、Owner、Engineering、Delivery | 必须有可恢复 Goal Stewardship / Owner Continuity | Goal lifecycle / owner handoff / review flow | MAPPED；Architecture HOLD |
| PR-G-003 Human 退出普通调度 | Human/Owner/Executor、REWORK、Decision | 普通 retry/rework 不依赖 Human trigger；责任可机器解析 | Background work / REWORK / Notification | MAPPED |
| PR-G-004 真实结果作为完成中心 | Delivery / Acceptance | Delivery 必须引用真实 runtime/device/product evidence | Delivery Workbench | MAPPED |

## 5. 产品形态

| Requirement | Product Design V2 | Architecture Obligation（当前 HOLD） | Product/Technical Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-FORM-001 Desktop-first | Desktop-first 产品形态 | Desktop 是正式 client boundary；不得以 browser limitation 定义 core | `hyagent-desktop-product-design-v1.md`、Workbench V2 | MAPPED / Product detail CANDIDATE |
| PR-FORM-002 Chat 辅助 | Chat 边界 | Chat transport 与 canonical facts 分离 | Assistant Panel / chat interaction | MAPPED |
| PR-FORM-003 Local 不依赖中央 Server | Local 模式 | Local canonical facts、execution、recovery 不能依赖 central control plane | Local runtime design TBD | MAPPED / Architecture HOLD |
| PR-FORM-004 前台关闭责任继续 | Background Continuity | UI lifecycle 与 durable work/runtime lifecycle 分离 | background runtime / tray / recovery TBD | MAPPED / Architecture HOLD |
| PR-FORM-005 Team/Enterprise 同一 Desktop 心智 | Local/Team/Enterprise | Shared service 是 extension，不改变 core semantic | Team sync / identity / remote runtime TBD | MAPPED / P1 |
| PR-FORM-006 桌面原生能力 | Desktop workbench | 必须开放 filesystem/toolchain/device/native integration boundary | Workbench / multi-window / engineering panel | MAPPED |

---

# 第二部分：Project / Goal / Requirement / Design 追溯

## 6. Project

| Requirement | Product Design V2 对应 | Architecture Obligation（HOLD） | Detailed Design / Evidence | 状态 |
| --- | --- | --- | --- | --- |
| PR-PROJ-001 Project 长期环境 | Project、Project Intelligence | durable project identity + fact model + freshness/provenance | Project Workspace / Onboarding | MAPPED |
| PR-PROJ-002 Project ≠ Repository | Project / Engineering environment | multi-repo/device/runtime target model | Onboarding / Project workspace | MAPPED |
| PR-PROJ-003 自动发现优先 | Project Onboarding | discovery/readback capability 与 Human confirmation 分离 | `project-onboarding-user-experience.md` | MAPPED |
| PR-PROJ-004 Project Facts 可修正/失效 | Project Intelligence | fact version/currentness/freshness/supersession | Project facts inspector TBD | MAPPED / Architecture HOLD |
| PR-PROJ-005 本地敏感边界 | Security / Local | data classification / egress policy / local reference | onboarding security step / policy UX | MAPPED |

## 7. Goal

| Requirement | Product Design V2 对应 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-GOAL-001 Goal 顶层对象 | Goal Workspace、Object model | stable Goal identity independent of Task/Execution/provider | Goal workspace | MAPPED |
| PR-GOAL-002 保留原始 Intent | Requirement Evidence / Goal | immutable/traceable source evidence reference | Requirement evidence panel | MAPPED |
| PR-GOAL-003 跨 Session 持续 | Owner continuity / Background | durable facts + recovery checkpoint | restore behavior / background runtime TBD | MAPPED |
| PR-GOAL-004 Feature + Diagnosis | Reference Cases | execution model must support change-oriented and observation-oriented work | Huayan / HyRemoteView walkthroughs | MAPPED / validated at product level |

## 8. Requirement Evidence 与理解

| Requirement | Product Design V2 对应 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-REQ-001 Conversation 是 Evidence | Requirement & Design | conversation storage/transport cannot be sole canonical design state | Requirement Evidence view | MAPPED |
| PR-REQ-002 Current Understanding 可见 | Goal / Design Workbench | current synthesized understanding must be durable/projectable | understanding panel | MAPPED |
| PR-REQ-003 整体综合而非补丁 | Impact Reconciliation | change impact graph / affected facts mechanism required | Design change UX | MAPPED |
| PR-REQ-004 事实/推断/Assumption/Unknown 区分 | Requirement & Design | provenance/confidence/source type | facts/unknowns inspector | MAPPED |
| PR-REQ-005 Human Correction 优先 | Impact Reconciliation | authority/supersession rule | correction flow | MAPPED |

## 9. Design

| Requirement | Product Design V2 对应 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-DES-001 Current Design Baseline | Requirement & Design | versioned current baseline identity | design workbench | MAPPED |
| PR-DES-002 Candidate/Accepted/Superseded | Design lifecycle | explicit lifecycle/supersession | design version UX | MAPPED |
| PR-DES-003 原需求/理解/设计/交付对照 | Goal/Design/Delivery | stable refs among facts | compare view | MAPPED |
| PR-DES-004 Workbench/Document 同源 | Design workspace | one semantic source / multiple representations | export/render detail TBD | MAPPED / P1 |
| PR-DES-005 下游基于 Design | Engineering / Review / Delivery | baseline refs on work/review/delivery | product detail TBD | MAPPED |

---

# 第三部分：责任与 Engineering 追溯

## 10. Roles

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-ROLE-001 Human 责任 | Roles / Decision / Acceptance | Human authority source / product acceptance boundary | Human workspace | MAPPED |
| PR-ROLE-002 HyAgent Owner | Owner capability | Goal stewardship / owner continuity | owner workspace/behavior | MAPPED |
| PR-ROLE-003 Owner≠Agent/Session | Owner continuity | responsibility identity separated from runtime instance | handoff/restore TBD | MAPPED |
| PR-ROLE-004 Executor bounded | Engineering | authorization/action boundary | execution detail TBD | MAPPED |
| PR-ROLE-005 Human Owner takeover | Roles | owner assignment/handoff extensible | takeover UX P1 | MAPPED / P1 |

## 11. Engineering

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-ENG-001 Task ≠ Execution | Engineering object model | separate identity/lifecycle | engineering detail TBD | MAPPED |
| PR-ENG-002 Goal ≠ Task set | Goal/Engineering Acceptance | goal review independent from task closure | review/delivery | MAPPED |
| PR-ENG-003 bounded execution | Engineering governance | action target/scope/validation/evidence/stop contract | execution contract TBD | MAPPED |
| PR-ENG-004 多 Executor | Executor model | capability/authority separate from executor runtime | executor adapter TBD | MAPPED |
| PR-ENG-005 工程工具一等集成 | Engineering Panel | local tool/device/build observation/action boundary | Desktop engineering panel | MAPPED |
| PR-ENG-006 普通失败内部闭环 | REWORK | retry/rework owner loop | REWORK interaction | MAPPED |
| PR-ENG-007 人工/IDE 接管 | Engineering | handoff + evidence recapture | Open in IDE / takeover P1 | MAPPED / P1 |

## 12. Validation / Evidence / Review

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-VER-001 Result≠Acceptance | Review / Acceptance | result lifecycle separate | review workflow | MAPPED |
| PR-VER-002 Machine≠Semantic PASS | Validation/Review | deterministic validation + semantic owner review | validator/review TBD | MAPPED |
| PR-VER-003 Evidence provenance | Evidence | evidence identity/source/integrity/availability | evidence model TBD | MAPPED |
| PR-VER-004 Review Gate stable | Review | PASS/REWORK/HUMAN_DECISION | review UX | MAPPED |
| PR-VER-005 REWORK actionable | REWORK | rework contract | rework UX | MAPPED |

---

# 第四部分：Decision / Delivery 追溯

## 13. Decision

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-DEC-001 Decision 稀缺 | Decision | decision admission / interruption policy | Decision Center | MAPPED |
| PR-DEC-002 完整上下文 | Decision | decision object refs/options/evidence/recommendation | Decision detail | MAPPED |
| PR-DEC-003 回到原 Goal | Goal/Decision | impact reconcile + resume responsibility | Decision close flow | MAPPED |

## 14. Delivery / Acceptance

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-DEL-001 Delivery 完整视图 | Delivery | aggregate refs / no second truth | Delivery workbench | MAPPED |
| PR-DEL-002 真实结果优先 | Delivery | preview/runtime/device/evidence binding | delivery preview | MAPPED |
| PR-DEL-003 对照 Goal | Delivery | requirement/design/scenario/evidence refs | acceptance checklist | MAPPED |
| PR-DEL-004 两层 Acceptance | Acceptance | engineering vs human authority/state | acceptance flow | MAPPED |
| PR-DEL-005 Reject 分类回退 | Reject/Impact reconcile | typed reject + affected lifecycle | reject UX | MAPPED |

---

# 第五部分：Professional Capability / Desktop / Deployment 追溯

## 15. Professional Capability

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-CAP-001 Domain×Scenario×Project×Work | Professional Capability | capability resolver + context selection | capability inspector TBD | MAPPED / P1 |
| PR-CAP-002 Skill ≠ Prompt | Skill model | versioned capability contract | skill detail TBD | MAPPED / P1 |
| PR-CAP-003 Experience 需 Promotion | Experience lifecycle | candidate/review/promotion governance | experience review TBD | MAPPED / P1 |
| PR-CAP-004 Failure Signature | Knowledge/Experience | reusable failure identity/applicability | diagnosis helper TBD | MAPPED / P1 |
| PR-CAP-005 专业能力不污染 Core | ADS/Capability boundary | extensibility boundary | technical detailed design HOLD | MAPPED |

## 16. Desktop UX

| Requirement | Product Design V2 | Product Detailed Design | Architecture Obligation | 状态 |
| --- | --- | --- | --- | --- |
| PR-UX-001 Home 聚焦 Human Attention | Home | Desktop Home prototype | projection/notification facts | MAPPED |
| PR-UX-002 不从 New Chat 开始 | Home / Goal | Workbench V2 | N/A | MAPPED |
| PR-UX-003 Goal Context 贯穿工作面 | Desktop Workspace | Workbench V2 | consistent current-goal context | MAPPED |
| PR-UX-004 多窗口/多屏 | Desktop | motion/prototype candidate | shared local projection/context | CANDIDATE / P1 |
| PR-UX-005 Workspace 恢复 | Background Continuity | Desktop product design | durable workspace/project/goal state | MAPPED / Architecture HOLD |

## 17. Local / Team / Enterprise

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-LTE-001 Local 完整闭环 | Local product form | all P0 facts/execution recoverable locally | Local runtime detailed design TBD | MAPPED |
| PR-LTE-002 本地源码不出网 | Security/Local | egress/data policy + local tool execution | policy UX / runtime boundary TBD | MAPPED |
| PR-LTE-003 Team 共享语义不强制共享资产 | Team | shared semantic facts + local source binding | Team sync TBD | MAPPED / P1 |
| PR-LTE-004 Team 不让 Human 搬消息 | Team/Owner | shared responsibility/work/evidence routing | collaboration UX TBD | MAPPED / P1 |
| PR-LTE-005 Enterprise 不改 Core | Enterprise | identity/policy/HA as extensions | enterprise detail TBD | MAPPED / P1/P2 |

---

# 第六部分：非功能需求追溯

## 18. Continuity / Recoverability

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | 验证目标 |
| --- | --- | --- | --- |
| PR-NFR-001 Owner Continuity | Owner Continuity | durable stewardship facts + runtime-independent responsibility | 切换 Model/Session 后继续同 Goal |
| PR-NFR-002 Crash/Restart Recovery | Background Continuity | persistent canonical facts + recoverable runtime | Desktop/runtime 重启恢复 |
| PR-NFR-003 Background Continuity | Desktop/Local | frontend lifecycle separate from long-running work | 关闭主窗口后已授权 Work 继续 |

## 19. Trust / Security / Privacy

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | 验证目标 |
| --- | --- | --- | --- |
| PR-NFR-004 Authority ≠ Capability | ADS Heritage / Roles | principal/authority/policy separate from tool capability | 有 token 但无 authority 时 mutation 被拒绝 |
| PR-NFR-005 敏感数据最小外发 | Security | egress classification / local-only context | source/secret 不出网场景 |
| PR-NFR-006 高风险 ambiguity fail-closed | Governance | stale/target/authority guard | 模糊 authority 不执行 destructive action |
| PR-NFR-007 局部故障 Degraded Mode | Failure/Local | dependency-scoped failure handling | optional provider down 不阻塞 unrelated work |

## 20. Traceability / Explainability

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | 验证目标 |
| --- | --- | --- | --- |
| PR-NFR-008 事实可追溯 | Project/Requirement/Evidence | provenance/currentness/version | 任一高影响事实可回溯来源 |
| PR-NFR-009 需求到交付追溯 | 本文件 + V2 | stable cross-layer identity/reference | P0 requirement 有完整链 |
| PR-NFR-010 不依赖 chain-of-thought | Owner Continuity | durable explicit facts | 新 Owner 不读取私有 CoT 仍可接管 |

## 21. Human Attention

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | 验证目标 |
| --- | --- | --- | --- |
| PR-NFR-011 Human Attention 稀缺 | Decision/REWORK | interruption policy / decision admission | 普通失败不找 Human |
| PR-NFR-012 默认看场景不是 Task | Goal/Delivery | scenario projection independent from work count | Human 可不看 Task 理解进度 |
| PR-NFR-013 专业用户可下钻 | Engineering Panel | raw engineering observation/evidence accessible | 可从场景下钻到 logs/evidence |

## 22. Portability / Extensibility

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | 验证目标 |
| --- | --- | --- | --- |
| PR-NFR-014 Provider-neutral | ADS/Integration boundary | provider binding separated from core semantic | 替换 Git provider 不改 Goal semantic |
| PR-NFR-015 Model-neutral | Owner/Model boundary | model runtime separated from authority/facts | 换模型继续 same Goal |
| PR-NFR-016 Local→Team→Enterprise 连续 | Product form | scale/deployment changes do not redefine core | Team 扩展不重写 Goal/Acceptance |

---

# 第七部分：Product Detailed Design 当前事实

## 23. 已存在、但不拥有上位定义权的产品详细设计

下列文档可以作为 L2.5 产品/UX Detailed Design 使用，但都必须服从 PRD + Product Design V2：

| 文档 | 当前作用 | 状态 |
| --- | --- | --- |
| `hyagent-desktop-product-design-v1.md` | Desktop 工作台详细产品行为 | SUPPORTING / CANDIDATE |
| `hyagent-desktop-workbench-v2.md` | 主窗口/工作面交互模型 | SUPPORTING / CANDIDATE |
| `workspace-page-blueprint-v1.md` | 页面/工作面蓝图 | SUPPORTING / CANDIDATE |
| `project-onboarding-user-experience.md` | Onboarding | SUPPORTING |
| `requirement-and-design-workspace.md` | Requirement & Design | SUPPORTING |
| `delivery-and-human-acceptance.md` | Delivery / Acceptance | SUPPORTING |
| `hyagent-desktop-motion-prototype-v1.md` | Motion/continuity 验证 | VALIDATION / CANDIDATE |
| Huayan / HyRemoteView Desktop Walkthrough | Reference Case | VALIDATION EVIDENCE |

这些文档中的任何内容如果与 V2 或 PRD 冲突，必须整改，不允许形成并列事实。

---

# 第八部分：Internal Architecture 当前状态

## 24. 为什么 Architecture 仍是 HOLD

此前已经形成一些 target-first Architecture Candidate 文档，但 Human 后续明确要求先把“用户到底怎么用”与 Desktop-first 产品形态确定，再讨论内部技术架构。

因此当前处理规则：

- 现有 `docs/architecture/*` 只作为 **CANDIDATE / RESEARCH INPUT**；
- 不把其中的模块、Runtime、Store、Claim/Lease、服务边界视为正式事实；
- 后续 Architecture 必须逐条消费 PRD Requirement；
- Architecture Review 必须能证明所有 P0 Requirement 被覆盖；
- 如果 Architecture 需要修改 PRD/Product Design，必须回到 Human Decision / Impact Reconciliation。

### 24.1 后续 Architecture 至少必须建立的映射 ID

建议后续 Architecture 使用独立 ID，例如：

- `AR-GOAL-*` Goal stewardship / continuity；
- `AR-FACT-*` canonical/external facts / provenance；
- `AR-EXEC-*` execution/action/target；
- `AR-GOV-*` authority/policy/review/acceptance；
- `AR-LOCAL-*` local runtime/background/recovery；
- `AR-INT-*` provider/tool/device/model integration；
- `AR-CAP-*` professional capability/context；
- `AR-TEAM-*` shared service/team/enterprise；
- `AR-SEC-*` trust/security/egress。

每个 `AR-*` 必须列出 `satisfies: [PR-...]`。

---

# 第九部分：Technical Detailed Design 规则

## 25. Detailed Design 不得先于 Architecture 偷跑

Technical Detailed Design 后续至少覆盖：

- Desktop ↔ Local Background Runtime contract；
- canonical fact/data model；
- owner continuity/handoff；
- Project Fact discovery/freshness；
- Requirement/Design versioning；
- Work/Action/Execution contract；
- executor/tool/provider binding；
- mutation isolation/concurrency；
- Evidence storage/reference/provenance；
- Review/REWORK/Decision/Acceptance state handling；
- notification/background/task recovery；
- local security/credential/egress；
- Team shared sync；
- plugin/skill/capability packaging；
- error/degraded mode。

每份 Technical Detailed Design 必须包含：

```text
Upstream Requirements: PR-...
Upstream Architecture: AR-...
Product Scenarios: ...
Design Decisions: ...
Failure Modes: ...
Validation Plan: ...
Evidence Required: ...
```

没有这些字段的技术设计不进入正式基线。

---

# 第十部分：实施与验证闭环

## 26. Implementation Work 的追溯要求

后续每个实现 Epic/Task 至少要能解析：

`Requirement → Product Design → Architecture → Detailed Design → Work → Validation`

不是要求每个小 commit 重复写完整链，但 Goal/Epic/Task 层必须有稳定 reference。

例如：

```text
PR-GOAL-003
  ↓
Product Design V2 / Owner Continuity
  ↓
AR-GOAL-002 Durable Stewardship
  ↓
DD-RUNTIME-004 Restore Checkpoint
  ↓
TASK-123 Implement restore
  ↓
TEST-88 Restart during active Goal
  ↓
EVIDENCE-77 restart trace + UI recovery
```

当前 `AR-* / DD-* / TASK-*` 仅为格式示例，不代表已有事实。

---

# 第十一部分：变更影响协调

## 27. Human 新需求进入后的固定检查

任何新 Requirement Evidence 到来时，负责人必须回答：

1. 是否形成新的 PRD Requirement？
2. 是否修改/废弃已有 Requirement？
3. 哪些 Product Design 受影响？
4. 哪些 Product Detailed Design 受影响？
5. 哪些 Architecture obligation / Accepted Architecture 受影响？
6. 哪些 Technical Detailed Design 受影响？
7. 哪些 active Work / Execution 需要停止、重做或继续？
8. 哪些 Validation / Acceptance 需要重新执行？

这就是跨层 Impact Reconciliation。

不允许只修改最下游代码后说“需求已经支持”。

---

# 第十二部分：当前 Gate

## 28. Requirements-to-Product Gate

ADS 复盘后的顶层结论：

> **REWORK**

当前已完成语义映射，但尚未完成：

- L0 Requirement Evidence exact provenance；
- 每条 P0 Requirement status/lifecycle/acceptance contract；
- canonical priority normalization；
- baseline/version binding；
- stale mapping detection；
- deterministic coverage validator。

Required REWORK：

- `ads-governance-review-requirements-product-v1.md`

在 Owner Review `PASS` 前：

`L1 Product Requirements = CANDIDATE / REWORK`  
`L2 Product Design V2 = CANDIDATE / BLOCKED`  
`L2.5 Product Detailed Design = SUPPORTING / CANDIDATE`  
`L3 Internal Architecture = HOLD`  
`L4 Technical Detailed Design = HOLD`  
`L5 Implementation WBS = HOLD`
