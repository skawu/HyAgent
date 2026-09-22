# 10 — Product Slices 与 Roadmap

## 1. 原则

HyAgent 的最终架构可以完整设计，但实现必须按可用垂直切片推进。每个 Slice 都要让用户完成真实任务，并用真实结果决定下一步。

```mermaid
flowchart LR
    V[Vision & System Design] --> S0[Slice H0]
    S0 --> U0[Real Usage]
    U0 --> S1[Next Slice]
    S1 --> U1[Real Usage]
    U1 --> S2[Next Slice]
```

Roadmap 是当前假设，不是不可修改的承诺。

## 2. Slice H0 — Design-backed Engineering Control

**用户价值**：一个真实项目可以在 HyAgent 的目标 Contract 下完成一次受控工程任务。

最小闭环：

```text
Project onboarding
-> WorkItem / Task
-> Execution Contract
-> bounded local execution
-> validation
-> evidence
-> review / acceptance
-> visible result
```

产品入口可以是 CLI + 简单 Web，不要求完整 Workspace。

必须验证：

- repo-local Project Profile；
- Authority / Contract；
- Local Worker safety；
- Evidence provenance；
- PASS / REWORK / HUMAN_DECISION；
- no hidden chat authority。

## 3. Slice H1 — Standalone HyAgent Kernel

**用户价值**：HyAgent 仓库自身拥有可运行的工程控制内核，不依赖 Huayan runtime。

增加：

- Work/Task/Execution persistent model；
- Contract validator；
- Policy/Gate；
- Result/Evidence；
- GitHub reference adapter；
- minimal local Worker；
- observability。

该 Slice 才决定 Huayan 哪些能力 `REUSE_EXACT / ADAPT / REWRITE / RETIRE`。

## 4. Slice H2 — Single Consumer Project

**用户价值**：一个真实 Consumer 只通过 `.hyagent/` Project Profile/Rules/Skills 使用 HyAgent，不修改 Core。

优先 Consumer 可选择 Huayan 或 HyRemoteView，选择依据是可验证闭环成本，而不是历史先后。

## 5. Slice H3 — Worker-assisted Continuous Execution

**用户价值**：注册 Worker 可以从 Owner-admitted work projection 中机械领取并连续完成多个 bounded execution。

增加：

```text
READY projection
-> acquire / arbitration
-> Assignment
-> execute
-> Result exact readback
-> recycle
-> next work
```

Worker 仍不拥有 roadmap、scope、architecture、acceptance。

该 Slice 只有在 Huayan #2776 等候选能力通过最终 Acceptance、Generic portability review 后才复用其实现。

## 6. Slice H4 — Professional Agent 0.1

**用户价值**：HyAgent 不只是控制外部 Agent，而是自身完成一个专业领域的端到端工程任务。

建议首个 Domain：Qt/C++ Cross-platform。

闭环：

```mermaid
flowchart LR
    T[Task] --> C[Composition]
    C --> X[Context]
    X --> A[Agent Runtime]
    A --> G[Control Gate]
    G --> R[Tool Runtime]
    R --> V[Validation]
    V --> E[Evidence]
    E --> AC[Acceptance]
```

验收必须使用真实缺陷/功能任务，不用 Hello World。

## 7. Slice H5 — Multi-domain Engineering

**用户价值**：同一 Task 组合多个 Domain，例如：

`Qt Embedded + Rockchip Debugging + Multimedia`

重点验证 Composition、Context、Failure Signature 和 Validation Recipe 的组合质量。

## 8. Slice H6 — Cross-project Knowledge

**用户价值**：一个项目验证过的 Skill/Pattern/Failure Signature 能在第二项目中被发现、验证和复用。

增加 Experience promotion / replay / portability evidence。

## 9. Slice H7 — Team / Enterprise Runtime

当真实使用出现多人、多 Worker、共享项目、HA 和安全隔离需求后，再引入 Team Server / distributed runtime。

这时才评估 NATS、Temporal、Kubernetes、SPIFFE 等基础设施是否成为必需。

## 10. Technical Waves

Technical Wave 不能替代 Product Slice。一个 Slice 可以包含多个技术波次：

```mermaid
flowchart TB
    S[Product Slice] --> W1[Contract / Schema]
    S --> W2[Core / Application]
    S --> W3[Adapter / Runtime]
    S --> W4[UI / Entry]
    S --> W5[Conformance / Telemetry]
```

每个 Wave 都必须指明服务哪个 Slice。

## 11. 阶段 Gate

每个 Slice 只有同时满足以下条件才能 PASS：

- **Usable**：目标用户能完成真实任务；
- **Repeatable**：第二次不需要重新发明流程；
- **Observable**：关键过程和失败可观测；
- **Verifiable**：结果有验证和 Evidence；
- **Bounded**：明确当前不支持什么；
- **Learned**：真实使用产生下一阶段输入。

## 12. 使用数据

每个 Slice 至少记录：

- first-pass machine validation；
- first-pass semantic acceptance；
- rework rounds；
- human decision rate；
- unnecessary escalation；
- scope drift；
- invalid/missing evidence；
- task time/steps（来源可靠时）；
- onboarding friction；
- repeated failure signatures；
- skill/pattern reuse；
- 用户是否继续使用。

阶段结束必须根据这些数据重新排序下一 Slice，而不是自动执行旧 roadmap。

## 13. Huayan 迁移的位置

Huayan -> HyAgent 不是独立产品阶段，而是 Capability sourcing / Consumer onboarding 工作。

迁移顺序由目标设计决定：

```text
Target Capability
-> source provenance
-> semantic fit
-> portability fit
-> REUSE / ADAPT / REWRITE / PROJECT / PROVIDER / RETIRE
```

在 System Design Baseline 和 Capability Map 未通过前，不启动大规模 Core extraction。
