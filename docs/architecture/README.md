# HyAgent 内部技术架构

> 当前状态：**Architecture V2 ACCEPTED / HUMAN ARCHITECTURE GATE PASS**  
> Product Gate：**PASS**  
> 产品需求基线：`docs/product/hyagent-product-requirements-v3.md`  
> 产品设计基线：`docs/product/hyagent-product-design-v4.md`  
> 当前架构：`hyagent-internal-architecture-v2.md`  
> Architecture Decision：`.agents/decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`  
> Detailed Design：**ACTIVE**  
> Technology Selection：**HOLD until Detailed Design stabilizes contracts and constraints**  
> Implementation WBS：**HOLD**

本目录承载 HyAgent 的内部技术架构设计。

当前主线：

`Accepted Target Product Requirements V3 → Accepted Product Design V4 → Accepted Internal Architecture V2 → Detailed Design → Technology Selection → Implementation WBS`

---

## 当前正式架构入口

| 文档 | 用途 |
|---|---|
| `hyagent-internal-architecture-v2.md` | **当前 Internal Architecture 正式主基线。** 从 V3/V4 产品基线重新推导九个稳定责任域、Desktop/Server 运行平面、事实/Authority/执行/能力边界 |
| `architecture-v2-requirements-traceability.json` | 81 条 Target Product Requirements → Architecture V2 责任域覆盖；81/81 |
| `architecture-v2-reference-cases.md` | 8 个关键 Reference Case：0→1、已有产品、本地敏感工程、团队语义冲突、未知开发能力、企业能力、模型切换、未来 Runner |
| `architecture-gate-v2.md` | Architecture Gate V2；Owner PASS + Human PASS |

---

## V2 架构核心

### 九个稳定责任域

1. Product Experience & Projection
2. Semantic Fact & Product Model
3. Goal Stewardship & ADS Governance
4. Development Capability
5. Model / Context / Provider Abstraction
6. Execution & Integration
7. Evidence / Acceptance / Learning
8. Collaboration & Enterprise Governance
9. Trust / Authority / Policy

### 两个主要运行平面

**Delivery / Execution Plane — HyAgent Desktop**

- 完整 Product / Goal 工作能力；
- Owner / Executor / Model / Capability 运行；
- source / build / test / device / deployment 等真实工程执行；
- local Workspace facts；
- Evidence / Validation；
- Team/Enterprise sync client（可选）。

**Collaboration / Governance Plane — Team / Enterprise Server + Web**

- Shared Semantic Truth；
- member / Authority；
- semantic change / conflict；
- Review / Decision / Audit；
- Team / Enterprise Capability；
- Policy / model / data governance；
- Web dashboard / decision / acceptance projection。

稳定原则：

> **协作集中，开发分布；集中治理，分布交付。**

当前 Team Server / Web 不直接调度 Agent 操作成员工作空间完成产品开发。未来集中 Runner 如有真实需求，作为单独 Execution Node / Capability 接入。

---

## V1 历史架构

目录中以下 V1 文档继续保留，作为历史设计、验证经验和反例输入：

- `hyagent-technical-architecture-v1.md`
- `architecture-clean-sheet-review-v1.md`
- `clean-sheet-responsibility-architecture.md`
- `canonical-facts-and-state-model.md`
- `goal-stewardship-and-handoff.md`
- `engineering-governance-kernel-boundary.md`
- `work-action-execution-model.md`
- `runtime-and-execution-architecture.md`
- `project-intelligence-and-freshness.md`
- `local-shared-facts-and-offline-sync.md`
- `professional-capability-selection.md`
- `security-trust-and-deployment-boundaries.md`
- `architecture-reference-case-walkthroughs.md`
- `architecture-reference-case-round2.md`
- `architecture-requirements-traceability.md`
- `architecture-gate-v1.md`
- `architecture-review-summary.md`

但由于其上游产品基线已被 V3 Requirements / V4 Product Design 替代，**V1 不再作为当前 Architecture Authority**。

---

## 当前 Gate 状态

- Human Product Gate：PASS
- Architecture V2 Traceability：PASS（81/81 by family）
- Architecture V2 Reference Cases：PASS（8/8）
- Owner Architecture Gate：PASS
- Human Architecture Gate：**PASS**
- Internal Architecture V2：**ACCEPTED**
- Detailed Design：**ACTIVE**
- Technology Selection：HOLD（等待 Detailed Design 明确稳定 contracts / data / state / runtime constraints）
- Implementation WBS：HOLD
