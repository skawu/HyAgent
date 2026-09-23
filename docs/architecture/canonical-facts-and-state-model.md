# HyAgent Canonical Facts 与状态模型

> 状态：Architecture Design V1 / ACTIVE  
> 目的：解决 HyAgent 当前最关键的递归问题——“什么是真的、谁拥有这个事实、当前是哪一版、谁有权改变它、换一个 Agent/Provider 后还能不能恢复”。

---

## 1. 为什么必须单独设计事实架构

HyAgent 的历史经验已经证明，如果以下内容混在一起，系统很快会失去可靠性：

- Human 说过的话；
- Owner 推断；
- 当前 Accepted 设计；
- Candidate 方案；
- Provider 状态；
- Agent 自报；
- UI 缓存；
- 运行日志；
- GitHub Issue / PR；
- Task 状态。

因此 HyAgent 必须明确：

> **事实不是“某个地方有一段文本”，而是有 identity、owner、source、version、lifecycle、provenance 和 authority 的工程对象。**

---

## 2. 五类数据必须分离

### 2.1 Canonical Fact

HyAgent 自己对其语义和生命周期负责的正式事实。

典型对象：

- Project；
- Goal；
- Requirement Evidence metadata；
- Design Baseline；
- Decision；
- Task；
- Execution Contract；
- Owner Review；
- Acceptance；
- Delivery metadata；
- Knowledge lifecycle state。

### 2.2 External Fact

事实由外部系统拥有，HyAgent 保存引用、快照、readback 与 provenance。

典型对象：

- Git commit；
- PR / MR；
- CI Run；
- Build Artifact；
- Device Observation；
- external provider permission。

### 2.3 Projection

为了查询、展示和搜索而生成的可重建结果。

例如：

- Human Dashboard；
- Owner Ready Task View；
- Project Health Summary；
- “当前等待验收的 Goal”。

Projection 不能产生新 Authority。

### 2.4 Cache

纯性能优化，可以丢弃并重建。

Cache 永远不能被用来决定：

- 是否允许 mutation；
- 当前 Accepted Baseline；
- 当前 Authority；
- 是否完成 Acceptance。

### 2.5 Telemetry

运行观察数据。

必须标明来源：

- runtime observed；
- tool observed；
- provider observed；
- agent self-reported；
- human observed。

Telemetry 可以帮助诊断，但不能自动升级为业务事实。

---

## 3. Canonical Fact 最小元数据

所有关键 canonical object 至少需要以下概念字段：

```text
FactIdentity
- id
- object_type
- project_id
- scope_id(optional)
- version / generation
- created_at
- created_by_principal
- source_refs[]
- lifecycle_state
- supersedes(optional)
- superseded_by(optional)
- authority_ref
- provenance
- integrity_ref(optional)
```

这不是最终数据库 Schema，只是架构语义要求。

---

## 4. Fact lifecycle 与业务 lifecycle 分开

一个对象有“业务状态”，也可能有“事实生命周期”。两者不能混成一个字段。

例如一个 Design Baseline：

### 业务含义

- current design；
- pending Human Decision；
- valid for engineering；
- historical reference。

### 事实生命周期

- DRAFT；
- CANDIDATE；
- ACCEPTED；
- SUPERSEDED；
- REJECTED。

再例如一个 Skill：

- LOCAL；
- CANDIDATE；
- ACCEPTED；
- DEPRECATED；
- REJECTED。

不同对象可以有不同 lifecycle，但必须共享“current / candidate / superseded 不能混淆”的治理原则。

---

## 5. Goal 不是总状态机

Goal 需要 Human 可理解的聚合状态，但不能把所有底层流程压成一个 state enum。

Goal 可以投影出：

- 正在理解；
- 正在设计；
- 正在执行；
- 等待负责人 Review；
- 返工中；
- 需要 Human Decision；
- 等待 Human 验收；
- 已完成；
- 已取消。

但底层真实事实来自：

- Design Baseline state；
- Task states；
- active Executions；
- Review result；
- Decision state；
- Engineering Acceptance；
- Human Acceptance。

因此 Goal Status 是一个**业务投影**，不是所有动作的唯一 Authority。

---

## 6. 多生命周期关系

### 6.1 Goal lifecycle

关注 Human 最终价值：

`Intent → Understood → Planned → Executing → Engineering Accepted → Human Acceptance → Completed`

允许 REWORK / DECISION / BLOCKED / CANCELLED。

### 6.2 Design Baseline lifecycle

关注当前设计事实：

`Draft → Candidate → Accepted → Superseded`

高影响变化可能需要 Human Decision 后才 Accepted。

### 6.3 Task lifecycle

关注可执行工作单元：

`Defined → Admitted → Ready → Active → Reviewable → Accepted / Rework / Cancelled`

不要求具体技术实现使用这些字面状态。

### 6.4 Execution lifecycle

关注一次实际尝试：

`Prepared → Assigned → Running → Result Submitted → Validated → Terminal`

失败、timeout、cancel、stale 分支独立表达。

### 6.5 Change lifecycle

关注工程变更：

`Created → Updated → Proposed → Reviewed → Integrated / Rejected / Abandoned`

Provider PR/MR 只是 Binding。

### 6.6 Validation lifecycle

`Requested → Running → Observed → Evaluated`

Machine PASS 只是 Validation Result，不等于 Owner Acceptance。

### 6.7 Review lifecycle

`Requested → In Review → PASS / REWORK / HUMAN_DECISION`

顶层 Review 结果保持少而稳定。

### 6.8 Acceptance lifecycle

至少分：

- Task Engineering Acceptance；
- Goal Engineering Acceptance；
- Human Product Acceptance。

### 6.9 Knowledge lifecycle

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

允许 REJECTED。

---

## 7. Supersession 规则

HyAgent 必须支持“旧结论不再有效”，不能无限追加补充说明。

### 7.1 基本原则

- 新 Baseline Accepted 后，旧 Baseline 显式 Superseded；
- Superseded 事实保留审计和 provenance，但不进入 current context；
- Candidate 不替换 Accepted；
- Draft 不应被 Executor 当成正式 Contract 来源；
- 如果两个 Accepted 对同一 scope 冲突，系统必须 fail-closed 并要求解决冲突。

### 7.2 新 Human 输入

新输入进入 Requirement Evidence 后：

1. 先判断影响；
2. 形成 Candidate 设计变化；
3. 低风险变化可由 Owner Authority Accept；
4. 高影响变化进入 Human Decision；
5. 新 Baseline Accepted；
6. 旧 Baseline Superseded；
7. 受影响 Task/Contract 重新评估。

---

## 8. Freshness 与 Staleness

并非所有事实都同样容易过期。

建议架构支持 freshness class：

### Stable

例如：

- Project identity；
- Accepted ADR；
- stable product positioning。

### Version-bound

例如：

- module map；
- build command；
- technology version；
- accepted design baseline。

### Runtime-fresh

例如：

- branch head；
- CI status；
- active lease；
- device connection；
- worker availability。

### Ephemeral

例如：

- current progress；
- streaming model output；
- temporary tool stdout。

高影响动作必须根据 fact class 决定是否需要 readback / refresh。

---

## 9. Provenance 模型

每条高影响事实至少要能回答：

- 来源是谁；
- 来源系统是什么；
- 什么时候观测；
- 对应哪个 version / commit / run / message；
- 是原始事实、推断、总结还是投影；
- 当前是否仍 fresh；
- 谁把它提升为 Accepted。

### Provenance 类型示例

- HUMAN_CONFIRMED；
- PROJECT_ACCEPTED；
- PROVIDER_OBSERVED；
- TOOL_OBSERVED；
- RUNTIME_OBSERVED；
- OWNER_INFERRED；
- AGENT_SELF_REPORTED；
- DERIVED_PROJECTION。

具体字段名后续技术设计再确定，但语义必须保留。

---

## 10. Evidence 事实模型

Evidence 是 Review 的输入，不是 Review 的结论。

### Evidence metadata

至少需要：

- evidence id；
- evidence type；
- producer principal；
- source system；
- source reference；
- observed_at；
- related execution / task / goal；
- integrity information；
- retention / availability；
- visibility / sensitivity；
- interpretation(optional)。

原始 payload 可以：

- 存在 HyAgent；
- 存在 Provider；
- 存在本地 workspace；
- 存在外部 artifact store。

但 metadata / provenance 需要可恢复。

---

## 11. Delivery 是聚合视图，不是复制数据库

Delivery 应引用：

- current accepted Goal / Baseline；
- accepted Review；
- Engineering Acceptance；
- relevant Evidence；
- artifact / environment entry；
- known limitations；
- Human Acceptance question。

不要把所有 Task 状态和 Evidence 内容复制一份到 Delivery 中。

否则一旦底层事实更新，会出现“交付报告 PASS，但真实 Validation 已失效”的双重事实。

---

## 12. Provider Fact 与 HyAgent Fact 的关系

### 12.1 Example: Pull Request

HyAgent Core：

- ChangeSet identity；
- ChangeRequest semantic；
- Owner / Task relationship；
- Review requirement；
- Acceptance requirement。

GitHub：

- PR number；
- base/head；
- merge status；
- checks；
- review comments。

Binding：

把二者关联。

GitHub PR 被关闭并不自动意味着 HyAgent Goal Completed。

### 12.2 Provider unavailable

如果 GitHub 暂时不可用：

- 已有 Goal / Task identity 仍存在；
- 当前 Provider projection 标记 stale；
- 依赖最新 PR 状态的 merge/acceptance 动作 fail-closed；
- 不依赖该 Provider 的 Requirement Design 工作可以继续；
- 不需要默认请求 Human。

---

## 13. Owner continuity 需要的最小事实

新的 Owner runtime 接管时，不需要上一会话的 chain-of-thought，但必须能恢复：

- Goal identity / intent；
- current Accepted Design Baseline；
- active Decisions；
- current Engineering Solution；
- current Task graph；
- active Executions；
- latest Review / REWORK；
- current Risks / Unknowns；
- Human Acceptance；
- current Authority；
- current Slice；
- important project facts freshness。

这套事实是 Owner continuity 的最低契约。

---

## 14. Projection 设计原则

UI、search、dashboard 可以自由生成 projection，但必须满足：

1. 可从 canonical/external facts 重建；
2. projection 自己没有 mutation authority；
3. 显示 currentness / stale 状态；
4. Human-facing 可中文化；
5. 内部 canonical identifier 不因 UI 文案改变；
6. projection bug 不能改变底层 lifecycle。

---

## 15. 架构 Gate 检查项

Canonical Facts 设计进入 PASS 前，必须证明：

- Candidate 不会自动覆盖 Accepted；
- Superseded 不再进入 current context；
- Provider state 与 Core state 不会混为一体；
- Agent self-report 不能单独产生 Acceptance；
- UI cache 不能产生 Authority；
- Owner 切换后可以从 durable facts 恢复；
- Goal 聚合状态不会吞掉 Task / Execution / Review 独立事实；
- Evidence source 可追溯；
- Delivery 不形成第二套事实；
- Provider outage 有明确 stale/degraded 规则。
