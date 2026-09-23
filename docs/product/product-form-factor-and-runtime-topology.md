# HyAgent 产品形态与运行拓扑决策候选

> 状态：**HUMAN_DECISION / P0**  
> 上游：`hyagent-product-design-v1.md`、`user-operating-environment-and-usage-model.md`  
> 目的：明确 HyAgent 到底是 Web 产品、桌面产品还是混合产品，以及用户通过什么入口使用、哪些能力运行在本机、什么时候需要共享后台服务器。

---

## 1. 为什么这不是一个纯技术选择

“Web 还是桌面”直接决定用户如何进入 HyAgent、如何访问本地源码与设备、浏览器关闭后工程工作是否继续、团队如何共享 Goal/Design/Decision/Delivery，以及是否必须部署中央服务器。

因此它必须先作为**产品形态决策**完成，再进入内部技术架构和技术选型。

---

## 2. 从产品愿景反推的硬约束

HyAgent 已通过的产品设计要求同时满足：

- Human 可以在任何合适终端查看 Goal、Decision、Delivery 并完成验收；
- 工程师需要访问本地源码、构建环境、IDE、设备、Runtime 和凭证；
- 本地源码可以完全不出网；
- 浏览器/界面关闭后，长时间 Build/Test/Agent/Device 工作仍可以继续；
- Team/Enterprise 需要共享 Project、Goal、Design Baseline、Decision、Review、Delivery；
- 共享协作不能强制所有源码上传中央服务器；
- Local Slice 0 应该无需企业服务器就能真实使用；
- Local、Team、Enterprise 应保持同一套用户心智，而不是三套产品。

这组约束使“纯 Web SaaS”和“纯单机桌面应用”都不够完整。

---

## 3. 三种候选产品形态

### A. 纯 Web / 中央服务器型

用户通过浏览器访问统一 HyAgent Server。

优点：

- 团队协作自然；
- 多终端访问简单；
- Decision / Acceptance 远程处理方便；
- 更新集中。

根本问题：

- 浏览器不能自然、长期、可信地承担本地源码、构建工具、设备和凭证访问；
- Local source 不出网场景需要额外本地桥接，最终仍会变成混合架构；
- 没有中央服务器时产品基本不可用，不符合 Local Slice 0。

**结论：不建议作为 HyAgent 最终产品形态。**

### B. 纯桌面客户端型

所有 Workspace、状态和工程执行主要在本机桌面应用中完成。

优点：

- 本地源码/设备/IDE 集成自然；
- 离线能力强；
- 个人工程师使用直接。

根本问题：

- 产品负责人、技术负责人、Reviewer、Acceptance 人员都必须安装桌面客户端；
- 多人共享 Goal / Design / Decision / Delivery 仍需要共享服务；
- 团队/企业最终仍要补中央协作后台；
- 容易把产品重心做成“工程师本机 Agent 工具”，弱化 HyAgent 的长期 Project / Goal 工作空间定位。

**结论：不建议作为唯一主形态。**

### C. Web Workspace + Local Runtime + 可选 Shared Server

这是推荐形态。

用户体验层以 **Web Workspace** 为主；真实工程执行由安装在工程环境中的 **HyAgent Local Runtime** 承担；Local 模式的后台服务运行在本机，Team/Enterprise 再增加共享 **HyAgent Server**。

这不是传统意义上的“纯 Web SaaS”，而是：

> **Web-first presentation，local-first execution，server-optional collaboration。**

中文表述：

> **浏览器为主要工作界面，本地 Runtime 负责真实工程能力；个人模式不依赖中央服务器，团队/企业模式增加共享后台。**

**结论：推荐作为 HyAgent 正式产品形态。**

---

## 4. 推荐产品形态的用户视角

### 4.1 Local / 个人模式

用户安装一次 HyAgent。

启动后：

1. 本机启动 `HyAgent Local Host / Runtime`；
2. 自动打开浏览器中的 HyAgent Workspace；
3. 用户通过浏览器使用 Home / Project / Goal / Decision / Delivery；
4. 本地 Runtime 访问源码、Build/Test、Git、设备和本地模型；
5. 浏览器关闭后，已经授权的长运行工程工作仍可继续；
6. 重新打开 Workspace 后，从持久事实恢复当前 Goal 状态。

产品上用户感受到的是“安装 HyAgent 后在本机使用”，而不是要求用户理解本地服务器。

```mermaid
flowchart LR
    U[Human]
    B[浏览器\nHyAgent Workspace]
    H[本机 HyAgent Host\nGoal / Design / Review / Facts]
    R[Local Runtime\nAgent / Build / Test / Tool]
    E[源码 / IDE / Device / Runtime]
    X[外部 Model / Git Provider\n可选且受策略控制]

    U <--> B
    B <--> H
    H <--> R
    R <--> E
    H -.按策略.-> X
    R -.按策略.-> X
```

**Local 模式不要求中央 HyAgent Server。**

但它仍然存在一个“后台”：只是后台运行在用户本机，用于持久 Goal、Owner continuity、工程执行和恢复。

---

### 4.2 Team / 团队模式

团队增加共享 HyAgent Server。

产品负责人可以只用浏览器；需要访问本地源码/设备的工程师安装 Local Runtime。

```mermaid
flowchart TB
    PM[产品/技术负责人\nBrowser Only]
    ENG1[工程师 A\nBrowser]
    ENG2[工程师 B\nBrowser]
    S[HyAgent Team Server\nShared Project / Goal / Design / Decision / Review / Delivery]
    R1[Local Runtime A\n源码 / Build / Device]
    R2[Local Runtime B\n源码 / Build / Device]
    CI[CI / Remote Executor]

    PM <--> S
    ENG1 <--> S
    ENG2 <--> S
    S <--> R1
    S <--> R2
    S <--> CI
```

共享的是必要工程语义、Evidence 和结果，不要求把所有源码集中上传 HyAgent Server。

---

### 4.3 Enterprise / 企业模式

用户仍通过同一 Web Workspace 使用。

企业侧可以私有部署 HyAgent Server，并增加：

- 企业身份；
- 网络和项目隔离；
- 组织 Policy；
- 私有 Model Gateway；
- Remote Runtime；
- 审计和高可用。

用户心智仍是 Project / Goal / Decision / Delivery。

---

## 5. 桌面客户端还要不要做

推荐结论：**可以做，但不是独立产品语义，也不是 V1 必须拥有的第二套 UI。**

后续可以提供 `HyAgent Desktop` 作为 Web Workspace 的桌面壳，主要解决：

- 一键启动/停止 Local Runtime；
- 系统托盘；
- 本地通知；
- 文件/目录选择；
- Deep Link；
- 自动更新；
- 浏览器外更自然的窗口体验。

桌面壳内部仍使用与 Web Workspace 相同的页面和产品语义。

因此：

> **“有没有 Desktop Shell”是交付体验选择；“HyAgent 的主工作面是不是 Web Workspace”才是产品形态选择。**

---

## 6. HyAgent 是否需要后台服务器

答案需要分成“逻辑后台”和“中央服务器”两层。

### 6.1 逻辑后台：需要

HyAgent 不是页面刷新即结束的工具。

以下能力要求存在独立于浏览器页面生命周期的后台能力：

- Goal / Design Baseline 持久化；
- Owner continuity；
- 长运行 Build/Test/Agent/Device 工作；
- Evidence 收集；
- Provider / Device readback；
- Background REWORK；
- Notification；
- Browser 关闭后的继续执行；
- Crash/restart recovery。

因此即使最终采用桌面 UI，HyAgent 仍然应该有后台 Runtime，而不是把所有逻辑塞进 UI 进程。

### 6.2 中央共享服务器：Local 不需要，Team/Enterprise 需要

- **Local：** 后台运行在本机，无中央服务依赖；
- **Team：** 共享 Server 持有团队需要共享的 Project / Goal / Design / Decision / Review / Delivery 语义；
- **Enterprise：** 私有/企业级 Server 进一步承担身份、策略、审计和高可用。

因此不应把“是否需要后台”理解成 Web/桌面二选一。

真正的架构关系是：

> **UI 可以是浏览器或桌面壳；持续工程责任必须由后台 Host/Runtime 承担；共享协作才需要中央 Server。**

---

## 7. 为什么这一形态最符合 HyAgent 与普通 Agent 的差异

普通 Chat/Coding Agent 往往天然围绕一个前台 Session 工作。

HyAgent 强调：

- Project 长期存在；
- Goal 跨 Session 存在；
- 负责人责任持续存在；
- Browser 可以关掉；
- Executor 可以继续工作；
- Human 可以稍后从另一台设备打开浏览器处理 Decision 或 Acceptance；
- 本地源码与设备仍留在工程环境。

这正是 Web Workspace + Local Runtime + Shared Server 可选模式能同时表达的产品力。

---

## 8. 对宣传视频 V3 的硬约束

下一版视频必须一眼能看出产品形态，不能再画一个没有宿主环境的“悬浮 Workspace”。

必须明确演示：

1. **Local 模式：** Windows/Linux 桌面启动 HyAgent → Local Runtime ready → 浏览器打开 HyAgent Workspace；
2. 页面中持续显示 `本地模式` / `源码留在本机`；
3. Browser 内完成 Project Onboarding、Goal、Decision、Delivery；
4. Browser 关闭后，后台 Build/Test/REWORK 继续；
5. 再次打开浏览器，Goal 恢复且进度已更新；
6. **Team 模式：** 产品负责人从另一台机器只用浏览器处理 Decision/Acceptance；工程师机器的 Local Runtime 继续提供源码/设备能力；
7. 结尾明确显示三层产品形态：`Web Workspace / Local Runtime / Optional Team Server`；
8. Desktop Shell 只能作为“可选增强入口”出现，不能与 Web Workspace 形成两套不同产品。

---

## 9. Human Decision

### 决策问题

HyAgent 是否正式采用：

> **Web Workspace 为主要用户界面 + Local Runtime 为真实工程执行基础 + Team/Enterprise 可选 Shared Server + Desktop Shell 作为后续增强入口**

### 选项

- **A — 纯 Web / 中央 Server 为主**；
- **B — 纯桌面客户端为主**；
- **C — Web Workspace + Local Runtime + 可选 Shared Server（推荐）**。

### 建议

**建议 C。**

它是唯一同时满足本地源码/设备、浏览器易访问、后台长期执行、团队共享、Local 不依赖中央服务器和 Enterprise 演进的产品形态。

在该决策确认前：

- 用户态 Usage Gate 退回 `HUMAN_DECISION`；
- 宣传视频 V2 视为方向验证，不作为最终视觉基线；
- 内部技术架构继续 HOLD；
- 不进入 Web 框架、Desktop 框架、Server 技术栈等技术选型。
