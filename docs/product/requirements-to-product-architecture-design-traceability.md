# HyAgent 需求—产品—架构—设计端到端事实追溯矩阵

> 状态：**ACTIVE TRACEABILITY BASELINE / PRODUCT REQUIREMENTS HUMAN REVIEW CANDIDATE**  
> 上游：`hyagent-product-requirements-v1.md`  
> 当前产品设计：`hyagent-product-design-v2.md`  
> Internal Architecture：**HOLD**  
> Technical Detailed Design：**HOLD**  
> 关联：#82

---

## 1. 目的

本文建立 HyAgent 的正式事实链：

`Requirement Evidence → Product Requirement → Product Design → Technical Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

它解决四个问题：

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
| L0 | Requirement Evidence | Human 输入、Project Facts、Accepted Decisions、真实 Observation | 持续进入 |
| L1 | Product Requirements | `hyagent-product-requirements-v1.md` | HUMAN REVIEW CANDIDATE |
| L2 | Product Design | `hyagent-product-design-v2.md` | HUMAN REVIEW CANDIDATE |
| L2.5 | Product/UX Detailed Design | Desktop/Workbench/Onboarding/Workspace 等专项文档 | SUPPORTING / CANDIDATE |
| L3 | Internal Technical Architecture | 后续 Architecture Baseline | HOLD |
| L4 | Technical Detailed Design | 后续 subsystem/interface/data/runtime design | HOLD |
| L5 | Implementation | source/config/runtime/device | HOLD |
| L6 | Validation / Evidence | build/test/device/demo/evidence | 仅已有产品原型/历史验证，不代表实现完成 |
| L7 | Acceptance | Engineering Acceptance / Human Product Acceptance | 产品需求与设计待 Human Review |

### 2.1 核心规则

- 下游不能静默改写上游；
- 一个 Architecture Boundary 如果找不到上游 Requirement，默认不进入核心架构；
- 一个 P0 Requirement 如果没有 Product Design 映射，Product Design Gate 不得 PASS；
- 一个 P0 Requirement 如果未来没有 Architecture / Detailed Design / Validation 映射，Release Gate 不得 PASS；
- Candidate 不能覆盖 Accepted；
- 宣传片、原型、Chat、Issue 评论只能提供 Evidence / Validation，不拥有独立产品定义权。

---

## 3. 状态标记

| 标记 | 含义 |
| --- | --- |
| `MAPPED` | 已有当前层正式映射 |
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
| PR-REQ-004 区分事实/推断/Assumption/Unknown | Requirement model | provenance/type/authority metadata | fact badges / assumption/unknown UX | MAPPED |
| PR-REQ-005 Human Correction 优先 | Impact Reconciliation | supersession + authority precedence | correction / design diff | MAPPED |

## 9. Design Baseline

| Requirement | Product Design V2 对应 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-DES-001 Current Design Baseline | Requirement & Design / Goal | versioned design fact with current pointer | Design Workbench | MAPPED |
| PR-DES-002 Candidate/Accepted/Superseded | Design lifecycle | lifecycle integrity / supersession | design history/diff | MAPPED |
| PR-DES-003 原始需求→理解→设计→交付对照 | Goal Workspace / Delivery | trace graph across evidence/design/delivery | comparison UX | MAPPED |
| PR-DES-004 Workbench 与正式文档同源 | Design representation | one semantic source, multiple projections | Design document generation TBD | MAPPED / P1 |
| PR-DES-005 Work 可追溯到 Design | Engineering | work boundary references design version | Work Inspector | MAPPED |

---

# 第三部分：责任与执行追溯

## 10. Human / Owner / Executor

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-ROLE-001 Human 负责价值与验收 | Responsibility Model | Human authority objects / acceptance boundary | Decision / Delivery UX | MAPPED |
| PR-ROLE-002 HyAgent 默认 Owner | Owner Capability | owner assignment + stewardship execution model | Owner status / next responsibility | MAPPED |
| PR-ROLE-003 Owner ≠ Agent Instance | Owner Continuity | responsibility identity separated from runtime/model/session | handoff/recovery design TBD | MAPPED |
| PR-ROLE-004 Executor 有界 | Engineering / ADS semantics | action authorization / execution boundary | Work/Action Inspector | MAPPED |
| PR-ROLE-005 Human 可接管 Owner | Responsibility Model | owner reassignment without losing goal facts | takeover UX TBD | MAPPED / P1 |

## 11. Engineering

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-ENG-001 Task ≠ Execution | Object model | independent identity/lifecycle | Engineering Panel | MAPPED |
| PR-ENG-002 Goal ≠ Task 集合 | Goal/Review/Delivery | goal completion derived from acceptance, not task count | scenario progress / Goal Review | MAPPED |
| PR-ENG-003 受控执行 | Engineering / ADS kernel | bounded action: target/scope/allowed/validation/evidence/stop | action contract detailed design TBD | MAPPED / Architecture HOLD |
| PR-ENG-004 多类 Executor | Executor model | capability/authority separated; target-neutral execution | executor selector/details TBD | MAPPED |
| PR-ENG-005 真实工程工具一等集成 | Engineering Panel | native tool/provider/device integration boundary | Terminal/Build/Test/Device panel | MAPPED |
| PR-ENG-006 普通失败自动闭环 | Review/REWORK | retry/rework orchestration without Human gate | failure→rework motion/prototype | MAPPED |
| PR-ENG-007 人工接管/IDE | Desktop engineering | external IDE/manual execution binding + result readback | Open in IDE / manual takeover TBD | MAPPED / P1 |

## 12. Validation / Evidence / Review

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-VER-001 Result ≠ Acceptance | Review model | result/evidence/review/acceptance separate facts | Review workspace | MAPPED |
| PR-VER-002 Machine PASS ≠ Semantic PASS | Review / Engineering Acceptance | machine validation cannot mutate semantic acceptance directly | validation + owner review | MAPPED |
| PR-VER-003 Evidence 有来源 | Evidence | evidence identity/provenance/availability/integrity metadata | Evidence panel | MAPPED |
| PR-VER-004 PASS/REWORK/HUMAN_DECISION | Review | governed review transition | Review UX | MAPPED |
| PR-VER-005 REWORK 可执行 | REWORK | successor work/action linked to failed conditions/evidence | Problems/REWORK panel | MAPPED |

---

# 第四部分：Human Decision / Delivery 追溯

## 13. Decision

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-DEC-001 Decision 稀缺 | Decision model | decision admission criteria / authority | Decision Center | MAPPED |
| PR-DEC-002 决策上下文完整 | Decision Center | option/impact/evidence/recommendation fact refs | decision compare UI | MAPPED |
| PR-DEC-003 决定后回到 Goal | Goal lifecycle | decision outcome reconciles affected design/work | return-to-goal UX | MAPPED |

## 14. Delivery / Acceptance

| Requirement | Product Design V2 | Architecture Obligation（HOLD） | Detailed Design | 状态 |
| --- | --- | --- | --- | --- |
| PR-DEL-001 Delivery 是完整交付视图 | Delivery | delivery aggregation from accepted facts | Delivery Workbench | MAPPED |
| PR-DEL-002 真实结果优先 | Delivery | runtime/device/demo/evidence references accessible | Target Preview / Device view | MAPPED |
| PR-DEL-003 对照原始 Goal | Delivery | trace from goal/evidence/design to delivered scenarios | acceptance compare view | MAPPED |
| PR-DEL-004 两层 Acceptance | Acceptance | engineering vs human authority separate | Engineering status + Human actions | MAPPED |
| PR-DEL-005 Human Reject 正确回退 | Acceptance lifecycle | reject classification/reconciliation | reject flow | MAPPED |

---

# 第五部分：专业能力、桌面体验与部署演进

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

当前必须先证明：

- 所有 P0 PRD Requirement 均在 Product Design V2 中有语义覆盖；
- Product Design V2 不存在无法追溯到需求或产品原则的核心能力；
- Desktop-first、Local-first、Owner continuity、Human attention、real Delivery 等 Human 已确认结论没有遗漏；
- Product Detailed Design 不与 V2/PRD 冲突；
- Architecture/Technical Design 未通过部分全部标记 HOLD/CANDIDATE；
- 不因为已有 ADS/Architecture 历史文档而把实现假设反写入需求。

当前状态：

`L1 Product Requirements = HUMAN REVIEW CANDIDATE`  
`L2 Product Design V2 = HUMAN REVIEW CANDIDATE`  
`L2.5 Product Detailed Design = SUPPORTING / CANDIDATE`  
`L3 Internal Architecture = HOLD`  
`L4 Technical Detailed Design = HOLD`  
`L5 Implementation WBS = HOLD`

下一步应先完成 **PRD ↔ Product Design V2 一致性 Review**，再提交 Human 做需求/产品联合 Gate，而不是直接进入内部技术架构。
