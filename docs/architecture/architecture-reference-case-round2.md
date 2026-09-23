# HyAgent 技术架构 Reference Case Round 2

> 状态：Architecture Design V1 / STRESS VALIDATION  
> 目的：针对 Round 1 剩余 P0 边界做压力测试，重点验证负责人交接、治理边界、Work/Action/Execution、Project Intelligence、本地/共享事实和高风险设备动作。

---

## 1. Case R2-A：两个 Owner Runtime 同时提出 Design Candidate

### 场景

同一 Goal 因并行研究启动两个 Owner runtime instance：

- Instance A 分析用户场景；
- Instance B 分析兼容影响。

二者都产生新的 Design Candidate。

### 风险

如果“Owner Agent”本身就是 Authority，两边可能各自把自己的版本写成 current design。

### Target-first 处理

- Accountable Stewardship 只有一个 current responsibility；
- 多个 runtime instance 可以并行产生 Proposal/Candidate；
- Candidate 各自有来源和 parent baseline；
- 将 Candidate 提升为 current Accepted Baseline 时使用 current baseline/version precondition；
- 如果 A 已先 Accepted，B 必须基于新的 current baseline 重新 reconciliation，不能覆盖 A；
- 高影响冲突由 Accountable Stewardship 或 Human Decision 解决。

### 结论

PASS。

稳定需要的是 **current accepted design + responsibility + versioned promotion**，不是单线程 Owner Agent。

---

## 2. Case R2-B：Human Owner 接管，再交回 AI Owner

### 场景

AI Owner 已组织多个 Work。Human 临时接管，修改架构边界并批准一个高影响 Decision，之后希望 AI 继续执行。

### Target-first 处理

1. Human 获得/确认 Accountable Stewardship；
2. Handoff 解析 current facts；
3. Human Decision 形成正式 Decision Fact；
4. 受影响 Design Baseline 形成新 Candidate → Accepted；
5. 旧 Baseline superseded；
6. 受影响 Work / Action Boundary 自动进入 re-evaluation；
7. AI Owner 重新接管时只从 current facts 恢复，不依赖此前 AI 的对话；
8. AI Owner 不继承 Human 专属 Acceptance Authority。

### 结论

PASS。

Human Owner 与 AI Owner 不需要两套产品模型；差异主要在 Principal、Capability 和 Authority。

---

## 3. Case R2-C：Owner Handoff 时存在正在执行的 Device Flash

### 场景

一个 Device Worker 正在执行固件刷写，此时 Owner 模型发生故障，需要 handoff。

### 风险

- 新 Owner 重复发起刷写；
- 旧 Owner 消失导致设备动作无人跟踪；
- Handoff 中断 active destructive action。

### Target-first 处理

- Device Action 有独立 identity、Action Boundary、Target 和 Execution state；
- Action 的合法性不依赖 Owner runtime 存活；
- Handoff 不取消合法正在执行的 Action；
- new Owner 恢复 active action ref，先读取 device/executor current observation；
- 在 action terminal/readback 前，不允许创建同一 mutation domain 的冲突 destructive action；
- 如果 Action state 不可确定，对同一 device target 的 destructive mutation fail-closed；
- Human 不因为 Owner 模型切换自动被打断，除非设备状态进入人工安全处置范围。

### 结论

PASS。

证明 Owner continuity 与 Execution continuity 必须解耦，但通过 shared durable facts 关联。

---

## 4. Case R2-D：Provider Outage 中发生 Owner Handoff

### 场景

Git Provider 已不可用，此时 Owner runtime 也切换。

Goal 当前还可以进行本地代码分析和设计工作。

### Target-first 处理

new Owner 恢复：

- last provider observed snapshot + stale marker；
- local Project Facts；
- current Goal / Design；
- pending remote mutations；
- active local actions。

可以继续：

- Requirement / Design；
- local analysis；
- isolated local source work；
- build/test；
- local Evidence。

禁止直到 Provider refresh：

- 依赖 current remote head 的 push/merge；
- remote Change Request mutation；
- 依赖 current provider permission 的高影响动作。

### 结论

PASS。

Owner Handoff 不要求所有 External Facts fresh，只要求把 stale dependency 明确带入新 responsibility state。

---

## 5. Case R2-E：Read-only 诊断不能被过度治理

### 场景

HyRemoteView 诊断需要读取源码、日志和线程状态，不做 mutation。

### 风险

如果所有动作都走与 device flash 相同的复杂 Contract/Approval，会造成高摩擦、高资源成本。

### Target-first 处理

Read-only Action 使用轻量边界：

- principal；
- target；
- access scope；
- sensitivity / egress policy；
- source/freshness requirement；
- observation provenance。

不要求：

- writer isolation；
- destructive readback；
- lease；
- idempotency key；
- branch/workspace mutation guard。

如果读取 restricted source，仍由 Trust & Policy 决定 external model 是否可见。

### 结论

PASS。

治理强度应按 side-effect / risk class 调整，不能“一刀切”。

---

## 6. Case R2-F：Design Baseline 在执行中发生变化

### 场景

Task A 基于 Baseline v4 正在实现。Human 新需求导致 Baseline v5 Accepted，而且影响 Task A 的目标行为。

### Target-first 处理

- v5 Accepted 后 v4 Superseded；
- Impact Reconciliation 标记受影响 Work；
- active Action Boundary 仍引用 v4；
- Governance 判断该 Action 是否还能安全完成：
  - 如果结果仍可作为 Evidence/partial work：允许 bounded completion，但不能自动进入 current Acceptance；
  - 如果继续 mutation 会产生错误结果：cancel/stop；
- Result 明确 `based_on = v4 / superseded`；
- Goal Stewardship 基于 v5 决定 reuse、adapt、discard 或 successor Work。

### 结论

PASS。

证明 stale result 不应简单“禁止产生”，而是禁止它静默成为 current accepted result。

---

## 7. Case R2-G：Team Control Plane + Local-only Source

### 场景

团队共享 Goal、Design、Decision、Review，但源码按安全策略只允许存在开发者本地工作站。

### Target-first 处理

**Shared facts：**

- Project semantic；
- Goal；
- Design Baseline；
- Decision；
- Work；
- Action metadata；
- Review；
- Delivery；
- policy；
- Evidence metadata。

**Local-only：**

- source payload；
- build cache；
- local secret；
- restricted logs；
- local device credential。

本地 Executor 向共享层发布：

- source baseline identity/hash/ref；
- result metadata；
- validation summary；
- Evidence refs/hash；
- target observations；
- sensitivity-aware summary。

共享层不要求拿到全部 source 才能组织 Goal。

### 冲突处理

如果共享层 current Design/Work 已变，本地 offline result reconnect 时必须重新 conformance check，不能直接覆盖 current state。

### 结论

PASS。

Canonical semantic 与 payload storage 分离能够自然支持本地源码不出网。

---

## 8. Case R2-H：两台 Local Executor 离线并行后重新连接

### 场景

两个 Executor 分别在独立 mutation domains 工作，期间短暂离线。

A 修改 Designer；B 修改 Runtime adapter。

### Target-first 处理

离线前各自获得：

- Action identity；
- target/baseline；
- boundary；
- isolation assumption。

Reconnect 时：

- refresh current Design Baseline；
- refresh relevant target state；
- compare baseline；
- publish result as Observation/Evidence；
- 如果仍 current，进入 Review；
- 如果 stale，作为 historical/partial Evidence，由 Owner 决定 adaptation；
- 若两个 action 后来发现共同触碰 shared schema，集成阶段识别 conflict，不将两个 isolated PASS 直接组合成 Goal PASS。

### 结论

PASS WITH NOTE。

后续技术选型需要提供可靠 version/precondition 机制，但不要求一个全局 Lease 服务。

---

## 9. Case R2-I：Composite Action 部分成功

### 场景

一次发布需要：

1. 上传 artifact；
2. 修改 deployment config；
3. 重启 runtime；
4. health check。

前两步成功，重启失败。

### Target-first 处理

架构不假定跨 Provider/Runtime 分布式事务。

Composite Action 需要记录：

- sub-action state；
- actual observations；
- partial effects；
- compensation/recovery option；
- current target state；
- required Human Decision threshold。

Owner/Governance 根据 policy 决定：

- 自动 rollback；
- retry failed step；
-进入 REWORK；
- 高风险不可逆时请求 Human Decision。

### 结论

PASS。

后续是否采用 workflow/saga engine 是技术选择，不是当前架构前提。

---

## 10. Case R2-J：Professional Capability 冲突

### 场景

同一 Task 同时匹配：

- Qt 通用 Skill v3；
- Huayan 项目特定 Skill v2；
- 一个历史 Experience Candidate。

三者对 QML 组件组织方式建议不同。

### Target-first 处理

Professional Capability Resolver 需要输出：

- selected capability refs；
- applicability；
- lifecycle；
- project/domain precedence；
- conflicts；
- provenance；
- unresolved uncertainty。

稳定原则：

- Project accepted constraint 可以收紧通用 Skill；
- Candidate Experience 不覆盖 Accepted Skill；
- 冲突若影响产品/架构方向，由 Owner/Decision 处理；
- Context Snapshot 记录最终选择。

### 结论

PASS CANDIDATE。

需要后续在 Professional Capability 设计中固定 selection/precedence contract，但不影响当前核心架构。

---

## 11. Round 2 综合判断

本轮重点 P0 边界均能在 clean-sheet 架构中解释，且没有发现需要恢复以下历史实现为通用架构前提：

- 全局 Claim DB；
- universal Lease；
- Project-wide one-writer；
- always-on Owner Agent；
- central GitHub Store；
- all actions via branch/PR；
- all facts in one database；
- all source/context uploaded to central service；
- distributed transaction engine as mandatory core。

本轮进一步确认的稳定架构语义：

- one accountable Goal Stewardship；
- explicit Handoff；
- current accepted baseline promotion；
- bounded Action Boundary with risk-based extensions；
- Execution Target；
- Mutation Isolation；
- stale result preserved as Evidence but not current Acceptance；
- shared semantic / local payload separation；
- Project Fact freshness by action dependency；
- Governance strength proportional to risk；
- composite action supports partial effects / compensation；
- capability conflict is explicit, not silently resolved by prompt order。

### Round 2 结论

**PASS CANDIDATE / NO NEW P0 ARCHITECTURE GAP**。

剩余工作转为架构收口：

1. 把 Goal Stewardship、Governance Kernel、Work/Action/Execution、Project Intelligence 的结论回写主架构；
2. 完成 Professional Capability selection contract（P1/P0 边界确认）；
3. 形成 Architecture Review Summary；
4. 重新执行 Architecture Gate；
5. Gate 达到 PASS CANDIDATE 后再提交 Human Architecture Review。
