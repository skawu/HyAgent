# HyAgent Desktop Usage Gate V1

> 状态：**PASS CANDIDATE / READY FOR HUMAN DESKTOP USAGE REVIEW**  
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
Decision 只出现真正改变产品、Scope、Compatibility、Risk 或 Acceptance 的选择，并提供 Preview/Evidence。

### G7 · Real Delivery
Human 首先看到真实产品/设备/运行结果，然后才看到工程摘要和 Evidence。

### G8 · Background Continuity
关闭主窗口后，已授权工作可继续；重开后恢复 Goal / Facts / Layout，不依赖聊天总结。

### G9 · Desktop-native Productivity
多窗口、多显示器、拖拽、Dock/Split/Detach、系统通知、Tray、External IDE / Device 等形成真实专业工作路径。

### G10 · Local / Team Consistency
Local 不依赖中央 Server；Team/Enterprise 可以增加 Shared Service，但正式用户入口仍是 Desktop，Project/Goal/Acceptance 心智不改变。

---

## 3. Gate 结果

| Gate | 结论 | 当前证据 |
| --- | --- | --- |
| G1 Desktop Identity | PASS CANDIDATE | 原生 Desktop shell、Project/Goal Context、Local Runtime、Background 状态 |
| G2 Workbench over Chat | PASS CANDIDATE | Workbench V2；Chat/Assistant 辅助化 |
| G3 Local Project Integration | PASS CANDIDATE | 本地目录/拖拽、Repo/Qt/CMake/Ninja/IDE/Device discovery、安全边界 |
| G4 Requirement → Design | PASS CANDIDATE | Human Intent → Current Understanding → Design Baseline，不直接跳 Task |
| G5 Engineering Continuity | PASS CANDIDATE | Build FAIL → Owner REWORK → Build/Test PASS |
| G6 High-value Decision | PASS CANDIDATE | Schema Compatibility Decision + Design/Preview/Evidence/Recommendation |
| G7 Real Delivery | PASS CANDIDATE | Huayan Designer Target Preview / Device/Runtime Result-first Delivery |
| G8 Background Continuity | PASS CANDIDATE | Close → Background Continue → Notification → Restore |
| G9 Desktop-native Productivity | PASS CANDIDATE | Split/Dock/Detach、Second Window / Monitor、Bottom Panel、Tray |
| G10 Local / Team Consistency | PASS CANDIDATE | 双 Desktop + Local Runtime + Optional Shared Service；源码/设备可留本机 |

综合：**PASS CANDIDATE**。

这里的 `PASS CANDIDATE` 只表示已经具备提交 Human 审查的完整度，不引入新的顶层治理 Gate。Human 正式结论仍然是：`PASS / REWORK / HUMAN_DECISION`。

---

## 4. P0 验证证据

### 4.1 Desktop Workbench V2

已从 V1 的大 Card / Dashboard 心智收敛为：

- Workbench Tab Strip；
- Context Navigator；
- Main Document / Work Surface；
- Inspector；
- Split / Dock；
- Bottom Engineering Panel；
- Detached Preview；
- Secondary Window。

正式设计：`hyagent-desktop-workbench-v2.md`。

### 4.2 Huayan Feature Reference Case

正式 walkthrough：`reference-case-huayan-desktop-walkthrough-v1.md`。

验证：

`Project → Goal → Understanding → Design → Engineering REWORK → Human Decision → Target Preview → Human Acceptance`

### 4.3 HyRemoteView Diagnosis Reference Case

正式 walkthrough：`reference-case-hyremoteview-desktop-walkthrough-v1.md`。

验证：

`Symptom → Evidence → Hypothesis → Experiment → Rule-out/Fix → Long-run → Delivery → Human Acceptance`

### 4.4 Background / Multi-window / Team

Motion 已覆盖：

- 主窗口关闭后后台继续；
- 重新打开恢复 Goal / Facts / Layout；
- Preview Detach 到独立窗口 / 第二显示器；
- Team 正式入口仍是 Desktop；
- Optional Shared Service 不改变用户心智。

---

## 5. Human Review 输入

Human 不需要逐项审查全部静态资产。

正式 Review 使用：

1. `hyagent-desktop-usage-review-summary-v1.md`；
2. `hyagent-desktop-promo-video-v3.md` 对应的动态中文产品演示候选片。

视频必须：

- 使用正式 Desktop 产品工作面；
- 动态展示真实操作与状态变化；
- 明确是目标产品形态 / 产品设计演示；
- 不夸张宣传；
- 不发明宣传专用 UI。

---

## 6. P1 继续项

以下可以继续提高产品品质，但不重新打开 Desktop-first 核心方向：

- HyAgent 专属视觉语言 / icon；
- panel resize / docking 微交互；
- Command Palette / Keyboard-first；
- Accessibility；
- Open in IDE 深化；
- Enterprise identity / policy UX；
- Team presence / conflict UX；
- 更多 Target Product Preview；
- 大型多仓 / 多设备 Onboarding；
- Notification / quiet mode。

---

## 7. 阶段关系

在 Human 对 Desktop Usage 正式 PASS 前：

- Internal Architecture Gate：HOLD；
- Technology Selection：HOLD；
- Implementation WBS：HOLD。

当前 P0 状态：

> **READY FOR HUMAN DESKTOP USAGE REVIEW**。
