# HyAgent 产品设计文档

> 当前阶段：**PRODUCT DESIGN V2 HUMAN REVIEW CANDIDATE**  
> 正式产品形态：**DESKTOP-FIRST**  
> Internal Architecture：HOLD  
> Technology Selection：HOLD  
> Implementation WBS：HOLD

当前唯一集成产品设计主基线：

- [HyAgent 产品设计文档 V2](hyagent-product-design-v2.md)

V2 是 Desktop-first 决策后的系统性产品设计，已经把原 V1、Desktop 用户态、Workbench、Requirement & Design、Owner Capability、Engineering、Decision、Delivery、Project Intelligence、Domain / Skill、Local / Team / Enterprise 和真实 Reference Case 重新综合成一套产品。

当前不再把宣传视频或 Desktop 原型当作产品设计主线；它们只作为 V2 的表达和验证证据。

---

## Human 当前主入口

1. [HyAgent 产品设计文档 V2](hyagent-product-design-v2.md)：**完整、系统、详细产品设计主文档**；
2. [Desktop Usage Review Summary](desktop-usage-review-summary.md)：快速理解 Desktop-first 使用方式；
3. [产品设计文档状态映射](product-design-document-map.md)：说明 V2、V1、专项文档、Reference Case 和宣传资产的事实地位。

Human Review 的重点不是逐项确认 UI，而是判断：

> HyAgent 是否应该成为一个以 Desktop 为正式入口、以 Project 为长期环境、以 Goal 为工作中心、由 Owner 持续组织 Design / Engineering / Review / REWORK / Delivery，并最终由 Human 验收真实结果的软件工程工作台。

---

## 当前产品定义

> **HyAgent Desktop 是一个持续对完整软件工程 Goal 负责的智能工程工作台。**

稳定主闭环：

`Human Goal → Current Understanding → Design Baseline → Engineering Solution → Work / Execution → Validation / Evidence → Owner Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

品牌层可以概括为：

> **普通 Agent 完成一次任务；HyAgent 持续对工程结果负责。**

这不是宣传层独立定义，而是 V2 产品闭环必须真实成立的结果。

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

## V2 产品工作面

V2 统一为：

`Home → Project → Goal → Requirement & Design → Engineering → Decision → Delivery & Acceptance`

同时由以下 Desktop-native 能力贯穿：

- Assistant / Chat；
- Project Facts；
- Skills / Evidence；
- Terminal / Build / Test / Device / Logs；
- Background Tasks；
- Split / Dock / Detach；
- Multi-window / Multi-monitor；
- Workspace Restore。

Chat 是辅助交互能力，不是产品主页、事实库和工作状态源。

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

## Reference Case

- [Huayan Feature Goal Desktop Walkthrough](reference-case-huayan-desktop-walkthrough-v1.md)
- [HyRemoteView Diagnosis Goal Desktop Walkthrough](reference-case-hyremoteview-desktop-walkthrough-v1.md)

Reference Case 用于验证设计，不拥有产品定义权。

---

## 历史主基线

[HyAgent 产品设计文档 V1](hyagent-product-design-v1.md) 当前状态为：

`SUPERSEDED_BY_PRODUCT_DESIGN_V2`

V1 中有效内容已经吸收入 V2；V1 保留作为历史设计证据，不再作为 Desktop-first 之后的完整 Current Product Design。

---

## 当前 Gate 纪律

在 Human 对 Product Design V2 完成正式 Review 前：

- Internal Architecture Gate：HOLD；
- Technology Selection：HOLD；
- Implementation WBS：HOLD；
- 不从 ADS 历史实现反推产品；
- 不从宣传视频反推产品；
- 不从某个 Desktop / Web 技术框架反推产品；
- 新 Human 输入必须先回到 V2 做 Impact Reconciliation。
