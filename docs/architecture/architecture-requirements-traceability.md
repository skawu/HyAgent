# HyAgent 架构需求追溯矩阵

> 状态：Architecture Design V1 / ACTIVE  
> 上游：`docs/product/hyagent-product-design-v1.md`  
> 目的：保证架构设计逐项服务产品，不让技术方案反向重定义业务。

## 1. 使用方式

每个架构决策都必须能够回答：

1. 它服务哪个已通过产品能力或非功能目标；
2. 如果不做，会出现什么产品失败；
3. 它属于必须稳定的语义边界，还是可以后置的实现选择；
4. 后续技术选型如何验证该架构要求。

本文件不选择具体技术。

---

## 2. 产品能力 → 架构责任

| 产品要求 | 架构必须提供 | 主要架构区域 | V1 稳定性 |
| --- | --- | --- | --- |
| Human 可以直接表达需求 | Requirement Evidence intake，不直接生成 Task | Requirement & Design | 必须稳定 |
| 负责人不能“说一点理解一点” | Design Baseline、Impact Reconciliation、版本与 supersession | Requirement & Design / Facts | 必须稳定 |
| HyAgent 默认提供持续负责人能力 | Owner Runtime、checkpoint、handoff、current facts reload | Owner Runtime | 必须稳定 |
| Owner 与 Agent/Model/Session 解耦 | responsibility/authority 与 runtime instance 分离 | Identity / Owner Runtime | 必须稳定 |
| Human 不是继续按钮 | Human Decision 单独建模，普通 retry/rework 内部闭环 | Owner / ADS / Workspace | 必须稳定 |
| Task 不能等于 Execution | 独立 identity 和 lifecycle | ADS Core | 必须稳定 |
| Result 不能等于 Acceptance | Result/Evidence/Review/Acceptance 分离 | ADS Core / Evidence | 必须稳定 |
| Machine PASS 不等于 Semantic PASS | Machine Validation 与 Owner Review 分层 | Validation / Review | 必须稳定 |
| Human 最终验收产品结果 | Delivery + Human Product Acceptance | Delivery / Workspace | 必须稳定 |
| Chat 不是事实库 | durable canonical facts 与 presentation 分离 | Fact Architecture | 必须稳定 |
| Accepted / Candidate / Superseded 可区分 | lifecycle + provenance + supersession | Facts / Knowledge | 必须稳定 |
| ADS 作为治理内核复用 | Engineering Governance Core 独立边界 | ADS Core | 必须稳定 |
| Provider-neutral | semantic / binding / transport 分层 | Integration | 必须稳定 |
| Project 不等于 Repository | Project identity + multi-repo topology | Project Intelligence | 必须稳定 |
| 项目事实不靠长 Prompt | Project Facts store + Context Snapshot | Project Intelligence / Context | 必须稳定 |
| Domain × Scenario × Project × Task | 可组合 capability selection | Composition / Knowledge | 必须稳定语义，算法可后置 |
| Skill 不等于 Prompt | versioned knowledge contract | Knowledge | 必须稳定 |
| Experience 一次成功不自动晋升 | Candidate / Acceptance lifecycle | Knowledge / ADS | 必须稳定 |
| Executor 可多形态 | Execution Contract 与 adapter 分离 | Runtime / Integration | 必须稳定 |
| Local source 可不出网 | trust boundary / model egress policy | Security / Model Gateway | 必须稳定 |
| Tool 不能天然获得 Authority | principal + capability + policy + contract | Security / ADS | 必须稳定 |
| 真实 Evidence 需要来源 | evidence identity / provenance / external reference | Evidence / Audit | 必须稳定 |
| Human 只看必要复杂度 | projection / aggregation / drill-down | Workspace | 必须稳定产品接口 |
| 产品采用垂直 Slice | Slice 0 可单机闭环，扩展接口预留 | Deployment / Runtime | 必须稳定方向 |
| Local → Team → Enterprise | 逻辑边界与部署边界分离 | Deployment | 必须稳定 |

---

## 3. 产品对象 → 架构事实归属

| 对象 | Canonical owner | 外部依赖 | 是否允许仅存在 Provider | 关键要求 |
| --- | --- | --- | --- | --- |
| Project | HyAgent | repo/provider/device refs | 否 | 不等于单 repo |
| Product Slice | HyAgent | release/provider refs | 否 | 表达阶段用户价值 |
| Goal | HyAgent | optional Issue binding | 否 | Human 最终验收对象 |
| Requirement Evidence | HyAgent | source file/message/provider ref | 否 | 来源与类型可追溯 |
| Design Baseline | HyAgent | docs/ADR refs | 否 | version + supersession |
| Decision | HyAgent | provider discussion ref | 否 | Authority 与影响范围 |
| Task | HyAgent/ADS | optional Issue binding | 否 | 与 Goal 分离 |
| Execution | ADS Core | Worker / CI / device | 否 | 可多次尝试 |
| Execution Contract | ADS Core | workspace/provider refs | 否 | 受控执行边界 |
| Change | Provider + HyAgent semantic ref | Git/VCS | 可由 Provider 持有 payload | HyAgent 保留 semantic identity / provenance |
| Validation | HyAgent/ADS semantic | CI/tool/device | 可引用 Provider result | 不能等于 Evidence |
| Evidence | HyAgent metadata + source owner | provider/tool/device | payload 可外置 | identity + provenance |
| Review | HyAgent/ADS | PR review refs | 否 | Owner semantic result |
| Delivery | HyAgent | artifacts/evidence refs | 否 | 聚合引用，不复制底层状态 |
| Acceptance | HyAgent/ADS | Human/provider evidence | 否 | Engineering / Human 分层 |
| Domain | HyAgent knowledge | package/source refs | 否 | stable identity |
| Skill | HyAgent knowledge | code/docs/tool refs | 否 | version/applicability |
| Pattern | HyAgent knowledge | evidence refs | 否 | candidate lifecycle |
| Validation Recipe | HyAgent knowledge | tool/provider refs | 否 | reusable verification |
| Failure Signature | HyAgent knowledge | logs/evidence refs | 否 | source/version scope |
| Experience | HyAgent knowledge | task/evidence refs | 否 | provenance + promotion |

---

## 4. 核心失败模式 → 架构约束

### 4.1 Candidate / Accepted 混淆

真实历史问题：负责人把尚未 Accepted 的 Worker Loop 当成当前运行规范。

架构约束：

- 所有高影响规则和设计必须有 lifecycle；
- current accepted projection 必须机器可查询；
- Candidate 默认不能进入执行 Authority；
- superseded 对象不可继续作为 current context；
- Owner 高影响动作前必须 refresh current facts。

### 4.2 Chat-based Contract

真实历史问题：执行契约与 Result 通过 Chat 人工搬运。

架构约束：

- Execution Contract durable；
- Executor 从机器入口读取 current assignment；
- Result / Evidence structured readback；
- Chat 仅可通知/解释，不能独占执行 Authority。

### 4.3 Human 说一点改一点

真实产品问题：Design Baseline 只存在当前上下文。

架构约束：

- Requirement Evidence 独立存储；
- Design Baseline versioned；
- Impact Reconciliation 可追溯；
- Owner continuity 不依赖 free-form summary。

### 4.4 Agent self-report 当事实

架构约束：

- telemetry provenance 分级；
- provider/tool observed 与 agent self-report 分离；
- Acceptance 不能只读 Agent text。

### 4.5 GitHub 字段污染 Core

架构约束：

- Provider Binding；
- Project Profile；
- semantic object 与 provider object 一对多/多对多允许；
- Provider unavailable 不破坏 Core identity。

### 4.6 同一 Workspace 并行写冲突

架构约束：

- writer ownership；
- execution workspace identity；
- stale writer / lease 检查；
- 对 destructive mutation fail-closed。

---

## 5. Architecture Gate 前必须可回答的问题

### Owner continuity

- 新 Agent 如何知道自己接手哪个 Goal？
- 怎样确认 current Design Baseline？
- 怎样恢复当前 Task/Review/Decision？
- 怎样知道哪些 facts stale？
- 怎样证明切换以后没有偷偷改变 Authority？

### Canonical facts

- 哪些事实必须 HyAgent 自己存？
- 哪些只引用 GitHub/CI/Device？
- provider object 删除/不可用怎么办？
- projection 是否可以重建？
- Evidence payload 是否需要复制？

### Execution

- Owner Direct 与 delegated execution 如何共享 Contract？
- Local Worker 如何获知 current assignment？
- 什么时候需要 lease？
- exactly-once 在什么边界必要？
- retry 与 new execution 如何区分？

### Context

- Project Facts 怎样更新？
- 哪些 facts 需要 freshness class？
- Context Snapshot 怎样记录 source refs？
- external model 不允许看到源码时如何工作？

### Human Experience

- UI 状态如何从 canonical facts 投影？
- Human 不看 Task 时怎样知道 Goal 是否真实完成？
- Reject 如何返回正确层级？

### Evolution

- Slice 0 单机实现哪些模块可以合并部署？
- 哪些 contract 必须一开始就独立？
- Team 版本如何增加 remote workers 而不改 Task/Execution semantic？

---

## 6. Technology Selection 的输入格式

Architecture Gate 通过后，每个技术选择至少必须携带：

- architecture requirement id / section；
- required capability；
- expected scale；
- failure model；
- security boundary；
- resource constraint；
- local/offline requirement；
- alternatives；
- lock-in / replacement cost；
- Slice 0 是否真的需要。

如果一个技术选择无法追溯到上述架构要求，应默认不进入 V1。
