# MVS-Trial 切片契约 V1 — 第一个可试用版本

> Status: **M0–M4 已达成（2026-10-20）**——按 §1 定义的第一个可试用版本已存在：一个 Human 确认的计划能通过 CLI 在真实工作区被执行、恢复、查看状态并被 Human 验收，证据见 `mvs-trial-m4-evidence-2026-10-20.md`
> Authority: root `AGENTS.md`、`.agents/README.md`、已接受 Product Requirements V4 / Product Design V5 / Architecture V3 / Detailed Design V2 / Technology Selection V3、`HYDEC-20261019-001`
> 本文是计划投影，不改变任何已接受基线；与已接受事实冲突时以已接受事实为准。
>
> **仍未解决（不因 M4 达成而关闭）**：`#130` 正向出口（设计与实现均 HOLD）、并发执行、运行时事实库落点（`.agents/state/` 与 workspace 契约冲突）、客户端载体与 `#92`。
> **并发已定性（2026-10-20）**：`internal/trialrun` 用一个测试两次实测——并发准入一次以 `SQLITE_BUSY` 失败，一次两个工作都以 `WORK_FAILED` 收场**而 `RunWork` 返回的 error 为 nil**。结论：①`RunWork` 的 error 不是完成信号，只有 `RunOutcome`（WorkState/StopReason）是；②并发 schedule 依赖工具耗时，不是安全 schedule。因此 runner 固定逐步执行，并在 `Session` 加锁防止调用方意外制造并发准入。真正的并行需要已接受 factstore 的显式并发策略——属设计决策。
> **M5 已交付（2026-10-20）**：`hyagentctl draft` 把提案映射成候选计划（`internal/trialdecompose`）。它丢弃未声明的工具、按工具自身声明的能力推导变异、把契约声明的必需证据归属到步骤、拒绝在多个必需证据之间猜测；候选计划**永不执行**，必须经 Human 确认为计划文件后才可 `run`。
>
> M5 冒烟中发现并修复的真问题：草稿步骤若未声明 `produces_evidence`，而目标契约声明了 `required_evidence`，则步骤在纸面可跑、实际不可完成——已接受的 loop 会以「没有可审计完成依据」拒绝完成。分解器现在负责归属证据，并在无法归属时拒绝，而不是把问题留给 Human 在运行时发现。

## 1. 「可试用」的定义

一个 Human 坐在自己的 Windows 机器上，给它一个真实目标；它自己能：

1. 把目标落成 accepted fact（目标录入）；
2. 分解成可执行工作项（分解结果由 Human 确认）；
3. 在 Goal Guard 准入下执行工作项（受边界的真实工具）；
4. 对每个工作项产出可核对的证据；
5. 报告「完成 / 未完成 / 不确定」而不自证；
6. 让 Human 在工作台或 CLI 上看到状态并做验收。

不满足以上任一条，都不叫可试用。

## 2. 范围

**在范围内（Trial v1）**

- 单用户、单机、单工作区、单目标
- CLI 作为主交互面（`hyagentctl` 子命令或 `hyagentd` 的 CLI 模式）
- 三个真实工具：`trial.fs.read` / `trial.fs.write` / `trial.cmd.run`（已实现，见 `internal/trialtools`）
- 证据落盘 + 命令结果真实性四态（`PASS` / `COMMAND_FAILED` / `TOOL_NOT_FOUND` / `ASSERTION_FAILED`）
- 崩溃后从 durable facts 恢复

**明确不在范围内**

- 桌面客户端改造、客户端载体决策、`#92` 分发合规
- 8 h soak、4C/8GB、WebView2 缺失、512 MB / <1 % 正式预算（试用期不以其为门）
- 团队协作、多产品、多工作区、模型自托管
- 通用工具生态（先只有三个工具，够跑通一个目标）

## 3. 工作假设（Owner 决定，需 Human 事后确认）

| 假设 | 理由 | 若 Human 反对的后果 |
|---|---|---|
| CLI 优先，桌面端延后 | 客户端当前不可达标且阻塞分发；Agent 先要能跑 | 界面工作量回到关键路径 |
| 工作清单由 Human 确认后执行 | 分解器质量未验证；先保证不越权 | 需实现分解器 + 自主准入，工作量增加 |
| 命令 allow-list 保守（默认只有 `go`、`git`、`npm`、`python`、`cmd`，且逐条可禁） | 命令执行是最高危面 | 需重新定义工具权限模型 |
| 试用期性能不设门 | 避免客户端问题阻塞内核验证 | 需先定客户端载体 |

## 4. 组件现状与缺口

| 组件 | 现状 | 缺口 |
|---|---|---|
| factstore / Goal Guard / responsibility | 完成，测试绿 | 无 |
| 工具抽象、准入链、证据合同 | 完成 | 无 |
| **真实工具集** | **已实现：13 项测试全绿（边界逃逸、超限、allow-list、`TOOL_NOT_FOUND` 与策略拒绝区分、输出有界、写后读回校验）** | 后续按目标需要扩展 |
| 目标 → 工作分解 | 无 | 分解器（可先用 Human 确认的静态清单） |
| `#130` 正向 No-op / 不确定和解 | 延后未实现 | 完成/未完成/不确定三态正确 |
| 循环驱动（tick / 并发 / 停机 / 恢复） | 结构在 | 持续驱动与崩溃恢复 |
| 验收写入 + CLI | 无 | 最小 CLI 与验收路径 |

## 5. 里程碑

| 里程碑 | 内容 | 出口条件 |
|---|---|---|
| M0 | 工具集 + 边界证明 | 13 项测试绿，`gofmt`/`vet` 净（**已达**） |
| M1 | 目标录入 + 工作清单确认 + 证据落盘 | 一个静态清单能跑：读文件 → 改文件 → 跑 `go test` → 证据可查 |
| M2 | 循环驱动 + `#130` 三态 | 中断后恢复不重复副作用；不确定不宣称完成。驱动已实现（`internal/trialrun/runner.go`：按计划顺序执行、成功步骤不重跑、取消即停、目标/工作登记幂等）；`#130` 正向出口仍 HOLD，设计候选见 `p0a-05-noop-uncertain-reconciliation-design-v1.md`；并发执行**不可用**——实测同一工作区第二次准入写事实库报 `SQLITE_BUSY`，在 accepted runtime 证明并发准入前不宣称该能力 |
| M3 | 验收路径 + CLI | Human 在 CLI 完成一次验收，状态可查（**已达成**，见 §8 冒烟证据） |
| M4 | 真实目标端到端 | 选一个真实目标跑通并留存证据（**已达成**：`mvs-trial-m4-evidence-2026-10-20.md`） |

## 6. 「跑通」的判定

- 有可复现命令与原始输出，不是叙述；
- 至少一次真实文件修改或真实命令执行，由 Agent 在准入下完成；
- Human 验收动作被记录为 fact；
- 全过程中没有伪造 `PASS`、没有越权写、没有丢失目标。

## 7. 风险

1. 分解器质量未知 → 用 Human 确认清单绕开，但产品自主性受限。
2. 命令执行的安全面 → allow-list + 责任检查 + 有界超时；任何绕过都必须先有设计决策。
3. 目标选得太大 → M4 的目标必须是可在数小时内完成的小目标。
4. 治理开销挤占执行 → 每个治理动作以「是否让 Agent 更可靠」为验收标准。

## 8. M3 CLI 冒烟证据（2026-10-20，真实执行）

`hyagentctl`（`runtime/hyagentd/cmd/hyagentctl`）子命令，全部在本机真实跑过：

```text
hyagentctl plan   --workspace <ws> --plan plan.json --ownership ownership.json
hyagentctl run    --workspace <ws> --plan plan.json --ownership ownership.json
hyagentctl status --workspace <ws> --plan plan.json
hyagentctl accept --workspace <ws> --goal goal.mvs-trial-smoke --actor human:local-owner --note "..."
```

实际输出（节选）：

```text
goal goal.mvs-trial-smoke — one real goal carried to acceptance through the CLI
scope [work.trial] · required evidence [ev.trial]
ownership res.workspace (USER, human:local-owner) resting on .../HRE-20261019-001-....md
steps 2
  1. w.write [work.trial] trial.fs.write (mutates)
  2. w.read [work.trial] trial.fs.read

w.write   SUCCEEDED  WORK_COMPLETED  ok
    reason: work completed: declared step finished [ACTION_BACKED]
w.read    SUCCEEDED  WORK_COMPLETED  ok
    reason: work completed: declared step finished [ACTION_BACKED]
all 2 steps completed

w.write  SUCCEEDED  executions=1  last=w.write#1  stop=WORK_COMPLETED  reason=work completed: ... [ACTION_BACKED]
w.read   SUCCEEDED  executions=1  last=w.read#1   stop=WORK_COMPLETED  reason=work completed: ... [ACTION_BACKED]

recorded accept:goal.mvs-trial-smoke:1792455451316799900 for goal goal.mvs-trial-smoke by human:local-owner
```

对应事实：两次 `run` 后 `executions=1` 未变（恢复没有重跑变异）；`output.txt` 内容为计划声明的 `written by hyagentctl`；验收被记成 `trial.human_acceptance` 事实，且**不是** Goal Guard / Requirement Realization / Engineering Acceptance——这三者在试用目标上尚不存在，本条只记录「谁在何时基于什么备注接受了这个结果」。

`accept` 的定位写在 `internal/trialaccept` 的包注释里：下游可以把它读作 Human 验收的证据，不得把它读作被授予的权威。
