# HyAgent 内部技术架构

> 当前状态：**Architecture V3 ACCEPTED / HUMAN ARCHITECTURE GATE PASS**
> Product Gate：**PASS**  
> 产品需求基线：`docs/product/hyagent-product-requirements-v4.md`
> 产品设计基线：`docs/product/hyagent-product-design-v5.md`
> 当前架构：`hyagent-internal-architecture-v3.md`
> Architecture Decision：`.agents/decisions/architecture/HYDEC-20260928-004-human-architecture-gate-pass-v3.md`
> 历史架构基线：Architecture V2 — historical accepted（已被 V3 取代为当前基线）
> Detailed Design：**V2 ACCEPTED / HUMAN DETAILED DESIGN GATE PASS**
> Technology Selection：**V3 ACCEPTED / HUMAN TECHNOLOGY GATE PASS**
> Implementation WBS：**delta replan ACTIVE / HyAgent 产品实现 HOLD**

本目录承载 HyAgent 的内部技术架构设计。

当前主线：

`Accepted Target Product Requirements V4 → Accepted Product Design V5 → Accepted Internal Architecture V3 → Accepted Detailed Design V2 → Accepted Technology Selection V3 → Implementation WBS（delta replan）`

---

## 当前正式架构入口

| 文档 | 用途 |
|---|---|
| `hyagent-internal-architecture-v3.md` | **当前 Internal Architecture 正式主基线**（Human Architecture Gate PASS：`HYDEC-20260928-004`）。在 V2 稳定主干上增量承接 Requirements V4 / Product Design V5 |
| `architecture-v3-requirements-traceability.json` | Requirements V4 → Architecture V3 责任域追踪基线 |
| `architecture-v3-delta-reference-cases.md` | Architecture V3 delta Reference Cases |
| `architecture-v3-delta-impact-analysis.md` | V2 → V3 delta 影响分析 |
| `architecture-gate-v3.md` | Architecture Gate V3；Owner PASS + Human PASS |

---

## V2 架构核心（V2 稳定主干；当前由 V3 增量承接）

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

## V2 历史架构（HISTORICAL ACCEPTED PROVENANCE）

Architecture V2 曾通过 Human Architecture Gate（`HYDEC-20260928-001` / `HRE-20260928-006`），该接受事实继续有效并保留；但 `HYDEC-20260928-004` 已明确：**Architecture V3 成为当前已接受的内部架构基线，V2 作为当前基线被取代**，仅保留历史已接受来源地位。

- `hyagent-internal-architecture-v2.md`
- `architecture-v2-requirements-traceability.json`
- `architecture-v2-reference-cases.md`
- `architecture-gate-v2.md`

V2 继续作为 V3 delta 的上游稳定主干与历史验证输入，不再作为当前 Architecture Authority。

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

- Human Product Gate：PASS（Requirements V4 / Product Design V5）
- Owner Architecture Gate V3：PASS
- Human Architecture Gate：**PASS**（`HYDEC-20260928-004` / `HRE-20260928-023`）
- Internal Architecture V3：**ACCEPTED / CURRENT**
- Human Detailed Design Gate：**PASS**（Detailed Design V2 — `HYDEC-20260928-005` / `HRE-20260928-024`）
- Human Technology Selection Gate：**PASS**（Technology Selection V3 — `HYDEC-20260928-006` / `HRE-20260928-025`）
- Implementation WBS：delta replan ACTIVE；HyAgent 产品实现 **HOLD**（当前阶段：ADS 自校验 / 确定性治理硬化 / 迁移与 Conformance 收口 — 见 `docs/implementation/README.md`）
- Historical（接受事实保留，不再作为当前基线）：Architecture V2、Detailed Design V1、Technology Selection V2
