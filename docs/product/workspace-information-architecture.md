# HyAgent Engineering Workspace 信息架构 V2

> 状态：**SUPPORTING PRODUCT DETAIL / V3 DOWNSTREAM CANDIDATE**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`、`product-usage-architecture.md`  
> Parent：#84  
> Authority：本文定义 Workspace 如何投影长期产品事实，不决定前端框架、内部服务或新的 canonical object。

---

## 1. Workspace 的产品原则

Engineering Workspace 是 HyAgent 的主要工作空间，首先是工程产品，其次才是对话入口。

用户打开 HyAgent 后应该知道：

- 我在哪个 Project；
- 当前最重要的 Goal 是什么；
- HyAgent 当前怎样理解；
- 当前设计/解决路径是什么；
- 用户场景/目标结果做到哪里；
- 哪些事情真正需要我；
- 哪些结果已经可以验收；
- 哪些工程能力当前 degraded。

稳定产品心智：

`Project → Goal → Design → Engineering → Decision → Delivery`

Task / Execution / Change / Validation / Evidence / Review 是专业工程下钻对象，不作为普通 Human 的顶层导航主心智。

---

## 2. 顶层导航

长期推荐顶层入口：

| 一级入口 | 主要用途 | 默认用户 |
| --- | --- | --- |
| Home | Human Attention、待决定、待验收、Goal/Risk、后台状态 | 全部，按责任投影 |
| Projects | 长期 Project 环境、Facts、环境、能力、Policy | 全部 |
| Goals | Goal Operating Workspace、跨 Goal 浏览 | 全部 |
| Decisions | 仅真正需要当前 Principal Authority 的 Decision | Human / Owner / Approver |
| Delivery | 等待验收、最近交付、历史 Acceptance | Human / Owner |
| Capability | Domain / Skill / Pattern / Recipe / Failure Signature / Experience | Maintainer / Owner，普通用户按需 |
| Portfolio / Program | 跨 Project / Goal 聚合 | 产品/项目/组织负责人 |
| Administration | Identity / Policy / Provider / Audit / Runtime | Admin |

`Engineering` 可以作为 Goal 内核心工作面、底部 Panel 或专业入口；是否成为独立一级入口由 UX/用户验证决定。

不建议把 `Tasks / Changes / Reviews` 固定为所有用户顶层一级入口，因为这会把 ADS 内部工程对象提升为普通 Human 的产品心智。专业用户仍可以通过 Engineering / My Work / Review Queue 高效进入这些对象。

---

## 3. Home：按当前责任投影

Home 不是固定 Persona Dashboard，而是根据当前 Principal 在 Project/Goal 中的 Responsibility / Authority 投影。

### 3.1 Human / 产品负责人

优先：

- 需要我决定；
- 等待我验收；
- 异常且需要我接管；
- 我关注的 Goal；
- Project / Program 风险变化；
- 最近完成 Delivery。

### 3.2 Owner

额外关注：

- Goal 当前理解/设计是否有未收敛风险；
- 当前 Plan & Progress；
- blocked Work / Validation；
- waiting Review；
- REWORK；
- 是否存在应升级的 Human Decision；
- Delivery readiness；
- recurring Failure Signature / Learning Candidate。

### 3.3 Engineer / Executor

提供 `My Work` projection：

- 当前已授权 Work；
- Scope / Constraints；
- Environment；
- Validation / Evidence；
- Blocker / Stop Conditions；
- waiting Review / REWORK。

Executor 没有当前授权 Work 时显示 AVAILABLE / WAITING，不鼓励自行浏览未来 backlog 并 claim。

### 3.4 Reviewer / Approver

优先：

- waiting for my Review / Approval；
- 为什么需要我的 Authority；
- 关联 Goal / Policy / Delivery；
- Evidence / impact。

---

## 4. Project Workspace

Project Workspace 回答：

> “这个长期工程环境现在是什么，哪些事实可信，我可以在什么边界内工作？”

主要区域：

### 4.1 Product / Project Identity

- 产品定位；
- target users；
- scope；
- important Programs / Goals；
- accepted high-level Design / Decisions。

### 4.2 Project Facts

按稳定分类浏览：

- Product & Scope；
- Architecture & Modules；
- Repositories & Assets；
- Build / Test / CI；
- Runtime / Devices / Deployment；
- Rules / Policies；
- ADR / Decisions；
- Domain / Capabilities；
- Compatibility；
- Known Issues / Failure Signatures；
- Provider Bindings。

每项 Fact 可显示来源、freshness、visibility、state。

### 4.3 Environment / Capability

显示当前机器/团队可用：

- local workspace；
- toolchain；
- device/runtime；
- local/external model；
- CI/provider；
- remote executor；
- degraded/unavailable capability。

### 4.4 Risk / Unknown / Policy

只提升会影响真实 Goal 的重要 Unknown、Conflict、Policy 和 Risk。

Project 不以“Current Slice”定义自身。Slice/Release 只作为 realization/release context 存在。

---

## 5. Goal Workspace

Goal Workspace 是 Human 与 Owner 的核心共享工作台。

逻辑工作面保持：

`Overview / Requirement & Design / Plan & Progress / Engineering / Decision / Delivery / Timeline & Learning`

### 5.1 Overview

顶部固定让用户知道：

- Original Human Intent；
- Current Understanding；
- Expected Outcome；
- Target User / Scenario；
- In Scope / Non-goals；
- Current stage；
- Owner；
- main risks；
- Human attention state；
- Delivery readiness。

### 5.2 Requirement & Design

- Requirement Evidence；
- Current / Desired State；
- scenarios；
- rules / boundaries；
- acceptance；
- current Design Baseline；
- assumption / unknown；
- Design History / Diff；
- related Decisions。

Human 应容易比较“我最初怎么说”和“HyAgent 现在怎么理解”。

### 5.3 Plan & Progress

展示 Human-facing progress：

- solution path；
- scenarios / outcome maturity；
- current validation focus；
- next meaningful product event；
- blockers；
- REWORK；
- risks；
- Decision / Delivery impact。

这只是 canonical facts 的 projection，不独立保存另一套“百分比进度”。

### 5.4 Engineering

专业下钻：

- Work / Task dependency；
- current Executor；
- Execution history；
- Change；
- Validation；
- Evidence；
- source / terminal / build / test / device / logs / diff / preview。

### 5.5 Decision

只承载真正需要 Authority 的事项。

### 5.6 Delivery

聚合真实结果、Goal/Design 对照、Evidence、Limitations、Risk、Engineering Acceptance 与 Human Acceptance。

### 5.7 Timeline & Learning

记录高价值事件，而不是机械日志。

---

## 6. Goal Type-aware Projection

同一 Goal Workspace 根据 Goal Type 调整默认关注面。

### Feature

- user scenarios；
- interaction / behavior；
- compatibility；
- acceptance；
- preview / product result。

### Diagnosis

- symptom；
- reproduction；
- hypotheses；
- observations / evidence；
- experiments；
- ruled-out；
- root cause；
- candidate fix；
- regression / long-run。

### Migration / Upgrade

- current state；
- target state；
- compatibility；
- migration rules；
- replay；
- rollback。

### Product / Requirements Design

- evidence；
- current understanding；
- target product；
- design baseline；
- impact reconciliation；
- semantic review；
- Human Gate readiness。

这些差异不创建平行 lifecycle。

---

## 7. Engineering / My Work Workspace

Task Workspace 仍然重要，但主要服务 Owner / Executor / Reviewer。

### 7.1 Work / Task Contract

固定展示：

- Goal；
- Design/Baseline context；
- Scope；
- Constraints；
- Required Work；
- Allowed / Forbidden；
- Validation；
- Evidence；
- Stop / Escalation Conditions；
- Owner；
- Executor；
- dependencies；
- workspace/environment state。

### 7.2 Execution Area

- actual environment；
- Change；
- commands / key actions summary；
- Validation；
- failure / retry；
- Evidence；
- Deviation；
- Result。

### 7.3 Review

Owner/Reviewer 对照 Goal / Scope / Design / Acceptance，结论保持 PASS / REWORK / HUMAN_DECISION。

专业日志可以折叠，但 Evidence 与 provenance 不丢失。

---

## 8. Decision Center

每个 Decision 卡片至少显示：

- decision question；
- why now；
- why Human/current Authority is required；
- options；
- impact；
- Owner Recommendation；
- Evidence / Preview；
- consequence of defer；
- related Goal / Project / Policy。

Decision Center 不展示普通 REWORK、Build failure、Agent retry、Runner failure。

目标：

> **只要 HyAgent 主动打断 Human，Human 就能快速确认“这确实需要我”。**

---

## 9. Delivery / Human Acceptance Workspace

### 9.1 真实结果

按 Goal Type 展示：

- Product / Preview；
- Runtime / Device；
- Before / After；
- migration result；
- release/deploy state；
- diagnosis / performance result。

### 9.2 Goal / Design 对照

- original intent；
- final understanding；
- accepted design；
- completed scenarios；
- non-goals；
- known limitations。

### 9.3 Engineering Summary

只展示 Human 必须知道的：

- key change；
- Validation / Evidence；
- risk；
- Owner Engineering Acceptance。

### 9.4 Human Action

- Accept；
- Reject + Feedback；
- Scope Change；
- New Requirement；
- Defer。

Reject 由 Owner 重新判断应返回 Requirement / Design / Engineering / Decision 或新 Goal。

---

## 10. Review Queue

对专业 Owner/Reviewer，可以提供跨 Goal Review Queue，但它是责任视图，不改变 Goal-first 产品心智。

每项 Review 显示：

- Goal / Work；
- expected condition；
- Change；
- Validation；
- Evidence；
- Deviation；
- Risk；
- required Authority；
- next valid decisions。

---

## 11. Capability Workspace

### 11.1 普通用户

只看到：

- 当前 Goal 使用什么 Capability / Experience；
- 为什么适用；
- 版本/兼容状态；
- 是否影响 Decision / Validation。

### 11.2 Maintainer

完整看到：

- Domain / Scenario；
- Skill / Pattern / Recipe；
- Failure Signature / Guard；
- Experience / Learning Candidate；
- provenance；
- scope / counterexample；
- replay / validation；
- version / compatibility；
- promotion / retirement。

---

## 12. Administration Workspace

Administration 只对承担平台治理责任的人突出：

- Identity；
- Organization / Project membership；
- Policy；
- Provider / Model / Tool；
- Remote Executor；
- Security / Egress；
- Audit / Retention；
- private capability；
- platform/runtime health。

Policy 真正影响某个 Goal 时，以可解释方式回到该 Goal Context，不要求普通用户主动巡查管理员后台。

---

## 13. Partial Degradation / Recovery 在 Workspace 中的表现

局部能力不可用时，不显示一个模糊全局红灯就结束。

Workspace 应显示：

- affected capability；
- affected Goal/Work/Validation；
- what can continue；
- stale facts/evidence；
- fallback；
- whether Human is actually needed；
- recovery action / fresh-read / revalidation obligations。

状态层级至少区分：

- Goal Blocked；
- Work Blocked；
- Validation Blocked；
- Provider/Environment Degraded；
- Waiting for Authority；
- Waiting for External Condition。

这些状态用于解释，不要求 Human 理解 ADS 内部状态机。

---

## 14. Chat 在 Workspace 中的位置

Chat 适合：

- Human 描述新 Goal；
- 补充 Evidence；
- 追问理解/设计；
- 解释 Decision / Review / Evidence；
- 临时探索。

正式结论落到对应 Product Object / Design / Decision / Evidence / Delivery。

Chat 永远不是唯一 Project/Goal state。

---

## 15. Workspace 恢复与多窗口

长期支持：

- Project/Goal context restore；
- layout save/restore；
- split / compare；
- secondary window；
- detached Preview / Engineering；
- multi-monitor；
- deep link；
- background work / notification restore。

UI Session 关闭不等于 Goal 消失。

---

## 16. 长期 UX 验收原则

- Human 不需要理解 ADS 状态才能使用；
- Human 不下钻 Task/Agent/CI 也能理解 Goal 进度；
- Engineer 可以下钻真实工程现场；
- Role 视图由当前 responsibility/authority 决定，而不是固定 Persona 账号；
- Human Decision 稀缺且可解释；
- Progress 以场景/结果为中心；
- Delivery 优先真实结果；
- partial degradation 有明确影响边界；
- 所有重要结论可回到 canonical facts / Evidence；
- Supporting Workspace 不建立第二套事实模型。

---

## 17. Authority / Supersession

本 V2 supersede 本文件此前 `Business Design Draft` 中以下长期表达：

- `Project → Slice → Goal → Task...` 作为普通用户顶层产品心智；
- Tasks / Changes / Reviews 必须成为所有用户固定一级导航；
- Current Slice 作为 Project Workspace 长期中心；
- Slice 0 的最小页面集合用来定义最终产品 IA。

相关对象仍作为工程下钻/realization 信息保留，但长期 canonical Product Design 以 `hyagent-product-design-v3.md` 为准。