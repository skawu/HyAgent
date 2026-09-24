# HyAgent 端到端长期产品 Journey V1

> 状态：**SUPPORTING PRODUCT JOURNEY / CURRENT WITH V3**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Parent：#84  
> Authority：**EVIDENCE / REPLAY ONLY — 不拥有独立 Product Requirement / Product Design Authority**

---

## 1. Journey 目的

本文验证 HyAgent 是否从 Human 第一次进入一个真实 Project，到 Goal、Design、Engineering、Decision、Delivery、Human Product Acceptance 与 Learning 形成连续产品体验，而不是一组孤立对象、页面或 Agent 活动。

稳定责任链：

`Intent → Understanding → Design → Engineering → Evidence → Review/REWORK → Decision（必要时）→ Delivery → Human Acceptance → Learning`

普通用户稳定心智：

`Project → Goal → Design → Engineering → Decision → Delivery`

不同 Goal Type、责任角色和风险水平拥有不同 projection，但不能复制出平行生命周期。

---

## 2. Journey 0 — Create / Import Project

Human 选择本地工程、Source Provider、已有共享 Project、设计资料或 Project Template。

HyAgent 默认：

1. Connect / Select Sources；
2. Automatic Discovery；
3. Proposed Project Profile；
4. High-impact Unknown / Conflict Review；
5. Security / Egress Boundary；
6. 形成 `Usable Project Baseline`。

Human 只处理机器无法合法决定的高影响 Unknown、Conflict 与安全边界，不重新录入可发现的 repository/build/test/docs/runtime/device facts。

成功不是“所有配置表单完成”，而是一个真实 Goal 已可在明确 Project facts 与边界下开始。

对应：`PR-PROJ-007`。

---

## 3. Journey 1 — Goal Intake

Goal 可以来自 Human 表达、附件、Issue、Incident、Runtime/Device observation、Delivery feedback 或合法 automation trigger。

HyAgent 默认：

`Raw Intent / Evidence`
→ `Current Understanding`
→ `high-impact Unknown / Conflict only`
→ `Design / Solution Path`
→ `Work`

Human 不需要先拆 Task；Owner 不允许把 Goal Intake 退化为 `Prompt → Task list → Agents start`。

对应：`PR-REQ-004`、`PR-G-001`、`PR-REQ-002/003`。

---

## 4. Journey 2 — Understanding → Current Design

Owner 结合 Project Facts、Requirement Evidence、Domain Capability、Existing Design/ADR 形成 Current Design Baseline。

Human 默认理解：

- 解决什么；
- 为什么这样设计；
- 哪些用户场景成立；
- Scope / Non-goals；
- compatibility；
- acceptance；
- unresolved unknown / risk。

新 Evidence 导致设计变化时，Design Impact Lens 说明：

`Design Change → Requirement → Scenario/Object/Rule → Decision/Compatibility → Work/Validation → Acceptance/Delivery`

而不是让技术负责人通过全文 diff 或 PR 自行恢复影响链。

对应：`PR-DES-004`。

---

## 5. Journey 3 — Engineering without Human Dispatch

Owner 将当前 Design 组织成 Work，选择 Human/Agent/CI/Device/Remote 等合法 Executor。

普通 Human 仍在 `Plan & Progress` 看 Scenario-first / Outcome-first Progress；工程角色才下钻 Engineering Workbench。

Human Engineer 接管时收到 bounded Takeover Work Package：

- why now / parent Goal；
- expected result；
- relevant Design；
- Scope / Non-goals；
- Allowed / Forbidden actions；
- target/environment；
- Validation / Evidence；
- Stop / Escalation；
- previous attempts；
- Owner return path。

Human takeover != Goal ownership takeover。

对应：`PR-ENG-009`。

---

## 6. Journey 4 — Ordinary REWORK

普通 Build/Test/Experiment failure 若仍在已授权 Goal / Scope / Risk Boundary 内：

1. Evidence 进入 Goal；
2. Owner 判断原因和影响；
3. 更新 Work / Validation / Progress；
4. 继续合法 REWORK；
5. Human 只看到真正影响产品结果的状态变化。

普通 REWORK 不创建 Human Decision。

---

## 7. Journey 5 — New Evidence changes the problem

当 Human Correction、现场事实或工程 Evidence 证明既有理解/设计错误：

1. 保存 Requirement Evidence；
2. Impact Reconciliation；
3. 更新 Current Understanding；
4. 标记 superseded fact / design；
5. 传播到 Work / Validation / Acceptance；
6. 只有缺 Human Authority 时才生成 Decision；
7. 判断是否形成 Learning Candidate。

不能只在旧文档末尾追加补丁并继续执行旧 Task。

---

## 8. Journey 6 — Scarce Human Decision / Review

Decision 只在 Owner/System 没有合法 Authority 继续时出现。

Review / Approval 根据不同 Authority 使用同一底层 facts/Evidence 的不同 Review Package：

- why me / why now；
- target；
- requested authority；
- scope；
- Evidence；
- known deviation；
- impact；
- allowed conclusions；
- validity / expiry；
- downstream effect。

Product Acceptance、Technical Review、Security Approval、Compliance Approval 不混成一种审批。

对应：`PR-VER-006`、`PR-DEC-*`。

---

## 9. Journey 7 — Partial Degradation / Recovery

Runner、Device、Provider、Model、Network、Remote Executor 或 telemetry 故障时：

- 只阻塞真正依赖它的 Work / Validation；
- unaffected Requirement / Design / Engineering / Review 继续；
- stale Fact/Evidence 明确；
- fallback / alternate path 明确；
- re-authorization / re-validation obligation 明确。

只有整个 Goal 已无合法推进路径，或恢复需要 Human Authority/physical action，才提升 Human attention。

保持：`Support Blocker != Goal Blocker`。

---

## 10. Journey 8 — Handoff / Responsibility Change

Owner Handoff 改变责任承载者，不改变 Goal identity。

Engineer / Executor Handoff 继续保留 Work Contract、Design Context、Evidence、Stop Conditions 和 next meaningful responsibility。

接手者不需要重读完整 Chat / Agent log 恢复上下文。

---

## 11. Journey 9 — Leave / Resume

Human 可以关闭窗口、切换 Project/Goal、离开数小时/数天，而已授权长期责任不随 UI Session 消失。

重新进入 Goal 时需要同时看到：

### Recovery Summary

- background work status；
- recovered/blocked responsibility；
- stale facts；
- re-authorization；
- re-validation。

### Cognitive Resume / Since-last-visit

- important Evidence / Correction；
- Current Understanding change；
- Design Baseline change；
- key Validation；
- Risk / Decision；
- blocker change；
- Delivery readiness change；
- 当前第一件有产品意义的事情。

后者不是 Timeline / Agent log 摘要。

对应：`PR-UX-010`。早期“无需新 Requirement ID、仅深化 PR-UX-005”的判断已被当前主 PRD supersede。

---

## 12. Journey 10 — Delivery / Human Product Acceptance

Owner Engineering Acceptance 成立后形成 Delivery。

Human 优先面对真实结果：

- Feature：可操作产品 / Preview；
- Diagnosis：原始现象是否消失及回归/长稳；
- Migration：真实迁移、compatibility、rollback；
- Release：真实 release/deploy readiness；
- Product Design：完整 Target Product / Requirement traceability / semantic evidence。

然后看 Original Goal、Accepted Design、completed scenarios、Known Limitations、Evidence、Remaining Risks。

Human Product Acceptance 与 Engineering Acceptance 分离。

---

## 13. Journey 11 — Human Reject

Human Reject 不直接生成“修复反馈”Task。

Owner 先判断属于：

- Requirement misunderstanding；
- Design failure；
- Engineering defect；
- missing validation；
- Decision revisit；
- Scope Change；
- New Requirement。

然后回到正确层级执行 Impact Reconciliation / REWORK。

---

## 14. Journey 12 — Learning

真实 Goal 可提出：

- Failure Signature；
- Guard；
- Pattern；
- Validation Recipe；
- Experience Candidate。

普通 Goal 用户不承担 Promotion 治理。

Capability Maintainer 使用 Candidate Inbox / Promotion Queue 处理 scope、counterexample、replay、validation、compatibility、version、Authority 与 adoption/deprecation signals。

对应：`PR-CAP-009`。

---

## 15. Team / Enterprise Continuity

Team / Enterprise 增加 Shared Facts、Identity、Policy、Audit、Remote Executor、Private Capability、Compliance extension 等能力，但普通用户仍围绕同一 Desktop / Project / Goal 工作。

用户可理解重要 Fact/Evidence 是：

`Project Shared / Local-only / Private / Organization-controlled / External/provider-owned`

Policy 阻塞时能理解 Policy 来源、affected scope、fallback、exception/approval 与 Authority。

对应：`PR-SEC-007/008`。

---

## 16. Desktop-native Working Set

Desktop 不是 Web Chat 外壳。真实长期工作允许：

- Goal Overview + Delivery/Decision 多窗口；
- Design Baseline + Impact Lens + Evidence 并排；
- Work Package + IDE + Terminal/Logs/Device；
- Candidate + Replay + source Goal；
- Review Package + Evidence/Preview；
- Policy + affected Work/Project + Audit。

窗口共享同一 Project/Goal/Authority Context，不建立新 canonical state。

---

## 17. Current Supporting Journey Review

本 Supporting Journey 当前 Review：**PASS**。

PASS 只表示：端到端 Journey 与当前主 PRD V2 / Product Design V3 没有发现新的 P0 产品模型冲突；它**不等于** Human Long-term Product Gate PASS。

已完成的历史 Gap reconciliation：

- Resume → `PR-UX-010`；
- Low-burden Onboarding → `PR-PROJ-007`；
- Goal Intake → `PR-REQ-004`；
- Design Impact → `PR-DES-004`；
- Human Takeover → `PR-ENG-009`；
- Authority-aware Review → `PR-VER-006`；
- Capability Queue → `PR-CAP-009`；
- Fact Visibility / Policy Explainability → `PR-SEC-007/008`。

顶层 Gate 不再使用 `PASS CANDIDATE`。Candidate 只用于 Artifact / Experience 生命周期。

当前没有 `HUMAN_DECISION`。

Internal Architecture 继续 HOLD。