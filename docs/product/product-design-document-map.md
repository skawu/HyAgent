# HyAgent 需求与产品设计文档主次 / 事实状态映射

> 状态：ACTIVE  
> 当前阶段：PRODUCT REQUIREMENTS + PRODUCT DESIGN V2 HUMAN REVIEW CANDIDATE  
> 目的：固定从需求到产品、架构、详细设计的事实层级，避免 PRD、产品设计、Desktop 专项、架构候选、宣传材料和历史文档长期并列成为“多套 HyAgent”。

---

## 1. 正式事实层级

HyAgent 当前事实链固定为：

`Requirement Evidence → Product Requirements → Product Design → Technical Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

对应当前文档：

| 层级 | 主对象 / 文档 | 当前状态 |
| --- | --- | --- |
| Requirement Evidence | Human 输入、Project Facts、Accepted Decision、真实 Observation | 持续进入 |
| Product Requirements | `hyagent-product-requirements-v1.md` | **CURRENT REQUIREMENTS BASELINE / HUMAN REVIEW CANDIDATE** |
| Product Design | `hyagent-product-design-v2.md` | **CURRENT INTEGRATED PRODUCT BASELINE / HUMAN REVIEW CANDIDATE** |
| Cross-layer Traceability | `requirements-to-product-architecture-design-traceability.md` | ACTIVE |
| Product/UX Detailed Design | Desktop / Workbench / Onboarding / Requirement & Design / Delivery 等专项文档 | SUPPORTING / CANDIDATE |
| Internal Technical Architecture | `docs/architecture/*` 当前候选材料 | **HOLD / RESEARCH INPUT** |
| Technical Detailed Design | 后续 subsystem/interface/data/runtime design | HOLD |
| Implementation WBS | 后续实现 | HOLD |
| Validation / Evidence | Reference Case、Prototype、真实 build/test/device/evidence | 部分已有产品验证；实现验证未开始 |
| Acceptance | Requirements/Product Human Review；未来 Engineering/Human Acceptance | 当前待 Human Review |

---

## 2. Product Requirements 主基线

当前正式产品需求基线：

- `docs/product/hyagent-product-requirements-v1.md`

它负责回答：

- 为什么需要 HyAgent；
- 目标用户是谁、他们真正需要完成什么；
- Desktop-first / Local-first 等已确认产品形态要求；
- Project / Goal / Requirement / Design / Engineering / Decision / Delivery 必须具备什么能力；
- Human / Owner / Executor 的需求边界；
- Continuity、Security、Traceability、Human Attention、Provider/Model-neutral 等非功能需求；
- Slice 0 及后续阶段的需求边界；
- 什么结果才算满足需求。

PRD 不决定内部 Framework、Database、IPC、Runtime 拆分、Agent SDK、消息系统等实现。

Human 原始表达、宣传视频、原型、历史 ADS 设计都不能直接替代 PRD；它们只有在被吸收进 PRD 后才成为正式 Product Requirement。

---

## 3. Product Design 主基线

当前唯一集成产品设计主基线：

- `docs/product/hyagent-product-design-v2.md`

V2 负责回答：

- HyAgent 作为产品应该怎样让用户工作；
- Desktop-first 产品形态；
- Project / Goal / Design / Engineering / Decision / Delivery 用户心智；
- Home / Onboarding / Goal / Requirement & Design / Engineering / Delivery 工作面；
- Owner 如何持续承担完整 Goal；
- Task / Execution / Validation / Evidence / Review / REWORK / Acceptance 如何组织；
- Local Background Continuity；
- Domain / Skill / Experience；
- Local / Team / Enterprise；
- 产品对象、Lifecycle、异常、降级、安全、通知与阶段切片。

所有 V2 核心能力必须能够追溯到 PRD 或正式产品原则；如果发现无法追溯的核心能力，应判断它是否只是实现偏好或需要新增 Requirement。

---

## 4. 端到端 Traceability

`requirements-to-product-architecture-design-traceability.md` 是跨层事实索引，不是新的产品定义。

它负责：

- 每条 P0/P1 Requirement 对应哪个 Product Design；
- 后续 Architecture 必须满足什么责任；
- Product/UX Detailed Design 当前有哪些 supporting 文档；
- Architecture / Technical Detailed Design 尚未通过的部分明确显示 `HOLD / TBD / CANDIDATE`；
- 新 Requirement 进入后进行跨层 Impact Reconciliation。

未来 Architecture / Detailed Design / Implementation 建立正式 ID 后，该矩阵继续扩展，而不是另建一套追溯体系。

---

## 5. V1 的事实地位

`hyagent-product-design-v1.md` 当前状态：

`SUPERSEDED_BY_PRODUCT_DESIGN_V2`

V1 中仍有效的愿景、ADS 治理语义、Owner、Requirement/Design、Delivery、Domain/Skill、Slice 等已经被 V2 吸收。

V1 保留作为历史设计证据，不再作为 Current Product Design。

---

## 6. Product / UX Detailed Design

下列文档可以深入到页面、交互、用户态流程，但只能作为 V2 的详细展开：

| 文档 | 状态 | 职责 |
| --- | --- | --- |
| `product-form-factor-and-runtime-topology.md` | ACCEPTED PRODUCT DECISION / SUPPORTING | Desktop-first、Local Background Runtime、Optional Shared Service |
| `hyagent-desktop-product-design-v1.md` | SUPPORTING / CANDIDATE | Desktop 工作台详细产品行为 |
| `hyagent-desktop-workbench-v2.md` | SUPPORTING / CANDIDATE | Workbench / Dock / Split / Inspector / Engineering Panel |
| `product-usage-architecture.md` | SUPPORTING | 用户态产品架构 |
| `workspace-page-blueprint-v1.md` | SUPPORTING | 页面/工作面蓝图 |
| `project-onboarding-user-experience.md` | SUPPORTING | Project Onboarding |
| `requirement-and-design-workspace.md` | SUPPORTING | Requirement & Design Workspace |
| `delivery-and-human-acceptance.md` | SUPPORTING | Delivery / Human Acceptance |
| `hyagent-desktop-motion-prototype-v1.md` | PROTOTYPE EVIDENCE | Desktop motion / continuity 验证 |

专项文档发现与 PRD/V2 冲突时，必须回到上游做 Impact Reconciliation，不能自行演进成第二套产品。

---

## 7. Requirement / Owner / Delivery / Capability 专项

继续作为 PRD/V2 的 supporting source：

- `requirement-understanding-and-design-synthesis.md`
- `requirement-evidence-and-design-baseline.md`
- `requirement-and-design-workspace.md`
- `hyagent-owner-capability.md`
- `user-and-responsibility-model.md`
- `business-operating-model.md`
- `goal-delivery-lifecycle.md`
- `delivery-and-human-acceptance.md`
- `business-rules-and-acceptance.md`
- `business-capability-and-object-model.md`
- `domain-solution-model.md`
- `workspace-information-architecture.md`
- `role-based-user-journeys.md`
- `user-scenarios-and-workflows.md`
- `product-slices-and-business-metrics.md`

---

## 8. ADS Heritage

- `ads-heritage-and-hyagent-absorption.md`
- `ads-core-object-semantic-mapping.md`

它们只负责历史验证经验、治理语义和复用边界。

稳定规则：

`Requirement → Product Design → Architecture Responsibility → 再判断 ADS REUSE / ADAPT / REWRITE / REFERENCE / RETIRE`

不允许：

`ADS 历史上有 X → PRD 必须有 X`

---

## 9. Internal Architecture 当前事实地位

现有 `docs/architecture/*` 是此前形成的 target-first Architecture Candidate / Research Input。

Human 后续已经明确：先确定用户怎么用和系统性产品需求/产品设计，再进入内部架构。

因此当前统一状态：

`INTERNAL ARCHITECTURE = HOLD / CANDIDATE RESEARCH INPUT`

后续重新开始 Architecture 时：

1. 逐条读取 PRD；
2. 建立 Architecture Requirement ID；
3. 每个核心 Architecture Boundary 必须声明 `satisfies: [PR-...]`；
4. 现有候选架构只能作为参考，不能自动晋升 Accepted；
5. 如果 Architecture 发现需求冲突，回到 Product Decision，而不是静默修改产品。

---

## 10. Reference Case / Validation Evidence

以下用于证明设计，而不是定义产品：

- `reference-case-huayan-desktop-walkthrough-v1.md`
- `reference-case-hyremoteview-desktop-walkthrough-v1.md`
- `desktop-reference-walkthroughs-v1.md`
- `reference-project-walkthroughs.md`
- `product-design-validation-round-1.md`
- `product-design-validation-round-2.md`
- `product-design-validation-round-3.md`
- `self-recursive-validation.md`
- `business-design-semantic-review-v1.md`
- `product-design-quality-gate-final.md`

Validation 文件可以保留历史问题和旧 Gate，但不能覆盖 current PRD / V2 facts。

---

## 11. 宣传 / 视频资产

宣传材料必须消费 PRD 和 V2，不拥有产品定义权。

- 产品演示片：回答“HyAgent 怎么用”；
- 品牌宣传片：回答“为什么值得关注”；
- “HyAgent 持续对工程结果负责”必须在 PRD + V2 中真实成立；
- 为镜头效果临时发明的功能不得自动进入需求或产品基线。

---

## 12. 退役链

当前历史链：

`business-functional-design.md → hyagent-product-design-v1.md → hyagent-product-design-v2.md`

新增的 PRD 不取代 Product Design；它是 V2 的上游 Requirement Baseline。

---

## 13. 文档变更规则

1. Human 新输入先作为 Requirement Evidence；
2. 如果改变“为什么/需要什么/成功条件”，更新 `hyagent-product-requirements-v1.md`；
3. 如果改变“产品怎样让用户工作”，更新 `hyagent-product-design-v2.md`；
4. 如果改变页面/交互但不改变上位产品事实，更新 supporting Product Detailed Design；
5. Architecture / Technical Detailed Design 只能在对应 Gate 打开后进入正式状态；
6. 新结论必须同步 `requirements-to-product-architecture-design-traceability.md`；
7. 被替代结论必须明确 Superseded，不长期堆叠补充说明；
8. 宣传、原型、Validation、Review 都不能反向成为第二套 Requirement/Product Fact；
9. 当前在 Requirements + Product Design 联合 Human Review 完成前，Internal Architecture / Technology Selection / Technical Detailed Design / Implementation WBS 继续 HOLD。
