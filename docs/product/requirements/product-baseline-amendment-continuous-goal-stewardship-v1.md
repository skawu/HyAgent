# HyAgent 产品基线补充：连续目标守护与防跑偏 V1

> 状态：ACTIVE PRODUCT BASELINE AMENDMENT  
> Evidence：HRE-20260928-018 / 019 / 020

## 1. 产品问题

长期 Agent 工作普遍存在一种结构性风险：每一步局部上都有理由，但动作不断自我扩张后，最终偏离原始 Goal、范围、Required Evidence 或 Stop Condition。

HyAgent 不得把这一问题归结为“模型偶尔不够聪明”，也不得要求 Human 通过频繁确认来补偿。连续目标守护必须成为 HyAgent 面向用户的软件工程控制能力。

这不是只针对 HyAgent 自身 dogfooding 的内部治理，而是 AI Agent 产品的通用问题。HyAgent 必须把“长任务不跑飞、偏航可恢复、Human 不必盯守”作为核心产品价值之一。

## 2. 产品原则

> **模型负责产生智能候选，HyAgent 负责持续守住方向。**

> **局部正确不等于全局正确。**

> **发现问题不等于自动获得执行该问题的范围。**

> **连续执行不等于无限执行。**

> **Human 不应成为继续按钮，但必须始终能理解当前 Goal 是否仍在正确方向上。**

## 3. P0 产品要求

### PBA-GOAL-001 — Goal Contract 必须成为运行时控制对象

每个活动 Goal 必须具有机器可检查的执行合同，至少包括：

- Desired Outcome；
- In Scope / Out of Scope；
- Required Evidence；
- Acceptance Criteria；
- Stop Conditions；
- Blocker 与 Blocker 下允许动作；
- Escalation Conditions；
- Scope / Review Budget。

Owner/Executor 不能静默修改自己的 Goal Contract；需要变化时必须进入 Replan。

### PBA-GOAL-002 — 所有新动作必须经过 Action Admission Gate

任何新 Action / Work Package 进入执行前，HyAgent Runtime 必须独立检查：

- 是否能追溯到当前 Goal / Outcome；
- 是否在已授权 Scope 内；
- 是否有明确 Evidence Value；
- 是否受当前 Blocker 影响；
- 是否消耗 Scope / Review Budget；
- 是否涉及新的 Authority。

输出至少为：`允许执行 / 延后 / 进入 Backlog / 自动重规划 / 需要 Human 决策 / 拒绝`。

Owner 可以提出动作，但不能自行无限批准范围扩张。

### PBA-GOAL-003 — Scope Delta 必须成为一等事实

HyAgent 必须持续记录与 Goal Contract 相比的范围变化，包括但不限于：

- 新文件、模块、服务、依赖；
- schema / migration；
- 新测试族；
- 新 Issue / Work Package；
- 工程规模显著增长；
- Acceptance Criteria / Technology / Architecture 影响。

Scope Change 不得隐式发生。

### PBA-GOAL-004 — 必须持续检测偏航

HyAgent 至少检测：

1. 目标偏航：Action 无法映射到 Goal / Outcome；
2. 范围偏航：Scope Delta 持续增长或超出预算；
3. 证据偏航：工程活动持续增长但 Required Evidence 不增长；
4. 阻断偏航：关键 Blocker 未推进却持续产生外围工作；
5. 权限偏航：Agent 通过重解释 Goal/Scope 变相扩大 Authority；
6. 进度偏航：工程 Activity 与产品 Outcome Progress 明显背离。

### PBA-GOAL-005 — 偏航必须自动纠偏，而不只是告警

达到偏航阈值时，HyAgent 必须能够自动：

- 拒绝新增外围 Action；
- 冻结范围扩张；
- 将非阻断的新发现转入 Backlog；
- 收缩到 Blocker Resolution / Required Evidence；
- 重新规划剩余工作；
- 只有涉及产品、架构、范围、风险、不可逆操作或其他 Authority 时才升级 Human。

### PBA-GOAL-006 — Blocked 状态必须收缩允许动作集合

关键 Blocker 存在时，系统不能只是禁止 PASS；必须把允许动作集合收缩到：

- 解决 Blocker；
- 已批准的 bounded safe work；
- 状态同步；
- Replan；
- Stop / Escalate。

禁止以“顺便还能做”为理由无限生成新工作。

### PBA-GOAL-007 — Human 必须持续获得 Goal 状态投影

Human 默认应看到：

- 当前 Goal；
- 当前阶段；
- 当前动作；
- 已证明 Outcome / Evidence；
- Scope Delta；
- Blocker；
- Stop Condition；
- 是否发生 Replan / Drift。

不能用底层 Agent 活动日志替代 Goal 状态。

### PBA-GOAL-008 — 自主性不能通过频繁 Human 确认换取

正常低风险、范围内的软件工程活动应持续自主推进。只有真正需要 Authority 的变化才升级 Human。

防跑偏目标不是“让 Agent 少做”，而是“让 Agent 在正确方向上自主做”。

## 4. 有效解决的验收标准

不能以“有 Drift 告警”视为解决。必须验证完整闭环：

`预防 → 检测 → 限制 → 重规划 → 必要时升级 Authority → 恢复自主执行 → Human 状态投影`

至少通过以下产品级 Reference Cases：

1. Action 无 Goal 映射 → 不进入执行池；
2. Blocker 存在且 Evidence Delta=0，外围 Scope 持续增长 → 自动 Freeze/Replan；
3. 连续静态 Review 发现新问题但不阻断 Acceptance → 自动 Backlog，而非无限执行；
4. 小范围、低风险、目标内缺陷 → 自动修复，不打扰 Human；
5. Owner 尝试通过修改 Goal/Scope 为自身新动作授权 → 拒绝或进入 Replan Gate；
6. 工程活动大量增加但产品 Outcome 不增长 → Human Progress 不得显示虚假进展；
7. 真正需要产品/架构/风险决策 → 精确升级 Human，提供事实、选项、影响与建议；
8. Human 中途询问“现在在做什么”时，系统能从 Current Truth 直接回答，而不是重新总结聊天历史；
9. 自动 Replan 后能够恢复自主执行，而不是永久停止；
10. 对模拟长任务进行故障注入时，系统能在预设 Scope / Evidence / Blocker 阈值内主动纠偏，不依赖 Human 人工发现。

成功标准不是承诺 Agent 永不偏航，而是：

> **偏航不能无界扩散；在 Human 被迫人工打断之前，HyAgent 应能够主动发现、限制并恢复方向。**

## 5. 产品定位影响

该能力应成为 HyAgent 与单纯 AI Coding Assistant / Agent Runner 的重要差异：

> **HyAgent 不只让 Agent 能工作，更持续对“工作是否仍然在把产品带向 Human 想要的结果”负责。**

因此 Goal Stewardship、Action Admission、Drift Detection、Replan 与 Human Progress Projection 属于 HyAgent 稳定主干，而不是某种开发语言、IDE、模型或 Agent Framework 的扩展能力。
