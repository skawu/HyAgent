# HyAgent 用户态使用 Review Summary

> 状态：**PRODUCT FORM FACTOR PASS / DESKTOP-FIRST / USER-STATE REWORK ACTIVE**  
> 当前主题：把全部用户态设计、原型和宣传视频收敛到 HyAgent Desktop。

## Human 已确认的产品形态

Human 已明确否决 Web-first 方案，并指出：

> **HyAgent 应该首先是纯桌面客户端，至少正式用户入口必须是桌面客户端；Web 更适合聊天，不适合承担专业工程工作空间。**

因此当前正式产品决策为：

> **HyAgent Desktop 是唯一正式主工作入口；Chat 是桌面工作台内的辅助交互能力；Local Background Runtime 支撑持续工程工作；Team/Enterprise 可以增加共享后台服务，但不产生第二套 Web 主产品。**

正式分析与运行拓扑：`product-form-factor-and-runtime-topology.md`。

## 这项决策改变了什么

此前的 `Web Workspace + Local Runtime` 推荐已 superseded。

新的用户态产品原则是：

- Desktop Workspace，而不是 Browser Workspace；
- Project / Goal / Design / Decision / Delivery 是主工作对象；
- Chat 是右侧/辅助面板，不是产品中心；
- Project Onboarding 从本地 Folder / Repo / Toolchain / Device 开始；
- Engineering Panel 可以直接承载 Terminal / Build / Test / Device / Logs；
- 多窗口、多面板、第二屏、快捷键、系统通知、Tray、拖拽、工作区恢复属于正式产品能力空间；
- Local 模式不依赖中央 Server；
- Desktop 主窗口关闭后，已授权后台工作可由 Local Runtime 继续；
- Team/Enterprise 用户仍然以 Desktop 为正式入口，共享 Service 只提供协作、同步、身份、策略和远程执行支撑；
- Web 如后续存在，只作为 Companion，不能限制 Desktop 体验。

## 为什么仍然需要后台能力

“纯桌面客户端”描述的是**用户入口和产品工作面**，并不意味着所有运行责任都必须和 UI 进程绑定。

HyAgent 为了实现 Goal continuity、长时间 Build/Test/Agent/Device 工作、Evidence 收集、Crash Recovery 和窗口关闭后的持续执行，需要本机后台 Runtime。

Local 用户不需要中央 Server；Team/Enterprise 在真实协作需求出现时增加 Shared Service。

## 对宣传视频的影响

V2 已降级为动态方向验证，不再代表最终产品形态。

V3 必须从头按 Desktop-first 重做：

`OS 桌面启动 HyAgent Desktop → 打开本地 Project → Goal/Design 多面板工作 → Engineering Panel 执行/REWORK → 关闭窗口后台继续 → 重开恢复 → Decision → Delivery/Preview/Acceptance → Team Desktop Collaboration`

V3 在正式渲染前必须先完成高保真 Desktop Workspace 和 motion prototype，不能继续用临时宣传卡片代替真实产品演示。

详细计划：`docs/assets/marketing/hyagent-dynamic-promo-video-v3-plan.md`。

## 当前 Gate

- Product Form Factor：**PASS / DESKTOP-FIRST**；
- User Usage Architecture：**REWORK ACTIVE**；
- Desktop High-fidelity Prototype：**NEXT P0**；
- Promo Video V3：**WAIT FOR HIGH-FIDELITY DESKTOP PROTOTYPE**；
- Internal Architecture Gate：**HOLD**；
- Technology Selection：**HOLD**。

下一次 Human Review 的重点不再是“Web 还是 Desktop”，而是：

> **HyAgent Desktop 的实际工作台形态是否真的像一款专业软件工程产品，而不是一个换皮的 Agent Chat。**
