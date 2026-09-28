# HyAgent Detailed Design V2

> 状态：OWNER REVIEW / PRE-HUMAN GATE  
> 上游：Accepted Requirements V4 / Product Design V5 / Internal Architecture V3  
> 前序：Detailed Design V1 / HISTORICAL ACCEPTED  
> Technology Selection：HOLD  
> Implementation WBS：HOLD

## 1. 设计目标

Detailed Design V2 在 V1 已接受语义上，细化 Architecture V3 新增的目标守护、需求兑现、偏航控制、工程方案形成、Desktop Host 与 Provider 责任边界。

稳定原则：

> **Human 只面对有意义的 Product / Goal / Decision / Delivery；HyAgent 内部通过 durable contracts、deterministic guards、semantic review 和 Evidence 保证目标连续兑现。**

V2 稳定语义接口，不选择技术 API。

## 2. V2 稳定对象体系

V1 对象继续成立，并增加以下一等设计对象：

```text
Workspace
└─ Product
   ├─ Product Baseline
   ├─ Current Requirement
   │  └─ Requirement Realization Contract
   └─ Goal
      ├─ Goal Contract
      ├─ Product Outcome
      ├─ Goal Drift Assessment
      ├─ Blocking Boundary / Allowed Work Set
      ├─ Engineering Solution
      ├─ Work Package
      │  └─ Admission Decision
      ├─ Deferred Work Candidate
      └─ Delivery / Acceptance

Cross-cutting:
Relationship Fact
Responsibility Fact
Authority Grant
Managed Resource
Resource Attribution
Provider Runtime Binding
Feedback Impact Reconciliation
Evidence / Validation / Experience
```

这些对象的逻辑身份不依赖 UI 页面、聊天 Session、Agent 实例、GitHub Issue、进程 ID 或数据库实现。

## 3. Goal Contract

Goal Contract 是持续执行的稳定目标边界，不是 Prompt。

至少表达：

- `goal_ref`；
- current contract revision；
- intent / target product delta；
- in-scope；
- explicit out-of-scope；
- affected capabilities / scenarios；
- Product Outcomes；
- preserved invariants；
- constraints / policies；
- required evidence classes；
- acceptance expectations；
- stop conditions；
- blocking conditions；
- escalation conditions；
- scope-change authority；
- provenance。

### 3.1 Revision

Goal Contract 可以演进，但不能被执行者静默改写。

任何实质改变 scope、outcome、invariant、acceptance 或关键 constraint 的 proposal 必须形成 candidate revision，并通过对应 Authority 后成为 current revision。

旧 revision 保留 provenance；active Work / Action 必须能判断自己基于哪个 revision。

### 3.2 Goal Contract 与 Goal lifecycle

Contract 描述“当前要兑现什么”；Goal lifecycle 描述“当前处于什么阶段”。二者不能合并成一个状态机。

## 4. Requirement Realization Contract

P0/关键 Requirement 不能只存在于文档追踪表。

每个需要执行闭环的 Requirement 至少可解析：

- requirement ref；
- affected product capability / invariant；
- enforcement point(s)；
- review point(s)；
- required evidence；
- acceptance condition；
- responsible domain；
- current realization status；
- known gap / blocker；
- provenance / version。

稳定链路：

`Requirement → Product/Goal Constraint → Enforcement/Review → Evidence → Acceptance`

Traceability 不是 Realization。只有“映射到某模块”不能证明 Requirement 已兑现。

## 5. Relationship Fact 与 Responsibility Fact

### 5.1 Relationship Fact

只表达对象之间的关系，例如：

- depends_on；
- invokes；
- hosts；
- connects_to；
- produces；
- consumes；
- observes；
- references。

### 5.2 Responsibility Fact

表达责任归属，例如：

- semantic ownership；
- lifecycle responsibility；
- runtime supervision；
- resource responsibility；
- acceptance responsibility；
- recovery responsibility。

### 5.3 不变量

`relationship != responsibility`

因此：

- Desktop 调用 local model，不代表 Desktop 拥有 model runtime lifecycle；
- Tool 产生文件，不代表 Tool 拥有文件语义；
- Team Server 保存 metadata，不代表它拥有本地 payload；
- Executor 修改源码，不代表 Executor 拥有 Goal scope；
- 未知责任必须保持 `UNKNOWN / UNRESOLVED`，不能按部署位置猜测。

## 6. Admission Decision

任何准备进入执行主线的 Work / Action，在副作用发生前必须经过 admission。

至少判断：

1. 是否贡献当前 Goal Outcome；
2. 是否贡献当前 required Evidence；
3. 是否属于 current Goal Contract scope；
4. 是否会实质改变 scope；
5. 当前 blocker 是否允许该工作；
6. dependency / precondition 是否满足；
7. required capability 是否可用；
8. Authority 是否足够；
9. mutation isolation 是否可满足；
10. Evidence / validation expectation 是否明确。

逻辑结果：

- `ADMIT`；
- `DEFER`；
- `BLOCK`；
- `REQUIRE_REPLAN`；
- `REQUIRE_HUMAN_AUTHORITY`。

Admission 是当前事实下的决定，可因 Contract、Blocker、Authority 或 Target 状态变化而失效。

## 7. Blocking Boundary 与 Allowed Work Set

Goal 出现 blocker 时不默认全局停止。

Blocking Boundary 至少记录：

- blocker identity / type；
- blocked outcome / evidence / target；
- affected Work / Action classes；
- unaffected work；
- safety / authority consequence；
- freshness；
- resolution condition。

Allowed Work Set 是基于 current Goal Contract + blocker + dependencies + Authority 推导的当前合法工作集合。

允许继续：

- 与 blocker 无关的独立 Outcome 工作；
- 获取解除 blocker 所需 Evidence；
- read-only diagnosis；
- 合法的 alternative path；
- 不扩大 scope 的准备工作。

禁止继续：

- 依赖缺失关键 Evidence 的高风险 mutation；
- 用“先做再说”绕过 scope/authority；
- 因等待某一执行者而无意义冻结整个 Goal。

## 8. Goal Drift Assessment

Drift 不能用单一进度百分比判断。

至少持续比较四个维度：

### Scope Delta
当前工作/变更是否超出 Goal Contract。

### Evidence Delta
当前证据是否仍足以支撑已采用的判断，是否出现反证/缺口/stale。

### Outcome Delta
当前工程结果是否仍朝 Product Outcome 推进，是否只完成局部 Task 却没有产品贡献。

### Blocker Delta
新 blocker 是否改变 Allowed Work Set 或原计划可行性。

Assessment 结果可为：

- `ALIGNED`；
- `AT_RISK`；
- `DRIFT_DETECTED`；
- `CONTRACT_RECONCILIATION_REQUIRED`；
- `HUMAN_AUTHORITY_REQUIRED`。

## 9. Drift Guard

发现 drift 后：

1. freeze scope expansion；
2. 保留安全、只读、证据获取等合法工作；
3. fresh-read Goal Contract / Requirement / Evidence / Authority；
4. 判断是实现偏差、证据变化、blocker 变化还是产品范围变化；
5. implementation-only：Owner replan / REWORK；
6. contract change：形成 candidate contract revision；
7. 只有需要 Human Authority 时才提升 Human；
8. 新计划通过 admission 后 resume。

这保证 Human 不成为普通偏航纠正的“继续按钮”。

## 10. Deferred Work Candidate

执行中发现的有价值工作如果不属于当前 Goal，不应偷偷扩张 Scope，也不应丢失。

Candidate 至少包含：

- discovered_from；
- statement / expected value；
- why out-of-scope；
- affected Product / Capability；
- evidence refs；
- urgency / risk；
- dependency；
- proposed future Goal / Work class；
- lifecycle。

它默认没有当前执行 Authority。后续可被丢弃、合并、转为新 Goal 或进入 roadmap。

## 11. Engineering Solution Formation

Technology Selection 前必须先形成“解决问题需要怎样的工程方案”，避免框架反向定义架构。

### 11.1 Solution Candidate

至少包含：

- problem / Goal refs；
- architecture constraints；
- required capabilities；
- runtime / deployment needs；
- data / trust boundary；
- integration needs；
- validation needs；
- operational needs；
- alternatives / unresolved choices；
- known risks。

### 11.2 Solution Evaluation

按稳定维度比较候选：

- requirement realization；
- architecture fit；
- local-first / Team evolution；
- capability fit；
- execution / recovery；
- security / data boundary；
- observability / evidence；
- portability / maintainability；
- resource envelope；
- implementation complexity / cost。

### 11.3 Accepted Engineering Solution

Accepted Solution 固化“技术需要满足什么”，但仍不等于已经选择具体框架/库。

Technology Selection 的职责是把具体技术候选映射到 Accepted Solution 并做 evidence-based trade-off。

## 12. Desktop Host Runtime

Desktop 是正式 Delivery / Execution Plane，因此必须有可解释的 Host Runtime 责任。

逻辑责任包括：

- HyAgent-owned process/service lifecycle；
- managed child resource tracking；
- local execution health；
- startup / shutdown ordering；
- abnormal exit observation；
- recovery policy hook；
- resource attribution；
- version / compatibility observation；
- audit / evidence capture。

不要求所有外部工具都由 Desktop 托管。

## 13. Managed Resource 与 Resource Attribution

Managed Resource 至少区分：

- HyAgent-owned；
- HyAgent-managed external；
- user-managed external；
- provider-managed remote；
- execution-target-owned。

Resource Attribution 至少可回答：

- 谁创建/启动；
- 谁负责停止/升级/恢复；
- CPU / memory / disk / network 预算归谁；
- 故障影响哪个责任域；
- 资源是否计入 HyAgent 自身 footprint；
- 当前状态由谁观察。

因此“同机运行”不等于“属于 HyAgent Desktop 资源预算”。

## 14. Provider Runtime Binding

Provider Binding 只表示 HyAgent 如何使用某能力，不自动转移生命周期责任。

至少表达：

- provider identity / capability；
- endpoint / connection class；
- deployment locality；
- lifecycle owner；
- resource owner；
- credential owner；
- data egress classification；
- health/readback；
- compatibility / version；
- fallback behavior。

Local model service、cloud API、IDE tool、Git provider、CI、device gateway 都可使用同一责任原则。

## 15. Feedback Impact Reconciliation

User/Human Feedback 首先是 Evidence，不直接覆盖 current truth。

处理链：

`Feedback Evidence → Normalize/Interpret → Impact Classification → Product/Engineering Reconciliation → Candidate Change → Authority → Accepted Fact`

Impact 至少区分：

- wording / presentation correction；
- implementation correction；
- acceptance clarification；
- Goal scope change；
- Product Requirement change；
- Architecture/Policy implication；
- reusable Experience candidate。

轻微表达瑕疵可以规范化，但 Raw Evidence 保留；实质语义变化必须走对应 Authority。

## 16. Owner Continuity

Owner checkpoint 在 V1 基础上必须增加：

- current Goal Contract revision；
- Requirement Realization gaps；
- current Allowed Work Set；
- active blockers；
- latest Drift Assessment；
- Deferred Work candidates；
- current Engineering Solution；
- resource/provider responsibility snapshot。

模型或 Session 切换后不需要恢复私有思维，只需要恢复这些 durable facts。

## 17. Review / Acceptance 强化

Owner Review 除 V1 条件外必须检查：

- execution 是否通过 admission；
- Result 是否基于 current Goal Contract；
- 是否发生未授权 scope expansion；
- Requirement Realization 是否有 evidence gap；
- blocker/drift 是否被正确处理；
- provider/resource responsibility 是否被错误归因。

Engineering Acceptance 不能在 unresolved drift、blocking evidence gap 或未授权 contract change 下成立。

## 18. Human Attention

新增语义不增加 Human 噪声。Human 仅在以下情况被主动提升：

- Goal Contract 实质变化需要 Human Authority；
- 产品 Requirement / Acceptance expectation 改变；
- blocker 已耗尽内部合法恢复路径；
- 两个合法 Authority 冲突；
- 高风险/不可逆动作需要 Human approval；
- Delivery 已达到 Human Product Acceptance 条件。

普通 admission deny、REWORK、provider fallback、executor retry、drift replan 由 HyAgent 自行处理。

## 19. Team / Enterprise 一致性

V2 新对象在 Team 模式仍遵循 V1 Shared Truth 原则：

- Goal Contract 可共享 semantic revision；
- Responsibility Fact 可共享，但 local runtime details 可留本地；
- Deferred Work 可按 scope 决定 local/team visibility；
- Engineering Solution 可形成 shared candidate / accepted decision；
- Resource Attribution 不要求上传敏感 telemetry；
- Feedback Impact 的共享变更仍通过 Semantic Change / Authority；
- reconnect 不采用 last-write-wins。

## 20. Technology Selection 输入约束

后续技术选型必须证明至少支持：

1. durable versioned Goal Contract；
2. Requirement Realization 可查询/验证；
3. relationship 与 responsibility 分离；
4. admission / blocker / allowed-work deterministic guards；
5. four-dimensional drift assessment；
6. deferred-work persistence without scope leakage；
7. solution candidate/evaluation/acceptance；
8. Desktop host lifecycle and health observation；
9. resource/provider responsibility attribution；
10. feedback impact reconciliation；
11. V1 已接受的 Fact/Projection、Evidence/Acceptance、Authority/Capability、Local/Shared Truth 不变量。

## 21. Detailed Design Gate 输入

V2 Gate 只有在以下条件同时满足时才可 PASS：

- Architecture V3 九责任域全部有设计承接；
- 11 组增量契约闭合；
- V1 不变量无回归；
- Reference Cases 能覆盖正常、偏航、阻塞、Provider、Desktop resource、Feedback 场景；
- 不需要具体技术选择才能解释语义；
- 未发现必须回到 Product / Architecture 的冲突。
