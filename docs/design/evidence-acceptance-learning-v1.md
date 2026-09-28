# Evidence / Acceptance / Learning Detailed Design V1

> 状态：ACTIVE / PRE-DETAILED-DESIGN-GATE  
> 上游：Architecture V2 — Evidence / Acceptance / Learning

---

## 1. 设计目标

建立从“真实工程发生了什么”到“产品是否真正兑现”，再到“HyAgent 是否可以形成可复用经验”的稳定链路。

必须保持：

- Agent 自报 != Evidence；
- Evidence != Validation conclusion；
- Validation PASS != Engineering Acceptance；
- Engineering Acceptance != Human Product Acceptance；
- Human correction != Global Experience；
- Experience != Policy。

---

## 2. Evidence Item

Evidence 表示可用于支持或反驳某个工程 / 产品判断的可追溯事实。

逻辑属性至少包括：

- stable identity；
- evidence type；
- subject；
- source / acquisition method；
- principal / tool；
- occurred / captured time；
- payload or payload reference；
- integrity / provenance；
- freshness；
- scope；
- visibility / data classification；
- linked Goal / Outcome / Work / Execution；
- limitations。

---

## 3. Evidence 类型

典型类型：

- build result；
- automated test；
- runtime observation；
- device / hardware observation；
- UI / behavior observation；
- log / trace；
- performance measurement；
- static analysis；
- diff / artifact metadata；
- deployment result；
- Human observation / acceptance feedback；
- external system status。

类型不决定可信度，可信度取决于来源、采集方式、覆盖和新鲜度。

---

## 4. Evidence Payload 与 Reference

为了支持 local-sensitive boundary：

- Evidence metadata 可以进入 Shared Truth；
- 大体积 / 敏感 payload 可以留在 Desktop；
- Shared Truth 可保存 hash / locator / owner / availability / summary；
- Reviewer 若无权访问 payload，必须知道 Evidence 不可见，而不能假装已验证。

---

## 5. Validation Claim

Validation Claim 表达：

> “基于哪些 Evidence，对哪个 Product Outcome / Engineering expectation 得出了什么验证结论。”

至少包含：

- target claim；
- expected condition；
- evidence refs；
- validation method / recipe；
- result；
- coverage；
- confidence / limitation；
- freshness requirement；
- validator principal；
- counter-evidence（若有）。

---

## 6. Validation Result

逻辑结果可包括：

- `PASS`；
- `FAIL`；
- `INCONCLUSIVE`；
- `STALE`；
- `NOT_APPLICABLE`。

不得用“测试执行成功”冒充验证 PASS。

---

## 7. Evidence Coverage

Outcome / Acceptance 的 Evidence Coverage 至少考虑：

- 是否覆盖目标场景；
- 是否覆盖 preserved invariants；
- 是否覆盖重要 failure path；
- 是否在正确 runtime / device / environment 上；
- 是否足够新；
- 是否独立于 Executor 自报；
- 是否存在反证。

Coverage 应用于判断“证据够不够”，不是生成虚假的统一分数。

---

## 8. Engineering Acceptance

Engineering Acceptance 是 Owner / HyAgent 对工程正确性的责任判断。

输入：

- Product Outcomes；
- Current Requirements / Constraints；
- Work Results；
- Owner Reviews；
- Validation Claims；
- risks / known limitations；
- policy / security constraints。

输出至少包含：

- accepted / not accepted；
- accepted scope；
- supporting Evidence；
- unresolved limitations；
- preserved invariant status；
- delivery readiness。

Engineering Acceptance 必须可被 fresh-read Review 重建，不依赖某个 Agent 的隐藏上下文。

---

## 9. Delivery Readiness

只有满足：

- Engineering Acceptance 成立；
- Product Outcomes 有足够 Evidence；
- Requirement Alignment 无未解决 drift；
- Human-facing result 可清楚解释；
- known limitations 已披露；

Goal 才进入 `DELIVERY_READY`。

---

## 10. Human Product Acceptance

Human 判断的是产品结果，而不是替 HyAgent Review 工程细节。

Human-facing acceptance package 至少包括：

- 原 Goal；
- 产品实际变化；
- 已兑现 Outcomes；
- 限制 / 风险；
- preserved behavior；
- 可体验 / 验证方式；
- 为什么 HyAgent 认为工程上可交付；
- 按需下钻 Evidence。

---

## 11. Human Reject

Human Reject 产生新的事实，不覆盖历史：

- rejection evidence；
- rejected result / scope；
- correction / clarification（若 Human 给出）；
- affected Outcome；
- Goal transition；
- rework requirement。

Human Reject 不能被 Engineering PASS 抵消。

---

## 12. Product Baseline Update

Human Product Acceptance 或合法 no-objection acceptance 后：

- accepted Product Delta 进入 Current Product Baseline；
- Capability / Requirement / Constraint materialization 更新；
- previous baseline 保留 provenance；
- Delivery / Acceptance 与 baseline revision 建立 relation。

---

## 13. Observation 与 Experience 分离

Observation 是一次真实事件：

- 某做法成功；
- 某做法失败；
- Human 纠正；
- Review 发现问题；
- 某 capability 在特定环境不兼容。

Observation 不能直接成为 Experience，更不能直接成为 Policy。

---

## 14. Experience Candidate

从多个 Observation 中可以提炼 Candidate Experience。

Candidate 至少包含：

- statement / recommendation；
- applicability conditions；
- source observations；
- supporting evidence；
- counter-evidence；
- scope；
- confidence；
- proposed use；
- owner / reviewer；
- lifecycle。

---

## 15. Experience 生命周期

建议逻辑状态：

- `LOCAL_OBSERVATION`；
- `CANDIDATE`；
- `ACCEPTED`；
- `DEPRECATED`；
- `REJECTED`。

Promotion 表示扩大可信 / 适用 Scope，不改写来源。

---

## 16. Experience 使用规则

Experience 可以：

- 影响 Work planning；
- 调整 Capability selection；
- 提醒已知 failure mode；
- 提供 Validation Recipe；
- 提高 Context selection 质量；
- 优先推荐历史有效做法。

Experience 不可以未经 Authority：

- 改 Product Goal；
- 改 Current Requirement；
- 改 Human product scope；
- 升级成 Enterprise Policy；
- 永久禁止其他方案。

稳定原则：

> **经验影响“怎么做”，不能擅自改变“要做什么”。**

---

## 17. Human Correction 的学习边界

Human Correction 首先影响当前事实 / 当前 Goal。

只有在分析其适用范围并获得更多 Evidence 后，才可以形成 Candidate Experience。

例如：

“这次不要一开始下钻技术细节”

不能自动泛化为：

“该用户永远不喜欢技术细节”。

---

## 18. Failure Signature

重复失败可形成 Failure Signature，至少描述：

- observable symptom；
- applicability；
- likely causes；
- discriminating checks；
- known fixes / mitigations；
- evidence；
- false-positive / counterexample；
- scope。

Failure Signature 属于 Experience / Capability 知识，不拥有 Product Authority。

---

## 19. Experience Promotion

从 Workspace → Team → Enterprise 的晋级必须考虑：

- 跨多个案例的 Evidence；
- applicability 是否稳定；
- failure / counter-evidence；
- 是否符合组织流程 / policy；
- reviewer / authority；
- 是否能在新 Goal 实际复用；
- 是否需要降级 / 废弃机制。

企业版的核心不是存储更多 Experience，而是让 Accepted Experience / Capability 自动进入新的 Goal applicability 判断。

---

## 20. Policy 与 Experience

Policy 是 Authority-defined constraint，Experience 是 evidence-derived recommendation。

例如：

- “禁止源码上传公网” → Policy；
- “ARM64 迁移先验证依赖可用性通常减少返工” → Experience。

Experience 即使高可信，也不能自行覆盖 Policy；Policy 也应具有 provenance / scope / lifecycle。

---

## 21. Learning Feedback Loop

```text
Execution / Review / Human Feedback
→ Observation
→ Candidate Experience
→ Scope / Evidence Analysis
→ Review / Accept
→ Reuse in Goal
→ New Result / Counter-evidence
→ Revalidate
→ Promote / Deprecate / Reject
```

因此：

> **HyAgent 要越做越有经验，而不是越做越自以为是。**

---

## 22. Technology Selection 输入

后续技术方案必须支持：

- Evidence metadata 与 payload 分离；
- provenance / integrity；
- large artifact / local-only reference；
- Validation Claim 与 raw Evidence 分离；
- Acceptance 与 Result 分离；
- counter-evidence；
- experience lifecycle / scope / promotion；
- audit / traceability；
- product baseline update 可追溯。
