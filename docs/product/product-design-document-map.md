# HyAgent 需求与产品设计文档主次 / 事实状态映射

> 状态：ACTIVE  
> 当前阶段：**REQUIREMENT BASELINE GOVERNANCE REWORK**  
> 目的：固定从需求到产品、架构、详细设计的事实层级，避免 PRD、产品设计、Desktop 专项、架构候选、宣传材料和历史文档长期并列成为“多套 HyAgent”。

---

## 1. 当前事实层级

`Requirement Evidence → Product Requirements → Product Design → Technical Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

| 层级 | 主对象 / 文档 | 当前状态 |
| --- | --- | --- |
| L0 Requirement Evidence | Human 输入、Project Facts、Accepted Decision、真实 Observation | **REWORK：exact provenance ledger 待建立** |
| L1 Product Requirements | `hyagent-product-requirements-v1.md` | **CANDIDATE / REWORK** |
| L2 Product Design | `hyagent-product-design-v2.md` | **CANDIDATE / BLOCKED BY L1 REWORK** |
| Cross-layer Traceability | `requirements-to-product-architecture-design-traceability.md` | **CANDIDATE / REWORK** |
| ADS Governance Review | `ads-governance-review-requirements-product-v1.md` | **CURRENT REVIEW AUTHORITY / REWORK** |
| Requirements↔Product Review | `requirements-product-consistency-review-v1.md` | **REWORK** |
| L2.5 Product/UX Detailed Design | Desktop / Workbench / Onboarding / Requirement & Design / Delivery 等专项文档 | SUPPORTING / CANDIDATE |
| L3 Internal Technical Architecture | `docs/architecture/*` 当前候选材料 | **HOLD / RESEARCH INPUT** |
| L4 Technical Detailed Design | 后续 subsystem/interface/data/runtime design | HOLD |
| L5 Implementation WBS | 后续实现 | HOLD |
| L6 Validation / Evidence | Reference Case、Prototype、真实 build/test/device/evidence | 部分已有产品验证；实现验证未开始 |
| L7 Acceptance | Requirements/Product Human Acceptance；未来 Engineering/Human Acceptance | **HOLD** |

---

## 2. 当前顶层 Gate

ADS 规范下顶层 Gate 只使用：

- `PASS`
- `REWORK`
- `HUMAN_DECISION`

当前顶层结论：

> **REWORK**

`PASS CANDIDATE` 只能描述 Artifact readiness，不能作为并列顶层 Gate。

---

## 3. 当前有效 Candidate

### Product Requirements

- `hyagent-product-requirements-v1.md`

内容方向有效，但必须继续补：

- Requirement Evidence exact provenance；
- per-requirement lifecycle/status；
- P0 Acceptance Contract；
- canonical priority；
- deterministic validation。

### Product Design

- `hyagent-product-design-v2.md`

当前没有发现需要推翻的 P0 产品方向冲突，但因上游 Requirement Governance REWORK，不能进入 Human Product Acceptance Gate。

### Traceability

- `requirements-to-product-architecture-design-traceability.md`

当前 L1→L2 及 downstream obligation 映射有效；L0→L1 provenance、baseline/version binding、stale detection 尚未闭合。

---

## 4. Product / UX Detailed Design

以下只作为 V2 的 supporting / candidate，不拥有上位定义权：

- `product-form-factor-and-runtime-topology.md`
- `hyagent-desktop-product-design-v1.md`
- `hyagent-desktop-workbench-v2.md`
- `product-usage-architecture.md`
- `workspace-page-blueprint-v1.md`
- `project-onboarding-user-experience.md`
- `requirement-and-design-workspace.md`
- `delivery-and-human-acceptance.md`
- `hyagent-desktop-motion-prototype-v1.md`

其中 Human 已明确确认的 Desktop-first 产品形态继续保持 Accepted Decision；但专项文档整体不能因此自动成为 Accepted Product Baseline。

---

## 5. ADS Heritage

- `ads-heritage-and-hyagent-absorption.md`
- `ads-core-object-semantic-mapping.md`
- `business-rules-and-acceptance.md`

稳定规则：

`Requirement Evidence → Requirement → Product Design → Architecture Responsibility → 再判断 ADS REUSE / ADAPT / REWRITE / REFERENCE / RETIRE`

禁止：

`ADS 历史上有 X → PRD 必须有 X`

---

## 6. Reference Case / Prototype / 宣传资产

它们只能作为 Validation / Expression：

- Huayan Feature Desktop Walkthrough；
- HyRemoteView Diagnosis Desktop Walkthrough；
- Desktop Prototype / Motion；
- 产品演示视频；
- 品牌宣传视频。

它们不拥有 Requirement/Product 定义权。

---

## 7. 历史主基线

- `business-functional-design.md`：historical / retired；
- `hyagent-product-design-v1.md`：`SUPERSEDED_BY_PRODUCT_DESIGN_V2`；
- `hyagent-product-design-v2.md`：current Product Design Candidate。

---

## 8. 当前 REWORK Contract

正式来源：

- `ads-governance-review-requirements-product-v1.md`
- #82

只允许：

1. Requirement Evidence Ledger；
2. Requirement metadata normalization；
3. Accepted/Candidate/Superseded 分离；
4. priority normalization；
5. traceability version binding；
6. deterministic validator；
7. Owner Semantic Review；
8. 状态同步。

禁止：

- 新增产品能力；
- 恢复 Internal Architecture；
- Technology Selection；
- Technical Detailed Design；
- Implementation WBS；
- 自动晋升历史 Architecture Candidate。

---

## 9. 文档变更规则

1. Human 新输入先成为 Requirement Evidence；
2. 改变“为什么/需要什么/成功条件”时修改 PRD；
3. 改变“产品怎样让用户工作”时修改 Product Design；
4. 页面/交互细节只进入 supporting Product/UX Design；
5. 下游不能静默改写上游；
6. Candidate 不能覆盖 Accepted；
7. 被替代事实必须明确 Superseded；
8. Traceability 必须能检测 stale mapping；
9. Owner Review 顶层只使用 `PASS / REWORK / HUMAN_DECISION`；
10. 在当前 REWORK 获得 `PASS` 前，Human Requirements/Product Acceptance、Internal Architecture、Technology Selection、Technical Detailed Design、Implementation WBS 全部 HOLD。
