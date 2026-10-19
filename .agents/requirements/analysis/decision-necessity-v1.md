# 决定必要性分析 V1 — Human Authority / Owner 可决 / Executor 可决

> Status: OWNER ANALYSIS · 判据经 Human `HRE-20261019-002` 认可 · **NOT IMPLEMENTED / NOT ENGINEERING ACCEPTED**
> Authority: root `AGENTS.md` 与 `.agents/` 已接受事实；本文是分析候选，不改写 canonical 合同。
> Trigger: Human 质询「这些需要 Human 决策的必要性是什么」，并指出 Owner 可决动作被错误升级为 Human 选择题。

## 1. 问题

当前「是否升级 Human」依赖 Owner 临场判断。后果有两端：

- **过度升级**：安装工具链、清理失效 worktree、发布状态记录等可逆本地动作被做成 Human 选择题，把 Human 变成「继续」按钮，违反 `HRE-20260928-028` 的意图。
- **升级不足**：若由执行者自行决定验收阈值或技术选型，会出现「自证通过」，违反 `Result != Engineering Acceptance` 与 `technical blocker cleared != execution authorized`。

两端都不能靠模型自律修复（`HRE-20260928-021`）。

## 2. 判据（Human 已认可）

一个待决事项**只有**满足下列任一条件时，才可以升级为 Human 决定：

| 代码 | 判据 | 判定问题 |
|---|---|---|
| `ACCEPTANCE_CHANGE` | 改变已接受的需求或验收标准 | 这个动作是否让「通过」变得更容易？ |
| `AUTHORITY_CHANGE` | 改变授权/范围/路线（技术栈、目标分支、合并） | 决定者是否有权授予自己所主张的权限？ |
| `LEGAL_COMMITMENT` | 形成对外不可逆或法律承诺（许可、发布、供应链） | 失败时谁承担法律与商业后果？ |
| `RESOURCE_COMMITMENT` | 占用 Human 独占资源（机器、时间窗口、硬件、账号额度） | Agent 是否拥有该资源？ |
| `VALUE_TRADEOFF` | 无技术真值的取舍（功能/性能/成本/体验） | 是否存在唯一可证明正确的答案？ |

五条均不成立 → **Owner 可决**；Owner 可决且无跨 Agent/越界副作用 → **Executor 可决**。

## 3. 本轮映射

| 事项 | 判定 | 依据 |
|---|---|---|
| 性能预算 512 MB / <1 % 是否拆分 | `ACCEPTANCE_CHANGE` + `VALUE_TRADEOFF` | 改的是已接受验收阈值 |
| 移出 WebView2 或换客户端技术栈 | `ACCEPTANCE_CHANGE` + `AUTHORITY_CHANGE` | 改已接受 Technology 绑定 |
| `#92` 许可/随包通知 | `LEGAL_COMMITMENT` | 对外发布与法律责任 |
| 8 h / 4C·8GB / WebView2 缺失 | `RESOURCE_COMMITMENT` | 需要专属机器与连续时间窗口，不是方案选择 |
| 合并 #137 / #142 | `AUTHORITY_CHANGE` | 集成权不在执行者 |
| 安装 Go、prune worktree、发布状态记录、写 Evidence/Decision | 无（Owner 可决） | 可逆、在授权范围内、不改变事实 |

## 4. 失败模式与反向约束

- `OWNER_DECIDABLE` 被升级为 Human：记为**缺陷**（Human 中断成本），不是「谨慎」。
- `HUMAN_AUTHORITY` 被降级为 Owner 决定：记为**越权**，必须回滚并补 Evidence。
- 分类缺失时默认**不得**上报 Human，也不得自行扩大范围；先补分类再行动。

## 5. 建议的机器投影（未实现）

1. 执行 packet / 待决项携带 `decision_class` 与 `reason_code`，由 validator 做确定性检查（未知值 fail-closed）。
2. Human 界面只展示 `HUMAN_AUTHORITY` 项；`OWNER_DECIDABLE` 显示为「已决 / 执行中」并附理由。
3. 统计「错误升级率」与「越权率」，作为 Owner 能力的可观测指标。
4. 不改 `execution-contract-v1` 历史工件；以 v2 projection 增量扩展，遵循 `#126` 对版本化的同类处理。
