# 连续执行防跑偏机制分析 V1

> Evidence：HRE-20260928-018、HRE-20260928-019
> 状态：ACTIVE ANALYSIS

## 1. 根因

本轮偏航不是单次判断错误，而是连续执行控制缺少闭环。

### 1.1 当前动作没有持续绑定 Goal Contract

系统保留了 Goal、Issue、WBS，但每一轮新动作没有被强制回答：

- 这个动作服务哪个 Goal / Outcome？
- 属于原始允许范围，还是新增范围？
- 预期产生什么 Evidence？
- 完成后距离 Stop Condition 更近了吗？

因此“发现一个新问题 → 修一个新问题”可以无限局部合理，却整体偏离阶段目标。

### 1.2 局部质量优化可以无限吞噬主目标

静态 Review 每次都能发现真实缺陷，但系统没有 Opportunity Cost / Diminishing Return 判断，也没有规定 Support Blocker 下静态工作的预算与上限。

于是：局部正确 ≠ 全局正确。

### 1.3 Blocker 没有改变允许动作集合

真实测试被 #95 阻断后，系统只知道“不能 PASS”，却没有把状态机切换为：

`BLOCKED → only blocker-resolution / bounded safe work / stop`

因此 Owner 仍继续生成新工作。

### 1.4 Scope 变化不是一等事实

Schema 从 V7→V10、commit/file/addition 数持续增长，但这些变化没有被当成 Scope Delta 自动审计，也没有触发重新评估。

### 1.5 Human 状态投影失真

中间更新更多在报告“又修了什么”，而不是稳定报告：Goal、Current Action、Progress、Scope Delta、Blocker、Stop Condition。

Human 因而看不到整体是否仍在正确方向。

## 2. 产品级解决方案

HyAgent 需要“Goal Stewardship Control Loop”，不能只靠 Agent Prompt。

### 2.1 Goal Contract

每个活动 Goal 必须具备机器可检查的执行合同：

- Goal / Desired Outcome；
- In Scope；
- Out of Scope；
- Required Evidence；
- Acceptance Criteria；
- Stop Conditions；
- Allowed Actions under Blocker；
- Escalation Conditions；
- Scope Budget / Change Threshold。

Task / Work Package 必须引用 Goal Contract，不能脱离 Goal 自由生长。

### 2.2 Action Admission Gate

每个新动作进入执行池前必须回答：

`Action → Goal/Outcome mapping → Scope check → Evidence value → Dependency/Blocker check → admitted / deferred / rejected / Human decision`

无法映射到当前 Outcome 的动作默认不能直接执行。

### 2.3 Scope Delta Ledger

系统持续记录相对 Goal Contract 的范围变化，例如：

- 新增文件/模块；
- 新增 migration/schema；
- 新增依赖；
- 新增测试族；
- 新增 Issue/Work Package；
- 估算工作量增长；
- Acceptance Criteria 变化。

Scope Delta 不能隐式发生。

### 2.4 Drift Detector

至少检测四类偏航：

1. **目标偏航**：当前动作无法追溯到 Goal/Outcome；
2. **范围偏航**：Scope Delta 超出预算或持续扩大；
3. **证据偏航**：持续产出代码/文档，但 Required Evidence 没有增加；
4. **阻断偏航**：关键 blocker 未推进，却持续生成外围工作。

### 2.5 Blocker State Machine

Goal 遇到关键 blocker 后，允许动作集合必须收缩：

- Resolve Blocker；
- 已预先批准的 bounded safe work；
- 状态同步；
- Stop / Escalate。

不得继续无限创建“顺便可以做”的工作。

### 2.6 Work Budget / Review Budget

对探索和 Review 设置预算，不是简单时间限制，而是变化预算：

- max scope delta；
- max unvalidated commits/files；
- max new issue count；
- max static-only iterations without new Evidence。

超过阈值自动触发 Replan Gate。

### 2.7 Replan Gate

触发以下任一条件时，Owner 必须暂停继续扩张并重新规划：

- Scope Delta 超阈值；
- 连续 N 轮没有新增目标级 Evidence；
- 关键 blocker 持续存在；
- 预估工作量显著偏离；
- 技术方案开始改变已接受架构/需求；
- Human 可见进度与工程活动出现明显背离。

Replan 可以由 Owner 自动完成；只有涉及 Authority 的范围、产品、架构、风险改变才升级 Human。

### 2.8 Human Progress Projection

Human 默认看到稳定六项，而不是底层日志：

1. 当前 Goal；
2. 当前阶段；
3. 当前动作；
4. 已证明的 Outcome / Evidence；
5. Scope Delta；
6. Blocker + Stop Condition。

当范围显著变化时必须主动显示原因，不能等 Human 追问“你在做什么”。

## 3. 关键不变量

- `局部正确 != 全局正确`
- `发现问题 != 自动获得执行该问题的范围`
- `更多代码/Review != 更多产品进展`
- `Blocker 存在时，可执行范围必须收缩而不是扩张`
- `连续执行 != 无限执行`
- `Human 不需要当继续按钮，但必须始终能理解当前产品/Goal状态`
- `Scope Change 必须显式、可追溯、可治理`

## 4. 必须成为运行时能力，而不是文档规则

后续 HyAgent Runtime 至少需要维护：

```text
GoalExecutionState
├─ goal_id
├─ outcome_id
├─ phase
├─ in_scope
├─ out_of_scope
├─ required_evidence
├─ acceptance_criteria
├─ stop_conditions
├─ blocker_state
├─ allowed_actions_when_blocked
├─ scope_budget
├─ scope_delta
├─ evidence_delta
├─ static_iteration_count
└─ last_replan_reason
```

Owner 可以提出新的 Work / Action，但是否能进入执行队列，必须由独立的 Goal Stewardship Gate 判断。

> **Owner 负责想下一步；HyAgent Runtime 负责判断这一步是否仍属于当前 Goal。**

Owner 不能同时扮演“提出动作的人”和“批准自己扩大范围的人”。

## 5. 用户产品体验

用户不应该实时盯住 Agent。HyAgent 默认应提供稳定的 Goal 运行卡片，而不是流水账式日志。例如：

```text
当前目标：完成 P0A-02 事实库验证
当前阶段：执行验证
当前动作：恢复 Go 1.27 测试执行入口
已证明：实现已完成；静态不变量已建立
尚未证明：真实 go test / crash / FTS 运行结果
范围变化：+0（范围冻结）
阻断：GitHub Actions 无实际 step execution
停止条件：没有真实测试输出时不扩大实现范围
```

Human 不需要频繁回复“继续”，但始终能看出：系统当前为什么做这件事、距离目标还有多远、范围有没有变、为什么停住。

只有范围、产品、架构、不可逆风险等需要 Authority 的变化，才升级给 Human 决策。

## 6. 产品验收标准

防跑偏能力不能以“文档里写了规则”为完成。至少要能自动证明：

1. 一个 Action 无 Goal/Outcome 映射时不能进入执行；
2. Action 超出 `in_scope` 时进入 Replan/Authority Gate，而不是直接执行；
3. 关键 blocker 激活后，执行队列自动收缩到允许集合；
4. 连续静态迭代但 `evidence_delta=0` 达到阈值时自动触发 Replan；
5. Scope Delta 超阈值时自动冻结新增工作；
6. Owner 不能自行修改自己的 Goal Contract 或扩大 Authority；
7. Human 可以随时看到当前 Goal、动作、Evidence、Scope Delta、Blocker、Stop Condition；
8. 无 Human 参与时，系统能在“继续执行”和“应该停”之间自行做出受约束的正确选择；
9. 只有真正需要 Authority 的变化才请求 Human，而不是把 Human 重新变成 continue button。

## 7. 对本轮的映射

#87 真正需要的是运行 Evidence；当 #95 阻断后，继续从 V7 扩张到 V10 虽然局部修复多数合理，但没有新的运行 Evidence，且 Scope Delta 持续上升。因此 Drift Detector 应在早期触发：

`关键 Evidence 无增长 + blocker 未推进 + schema/test family/commit scope 连续增长 → REPLAN/FREEZE`

如果该机制存在，本轮不会需要 Human 最终用“你在做什么”来人工打断。

## 8. 产品结论

HyAgent 要解决的不是“让 Agent 永远不偏”，而是让偏航在系统层变得：

- **可检测**：知道当前动作与 Goal 的距离；
- **可阻止**：超出范围的动作进不了执行队列；
- **可恢复**：自动 Replan 回到当前 Goal；
- **可解释**：Human 始终能看到为什么继续、为什么停止；
- **可授权**：真正改变产品/架构/范围时才请求 Human。

目标不是降低 Agent 自主性，而是让自主性始终运行在 Goal、Scope、Evidence、Authority 和 Stop Condition 构成的护栏内。
