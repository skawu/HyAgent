# HyAgent 端到端长期产品 Journey V1

> 状态：**CANDIDATE / PRODUCT MAINLINE REVIEW**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Parent：#84  
> 目的：从 Human 第一次进入 Project 到最终 Product Acceptance，再到后续复用，验证 HyAgent 是否真正形成连续产品体验，而不是一组对象和页面。

---

## 1. Journey 不是固定流水线

HyAgent 的长期闭环不是要求每个 Goal 机械经过完全相同的页面或状态。

稳定的是责任：

`Intent → Understanding → Design → Engineering → Evidence → Review/REWORK → Decision（必要时）→ Delivery → Human Acceptance → Learning`

不同 Goal Type、不同风险、不同角色会有不同 projection，但不能跳过必要 Authority / Evidence / Acceptance。

---

## 2. Journey 0 — 第一次进入一个真实 Project

### Human 行为

打开 HyAgent Desktop，选择本地工程、远程 Provider、已有共享 Project、设计资料或 Project Template。

### HyAgent 行为

主动建立 Candidate Project Facts：

- product / scope；
- repositories / assets；
- docs / design / ADR；
- build / test / CI；
- runtime / device / deployment；
- provider / model / tool capability；
- security / egress / policy；
- known risks / failures；
- applicable Domain / Capability。

### Human 只处理

- source/design truth conflict；
- high-impact unknown；
- data egress；
- destructive action authority；
- acceptance boundary。

### 成功状态

不是“所有配置完成”，而是：

> **Project 已 Goal-ready：至少一个真实 Goal 可以在明确事实和边界下开始。**

---

## 3. Journey 1 — Human 提出 Goal

Human 可以：

- 在 Home 直接描述目标；
- 在 Project 中 New Goal；
- 从 Issue / Incident / Requirement Evidence 创建；
- 从 Device/Runtime 现象创建 Diagnosis Goal；
- 从已有 Delivery / Feedback 创建新 Goal。

Goal 首先保留 Original Intent / Evidence，而不是立刻把 Human 语言翻译成 Task list。

HyAgent 形成 Current Understanding：

- actual problem；
- target user；
- current / desired state；
- scope / non-goals；
- constraints；
- acceptance；
- important unknowns。

Human 可在 Goal Overview / Requirement & Design 中快速校正。

---

## 4. Journey 2 — Understanding 变成 Current Design

Owner 结合 Project Facts、Domain Capability、Existing Design/ADR、Requirement Evidence 形成 current Design Baseline。

Human 默认需要理解的是：

- 解决什么；
- 为什么这样设计；
- 哪些用户场景成立；
- 哪些边界不做；
- 哪些取舍尚未决定；
- 怎样证明成功。

复杂 Design 可以有 Document / Diagram / Prototype / Structured Facts / Diff 等不同 representation，但只有一个 current baseline。

如果没有真正产品/架构/风险取舍，Human 不需要逐项批准 Owner 的普通设计细节。

---

## 5. Journey 3 — Engineering 开始，但 Human 不成为 Dispatcher

Owner 将 Design 组织成 Work / Task，并选择合适 Executor / Tool / Human Engineer。

普通 Human 的 Plan & Progress 仍按场景/结果显示。

工程人员下钻：

- Task Contract；
- source / IDE；
- terminal；
- build / test；
- device / runtime；
- diff / logs；
- validation / evidence。

Owner 持续判断：

- result 是否满足 Work；
- Work 是否仍符合 Goal / Design；
- 是否 REWORK；
- 是否需要 Human Decision；
- 是否影响 Delivery readiness。

Human 不承担：

- 失败后的“继续”；
- Executor 消息转发；
- 手工整合多个结果；
- 每次重试许可（除非 Authority 要求）。

---

## 6. Journey 4 — 普通 REWORK

例：Feature 的兼容测试失败，Diagnosis 的一个假设被证伪，Migration 的转换脚本对一个样本失败。

如果仍在已接受 Goal / Scope / Risk Boundary 内：

1. Evidence 进入 Goal；
2. Owner 判断原因和影响；
3. 更新 Plan / Work / Validation；
4. Executor/Owner 继续；
5. Human 默认只看到场景状态变成 REWORK / Risk change。

普通 REWORK 不创建 Human Decision。

---

## 7. Journey 5 — 新 Evidence 改变了问题

Human 补充新需求、现场事实与原理解冲突，或工程 Evidence 证明 Design 假设错误。

产品行为：

1. 保存新的 Requirement Evidence；
2. 触发 Impact Reconciliation；
3. 标记被影响的 Understanding / Scenario / Rule / Acceptance / Design / Work；
4. 旧结论 Superseded；
5. 重新形成 current Design Baseline；
6. 如果影响产品价值/范围/长期架构/高风险 Authority，再生成 Decision。

不能只是把新输入追加到文档末尾，然后继续执行旧 Task。

---

## 8. Journey 6 — 真正的 Human Decision

只有在 Owner/System 没有 Authority 合法决定时进入 Decision Center。

典型：

- product value / scope；
- long-term architecture trade-off；
- destructive / irreversible action；
- security / compliance；
- acceptance conflict；
- Human-reserved choice。

Human 看到：

- question；
- why now；
- why Human；
- options；
- impact；
- Evidence / Preview；
- Owner Recommendation；
- consequence of defer。

Decision 结束后影响传播回 Design / Work / Acceptance，不创建一条与原 Goal 脱离的新聊天线程。

---

## 9. Journey 7 — 局部能力失败但 Goal 继续

例：

- GitHub Actions Runner unavailable；
- Device temporarily offline；
- external model unavailable；
- CI Provider outage；
- remote executor lost；
-某项 telemetry stale。

HyAgent 将 failure 限制在真正依赖它的责任：

- affected Work / Validation blocked；
- unaffected Design / Engineering / Review continue；
- stale Fact/Evidence 标记；
- fallback/alternate capability（如存在）；
- recovery obligations 明确。

只有当整个 Goal 没有合法推进路径，或恢复必须 Human Authority / physical action 时，才提升 Human attention。

---

## 10. Journey 8 — Human / Owner / Executor Handoff

### Owner Handoff

AI Owner ↔ Human Owner ↔ Specialist Owner 改变责任承载者，不改变 Goal identity。

接手方得到 durable facts：

- Original Intent；
- Current Understanding；
- Design；
- Plan / Progress；
- Decisions；
- Work / Evidence；
- Risks；
- next meaningful responsibility。

不要求读完整聊天恢复上下文。

### Engineer Handoff

Executor 变化同样保留 Task Contract / workspace / evidence / stop conditions。

---

## 11. Journey 9 — 离开并回来

Human 可以：

- close window；
- minimize/background；
- pause；
- switch Project；
- switch Goal；
- leave for hours/days。

回来后产品不只“恢复窗口”，还应回答：

- 我离开后发生了什么重要变化；
- 哪些 Goal 已推进；
- 哪些 Decision 新出现；
- 哪些 Work/Validation blocked/recovered；
- 哪些 Delivery ready；
- 哪些 Fact/Evidence 已 stale；
- 我现在第一件值得关注的事是什么。

这一点比恢复 Chat history 更重要。

---

## 12. Journey 10 — Delivery Ready

Owner Engineering Acceptance 成立后形成 Delivery。

Human 首先面对真实结果：

- Feature：可操作产品/Preview；
- Diagnosis：真实设备/Runtime + 原现象是否消失；
- Migration：真实迁移结果 + rollback/compatibility；
- Release：真实 release/deploy readiness；
- Product Design：完整 Target Product / Requirement traceability / Review evidence。

然后看：

- Original Goal；
- Accepted Design；
- completed scenarios；
- known limitations；
- Evidence；
- remaining risks。

Human 做 Product Acceptance。

---

## 13. Journey 11 — Human Reject

Human Reject 后系统不简单生成“修复用户反馈”的 Task。

Owner 先判断 Reject 类型：

- Requirement misunderstanding；
- Design failure；
- Engineering defect；
- missing validation；
- Decision needs revisit；
- Scope Change；
- New Requirement。

然后返回正确层级做 Impact Reconciliation / REWORK。

---

## 14. Journey 12 — Goal 完成后的 Learning

真实 Goal 可以产生：

- Failure Signature；
- Guard；
- Pattern；
- Validation Recipe；
- Experience Candidate。

普通用户只需要知道“有一个可复用经验候选”以及是否会影响当前/未来 Goal。

Maintainer 才进入 Scope / Counterexample / Replay / Validation / Promotion。

Human Correction / Failure / Success 不自动成为全局规则。

---

## 15. Team / Enterprise 下 Journey 不变形

### Team

新增：shared Project/Goal/Design/Decision/Review/Delivery、handoff、shared Evidence metadata、remote executor。

### Enterprise

新增：identity、policy、audit、private capability、isolated model、remote executor pool、compliance extension。

但普通用户仍走：

`Project → Goal → Design → Engineering → Decision → Delivery`

Policy/Compliance 只有真正影响当前 Goal 时才进入主路径。

---

## 16. Journey Review 发现

### J-GAP-001 — Resume 不只是 Workspace Restore

现有 `PR-UX-005 Workspace 恢复` 需要在 Product Design 中进一步解释为：

> 恢复正式工作状态 + 提供 Human-legible meaningful change summary。

无需新建 Requirement ID，可作为 `PR-UX-005` 的 Target Acceptance/设计深化。

### J-GAP-002 — Goal Creation 来源应多样，但不改变 Goal

Goal 可以来自 Human chat、Issue、Incident、Runtime/Device observation、Delivery Feedback、Automation Trigger。

现有 `PR-G-001 / PR-GOAL-004 / PR-ENG-008` 足以承载，不新增 Requirement。

### J-GAP-003 — Blocked 需要分层

产品需要稳定区分 Goal blocked / Work blocked / Validation blocked / Waiting Authority / Waiting External Condition。

`PR-NFR-006 + Product Design` 已可承载，不新增 Requirement。

### J-GAP-004 — Handoff 必须显示“下一责任”

现有 `PR-ROLE-005 Owner Handoff / Delegation` 应在产品细节中明确：接手者必须知道当前 next meaningful responsibility，不要求重读历史。

无需新 Requirement。

---

## 17. 端到端 Product Gate

当前 Journey replay 结论：

- Goal-first：PASS CANDIDATE；
- Human-not-dispatcher：PASS CANDIDATE；
- Current Understanding / Design continuity：PASS CANDIDATE；
- Scenario-first Progress：PASS CANDIDATE；
- Human Decision scarcity/explainability：PASS CANDIDATE；
- REWORK / Correction：PASS CANDIDATE；
- Partial Degradation：PASS CANDIDATE；
- Handoff / Resume：PASS WITH DETAIL GAP；
- Delivery / Reject：PASS CANDIDATE；
- Learning：PASS CANDIDATE；
- Local → Team → Enterprise continuity：PASS CANDIDATE。

`NEW PRODUCT REQUIREMENT ID = NOT REQUIRED`

当前下一步不是进入 Architecture，而是把 J-GAP-001/J-GAP-004 收敛回 Product Design，并继续 Supporting Detail Authority Review。