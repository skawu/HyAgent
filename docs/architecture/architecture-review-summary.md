# HyAgent 技术架构设计 V1 — Human Review Summary

> 状态：Architecture Review Candidate  
> 目标：让 Human 用较短时间判断当前技术架构是否真正服务 HyAgent 最终产品愿景，而不需要逐页审阅所有专项文档。

---

## 1. 本轮架构设计解决了什么

这轮技术架构没有从 ADS 当前代码、GitHub 工作流、Worker Loop 或既有目录反推系统，而是从已经通过的产品愿景重新开始。

唯一不可变的上位目标仍然是：

`Human 提出需求 → HyAgent 负责人系统理解 → Design Baseline → 工程方案 → Task / Execution → Validation / Evidence → 负责人 Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

架构需要保证：模型可以换、Agent 可以换、Provider 可以换、Executor 可以换、部署可以从 Local 走向 Team/Enterprise，但这条产品闭环和责任关系不被破坏。

---

## 2. 最重要的架构结论

### 2.1 不再把 ADS 现有实现当目标架构

ADS 被保留的是已经验证过的 Engineering Governance 语义，例如 Authority、Policy、Evidence、Review/Acceptance、Provider-neutral、Knowledge lifecycle、fail-closed 等。

目标架构称其为 **Engineering Governance Kernel**。

现有 ADS 代码是否复用，后续逐 Capability 判定：

`REUSE / ADAPT / REWRITE / REFERENCE / RETIRE`

不存在“ADS Core 必须整体搬过来”的前提。

### 2.2 负责人是持续责任，不是一个 Agent Session

稳定的是 **Goal Stewardship / Owner Continuity**。

同一个 Goal 在同一时刻只有一个可解析的 Accountable Stewardship，但可以同时调用多个 Agent、Domain Specialist、Executor 和 Human Engineer。

负责人切换模型、Agent、进程甚至由 Human 接管时，都从 durable facts 恢复，不依赖上一轮聊天记忆。

### 2.3 事实架构不等于中心数据库

`canonical` 表示语义 Authority，而不是所有事实必须存进一个数据库。

架构明确区分：

- HyAgent-owned Semantic Fact；
- External-owned Fact；
- Projection / Index；
- Cache；
- Telemetry / Observation。

本地源码、设备数据、敏感 Evidence 可以留在本地，团队层只共享必要 metadata / reference。

### 2.4 不再用一个大状态机表示整个工程

至少保持独立：

- Goal；
- Design；
- Work / Task；
- Action / Execution；
- Change；
- Validation；
- Review；
- Acceptance；
- Knowledge。

Human 可以看到简化 Goal 状态，但底层生命周期不被吞掉。

### 2.5 Execution 不再以 Git branch / Worker 为中心

目标架构引入 **Execution Target**。

Target 可以是：源码、文档、构建环境、CI、Provider、设备、运行环境、部署目标、诊断目标等。

受控执行采用更一般的 **bounded Action / Execution Boundary**：明确谁、对什么、允许做什么、期望结果、怎样验证、需要什么 Evidence、什么时候停止或升级。

### 2.6 Claim / Lease / Worker Loop 不再是通用架构前提

Assignment / Scheduling 允许：direct、push、pull、queue、scheduler、CI trigger、Human assignment。

Claim / Lease 只在多 Worker 竞争、长运行占用等场景真正需要时采用。

### 2.7 全局 one-writer 改为 Mutation Isolation

目标要求是冲突 mutation 不互相破坏，而不是整个项目只能一个 Writer。

不同 Target 可以采用不同隔离方式：独立 workspace、worktree、乐观版本、资源锁、设备分区、compare-and-swap、幂等键等。

### 2.8 Project Intelligence 与 Context 分离

Project Intelligence 维护“项目当前真实是什么”；Context 只选择本次 Goal/Work 最小充分的信息。

不再把“长期项目事实”和“塞进模型的一段 Prompt”混为一体。

### 2.9 专业能力不是固定 Agent 角色

长期稳定的是：

`Domain / Scenario / Skill / Pattern / Validation Recipe / Failure Signature / Experience`

这些能力被选择、组合并进入当前 Context；Agent 是承载者，不是产品模型本身。

---

## 3. 十个长期责任域

当前架构从产品闭环推导出十个责任域：

| 责任域 | 核心职责 |
| --- | --- |
| Human Experience | 需求、Decision、Delivery、Acceptance |
| Goal Stewardship | 持续对完整 Goal 负责 |
| Requirement & Design | Requirement Evidence、场景、Design Baseline、影响协调 |
| Engineering Governance | Authority、Policy、受控动作、完整性、Acceptance 授权 |
| Engineering Execution | 对源码、文档、CI、设备、环境执行真实工程动作 |
| Project Intelligence | 当前项目事实、架构、构建、设备、规则、兼容性 |
| Professional Capability | Domain / Skill / Experience 等专业能力生命周期与选择 |
| Evidence & Delivery | Evidence、Review 输入、Engineering Acceptance、Delivery |
| Integration | Provider、文件、CI、设备、模型、企业系统连接 |
| Trust & Assurance | Identity、Security、Audit、Provenance、Freshness、Isolation、Degraded Mode |

这些责任域不是微服务清单。

Slice 0 可以多数同进程；Team/Enterprise 再根据规模拆分。

---

## 4. Reference Case 验证结果

已完成两轮架构回放，覆盖：

- HyAgent 自身产品设计 Goal；
- Huayan Designer 跨模块 Feature；
- HyRemoteView 诊断 Goal；
- Local Executor + Device Worker；
- Provider outage；
- Owner 切换 Agent / Model / Session；
- Human Owner takeover；
- Owner Handoff 时存在 Device Flash；
- 两个不冲突 Work 并行；
- Design Baseline 在执行中变化；
- Team Control Plane + Local-only Source；
- Offline Executor reconnect；
- Composite Action 部分成功；
- Professional Capability 冲突；
- Human Reject。

Round 2 结果：**PASS CANDIDATE / NO NEW P0 ARCHITECTURE GAP**。

没有任何 Reference Case 要求恢复以下历史假设：

- 全局 Worker Loop；
- universal Claim / Lease；
- Project-wide one-writer；
- GitHub canonical store；
- Owner 必须常驻 Agent；
- 所有执行绑定 Git branch；
- 所有事实必须集中数据库；
- 所有源码/Context 必须上传中央服务；
- 分布式事务引擎作为 Core 前提。

---

## 5. Slice 0 最小目标架构

Slice 0 不以“实现完整平台基础设施”为目标，只验证最核心产品假设。

必须能跑通：

1. 一个真实 Project；
2. Human 创建真实 Goal；
3. Requirement Evidence 持久化；
4. current Design Baseline 可恢复；
5. Goal Stewardship 形成工程方案和 Work；
6. 一个真实 Execution Target 被 bounded execution；
7. Validation / Evidence readback；
8. 负责人 Review / REWORK；
9. Engineering Acceptance → Delivery；
10. Human Accept / Reject / New Requirement；
11. 应用重启或切换模型后继续；
12. 至少验证一个 Feature + 一个 Bug/诊断。

Slice 0 不需要：微服务、Worker Pool、distributed scheduler、universal Lease、Kubernetes、Enterprise tenancy、知识市场、自动 Experience Promotion、向量 Memory 平台。

---

## 6. 进入技术选型以后允许决定什么

如果 Architecture Gate 通过，下一阶段才能决定：

- 编程语言与运行时；
- UI / Web 技术；
- 本地与共享存储；
- API / RPC / Event 方式；
- 是否需要 workflow engine；
- 是否需要 message bus；
- Agent / Model SDK；
- Context/Capability 实现；
- sync/offline mechanism；
- observability / policy / identity 组件；
- Local / Team / Enterprise 部署基础设施。

技术选择必须能够追溯到本架构要求，不能因为“主流”或“以前用过”直接进入 V1。

---

## 7. 当前仍然开放但不阻塞 Architecture Gate 的 P1

这些需要继续设计，但已经不再改变核心架构方向：

- Project Onboarding 的完整自动发现流程；
- Professional Capability ranking 算法；
- Experience replay/eval 细节；
- Evidence retention policy 的企业级细节；
- Team/Enterprise identity federation；
- advanced remote executor onboarding；
- large-scale HA / tenancy；
- Domain Pack 分发与 marketplace；
- 自动知识挖掘；
- 高级成本/模型路由。

---

## 8. Human Architecture Gate 需要判断什么

Human 不需要判断具体技术栈。

本次只需要判断：

> **这套目标架构是否正确承载了 HyAgent / ADS 最终产品愿景，并且是否已经摆脱历史实现负担，保留足够自由度让后续技术选型服务产品，而不是反过来限制产品？**

如果答案是 PASS，下一步进入 Technology Selection。

如果产品愿景或责任边界仍有根本错误，则 Architecture REWORK，不进入技术选型。
