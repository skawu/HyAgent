# HyAgent 角色 Journey Review V1

> 状态：**PRODUCT MAINLINE REVIEW / CANDIDATE INPUT**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Human Evidence：`RE-HUM-011`  
> Internal Architecture：HOLD

---

## 1. Review 目的

本 Review 不检查内部技术实现，而检查：

> **一个真实用户每天如何进入 HyAgent、理解正在发生什么、推进 Goal、接管工程、做决定、完成验收，以及多人/组织场景是否仍保持同一产品心智。**

Review 角色：

1. 产品 / 项目负责人；
2. 技术 / 架构负责人；
3. 一线工程师 / Human Executor；
4. Domain / Capability Maintainer；
5. Reviewer / Approver；
6. Team / Organization Admin。

共同产品心智保持：

`Project → Goal → Design → Engineering → Decision → Delivery`

---

# 2. 产品 / 项目负责人 Journey

## 2.1 正常路径

`打开 Desktop → Home → Project → Goal → Current Understanding → Design / Progress → Human Decision（仅必要时）→ Delivery → Product Acceptance`

用户需要直接回答：

- 今天哪些事情真正需要我；
- 相比上次离开，产品/Goal 发生了什么变化；
- 当前 Goal 最初要解决什么；
- HyAgent 现在怎样理解；
- 当前设计与解决路径是什么；
- 哪些用户场景已经成立、哪些仍在 REWORK；
- 下一件有产品意义的事件是什么；
- 是否真的需要我决定；
- 什么时候值得我验收。

## 2.2 发现 Gap

### RJ-G01 — Resume / Since-last-visit 缺口

当前设计有 Workspace Recovery，但还不足以覆盖用户重新进入一个持续数天/数周 Goal 的认知恢复。

产品需要给出：

- 自上次查看后重要变化；
- 新 Human/Project Evidence；
- Design Baseline change；
- 已完成的重要验证；
- 新 Risk / Decision；
- 被解决/新出现的 blocker；
- Delivery readiness 变化。

这不是 Timeline 全量日志，而是 Goal-level meaningful change digest。

### RJ-G02 — Goal Intake 必须先综合，不先拆 Task

Human 可以直接输入自然语言目标、附件、截图、Issue、现场现象。

HyAgent 默认流程应为：

`Raw Intent/Evidence → Current Understanding → Missing high-impact unknown only → Design / Solution path → Work`

不能默认：

`Prompt → Task list → Agents start`

---

# 3. 技术 / 架构负责人 Journey

## 3.1 正常路径

`Project / Goal → Requirement & Design → Design Change → Impact → Decision / Review → Engineering Evidence → Compatibility / Risk`

技术负责人主要关心：

- 这次 Design 为什么变；
- 哪些 Requirement / Scenario / Object / Compatibility 被影响；
- 旧结论是否 superseded；
- 哪些 Unknown 仍存在；
- 实现是否偏离 Design；
- 哪些变化会造成长期技术债或跨 Goal 影响。

## 3.2 发现 Gap

### RJ-G03 — Design Impact Lens 不够明确

主 Product Design 已有 Design diff/history，但还需要稳定的 Impact View：

`Design Change → impacted Requirement / Scenario / Object / Decision / Compatibility / Work / Acceptance`

技术负责人不应通过全文对比或 PR diff 自己推断影响。

Impact View 是当前 Design facts 的 projection，不建立第二套 Design 数据。

---

# 4. 一线工程师 / Human Executor Journey

## 4.1 正常路径

`Goal → Engineering → 当前 Work → Work Contract → Source/IDE/Terminal/Device → Validation → Evidence → Result → Owner Review / REWORK`

工程师接管时首先需要知道：

- 为什么现在做这件事；
- 当前 Accepted/Candidate Design 是什么；
- Scope / Non-goals；
- Allowed / Forbidden actions；
- Current Project Facts；
- Required Validation / Evidence；
- Stop / Escalation condition；
- 做完后结果回到哪个 Goal / Review。

## 4.2 发现 Gap

### RJ-G04 — Human Takeover 不能只是“打开终端”

Human takeover 必须生成一个可理解的 bounded Work Package，而不是把聊天、Task log 和代码仓库直接甩给工程师。

接管过程中 Human 产生的修改、观察、截图、测试结果仍回到同一 Work/Execution/Evidence 链。

Owner 继续保留 Goal responsibility；Human takeover 不等于 Human 接管整个项目调度。

---

# 5. Domain / Capability Maintainer Journey

## 5.1 正常路径

`Capability Center → Candidate Inbox → provenance/root cause/scope → replay → validation → compatibility → Review → Promotion / Reject / Deprecate`

Maintainer 需要区分：

- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Guard；
- Experience。

## 5.2 发现 Gap

### RJ-G05 — Candidate Inbox / Promotion Queue 产品形态需要明确

普通 Goal 用户只看到“本次是否产生可复用 Candidate”。

Capability Maintainer 才进入专业维护面，查看：

- Candidate source Goal；
- evidence / root cause；
- proposed scope；
- counterexample；
- replay matrix；
- deterministic/semantic validation；
- affected package/version；
- promotion authority；
- future Goal adoption telemetry。

Learning 不应占据普通用户主工作流。

---

# 6. Reviewer / Approver Journey

## 6.1 正常路径

`Notification / Home → Review object → why me → scope/authority → evidence → impact → approve/reject/request rework`

Reviewer 首先看到“为什么是我、为什么现在、我的结论影响什么”，而不是先看完整工程历史。

## 6.2 发现 Gap

### RJ-G06 — Review Package 必须按 Authority 裁剪

产品负责人验收、技术 Review、安全 Approval、Compliance Approval 不是同一种 Review。

共享底层 Evidence，但默认 Review Package 必须根据 Authority 只展示必要信息，并明确：

- review target；
- requested authority；
- evidence；
- known deviation；
- impact；
- allowed conclusions；
- validity / expiry；
- downstream effect。

---

# 7. Team / Organization Admin Journey

## 7.1 正常路径

`Organization / Project Settings → Identity / Policy / Provider / Data Boundary / Executor / Audit / Capability`

Admin 关心平台规则，不替 Goal Owner 判断产品需求。

## 7.2 发现 Gap

### RJ-G07 — Fact Visibility / Ownership 必须一眼可见

Team/Enterprise 下，任一重要 Fact/Evidence 至少需要让用户理解其可见性和归属：

- Project Shared；
- Local-only；
- Private；
- Organization-controlled；
- External/provider-owned。

不能靠“团队模式”隐含所有内容上传共享。

### RJ-G08 — Policy Explainability

当用户的 Action、Provider、Data Egress、Model Context、Deployment 或 Evidence Storage 被 Policy 限制时，产品应说明：

- 哪条 Policy；
- 来自 Organization / Project / Goal / Work 哪一层；
- 当前动作为什么不允许；
- 是否允许申请 exception / approval；
- 谁有 Authority；
- 该限制影响哪些 Work，而不是把整个 Project 标红。

---

# 8. Project Onboarding Journey

角色 Review 暴露：Project Onboarding 不能只列“支持哪些 Provider”。

长期用户旅程应为：

`Create / Import Project`
→ `Connect / Select Sources`
→ `Automatic Discovery`
→ `Proposed Project Profile`
→ `High-impact Unknown / Conflict Review`
→ `Security / Egress Boundary`
→ `Usable Project Baseline`
→ `Start / Resume Goal`

Human 不负责填写机器可以发现的 Repository、Build command、CI、Docs、Runtime 等事实。

Onboarding 完成的判定不是“表单提交成功”，而是：

- 用户知道这是什么 Project；
- HyAgent 知道主要 source / docs / build-test / environment / device / policy；
- unknown 与 confidence 可见；
- security boundary 已建立；
- 可以开始一个真实 Goal。

---

# 9. Journey Review 结论

当前 Product Design V3 的核心产品心智成立，但角色 Journey Review 发现 8 个需要继续收敛的产品细节：

- RJ-G01 Resume / Since-last-visit；
- RJ-G02 Goal Intake synthesis-first；
- RJ-G03 Design Impact Lens；
- RJ-G04 Human Takeover Work Package；
- RJ-G05 Capability Candidate Inbox / Promotion Queue；
- RJ-G06 Authority-aware Review Package；
- RJ-G07 Fact Visibility / Ownership；
- RJ-G08 Policy Explainability。

其中没有发现需要 Human 当前做产品方向决策的问题。

Owner 下一责任：

1. 将稳定行为回收进主 Product Requirements / Product Design；
2. 不建立永久平行设计；
3. 以 Huayan Feature、HyRemoteView Diagnosis、HyAgent Self-hosting 再做 replay；
4. 再做 Product Design Semantic Review。

Internal Architecture 继续 HOLD。