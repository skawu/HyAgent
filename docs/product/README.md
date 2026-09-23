# HyAgent 产品设计文档

> 当前阶段：**DESKTOP USAGE HUMAN REVIEW CANDIDATE**  
> Product Design Gate：PASS WITH P1 CONTINUATION  
> Product Form：DESKTOP-FIRST / PASS CANDIDATE  
> Internal Architecture：HOLD  
> Technology Selection：HOLD

HyAgent 产品设计的唯一上位产品事实仍为：

- [HyAgent 产品设计文档 V1](hyagent-product-design-v1.md)

当前 Human Review 的主线不是内部技术架构，而是确认：**HyAgent 最终用户是否应该以 Desktop-first 的方式工作。**

---

## Human 当前审查入口

### 1. Desktop Usage Review Summary

[HyAgent Desktop Usage Review Summary V1](hyagent-desktop-usage-review-summary-v1.md)

用于快速回答：

- HyAgent 到底是什么形态；
- 用户打开什么；
- Local 是否需要服务器；
- Team/Enterprise 如何演进；
- Human 日常怎么用；
- 与普通 Chat/Coding Agent 的差异；
- 当前已验证和仍未实现的边界。

### 2. Desktop 产品宣传 / 演示视频 V3

[HyAgent Desktop 产品宣传 / 演示视频 V3](hyagent-desktop-promo-video-v3.md)

这是动态产品演示的正式内容基线。视频只能使用通过 Desktop Usage Gate 的真实产品原型，不允许另造宣传 UI 或夸张宣传。

### 3. Desktop Usage Gate

[HyAgent Desktop Usage Gate V1](desktop-usage-gate-v1.md)

当前：`PASS CANDIDATE / READY FOR HUMAN DESKTOP USAGE REVIEW`。

---

## 当前产品形态

> **HyAgent Desktop 是面向真实软件工程的智能工作台：Project 是长期环境，Goal 是工作中心，Design 保持目标一致，Engineering 连接真实工程环境，Chat 只是辅助交互，Delivery 回到真实产品验收。**

### Local

`HyAgent Desktop + Local Background Runtime + Source / Build / Test / Device / IDE / Model / Provider`

Local **不依赖中央 HyAgent Server**。

### Team / Enterprise

正式入口仍是 `HyAgent Desktop`。

可以增加 Shared Service，用于共享 Project / Goal / Design / Decision / Review / Delivery / Evidence metadata、身份、策略、审计或远程执行；源码、设备和原始 Evidence 仍可以按策略留在各工程师 Local Runtime。

Web 不作为当前正式产品入口。

---

## Desktop 产品设计主文档

- [HyAgent Desktop 产品设计 V1](hyagent-desktop-product-design-v1.md)
- [HyAgent Desktop Workbench 交互模型 V2](hyagent-desktop-workbench-v2.md)
- [Workspace 页面蓝图](workspace-page-blueprint-v1.md)
- [Desktop Motion Prototype](hyagent-desktop-motion-prototype-v1.md)
- [Desktop 高保真原型 Review](hyagent-desktop-prototype-review-v1.md)
- [产品形态与 Runtime Topology](product-form-factor-and-runtime-topology.md)

---

## Reference Case

### Huayan Feature Goal

[Huayan Feature Goal Desktop Walkthrough](reference-case-huayan-desktop-walkthrough-v1.md)

验证：

`Goal → Understanding → Design → Engineering REWORK → Human Decision → Designer Preview → Human Acceptance`

### HyRemoteView Diagnosis Goal

[HyRemoteView Diagnosis Goal Desktop Walkthrough](reference-case-hyremoteview-desktop-walkthrough-v1.md)

验证：

`Symptom → Evidence → Hypothesis → Experiment → Rule-out / Fix → Long-run → Delivery → Human Acceptance`

两个场景都没有发现必须回退 Web-first、Chat-first 或 Human-as-dispatcher 的证据。

---

## 产品原型资产

当前 Desktop 原型索引：

- [`docs/assets/prototype/desktop/README.md`](../assets/prototype/desktop/README.md)

Current Candidate 重点包括：

- Desktop Home；
- Project Onboarding；
- Goal / Design Workbench V2；
- Engineering / REWORK / Evidence；
- Human Decision；
- Delivery / Acceptance；
- Background Continuity；
- Multi-window / Multi-monitor；
- HyRemoteView Diagnosis；
- Huayan Target Product Preview；
- Desktop Motion。

---

## 产品设计源文档 / 专项展开

以下文件继续作为产品主文档的来源或专项展开，不得形成第二套产品定义：

- `product-overview.md`
- `business-functional-design.md`
- `requirement-understanding-and-design-synthesis.md`
- `requirement-evidence-and-design-baseline.md`
- `business-operating-model.md`
- `business-rules-and-acceptance.md`
- `business-capability-and-object-model.md`
- `goal-delivery-lifecycle.md`
- `user-scenarios-and-workflows.md`
- `business-glossary.md`
- `user-and-responsibility-model.md`
- `domain-solution-model.md`
- `delivery-and-human-acceptance.md`
- `product-slices-and-business-metrics.md`
- `ads-heritage-and-hyagent-absorption.md`
- `ads-core-object-semantic-mapping.md`
- `design-writing-standard.md`
- `design-quality-gate.md`

---

## 当前 Gate 纪律

在 Human 对 Desktop Usage 正式 PASS 以前：

- 不恢复 Internal Architecture Gate；
- 不做 Technology Selection；
- 不创建 Implementation WBS；
- 不因为已有 ADS 历史实现就提前决定技术架构；
- 不因为宣传视频需要而发明产品功能。

Human PASS 后，内部架构必须从已经确认的 Desktop 用户态反推，而不是要求用户适应内部架构。