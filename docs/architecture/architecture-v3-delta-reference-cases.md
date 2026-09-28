# HyAgent Architecture V3 — 增量 Reference Cases

> 状态：OWNER ARCHITECTURE VALIDATION  
> 目的：专门验证 V4 新增 13 条产品需求是否被 V3 架构真正承接，而不是只完成文档映射。

## RC-D1 — 长时间自主执行出现“外围工作越来越多”

### 场景
目标要求完成真实运行验证。当前运行环境故障，Owner 暂时无法得到关键运行 Evidence，但持续发现静态分析、文档、外围重构都“有价值”。

### V3 路径

`Goal Contract → Blocking Boundary → Allowed Work Set → Drift Assessment → Freeze Expansion → Replan`

- 运行验证被标记为 blocked evidence；
- 仍允许直接服务恢复 / 关键证据的工作；
- 与当前 Goal 无直接关系的新优化进入 Deferred Work；
- 工程活动增加而 Evidence/Outcome 不增长触发 drift signal；
- Owner 自动重新规划，不要求 Human 按“继续”。

### 结论
PASS。覆盖 TPR-GOAL-006～008、TPR-PROG-007～008。

---

## RC-D2 — Owner 发现一个很好的新功能

### 场景
执行当前 Goal 时 Owner 发现一个明显有价值的新功能，但 Human 从未把它纳入当前 Goal。

### V3 路径

`Action Intent → Goal/Scope Admission → DEFER_TO_FUTURE_WORK`

Owner 可以保存发现、证据和建议，但不能因为“我认为值得做”而改变 Goal Contract。

### 结论
PASS。覆盖 TPR-AGENT-005、TPR-GOAL-007。

---

## RC-D3 — 本地大模型占用大量 GPU / RAM

### 场景
HyAgent Desktop 通过本地 OpenAI-compatible endpoint 使用用户自己运行的模型服务。模型运行时占用 24GB GPU 显存和大量 RAM。

### V3 路径

- Provider Binding：HyAgent `calls` provider；
- Relationship Facts：runtime `owned_by / lifecycle_responsible_by / resource_responsible_by = user/external`；
- Host Resource Supervision：UI 可以观测相关资源，但资源归因到 external model runtime；
- HyAgent 自身最低 / 推荐配置不把 24GB GPU 自动算入自身需求。

若未来 HyAgent 正式内置并管理模型运行时，才通过明确产品 / 架构变化转移 lifecycle/resource responsibility。

### 结论
PASS。覆盖 TPR-CORE-008、TPR-FORM-005、TPR-MODEL-005。

---

## RC-D4 — “运行在 Desktop 上”被误判为“HyAgent 负责”

### 场景
某外部构建工具运行在用户 Desktop，Agent 试图自动得出“该工具由 HyAgent 安装、升级和修复”。

### V3 路径

`runs_on` 只是一条关系事实，不能推出 `lifecycle_responsible_by`。缺少责任事实时保持 unknown；若当前动作依赖该责任判断，先补事实而不是猜测。

### 结论
PASS。覆盖 TPR-CORE-008。

---

## RC-D5 — 用户要求开发一个新类型软件，Agent 熟悉某框架

### 场景
Agent 很熟悉 Framework X，但市场已有成熟 Framework Y / 标准生态，用户也有本地部署和长期维护约束。

### V3 路径

`Requirements / Constraints → Solution Candidates → ecosystem evidence → reuse/build evaluation → fit/cost/risk/maintenance → Accepted Engineering Solution → Technology Selection`

Agent 熟悉 X 只属于 capability evidence，不能直接成为技术决策。

### 结论
PASS。覆盖 TPR-CAP-007。

---

## RC-D6 — “中文用户态”需求已经写入文档，但 Agent 输出大量英文内部术语

### 场景
实现者声称 TPR-VIEW-007 已支持，因为 Prompt 里写了“中文优先”，但真实输出仍大量使用不必要英文内部术语。

### V3 路径

`Requirement → Requirement Realization → output conformance check / semantic review → failure → automatic rework → evidence → acceptance`

只有存在执行机制和验证 Evidence，才能宣称该要求已实现。

### 结论
PASS。覆盖 TPR-CORE-007，并验证“需求已定义 != 能力已实现”。

---

## RC-D7 — 真实用户反馈证明当前技术方案不合适

### 场景
某 Engineering Solution 已正式接受并实现，但多个真实用户反馈表明其部署复杂、资源占用与实际场景不匹配。

### V3 路径

`User Feedback Evidence → Analysis → Impact Reconciliation → Solution Candidate → Evaluation → Authority / Review → new Accepted Solution → old solution superseded → affected Goal/Work re-evaluation`

反馈不会被忽略，也不会直接无审查覆盖 current truth。

### 结论
PASS。覆盖 TPR-CAP-008。

---

# 总结

7 个增量 Reference Case 均可在 V3 九责任域内闭合，没有发现：

- 需要新增顶层责任域；
- 需要改变 Desktop-first；
- 需要把 Team Server 变成执行中心；
- 需要提前做具体技术选型；
- 需要 Human 在架构阶段新增 A/B 产品决策。

Owner Architecture Validation：**PASS**。
