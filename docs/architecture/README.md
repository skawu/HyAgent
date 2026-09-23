# HyAgent 技术架构设计

> 当前状态：ACTIVE / TARGET-FIRST ARCHITECTURE REWORK  
> 产品基线：`docs/product/hyagent-product-design-v1.md`  
> Product Design Gate：PASS WITH P1 CONTINUATION  
> 技术选型：HOLD

本目录承载 HyAgent 技术架构设计。

当前架构阶段只有一个不可变前提：**已经通过 Human Product Design Gate 的产品目标与产品愿景。**

ADS 的历史设计、运行经验和失败记录继续作为高价值输入，但不构成目标架构的实现约束。现有代码、历史模块、Bootstrap、Worker Loop、GitHub 工作流、长 Prompt 和既有目录都可以全部重做。

架构推导顺序固定为：

`产品目标 → 端到端场景 → 稳定责任 → 稳定事实 → 变化轴 / 信任边界 → 逻辑架构 → 部署边界 → 技术选型`

不允许采用：

`现有 ADS 有什么 → HyAgent 就设计成什么`

---

## Human 主入口

| 文档 | 用途 |
| --- | --- |
| [目标优先架构设计章程](target-first-architecture-charter.md) | **当前架构设计最高优先级原则。** 明确哪些产品目标不可改变、哪些历史实现全部重新开放，以及怎样从最终愿景推导目标架构 |
| [Clean-sheet Review V1](architecture-clean-sheet-review-v1.md) | 审查当前 Architecture Draft 中仍受 ADS 历史实现影响的部分，并定义 Target-first Rework 顺序 |
| [Clean-sheet 责任架构](clean-sheet-responsibility-architecture.md) | 从产品主闭环重新推导 Human Experience、Goal Stewardship、Requirement & Design、Governance、Execution、Project Intelligence 等长期责任域 |
| [HyAgent 技术架构设计 V1](hyagent-technical-architecture-v1.md) | 当前技术架构主文档，按 Target-first 原则重构系统边界、运行时、事实、安全、部署与演进 |
| [架构需求追溯矩阵](architecture-requirements-traceability.md) | 把已通过产品能力映射到**架构责任**，而不是直接映射到历史模块 |
| [Canonical Facts 与状态模型](canonical-facts-and-state-model.md) | 定义 canonical semantic、external fact、projection、cache、observation、provenance 和多生命周期边界 |
| [运行时与执行架构](runtime-and-execution-architecture.md) | 以 Goal Stewardship、Execution Target、bounded action 和 Mutation Isolation 重新定义运行时与执行边界 |
| [Goal Stewardship 与负责人交接](goal-stewardship-and-handoff.md) | 定义一个 Goal 的持续负责人责任、Owner Continuity、Handoff、并发和 Human/AI Owner 接管语义 |
| [安全、信任与部署边界](security-trust-and-deployment-boundaries.md) | 定义 Principal、Authority、data egress、Tool/Model/Provider/Device 信任边界和 Local/Team/Enterprise 演进 |
| [Reference Case Walkthroughs](architecture-reference-case-walkthroughs.md) | 使用 HyAgent、Huayan、HyRemoteView、Device Worker、Provider Outage、Owner Handoff 等真实场景打架构 |
| [Architecture Gate V1](architecture-gate-v1.md) | 当前架构质量 Gate、已通过项、P0 Rework 与技术选型解锁条件 |

---

## 架构设计硬规则

1. **产品愿景不可被历史实现反向修改。**
2. ADS 需要保留的是已验证的工程治理语义，不是既有代码形态。
3. `ADS Core` 只表示 Engineering Governance Kernel 的语义来源，不代表必须复用现有服务、进程、Schema 或目录。
4. 产品要求的是持续负责人能力，不是固定 Owner Agent 或常驻 Runtime。
5. Claim、Lease、Writer、Worker Acquisition、Git Branch 等只在解决具体问题时采用，不是通用架构前提。
6. canonical facts、external facts、projection、cache、telemetry 必须区分，但 canonical 不代表必须集中存进同一个数据库。
7. Goal / Design / Task / Execution / Change / Validation / Evidence / Review / Delivery / Acceptance 保持独立语义和生命周期。
8. Authority 与 Capability 分离。
9. Provider-neutral semantic 与具体 Provider Binding 分离。
10. Chat / Prompt 不作为唯一事实库、Authority 或执行契约载体。
11. 架构必须覆盖源码、文档、CI、诊断、设备、运行环境等工程目标，不能只围绕 Git/PR 设计。
12. 系统面向最终目标完整设计，实现按真实可用垂直切片演进。

---

## 当前第一性责任域

当前 Review 不先冻结模块，而从以下责任域推导边界：

| 责任域 | 核心问题 |
| --- | --- |
| Human Experience | Human 怎样表达需求、处理 Decision、体验 Delivery、完成 Acceptance |
| Goal Stewardship | 谁持续对完整 Goal 负责，怎样跨 Agent/Model/Session 保持连续 |
| Requirement & Design | 怎样把持续输入综合成 current Design Baseline |
| Engineering Governance | 怎样保证 Authority、边界、Evidence、Review、Acceptance 和 completion 可信 |
| Engineering Execution | 怎样让 Human/Agent/CI/Device 在受控边界完成真实工程工作 |
| Project Intelligence | 怎样维护项目当前真实情况，而不是反复从 Prompt 猜 |
| Professional Capability | 怎样组合 Domain / Scenario / Skill / Experience |
| Evidence & Delivery | 怎样把真实结果变成 Review 输入和 Human 可验收 Delivery |
| Integration | 怎样连接 VCS、CI、文件、设备、模型与企业系统 |
| Trust & Assurance | 怎样处理身份、权限、安全、审计、provenance、stale facts、并发与降级 |

这些责任域不是微服务列表。

---

## 当前明确不决定

Architecture Design V1 在 Gate 前不锁定：

- 编程语言和框架；
- 数据库与是否单库/多库；
- HTTP / RPC / Event 技术；
- 消息总线与 workflow engine；
- Agent / Model SDK；
- Owner 是否长驻进程；
- Worker push / pull / queue / scheduler 策略；
- Claim / Lease 的具体实现；
- Kubernetes；
- 具体 policy / observability / identity 产品；
- vector database；
- 是否直接复用现有 ADS 代码。

这些只有在目标责任、事实边界、运行模型和信任边界稳定后才进入 Technology Selection / Capability Mapping。

---

## ADS 历史资料的使用方式

`technical-architecture.md` 是 ADS 阶段历史目标架构草案，只作为 research input。

历史资料有两种价值：

- 已经过真实工程验证的语义，可继续作为设计证据；
- 已经暴露的问题和失败，可作为反例与架构测试用例。

任何历史模块要进入当前稳定架构，都必须重新回答：

> 如果今天没有这段历史实现，仅从 HyAgent 产品目标出发，我们是否仍然需要这个边界？

回答不清楚，则不进入稳定架构基线。

---

## 当前 Gate

当前 Architecture Gate：**REWORK / TARGET-FIRST**。

Reference Case Round 1 已完成，没有发现必须恢复全局 Worker Loop、Claim、Lease、one-writer、GitHub canonical store、常驻 Owner Agent 等历史假设。

当前 P0 继续收敛：

- Goal Stewardship ownership / handoff；
- Engineering Governance Kernel 精确边界；
- bounded Action / Work / Execution 最小契约；
- Project Intelligence freshness / update ownership；
- Local / shared facts 与 offline sync；
- Reference Case Round 2。

Technology Selection 和 Implementation 继续 HOLD。
