# HyAgent 技术架构 Gate V1

> 状态：ACTIVE / REWORK  
> 目标：判断当前目标架构是否已经稳定到可以进入技术选型，而不是评价实现是否完成。

---

## 1. Gate 原则

Architecture Gate 不检查“技术名词是否足够多”，而检查：

- 是否真正从产品目标推导；
- 是否仍被 ADS 历史实现绑住；
- 是否能解释真实 Reference Case；
- 是否存在稳定、最小、可替换的责任边界；
- 是否已经把后续技术选型所需约束说清楚。

当前 Gate 结果：**REWORK**。

---

## 2. Target Traceability Gate

检查：每个稳定架构边界是否能够追溯到已通过产品要求。

当前结论：PASS CANDIDATE。

已完成：

- target-first architecture charter；
- product → responsibility traceability；
- Clean-sheet responsibility architecture；
- 历史 ADS 概念降级为 evidence / candidate mechanism。

仍需检查：后续新组件不得通过“以前 ADS 有”获得存在理由。

---

## 3. Responsibility Boundary Gate

检查：Human Experience、Goal Stewardship、Requirement & Design、Engineering Governance、Engineering Execution、Project Intelligence、Professional Capability、Evidence & Delivery、Integration、Trust & Assurance 是否边界清楚。

当前结论：REWORK。

主要待收敛：

- Goal Stewardship 与 Requirement & Design 的写入 Authority；
- Goal Stewardship 与 Governance Kernel 的责任交界；
- Governance Kernel 是否拥有 Task/Execution lifecycle，还是只治理其有效性；
- Evidence & Delivery 与 Governance Review 的边界。

---

## 4. Owner Continuity Gate

检查：换 Agent / Model / Session / process 后是否能够继续同一个 Goal，而不依赖聊天记忆。

当前结论：PASS CANDIDATE。

稳定要求已经明确：

- Goal；
- current Design Baseline；
- Decision；
- Engineering Solution；
- Work graph；
- active actions；
- Review/REWORK；
- risks/unknowns；
- current Authority；
- Project Facts freshness；
- next responsibility。

待明确：

- 同一 Goal 是否允许多个并列 Owner responsibility；
- Owner handoff 原子性；
- Human Owner 接管与 AI Owner 接管的统一语义。

---

## 5. Fact Architecture Gate

检查：什么是 HyAgent-owned fact、external fact、projection、cache、telemetry/observation；current / candidate / superseded / stale 是否可可靠解析。

当前结论：PASS CANDIDATE。

已纠偏：

- canonical 不等于单一数据库；
- universal metadata 不提前固定；
- Fact / Intent / Observation 分离；
- Delivery 不形成第二套事实。

待继续：

- immutable vs mutable Evidence；
- external fact deletion / retention；
- Project Intelligence facts 的 update owner 和 freshness。

---

## 6. Execution Architecture Gate

检查：是否能同时支持 Owner Direct、Human Engineer、Coding Agent、CI、Device Worker，而不被 Git/Worker 历史机制绑死。

当前结论：REWORK。

已完成：

- Execution Target；
- bounded Action Boundary；
- Assignment strategy 可替换；
- Claim / Lease 降级为按需策略；
- Mutation Isolation 取代全局 one-writer；
- Result 与 Acceptance 分离。

P0 待解决：

- Action Boundary 的最小 mandatory fields；
- read-only Action 是否也需要完整 boundary；
- Work / Action / Execution identity 精确关系；
- retry vs successor execution；
- composite execution target；
- cross-target transaction 不可用时的补偿语义。

---

## 7. Governance Kernel Gate

检查：ADS 被保留的是稳定治理语义，而不是历史代码结构。

当前结论：REWORK。

必须稳定：

- Principal / Authority；
- Policy；
- bounded action authorization；
- lifecycle integrity；
- stale/conflict guard；
- evidence requirement；
- review/acceptance authorization；
- completion integrity；
- compatibility/conformance。

必须继续避免：

- 重新把 Governance Kernel 设计成大一统状态机；
- 把 GitHub / branch / worker 字段引入 Core semantic；
- 让 Governance Kernel 承担 Requirement Understanding 或方案选择。

---

## 8. Professional Capability Gate

检查：Domain / Scenario / Skill / Pattern / Recipe / Failure Signature / Experience 能否扩展，而不污染 Governance Core。

当前结论：PASS CANDIDATE。

待明确：

- capability selection 的 input/output contract；
- Project-specific capability override；
- Skill conflict / compatibility；
- capability version 与 Context Snapshot 的绑定。

是否需要独立 Composition Engine / Skill Engine 继续后置。

---

## 9. Trust & Security Gate

检查：Authority、Capability、data egress、Tool/Model trust、mutation isolation、audit/provenance 是否明确。

当前结论：PASS CANDIDATE。

仍需进一步完成：

- secret boundary 与 connector credential；
- destructive device/deploy action risk class；
- remote executor trust onboarding；
- Team/Enterprise identity；
- evidence sensitivity / retention。

这些可以在 V1 Architecture 中稳定语义，具体产品选型后置。

---

## 10. Deployment Evolution Gate

检查：Local → Team → Enterprise 是否可以通过部署和基础设施扩展演进，而不重写产品 Core semantic。

当前结论：PASS CANDIDATE。

Local 必须允许多个责任域同进程；Team 才引入 shared/remote；Enterprise 才引入 HA/tenancy/federation。

待完成：

- shared fact vs local-only fact；
- local project with team control plane；
- intermittent/offline executor；
- synchronization ownership。

---

## 11. Reference Case Gate

当前已完成第一轮：

- HyAgent 自身产品设计；
- Huayan 跨模块 Feature；
- HyRemoteView 诊断；
- Local Executor + Device Worker；
- Provider outage；
- Owner 切换 Agent/Model/Session；
- 非冲突并行 Work；
- Human Reject。

第一轮结果：`PASS WITH REWORK ITEMS`。

没有发现必须恢复全局 Worker Loop、Claim、Lease、one-writer、GitHub canonical store、常驻 Owner Agent 等历史假设。

---

## 12. Resource & Simplicity Gate

检查：架构是否把复杂度和资源浪费转嫁给用户或 Slice 0。

当前结论：PASS CANDIDATE。

稳定原则：

- Slice 0 不需要微服务；
- 不要求常驻大量 Agent；
- Context 按最小充分选择；
- indexing / Experience mining / advanced router 可后置；
- Provider outage 不触发无意义全局轮询；
- Local 应可以低资源运行。

---

## 13. Technology Selection Readiness Gate

只有以下条件全部满足才进入技术选型：

1. Responsibility Boundary PASS；
2. Owner Continuity PASS；
3. Fact Architecture PASS；
4. Execution Architecture PASS；
5. Governance Kernel PASS；
6. Trust/Security PASS；
7. Deployment Evolution PASS；
8. Reference Case 第二轮无 P0 缺口；
9. Slice 0 有完整架构 sequence 和恢复路径；
10. 每个技术选择都能接收到明确 scale / consistency / resource / trust / offline 输入。

当前：**NOT READY FOR TECHNOLOGY SELECTION**。

---

## 14. 下一轮 P0 Rework

下一轮按以下顺序继续：

1. Goal Stewardship ownership / handoff；
2. Governance Kernel ownership 与 Authority boundary；
3. Action Boundary / Work / Execution 最小契约；
4. Project Intelligence freshness 与 update model；
5. Local / shared facts 与 offline sync；
6. Reference Case Round 2；
7. Architecture Review Summary。

当前没有 Human Decision，负责人继续完成上述 P0 收敛。
