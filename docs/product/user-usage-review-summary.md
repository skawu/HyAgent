# HyAgent 用户态使用 Review Summary

> 状态：**HUMAN_DECISION**  
> 当前主题：产品形态（Web / Desktop / Local Runtime / Shared Server）

HyAgent 的用户态工作方式已经基本稳定：Human 围绕 Project / Goal / Design / Decision / Delivery 使用产品，而不是围绕 Prompt、Agent 和 Task 管理产品。

本轮动态视频 Review 暴露出一个此前没有真正关闭的 P0 问题：

> **用户还不知道 HyAgent 到底在哪里打开、是否必须安装客户端、个人使用是否需要中央服务器，以及真实源码/设备能力怎样与 Workspace 连接。**

这会直接决定后续交互原型、部署方式和内部技术架构，因此不能作为“实现细节”后置。

正式方案分析见：

`product-form-factor-and-runtime-topology.md`

负责人建议采用：

> **Web Workspace 为主要用户界面 + Local Runtime 为真实工程执行基础 + Team/Enterprise 可选 Shared Server + Desktop Shell 作为后续增强入口。**

### 为什么不是纯 Web

纯 Web 最终仍然需要本地桥接来访问源码、Build/Test、设备、IDE 和本地凭证；强依赖中央 Server 也不符合 Local Slice 0 和源码不出网要求。

### 为什么不是纯 Desktop

纯 Desktop 对工程师本地能力友好，但产品负责人、技术负责人、Reviewer 和 Acceptance 用户同样需要团队共享 Goal / Design / Decision / Delivery，最终仍需共享服务；同时会把 HyAgent 产品重心推向“工程师本机 Agent 工具”。

### 推荐形态给用户的直接体验

- Local：安装 HyAgent，本机 Runtime 启动，浏览器打开 Workspace；源码和设备留本机，不需要中央 Server；
- Team：浏览器连接共享 Workspace，工程师本机 Runtime 继续提供源码/设备能力；产品负责人可以只用浏览器；
- Enterprise：同一 Workspace + 私有 Shared Server + 企业身份/策略/隔离/审计；
- Browser 关闭后，已经授权的后台工程工作继续；重新打开后 Goal 恢复；
- Desktop Shell 后续可以提供一键启动、托盘、通知和 Deep Link，但不产生第二套 UI。

### 对宣传视频的影响

V2 只证明“动态演示方向正确”，不再作为最终视觉基线。

V3 必须明确表现：

`桌面启动 → Local Runtime Ready → 浏览器 Workspace → Browser 关闭后台继续 → Browser 重新打开恢复 → Team Browser-only Human + Engineer Local Runtime → Delivery / Acceptance`

详细计划：`docs/assets/marketing/hyagent-dynamic-promo-video-v3-plan.md`

## 当前需要 Human 判断

- A：纯 Web / 中央 Server 为主；
- B：纯桌面客户端为主；
- C：Web Workspace + Local Runtime + 可选 Shared Server。

负责人建议：**C**。

在该决策关闭前，内部 Architecture Gate 和 Technology Selection 继续 HOLD。
