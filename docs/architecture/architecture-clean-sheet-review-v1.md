# HyAgent 技术架构 Clean-sheet Review V1

> 状态：REWORK INPUT  
> 依据：`target-first-architecture-charter.md`  
> Review 对象：当前 Architecture V1 Draft  
> 目的：识别当前架构中哪些内容真正来自产品目标，哪些内容仍然被 ADS 历史实现和运行机制牵引。

---

## 1. 综合结论

当前架构方向没有偏离 HyAgent 产品愿景，但仍存在明显的**历史承载惯性**。

最主要的问题不是“用了 ADS 的经验”，而是部分文档已经把 ADS 曾经出现过的实现概念提前提升成了长期架构边界，例如：

- `ADS Core` 容易被理解成必须复用的现有代码模块；
- `Owner Runtime` 容易被理解成常驻 Owner Agent 进程；
- `Claim / Lease / Writer / generation` 在运行时文档中的比重偏高；
- `Worker Acquisition` 仍然带有历史 Candidate Worker Loop 的影子；
- `Execution Contract` 过早接近历史 Packet 模型；
- Provider / Git / workspace 的工程治理经验较成熟，因此在架构表达中比 Requirement / Design / Knowledge / Delivery 更“具体”，导致整体架构重心容易向治理底座倾斜。

这些都不代表概念本身错误，而是**当前还没有充分证明它们应该成为最终目标架构的稳定组件或通用机制**。

因此当前 Architecture Gate 结论保持：`REWORK`。

---

## 2. 当前设计中可以直接保留的部分

以下内容可以从产品目标独立推导，不依赖 ADS 历史实现，因此继续作为稳定架构输入。

### 2.1 产品事实与运行实例解耦

负责人不能等于一个 Session；Design Baseline、Decision、Task、Review、Delivery 等关键事实需要持久化和恢复。

这一点直接来自 HyAgent 产品闭环，而不是 ADS 历史。

### 2.2 Canonical Fact / External Fact / Projection / Cache / Telemetry 分离

这是解决“什么是真的”的必要边界。

尤其需要保留：

- Provider 状态不等于 HyAgent 业务事实；
- UI 投影没有 Authority；
- Agent self-report 不是 Acceptance；
- stale / superseded 必须可识别；
- Evidence 必须有 provenance。

### 2.3 多生命周期分离

Goal、Design、Task、Execution、Change、Validation、Review、Acceptance、Knowledge 的变化原因不同，不应为了实现方便压进一个大状态机。

### 2.4 Provider-neutral

HyAgent 面向的不只是 Git 仓库，也包括 CI、设备、构建环境、文档、诊断和企业系统，因此 semantic 与 provider binding 分离是长期必要边界。

### 2.5 Human Experience 与底层复杂度隔离

Human 默认看 Goal、Decision、Delivery、Acceptance，而不是 Claim、Lease、Provider field、worker heartbeat。

### 2.6 Local → Team → Enterprise 的语义连续性

部署规模变化不应要求重新定义 Goal、Task、Evidence、Acceptance 等产品语义。

---

## 3. P0：需要重新推导的架构假设

### P0-A：Engineering Governance Kernel 的边界

当前文档多处写作 `ADS Core`。

风险在于：

- 容易把现有 ADS 代码结构当成目标模块；
- 容易把历史 Claim/Lease/State Machine 一并带入；
- 后续 Capability Mapping 失去“REWRITE_FROM_CONTRACT”的自由度。

目标设计应改为先定义 **Engineering Governance Kernel** 的责任：

- Authority；
- bounded action / execution governance；
- policy；
- identity / lifecycle integrity；
- Evidence provenance constraints；
- Review / Acceptance authorization；
- completion integrity；
- compatibility / conformance。

然后再判断现有 ADS 哪些实现值得复用。

**整改结论：P0。**

### P0-B：持续负责人能力不等于 Owner Runtime 进程

产品要求的是 Goal Stewardship 和 Owner Continuity。

目标架构应先定义：

- 负责人责任如何绑定 Goal；
- 当前理解和设计如何恢复；
- 哪些事实构成 handoff；
- 怎样重新建立 current context；
- 怎样继续 Decision / Review / Delivery。

至于承载方式可以是：

- stateless invocation + durable facts；
- durable workflow；
- long-running process；
- event-driven activation；
- Human + AI 混合负责人。

当前文档把 `Owner Runtime` 写得较像一个固定逻辑模块，需要改成“能力边界先于运行形态”。

**整改结论：P0。**

### P0-C：Execution Contract 的抽象层级

“有界执行”是稳定需求，但历史 ADS Packet 不应反向决定所有执行都必须拥有同样的大对象。

Clean-sheet 需要先定义最小执行治理语义：

- work identity；
- responsibility；
- target；
- scope；
- allowed actions；
- required outcome；
- validation；
- evidence；
- stop / escalation conditions。

然后验证以下执行是否都能自然使用这一模型：

- Owner 直接改一份设计文档；
- Coding Agent 修改源码；
- CI 只做 build/test；
- Device Worker 升级固件；
- Human Engineer 现场排障；
- 外部 Provider 创建 PR；
- 只读诊断。

如果某些场景不需要 lease、workspace、branch、timeout 等字段，就不应把这些字段定义成所有 Contract 的核心语义。

**整改结论：P0。**

### P0-D：Assignment / Scheduling / Acquisition 重新抽象

目标产品需要的是：

> 合法工作能够分配给合适执行者，且责任、冲突和结果归属清楚。

它不要求具体是 push 还是 pull。

因此目标架构应先定义：

- Execution Opportunity；
- Assignment；
- Executor Capability；
- Eligibility；
- Conflict / exclusivity requirement；
- completion / release。

`Claim / Lease / Worker Acquisition` 作为某些分布式调度策略的实现候选后置。

**整改结论：P0。**

### P0-E：并发安全需要从“一个 Writer”升级为“Mutation Isolation”

历史 `one writer` 对共享 local workspace 很有效，但不是全部工程场景的长期抽象。

目标架构真正要求：

- 冲突 mutation 必须被隔离；
- 不冲突 mutation 可以并行；
- 可通过独立 workspace/worktree/branch/device partition/resource lock 等实现；
- stale mutation/result 不得覆盖 current state。

因此应定义 **Mutation Isolation Boundary**，而不是把“一个 Writer”写成全局产品规律。

**整改结论：P0。**

### P0-F：架构不能把 Git 软件开发当成唯一工程形态

当前 Provider-neutral 原则正确，但大多数例子仍然以 repo/branch/PR/build 为中心。

HyAgent 最终目标还包括：

- 嵌入式设备；
- 系统诊断；
- 环境配置；
- 文档设计；
- 软件发布；
- 现场验证；
- 多仓和多设备协同。

目标 Execution Target 需要比 Repository 更一般。

**整改结论：P0。**

---

## 4. P1：需要保持开放的模块化假设

### P1-A：Composition / Context 是否需要独立 Engine

专业能力组合与最小充分上下文都是真实需求。

但是否应该是两个独立 Engine，要看：

- 是否有独立生命周期；
- 是否独立扩展；
- 是否有不同安全边界；
- 是否独立服务多个产品责任域。

当前只保留 capability，不冻结 service/module。

### P1-B：Model Gateway 是否需要成为稳定一级组件

产品必须支持模型可替换、数据边界和能力选择。

但最终可以是：

- library adapter；
- shared service；
- per-runtime provider abstraction；
- enterprise central gateway。

先稳定模型能力与 egress policy contract，不冻结部署形态。

### P1-C：Evidence Repository 是否必须集中存储

稳定要求是 Evidence identity、integrity、provenance、availability。

payload 可以留在：

- local workspace；
- CI；
- object storage；
- provider；
- device；
- HyAgent own store。

目标架构优先定义 Evidence Reference / Retention Contract。

---

## 5. Clean-sheet 责任架构

重新从产品主闭环推导后，长期架构至少存在以下十类稳定责任，但不等于十个服务。

### 5.1 Human Experience

输入需求、查看当前理解、处理 Decision、体验 Delivery、完成 Acceptance。

### 5.2 Goal Stewardship

持续对 Goal 负责；维护 next responsibility；组织从需求到交付的全过程。

### 5.3 Requirement & Design Synthesis

维护 Requirement Evidence、Scenario、Design Baseline、Impact Reconciliation。

### 5.4 Engineering Governance

保证 Authority、规则、边界、执行许可、Evidence、Review、Acceptance 和 completion integrity。

### 5.5 Engineering Execution

把受控工作真实落到源码、文件、构建、测试、Provider、设备和环境。

### 5.6 Project Intelligence

维护“当前项目是什么”的真实事实，包括 architecture、repo、device、build、rules、decisions、compatibility。

### 5.7 Professional Capability

管理 Domain、Scenario、Skill、Pattern、Validation Recipe、Failure Signature、Experience，并在 Goal/Task 中选择适用能力。

### 5.8 Evidence & Delivery

收集/引用真实工程结果，支撑 Review，并整理为 Human 可以验收的 Delivery。

### 5.9 Integration

连接 VCS、Issue/PR、CI、文件、设备、模型、企业平台和未来工程系统。

### 5.10 Trust & Assurance

处理 Principal、Authority、Policy、Security、Audit、Provenance、Freshness、Mutation Isolation、Degraded Mode。

这十类责任来自产品愿景，不来自现有代码。

---

## 6. 对 Current Fact Model 的 Review

`canonical-facts-and-state-model.md` 的总体方向保留，但需要做两项修正。

### 6.1 不预设所有 canonical facts 都必须进一个统一 Store

Canonical 表示**语义 Authority**，不等于“必须在同一个数据库”。

未来可以按一致性、隐私、离线性、规模分布存储，只要：

- ownership 清楚；
- identity 稳定；
- current version 可解析；
- provenance 可追溯；
- 冲突和 supersession 有确定语义。

### 6.2 Fact metadata 不提前变成 universal schema

`id / version / source / lifecycle / authority / provenance` 是稳定语义；具体字段、每个对象是否有 generation、是否都有 supersedes，要由对象自己的变化模型决定。

---

## 7. 对 Slice 0 的 Clean-sheet 要求

Slice 0 不以“验证 ADS Runtime”为目标。

Slice 0 只验证产品最核心假设：

> Human 是否能只表达一个真实工程目标，HyAgent 是否能持续理解、设计、组织真实执行、审查返工，并把完整结果交回 Human 验收。

因此 Slice 0 最小架构只要求：

- 一个 Project；
- 一个持久 Goal；
- Requirement Evidence + current Design Baseline；
- 可恢复的 Goal Stewardship；
- 一个真实执行路径；
- 有界 mutation；
- Validation / Evidence；
- Review / REWORK；
- Delivery；
- Human Acceptance；
- 重启后可以恢复；
- 一个 Feature + 一个 Bug/诊断。

Claim、Lease、Worker Pool、Distributed Scheduler、Knowledge Marketplace、Enterprise Tenancy 都不是 Slice 0 成功条件。

---

## 8. 架构质量判断方式

后续不使用“模块齐全”判断架构是否成熟。

Architecture Gate 必须检查：

- **Traceable**：每个稳定边界能追溯到产品要求；
- **Minimal**：不存在只因为历史上有就保留的核心组件；
- **Replaceable**：模型、Provider、Agent framework、存储、调度策略可替换；
- **Recoverable**：Owner 和执行可以从 durable facts 恢复；
- **Governable**：受控 mutation 有明确 Authority / Evidence / Acceptance；
- **Scalable by evolution**：Local → Team → Enterprise 不重写产品语义；
- **Resource-aware**：不依赖无限 Context、无限模型调用和无限后台常驻；
- **Domain-ready**：专业能力可以不断增加而不污染 Core；
- **Human-centered**：复杂度主要被系统吸收，不转嫁给 Human。

---

## 9. 当前 Rework 顺序

1. 先改 Architecture Requirements Traceability，把历史模块名改成目标责任；
2. 重构 Owner Runtime 为 Goal Stewardship / Owner Continuity；
3. 重构 Runtime & Execution，去掉 Claim/Lease/Worker 的默认中心地位；
4. 增加 Execution Target / Mutation Isolation 抽象；
5. 重新检查 Engineering Governance Kernel 边界；
6. 再跑 Reference Case；
7. 最后才形成 Architecture Review Candidate。

当前不需要 Human Decision。
