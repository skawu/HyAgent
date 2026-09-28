# Collaboration / Shared Truth / Authority Detailed Design V1

> 状态：ACTIVE / PRE-DETAILED-DESIGN-GATE  
> 上游：Architecture V2 — Collaboration & Enterprise Governance / Trust & Authority

---

## 1. 设计目标

把团队协作从“多人共享文件 / 聊天”提升为：

> **多个 Human、多个 Desktop 和多个 Agent 在各自上下文中工作，同时通过受控 Semantic Change 共同维护一份可追溯的 Team Shared Truth。**

并保证：

- Desktop 仍是实际开发与 Agent 交付中心；
- Team Server / Web 负责共享事实、协作、Authority、Review、Decision、Audit 和 Capability Governance；
- 团队协作不要求默认上传全部源码；
- “谁最后同步”不能决定产品事实；
- “任意成员无异议”不能等同团队认可。

---

## 2. Shared Truth

Shared Truth 表示团队当前共同工作的权威产品 / Goal / Decision / Authority / Capability 语义。

可以进入 Shared Truth 的典型对象：

- Current Product Requirement；
- Product Capability / Constraint；
- shared Goal / Product Outcome；
- accepted Product Delta；
- Decision；
- Authority Grant；
- Review / Acceptance state；
- Team Capability / Experience；
- Enterprise Policy；
- selected Evidence metadata / reference；
- provenance / audit trail。

默认不要求进入 Shared Truth：

- 完整源码；
- secret；
- 本地临时日志；
- Agent scratchpad / cache；
- 大体积 binary；
- 与协作无关的个人临时分析。

---

## 3. Local Truth 与 Shared Truth

同一 Workspace 可同时存在：

- Local canonical facts；
- shared semantic facts；
- local projections of shared truth。

稳定规则：

1. Local-only 不等于“不可信”，只是可见范围不同；
2. Shared 不等于必须有完整 payload；
3. Team Server 可保存 semantic summary / metadata / hash / reference，而敏感 payload 留在 Desktop；
4. 本地变更不会因为同步动作本身自动成为 Shared Truth；
5. Shared Truth 被接受后，Desktop 应能知道其 authority / provenance / effective scope。

---

## 4. Semantic Change

团队成员 / Desktop 对 Shared Truth 的修改通过 Semantic Change 表达。

一个 Semantic Change 至少包含：

- stable change identity；
- proposer principal；
- source workspace / product / goal；
- target fact(s)；
- proposed semantic delta；
- rationale / evidence refs；
- affected scope；
- detected conflicts；
- required authority；
- review / decision requirement；
- lifecycle；
- provenance。

它不是 Git commit 的同义词。一个 Semantic Change 可以由多个 code commits 支撑，也可以完全不修改代码。

---

## 5. Semantic Change 生命周期

建议逻辑状态：

1. `LOCAL_CANDIDATE`；
2. `SHARED_CANDIDATE`；
3. `REVIEWING`；
4. `HUMAN_DECISION_REQUIRED`（如适用）；
5. `ACCEPTED`；
6. `REJECTED`；
7. `SUPERSEDED`。

低风险且符合既有 Authority 规则的变化可以快速从 shared candidate 进入 accepted，但不能绕过 conflict / authority assessment。

---

## 6. Authority Grant

Authority 必须基于“事实类型 + Scope + Action”表达，而不是只依赖职位名称。

Authority Grant 至少逻辑描述：

- principal；
- authority domain；
- scope；
- permitted decisions / mutations；
- constraints；
- delegation allowed / not allowed；
- validity / lifecycle；
- grantor authority；
- provenance。

可能的 authority domain：

- product scope / behavior；
- business/domain rules；
- architecture；
- security / compliance；
- engineering acceptance；
- product acceptance；
- enterprise capability promotion；
- policy administration。

---

## 7. Authority Resolution

判断某个变化是否能进入 Shared Truth 时，至少考虑：

- 改变了什么事实；
- affected scope；
- proposer 是否有 direct authority；
- 是否需要 reviewer / co-authority；
- 是否跨 authority domain；
- 是否触发高风险 / irreversible rule；
- 是否与已接受 Decision / Policy 冲突。

禁止规则：

- 职位名称自动赋予无限 Authority；
- 技术 Capability 自动推导 Product Authority；
- 多数人投票自动替代明确 Authority；
- 最后发言者覆盖当前事实。

---

## 8. “查看后无异议”在 Team 模式

Viewed / no-objection 仅在同时满足以下条件时可作为接受机制：

- 变化不属于必须显式 Decision / Acceptance 的事项；
- 相应 Authority 已获得真实展示；
- 展示内容足以理解受影响产品事实；
- affected scope 明确；
- 没有 unresolved conflict；
- 后续正常协作中无异议。

“任意成员看过”无效。

---

## 9. Semantic Conflict

Semantic Conflict 表示两个同时有效的候选 / 当前事实不能在同一 Scope 下同时成立。

典型冲突：

- Requirement vs Requirement；
- Product Requirement vs Engineering Design；
- Goal A vs Goal B；
- Decision vs proposed change；
- Enterprise Policy vs local plan；
- 两个有 Authority 的主体给出互斥结论。

Conflict 记录至少包含：

- conflicting facts / changes；
- affected Product Capability / Outcome；
- affected scope；
- authority context；
- consequence if unresolved；
- possible resolutions；
- required Human decision（如有）。

---

## 10. Conflict Resolution

优先规则：

1. 先判断是否真的冲突，还是补充 / scope refinement / exception；
2. 已被明确 supersede 的旧事实不与新事实并列 current；
3. scope-specific facts 只在重叠 scope 判断冲突；
4. Policy 与 Product Requirement 冲突时不能伪装消失，要显式暴露约束冲突；
5. 两个合法 Authority 冲突必须上升到更高或明确的 Authority resolution；
6. 冲突解决保留全部历史和 Decision provenance。

---

## 11. Team Sync Contract

Detailed Design 只规定语义同步要求，不规定 CRDT / Git / DB replication / message bus。

同步至少需要表达：

- shared object identity；
- semantic version / revision relationship；
- local known shared state；
- candidate change；
- accepted shared state；
- conflict；
- provenance；
- visibility；
- deleted / superseded semantics；
- reconnect / stale state detection。

---

## 12. Offline / Reconnect

Desktop 离线时：

- 本地 Product / Goal 可以继续工作；
- Local-only Evidence 可继续积累；
- shared fact 的本地 projection 需要带 last-known revision / freshness；
- 对 Shared Truth 的修改先形成 local candidate；
- reconnect 后进行 semantic reconciliation；
- 不能“最后上传覆盖服务器”。

若离线期间 Shared Truth 已发生冲突变化，必须生成 Semantic Conflict 或 Rebase-like reconciliation，而不是静默覆盖。

---

## 13. Team Server Responsibility

Team Server 逻辑负责：

- Identity / Membership；
- Shared Semantic Truth；
- Authority Registry；
- Semantic Change；
- Conflict；
- Review / Decision；
- Team Capability / Experience；
- audit；
- notification / dashboard projection；
- sync endpoint。

不默认负责：

- Coding Agent farm；
- 成员源码 build / test；
- local device access；
- 成员 secret；
- 直接修改成员 Workspace。

---

## 14. Web Responsibility

Web 是 Shared Truth 的协作投影，可用于：

- Product / Goal 看板；
- meaningful changes；
- Decision；
- Review；
- Human Product Acceptance；
- Authority / member administration；
- Team / Enterprise Capability governance；
- audit / policy view。

Web 不是 Desktop 的远程壳，也不形成第二套事实源。

---

## 15. Enterprise Governance

Enterprise 层进一步引入：

- multi-team / multi-product scope；
- enterprise Authority；
- Policy / Standard / Method；
- Development Capability promotion；
- Experience promotion；
- model/provider/data policy；
- organization audit；
- cross-product capability reuse。

Enterprise 不能通过“治理”把 Product / Team 的合法局部事实全部变成中心手工审批。

---

## 16. Enterprise Capability Promotion

晋级链路：

```text
Workspace Candidate
→ Team Candidate
→ Team Accepted
→ Cross-product Evidence
→ Enterprise Candidate
→ Enterprise Authority Review
→ Enterprise Accepted Capability
→ Reuse / Revalidation
→ Deprecate / Reject when necessary
```

每次 Promotion 改变作用范围 / authority，不删除原始来源和历史失败证据。

---

## 17. Audit

Team / Enterprise 协作中的高价值变更至少应可回答：

- 谁提出；
- 谁有 Authority；
- 改变了什么；
- 基于什么 Evidence；
- 谁 Review / Decision；
- 何时生效；
- 影响哪些 Scope；
- 后续是否被 supersede / reject。

Audit 关注语义责任，而不只是数据库 CRUD 日志。

---

## 18. Technology Selection 输入

后续同步 / 服务技术必须支持：

- local-first；
- local/shared payload separation；
- stable semantic identity；
- candidate vs accepted truth；
- explicit conflict；
- authority-aware acceptance；
- offline / reconnect；
- audit / provenance；
- multi-team / multi-product scope；
- Web projection 与 truth 分离。
