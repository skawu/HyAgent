# HyAgent 本地事实、共享事实与离线同步边界

> 状态：Architecture Design V1 / P0 CANDIDATE  
> 目的：定义 Local、Team、Enterprise 演进过程中，哪些事实适合共享、哪些 payload 必须留在本地、离线执行怎样回传而不破坏 current truth。

---

## 1. 设计目标

HyAgent 最终需要同时支持两类看似冲突的要求：

- 团队需要共享 Goal、Design、Decision、Review、Delivery 和治理状态；
- 某些项目的源码、构建产物、设备凭证和诊断数据必须留在本地。

因此目标架构不能建立在“所有数据集中上传”上，也不能建立在“每台机器各自维护一套完整真相”上。

稳定原则是：

> **共享语义，按需共享 payload；本地敏感事实保留在可信边界内，通过 identity、version、provenance 和 Evidence reference 与共享层协作。**

---

## 2. 三类事实位置

### 2.1 Shared Semantic Facts

适合团队共享，并且通常需要形成协作一致性的对象：

- Project identity；
- Goal；
- current Design Baseline metadata / accepted state；
- Decision；
- Work；
- Action metadata；
- Review；
- Engineering Acceptance；
- Delivery metadata；
- policy；
- Owner assignment / handoff；
- Domain / Skill metadata；
- Evidence metadata / reference。

### 2.2 Local Authoritative / Sensitive Facts

由于安全、带宽、设备位置或执行环境原因保留本地：

- source payload；
- local workspace；
- build cache；
- local-only artifact；
- secret / credential；
- restricted logs；
- local device access token；
- proprietary runtime dump；
- sensitive test dataset。

### 2.3 External-owned Facts

由 Provider / Device / CI / Runtime 等外部系统拥有：

- remote commit / PR / MR；
- CI run；
- device state；
- deployment state；
- external account permission；
- external model response。

HyAgent 保存 binding/readback/provenance，不要求夺取原生 ownership。

---

## 3. Shared 不等于中央数据库

`Shared Semantic Fact` 的含义是多个参与者可以解析同一 current truth。

实现上可以是：

- local application + remote sync；
- team service；
- replicated store；
- provider-backed fact；
- hybrid metadata store。

Architecture V1 不要求全部进入单一数据库。

真正必须稳定的是：

- identity；
- currentness；
- version/precondition；
- provenance；
- conflict detection；
- authority；
- synchronization ownership。

---

## 4. 本地 Node / Runtime 的责任

Local Runtime 至少可以负责：

- 本地 source / workspace access；
- build / test；
- device access；
- restricted Evidence payload；
- local target observation；
- 本地 isolation；
- local policy enforcement；
- offline result retention。

它向共享层发布的是最小必要事实，例如：

- target identity；
- source baseline hash/ref；
- Action / Execution identity；
- Result metadata；
- Validation summary；
- Evidence ref/hash；
- sensitivity-aware summary；
- freshness / observed_at；
- unresolved issue。

---

## 5. Offline Execution

Executor 可能因网络、井下环境、隔离网、移动工作站等原因暂时离线。

离线执行不意味着可以脱离 Governance。

离线前至少应拥有：

- current Action Boundary；
- target identity；
- baseline/precondition；
- allowed action；
- required validation/evidence；
- expiry / freshness requirement（如果需要）；
- local policy snapshot；
- isolation assumption。

离线过程中：

- Observation / Evidence 保留本地 provenance；
- 不允许偷偷扩展 scope；
- 无法确认的新高风险条件应 fail-closed；
- ordinary bounded retry 可按当前 policy 执行。

---

## 6. Reconnect

重新连接后不能把本地 Result 直接覆盖 current state。

需要：

1. refresh current Goal / Design / Work；
2. refresh relevant target state；
3. compare baseline / precondition；
4. 上传 Result metadata / Evidence refs；
5. 判断原 Action Boundary 是否仍 current；
6. 如果 current，进入 Review；
7. 如果 stale，保留为 historical/partial Evidence；
8. 由 Goal Stewardship 决定 reuse / adapt / discard / successor Work。

稳定原则：

> **允许 stale work 有价值，但不允许 stale work 静默成为 current accepted result。**

---

## 7. 同步冲突

### 7.1 Design 冲突

本地仍基于 Design v4，团队已 Accepted v5。

处理：

- v4 Result 可以保留；
- 不能直接标记 Work accepted；
- Impact Reconciliation 判断是否可复用；
- 必要时产生 successor Action。

### 7.2 Target 冲突

本地基于 source head A，远端 current 已变 B。

处理：

- 不直接 push/merge；
- 进入 rebase/adapt/new isolation flow；
- Evidence 保留原 baseline。

### 7.3 Authority 冲突

离线期间 Owner assignment / policy 已变化。

处理：

- 已发生 Observation 保留；
- 新 mutation 必须使用 current Authority 重新授权；
- 不因为旧 Boundary 曾合法就无限延长。

---

## 8. Local-first 但不 Local-only

Slice 0 可以以 Local All-in-One 为主，但目标架构不能把“本地单机”固化成事实模型。

Local 版本也应保持：

- stable object identity；
- owner/governance boundaries；
- provider binding；
- local/shared distinction；
- Evidence references；
- future sync-friendly version/currentness semantics。

这样 Team 化时主要增加共享和远程执行能力，而不是重写 Goal / Task / Review / Acceptance。

---

## 9. Team 模式的推荐事实边界

Team Control Plane 更适合持有/协调：

- shared project semantic；
- Goal / Design / Decision；
- responsibility；
- Work / Action metadata；
- Review / Delivery / Acceptance；
- policy；
- professional capability metadata；
- audit/provenance index。

Local Node 更适合持有：

- restricted source；
- local checkout；
- build cache；
- device credential；
- sensitive logs；
- local artifact payload；
- local-only Evidence payload。

不是所有项目都必须这样部署，架构只是允许这种安全边界存在。

---

## 10. Enterprise 扩展

Enterprise 可能增加：

- region / network segmentation；
- multiple control planes；
- tenant/project isolation；
- policy federation；
- artifact/Evidence retention policy；
- remote executor trust onboarding；
- enterprise identity；
- disaster recovery。

这些增强同步和治理机制，但不改变：

- Goal；
- Design Baseline；
- Work / Action；
- Evidence；
- Review；
- Human Acceptance。

---

## 11. Architecture Gate

当前结论：**PASS CANDIDATE**。

已经证明：

- canonical semantic 不要求 payload 中央化；
- local-only source 与 team shared Goal 可以共存；
- offline result 可以回传但不能覆盖 current truth；
- Owner Handoff 不要求所有 payload 同步到中央；
- Team / Enterprise 扩展不需要修改产品对象语义。

后续技术选型只需决定：

- sync transport；
- local store / shared store；
- conflict/version mechanism；
- offline queue；
- credential/identity；
- payload encryption / retention。
