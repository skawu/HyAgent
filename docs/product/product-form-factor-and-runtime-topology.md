# HyAgent 产品形态与运行拓扑

> 状态：**PRODUCT DECISION ACCEPTED / DESKTOP-FIRST**  
> 上游：`hyagent-product-design-v1.md`、`user-operating-environment-and-usage-model.md`  
> Human 决策：HyAgent 的正式用户入口采用**桌面客户端**。Web 不作为主工作空间；Chat 可以是产品内的一种交互方式，但不能定义产品形态。  
> 目的：明确用户从哪里进入 HyAgent、桌面客户端承担什么、本地后台怎样存在、什么时候需要共享服务，以及这一形态怎样体现 HyAgent 与普通 Agent 的差异。

---

## 1. 决策结论

HyAgent 的正式产品形态确定为：

> **Desktop-first Engineering Workspace + Local Background Runtime + Team/Enterprise Optional Shared Service。**

中文表述：

> **HyAgent 首先是一个原生桌面软件工程工作台。用户通过桌面客户端进入产品；本机后台 Runtime 承担持续工程执行和恢复；个人模式不依赖中央服务器；团队/企业模式按协作需要增加共享后台服务。**

这不是“把 Web 页面套进一个桌面壳”。

桌面客户端本身是正式产品体验，需要充分利用桌面环境对专业工程工作的优势：多窗口、多面板、文件系统、拖拽、快捷键、系统通知、终端、IDE/编辑器、设备、本地凭证、后台任务、离线能力、窗口恢复和本地性能优化。

Web 后续可以作为轻量补充入口，例如远程通知、简化 Decision、Chat 或只读查看，但不进入当前主产品基线，也不能反向限制桌面体验。

---

## 2. 为什么桌面形态更符合 HyAgent 产品愿景

HyAgent 面向的是持续的软件工程工作，不是一次聊天。

Human 和工程师真实工作通常同时涉及：

- 本地源码和多个 Repository；
- 设计文档和工程文件；
- IDE / 编辑器；
- Build / Test；
- Terminal；
- Git / Provider；
- Runtime / Device；
- 日志、截图、视频、诊断工具；
- 多个 Goal / Decision / Review / Delivery；
- 长时间后台执行；
- 本地敏感数据和凭证。

这些工作天然需要一个稳定、长期、可恢复、深度连接本机工程环境的工作台。

浏览器更适合轻交互和跨终端访问，但不应该成为 HyAgent 专业工程工作体验的上限。

因此产品原则确定为：

> **Chat 是交互能力；Desktop Workspace 才是工作环境。**

---

## 3. 用户看到的产品是什么

用户安装并打开的是 **HyAgent Desktop**。

主窗口不是空白聊天框，而是一个软件工程 Workspace。

```text
┌────────────────────────────────────────────────────────────────────────────┐
│ HyAgent Desktop                                              项目 / 状态   │
├───────────────┬───────────────────────────────────────┬────────────────────┤
│ Project       │ 当前主工作区                           │ Context / Assistant│
│               │                                       │                    │
│ Home          │ Goal / Design / Decision / Delivery   │ Chat / Explain     │
│ Goals         │                                       │ Selected Facts     │
│ Decisions     │ 可切换到：                             │ Skills / Evidence  │
│ Delivery      │ - Design                               │                    │
│ Engineering   │ - Engineering Progress                │                    │
│               │ - Review                              │                    │
├───────────────┴───────────────────────────────────────┴────────────────────┤
│ Terminal / Build / Test / Device / Logs / Background Tasks                │
└────────────────────────────────────────────────────────────────────────────┘
```

这是产品心智示意，不锁定最终视觉布局。

关键点：

- Project / Goal 是工作对象；
- Chat 是右侧/辅助交互能力，不是整个产品；
- 本地工程能力可以成为底部/下钻工作面；
- Human 默认看产品场景和 Delivery；
- 工程师可以无缝下钻源码、终端、Build、Test、Device 和 Evidence。

---

## 4. Desktop 能提供 Web 难以替代的产品能力

### 4.1 原生项目工作区

- 直接打开/切换本地 Project；
- 原生文件/目录选择；
- 多 Repository 管理；
- 工作区恢复；
- 拖拽文件、截图、日志、工程产物进入 Goal；
- 文件变化和项目状态实时感知。

### 4.2 专业多窗口与多面板工作方式

- Goal 与 Design 并排；
- Design 与真实产品 Preview 并排；
- Change / Diff / Evidence 并排；
- Terminal / Build / Test / Device dock；
- Secondary Window / Multi-monitor；
- 用户保存自己的 Workspace Layout。

### 4.3 系统级工作流

- 全局快捷键；
- Command Palette；
- 系统通知；
- Tray / Background status；
- Deep Link 到 Project / Goal / Decision / Evidence；
- 文件关联；
- 本地剪贴板和拖拽；
- Native credential / secret storage。

### 4.4 本地工程与设备

- 本地 Build/Test；
- IDE / Editor integration；
- Toolchain discovery；
- Device / Serial / USB / Network target；
- Runtime / log access；
- Local model；
- 源码禁止出网时仍完整工作。

这些能力不是“附加插件”，而是 HyAgent 作为专业软件工程产品的核心体验空间。

---

## 5. Desktop UI 与后台 Runtime 必须分离

采用桌面客户端不意味着所有逻辑都塞进一个 UI 进程。

HyAgent 仍然需要**独立于前台窗口生命周期的本机后台能力**。

### 5.1 Local Background Runtime 负责

- Goal / Design Baseline / Project Facts 持久化；
- Owner continuity；
- 长时间 Agent / Build / Test / Device 工作；
- Evidence 收集；
- Tool / Provider / Device readback；
- Background REWORK；
- Project monitoring；
- crash/restart recovery；
- 系统通知；
- 关闭主窗口后的已授权后台执行。

### 5.2 用户不需要理解“本机服务器”

从产品体验上，用户只安装和启动 HyAgent Desktop。

Desktop 与 Local Runtime 可以由同一安装包交付，并由产品自动管理生命周期。

技术上可以是单进程、多进程、daemon/service 或其他形态；本阶段不冻结技术实现。

稳定产品语义只有：

> **前台工作台可以关闭或重启，但已经授权的长期工程责任和可恢复事实不能随窗口一起消失。**

---

## 6. Local / 个人模式

个人模式的完整产品只需要本机安装 HyAgent。

```mermaid
flowchart LR
    U[Human]
    D[HyAgent Desktop\nProject / Goal / Design / Decision / Delivery]
    R[Local Background Runtime\nOwner / Agent / Build / Test / Tool]
    E[Local Engineering Environment\nSource / IDE / Device / Runtime]
    X[External Model / Git Provider\nOptional, Policy Controlled]

    U <--> D
    D <--> R
    R <--> E
    R -.按策略.-> X
```

Local 模式：

- 不要求中央 HyAgent Server；
- Project / Goal 可以完全存在本机；
- 源码和设备可以完全留在本机；
- 外部模型与 Provider 都是可选连接；
- Desktop 关闭后，按用户设置和任务 Authority，后台 Runtime 可以继续；
- 再次打开 Desktop 后恢复 Project / Goal / Background Task 状态。

---

## 7. Team / 团队模式

团队模式仍然以 **HyAgent Desktop** 为每个正式用户的主要入口。

不同角色可以看到不同默认工作面，但不引入一套“Web 产品”和一套“Desktop 产品”。

```mermaid
flowchart TB
    D1[产品/技术负责人\nHyAgent Desktop]
    D2[工程师 A\nHyAgent Desktop]
    D3[工程师 B\nHyAgent Desktop]

    S[Optional Team Service\nShared Project / Goal / Design / Decision / Review / Delivery]

    R2[Local Runtime A\nSource / Build / Device]
    R3[Local Runtime B\nSource / Build / Device]
    CI[CI / Remote Executor]

    D1 <--> S
    D2 <--> S
    D3 <--> S
    D2 <--> R2
    D3 <--> R3
    S <--> R2
    S <--> R3
    S <--> CI
```

共享后台主要解决：

- 多人共享 Project / Goal / Design Baseline；
- Decision / Review / Delivery 同步；
- 远程 Executor 协调；
- Evidence metadata / provenance；
- Notification；
- 权限和审计。

它不要求把所有源码、Build 环境或设备统一上传中央服务器。

---

## 8. Enterprise / 企业模式

企业模式仍然使用同一个 Desktop 产品心智。

增加的主要是后台能力：

- 企业 Identity；
- Organization Policy；
- Project isolation；
- 私有 Model / Gateway；
- Remote Runtime / Worker；
- 集中审计；
- 高可用；
- 网络区域和数据边界；
- 组织级 Skill / Experience 管理。

Enterprise 不创建第二套用户产品。

---

## 9. Web 在 HyAgent 中的正确位置

当前正式产品基线不把 Web 作为主 Workspace。

未来如果真实使用证明有价值，可以增加轻量 Web Companion，限定在适合 Web 的场景，例如：

- Chat；
- Notification；
- 远程只读 Goal 概览；
- 简单 Decision；
- 简单 Acceptance；
- 组织级 Dashboard。

但它必须满足：

- 不成为专业工作入口；
- 不要求核心桌面体验迁就浏览器限制；
- 不形成第二套 Goal / Design / Decision / Delivery 语义；
- 不作为 Slice 0 前提。

因此当前产品基线可以概括为：

> **Desktop is the product. Web may become a companion.**

---

## 10. HyAgent 是否需要后台服务器

答案仍然分两层。

### 10.1 本地后台：需要

只要 HyAgent 要做到：

- 长任务持续；
- Owner continuity；
- UI 关闭后继续；
- Evidence 持久化；
- Device / Build / Agent 后台执行；
- crash recovery；

就需要独立于 Desktop UI 生命周期的 Local Runtime。

### 10.2 中央共享 Server：个人不需要，团队/企业按需需要

- **Local：不需要中央 Server；**
- **Team：需要共享语义/协作时引入 Team Service；**
- **Enterprise：通常需要私有 Shared Service / Control Plane。**

所以“纯桌面客户端”在**用户入口和产品工作面**上成立；并不意味着系统内部永远不能有本地后台或共享服务。

---

## 11. 对产品设计的直接影响

从本决策生效起：

1. `Engineering Workspace` 正式改为 **HyAgent Desktop Workspace**；
2. `Home / Project / Goal / Decision / Delivery / Engineering Drill-down` 都设计成桌面工作台内的一级工作面；
3. Chat 降为辅助面板/交互方式；
4. Project Onboarding 优先从本地 Folder / Repo / Device / Toolchain 开始；
5. Engineering Drill-down 可以直接集成 Terminal / Build / Test / Device / Logs；
6. Delivery 可以并排展示目标产品、真实 Preview、Evidence 和验收项；
7. Workspace Layout、Keyboard、Multi-window、Native Notification 进入产品能力；
8. Local Runtime 不再是“Web 后面的桥接器”，而是 Desktop 产品的工程执行和连续性底座；
9. Team/Enterprise Shared Service 是协作扩展，不是个人使用前提；
10. 浏览器不进入 Slice 0 产品主路径。

---

## 12. 对视频 V3 的硬约束

V3 必须完全按 Desktop-first 产品形态重做，不再出现“浏览器是主工作空间”的叙事。

至少演示：

1. Windows/Linux 桌面直接启动 **HyAgent Desktop**；
2. 进入原生 Home，而不是打开浏览器；
3. 拖入/打开本地 Project；
4. Goal Workspace 中自然语言输入只是工作台的一部分；
5. Design、Project Files、Engineering Progress 可以多面板联动；
6. Build/Test/REWORK 在底部工程面板和后台任务中心动态推进；
7. 关闭主窗口后，Tray/Background Runtime 继续已授权工作；
8. 重新打开 Desktop，Goal 状态完整恢复；
9. Decision Center 只出现真正高影响 Decision；
10. Delivery 中真实产品 Preview / Device / Evidence 与验收项并排；
11. Team 模式展示另一名用户也使用 Desktop，Shared Service 只作为后台协作支撑；
12. 结尾明确：`Desktop Workspace / Local Runtime / Optional Shared Service`。

---

## 13. 当前 Gate

本轮 Human 已明确否决 Web-first 方案，并确定桌面客户端是正式用户入口。

因此：

- Product Form Factor：**PASS / DESKTOP-FIRST**；
- User-state Design：继续 REWORK，使全部 Workspace / Journey / Video 与 Desktop-first 一致；
- Internal Architecture：继续 HOLD，直到桌面用户态高保真原型和使用路径稳定；
- Technology Selection：HOLD；
- Web framework / Desktop framework / IPC / Local Service 技术均暂不选择。
