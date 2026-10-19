# P0A-05 正向 No-op 与不确定副作用和解 — 详细设计候选 V1

> Status: **DESIGN CANDIDATE / NOT ACCEPTED / IMPLEMENTATION HOLD**
> Issue: #130（父 #88）。本文是 #130 要求的「minimal Detailed-Design candidate」，**不授予任何实现授权**。
> 依据 #130 现行裁定：在设计候选与权威路径被接受前，不得编辑 #88 代码、不得新增 IAM/RBAC、不得添加 gate 字符串、不得宣称正向恢复可用。
> 现有 fail-closed 行为（`ErrNoCompletionBasis` + `UnsupportedNoOpAuthorityPath`）保持不变。

## 1. 问题边界

两类缺失，都必须在不改变已接受语义的前提下补：

| 缺失 | 现状 | 需要的正向出口 |
|---|---|---|
| **Work No-op 完成** | `NoOpCompletion` 声明后仍 fail-closed | 「这个工作确实不需要新动作」的可审计依据 |
| **UNCERTAIN 副作用和解** | 已启动但未成功的变异被永久围栏，不重放 | 把 `UNKNOWN` 判别为 `NOT_APPLIED`（可重试）或 `APPLIED_RECONCILED`（永不重放） |

共同约束：`UNKNOWN` 永远保持围栏；任何出口都不得由模型自述产生。

## 2. 复用面（不新建子系统）

| 关注点 | 复用的已接受表面 |
|---|---|
| 目标/范围/修订 | `goalguard`（`CurrentGoal`、`Grant`、`VerifyGrant`） |
| 需求实现与验收权威 | `realization`（`RecordAcceptance`、`VerifyAuthority`、`RegisterAuthorityReference`） |
| 持久事实 | `factstore`（同一事务写入决策与投影） |
| 责任归属 | `responsibility`（资源责任必须 KNOWN，UNKNOWN/CONFLICT 拒绝） |
| 调用/记录 | `agentloop`（`ReconcileUncertainInvocation`、`ToolInvocation`、`Result`） |

不引入：IAM/RBAC、新 gate 字符串、新 Agent Loop 状态、独立运行时模块。

## 3. 决策生产与消费

```text
Producer（受权的人/工具，具名）
  → 生成 ReconciliationDecision{DecisionID, Gate, Outcome, GoalID, GoalRevision,
                                 WorkID, ExecutionID, InvocationID, ActionIdentity,
                                 DecidedBy, Reason, AppliedEffect?}
Consumer（loop）
  → 校验：Grant 有效 ∧ 目标修订当前 ∧ 调用与 ActionIdentity 匹配 ∧ 观察真实执行过
  → 落盘：决策 + 调用后恢复标记，同一事务
  → 出口：NOT_APPLIED → 允许新 attempt；APPLIED_RECONCILED → 该 ActionIdentity 永不重放
```

`Gate` 取自已接受权威映射表，**不是**自由文本；表由 Human Authority 接受后才生效（空表 = 全拒，即现状）。

## 4. 判别谓词（输入/输出）

- 输入：只读观察工具的真实执行结果（`Result` + `ResultID`），不是文件存在性、不是模型陈述。
- 谓词必须由**具名责任方**提供并登记（`responsibility` 覆盖该资源的数据维度）。
- 输出：`NOT_APPLIED` / `APPLIED_RECONCILED` / `UNKNOWN`。输出 `UNKNOWN` 时维持围栏，不构成出口。
- 观察与决策必须绑定同一 `InvocationID` + `ActionIdentity` + 当前 `GoalRevision`；跨工作、跨执行、过期修订一律拒绝。

## 5.  provenance 与失效

- 每条决策记录 `provenance`：谁、依据哪个权威引用、观察的 `ResultID`、时间。
- 失效：目标修订前进 → 旧决策对新 attempt 无效；资源责任变为 UNKNOWN/CONFLICT → 相关出口撤销；观察结果被后续事实取代 → 重新判别，不叠加。

## 6. 恢复重放

崩溃后 `RecoverWork` 必须能从持久事实重建：已和解的调用按其出口继续（不重放 / 可重试），未和解的维持 `RECOVERY_REQUIRED`。重放不得执行任何未注册为新 attempt 的动作。

## 7. 负向设计一致性（实现前必须先有的测试集）

| 用例 | 期望 |
|---|---|
| 无关需求的验收被当作本工作的完成依据 | 拒绝 |
| 过期目标修订的决策 | 拒绝 |
| 伪造/未执行的观察（文件存在性充当权威） | 拒绝 |
| 副作用含糊（部分应用） | 维持 `UNKNOWN` 围栏 |
| 同一 `ActionIdentity` 双重重试 | 第二次拒绝 |
| No-op 假完成（无权威的 `NoOpCompletion`） | 拒绝并保持 `UnsupportedNoOpAuthorityPath` |
| 责任 UNKNOWN/CONFLICT 时的出口 | 拒绝 |
| 空权威映射表 | 全部拒绝（= 现状） |

## 8. 接受条件

1. 上述负向用例全部以真实失败证明（不是断言字符串）；
2. 权威映射表由 Human Authority 接受并落盘；
3. 任一正向出口都有可复现命令与原始输出；
4. 未改变 `#88` 已接受的最小基线语义。

在 1–4 全部满足前，实现保持 HOLD；本文件本身不构成授权。
