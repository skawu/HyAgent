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

## 3. Gate 结果

| Gate | 结论 | 证据 |
| --- | --- | --- |
| G1 Desktop Identity | PASS CANDIDATE | 原生 Desktop shell、长期 Project/Goal Context、Local Runtime、Background 状态 |
| G2 Workbench over Chat | PASS CANDIDATE | Chat 固定为 Context/Assistant；Workbench 属于 Goal/Design/Engineering/Delivery |
| G3 Local Project Integration | PASS CANDIDATE | 本地目录/拖拽、Qt/CMake/Ninja/IDE/Device discovery、安全边界 |
| G4 Requirement → Design | PASS CANDIDATE | Human Intent → Current Understanding → Design Baseline；不直接跳 Task |
| G5 Engineering Continuity | PASS CANDIDATE | Build FAIL → Owner REWORK → Build/Test PASS，普通失败不打断 Human |
| G6 High-value Decision | PASS CANDIDATE | D-11 Compatibility Decision + Design/Preview/Recommendation，同屏判断 |
| G7 Real Delivery | PASS CANDIDATE | Delivery 优先 Target Product/Device Preview；Huayan Designer Target Preview 已达到产品原型级 |
| G8 Background Continuity | PASS CANDIDATE | Close Window → Background Continue → Notification → Restore 已实际进入 Motion |
| G9 Desktop-native Productivity | PASS CANDIDATE | Detached Preview / 双屏视觉与 Motion、Bottom Panel、Tray、Local engineering environment |
| G10 Local / Team Consistency | PASS CANDIDATE | Team 双 Desktop + Local Runtime + Optional Shared Service Motion / Reference Walkthrough |

综合：**PASS CANDIDATE**。

这里的 `PASS CANDIDATE` 是提交 Human 用户态产品验收的 readiness，不引入新的顶层治理 Gate 语义。Human 正式判断仍然是 `PASS / REWORK / HUMAN_DECISION`。

---

## 4. 本轮已完成的 P0 证据

### 4.1 Desktop Workbench V2

已从 V1 大卡片/页面切换进一步收敛为：

- Workbench Tab Strip；
- Context Navigator；
- Main Document / Work Surface；
- Inspector；
- Split / Dock；
- Bottom Engineering Panel；
- Detached Preview；
- Secondary Window。

正式设计：`hyagent-desktop-workbench-v2.md`。

视觉：`hyagent-desktop-goal-design-v2.svg`。

Motion：`hyagent-desktop-workbench-v2-motion.html`。

### 4.2 Huayan Target Product Preview

已建立比 V1 抽象白框更可信的 Huayan Designer 目标产品原型：

`hyagent-huayan-designer-target-preview-v1.svg`

它明确展示：

- 模型组件；
- Designer canvas；
- 实例；
- 默认 binding；
- 默认 action；
- 自动结果可见、可编辑、可撤销；
- Goal Acceptance context。

### 4.3 HyRemoteView Diagnosis

已形成专门 Diagnosis Workbench 和 Motion：

- symptom；
- reproduction；
- hypotheses；
- evidence；
- ruled out；
- candidate fix；
- target device；
- long-run validation。

验证 HyAgent Desktop 不只是 Feature/Coding 产品。

### 4.4 Team Collaboration

已形成：

- 产品/技术负责人 Desktop；
- 工程师 Desktop + Local Runtime；
- Evidence Sync；
- Optional Shared Service；
- source/build/device 继续留工程师本机。

没有发现 Team 场景要求正式用户入口回退 Web-first。

---

## 5. 仍继续的 P1 产品深化

这些事项影响产品品质，但当前没有证据表明它们会改变 Desktop-first 核心工作方式：

- HyAgent 自有 icon / visual language；
- 更成熟的 panel resize / docking detail；
- Command Palette 具体命令和快捷键；
- Accessibility；
- Enterprise identity / policy UX；
- Advanced team presence / collaboration；
- 更多真实 target-product preview；
- Project Onboarding 的大型多仓/多设备体验。

它们继续并行，但不重新打开 Product Form Factor。

---

## 6. Human Review 前最后交付形式

Human 不需要逐个审查本目录全部静态图。

正式 Review 以两项为主：

1. **HyAgent Desktop 产品宣传/产品演示视频 V3**：带中文讲解、动态展示真实 Desktop 工作方式；
2. **Desktop Usage Review Summary**：只总结产品形态、用户怎么用、和普通 Agent 的差异、已知边界。

视频必须使用本 Gate 已验证的产品工作面，不得另造一套宣传 UI，不得夸张宣传“完全自动研发”“无人值守”等未定义能力。

---

## 7. 阶段关系

在 Human 对 Desktop Usage 做正式 PASS 之前：

- Internal Architecture Gate：HOLD；
- Technology Selection：HOLD；
- Implementation WBS：HOLD。

当前唯一 P0 下一步：

> **制作与正式 Desktop 产品形态完全一致的动态中文讲解视频 V3，并提交 Human Desktop Usage Review。**
