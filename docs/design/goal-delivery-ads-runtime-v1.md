# Goal Delivery & ADS Runtime Detailed Design V1

> 状态：ACTIVE / PRE-DETAILED-DESIGN-GATE  
> 上游：Architecture V2 — Goal Stewardship & ADS Governance

---

## 1. 设计目标

把“HyAgent 对 Goal 持续负责”细化成可实现、可恢复、可验证的责任模型，同时保持：

- Human 不做普通调度；
- Agent / Model / Session 可替换；
- Goal 不退化为 Task 列表；
- ADS Governance 主干不变；
- Product Progress 与 Engineering Progress 分离；
- Result、Engineering Acceptance、Human Acceptance 分离。

---

## 2. Goal 核心结构

一个 Goal 逻辑上至少包含：

- stable `goal_id`；
- Product / Workspace scope；
- intent；
- from_state；
- target_state；
- affected Product Capabilities；
- Product Outcomes；
- preserved invariants；
- constraints；
- acceptance expectations；
- current alignment state；
- stewardship state；
- engineering delivery state；
- Human product acceptance state；
- provenance / linked requirement / decision。

---

## 3. Product Outcome

Outcome 是 Goal 是否兑现的最小产品结果单位，不是工程 Task。

Outcome 示例：

- 用户可以完成某个以前不能完成的场景；
- 某 Bug 在约定条件下不再发生；
- 某重构后外部行为保持不变且指定工程目标实现；
- 某迁移后原产品能力在目标平台恢复；
- 某发布物满足部署 / 兼容 / 可回滚要求。

Outcome 至少记录：

- expected behavior；
- success condition；
- validation expectation；
- affected Capability；
- current outcome state；
- evidence coverage；
- risk / blocker。

---

## 4. Goal Human-facing 生命周期

建议稳定以下用户态状态：

1. `FORMING`：目标 / 产品结果仍在形成；
2. `READY`：产品结果、边界和重要约束足够清楚，可以交付；
3. `IN_DELIVERY`：HyAgent 正在持续组织工程交付；
4. `BLOCKED`：存在真实阻塞且内部没有当前合法恢复路径；
5. `HUMAN_DECISION_REQUIRED`：继续推进需要 Human Authority；
6. `DELIVERY_READY`：Engineering Acceptance 已满足，产品结果可交付给 Human；
7. `COMPLETED`：已满足适用的 Human Product Acceptance 规则；
8. `CANCELLED`：Goal 被有 Authority 的主体取消。

说明：

- REWORK 主要是工程治理 transition，不一定成为 Human-facing 长期状态；
- 模型失败、Executor 失败、一次测试失败通常不改变 Goal 为 BLOCKED；
- 只有内部恢复路径耗尽或需要外部 Authority 时才提升。

---

## 5. ADS Gate 状态

对每个 Owner responsibility / Work Package，顶层治理 Gate 保持：

- `PASS`；
- `REWORK`；
- `HUMAN_DECISION`。

不得添加“PASS CANDIDATE”作为正式顶层 Gate 真值；候选仅可作为内部分析提示。

---

## 6. Stewardship

Goal Stewardship 属于 HyAgent，而非具体 Agent。

HyAgent 必须维护：

- Goal identity；
- current Product Outcomes；
- current design / delivery understanding；
- active responsibility assignments；
- Work Package status；
- unresolved decision / blocker；
- evidence / acceptance status；
- continuity checkpoint。

任一 Agent / Model 退出后，新工作实例必须能从 canonical Goal facts 恢复，而不是依赖聊天上下文。

---

## 7. Responsibility Assignment

Owner Assignment 逻辑上包含：

- responsibility scope；
- expected outcomes / engineering result；
- required capability；
- assigned principal（Agent / Human）；
- authority boundaries；
- allowed delegation；
- lifecycle；
- handoff checkpoint。

一个 Goal 可以同时存在多个不冲突 Responsibility Scope，但同一清晰责任范围在同一时点必须能确定谁对结果负责。

---

## 8. Work Package

Work Package 是 Owner 为实现结果组织的工程工作，不直接暴露为 Human 的产品进度单位。

至少包含：

- scope；
- objective；
- inputs / canonical refs；
- constraints；
- required capability；
- expected result；
- expected evidence；
- mutation boundaries；
- review requirements；
- dependency / blocker。

Work Package 可拆成多个 Action / Execution。

---

## 9. Authorized Action

所有具有副作用的工程操作需要逻辑授权契约：

- target；
- operation；
- allowed scope；
- preconditions；
- side-effect class；
- credential / data requirements；
- Human approval requirement（如有）；
- retry / idempotency expectation；
- audit requirement；
- evidence capture requirement。

Executor 不能把一个授权 Action 扩展成更大产品 Scope。

---

## 10. Execution / Result

Execution 表示一次真实执行实例。

Execution Result 只能回答：

- 实际执行了什么；
- 结果如何；
- 产生了什么 Evidence；
- 是否满足 Work Package 的局部预期。

Result 不拥有 Goal completion Authority。

---

## 11. Owner Review

Owner Review 必须：

- fresh-read canonical inputs；
- 检查 Result 与 Scope；
- 检查 Evidence quality；
- 检查是否引入需求偏离 / 未授权变化；
- 检查 preserved invariants；
- 判断 PASS / REWORK / HUMAN_DECISION。

不得仅依据 Executor 自报“已完成”。

---

## 12. Engineering Acceptance

Engineering Acceptance 发生在 Goal / Outcome 层，判断：

- 所需 Work 已完成；
- 相关 Review 已 PASS；
- Validation Evidence 足够；
- acceptance expectations 的工程可验证部分已满足；
- 没有未处理的高风险工程偏差；
- Delivery package 可以形成。

Engineering Acceptance 不等于 Human Product Acceptance。

---

## 13. Product Progress

### 13.1 三类进度必须分离

- Product Outcome Progress；
- Engineering Progress；
- Requirement Alignment。

### 13.2 Outcome 状态

建议 Outcome 使用语义状态，而不是默认百分比：

- `NOT_STARTED`；
- `IN_PROGRESS`；
- `EVIDENCE_INSUFFICIENT`；
- `VERIFIED`；
- `AT_RISK`；
- `BLOCKED`；
- `REWORK_REQUIRED`。

只有业务本身存在自然可测量比例时才展示数值百分比。

### 13.3 Goal 总体进度

Goal 总体进度由 Outcome coverage、Alignment、Risk、Acceptance readiness 综合投影；不能用 Task complete count 直接计算。

---

## 14. Requirement Alignment

Alignment 至少评估：

- current Goal 是否仍服务 Current Requirement；
- 实现是否引入未授权产品变化；
- Product Invariant 是否被破坏；
- Product Outcome 是否仍匹配 Human intent；
- 新 Evidence 是否推翻当前理解。

建议 Human-facing 状态：

- `ALIGNED`；
- `AT_RISK`；
- `DRIFT_DETECTED`；
- `HUMAN_CLARIFICATION_REQUIRED`。

Alignment 与 Engineering PASS 独立。

---

## 15. Delivery

Delivery package 面向 Human 的默认内容：

- Goal 原目标；
- 产品从 A 到 B 的实际变化；
- 哪些 Product Outcomes 已兑现；
- 当前限制 / 已知风险；
- preserved behavior / compatibility；
- Engineering Acceptance 为什么成立；
- Human 如何体验 / 判断结果；
- 按需下钻 Evidence / implementation。

不以“改了多少文件 / PR / 测试数量”作为主要交付摘要。

---

## 16. Human Product Acceptance

Human Product Acceptance 规则分两类：

### 16.1 Explicit Acceptance Required

适用于：

- 核心产品范围变化；
- 关键用户行为；
- 重大版本交付；
- 高风险 / 不可逆结果；
- 安全 / 合规；
- Human 明确要求验收。

状态：`PENDING → ACCEPTED / REJECTED`。

### 16.2 Viewed / No-objection Acceptance

适用于已授权规则下的低风险普通产品变化。

要求：

- 结果真实展示给具有相应 Authority 的 Human；
- 不属于必须显式验收事项；
- 在后续正常协作中无异议；
- 可追溯显示何时 / 何种内容被展示。

团队模式不能把“任意成员看过”解释成有效 acceptance。

---

## 17. Rejection / REWORK

Human Reject 或 Engineering REWORK 都不能删除历史。

Human Reject 应产生：

- rejection evidence；
- affected Product Outcome；
- current Goal transition；
- new / corrected requirement if Human 提供；
- rework scope。

Goal 回到 `IN_DELIVERY` 或 `HUMAN_DECISION_REQUIRED`，而不是保留“完成”状态。

---

## 18. Goal Completion

Goal 只有同时满足以下条件才可 `COMPLETED`：

1. applicable Product Outcomes 已满足；
2. Engineering Acceptance 成立；
3. Requirement Alignment 没有未解决 drift；
4. applicable Human Product Acceptance 规则已满足；
5. Product Baseline 已更新或已形成明确待更新变更；
6. 未知限制 / 风险已被正确披露。

因此：

> **Agent 停止工作 != Goal 完成。**
