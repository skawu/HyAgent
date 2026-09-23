# HyAgent 用户态使用 Gate V1

> 当前结论：**HUMAN_DECISION / PRODUCT FORM FACTOR NOT FROZEN**  
> 上游产品基线：`hyagent-product-design-v1.md`  
> 当前阻塞：Web / Desktop / Local Runtime / Shared Server 的产品边界尚未由 Human 正式确认。

---

## 1. 已通过的用户态方向

下面这些用户态原则仍然成立，不因产品形态决策重新打开：

- HyAgent 不是超级 Chat；
- Project 是长期工程环境；
- Goal 是 Human 默认工作中心；
- Human 主要负责表达目标、纠正理解、关键 Decision 和最终验收；
- 负责人持续组织 Requirement → Design → Engineering → Review / REWORK → Delivery；
- Task / Action / Execution / Evidence 默认下钻，不作为普通 Human 首页；
- Decision 稀缺且高价值；
- Delivery 先呈现真实产品结果，再呈现工程 Evidence；
- Local source 不出网场景必须可用；
- Local / Team / Enterprise 保持同一套 Goal / Design / Decision / Delivery 用户心智。

---

## 2. 新发现的 P0 缺口

V2 动态宣传视频 Review 暴露出：

> 用户虽然能够理解 HyAgent 的工作方式，但仍无法回答“这是 Web 产品还是桌面产品，我在哪里打开它，个人使用是否需要服务器，为什么需要本地 Runtime”。

这不是视觉细节问题，而是产品形态缺失。

因此之前的 `PASS CANDIDATE` 撤回。

---

## 3. 当前 Product Form-factor Decision

正式分析见：

`product-form-factor-and-runtime-topology.md`

负责人建议：

> **Web Workspace + Local Runtime + Team/Enterprise 可选 Shared Server；Desktop Shell 作为后续增强入口。**

该方案的关键含义：

- Human 主要通过浏览器使用 Home / Project / Goal / Decision / Delivery；
- 工程机器安装 Local Runtime，负责源码、Build/Test、设备、本地工具和后台长运行；
- 浏览器关闭后，已授权工程工作可以继续；
- Local 模式不依赖中央 HyAgent Server；
- Team/Enterprise 增加 Shared Server，共享必要 Project/Goal/Design/Decision/Review/Delivery 语义和 Evidence；
- Desktop Shell 可以提供桌面入口/托盘/通知，但不做第二套 UI 和产品语义。

---

## 4. Gate 条件

Usage Gate 重新进入 PASS 前必须由 Human 明确选择：

- A：纯 Web / 中央 Server 为主；
- B：纯桌面客户端为主；
- C：Web Workspace + Local Runtime + 可选 Shared Server。

推荐：C。

决策关闭后才允许：

- 更新 Product Usage Architecture 为 Accepted；
- 重做宣传视频 V3；
- 继续内部 Architecture Gate；
- 进入后续 Web/Desktop/Server 技术选型。

---

## 5. 当前状态

`HUMAN_DECISION / USER-STATE DESIGN ACTIVE / INTERNAL ARCHITECTURE HOLD / TECHNOLOGY SELECTION HOLD`
