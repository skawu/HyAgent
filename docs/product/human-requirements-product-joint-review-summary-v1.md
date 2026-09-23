# HyAgent Requirements + Product Design Human Joint Review Summary V1

> 当前责任：**HUMAN**  
> Owner Gate：**PASS**  
> Human Gate：**WAITING DECISION**  
> Internal Architecture：**HOLD**

---

## 1. Human 这次不需要重新审什么

以下核心已经在 Product Design V1 Human Gate / ADS accepted semantics 中成立，本次不要求重新逐条确认：

- 从真实 Goal 开始，而不是从 Task/Prompt 开始；
- HyAgent Owner 对完整 Goal 持续负责；
- Human 不做普通调度和 continue button；
- Current Understanding / Design Baseline 先于工程执行；
- Goal / Task / Execution 分离；
- Authority != Capability；
- Result != Acceptance；
- Machine PASS != Semantic PASS；
- Evidence / Owner Review / REWORK；
- Human Decision 稀缺；
- Delivery 回到真实产品结果；
- Engineering Acceptance 与 Human Product Acceptance 分离；
- Owner continuity；
- Provider / Model 不拥有产品语义。

Human 后续已经明确确认：正式用户入口采用 **HyAgent Desktop**，Chat 只是辅助交互能力。

---

## 2. 本次真正需要 Human 接受的新产品承诺

Owner 把 26 条 P0 Candidate 收敛为 6 组判断，而不是让 Human 阅读 97 个 Requirement 后逐项打勾。

### A. 用户与日常工作方式

HyAgent 的主要 Human-facing 用户包括产品/项目负责人、技术/架构负责人和一线工程师。

真实使用方式是：

`接入真实 Project → 提出 Goal → 尽早校正 Current Understanding → 形成 Design → 系统持续推进 → 只处理关键 Decision → 直接验收真实结果`

### B. Desktop + Local 产品边界

Desktop-first 不只是一个 UI 外壳。

Slice 0 候选要求：

- 一台工程机可以在不依赖中央 HyAgent Server 的情况下完成核心闭环；
- Desktop 关闭/重开不让正式 Goal facts 消失；
- 已授权长任务可以按明确策略后台继续或恢复；
- Desktop 必须原生连接本地工程能力，而不是把工程工作继续留给浏览器外部手工搬运。

### C. 真实 Engineering Workbench

用户能够围绕同一个 Goal 下钻：

`Terminal / Build / Test / Device / Logs / Diff / Preview / Evidence`

HyAgent 不是完整 IDE 替代品，但这些真实工程能力不能只是“请到外部工具完成后再告诉 Agent”。

### D. Desktop 用户工作台

- Home 优先分配 Human Attention：Decision / Acceptance / active Goal / abnormal background work；
- 产品从 Project / Goal 开始，不从 New Chat 开始；
- Design / Engineering / Decision / Delivery 共享同一个 Goal Context；
- Desktop 重开后恢复 Project / Goal /正式工作上下文。

### E. Local 数据与安全边界

产品应支持：

- source / secret / device data 按 Project policy 留在本机；
- external model / provider 只得到允许的数据；
- local-only / restricted-egress 模式下仍可完成核心工作。

### F. Continuity / Degraded / Scale

- Desktop / local background crash 后可恢复；
- optional model/provider/search/telemetry 局部失败时，不无条件阻塞整个 Goal；
- 专业工程师始终可以下钻到底层真实事实；
- 后续 Local → Team → Enterprise 扩展时，不能重写 Goal / Design / Evidence / Acceptance 的核心语义。

---

## 3. Product Design V2 表达的最终产品心智

正式用户入口：**HyAgent Desktop**。

核心工作心智：

`Project → Goal → Design → Engineering → Decision → Delivery`

完整产品闭环：

`Human Goal → Current Understanding → Design Baseline → Engineering Solution → Work / Execution → Validation / Evidence → Owner Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

Chat、Agent、Worker、Prompt、Task Queue 是支撑能力，不是 Human 首先要理解的产品对象。

---

## 4. ADS 治理证据

Requirement Governance REWORK 已完成：

- L0 Human Evidence 已 durable capture；
- Accepted / Candidate 已逐项分离；
- 97 条 Requirement 已 machine registry 化；
- 83 条 P0 均有 provenance / lifecycle / acceptance / mapping；
- mixed priority 已归一化；
- requirement/product mapping 有 exact baseline binding 与 stale detection；
- deterministic validation 全部 0 error；
- Owner Semantic Review 顶层 `PASS`。

当前仍保留 26 条 P0 Candidate，正是因为 Owner 不应替 Human 接受新的产品承诺。

---

## 5. Human Gate

Human 现在只需要给出顶层结论：

### PASS

表示：

- 接受本摘要第 2 节六组 P0 Candidate 产品承诺；
- 接受 Product Design V2 作为当前正式产品基线；
- 形成 Accepted Product Requirements / Product Design baseline；
- Internal Architecture 解锁，并必须逐条 `satisfies: PR-*`；
- P1/P2 Candidate 继续后续阶段验证，不阻塞架构。

### REWORK

表示：

- 当前新增产品承诺或 V2 用户工作方式仍有产品级偏差；
- Human 指出核心偏差即可；
- Owner 执行 Impact Reconciliation，不需要 Human 逐条改文档；
- Internal Architecture 继续 HOLD。

本 Gate 不要求 Human 审核数据库、Runtime 拆分、Framework、IPC、Agent SDK、消息系统等技术内容。
