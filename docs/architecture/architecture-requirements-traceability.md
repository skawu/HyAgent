# HyAgent 架构需求追溯矩阵

> 状态：Architecture Design V1 / TARGET-FIRST REWORK  
> 上游唯一产品事实：`docs/product/hyagent-product-design-v1.md`  
> 设计约束：`target-first-architecture-charter.md`  
> 目的：把已经通过的产品目标逐项转换成架构责任，避免把历史 ADS 模块、当前代码或某个技术方案误写成“产品要求”。

---

## 1. 使用规则

每个架构边界必须回答四个问题：

1. 它服务哪个已通过的产品能力或非功能目标；
2. 如果没有这个边界，哪个真实产品场景会失败；
3. 它是长期稳定语义，还是可替换实现策略；
4. 它是否来自产品目标，还是只是历史 ADS / GitHub / Worker 实现习惯。

第 4 个问题回答不清楚时，不允许把该设计提升为稳定架构基线。

本文件不选择具体技术，也不假定现有 ADS 代码必须复用。

---

## 2. 产品能力 → 架构责任

| 已通过产品要求 | 目标架构必须提供的责任 | 稳定性 |
| --- | --- | --- |
| Human 可以直接表达业务需求 | 需求证据接入与可追溯保存；不能直接把输入当 Task | 必须稳定 |
| 负责人不能“Human 说一点理解一点” | 整体业务理解、场景综合、Design Baseline、影响协调、supersession | 必须稳定 |
| HyAgent 默认提供持续负责人能力 | Goal Stewardship、Owner continuity、handoff、current-facts restore | 必须稳定 |
| 负责人和具体 Agent / Model / Session 解耦 | Responsibility / Authority 与运行实例分离 | 必须稳定 |
| Human 不做普通流程 continue button | Human Decision 独立建模；普通 retry/rework 内部闭环 | 必须稳定 |
| Task 不等于 Execution | 独立 identity、responsibility 和 lifecycle | 必须稳定 |
| Result 不等于 Acceptance | Result / Evidence / Review / Acceptance 分层 | 必须稳定 |
| Machine PASS 不等于 Semantic PASS | Machine Validation 与负责人 Review 分层 | 必须稳定 |
| Human 最终验收产品结果 | Delivery + Human Product Acceptance | 必须稳定 |
| Chat 不是事实库 | durable facts 与 conversation/presentation 分离 | 必须稳定 |
| Accepted / Candidate / Superseded 可区分 | version / lifecycle / supersession / provenance | 必须稳定 |
| ADS 工程治理语义需要复用 | Engineering Governance Kernel 的语义边界 | 必须稳定语义；实现完全开放 |
| Provider-neutral | product/governance semantic 与 provider binding 分离 | 必须稳定 |
| Project 不等于 Repository | Project identity + 多 repo / device / env topology | 必须稳定 |
| 项目事实不依赖长 Prompt | Project Intelligence + context selection | 必须稳定 |
| Domain × Scenario × Project × Task | 专业能力可组合、可解释、可版本化 | 必须稳定语义；算法可替换 |
| Skill 不等于 Prompt | versioned professional capability contract | 必须稳定 |
| Experience 一次成功不能自动晋升 | candidate / review / promotion lifecycle | 必须稳定 |
| Executor 可以是 Human / Agent / CI / Device | Execution Target、Executor Capability、bounded action | 必须稳定 |
| Local source 可以不出网 | trust boundary、egress policy、local execution path | 必须稳定 |
| Tool/Plugin 不能天然获得 Authority | Principal + Capability + Policy + Action Authorization | 必须稳定 |
| Evidence 必须可信 | identity / provenance / integrity / availability / sensitivity | 必须稳定 |
| Human 只看必要复杂度 | projection / aggregation / drill-down | 必须稳定产品边界 |
| 产品采用垂直 Slice | Slice 0 能以最小架构跑通完整闭环 | 必须稳定方向 |
| Local → Team → Enterprise | 业务语义与部署形态解耦 | 必须稳定 |

---

## 3. 目标责任域 → 事实与 Authority

| 责任域 | 主要事实 | 主要 Authority / 约束 |
| --- | --- | --- |
| Human Experience | Goal projection、Decision view、Delivery view、Acceptance input | 不直接拥有底层 lifecycle authority |
| Goal Stewardship | Owner assignment、current responsibility、next responsibility、handoff | 对当前 Goal 的组织责任；不能越过 Human 保留 Authority |
| Requirement & Design | Requirement Evidence、Scenario、Design Baseline、Assumption、Unknown | Design acceptance authority 按影响级别决定 |
| Engineering Governance | work/action identity、policy、authorization、acceptance integrity | 负责确定性治理，不负责替 Human 定义产品价值 |
| Engineering Execution | execution attempt、actual action、runtime result | 只能在当前授权边界内 mutation |
| Project Intelligence | Project Facts、architecture facts、build/device/security/compatibility | 事实来源必须可追溯，freshness 必须可判断 |
| Professional Capability | Domain、Scenario、Skill、Pattern、Recipe、Failure Signature、Experience | 生命周期、适用范围、provenance、promotion 受治理 |
| Evidence & Delivery | Evidence metadata、Review、Engineering Acceptance、Delivery | Evidence 本身不等于 Review；Delivery 不创造第二套事实 |
| Integration | external object binding、readback、provider capability | 外部系统拥有原生事实；Binding 不污染 Core semantic |
| Trust & Assurance | Principal、Authority source、policy、audit、provenance、freshness | 高风险 ambiguity fail-closed；普通故障允许 degraded mode |

---

## 4. 产品对象 → 目标事实归属

这里的“canonical owner”表示谁对对象语义和生命周期负责，不等于所有 payload 必须存进一个数据库。

| 对象 | 语义 owner | 外部事实 / payload 可以在哪里 | 关键要求 |
| --- | --- | --- | --- |
| Project | HyAgent Product | repo / device / provider references | 不等于单一 Repository |
| Product Slice | HyAgent Product | release / usage references | 表达阶段用户价值 |
| Goal | HyAgent Product | optional external work-item binding | Human 最终关心和验收对象 |
| Requirement Evidence | Requirement & Design | message / file / provider / observation | 来源类型与原始引用必须可追溯 |
| Design Baseline | Requirement & Design | rendered docs 可以外置 | version / current / supersession |
| Decision | HyAgent Product | discussion / evidence refs | Authority、影响范围、结论 |
| Task | Goal Stewardship / Governance | optional provider binding | 与 Goal / Execution 分离 |
| Execution | Engineering Execution / Governance | worker / CI / device observations | 一次实际执行尝试 |
| Action Authorization / Execution Boundary | Engineering Governance | env / workspace / provider refs | 只描述允许做什么和怎样证明，不预设历史 Packet 形态 |
| Change | Engineering semantic + external source owner | Git / config / device / docs / environment | 不要求 payload 复制进 HyAgent |
| Validation | Governance / Evidence | CI / tool / device | process/result 与 Evidence 分离 |
| Evidence | Evidence & Delivery metadata | local / CI / provider / device / object store | identity + provenance + integrity + availability |
| Review | Goal Stewardship | provider review 可以作为输入 | 负责人语义判断 |
| Delivery | Evidence & Delivery | artifact / environment / demo refs | 聚合引用，不复制底层状态 |
| Acceptance | Product / Governance | Human observation / provider refs | Engineering 与 Human 分层 |
| Domain / Scenario | Professional Capability | package/docs refs | stable identity |
| Skill / Pattern / Recipe / Failure Signature | Professional Capability | code/docs/tool refs | version / applicability / provenance |
| Experience | Professional Capability | task/evidence refs | candidate → promotion，不自动接受 |

---

## 5. 历史失败 → 目标架构约束

历史经验只用于提炼目标约束，不直接保留旧机制。

### 5.1 Candidate / Accepted 混淆

目标约束：

- 高影响设计、规则、事实有明确 lifecycle；
- current accepted 可机器解析；
- Candidate 默认不产生执行 Authority；
- superseded 不进入 current context；
- 高影响动作前刷新需要 fresh 的 facts。

不预设：必须用某个 generation 字段或某个 GitHub Issue 作为实现。

### 5.2 Chat-based Contract / Authority

目标约束：

- 受控 action / execution 的边界可持久化、可读取、可审计；
- Executor 不能靠自由文本猜 Authority；
- Result / Evidence 可 readback；
- Chat 只是交互 / transport，不是唯一 Authority source。

不预设：必须使用历史 Local Execution Packet。

### 5.3 Human 说一点改一点

目标约束：

- Requirement Evidence 独立；
- current Design Baseline versioned；
- Impact Reconciliation 可追溯；
- Owner continuity 从项目事实恢复。

### 5.4 Agent self-report 当事实

目标约束：

- observation provenance 分级；
- tool/provider/runtime observation 与 agent explanation 分离；
- Acceptance 不能只依赖模型文本。

### 5.5 GitHub 污染 Core

目标约束：

- external provider binding；
- provider object 与 product object 解耦；
- Provider unavailable 不破坏 HyAgent identity；
- 架构覆盖非 Git 工程目标。

### 5.6 同一可变资源并行冲突

目标约束：

- 定义 Mutation Isolation Boundary；
- 冲突写必须隔离或串行化；
- 非冲突写允许并行；
- stale result 不得覆盖 current result。

不预设：全局 one-writer 或统一 Lease。

---

## 6. Architecture Gate 前必须回答的问题

### Goal Stewardship / Owner continuity

- 新运行实例怎样知道当前负责哪个 Goal？
- 怎样解析 current Design Baseline、Decision、Task、Review、Acceptance？
- 怎样判断哪些 Project Facts 必须刷新？
- 怎样证明切换模型/Agent 后 Authority 没有变化？
- 是否需要常驻 Runtime，还是可由 durable facts 驱动按需激活？

### Facts

- 哪些对象 HyAgent 对语义负责？
- 哪些原生事实仍由 Provider / Device / Tool 持有？
- canonical 是否需要集中存储，还是只要求统一解析语义？
- provider object 删除或不可用怎么办？
- projection 是否完全可重建？
- Evidence payload 是否需要复制？

### Execution

- 一个最小 bounded action 需要哪些稳定字段？
- Owner Direct、Coding Agent、CI、Device Worker、Human Engineer 是否都能自然使用？
- 哪些一致性问题需要 assignment、lock、lease、version、idempotency？
- Mutation Isolation 怎样定义？
- retry、new execution、rework 怎样区分？

### Context / Professional Capability

- Project Facts 怎样更新和失效？
- Context Snapshot 怎样记录来源、freshness 和敏感边界？
- Domain / Skill 组合是单独 Engine 还是 Owner 能力的一部分？
- external model 不能看到源码时怎样完成任务？

### Human Experience

- UI 状态如何从事实投影？
- Human 不看 Task 时怎样知道 Goal 已经真的可验收？
- Human Reject 怎样回到正确层级？

### Evolution

- Slice 0 哪些逻辑职责可以同进程？
- 哪些 contract / identity 一开始就必须独立？
- Team 版本怎样增加 remote executors 而不改产品语义？
- Enterprise 的 identity/policy/HA 怎样后置而不推翻 Local 版本？

---

## 7. Technology Selection 的输入格式

Architecture Gate 通过后，每个技术选择至少必须说明：

- 对应的架构责任；
- 需要解决的真实产品失败；
- expected scale；
- consistency / concurrency model；
- failure model；
- trust / security boundary；
- resource constraint；
- local/offline requirement；
- alternatives；
- lock-in / replacement cost；
- Slice 0 是否真的需要。

如果一个技术选择只能用“业界主流”“以前 ADS 用过”“未来可能有用”解释，默认不进入 V1。
