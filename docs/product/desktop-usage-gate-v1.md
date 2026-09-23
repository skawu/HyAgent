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

## 4. 动态产品演示 V3.1

Human Review Build 已完成：**HyAgent Desktop 产品演示宣传视频 V3.1**。

总时长：140 秒。

动态顺序：

`Home → Project Onboarding → Goal / Design → Engineering FAIL / REWORK / PASS → Decision → Delivery → Background Continue / Restore → Multi-window / Team → Ordinary Agent vs HyAgent → Human Role`

视频主体使用正式 Desktop 动态原型和真实状态变化，不以静态图片轮播替代产品操作。结尾对比使用 Motion Graphic 做概念收束，并明确是目标产品形态表达，不冒充当前已发布版本。

旁白、字幕、时间轴、QC 和交付文件校验记录：

`docs/assets/marketing/video/hyagent-promo-video-v3/README.md`

本轮抽帧 QC 已确认画面主题与旁白时段对应：Desktop/Home、Onboarding、Goal、Engineering、Decision、Delivery、Background、Multi-window/Team、Agent 差异、Human 角色均按预期出现。

---

## 5. Human Review 输入

正式 Review 优先使用：

1. `desktop-usage-review-summary.md`；
2. `HyAgent Desktop 产品演示宣传视频 V3.1`。

Human 要判断的是工作方式，而不是单个控件：

- Desktop 是否应该成为正式用户入口；
- Project 是否应该成为长期工程环境；
- Goal 是否应该成为用户工作中心；
- Design 是否应在执行前形成并持续可见；
- Human 是否应退出普通任务调度；
- Decision 是否只承载真正的高价值取舍；
- Delivery 是否应回到真实产品 / 设备 / Runtime 结果；
- Local Background Runtime 是否应支撑后台连续工程工作；
- Team/Enterprise 是否应该在不改变 Desktop / Goal / Acceptance 心智的前提下增加共享服务。

---

## 6. P1 继续项

HyAgent 专属视觉语言 / icon、panel resize/docking 微交互、Command Palette / Keyboard-first、Accessibility、Open in IDE 深化、Enterprise identity/policy UX、Team presence/conflict UX、更多 Target Product Preview、大型多仓/多设备 Onboarding、Notification/quiet mode 继续深化，但不重新打开 Desktop-first 核心方向。

---

## 7. 阶段关系

在 Human 对 Desktop Usage 正式 PASS 前：

- Internal Architecture Gate：HOLD；
- Technology Selection：HOLD；
- Implementation WBS：HOLD。

当前已经没有新的 P0 用户态补写任务。

下一步只有一个：

> **Human 观看 V3.1 动态产品演示，并对“用户将怎样真正使用 HyAgent”做 Desktop Usage Gate。**
