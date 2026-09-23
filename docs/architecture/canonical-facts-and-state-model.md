# HyAgent Canonical Facts 与状态模型

> 状态：Architecture Design V1 / TARGET-FIRST REWORK  
> 上游：`docs/product/hyagent-product-design-v1.md`  
> 约束：`target-first-architecture-charter.md`  
> 目的：解决 HyAgent 最关键的可靠性问题——“什么是真的、谁对语义负责、当前是哪一版、谁有权改变、换一个 Agent / Provider / 部署形态后还能不能恢复”。

---

## 1. Canonical 的含义

在 HyAgent 中，`canonical` 表示：

> **某个对象的语义、当前有效版本、生命周期和改变规则有明确 Authority。**

它不等于：

- 所有数据必须存进同一个数据库；
- 所有 payload 必须复制到 HyAgent；
- 所有对象必须拥有完全相同的 metadata；
- GitHub / GitLab / 某个 Provider 不能拥有原生事实；
- 所有状态都必须通过一个中心状态机改变。

目标架构允许事实分布在不同存储和系统中，但必须能够可靠解析“谁拥有、当前是什么、来自哪里、是否 stale、是否 superseded”。

---

## 2. 为什么必须单独设计事实架构

如果以下内容混在一起，系统很快会失去可靠性：

- Human 原始表达；
- 负责人推断；
- 当前 Accepted 设计；
- Candidate 方案；
- Provider 状态；
- Agent 自报；
- UI projection；
- Cache；
- runtime telemetry；
- GitHub Issue / PR；
- Task / Execution 状态。

因此 HyAgent 需要稳定保持：

`Fact ownership != storage location != presentation != telemetry`

---

## 3. 五类信息边界

### 3.1 HyAgent-owned Semantic Fact

HyAgent 对对象语义和生命周期负责。

典型：

- Project；
- Goal；
- Requirement Evidence metadata；
- Design Baseline；
- Decision；
- Task；
- Owner Assignment / Stewardship state；
- Review；
- Acceptance；
- Delivery metadata；
- Knowledge lifecycle state。

它们的 payload 可以引用外部对象，但当前语义不能只靠外部平台字段推断。

### 3.2 External-owned Fact

原生事实由外部系统拥有，HyAgent 保存 binding、readback、snapshot 或 provenance。

典型：

- Git commit；
- PR / MR；
- CI Run；
- Build Artifact；
- Device Observation；
- Deployment State；
- external account permission；
- model response。

### 3.3 Projection / Index

为了查询、页面、搜索、聚合生成的可重建视图。

例如：

- Human Dashboard；
- Owner Ready Work View；
- Project Health Summary；
- 当前等待验收的 Goal；
- 当前 Goal 简化状态。

Projection 自己不产生新的 Authority。

### 3.4 Cache

纯性能优化，可丢弃、可重建。

Cache 不能决定：

- mutation 是否允许；
- current Accepted Baseline；
- current Authority；
- Human Acceptance；
- completion。

### 3.5 Telemetry / Observation

表示运行时实际观察。

需要标明来源，例如：

- runtime observed；
- tool observed；
- provider observed；
- device observed；
- agent self-reported；
- human observed。

Observation 可以转化为 Evidence 或新的 Fact，但不能因为“出现了一条日志”就自动获得业务 Authority。

---

## 4. Fact、Intent、Observation 不得混淆

内部架构使用三个通用语义类别帮助隔离系统责任。

### Fact

当前可以被引用的事实。

### Intent

某个 Principal 希望发生什么。

例如：修改源码、运行构建、刷写设备、接受 Delivery。

### Observation

系统实际观察到发生了什么。

例如：commit created、build passed、device rebooted、Human accepted。

稳定关系：

`Intent != Authorized Action != Observation != Evidence != Acceptance`

这样可以避免把 Agent “准备做”“已经做”“认为做成功”混成一个状态。

---

## 5. 事实对象的共同语义，而不是统一 Schema

关键对象通常需要以下能力，但不要求所有对象拥有完全一致字段：

- stable identity；
- semantic owner；
- project / scope；
- current version 或 currentness；
- source / provenance；
- lifecycle；
- authority reference；
- freshness（需要时）；
- supersession（需要时）；
- integrity reference（需要时）。

例如：

- Design Baseline 强依赖 version / supersession；
- runtime observation 更关注 observed_at / source；
- immutable Evidence 可能不需要 supersedes；
- Lease 如果未来存在，只属于具体并发机制，不进入 universal fact metadata。

因此 Architecture V1 只稳定语义，不提前形成一个“所有对象都必须继承的万能数据库表”。

---

## 6. 业务生命周期与事实生命周期分离

对象“现在处于哪个业务阶段”和“这份事实是不是 current”是不同问题。

### 6.1 Design Baseline

业务含义可能包括：

- 当前工程可用设计；
- 等待 Human Decision；
- historical reference。

事实生命周期可以表达：

- DRAFT；
- CANDIDATE；
- ACCEPTED；
- SUPERSEDED；
- REJECTED。

### 6.2 Skill / Experience

可以使用：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

并允许 `REJECTED`。

### 6.3 不要求统一生命周期字面值

不同对象可以拥有不同业务生命周期，但必须共享几条治理语义：

- Candidate 不自动覆盖 Accepted；
- Superseded 不再进入 current context；
- currentness 可可靠解析；
- 冲突的 current accepted facts 必须被发现。

---

## 7. Goal 不是总状态机

Goal 需要 Human 可理解的聚合状态，但不能吞掉所有底层生命周期。

Human 可以看到：

- 正在理解；
- 正在设计；
- 正在执行；
- 等待负责人 Review；
- 返工中；
- 需要 Human Decision；
- 等待 Human 验收；
- 已完成；
- 已取消。

但这些来自多个事实的 projection：

- current Design Baseline；
- Task / work state；
- active execution / action；
- Review；
- Decision；
- Engineering Acceptance；
- Human Acceptance。

Goal projection 方便 Human 理解，不成为所有 mutation 的唯一 Authority。

---

## 8. 多生命周期最小边界

Architecture V1 至少保持以下生命周期分离：

### Goal

关注 Human 最终价值。

### Design

关注 current Design Baseline、Candidate、supersession。

### Task / Work

关注负责人已经定义的可交付工程工作。

### Execution / Action

关注一次真实执行尝试或受控动作。

### Change

关注实际工程变更，不限定 Git change。

### Validation

关注怎样验证真实结果。

### Review

关注负责人语义判断。

### Acceptance

至少区分 Engineering Acceptance 与 Human Product Acceptance。

### Knowledge

关注专业能力与经验的生命周期。

具体状态字面值后续在对象设计中单独决定，不在这里冻结统一状态机。

---

## 9. Supersession

HyAgent 必须允许明确表达“旧结论已经失效”。

基本规则：

- 新 Baseline accepted 后，旧 Baseline 明确 superseded；
- Superseded 保留 provenance / audit，但不进入 current context；
- Candidate 不替换 Accepted；
- Draft 不能静默成为受控执行依据；
- 如果同一 scope 出现互相冲突的 current accepted facts，相关高影响动作 fail-closed。

Human 新输入到来时：

1. 形成 Requirement Evidence；
2. 判断影响；
3. 形成 Candidate 变化；
4. 按 Authority / impact 决定是否需要 Human Decision；
5. 新 Baseline Accepted；
6. 旧 Baseline Superseded；
7. 受影响 Task / execution boundary 重新评估。

---

## 10. Freshness 与 Staleness

事实的新鲜度不是统一 TTL。

不同事实具有不同变化速度。

### Stable

例如 Project identity、长期产品定位、Accepted ADR。

### Version-bound

例如 module map、build rule、Design Baseline、technology version。

### Runtime-fresh

例如 source head、CI state、device connection、active execution target state。

### Ephemeral

例如 progress、temporary stdout、streaming model output。

高影响动作需要按事实类型判断是否必须 refresh / readback。

---

## 11. Provenance

高影响事实至少需要回答：

- 来源是谁；
- 来源系统是什么；
- 什么时候被观察或确认；
- 对应哪个 version / commit / run / document；
- 是原始事实、推断、解释、总结还是 projection；
- 当前是否 fresh；
- 谁有 Authority 让它成为 current / accepted。

可能的来源类别包括：

- HUMAN_CONFIRMED；
- PROJECT_ACCEPTED；
- PROVIDER_OBSERVED；
- TOOL_OBSERVED；
- DEVICE_OBSERVED；
- RUNTIME_OBSERVED；
- OWNER_INFERRED；
- AGENT_SELF_REPORTED；
- DERIVED_PROJECTION。

具体字段和编码后续技术选型再决定。

---

## 12. Evidence

Evidence 是 Review 的输入，不是 Review 结论。

Evidence 至少需要可解析：

- identity；
- type；
- producer / observer；
- source；
- related Goal / Task / execution/action；
- observed_at；
- integrity information（需要时）；
- retention / availability；
- visibility / sensitivity；
- interpretation（可选）。

Evidence payload 可以留在：

- HyAgent；
- local workspace；
- CI；
- Provider；
- device；
- object storage；
- external artifact system。

HyAgent 必须能解析引用和 provenance，不要求统一复制 payload。

---

## 13. Delivery 不形成第二套事实

Delivery 面向 Human 聚合：

- current Goal；
- current accepted Design Baseline；
- relevant actual changes；
- accepted Validation / Review；
- Engineering Acceptance；
- available demo / artifact / environment entry；
- known limitations；
- Human Acceptance question。

它以引用为主，不复制所有 Task / Evidence / Provider state。

否则底层事实变化后会出现两套互相冲突的“真相”。

---

## 14. External Fact 与 HyAgent Fact

以代码托管为例：

HyAgent 负责：

- Goal / Task / Change semantic identity；
- responsibility；
- Review / Acceptance requirements；
- current product state。

Provider 负责：

- commit；
- branch；
- PR/MR；
- checks；
- native permission；
- provider timestamps。

Binding 负责二者关联。

Provider 暂时不可用时：

- HyAgent-owned Goal / Design / Task identity 仍然存在；
- provider snapshot 可以标记 stale；
- 依赖 current provider state 的 mutation fail-closed；
- 不依赖该 Provider 的 Requirement / Design /其他工程工作仍可继续；
- 不默认请求 Human。

---

## 15. Owner continuity 所需的事实

新的 Goal Stewardship 运行实例接管时，不需要恢复上一会话的 chain-of-thought，但必须能够恢复：

- Goal identity / intent；
- current Accepted Design Baseline；
- active Decisions；
- current Engineering Solution；
- current Task / Work graph；
- active Executions / Actions；
- latest Review / REWORK；
- current Risks / Unknowns；
- Human Acceptance expectations；
- current Authority；
- current Slice；
- important Project Facts freshness；
- next responsibility。

这套事实是 Owner continuity 的架构契约。

---

## 16. Projection 设计原则

UI、search、dashboard 可以自由生成 projection，但必须满足：

1. 能从 authoritative facts / external facts 重建；
2. projection 自己不拥有 mutation authority；
3. 可以显示 stale / current 状态；
4. Human-facing 可以中文化；
5. canonical identifier 不因 UI 文案变化；
6. projection bug 不改变底层 lifecycle。

---

## 17. Architecture Gate

Canonical Facts 设计进入 PASS 前，必须证明：

- Candidate 不会静默覆盖 Accepted；
- Superseded 不进入 current context；
- External Provider Fact 与 HyAgent Semantic Fact 不混为一体；
- Agent self-report 不能单独产生 Acceptance；
- UI cache/projection 不能产生 Authority；
- Owner / Goal Stewardship 切换后可以从 durable facts 恢复；
- Goal 聚合状态不会吞掉 Task / Execution / Review 等独立事实；
- Evidence source / availability / integrity 可解析；
- Delivery 不形成第二套事实；
- Provider outage 有明确 stale / degraded 规则；
- canonical semantic 不依赖“必须单一中心数据库”的假设。
