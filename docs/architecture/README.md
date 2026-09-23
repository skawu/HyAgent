# HyAgent 技术架构设计

> 当前状态：**PASS CANDIDATE / READY FOR HUMAN ARCHITECTURE REVIEW**  
> 产品基线：`docs/product/hyagent-product-design-v1.md`  
> Product Design Gate：PASS WITH P1 CONTINUATION  
> 技术选型：HOLD，等待 Human Architecture Gate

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
| [技术架构 Review Summary](architecture-review-summary.md) | **Human Review 首选入口。** 用较短篇幅说明架构核心结论、Reference Case 验证、Slice 0 和需要 Human 判断的问题 |
| [HyAgent 技术架构设计 V1](hyagent-technical-architecture-v1.md) | 当前技术架构主文档，按 Target-first 原则定义系统责任、事实、运行时、集成、安全、部署与演进 |
| [Architecture Gate V1](architecture-gate-v1.md) | 当前架构质量 Gate；已达到 PASS CANDIDATE，等待 Human Architecture Gate |
| [目标优先架构设计章程](target-first-architecture-charter.md) | 当前架构设计最高优先级原则，明确产品愿景不可被历史实现反向修改 |
| [Clean-sheet Review V1](architecture-clean-sheet-review-v1.md) | 识别历史 ADS 承载惯性并说明为什么需要重新推导目标架构 |
| [Clean-sheet 责任架构](clean-sheet-responsibility-architecture.md) | 从产品主闭环推导十个长期责任域 |
| [架构需求追溯矩阵](architecture-requirements-traceability.md) | 产品能力 → 稳定架构责任追溯 |
| [Canonical Facts 与状态模型](canonical-facts-and-state-model.md) | 定义 canonical semantic、external fact、projection、cache、observation、provenance 和多生命周期 |
| [Goal Stewardship 与负责人交接](goal-stewardship-and-handoff.md) | 定义持续负责人责任、Owner Continuity、Handoff、并发和 Human/AI Owner 接管 |
| [Engineering Governance Kernel 边界](engineering-governance-kernel-boundary.md) | 定义 ADS 在目标架构中应保留的治理语义，不绑定 ADS 现有代码 |
| [Work / Action / Execution 模型](work-action-execution-model.md) | 明确要交付什么、允许做什么、实际发生什么，并从 Git/Worker 历史模型解耦 |
| [运行时与执行架构](runtime-and-execution-architecture.md) | 定义 Goal Stewardship、Execution Target、bounded Action、Mutation Isolation 和执行恢复 |
| [Project Intelligence 与事实新鲜度](project-intelligence-and-freshness.md) | 定义项目事实 owner、freshness、Context Selection 与本地事实边界 |
| [本地事实、共享事实与离线同步](local-shared-facts-and-offline-sync.md) | 定义 Team Control Plane、Local-only Source、Offline Executor 和 reconnect 规则 |
| [专业能力选择与组合契约](professional-capability-selection.md) | 定义 Domain / Scenario / Skill / Experience 的选择、冲突、版本和 Context 绑定 |
| [安全、信任与部署边界](security-trust-and-deployment-boundaries.md) | 定义 Principal、Authority、data egress、Tool/Model/Provider/Device 信任边界和 Local/Team/Enterprise 演进 |
| [Reference Case Round 1](architecture-reference-case-walkthroughs.md) | 使用 HyAgent、Huayan、HyRemoteView、Device Worker、Provider Outage 等真实场景打架构 |
| [Reference Case Round 2](architecture-reference-case-round2.md) | 对 Owner Handoff、Device Flash、Offline、Baseline Change、Composite Action 等 P0 边界做压力验证 |

---

## 已稳定的架构方向

1. **产品愿景不可被历史实现反向修改。**
2. ADS 保留的是已验证的 Engineering Governance 语义，不是既有代码形态。
3. 持续负责人能力定义为 **Goal Stewardship / Owner Continuity**，不要求固定 Owner Agent 或常驻 Runtime。
4. canonical 表示语义 Authority，不等于单一中心数据库。
5. Goal / Design / Work / Action / Execution / Change / Validation / Evidence / Review / Delivery / Acceptance 保持独立语义和生命周期。
6. Authority 与 Capability 分离。
7. Execution Target 覆盖 source、document、CI、Provider、Device、Runtime、Deployment 等，不以 Git Repository 为中心。
8. `Claim / Lease / Worker Acquisition` 降级为按需调度/一致性策略。
9. 全局 one-writer 升级为 **Mutation Isolation**，允许不冲突 Work 隔离并行。
10. Project Intelligence 与 Context Selection 分离，不靠长 Prompt 维护项目事实。
11. Domain / Scenario / Skill / Pattern / Recipe / Failure Signature / Experience 是专业能力对象，不是固定 Agent 角色。
12. Provider-neutral semantic 与 Provider Binding 分离。
13. Chat / Prompt 不作为唯一事实库、Authority 或执行契约载体。
14. Local Source 可以不出网；shared semantic 与 local sensitive payload 可以分离。
15. Local → Team → Enterprise 允许改变部署和基础设施，但不重写产品语义。

---

## 十个第一性责任域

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

## Reference Case 结果

已经完成两轮真实场景验证。

Round 2 结论：

> **PASS CANDIDATE / NO NEW P0 ARCHITECTURE GAP**

并且没有任何场景要求恢复以下历史实现为通用前提：

- 全局 Worker Loop；
- universal Claim / Lease；
- Project-wide one-writer；
- GitHub canonical store；
- Owner 必须常驻 Agent；
- 所有执行绑定 Git branch；
- 所有事实集中一个数据库；
- 所有源码/Context 上传中央；
- distributed transaction engine 作为 Core 前提。

---

## 当前明确不决定

Human Architecture Gate 前仍不锁定：

- 编程语言和框架；
- 数据库与是否单库/多库；
- HTTP / RPC / Event 技术；
- 消息总线与 workflow engine；
- Agent / Model SDK；
- Owner 是否长驻进程；
- Worker push / pull / queue / scheduler；
- Claim / Lease 的实现；
- Kubernetes；
- policy / observability / identity 具体产品；
- vector database；
- 是否直接复用某段 ADS 代码。

这些只有 Human Architecture Gate PASS 后才进入 Technology Selection / Capability Mapping。

---

## 当前 Gate

当前 Architecture Gate：**PASS CANDIDATE / READY FOR HUMAN ARCHITECTURE REVIEW**。

这表示：

- 产品能力已经有目标架构承载；
- 关键责任/事实/运行/信任边界已稳定到可评审程度；
- 两轮 Reference Case 未发现新的 P0 架构缺口；
- 架构已经摆脱 ADS 历史实现负担；
- Technology Selection 仍未开始。

下一步是 Human Architecture Gate。