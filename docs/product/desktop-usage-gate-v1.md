# HyAgent Desktop Usage Gate V1

> 状态：**PASS CANDIDATE / READY FOR HUMAN DESKTOP USAGE REVIEW**  
> 目的：在内部技术架构重新启动之前，先证明 Desktop-first 产品形态本身成立。

---

## 1. Gate 范围

本 Gate 只回答：

> **HyAgent Desktop 是否已经被设计成一套真实可用的软件工程工作产品，而不是桌面版 Chat / Dashboard / IDE 模仿品？**

内部服务拆分、数据库、IPC、前端框架、Agent SDK、Server 技术栈不在本 Gate 范围。

---

## 2. Gate 结果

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

`PASS CANDIDATE` 只表示已经具备提交 Human 审查的完整度，不引入新的顶层治理 Gate。Human 正式结论仍然是 `PASS / REWORK / HUMAN_DECISION`。

---

## 3. P0 验证证据

### Desktop Workbench V2

已从 V1 的大 Card / Dashboard 心智收敛为 Workbench Tab Strip、Context Navigator、Main Work Surface、Inspector、Split / Dock、Bottom Engineering Panel、Detached Preview 与 Secondary Window。

### Huayan Feature

`Project → Goal → Understanding → Design → Engineering REWORK → Human Decision → Target Preview → Human Acceptance`

正式 walkthrough：`reference-case-huayan-desktop-walkthrough-v1.md`。

### HyRemoteView Diagnosis

`Symptom → Evidence → Hypothesis → Experiment → Rule-out/Fix → Long-run → Delivery → Human Acceptance`

正式 walkthrough：`reference-case-hyremoteview-desktop-walkthrough-v1.md`。

### Background / Multi-window / Team

Motion 已覆盖主窗口关闭后后台继续、重新打开恢复 Goal/Facts/Layout、Preview Detach 到独立窗口/第二显示器，以及 Team 双 Desktop + Local Runtime + Optional Shared Service。

---

## 4. Human Review 输入

正式 Review 使用：

1. `hyagent-desktop-usage-review-summary-v1.md`；
2. `hyagent-desktop-promo-video-v3.md` 对应的动态中文产品演示候选片。

视频必须使用正式 Desktop 产品工作面，动态展示真实操作与状态变化，明确是目标产品形态 / 产品设计演示，不夸张宣传，不发明宣传专用 UI。

---

## 5. P1 继续项

HyAgent 专属视觉语言 / icon、panel resize/docking 微交互、Command Palette / Keyboard-first、Accessibility、Open in IDE 深化、Enterprise identity/policy UX、Team presence/conflict UX、更多 Target Product Preview、大型多仓/多设备 Onboarding、Notification/quiet mode 继续深化，但不重新打开 Desktop-first 核心方向。

---

## 6. 阶段关系

在 Human 对 Desktop Usage 正式 PASS 前：

- Internal Architecture Gate：HOLD；
- Technology Selection：HOLD；
- Implementation WBS：HOLD。

当前 P0 下一步只有一个：

> **提交动态 V3 候选片给 Human，审查用户怎么用 HyAgent；不先讨论内部架构。**
