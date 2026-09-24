# HyAgent 角色 Journey Review V1

> 状态：**PRODUCT MAINLINE REVIEW / CANDIDATE INPUT**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Human Evidence：`RE-HUM-011`  
> Product Authority：**NONE — 本文只提供 Gap / Replay Evidence，稳定结论必须回收主 PRD / Product Design**  
> Internal Architecture：HOLD

---

# 1. Review 目的与方法

本 Review 不检查内部技术实现，而检查：

> **真实用户每天如何进入 HyAgent Desktop、恢复认知、推进 Goal、完成专业工作、在必要时接管、做真正需要 Authority 的决定、完成 Delivery / Acceptance，并在 Local / Team / Enterprise 中保持同一产品心智。**

Review 角色：

1. 产品 / 项目负责人；
2. 技术 / 架构负责人；
3. 一线工程师 / Human Executor；
4. Domain / Capability Maintainer；
5. Reviewer / Approver；
6. Team / Organization Admin。

每个 Journey 统一检查：

- Trigger；
- User Goal；
- Entry Point；
- What user sees first；
- What HyAgent silently does；
- What Human must do；
- What Human should NOT need to do；
- Main Workspace；
- Decision moments；
- Engineering drill-down；
- Failure / Recovery；
- Delivery；
- Acceptance；
- Learning output；
- Multi-window / Desktop-native opportunity；
- Local / Team / Enterprise difference；
- Pain points；
- Product gaps。

共同产品心智保持：

`Project → Goal → Design → Engineering → Decision → Delivery`

共同生命周期不因角色或 Goal Type 被复制。

---

# 2. Cross-role Operating Model

用户每天实际使用 HyAgent 的主循环应是：

`Open / Resume`
→ `Understand what changed`
→ `Choose Project / Goal requiring attention`
→ `Confirm Current Understanding / Design when needed`
→ `Let Owner continue silently where authorized`
→ `Drill into Engineering only when role requires`
→ `Handle scarce Decision / Takeover / Review`
→ `Inspect Delivery`
→ `Accept / Reject / Change Scope`
→ `Leave with background responsibility preserved`
→ `Return later without reconstructing context from chat/logs`

这意味着 Desktop 产品必须同时具备两种连续性：

1. **Execution continuity**：窗口关闭、Session 切换或局部能力失败后，合法 Background Work 能持续或明确暂停；
2. **Cognitive continuity**：Human 再次进入时，不需要从 Timeline、聊天、PR、Agent log 人工恢复“发生了什么、为什么、现在到哪”。

后者是本轮 Role Journey Review 新确认的核心产品问题之一。

---

# 3. 产品 / 项目负责人 Journey

## 3.1 Trigger / User Goal

典型 Trigger：

- 每天第一次打开 HyAgent；
- 某 Goal 到达 Decision / Delivery / Risk 变化；
- 需要了解某 Project / Program 是否真的向产品结果推进；
- 数天后重新回到一个长期 Goal。

User Goal：

> **用尽可能低的认知成本掌握真正需要自己关注的产品进展，并只在需要产品 Authority 时介入。**

## 3.2 Entry Point / What user sees first

默认入口：`Home → Attention Center`。

首先看到的不是 Task / CI / Agent activity，而是：

1. 需要我决定；
2. 等待我验收；
3. 异常且确实需要我接管；
4. 我负责/关注 Goal 的 meaningful change；
5. Project / Program 风险变化；
6. 最近 Delivery。

进入 Goal 后首先看到：

- Original Intent；
- Current Understanding；
- Since-last-visit meaningful changes；
- Scenario / Outcome Progress；
- Current Design / Solution Path；
- Top Risk / Blocker；
- Next Product-significant Event；
- Need Human? Why?

## 3.3 What HyAgent silently does

- fresh-read 当前 Project / Goal facts；
- 汇总自上次查看后的重要变化；
- 折叠普通 Agent retry、Build noise、重复日志；
- 对新 Evidence 做 Impact Reconciliation；
- 继续所有已有 Authority 覆盖的 Work / REWORK；
- 更新 Scenario-first Progress 与 Delivery readiness；
- 只有 Authority / Business Knowledge / Risk Acceptance / Human Operation 真正缺失时才提升 Human interruption。

## 3.4 Human must do / should NOT need to do

Human 必须做：

- 纠正产品目标或 Current Understanding；
- 做真正产品范围/价值/风险取舍；
- 对 Delivery 做 Product Acceptance；
- 必要时接管无法由系统合法完成的 Human-only 操作。

Human 不应需要：

- 逐个问“现在做到哪”；
- 看 PR/Task/CI 才知道产品进度；
- 手工转述多个 Executor 结果；
- 普通失败后点击“继续”；
- 从聊天历史恢复前几天发生了什么。

## 3.5 Main Workspace / Decision / Drill-down

Main Workspace：`Home + Goal Overview + Plan & Progress + Delivery`。

Decision 只在产品/范围/风险/最终验收 Authority 缺失时出现。

Engineering drill-down 是可选能力；负责人可下钻 Evidence、Diff、Test、Device，但不作为默认理解路径。

## 3.6 Failure / Recovery

局部 Runner / Provider / Agent / Device 故障时，产品负责人首先看到：

- 对用户场景/Delivery 的实际影响；
- 哪些仍然继续；
- 是否需要自己介入。

重新打开 Goal 时看到 Recovery + Since-last-visit 摘要，而不是“后台有 N 个失败任务”。

## 3.7 Delivery / Acceptance / Learning

Delivery 聚合真实可操作结果、Goal 对照、Accepted Design、Evidence、限制和剩余风险。

Acceptance 选项：Accept / Reject / Scope Change / New Requirement / Defer。

普通 Learning Candidate 默认只作为 Delivery/Timeline 的低干扰输出；只有需要产品/组织 Authority 的 Promotion 才进入 Attention Center。

## 3.8 Desktop-native opportunity

- 产品负责人可以将 Program/Goal Overview 放主屏；
- Delivery Preview / Evidence / Decision 独立窗口放副屏；
- Deep Link 直接打开被提升的 Goal/Decision；
- 离开时保留 working set，回来恢复相同 Goal + secondary views。

## 3.9 Local / Team / Enterprise difference

Local：只看个人 Project/Goal，全部核心能力可成立。

Team：增加 shared Goal/Decision/Delivery 与责任可见性，但不改变入口。

Enterprise：增加 Policy / Approval / Organization risk；组织复杂度不得污染普通负责人主视图。

## 3.10 Pain points / Product Gap

### RJ-G01 — Resume / Since-last-visit

现有 Workspace Recovery 解决“窗口回到哪里”，但不足以解决“Human 如何恢复 Goal 认知”。

需要 Goal-level meaningful change digest：

- 新 Evidence / Correction；
- Current Understanding change；
- Design Baseline change；
- 完成的重要 Validation；
- Risk / Decision change；
- blocker resolved/new；
- Delivery readiness change；
- Background Work 与 Recovery change。

这不是 Timeline 全量摘要。

### RJ-G02 — Goal Intake 必须 synthesis-first

新 Goal 的正确默认行为：

`Raw Intent / Evidence`
→ `Current Understanding`
→ `high-impact unknown / conflict only`
→ `Design / Solution Path`
→ `Work`

不得默认 `Prompt → Task list → Agents start`。

---

# 4. 技术 / 架构负责人 Journey

## 4.1 Trigger / User Goal

Trigger：Design 变化、兼容风险、长期技术影响、关键实现偏差、需要技术 Authority 的 Decision/Review。

User Goal：

> **快速判断设计为什么变化、影响什么、实现是否仍忠实于设计，以及长期演进风险是否可接受。**

## 4.2 Entry Point / What user sees first

入口通常是 Goal 的 `Requirement & Design`，或从 Home/Notification 深链进入某个 Design Change / Review。

首先看到：

- Current Design Baseline；
- Why changed；
- impacted Requirement / Scenario / Object；
- Compatibility / Migration / Acceptance impact；
- superseded assumptions / decisions；
- unresolved Unknown；
- related Engineering Evidence。

## 4.3 What HyAgent silently does

- 对新 Evidence 做 Impact Reconciliation；
- 生成 Design diff + semantic impact；
- 识别受影响 Work / Validation / Acceptance；
- 标识 superseded facts；
- 发现实现与 Design 的偏离；
- 只有需要长期技术 Authority 的取舍才请求 Decision。

## 4.4 Human must do / should NOT need to do

Human 必须做：

- 长期技术边界与不可逆取舍；
- 对高影响 compatibility / migration / architecture trade-off 做判断；
- 必要的技术 Review。

不应需要：

- 手工做全文 diff 推断影响；
- 从 PR 拼接 Requirement/Design 变化；
- 为每个 Work 做人工派发；
- 人工追踪旧 Design 是否已 superseded。

## 4.5 Main Workspace / Drill-down

Main Workspace：`Requirement & Design + Design Impact + Evidence`。

Desktop 可将 Design Baseline 与 Impact Lens 并排；Diff / Runtime Evidence / Compatibility matrix 可 detach 到副屏。

## 4.6 Failure / Recovery / Delivery

局部验证失败只影响对应证明责任。技术负责人看到设计风险与 Evidence freshness，而不是被 Runner 状态抢占。

Delivery 阶段重点看：设计一致性、兼容、Known Deviation 和长期风险。

## 4.7 Learning output

可产生 Pattern / Guard / Validation Recipe / Failure Signature Candidate，但不会因一次技术 Review 自动 Promotion。

## 4.8 Product Gap

### RJ-G03 — Design Impact Lens

需要稳定 projection：

`Design Change`
→ `impacted Requirement`
→ `Scenario / Object / Rule`
→ `Decision / Compatibility`
→ `Work / Validation`
→ `Acceptance / Delivery`

技术负责人不应通过全文比较或 PR diff 自己恢复该链。

---

# 5. 一线工程师 / Human Executor Journey

## 5.1 Trigger / User Goal

Trigger：Owner 选择 Human Executor、工程师主动接管某个 Work、需要真实设备/IDE/现场操作、Agent 遇到合法 Human-only boundary。

User Goal：

> **进入真实工程现场后立即知道“为什么做、允许做什么、怎样证明做成、做完回到哪里”，而不是接手整个协调责任。**

## 5.2 Entry Point / What user sees first

入口：Goal `Engineering → Work / Takeover Package`。

首先看到：

- Why now / parent Goal；
- Expected engineering result；
- relevant Design Baseline；
- Scope / Non-goals；
- Allowed / Forbidden actions；
- source / environment / device target；
- required Validation / Evidence；
- Stop / Escalation condition；
- current blocker / previous attempts；
- Owner / return path。

## 5.3 What HyAgent silently does

- 准备最小充分上下文；
- 打开正确 repo/file/terminal/device/log context；
- 记录 Human mutation 与 Evidence provenance；
- 在接管期间保持其他非冲突 Work 继续；
- Human 完成后把 Result 回到 Owner Review，不要求工程师人工同步多个系统。

## 5.4 Human must do / should NOT need to do

Human 必须：完成自身专业操作、记录必要观察、在 Scope 外发现风险时停止/升级。

Human 不应：重读整段聊天、猜 Design、手工搬 Evidence、替 Owner 继续拆下一批任务、接管整个 Goal 调度。

## 5.5 Main Workspace / Desktop-native opportunity

主工作面：`Engineering Workbench`。

Desktop-native：

- source + diff + terminal + logs + device 多窗口协同；
- 快捷键在 Goal Context 与本地 IDE/Terminal 间切换；
- Evidence Capture 直接关联当前 Work；
- Work Package 可固定在副屏，避免边做边翻聊天。

## 5.6 Failure / Recovery

如果本地环境/设备断开，Work 明确暂停但 Goal 其他 Work 可继续；恢复后提示 stale facts、重新授权和需要重跑的 Validation。

## 5.7 Delivery / Acceptance / Learning

工程师提交 Result/Evidence，不自行宣告 Goal Acceptance。Owner Review 后可能 REWORK。

Human 工程操作可产生 Failure Signature / Recipe Candidate，但默认是局部 Candidate。

## 5.8 Product Gap

### RJ-G04 — Human Takeover Work Package

Human takeover 不能等价于“打开终端/仓库”。必须生成 bounded Work Package，并让 Human 修改、观察、截图、测试结果回到同一 Work/Execution/Evidence 链。

Owner Goal responsibility 不因 takeover 转移。

---

# 6. Domain / Capability Maintainer Journey

## 6.1 Trigger / User Goal

Trigger：新的 Learning Candidate、Capability compatibility 问题、版本升级、组织/Domain 需要 Promotion 或 Deprecation。

User Goal：

> **只把经过足够证据和 replay 的专业经验变成可复用能力，同时防止单次事件污染全局规则。**

## 6.2 Entry Point / What user sees first

入口：`Capability → Candidate Inbox / Promotion Queue`。

首先看到：

- candidate type；
- source Goal / provenance；
- root cause；
- proposed scope；
- positive/negative examples；
- replay matrix；
- validation state；
- compatibility impact；
- target package/version；
- required Promotion Authority。

## 6.3 What HyAgent silently does

- 从 Goal Review / Failure / Correction 中提出 Candidate，而非直接升级规则；
- 去重/关联既有 Capability；
- 推荐 replay scenarios；
- 标出 scope expansion 风险；
- 追踪后续 Goal adoption / false positive / deprecation signal。

## 6.4 Human must do / should NOT need to do

Maintainer 必须做：Promotion / Reject / Scope adjustment / compatibility judgment 等专业治理。

普通 Goal Human 不应维护这些细节，也不应手工把聊天整理成“经验库”。

## 6.5 Multi-window / modes

Capability diff、Replay Evidence、source Goal 可并排；Local 允许 Project-level Candidate，Team 支持共享维护，Enterprise 增加 Organization-private capability、Promotion policy 和 audit。

## 6.6 Product Gap

### RJ-G05 — Capability Candidate Inbox / Promotion Queue

需要独立的专业维护面，但不能成为普通用户主工作流。Candidate 必须从 source Goal 一键追溯，并显示 scope / replay / validation / authority / version / adoption telemetry。

---

# 7. Reviewer / Approver Journey

## 7.1 Trigger / User Goal

Trigger：Engineering Review、Product Acceptance、Security/Compliance Approval、Policy Exception、特定高风险操作。

User Goal：

> **在最小必要上下文中理解“为什么是我、为什么现在、我的 Authority 能决定什么、证据是否足够”。**

## 7.2 Entry Point / What user sees first

入口：Home/Notification/Deep Link → Review Package。

首先看到：

- why me；
- requested authority；
- review target；
- scope；
- evidence；
- known deviations；
- impact；
- allowed conclusions；
- expiry / validity；
- downstream effect。

## 7.3 What HyAgent silently does

- 按 Authority 过滤 Review Package；
- 聚合必要 Evidence，不要求 Reviewer 重走完整工程历史；
- 识别 stale/missing Evidence；
- 将 conclusion 正确传播到 Design / Work / Delivery / Policy；
- Review REWORK 自动回 Owner，不把 Reviewer 变成 dispatcher。

## 7.4 Human must do / should NOT need to do

Reviewer 只做自己持有 Authority 的结论；不负责汇总 Agent 结果、不替 Owner 拆修复任务、不需要阅读整个 Timeline。

## 7.5 Local / Team / Enterprise

Local 可由同一 Human 承担多个 Authority，但 UI 仍区分责任。

Team 支持独立 Reviewer/Approver。

Enterprise 支持多级审批、expiry、audit、compliance，但不把企业审批模型强塞给 Local。

## 7.6 Product Gap

### RJ-G06 — Authority-aware Review Package

产品负责人验收、技术 Review、安全 Approval、Compliance Approval 必须共享底层 facts/Evidence，但默认 Package 不同；Review target、requested authority、allowed conclusions、validity 和 downstream effect 必须显式。

---

# 8. Team / Organization Admin Journey

## 8.1 Trigger / User Goal

Trigger：组织接入、成员/Project 管理、Policy/Provider/Executor 配置、Data Boundary、Audit、组织 Capability 管理、异常调查。

User Goal：

> **让 HyAgent 在组织规则下安全可靠运行，而不接管产品 Goal 的业务判断。**

## 8.2 Entry Point / What user sees first

入口：`Organization / Project Administration`，不是普通 Goal 首页。

首先看到：

- identity / membership；
- Policy scope；
- data egress / visibility；
- Provider / Executor health；
- organization capability；
- audit / retention；
- exception / approval queue；
- organization-level operational risk。

## 8.3 What HyAgent silently does

- 计算 Policy inheritance；
- 判断 Fact/Evidence visibility / ownership；
- 在用户动作被限制时生成可解释 policy reason；
- 只阻塞受该 Policy 影响的 Work；
- 记录 audit/provenance；
- 防止 Team mode 默认变成全量数据上云。

## 8.4 Human must do / should NOT need to do

Admin 必须：设置组织边界、Identity、Policy、Provider、Retention、审批 Authority。

Admin 不应：判断 Feature 是否满足用户场景、替 Goal Owner 做产品验收、人工解释每次 Policy block 的底层规则。

## 8.5 Failure / Recovery

共享服务/Provider 故障时，Admin 看平台影响面；普通 Goal 用户只看对自己 Work 的投影。恢复时系统指出哪些共享 facts stale、哪些本地 Work 未受影响。

## 8.6 Product Gap

### RJ-G07 — Fact Visibility / Ownership

Team/Enterprise 中任一重要 Fact/Evidence 至少需要让用户理解：

- Project Shared；
- Local-only；
- Private；
- Organization-controlled；
- External/provider-owned。

同时明确谁可读、谁可写、source of truth 在哪里，以及同步/导出边界。

### RJ-G08 — Policy Explainability

Policy block 必须说明：

- 哪条 Policy；
- 来自 Organization / Project / Goal / Work 哪一层；
- 为什么当前动作不允许；
- 只影响哪些 Work/Fact；
- 是否有合法 fallback；
- 是否允许 exception / approval；
- 谁拥有 Authority。

不能只显示“组织策略禁止”，更不能把局部 Policy block 扩大成整个 Project failure。

---

# 9. Project Onboarding Journey

## 9.1 Trigger / User Goal

Trigger：首次使用、导入已有工程、新建 Project、迁移到新机器/组织。

User Goal：

> **尽快把一个真实工程变成可工作的 Project，而不是花时间重新录入机器已经能够发现的事实。**

## 9.2 Journey

`Create / Import Project`
→ `Connect / Select Sources`
→ `Automatic Discovery`
→ `Proposed Project Profile`
→ `High-impact Unknown / Conflict Review`
→ `Security / Egress Boundary`
→ `Usable Project Baseline`
→ `Start / Resume Goal`

## 9.3 What HyAgent silently does

自动发现：

- repositories / roots；
- docs / AGENTS / conventions；
- build/test hints；
- CI/provider bindings；
- runtime/device/environment hints；
- project identity / product description clues；
- existing decisions / releases；
- enabled capability candidates。

发现结果带 provenance、freshness、confidence 和 conflict，而不是假装全部确定。

## 9.4 Human must do / should NOT need to do

Human 只确认高影响 Unknown、Conflict、Security/Egress Boundary、错误识别。

Human 不应重新填写 repo path、build command、CI URL、docs location 等机器可发现事实。

Onboarding 完成不是“表单提交成功”，而是达到 **Usable Project Baseline**：

- 用户知道这是哪个产品/工程；
- 主要 source/docs/build-test/environment/device/policy 已发现或明确 unknown；
- confidence / conflict 可见；
- security boundary 已建立；
- 可以开始真实 Goal。

## 9.5 Product Gap

### RJ-G09 — Low-burden Project Onboarding / Usable Project Baseline

当前 `automatic discovery` Requirement 有方向，但还缺完整用户完成标准。需要把 onboarding 定义为从 import 到 usable baseline 的产品旅程，而不是 source connector 配置页。

---

# 10. Re-open / Background / Recovery Journey

长期 Desktop 必须区分：

- Close Window；
- Keep Background Work；
- Pause Work；
- Cancel Work；
- Stop Local Runtime；
- Disconnect Provider；
- Go Offline。

用户关闭 Desktop UI 不等于取消 Goal。

再次打开时，Home/Goal 先给出：

- background work summary；
- meaningful changes；
- failures handled without Human；
- still blocked responsibilities；
- stale facts；
- re-authorization needs；
- required re-validation。

该 Journey 主要由既有 `PR-FORM-004`、`PR-NFR-001..006`、`PR-UX-005` 覆盖；本轮不新增重复 Requirement，RJ-G01 只补足 Human cognitive resume。

---

# 11. Multi-window / Multi-monitor Journey

Desktop-native 价值不能只写“支持多窗口”。不同角色需要稳定 Working Set：

- 产品负责人：Goal Overview + Delivery Preview / Decision；
- 架构负责人：Design Baseline + Impact Lens + Evidence；
- 工程师：Work Package + Source/IDE + Terminal/Logs/Device；
- Maintainer：Candidate + Replay Matrix + source Goal；
- Reviewer：Review Package + Evidence/Preview；
- Admin：Policy + affected Work/Project + Audit。

窗口可 detach，但所有窗口共享当前 Project/Goal/Authority Context，不产生第二套状态。

该行为由既有 `PR-FORM-003`、`PR-UX-004/005/006/007` 足以承载，本轮作为 Product Design 深化，不新增重复 Requirement。

---

# 12. Local / Team / Enterprise 连续性 Review

## Local

必须是完整产品：Project、Goal、Design、Engineering、Decision、Delivery、Acceptance、Learning Candidate 都可以成立；不要求中央 Server。

## Team

增加共享 facts、责任、Review、Remote Executor、Team Policy，但不改变 Desktop-first 和 Goal-first。

## Enterprise

增加 Identity、Organization Policy、Audit、Retention、Private Capability、HA/DR、Approval，不改变普通工程师核心心智。

Role Journey Review 没有发现需要另建 Team/Enterprise 平行产品的理由。

需要补强的是：Fact Visibility / Ownership 与 Policy Explainability（RJ-G07/08）。

---

# 13. Gap → Requirement Candidate → Product Design Reconciliation

| Gap | Requirement Candidate | Product Design reconciliation |
|---|---|---|
| RJ-G01 Resume / Since-last-visit | `PR-UX-010` | Home + Goal Overview 增加 meaningful change digest / cognitive resume |
| RJ-G02 Goal Intake synthesis-first | `PR-REQ-004` | Goal creation / Requirement Workspace 增加 Intake synthesis flow |
| RJ-G03 Design Impact Lens | `PR-DES-004` | Requirement & Design Workspace 增加 semantic Impact Lens |
| RJ-G04 Human Takeover Work Package | `PR-ENG-009` | Engineering Workbench 增加 bounded takeover package / return path |
| RJ-G05 Candidate Inbox / Promotion Queue | `PR-CAP-009` | Capability Center 增加 Maintainer-specific candidate governance surface |
| RJ-G06 Authority-aware Review Package | `PR-VER-006` | Review / Decision / Delivery 形成 authority-aware review projection |
| RJ-G07 Fact Visibility / Ownership | `PR-SEC-007` | Team / Enterprise + Context 增加 visibility/ownership semantics |
| RJ-G08 Policy Explainability | `PR-SEC-008` | Policy block 形成 affected-scope / authority / exception explanation |
| RJ-G09 Low-burden Onboarding | `PR-PROJ-007` | Project Onboarding 从 connector setup 升级为 usable baseline journey |

不新增 Requirement 的已有覆盖项：

- Background continuity / recovery：`PR-FORM-004`、`PR-NFR-001..006`；
- Multi-window / multi-monitor：`PR-FORM-003`、`PR-UX-004..007`；
- Local/Team/Enterprise semantic continuity：`PR-LTE-*`、`PR-PORT-002/003`；
- Scenario-first Progress / Goal Type：`PR-GOAL-007/008`、`PR-UX-009`；
- Human interruption explainability：`PR-UX-008`。

这样避免为了 Role Journey 重复扩张对象或 Requirement。

---

# 14. Replay

## 14.1 Huayan Feature 类 Goal

Role Journey 要求：

- 产品负责人从用户场景/最终体验看进度，不从 Task 数量看；
- Current Understanding 发生 Human Correction 时先 Impact Reconciliation；
- 架构/技术负责人可从 Design Impact Lens 看被影响对象与兼容；
- 工程师接管具体 Qt/QML/Runtime 工作时只接 bounded Work Package；
- Delivery 回到可操作产品体验；
- 学习 Candidate 不抢普通 Goal 主线。

结论：RJ-G01/02/03/04 对 Feature 成立。

## 14.2 HyRemoteView Diagnosis 类 Goal

Role Journey 要求：

- Goal projection 以 Symptom/Hypothesis/Experiment/Root Cause/Candidate Fix/Regression 表达；
- Runner/Device/Provider 局部故障只阻塞依赖实验；
- Human Engineer 接管现场诊断时有 Work Package；
- Reviewer 看针对 Root Cause/Fix 的 Evidence Package，不必读完整日志；
- Resume 能告诉用户“哪些假设已排除、哪些新 Evidence 改变了判断”。

结论：RJ-G01/04/06 与现有 Partial Degradation / Goal Type-aware Projection 相容。

## 14.3 HyAgent Self-hosting

本轮真实事件本身验证：

- Runner/validator blocker 不应抢占 Product Mainline；
- Role Journey Review 应在没有 Human Decision 时继续；
- Human 再次进入需要看到“当前产品主线是什么”，而不是支撑流状态；
- Learning Candidate 必须留在 Candidate，不能因为一次 RE-HUM-011 直接 Promotion。

结论：当前 Role Journey 深化没有引入与 Product Learning / Mainline Separation 冲突的新语义。

---

# 15. Review 结论

本轮 Role Journey Review 结论：

1. `Project → Goal → Design → Engineering → Decision → Delivery` 的核心产品心智仍成立；
2. Desktop-first 不是视觉偏好，而是实际承担 Resume、Multi-window、IDE/Terminal/Device、Background Work、Takeover、Deep Link 的专业工作环境；
3. Role-aware View 应是同一事实模型的 projection，不是六套产品；
4. Role Journey 暴露 9 个稳定产品 Gap，其中 8 个来自上一轮、1 个是 Onboarding 完成标准深化；
5. Background/Recovery、Multi-window、LTE continuity 已有 Requirement 覆盖，不重复造 Requirement；
6. 当前没有发现需要 Human 做产品方向/范围决策的问题；
7. 稳定结论必须立即回收到 `hyagent-product-requirements-v2.md` 与 `hyagent-product-design-v3.md`，本文继续只保留 Supporting Review Authority；
8. Internal Architecture / Technology / Detailed Design / WBS 继续 HOLD。

下一 Owner 责任：

`Journey Gap → Main PRD → Main Product Design → Registry / Traceability → Semantic Review → Human Product Review Candidate`

Machine validation / Runner / Promotion 继续并行，不拥有 Product Mainline 调度权。