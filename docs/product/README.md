# HyAgent 产品需求与产品设计

> 当前阶段：**PRODUCT REQUIREMENTS + PRODUCT DESIGN V2 HUMAN REVIEW CANDIDATE**  
> 正式产品形态：**DESKTOP-FIRST**  
> Internal Architecture：HOLD  
> Technology Selection：HOLD  
> Implementation WBS：HOLD

当前正式事实链：

`Requirement Evidence → Product Requirements → Product Design → Technical Architecture → Detailed Design → Implementation → Validation / Evidence → Acceptance`

当前上位需求与产品主基线分别为：

- [HyAgent 产品需求文档 V1](hyagent-product-requirements-v1.md)：**正式产品需求基线**；
- [HyAgent 产品设计文档 V2](hyagent-product-design-v2.md)：**当前集成产品设计主基线**；
- [需求—产品—架构—设计端到端事实追溯矩阵](requirements-to-product-architecture-design-traceability.md)：建立跨层事实对照，并明确未进入阶段的 `HOLD / TBD / CANDIDATE`。

当前不再把宣传视频、Desktop 原型、旧 V1 产品设计或历史 ADS 实现当作上位产品事实；它们只能作为 supporting、validation 或 heritage evidence。

---

## Human 当前主入口

建议按以下顺序阅读：

1. [HyAgent 产品需求文档 V1](hyagent-product-requirements-v1.md)：先判断“为什么做、谁需要、必须具备什么、什么结果算满足”；
2. [HyAgent 产品设计文档 V2](hyagent-product-design-v2.md)：再判断“这个产品应该怎样让用户工作”；
3. [端到端事实追溯矩阵](requirements-to-product-architecture-design-traceability.md)：检查每条需求如何进入产品，以及后续 Architecture / Detailed Design 必须满足什么；
4. [产品设计文档状态映射](product-design-document-map.md)：需要下钻时查看 supporting / validation / historical 文档的事实地位。

当前联合 Review 的重点不是逐项确认 UI，而是判断：

> HyAgent 是否真的解决“现有 Agent 只完成局部任务，而完整工程 Goal 的持续责任仍由 Human 承担”的问题；以及 Desktop-first、Project/Goal、Owner、Design、Engineering、Decision、Delivery 这套产品是否完整满足需求基线。

---

## 当前产品定义

> **HyAgent Desktop 是一个持续对完整软件工程 Goal 负责的智能工程工作台。**

稳定主闭环：

`Human Goal → Current Understanding → Design Baseline → Engineering Solution → Work / Execution → Validation / Evidence → Owner Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

产品价值可以简洁表达为：

> **普通 Agent 完成一次任务；HyAgent 持续对工程结果负责。**

这句话只有在 PRD 与 V2 的完整产品闭环中真实成立时才有效。

---

## 正式产品形态

### Local

`HyAgent Desktop + Local Background Runtime + Local Source / Build / Test / Device / Toolchain`

- 不依赖中央 HyAgent Server；
- source / secret / device data 可以留本机；
- Desktop 主窗口关闭后，已授权后台工作可以继续；
- 再次打开恢复 Project / Goal / Design / Evidence / Workspace。

### Team / Enterprise

正式用户入口仍是 HyAgent Desktop。

Optional Shared Service 只扩展共享 Project / Goal / Design / Decision / Review / Delivery / Evidence metadata、Identity、Policy、Audit 和 Remote Execution；不能要求所有源码中心化，也不能形成第二套 Web 产品。

Web 当前不是主产品入口。

---

## 产品工作模型

用户主心智统一为：

`Project → Goal → Design → Engineering → Decision → Delivery`

主要工作面：

`Home → Project → Goal → Requirement & Design → Engineering → Decision → Delivery & Acceptance`

贯穿的 Desktop-native 能力包括：Assistant / Chat、Project Facts、Skills / Evidence、Terminal / Build / Test / Device / Logs、Background Tasks、Split / Dock / Detach、Multi-window / Multi-monitor、Workspace Restore。

Chat 是辅助交互能力，不是产品主页、事实库或状态源。

---

## 当前 supporting 文档

### Desktop / 使用方式

- [产品形态与运行拓扑](product-form-factor-and-runtime-topology.md)
- [HyAgent Desktop 产品设计 V1](hyagent-desktop-product-design-v1.md)
- [Desktop Workbench V2](hyagent-desktop-workbench-v2.md)
- [用户态产品架构](product-usage-architecture.md)
- [Workspace 页面蓝图](workspace-page-blueprint-v1.md)
- [Project Onboarding](project-onboarding-user-experience.md)

### Requirement / Owner / Delivery

- [Requirement Understanding & Design Synthesis](requirement-understanding-and-design-synthesis.md)
- [Requirement Evidence & Design Baseline](requirement-evidence-and-design-baseline.md)
- [Requirement & Design Workspace](requirement-and-design-workspace.md)
- [HyAgent Owner Capability](hyagent-owner-capability.md)
- [Goal Delivery Lifecycle](goal-delivery-lifecycle.md)
- [Delivery & Human Acceptance](delivery-and-human-acceptance.md)

### Professional Capability

- [Domain Solution Model](domain-solution-model.md)
- [Product Slices & Business Metrics](product-slices-and-business-metrics.md)

### ADS Heritage

- [ADS Heritage and HyAgent Absorption](ads-heritage-and-hyagent-absorption.md)
- [ADS Core Object Semantic Mapping](ads-core-object-semantic-mapping.md)

---

## Reference Case / Validation

- [Huayan Feature Goal Desktop Walkthrough](reference-case-huayan-desktop-walkthrough-v1.md)
- [HyRemoteView Diagnosis Goal Desktop Walkthrough](reference-case-hyremoteview-desktop-walkthrough-v1.md)

Reference Case、原型和宣传视频用于验证/表达设计，不拥有产品定义权。

---

## 历史主基线

[HyAgent 产品设计文档 V1](hyagent-product-design-v1.md) 当前状态：

`SUPERSEDED_BY_PRODUCT_DESIGN_V2`

旧 `business-functional-design.md` 继续保持历史退役状态。

---

## 当前 Gate 纪律

在 Product Requirements V1 与 Product Design V2 完成联合 Human Review 前：

- Internal Architecture Gate：HOLD；
- Technology Selection：HOLD；
- Technical Detailed Design：HOLD；
- Implementation WBS：HOLD；
- 不从 ADS 历史实现反推需求或产品；
- 不从宣传视频反推产品；
- 不从 Desktop/Web 技术框架反推产品；
- 新 Human 输入先成为 Requirement Evidence，再做跨层 Impact Reconciliation。
