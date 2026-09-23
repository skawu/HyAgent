# HyAgent Desktop Usage Gate V1

> 状态：ACTIVE / P0  
> 目的：在内部技术架构重新启动之前，先证明 Desktop-first 产品形态本身成立。

---

## 1. Gate 范围

本 Gate 只回答：

> **HyAgent Desktop 是否已经被设计成一套真实可用的软件工程工作产品，而不是桌面版 Chat / Dashboard / IDE 模仿品？**

内部服务拆分、数据库、IPC、前端框架、Agent SDK、Server 技术栈不在本 Gate 范围。

---

## 2. 必须通过的 10 项

### G1 · Desktop Identity

用户第一眼明确知道这是桌面应用，并能看到长期 Project / Goal / Background 工作状态。

### G2 · Workbench over Chat

Main Workbench 属于 Goal / Design / Engineering / Delivery；Chat 只在辅助区域。

### G3 · Local Project Integration

用户可以自然打开/拖入本地项目，并看到 Toolchain / Build / Device / Security Boundary 的自动发现。

### G4 · Requirement → Design

新 Goal 不直接变 Task；Human 原始需求、Current Understanding、Design Baseline 可见。

### G5 · Engineering Continuity

Build/Test/Agent/Device 工作可以在 Bottom Panel / Background 中连续执行；普通 REWORK 不打断 Human。

### G6 · High-value Decision

Decision Center 只出现真正改变产品、Scope、Compatibility、Risk 或 Acceptance 的选择，并提供 Preview/Evidence。

### G7 · Real Delivery

Human 首先看到真实产品/设备/运行结果，然后才看到工程摘要和 Evidence。

### G8 · Background Continuity

关闭主窗口后，已授权工作可继续；重开后恢复 Goal / Facts / Layout，不依赖聊天总结。

### G9 · Desktop-native Productivity

多窗口、多显示器、拖拽、Command Palette、系统通知、Tray、External IDE / Device 等至少有一条真实主路径证明价值。

### G10 · Local / Team Consistency

Local 不依赖中央 Server；Team/Enterprise 可以增加 Shared Service，但正式用户入口仍是 Desktop，Project/Goal/Acceptance 心智不改变。

---

## 3. 当前状态

| Gate | 当前 | 已有证据 |
| --- | --- | --- |
| G1 Desktop Identity | PASS CANDIDATE | 原生 Desktop shell、Local Runtime 状态、Activity Rail、Workbench |
| G2 Workbench over Chat | PASS CANDIDATE | Chat 固定在 Context/Assistant；主区域属于 Goal/Design/Engineering/Delivery |
| G3 Local Project Integration | PASS CANDIDATE | Desktop Onboarding + local Qt/CMake/Ninja/Device discovery |
| G4 Requirement → Design | PASS CANDIDATE | Human 原始需求 → Current Understanding → Design Baseline Motion |
| G5 Engineering Continuity | PASS CANDIDATE | Build FAIL → Owner REWORK → Build/Test PASS，未打断 Human |
| G6 High-value Decision | PASS CANDIDATE | Schema compatibility Decision + Design/Acceptance Context |
| G7 Real Delivery | PASS CANDIDATE / Preview 真实性待加强 | Delivery 先显示 Target Product Preview，再显示 Engineering Evidence |
| G8 Background Continuity | PASS CANDIDATE | Close Window → Background Continue → Notification → Restore 已进入 Motion |
| G9 Desktop-native Productivity | REWORK | Multi-window/双屏已有视觉，但尚未进入连续 Motion |
| G10 Local / Team Consistency | REWORK | Local 已验证；Team Desktop 协作尚未进入 Reference Motion |

综合：**REWORK**。

---

## 4. 进入 Human Desktop Review 前剩余 P0

1. Multi-window / multi-monitor 连续 Motion；
2. Team Desktop Reference Motion；
3. Huayan Delivery 使用更真实的 Designer 高保真 Preview；
4. HyRemoteView Bug/Diagnosis 完整 Desktop walkthrough；
5. 把 Main Workbench 从“卡片页面”进一步收敛为 Desktop Split / Dock / Tab 工作方式；
6. 重新检查 1920×1080 下的信息密度和层级；
7. 宣传视频 V3 只能在本 Gate 达到 PASS CANDIDATE 后制作。

---

## 5. 当前已经不再阻塞的问题

- Desktop 还是 Web：已由 Human 决策为 Desktop-first；
- Onboarding：已有高保真工作面；
- Decision：已有高保真工作面；
- Background Continuity：已有真实 Motion；
- ordinary REWORK：Motion 已证明不会错误打断 Human；
- Delivery：产品方向成立，但 Preview 真实性仍需增强。

---

## 6. 架构阶段关系

在 Desktop Usage Gate PASS 前：

- Internal Architecture Gate：HOLD；
- Technology Selection：HOLD；
- Implementation WBS：HOLD；
- Promo Video V3 final render：HOLD。

可以继续做：

- Desktop prototype rework；
- Motion prototype；
- user/reference walkthrough；
- product semantics rework；
- target-product preview refinement。
