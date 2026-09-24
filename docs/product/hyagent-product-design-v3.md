# HyAgent 产品设计文档 V3 — 长期目标产品

> 状态：**REWORK / TARGET PRODUCT DESIGN CANDIDATE**  
> 上游：`hyagent-product-requirements-v2.md`  
> Roadmap：`product-realization-roadmap-v1.md`  
> Human Correction：`RE-HUM-009`、`RE-HUM-010`、`RE-HUM-011`  
> Internal Architecture：HOLD  
> Technology / Detailed Design / WBS：HOLD

---

# 0. 设计目的

本文设计的是 **HyAgent 最终长期产品形态**，不是当前 Slice 0 的功能说明，也不是 ADS 内部对象清单。

核心问题是：

> 如果 HyAgent 的产品愿景真正实现，未来一个个人开发者、专业研发团队、企业研发组织每天会如何使用它？HyAgent 怎样持续对完整 Goal 负责，并从一台工程机上的 Desktop 工作台演进成保持相同产品心智的团队/组织级智能软件工程平台？

本文先设计完整目标产品，再用独立 Roadmap 决定先实现什么。

不允许再采用：

`当前最容易实现什么 → 把它写成产品终态`

也不允许采用：

`某个支撑 Gate / Runner / Provider 暂时失败 → 整个产品主线停止`

产品主线始终是：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Human Product Gate`

---

# 1. 最终产品定义

HyAgent 是一个 **Desktop-first、Goal-driven、Owner-led、Evidence-based** 的智能软件工程平台。

对用户最直接的定义：

> **HyAgent 是持续对完整软件工程 Goal 负责的智能工程工作台。**

长期产品不是一个聊天机器人，也不是一个 Coding Agent 集合，而是一套把以下责任真正连接起来的软件工程产品：

`Project Intelligence → Goal → Requirement / Design → Engineering → Validation / Evidence → Review / REWORK → Decision → Delivery → Human Acceptance → Experience`

产品核心价值不是“AI 会不会写代码”，而是：

> **让 Human 不再承担大量工程中间协调，同时不失去对产品目标、关键取舍和最终结果的控制。**

---

# 2. 长期产品心智

未来无论 Local、Team 还是 Enterprise，普通用户主心智保持：

`Project → Goal → Design → Engineering → Decision → Delivery`

横向贯穿的是：

- Current Understanding；
- Project Facts；
- Evidence；
- Owner；
- Background Work；
- Search / Command；
- Notifications；
- Capability / Experience。

规模扩大后可以增加：

- Portfolio；
- Program；
- Organization；
- Capability；
- Policy；
- Audit；
- Remote Execution；
- Integration。

但这些都不能改变普通用户最核心的工作方式。

HyAgent 不把用户心智改造成：

`Issue → Task → Agent → PR → CI → Merge`

也不改造成：

`Chat → Prompt → Response → Continue`

Task、Execution、CI、Provider 等是专业工程事实，可以下钻，但不是普通 Human 判断产品是否做成的一级入口。

---

# 3. 用户看到的 HyAgent

## 3.1 Desktop 是正式专业入口

用户安装并打开 **HyAgent Desktop**。

它不是 Web Chat 的桌面壳，而是长期工程 Workspace：

```text
┌─────────────────────────────────────────────────────────────────────────────┐
│ HyAgent Desktop   Project / Goal / Background / Search / Command / Identity │
├──────────────┬────────────────────────────────────────┬─────────────────────┤
│ Navigator    │ Main Workbench                         │ Context / Assistant │
│              │                                        │                     │
│ Home         │ Goal / Design / Plan & Progress        │ Current Facts       │
│ Projects     │ Engineering / Decision / Delivery      │ Assistant / Chat    │
│ Goals        │ Portfolio / Program（按角色）           │ Skill / Evidence    │
│ Decisions    │                                        │                     │
│ Delivery     │                                        │                     │
│ Capability   │                                        │                     │
├──────────────┴────────────────────────────────────────┴─────────────────────┤
│ Terminal | Build | Test | Device | Logs | Diff | Preview | Background       │
└─────────────────────────────────────────────────────────────────────────────┘
```

这是产品责任布局，不锁死最终视觉、框架或组件结构。

## 3.2 Chat 的位置

Chat 是：

- 提出 Goal；
- 补充 Evidence；
- 解释当前设计；
- 询问为什么；
- 探索候选方案；
- 快速执行低风险辅助动作。

Chat 不是：

- Project database；
- Goal lifecycle；
- Design Baseline；
- Decision system；
- Evidence store；
- Acceptance state。

原则：

> **对话可以浮动，工程事实必须落在工作区。**

---

# 4. 用户与角色

## 4.1 产品 / 项目负责人

默认关注：

- Goal 是否符合产品目标；
- HyAgent 当前理解是否偏离；
- 当前用户场景做到什么程度；
- 哪些 Decision 需要自己；
- 当前风险；
- 什么已经可以验收；
- Portfolio / Program 的整体状态。

产品负责人不默认阅读 Task Pool、Agent 日志或 Build 输出。

## 4.2 技术 / 架构负责人

默认关注：

- Current Understanding；
- Design / Architecture Decision；
- Compatibility；
- 技术风险；
- Evidence；
- 长期演进影响。

需要时可下钻 Engineering，但不成为所有 Task 的人工调度中心。

## 4.3 一线工程师

默认关注：

- 当前 Work；
- Scope / Constraints；
- 源码 / IDE；
- Build / Test；
- Logs / Diff；
- Device / Runtime；
- REWORK；
- Evidence；
- Human takeover。

## 4.4 Domain / Capability Maintainer

维护：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience；
- Compatibility；
- Candidate Replay / Promotion。

## 4.5 Reviewer / Approver / Auditor

只承担特定 Review、Approval、Audit 或 Compliance Authority，不要求成为工程执行者。

默认看到：

- 为什么需要其 Authority；
- 与哪个 Goal / Policy / Delivery 相关；
- Evidence；
- 影响；
- 审批或 Review 的有效范围。

## 4.6 Organization Admin / Auditor

管理：

- identity；
- project membership；
- organization policy；
- data egress；
- providers；
- remote execution；
- audit / retention；
- organization private capability。

管理员负责“平台能否安全可靠工作”，不替产品负责人判断产品功能是否设计正确。

一个 Human 可以承担多个角色，但产品责任不能因此混成一个对象。

---

# 5. Home：Human Attention Center

Home 长期不是 Dashboard 大屏，也不是“最近聊天”，而是用户当天真正需要处理的入口。

默认优先级：

1. **需要我决定**；
2. **等待我验收**；
3. **异常且需要我接管**；
4. **我负责/关注的 Goal**；
5. **Program / Project 风险变化**；
6. **最近完成 Delivery**；
7. 后台工程状态。

普通 Build/Test fail、Agent retry、Runner failure、Provider temporary outage 或既定 Scope 内的 REWORK，如果 Owner/System 仍有合法处理路径，不进入 Human 首页高优先级。

Home 的产品承诺是：

> **只要 HyAgent 主动把某件事提升给 Human，就必须能解释为什么这件事值得占用 Human 注意力。**

---

# 6. Project：长期工程环境

Project 是 HyAgent 最重要的长期边界之一。

它不仅有 Repository，还包括：

- 产品定义；
- 用户与业务范围；
- Repositories；
- docs / ADR / designs；
- build / test / CI；
- environments；
- runtime / device；
- deployment；
- rules / conventions；
- provider bindings；
- security / data policy；
- enabled domains / skills；
- project templates；
- decisions；
- known failures；
- compatibility；
- releases；
- current Goal / Program。

用户进入 Project 后应先理解：

- 这是什么产品；
- 当前有哪些重要 Goal / Program；
- Project Facts 是否健康；
- 哪些环境/设备/Repository 可用；
- 哪些 Policy / Security Boundary 正在生效；
- 哪些 Capability 已启用；
- 最近有哪些重要 Decision / Delivery / Risk。

Project 不是 Repository 列表，也不是设置页集合。

## 6.1 Project Onboarding

长期支持：

- Local folder / repo；
- GitHub / GitLab / enterprise source host；
- docs / knowledge source；
- CI；
- device / runtime；
- deployment system；
- existing project import；
- project template。

原则：**自动发现优先，Human 只确认高影响 Unknown。**

用户看到的是“已发现 / 需要确认 / 当前不可用 / 以后再补”，而不是把机器可发现事实重新做成表单让 Human 填。

Onboarding 的完整用户旅程是：

`Create / Import Project`
→ `Connect / Select Sources`
→ `Automatic Discovery`
→ `Proposed Project Profile`
→ `High-impact Unknown / Conflict Review`
→ `Security / Egress Boundary`
→ `Usable Project Baseline`
→ `Start / Resume Goal`

HyAgent 自动发现的事实必须带 provenance、freshness、confidence 与 conflict。Human 只确认会影响项目身份、数据安全、执行边界或后续 Goal 正确性的高影响事项。

`Usable Project Baseline` 的判定不是“配置表单完成”，而是：

- 用户知道这是哪个产品/工程；
- 主要 source/docs/build-test/environment/device/policy 已发现或明确 unknown；
- confidence / conflict 可见；
- Security / Egress Boundary 已建立；
- 可以开始一个真实 Goal。

## 6.2 多 Project / Portfolio

长期用户可以：

- 同时维护多个 Project；
- 查看跨 Project Goal；
- 管理 shared capability；
- 查看 organization-level risks；
- 复用 Project Profile/Template；
- 区分 project-specific facts 与 cross-project experience。

---

# 7. Goal：产品工作的基本单元

Goal 表达 Human 真正希望完成的结果。

Goal 可以是：

- Feature；
- Bug；
- Diagnosis；
- Refactor；
- Migration；
- Upgrade；
- Release；
- Performance；
- Security；
- Device/Runtime Investigation；
- Documentation / Design Change；
- Operations / Deployment Goal。

Goal 长期保留：

- original intent；
- corrections；
- target users；
- current understanding；
- current design；
- acceptance；
- risks；
- decisions；
- work / execution；
- evidence；
- review；
- delivery；
- experience output。

## 7.1 Program / Initiative

大型产品交付可以由多个 Goal 组成 Program。

Program 用于：

- 跨 Goal scope；
- dependencies；
- shared milestones；
- release readiness；
- product-level risks。

但不把多个 Goal 压成一个大状态机。

## 7.2 Goal Operating Workspace：从目标到可理解的推进

Goal Workspace 不是对象列表，而是 Human 和 Owner 共同理解“这个 Goal 是否真的在向结果推进”的工作台。

Human 进入一个 Goal 后，应能直接回答：

1. **我原来要什么？**
2. **HyAgent 现在怎样理解？**
3. **当前设计/解决路径是什么？**
4. **现在做到什么程度，下一件有产品意义的事情是什么？**
5. **现在是否真的需要我做决定、接管或验收？**

长期稳定七个逻辑工作面。它们可以由 Tab、Section、Split View、Contextual Panel 等实现，具体视觉不在本文冻结。

### A. Overview

- Original Intent；
- Current Understanding；
- Expected Outcome；
- Target User / Scenario；
- Scope / Non-goals；
- 当前阶段；
- 当前风险；
- Owner；
- 是否需要 Human；
- Since-last-visit meaningful change digest。

### B. Requirement & Design

- Requirement Evidence；
- Current Understanding；
- Current / Desired State；
- scenarios；
- rules；
- boundaries；
- acceptance；
- current Design Baseline；
- Design diff / history；
- Design Impact Lens；
- assumptions / unknowns。

Human Correction 先进入 Impact Reconciliation，不直接变成 Executor Task。

### C. Plan & Progress

这是 Human-facing projection，不是新的 canonical fact source。

默认显示：

- 当前解决路径；
- 用户场景/目标结果的成熟状态；
- 当前正在证明什么；
- 下一件有产品意义的事件；
- 主要 blocker；
- REWORK；
- 对 Delivery readiness 的影响。

Progress 不以 Task 完成率、PR 数量、Agent 是否正在跑、CI 是否绿色作为主要代理指标。

### D. Engineering

工程人员可下钻：

- Work / Task；
- Execution；
- source / diff；
- terminal；
- build / test；
- logs；
- device / runtime；
- CI；
- Evidence Capture；
- Human takeover package。

普通 Human 默认只看到场景级结果和异常摘要。

### E. Decision

只显示真正需要对应 Authority 的 Decision，并与 Design/Evidence/Preview 保持上下文关联。

### F. Delivery

聚合真实 Product/Runtime/Device/Preview、Goal 对照、Accepted Design、完成场景、Evidence、限制、风险和双层 Acceptance。

### G. Timeline & Learning

Timeline 只保存有产品/治理意义的事件：

- original intent；
- important correction；
- baseline change；
- Decision；
- major REWORK；
- acceptance；
- Delivery；
- Experience/Learning Candidate。

不是把完整 Agent log 搬进 Timeline。

Product Learning 对普通用户默认折叠；只有它影响当前 Goal、需要 Review，或需要更高 Authority Promotion 时才显式出现。

## 7.3 Goal Intake：Synthesis-first

新 Goal 可以来自自然语言、附件、截图、Issue、现场现象或已有 Project Evidence。

默认流程：

`Raw Intent / Evidence`
→ `Current Understanding`
→ `high-impact Unknown / Conflict only`
→ `Design / Solution Path`
→ `Work`

HyAgent 先综合：目标、用户、现状、目标状态、约束、Scope、Acceptance、重要 Unknown。只有不同解释会改变产品价值、范围、风险或 Acceptance 时才请求 Human。

禁止默认把 Goal Intake 退化为：

`Prompt → Task List → Agents start`

因为 Task 不是 Requirement，也不是 Goal Understanding。

## 7.4 Cognitive Resume / Since-last-visit

Workspace Recovery 解决“窗口回到哪里”；Cognitive Resume 解决“Human 如何重新理解这个持续数天/数周的 Goal”。

用户重新进入 Goal 时，Overview 首先可展示 meaningful change digest：

- 新 Evidence / Human Correction；
- Current Understanding change；
- Design Baseline change；
- 已完成的重要 Validation；
- Risk / Decision change；
- blocker resolved/new；
- Delivery readiness change；
- Background / Recovery change。

Digest 只聚合有产品/治理意义的变化，不复述全量 Timeline、Agent log 或 Task activity。

## 7.5 Scenario-first / Outcome-first Progress

HyAgent 的 Human-facing Progress 优先表达：

`用户场景 / 目标结果 → 当前成熟状态 → Evidence → Risk / Decision → Delivery readiness`

例如 Feature Goal：

- 用户可创建对象：已验证；
- 默认绑定行为：REWORK；
- Runtime 消费：已验证；
- 旧工程兼容：验证中；
- 最终体验：尚未 Delivery Ready。

Diagnosis Goal：

- 现象已复现；
- 假设 H1 已排除；
- H2 有支持 Evidence；
- Candidate Fix 已形成；
- Regression / Long-run 未完成。

Migration Goal：

- Current / Target State 已确认；
- 自动转换路径已验证；
- Rollback 未验证；
- 真实项目迁移尚未 Delivery。

底层 Task/Execution 仍完整保留，只是不冒充产品进度。

## 7.6 Goal Type-aware Projection

Goal Type 不是简单枚举，也不创建不同核心生命周期。

它影响默认关注面：

- **Feature**：User Scenario、Interaction、Compatibility、Acceptance；
- **Diagnosis**：Symptom、Hypothesis、Observation、Experiment、Root Cause、Candidate Fix、Regression；
- **Refactor**：Behavior Preservation、Architecture Boundary、Regression Evidence；
- **Migration / Upgrade**：Current State、Target State、Compatibility、Migration、Rollback、Real Project Replay；
- **Release / Deployment**：Release Candidate、Environment、Readiness、Rollout、Rollback、Post-deploy Verification；
- **Requirements / Product Design**：Evidence、Current Understanding、Target Product、Impact Reconciliation、Design Baseline、Semantic Review。

Domain / Scenario Capability 可以继续增强这些 projection，但不能把 HyAgent 退化成固定 Prompt 模板集合。

---

# 8. Requirement & Design Workspace

## 8.1 原始 Evidence

Human 输入、截图、录屏、日志、Issue、设备现象、Project Fact、运行结果都进入 Requirement Evidence。

## 8.2 Current Understanding

Human 默认看到：

- 我最初说了什么；
- HyAgent 现在理解什么；
- 谁是用户；
- 当前怎样工作；
- 目标怎样工作；
- Scope / Non-goals；
- 关键规则；
- Acceptance；
- Unknown / Assumption；
- 新输入改变了什么。

## 8.3 Design Baseline

复杂 Goal 的 Design Baseline 至少包括：

- core scenarios；
- object model；
- workflow；
- rules；
- boundaries；
- exceptional flows；
- compatibility；
- scope / non-goals；
- decisions；
- engineering constraints；
- acceptance；
- risks / unknowns。

## 8.4 Design 多形态同源

未来 Design 可能有：

- structured facts；
- document；
- diagram；
- prototype；
- screen flow；
- architecture view；
- acceptance checklist。

这些不是几套不同事实，而是同一 Design Baseline 的不同 representation。

## 8.5 Design Impact Lens

技术/架构负责人不应通过全文 diff、PR 或聊天自行推断“这次 Design 变化到底影响什么”。

Design Impact Lens 是同一 Design facts 的 projection：

`Design Change`
→ `Requirement`
→ `Scenario / Object / Rule`
→ `Decision / Compatibility`
→ `Work / Validation`
→ `Acceptance / Delivery`

同时显示：

- why changed；
- superseded fact / decision；
- unresolved Unknown；
- Evidence source；
- 需要 Human Authority 的真正 trade-off。

Impact Lens 不创建第二套 Design 数据。

---

# 9. Owner：持续负责人能力

HyAgent Owner 是核心产品能力，不是一个聊天 Persona。

Owner 长期负责：

- fresh-read；
- requirement synthesis；
- design；
- professional capability composition；
- engineering solution；
- work breakdown；
- executor selection；
- execution coordination；
- review / rework；
- decision escalation；
- engineering acceptance；
- delivery synthesis；
- experience proposal。

Owner 还必须持续维护 Goal 的 Human-facing operating view：不能让底层执行状态、某个 Provider 或某个 Gate blocker 取代 Goal 的真正主线。

## 9.1 Owner Continuity

切换：

- Model；
- Agent；
- Session；
- Process；
- Machine；
- Human Owner；

都不能让 Goal 责任消失。

## 9.2 Handoff / Delegation

长期支持：

- AI Owner → Human Owner；
- Human Owner → AI Owner；
- Owner → Specialist Reviewer；
- Owner → Engineer takeover；
- Owner → other authorized runtime。

Handoff 改变责任承载者，不改变 Goal identity。

---

# 10. Engineering Workbench

Engineering 是 Goal 的真实工程现场。

长期一等能力包括：

- source / file；
- IDE integration；
- terminal；
- build；
- test；
- static analysis；
- logs；
- diff；
- runtime；
- device；
- CI；
- provider；
- preview；
- deployment；
- performance；
- security；
- evidence capture。

HyAgent 不必重做所有 IDE 功能，但这些真实工程过程不能被产品当作“外部人工步骤”。

## 10.1 Work / Task

描述：要交付什么工程结果。

## 10.2 Execution

描述：某个 Executor 的一次实际尝试。

## 10.3 Executor

可能是：

- Owner Direct；
- Human Engineer；
- Coding Agent；
- Local Agent；
- CI / Builder / Tester；
- Device Worker；
- Deployment Worker；
- Remote Executor；
- specialized tool。

## 10.4 并行与隔离

长期允许非冲突 Work 并行，冲突 mutation 必须隔离。

产品不把 universal one-writer、branch、lease 作为 Human-facing 概念。

## 10.5 Progressive Drill-down

同一份工程事实根据责任层级呈现不同深度：

- 产品负责人：场景结果、风险、Decision、Delivery readiness；
- 技术负责人：Design、Compatibility、Change、Validation、Evidence；
- 工程师/Executor：Task Contract、Execution、Diff、Build/Test/Logs/Device；
- Reviewer：与 Review Authority 直接相关的 Evidence / Deviation / Risk。

这不是四套数据模型，而是同一 Goal/Engineering facts 的不同 projection。

## 10.6 Human Takeover Work Package

Human takeover 不是“打开 Terminal”或“把仓库交给工程师”。

当 Human Engineer 被选为 Executor 或主动接管 bounded Work 时，Engineering Workbench 提供 Work Package：

- why now / parent Goal；
- expected engineering result；
- relevant Current Design；
- Scope / Non-goals；
- Allowed / Forbidden actions；
- source / environment / device target；
- required Validation / Evidence；
- Stop / Escalation condition；
- blocker / previous attempts；
- Owner / result return path。

Desktop 可以直接打开正确 source/IDE/terminal/log/device context，并在当前 Work 下捕获 Human mutation、Observation、Screenshot、Test result。

Human takeover 不改变 Goal Owner responsibility，也不要求 Human 成为 Task dispatcher。

---

# 11. Validation / Evidence

Validation 回答：

> 怎么证明结果满足要求？

Evidence 回答：

> 实际观察到了什么？

长期支持 Evidence：

- source diff / commit；
- build result；
- test report；
- static analysis；
- screenshot / video；
- runtime trace；
- performance data；
- device telemetry；
- deployment state；
- provider readback；
- Human observation；
- external certification / compliance result。

Agent Summary 永远只是解释，不代替 Evidence。

某一种 Validation 暂时不可执行，只能标记其对应证明责任为 blocked；不能自动把整个 Goal 的其他 Requirement/Design/Engineering 工作标记为停止。

---

# 12. Owner Review / REWORK

Owner Review 面向完整 Goal 和用户场景，而不是只看单个执行是否成功。

顶层：

- PASS；
- REWORK；
- HUMAN_DECISION。

REWORK 返回：

- failed condition；
- evidence；
- impact；
- correction expectation；
- next validation。

普通 REWORK 不打扰 Human。

Owner 必须区分：

- **Goal blocker**：当前没有合法推进路径；
- **Work/Validation blocker**：只阻塞一部分责任；
- **support issue**：影响 Evidence 或效率，但不改变产品主线。

## 12.1 Authority-aware Review Package

Product Acceptance、Technical Review、Security Approval、Compliance Approval 不是同一种 Review。

它们共享 canonical Goal/Design/Evidence facts，但 Reviewer 默认看到按 Authority 裁剪的 Review Package：

- why me / why now；
- review target；
- requested authority；
- scope；
- evidence；
- known deviation；
- impact；
- allowed conclusions；
- validity / expiry；
- downstream effect。

Reviewer 不需要重读完整工程历史。Review REWORK 返回 Owner；Reviewer 不成为修复 dispatcher。

---

# 13. Decision Center

Decision Center 只承载 Human 真正值得参与的取舍。

每个 Decision 必须显示：

- 问题；
- 为什么现在必须决定；
- 影响范围；
- 选项；
- Evidence / Preview；
- Owner Recommendation；
- 不做决定的后果；
- Authority；
- conclusion。

长期还要支持：

- organization approver；
- security/compliance approval；
- multi-role review；
- expiration/revisit；
- Decision supersession。

## 13.1 Human Attention / Interruption Explainability

任何由 HyAgent 主动打断 Human 的事项，都必须能回答：

1. 发生了什么；
2. 为什么 Owner/System 不能合法自行继续；
3. 当前缺的是 Authority、业务知识、风险接受还是人工操作；
4. 影响哪个 Goal / Design / Delivery；
5. 有没有合法替代路径；
6. Human 暂不处理会发生什么。

如果只是普通 Build/Test failure、Agent retry、Runner unavailable、Provider 临时故障或已授权 Scope 内的 REWORK，而且 Goal 仍有其他合法推进路径，正确行为不是把它升级成产品 Decision。

Human 应逐步形成稳定信任：

> **HyAgent 一旦主动打断我，这件事确实值得我判断。**

---

# 14. Delivery & Acceptance

Delivery 是 Human 面对完整结果的地方。

优先展示：

1. 可操作 Product / Runtime / Device / Preview；
2. 原始 Goal；
3. Accepted Design；
4. 完成场景；
5. Before / After；
6. Known Limitations；
7. Remaining Risks；
8. Evidence；
9. Owner Engineering Acceptance。

Human 最后选择：

- Accept；
- Reject；
- Scope Change；
- New Requirement；
- Defer。

Reject 后必须判断返回 Requirement、Design、Engineering、Decision 还是新 Goal。

Delivery readiness 来源于场景和 Acceptance 的成立，不等于“所有 Task 都 closed”或“PR merged”。

---

# 15. Professional Capability

这是 HyAgent 从“通用 Agent 产品”走向“专业软件工程解决方案平台”的关键。

长期组织：

`Domain × Scenario × Project × Work`

对象：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience。

## 15.1 Capability Center

长期用户可：

- 查看已安装/启用能力；
- 理解适用范围；
- 查看来源和版本；
- 查看兼容性；
- 查看验证状态；
- 管理组织私有能力；
- 升级/回退；
- 提交 Candidate Experience。

普通 Goal 用户不需要维护完整 Promotion 细节；Capability Maintainer 才进入专业维护视图。

## 15.2 Candidate Inbox / Promotion Queue

Capability Maintainer 的专业工作面不是普通 Goal 首页。

Candidate Inbox 默认显示：

- candidate type；
- source Goal / provenance；
- root cause；
- proposed scope；
- counterexample；
- replay matrix；
- deterministic / semantic validation；
- compatibility；
- target package / version；
- promotion authority；
- later adoption / false positive / deprecation signal。

HyAgent 可以从真实 Goal 自动提出 Candidate、关联既有 Capability、推荐 replay，但不能自动 Promotion。

普通 Goal 用户只看到“本次是否产生可复用 Candidate”以及是否影响当前 Goal。

## 15.3 Experience Growth

真实 Goal 中成功或失败后：

`Observation → Candidate Experience → Replay / Validation → Review → Accepted Capability`

一次成功不自动成为组织经验。

## 15.4 Capability Distribution

长期可演进到：

- built-in capability；
- organization private package；
- partner package；
- marketplace-ready distribution。

但所有能力必须遵守 Authority、Provenance、Compatibility 和 Validation。

---

# 16. Local 产品形态

Local 不是 Demo，而是长期正式产品形态。

用户拥有：

- HyAgent Desktop；
- Local Project Facts；
- Local source/build/test/device；
- optional local model；
- optional external model/provider；
- background engineering capability；
- local credentials/security boundary。

Local 可以独立完成核心 Goal 工作，不要求中央服务才能存在。

用户体验是：

> “HyAgent 就是我工程机上的专业研发工作台。”

---

# 17. Team 产品形态

Team 不是把 Desktop 替换成 Web。

每个用户仍使用 Desktop，但增加共享能力：

- shared Project / Goal / Design；
- shared Decision；
- Review / Approval；
- Delivery；
- shared Evidence metadata；
- team identity；
- team policy；
- remote execution；
- collaboration / handoff；
- project templates；
- private capability packages。

源码和设备可以仍然留在每个工程师本地。

用户体验是：

> “我仍然在自己的 Desktop / Project / Goal 中工作，只是正式事实、协作责任和适当 Evidence 可以共享。”

共享必须区分 Project Shared、Local-only、Private、Organization-controlled 和 External-owned，不以“团队模式”作为所有工程数据默认上传的理由。

---

# 18. Enterprise 产品形态

Enterprise 在 Team 上增加：

- organization / department / project hierarchy；
- enterprise identity；
- organization policy；
- audit / retention；
- private/isolated model access；
- remote executor pools；
- centralized service where needed；
- HA / DR；
- project isolation；
- enterprise provider integration；
- compliance extension；
- organization capability governance；
- portfolio/program governance。

Enterprise 的复杂度不进入普通工程师主界面。

用户体验是：

> “核心工作方式没有变化，只是身份、Policy、Audit、Private Capability、Remote Executor 和组织治理由企业能力支撑。”

普通工程师不应因为进入 Enterprise 版就先学习另一套组织管理 Portal 才能开始 Goal。

## 18.1 Fact Visibility / Ownership

Team / Enterprise 下，重要 Fact/Evidence 必须让用户一眼理解：

- `Project Shared`；
- `Local-only`；
- `Private`；
- `Organization-controlled`；
- `External/provider-owned`。

同时可理解：

- source of truth；
- 谁可读 / 谁可写；
- freshness / provenance；
- synchronization boundary；
- export / retention boundary。

这种可见性是同一 Project/Goal facts 的元信息，不创建“本地 facts”和“云端 facts”两套产品模型。

## 18.2 Policy Explainability

当用户 Action、Provider、Data Egress、Model Context、Deployment 或 Evidence Storage 被 Policy 限制时，用户得到：

- 哪条 Policy；
- 来自 Organization / Project / Goal / Work 哪一层；
- 为什么当前动作不允许；
- 真正受影响的 Work / Fact；
- 是否存在合法 fallback；
- 是否允许 exception / approval；
- 谁拥有 Authority。

Policy block 只阻塞真正受影响的责任，不能把整个 Project/Goal 统一标红。

---

# 19. Provider / Model / Tool Ecosystem

HyAgent 长期不是封闭工具箱。

它需要稳定连接：

- VCS；
- GitHub / GitLab；
- CI；
- artifact；
- IDE；
- issue system；
- model provider；
- local model；
- build toolchain；
- test framework；
- device；
- deployment platform；
- observability；
- docs / knowledge；
- enterprise systems。

原则：

`External Capability != HyAgent Authority`

`External Object != HyAgent Product Object`

未来 API / Plugin / Connector SDK 可以扩展生态，但不能绕开治理。

Provider 的 failure 也不自动成为 Goal 的 failure；影响范围由真正依赖关系决定。

---

# 20. Security / Privacy / Trust

Project 可以定义：

- source 是否出网；
- external model 可见什么；
- secret handling；
- device data egress；
- evidence storage；
- provider mutation；
- production deploy authority；
- destructive action approval。

产品长期支持：

- Local-only；
- Restricted-egress；
- Team shared；
- Enterprise isolated；
- Hybrid。

安全不能等企业版才补，因为 Local 的源码和凭证同样重要。

---

# 21. Reliability / Background / Recovery

长期用户不应该因为：

- Desktop 重启；
- Agent crash；
- Model 切换；
- Network interruption；
- Provider outage；
- remote executor loss；

就失去正式 Goal 和 Design。

用户必须能区分：

- close window；
- minimize/background；
- pause work；
- cancel work；
- stop runtime；
- disconnect provider；
- offline mode。

恢复后继续的是正式事实，不是旧聊天文字。

## 21.1 Partial Degradation / Recovery Experience

局部能力故障时，产品不只显示“失败”，而要给出受影响范围：

- 什么被阻塞；
- 什么仍可继续；
- 哪些 Fact/Evidence 可能 stale；
- 哪些 Work 暂停；
- 是否存在 fallback / alternate provider；
- 哪些授权已经失效；
- 恢复后哪些 Validation 必须重新运行。

重新打开 Desktop 或 Provider 恢复后，用户应看到清晰的 recovery summary：

- 已恢复的 Goal / Work；
- 仍然 blocked 的责任；
- 需要 fresh-read 的事实；
- 需要重新授权的 Action；
- 不受影响且已经继续推进的工作。

不能用一个模糊“同步失败”把所有状态混在一起。

Recovery summary 与 Goal Cognitive Resume 互相关联但不相同：前者说明系统/工作恢复责任，后者说明 Human 需要理解的产品级 meaningful change。

---

# 22. Offline / Degraded Mode

Local 产品长期允许：

- offline project browsing；
- local design work；
- local build/test；
- local agent/model（如果可用）；
- local device；
- queued/suspended provider work。

当 optional provider/model 失败时，产品应说明：

- 什么仍可继续；
- 什么因为缺 fresh fact 暂停；
- 什么需要重新授权；
- 是否需要 Human。

局部故障不自动升级为整个 Goal 的 Human Decision。

一个典型情况是某项 Machine Validation 暂时因 Runner 不可用而 blocked：如果 Requirement Analysis、Product Design、Semantic Review 或其他不依赖该 Runner 的工作仍可合法推进，Owner 必须继续主线，不把 support blocker 提升成整个 Goal 的停止条件。

---

# 23. Portfolio / Program / Organization View

长期团队负责人可以从 Portfolio 层看到：

- Project health；
- active Programs；
- important Goals；
- Decision backlog；
- Delivery readiness；
- major risks；
- capability gaps；
- recurring failure signatures；
- organization policy violations。

Portfolio 是聚合视图，不成为所有项目的统一大状态机。

---

# 24. Product Ownership / Portability

长期用户应该拥有自己的工程事实。

需要支持：

- export；
- backup；
- restore；
- migrate；
- provider rebinding；
- model replacement；
- project relocation；
- capability package backup；
- audit export。

HyAgent 不能把项目价值锁在不可迁移的云端聊天记录里。

---

# 25. Product Upgrade / Compatibility

HyAgent 自身版本升级需要保护：

- Project；
- Goal；
- Requirement Evidence；
- Design；
- Decision；
- Evidence refs；
- Experience；
- Skill packages；
- Provider bindings。

必须支持：

- schema/version evolution；
- migration；
- compatibility warning；
- rollback where practical。

---

# 26. 长期核心对象

最终产品至少稳定以下对象：

- Organization；
- User / Principal；
- Project；
- Portfolio；
- Program；
- Goal；
- Requirement Evidence；
- Product Requirement；
- Design Baseline；
- Decision；
- Work / Task；
- Execution / Action；
- Change；
- Validation；
- Evidence；
- Review；
- Engineering Acceptance；
- Delivery；
- Human Product Acceptance；
- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Guard；
- Experience；
- Learning Candidate；
- Project Profile；
- Policy；
- Provider Binding；
- Executor Capability。

`Plan & Progress`、Dashboard、Timeline、Workspace Tab、Since-last-visit Digest、Design Impact Lens、Review Package、Takeover Package、Candidate Inbox 都是上述正式事实的 projection / work surface，不新增第二套 canonical object。

并保持：

`Goal != Task != Execution`

`Requirement Evidence != Product Requirement`

`Design != Decision`

`Validation != Evidence`

`Review != Acceptance`

`Engineering Acceptance != Human Product Acceptance`

`Skill != Prompt`

`Experience != Chat History`

`Human Correction != Accepted Global Rule`

`Product Progress != Task Completion Percentage`

`Support Blocker != Goal Blocker`

---

# 27. 目标产品与实现阶段分离

Product Design V3 不再写“这个不是 Slice 0 所以先不算产品能力”。

相反：

- 目标产品先完整定义；
- Roadmap 再确定成熟顺序；
- Architecture 从一开始保护已 Accepted 长期不变量；
- Slice 只实现必要最小能力；
- 每个 Slice 用真实使用决定下一步成熟度。

例如：

- Team 是长期产品要求，但 Slice 0 可以 `NONE`；
- Professional Capability 是长期战略能力，Slice 0 只需 `MINIMUM`；
- Owner Continuity 是长期核心不变量，Slice 0 必须 `USABLE`；
- Enterprise HA 属于 SCALE，Slice 0 可以 `NONE`；
- API/Marketplace 属于 ECOSYSTEM，但 Core semantic 不能阻断未来扩展。

同样：

- 某个 Runner/Provider 当前不可用，只能影响依赖它的 Validation；
- 某个 Machine Gate 暂时 blocked，不代表 Product Requirements / Product Design 不能继续；
- Support Work 不拥有把 Product Mainline 改写成自己的 Authority。

---

# 28. Product Learning / Human Alignment

HyAgent 不能只在一次 Goal 中把问题修对，还要从真实开发、Human Correction、REWORK、Failure、Success 和 Acceptance 中逐步形成更好的工程方法。

产品目标不是“自动修改自己”，而是：

> **把真实工程实践转化为受治理、可验证、可淘汰、可复用的专业经验。**

## 28.1 Product Learning 不等于 Memory

Memory 解决“系统记得什么”。Product Learning 解决：

- 哪些真实事件值得提炼；
- 根因是什么；
- 是否可跨场景复用；
- 应形成 Failure Signature、Guard、Pattern、Validation Recipe 还是 Experience；
- 经过哪些 Replay / Validation 才能 Promotion；
- 后续 Goal 什么时候应该自动应用。

因此：

`Chat History != Learning`

`一次成功 != Accepted Experience`

`一次失败 != Global Rule`

## 28.2 Human Correction 的产品行为

当 Human 明确纠正系统理解、产品方向、范围或 Acceptance 时：

1. 先完成当前 Goal 的 Impact Reconciliation；
2. 做 Failure Attribution；
3. 高影响 Correction 可形成 Learning Candidate Proposal；
4. Candidate 明确 Scope、Counterexample、Replay；
5. 经过 Validation / Review 后才能 Promotion。

Human 默认不需要额外填写经验表单。

## 28.3 Human Intent Alignment Guard

Requirement、Product、Architecture 等高影响工作进入 Baseline / Human Gate 前，Owner Workspace 静默判断：

- Authority：Correction / Decision / Requirement / Preference / Example / Question；
- Semantic Layer：Vision / Target Product / Release / Architecture / Detailed Design / Task / Evidence；
- Time Horizon：Long-term Target / Current Stage / Current Task / Temporary Constraint；
- Impact Scope：Artifact / Goal / Project / Product / Governance / Domain / Organization。

Guard 双向防止：

- **Myopia**：当前 Slice / Task / Implementation Constraint 污染长期 Target Product；
- **Over-expansion**：长期考虑错误扩大明确 bounded task。

`RE-HUM-011` 进一步暴露第三类需要学习的执行偏航：support work / Gate blocker 抢占真正 Goal mainline。它先作为 self-hosting Evidence/Candidate 进入后续 Product Learning Review，不因一次实例直接升级为全局 Accepted Guard。

只有不同解释会改变产品价值、范围、风险或 Acceptance 时才请求 Human。

## 28.4 Learning Candidate 类型

Product Learning 至少区分：

- **Failure Signature**：怎样识别这类问题；
- **Guard**：怎样在 Gate 前阻止同类错误；
- **Pattern**：正确设计/治理方式；
- **Validation Recipe**：怎样重复证明；
- **Experience**：真实实践形成的可复用结论与边界。

这些对象互相关联，但不能混成一个“经验文本”。

## 28.5 Scope 与 Promotion

Candidate 至少支持：

`PROJECT / SCENARIO / DOMAIN / PRODUCT / GOVERNANCE / ORGANIZATION`

Promotion 继承 `LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`，允许 `REJECTED`，并至少检查：

- provenance；
- root cause；
- scope；
- counterexample；
- historical/real replay；
- deterministic validation（适用时）；
- semantic review；
- Authority。

## 28.6 Desktop 中的位置

Product Learning 不新增一个抢占主工作流的大首页。

普通用户仍围绕：

`Project → Goal → Design → Engineering → Decision → Delivery`

Learning 主要出现在：

- Goal Review / Timeline 的“可复用经验候选”；
- Capability Center；
- Project/Organization Failure Signature；
- Owner Gate Guard；
- Domain Maintainer 的 Promotion Queue。

只有需要 Human/Organization Authority 的高影响 Promotion 才进入 Decision Center。

## 28.7 Self-hosting

HyAgent 自身开发长期使用同一 Product Learning Loop。

Dogfooding 事件可以形成 Evidence/Candidate，但不能自动成为所有用户项目的规则。

本轮已存在：

- `FS-HORIZON-COLLAPSE-001`；
- `G-HORIZON-SEPARATION-001`；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`；
- `EXP-HYAGENT-SELF-001`。

`RE-HUM-011` 新暴露的 Mainline Displacement 风险继续作为 Candidate Evidence 处理，先通过更多实际 Goal replay，再判断形成 Failure Signature / Guard / Pattern 的合适类型与作用域。

## 28.8 Realization 方向

- Slice 0：Human Correction durable capture、Impact Reconciliation、Learning Candidate proposal、Project-level Candidate；
- Slice 1：Project 内 Replay、Owner Gate Guard、Candidate Queue、Team Review；
- Slice 2：Cross-project replay、Domain/Scenario scope、Capability integration、Validation Recipe；
- Slice 3+：Organization promotion policy、private capability/experience、audit、retirement、compatibility。

Roadmap 只决定成熟顺序，不改变 Product Learning 是长期产品能力这一事实。

## 28.9 成功指标

最重要的长期指标不是生成多少经验文档，而是：

> **同类错误从 Human 在 Gate 后发现，逐步前移到 Owner/系统在提交 Human 前发现。**

同时观察 Human 重复纠偏次数、Correction 传播完整性、Guard false positive/false negative、跨场景 Replay、Accepted Pattern 后续真实使用以及失效经验的 Deprecated/Superseded。

---

# 29. 对后续 Internal Architecture 的约束

Architecture 恢复后必须证明：

- 可以同时支撑 Local / Team / Enterprise；
- Desktop 是正式入口但 Owner continuity 不依赖 UI Session；
- Project 可多 repo、多 device、多 provider；
- Project Onboarding 可从自动发现形成 Usable Project Baseline；
- Goal 可长运行、可跨 Executor；
- Goal Intake 可 synthesis-first，不需要先拆 Task；
- Goal Operating View / Plan & Progress 可以由 durable facts 投影，而不是另建不可追溯状态；
- Goal Cognitive Resume 可由 durable meaningful events / facts 生成；
- Goal Type-aware Projection 不要求复制多个核心 lifecycle；
- Design Impact Lens 可从同一 Design/traceability facts 投影；
- Human takeover package 不要求 Human 接管 Goal responsibility；
- Authority-aware Review Package 可共享 Evidence 但按 Authority 投影；
- Fact Visibility / Ownership 和 Policy Explainability 可成立；
- Capability Candidate Inbox / Promotion Queue 不成为第二套 Experience lifecycle；
- Design / Evidence / Decision 可 durable；
- Human interruption classification / explainability 可实现；
- partial degradation 不把局部故障扩大成全局停止；
- local-only/restricted-egress 可成立；
- Provider/Model 可替换；
- Remote/Distributed execution 可后置增加；
- Capability package / experience lifecycle 可增长；
- Human Correction / Learning Candidate / scoped Promotion 可以增长，而不依赖单一 Agent Memory；
- Product facts 可迁移/备份；
- 不需要用当前 Slice 的实现捷径或支撑 Gate blocker 推翻长期产品模型。

每个核心 Architecture Boundary 必须 `satisfies: [PR-*]`。

---

# 30. Role Journey / User Operating Model Reconciliation

六类角色共享同一产品与生命周期，只是默认 projection 和需要 Human Authority 的位置不同。

## 30.1 产品 / 项目负责人

默认日常路径：

`Open Desktop → Home Attention → Goal Resume → Current Understanding / Scenario Progress → scarce Decision → Delivery → Product Acceptance`

系统静默完成 fresh-read、meaningful change synthesis、普通 REWORK、Background Work 汇总；Human 不需要读 Task/PR/Agent/CI 才知道产品进展。

## 30.2 技术 / 架构负责人

默认路径：

`Goal → Requirement & Design → Design Impact → Compatibility / Risk → Evidence → Technical Decision/Review`

重点是 why changed / impacted what / superseded what / implementation drift，而不是 PR 文件列表。

## 30.3 一线工程师 / Human Executor

默认路径：

`Goal → Engineering → bounded Takeover Package → IDE/Terminal/Device → Validation/Evidence → Result → Owner Review/REWORK`

Human 接管的是 Work，不是整个 Goal coordination。

## 30.4 Capability Maintainer

默认路径：

`Capability → Candidate Inbox → Scope/Root Cause → Replay/Validation → Compatibility → Promotion/Reject/Deprecate`

普通 Goal 用户不承担该治理负担。

## 30.5 Reviewer / Approver

默认路径：

`Attention/Deep Link → Authority-aware Review Package → Evidence/Impact → Approve/Reject/REWORK`

首先回答 why me / why now / what can I decide。

## 30.6 Team / Organization Admin

默认路径：

`Organization/Project Admin → Identity/Policy/Data Boundary/Provider/Executor/Audit/Capability`

Admin 保证平台规则，不替 Goal Owner 判断产品设计与验收。

---

# 31. Desktop-native Working Set

Multi-window / Multi-monitor 不是独立卖点，而是角色真实工作方式：

- 产品负责人：Goal Overview + Delivery Preview / Decision；
- 架构负责人：Design Baseline + Impact Lens + Evidence；
- 工程师：Work Package + Source/IDE + Terminal/Logs/Device；
- Maintainer：Candidate + Replay Matrix + source Goal；
- Reviewer：Review Package + Evidence/Preview；
- Admin：Policy + affected Work/Project + Audit。

窗口可以 detach，但共享同一 Project / Goal / Authority Context；切换、关闭、恢复窗口不制造新的 canonical state。

Desktop 需要支持 Deep Link、Workspace Restore、Keyboard/Command、Background Work、External IDE/Tool Handoff，使用户真正把 HyAgent 当工程工作台，而不是聊天容器。

---

# 32. Role Journey Replay

## 32.1 Huayan Feature 类 Goal

- 产品负责人以用户场景/最终体验看 Progress；
- Human Correction 先进入 Impact Reconciliation；
- 技术负责人通过 Design Impact Lens 看受影响对象、规则和兼容；
- Human Engineer 接管 Qt/QML/Runtime 等具体 Work 时只接 bounded package；
- Delivery 回到可操作产品；
- Learning Candidate 不抢普通 Goal 主线。

结果：新增 Role Journey 行为与 Feature Goal 相容。

## 32.2 HyRemoteView Diagnosis 类 Goal

- Goal projection 使用 Symptom/Hypothesis/Experiment/Root Cause/Candidate Fix/Regression；
- 局部 Runner/Device/Provider 故障只阻塞依赖实验；
- Human Engineer 接管现场诊断有 Work Package；
- Reviewer 看针对 Root Cause/Fix 的 Evidence Package；
- Resume 告诉用户哪些假设已排除、哪些 Evidence 改变了判断。

结果：新增 Role Journey 行为与 Diagnosis / Partial Degradation 相容。

## 32.3 HyAgent Self-hosting

- Runner/validator blocker 不拥有 Product Mainline；
- Role Journey Review 在无 Human Decision 时继续；
- Resume 必须让 Human 看见当前产品主线，而不是支撑流噪声；
- RE-HUM-011 仍只是 Product Learning Candidate Evidence，不自动 Promotion。

结果：新增设计没有破坏 Product Learning / Mainline Separation。

---

# 33. 当前 REWORK Gate

Product Design V3 当前仍是 **产品主线 ACTIVE / HUMAN REVIEW NOT YET READY**。

已完成：

1. Long-term Requirement Registry V2；
2. Target Requirement ↔ Product Design V3 ↔ Realization Profile traceability；
3. Local Individual、Team Collaboration、Enterprise Governance、Professional Capability Reuse、Distributed/Remote Engineering Reference Cases；
4. Product Learning / Human Alignment 物理收敛回主 Product Design；
5. Registry / Mapping / Validator 恢复单一 canonical main source；
6. Human Alignment Guard 五类 semantic replay；
7. Requirement/Product duplicate semantics、provenance、traceability Review；
8. Main Baseline Physical Consolidation：PASS；
9. `RE-HUM-011` 已触发 Product Mainline Reconciliation；
10. Huayan Feature / HyRemoteView Diagnosis / HyAgent Self-hosting replay 已验证 Goal Operating View、Goal Type-aware Projection、Human Interruption Explainability、Partial Degradation / Recovery；
11. Goal Operating Workspace、Scenario-first Progress、Goal Type-aware Projection、Human Interruption Explainability、Partial Degradation / Recovery 已收敛进长期主 Product Design；
12. 六类 Role Journey 已深化为完整 User Operating Model；
13. Project Onboarding 已从 connector/setup 扩展为 `Usable Project Baseline` journey；
14. Goal Intake、Cognitive Resume、Design Impact Lens、Human Takeover Work Package、Authority-aware Review Package、Candidate Inbox、Fact Visibility/Ownership、Policy Explainability 已回收长期主 Product Design；
15. Multi-window / Multi-monitor 已落到各角色真实 Working Set，而不是停留在抽象功能词；
16. Role Journey 新增行为已通过 Huayan Feature、HyRemoteView Diagnosis、HyAgent Self-hosting 三类语义 replay，当前没有发现新的 Human Product Direction 冲突。

当前 Product Mainline 下一责任：

1. 更新 Requirement Registry expected count 与 Traceability，保持单一主基线；
2. 对新增 `PR-PROJ-007`、`PR-REQ-004`、`PR-DES-004`、`PR-ENG-009`、`PR-VER-006`、`PR-CAP-009`、`PR-SEC-007/008`、`PR-UX-010` 做 duplicate / overlap / horizon / authority semantic review；
3. 检查 Supporting Product Documents 的旧 V1 / Slice 0 Authority 漂移；
4. 对完整 PRD V2 / Product Design V3 做新的 Owner Semantic Review；
5. 只有 Product Model、Role Journey、Traceability、Semantic Review 均收敛后，才形成 Human Long-term Product Review Candidate。

并行支撑流：deterministic machine validation / Product Learning Promotion。其阻塞只影响相应 Gate Evidence，不拥有 Product Mainline 调度权。

Internal Architecture、Technology Selection、Detailed Design、Implementation WBS 在 Human Product Gate 前继续 HOLD。