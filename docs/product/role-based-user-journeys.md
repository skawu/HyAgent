# HyAgent 角色化用户 Journey V2

> 状态：**SUPPORTING PRODUCT DETAIL / V3 DOWNSTREAM CANDIDATE**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Parent：#84  
> Authority：本文验证不同责任角色如何使用同一套 Project / Goal / Design / Engineering / Decision / Delivery 产品模型，不创建平行 Product Requirement。

---

## 1. 角色不是固定账号类型

HyAgent 的用户可能同时承担多种责任。

例如同一个技术负责人：

- 在 Goal A 中是 Human + Human Owner；
- 在 Goal B 中只是 Architecture Decision maker；
- 在某个 Work 中亲自作为 Human Engineer Executor；
- 同时还是 Qt Domain / Capability Maintainer。

因此 UI 不应通过固定 Persona 把用户锁死。

默认视图应由以下信息共同决定：

`当前 Project × 当前 Goal × 当前 Responsibility × Authority × 当前工作上下文`

这属于同一事实模型的 role-aware / responsibility-aware projection，不是多套产品。

---

## 2. 产品 / 项目负责人 Journey

产品负责人最关心：

- 现在解决什么用户问题；
- HyAgent 是否理解偏；
- 当前设计准备怎样解决；
- 用户场景真正做到哪里；
- 哪些产品取舍必须由自己决定；
- 当前结果是否已经可以真实验收；
- 下一阶段应该由什么真实使用事实触发。

### 2.1 打开 Home

默认看到：

- 需要我决定；
- 等待我验收；
- 异常且需要我接管；
- 我关注的 Goal；
- 重要 Project / Program 风险变化；
- 最近完成 Delivery。

普通 Build fail、Agent retry、Runner unavailable、已授权 REWORK 不进入高优先级 Human 队列。

### 2.2 进入 Goal

首先看到 Goal Operating View：

- Original Intent；
- Current Understanding；
- Target User / Scenario；
- Current Design / solution path；
- scenario-first Progress；
- main Risk / Blocker；
- next meaningful product event；
- Decision / Delivery readiness。

产品负责人不需要先打开 Task Pool 才知道“现在做到哪里”。

### 2.3 处理 Decision

Decision 必须解释：

- 为什么现在必须决定；
- 为什么 Owner 不能合法自行决定；
- 选项及产品影响；
- Evidence / Preview；
- Owner Recommendation；
- 暂不决定的后果。

### 2.4 最终验收

首先体验真实产品/Runtime/Device/Preview，再看 Goal/Design 对照、Evidence、Known Limitation 和 Owner Engineering Acceptance。

最后执行 Human Product Acceptance。

产品负责人不承担：

- Agent / Executor 分配；
- 普通失败后的“继续”；
- 多 PR/Task 人工汇总；
- 用 CI 绿色猜测产品是否完成。

---

## 3. 技术 / 架构负责人 Journey

技术负责人需要比产品负责人更深，但仍不成为所有 Work 的 Dispatcher。

### 3.1 默认工作面

- Goal Operating View；
- Requirement & Design；
- Compatibility / Architecture Boundary；
- Decision；
- Evidence / Review；
- Engineering Drill-down。

### 3.2 一个跨模块 Feature

进入 Goal 后首先理解：

- 用户场景；
- Current Understanding；
- Design Baseline；
- 跨模块影响；
- Compatibility；
- 当前风险；
- 是否存在需要 Architecture Authority 的 Decision。

如果已有架构边界足以指导实现，技术负责人不逐 Task 指挥。

### 3.3 Review

需要时下钻：

- Change；
- Validation；
- Evidence；
- Deviation；
- Architecture Conformance；
- Remaining Risk。

判断问题是：

> 当前结果是否符合已接受 Design / Architecture Boundary，并足以进入下一阶段或 Human Product Acceptance？

不是：

> Agent 做了多少 Task？

---

## 4. 一线工程师 / Human Engineer Journey

工程师可能是 Executor，也可能承担某个 Goal 的 Human Owner。

### 4.1 作为 Executor

进入 Engineering / My Work 后看到当前已授权 Work：

- 为什么做；
- Goal / Design Context；
- Scope；
- Constraints；
- Required Work；
- Allowed / Forbidden；
- 相关源码 / 文档 / Device；
- Validation；
- Evidence；
- Stop / Escalation Conditions；
- current workspace/environment。

不要求阅读完整聊天或整个项目历史。

### 4.2 执行与 Evidence

工程师可以直接使用：

- source / IDE；
- terminal；
- build / test；
- logs / diff；
- runtime / device；
- CI / provider；
- Evidence Capture。

完成后返回 Change / Validation / Evidence / Deviation / Result，由 Owner 做 Goal 级 Review。

### 4.3 发现 Design 有问题

工程师不直接扩大 Scope。

提交 finding：

- 发现了什么；
- Evidence；
- 对 Design / Scope / Acceptance 的可能影响；
- 建议。

Owner 决定：调整 Work、进入 Design REWORK，还是升级真正的 Decision。

### 4.4 Human takeover

当 Agent/Automation 无法可靠处理真实工程现场时，Human Engineer 可以接管；接管后的真实 Change / Evidence 仍回到同一个 Goal，而不是成为产品外部的“人工步骤”。

---

## 5. 现场 / 诊断工程师 Journey

典型输入不是 Feature，而是现象：

> “设备远程画面偶发停住，重连恢复。”

HyAgent 建立 Diagnosis Goal，不直接创建“修改重连逻辑”Task。

### 5.1 Diagnosis Projection

默认显示：

- Symptom；
- Reproduction；
- Evidence；
- Hypotheses；
- Current Experiment；
- Ruled-out direction；
- Root Cause confidence；
- Candidate Fix；
- Regression / Long-run Validation。

### 5.2 现场工程师看到的 Action Boundary

- 要收集什么；
- 哪些动作只读；
- 哪些会影响设备；
- 哪些需要额外 Authority；
- 当前设备/网络/遥测哪些可用、哪些 degraded。

普通假设失败或实验调整由 Owner 继续推进，不让 Human 反复点“继续”。

### 5.3 Delivery

最终回到原始现场问题：

- 现象是否消失；
- 是否引入回归；
- 长稳是否成立；
- Evidence 是否足够；
- 是否形成可复用 Failure Signature / Experience Candidate。

---

## 6. Reviewer / Approver / Auditor Journey

此类用户不是默认工程执行者。

进入系统时优先看到：

- waiting for my Review / Approval；
- 为什么需要我的 Authority；
- 对应 Goal / Delivery / Policy；
- 需要判断的具体条件；
- Evidence；
- 影响范围；
- Owner Recommendation（适用时）。

### 6.1 Reviewer

关注 Design/Engineering 是否满足既定条件，不重新承担 Owner 的 Task 调度。

### 6.2 Approver

只在 Authority 边界要求时批准高风险/发布/安全/合规动作。

### 6.3 Auditor

重点回答：

- 谁基于什么 Authority 做了什么；
- 当时使用什么 Evidence；
- 哪个 Review/Acceptance 成立；
- 事实是否被后来 supersede。

Audit View 不成为普通工程师的日常主工作区。

---

## 7. Domain / Capability Maintainer Journey

专业能力维护者进入 Capability Center，而不是普通 Goal 首页。

维护：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Guard；
- Experience；
- version / compatibility。

一个真实 Goal 产生 Learning Candidate 后，维护者看到：

- 来源 Goal / Project；
- 原始问题；
- root cause；
- Candidate 类型；
- scope；
- counterexample；
- Evidence；
- replay；
- compatibility；
- promotion authority。

不允许“Agent 认为有用”就自动升级全局 Skill/Guard。

普通用户只需要在当前 Goal 中知道某个 Capability / Experience 是否被应用、为什么适用，以及是否影响当前 Decision。

---

## 8. Team / Organization Admin Journey

管理员负责平台运行边界，而不是产品设计正确性。

主要入口：

- Organization / Project membership；
- Identity；
- Provider / Model / Tool；
- Security / Egress；
- Policy；
- Remote Executor；
- Audit / Retention；
- private capability；
- runtime health。

### 8.1 Policy 影响普通 Goal 时

管理员配置的 Policy 不应默默变成一个技术错误。

Goal 用户应看到：

- 什么动作被限制；
- 哪条 Policy 生效；
- 为什么适用；
- 哪些替代路径可用；
- 是否允许申请更高 Authority。

只有需要管理员/Approver Authority 时才把事项发送给相应角色。

---

## 9. Human Owner Journey

某些 Goal 由 Human 自己承担 Owner responsibility，例如：

- 极高风险系统；
- 当前 HyAgent Domain Capability 不足；
- 组织要求人工负责人；
- Human 主动选择亲自负责。

Human Owner 仍使用同一产品模型：

- Requirement Evidence；
- Current Understanding；
- Design Baseline；
- Plan & Progress；
- Work / Executor；
- Evidence / Review；
- Decision；
- Delivery。

区别只是 Owner Principal 是 Human。

以后可以显式 Handoff 给 HyAgent Owner Capability，不需要重建 Goal。

---

## 10. 同一个人切换 Responsibility

角色切换必须是上下文性的，不是退出账号换 Persona。

例如：

- 在 Project Portfolio 中是产品负责人；
- 进入 Goal 后只承担 Human Decision Authority；
- 打开某个 Work 时成为 Human Engineer；
- 进入 Capability Center 又成为 Qt Domain Maintainer。

产品应根据当前 responsibility/authority 调整默认深度，但保持同一 Project/Goal 事实上下文。

这进一步解释 `PR-UX-006 Role-aware View / Progressive Disclosure`：

> **Role-aware 不是固定“角色首页”，而是 responsibility-aware projection。**

---

## 11. 各角色共同的产品规律

无论哪类用户，HyAgent 都保持：

- Project 提供长期工程环境；
- Goal 是 Human 完整价值对象；
- Current Understanding / Design 可见；
- Progress 以结果/场景为中心；
- Human Decision 稀缺且可解释；
- 工程事实可以按责任下钻；
- Partial Degradation 只阻塞受影响责任；
- 最终回到真实 Delivery；
- Chat 不是唯一事实载体；
- role change 不复制核心对象和 lifecycle。

---

## 12. Journey Semantic Review

本轮用七类责任 Journey 检查当前长期 Requirements / Product Design：

| Journey | 当前模型是否成立 | 主要依赖 |
| --- | --- | --- |
| 产品 / 项目负责人 | PASS CANDIDATE | PR-GOAL-007、PR-UX-008/009、Delivery |
| 技术 / 架构负责人 | PASS CANDIDATE | Design、Evidence、Decision、PR-UX-006 |
| 一线工程师 / Executor | PASS CANDIDATE | PR-ENG、Task Contract、Engineering Drill-down |
| 现场 / Diagnosis | PASS CANDIDATE | PR-GOAL-008、Evidence、Degraded Mode |
| Reviewer / Approver / Auditor | PASS CANDIDATE | PR-U-006、Decision、Audit/Provenance |
| Capability Maintainer | PASS CANDIDATE | PR-CAP、PR-LEARN、Promotion |
| Admin | PASS CANDIDATE | PR-SEC、PR-LTE、Policy / Audit |

### Review 发现

没有发现需要新建另一套 Role/Persona Product Model 的 P0 Gap。

需要强化但可由现有 Requirement 承担的语义只有一项：

> `PR-UX-006 Role-aware View / Progressive Disclosure` 应解释为 **responsibility-aware / authority-aware projection**，而不是账号级静态角色界面。

这属于现有 Requirement 的语义收敛，不新增 Requirement ID。

### 当前结论

`ROLE JOURNEY MODEL = PASS CANDIDATE`

`NEW PRODUCT REQUIREMENT = NOT REQUIRED`

`PRODUCT DESIGN DETAIL = INTEGRATED / SUPPORTING`

`HUMAN_DECISION = NOT REQUIRED`

下一步继续审查 Project / Goal / Decision / Delivery / Capability 等 Supporting Documents 与 V3 的语义漂移。