# HyAgent Technology Selection V3 — 增量影响分析

> 状态：TECHNOLOGY DELTA ANALYSIS COMPLETE  
> 上游：Requirements V4 / Product Design V5 / Internal Architecture V3 / Detailed Design V2  
> 历史技术基线：Technology Selection V2 — Human PASS / historical accepted  
> 原则：先做 applicability / invalidation，再决定 RETAIN / EXTEND / REWORK / RETIRE；不因上游版本变化从零重选，也不因历史 PASS 自动继承。

## 1. 总结

Technology Selection V2 的核心技术栈仍能承载新的 current semantic baseline。

本轮结论：

- 核心技术方向强制 RETIRE：**0**；
- 主要技术栈直接 RETAIN：**12 组**；
- 因 V3/V2 新契约需要 EXTEND：**8 组**；
- 需要返回 Product / Architecture / Detailed Design 的冲突：**0**；
- 需要 Human 在技术方向上做 A/B 选择：**0**。

因此正确路线是：

> **形成 Technology Selection V3，保留 V2 的 Qt + Go + SQLite + gRPC + Provider SDK + MCP/A2A + PostgreSQL/Vue/OCI 等主干，同时把 Goal Guard、责任事实、资源归因、Provider Runtime Binding、Solution Formation 与 Feedback Reconciliation 落成明确技术责任。**

## 2. V2 核心选型 applicability

| V2 技术选择 | V3 结论 | 原因 / 增量 |
|---|---|---|
| Qt 6.8 LTS + C++20 + QML Product Workbench | RETAIN | Product V5 未要求自研完整 IDE；Qt 6.8 LTS 仍处维护周期 |
| `hyagentd` Go 1.27 | RETAIN | 适合本地 durable semantic runtime / concurrency / SDK integration；当前 Go 1.27 line 有效 |
| Desktop ↔ Runtime gRPC + Protobuf | RETAIN + EXTEND | 继续做 typed IPC；增加 Goal/Admission/Resource supervision/control contracts |
| SQLite + WAL + FTS5 + content-addressed objects | RETAIN + EXTEND | 新增 Goal Contract、Admission、Drift、Responsibility、Resource Attribution 等 durable facts |
| Native Go thin agent loop | RETAIN + EXTEND | 必须增加 deterministic admission/drift/blocking guard，不能只靠模型 prompt |
| Official Provider Go SDK + capability router | RETAIN + EXTEND | 增加 Provider Runtime Binding；API integration != lifecycle/resource ownership |
| Official MCP Go SDK | RETAIN + REFRESH | 支持 2026-07-28 negotiation；不得依赖 deprecated roots/sampling/logging 作为核心 |
| A2A external-agent adapter | RETAIN / OPTIONAL | 官方 Go SDK maturity 已提高；仍不替代内部 ADS/Goal |
| Git / worktree / LSP / DAP / Playwright | RETAIN | 新语义只增加 authorization/evidence linkage，不要求重造通用工具 |
| Team Server Go modular monolith + PostgreSQL | RETAIN + EXTEND | Shared Truth 继续适用；需同步新 semantic change / authority / drift facts |
| Vue 3 + TypeScript Web projection | RETAIN | Web 仍是 Shared Truth projection，不成为第二事实源 |
| OCI/ORAS + Sigstore/Cosign capability distribution | RETAIN | Capability promotion/trust 模型未改变 |
| OIDC/OAuth2 + OpenTelemetry | RETAIN | Authority identity / audit / observability 仍需要 |
| Temporal threshold-based optional adoption | RETAIN | 新 Goal durability 不等于立即引入分布式 workflow engine |

## 3. V3 必须新增/强化的技术责任

### 3.1 Goal Guard Engine

位于 `hyagentd` semantic/governance runtime，至少执行：

- Goal Contract revision check；
- Work/Action Admission；
- scope/evidence/outcome/blocker drift assessment；
- expansion freeze；
- Allowed Work Set；
- replan/resume transition。

模型可以参与语义分析，但最终 admission / state transition 必须落为 durable、可审计、可测试的 HyAgent-owned state machine / rule evaluation。

### 3.2 Requirement Realization Index

事实库必须能从 Current Requirement 追到：

`Requirement → enforcement/review mechanism → Evidence → Validation → Acceptance`

不要求引入图数据库；SQLite relational schema + indexed relations 仍是首选，除非 Phase 0 Evidence 证明无法满足。

### 3.3 Relationship / Responsibility Fact Enforcement

继续使用显式分型：

- relationship；
- ownership；
- lifecycle responsibility；
- resource responsibility；
- packaging responsibility；
- authority responsibility。

UNKNOWN 必须保持 UNKNOWN。调用、连接、localhost、安装位置、支持关系不能自动推导责任。

### 3.4 Host Runtime & Resource Supervisor

`hyagentd` 增加 HyAgent-owned managed-resource registry / process supervision：

- process identity；
- owner；
- lifecycle policy；
- resource attribution；
- cancellation/cleanup；
- orphan detection；
- concurrency/budget。

外部模型 Runtime 默认不进入 managed-resource set。

### 3.5 Provider Runtime Binding

Provider binding 必须显式记录：

- endpoint / adapter；
- capability profile；
- credential/data boundary；
- runtime owner；
- lifecycle owner；
- resource owner；
- HyAgent-managed yes/no。

默认 `HyAgent-managed = false`；localhost 不改变默认值。

### 3.6 Engineering Solution Records

Technology Selection 之前和用户项目方案形成时，持久化：

- Solution Candidate；
- constraints；
- alternatives；
- evaluation；
- evidence；
- accepted solution；
- supersession。

不引入独立“方案管理系统”，继续作为 semantic facts / projections。

### 3.7 Deferred Work

Out-of-scope discovery 不进入当前执行队列，而进入 durable Deferred Work Candidate；只有新的 Goal / Authority admission 后才可执行。

### 3.8 Feedback Impact Reconciliation

Human/User Feedback 先作为 Evidence，技术层提供 impact analysis record：

- product impact；
- architecture/design impact；
- technology impact；
- implementation-only impact；
- unresolved authority。

不能由 feedback event 直接改写 current truth。

## 4. Existing #87 / PR #94 的处理

#87 Semantic Fact Repository 已实现的 SQLite / provenance / relation-responsibility / current truth / history / snapshot 等工作不因 V3 自动作废。

当前分类：**PRESERVE + REVALIDATE + EXTEND IF NEEDED**。

在 Technology Gate 前：

- 不 merge；
- 不继续扩展；
- 作为现实实现 Evidence 输入 V3；
- Gate 后先对 V3 新 fact kinds / guard contracts 做 delta review，再恢复 execution。

## 5. 外部生态刷新影响

见 `technology-ecosystem-refresh-20260928.md`。

关键结论：

- Qt 6.8 / Go 1.27 / official provider SDK 路线继续有效；
- MCP Proof 升级到 2026-07-28 protocol negotiation；
- A2A Go SDK maturity risk 下降，但产品优先级仍保持 optional；
- 不因外部框架成熟而把 Goal/ADS/Authority/Evidence 主干外包给 framework。

## 6. 推进判断

没有 Human A/B 技术方向冲突。

允许继续形成：

- `technology-selection-v3.md`；
- `technology-validation-plan-v3.md`；
- `technology-traceability-v3.json`；
- `technology-gate-v3.md`。

Implementation WBS 在 Human Technology Gate 前继续 HOLD。
