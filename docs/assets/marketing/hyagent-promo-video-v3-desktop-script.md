# HyAgent Desktop 产品宣传 / 演示视频 V3 脚本

> 状态：FINAL SCRIPT CANDIDATE  
> 产品基线：Desktop Usage Gate V1 — PASS CANDIDATE  
> 原则：动态产品演示，不做概念广告；不宣传未定义能力；所有画面必须来自正式 Desktop 产品原型。

---

## 1. 视频目标

第一次观看的人应在视频结束前清楚回答：

1. HyAgent 是桌面产品还是 Web 产品；
2. 用户每天怎样使用；
3. 它为什么不只是一个 Chat / Coding Agent；
4. Human、负责人、Executor 分别做什么；
5. 为什么 Build/Test 失败不会一直打断 Human；
6. 什么问题才会进入 Human Decision；
7. 最终怎样验收；
8. 个人使用是否需要中央服务器；
9. Team 怎样协作；
10. HyAgent 的产品力到底来自哪里。

建议时长：约 150–180 秒。

---

## 2. 分镜与讲解

### Scene 1 · 0–12s · 不是另一个 Chat

**画面**

Windows/Linux 桌面。用户启动 `HyAgent Desktop`。原生桌面工作台打开，恢复上次 Project / Goal / Layout。

**旁白**

> 很多 Agent 从一次对话开始，也在一次对话里结束。HyAgent 想解决的不是“再做一个更强的聊天窗口”，而是把真实软件工程，从需求到最终验收，变成一个可以持续工作的产品。

画面角标：`目标产品形态 · Desktop-first Engineering Workspace`

---

### Scene 2 · 12–28s · 桌面工作环境

**画面**

Home 展示：需要我决定、等待我验收、正在推进的 Goal、Local Runtime、Background Tasks。

光标展开 Bottom Panel，短暂看到 Terminal / Build / Test / Device，再收起。

**旁白**

> HyAgent 的正式入口是桌面客户端。Project 是长期工程环境，Goal 是工作中心。源码、终端、构建、测试、设备、日志和本地凭证，可以直接连接真实工程环境；Chat 只是一种辅助交互方式。

---

### Scene 3 · 28–46s · 接入本地项目

**画面**

把 Huayan 工程目录拖入 Desktop。Onboarding 自动发现 Qt 6.8、CMake、Ninja、Repository、Build/Test、IDE 和 Device。显示 `源码留在本机`。

只弹出一个高影响 Unknown：`main / develop 哪个代表 current development truth？`

**旁白**

> 第一次接入项目，用户不用填写一份长配置表。HyAgent 从工程事实中主动发现项目、模块、工具链、验证方式和设备。能够可靠发现的问题，系统自己解决；只有会改变产品、安全或事实边界的问题，才交给 Human 判断。

---

### Scene 4 · 46–72s · Requirement → Design

**画面**

Human 输入 Huayan Goal。Goal Workbench 显示 Human 原始需求、Current Understanding。切到 `Design` Tab，Context Navigator 展示 Product Behavior / Scenarios / Compatibility / Acceptance，Inspector 展示 Requirement Evidence 与变化。

**旁白**

> Human 可以直接说自己真正想要的功能，不需要先拆技术 Task。HyAgent 先保留原始需求，再形成当前理解、完整用户场景和 Design Baseline。用户随时能看到：我当初怎么说，HyAgent 现在怎么理解，当前产品设计是什么。

---

### Scene 5 · 72–96s · Engineering / REWORK

**画面**

切 `Engineering` Tab。Bottom Panel 展开。Build #1847 FAIL，Owner Review 标出旧工程 Undo 写回新 Schema。自动进入 REWORK，修改后 Build #1848 / tests PASS。

Human 侧没有弹窗。

**旁白**

> 真正的工程工作仍然会失败。区别在于，普通构建失败、测试失败和局部返工，不应该把 Human 变成“继续”按钮。执行者返回真实 Evidence，负责人 Review，普通 REWORK 在工程闭环里继续，直到结果重新达到验证条件。

---

### Scene 6 · 96–116s · 真正的 Human Decision

**画面**

打开临时 `Decision D-11` Tab：旧工程是否允许自动升级 Schema。左右比较 A/B；右侧同时显示 Acceptance / Preview；Owner 推荐 B。

Human 选择 B，Decision Tab 关闭，回到原 Goal。

**旁白**

> Human 只在真正值得判断的时候被打断。比如，这个决定会改变旧工程兼容策略。HyAgent 给出问题、选项、影响、Evidence 和负责人建议；Decision 关闭以后，它成为项目正式事实，而不是留在一段聊天里。

---

### Scene 7 · 116–138s · 真实 Delivery

**画面**

切 `Preview / Delivery`。打开真实 Huayan Designer 目标产品原型。用户拖入 Pump Model，实例 `Pump-02`、Binding `pressure ↔ sensor.P2`、Action `defaultStart()` 动态形成，右侧可编辑、可撤销。

**旁白**

> 最后，Human 不需要先看提交了多少代码、关闭了多少 Task。Delivery 首先回到真实产品结果。能不能拖入就工作？自动结果是否可见、可编辑？旧工程是否保持兼容？Human 验收的是产品，而不是 Agent 的自我汇报。

---

### Scene 8 · 138–154s · Background Continuity

**画面**

关闭主窗口，选择 `继续后台运行`。Tray 显示 HyRemoteView 长稳和 Huayan Build。一次 transient error 自动 retry。稍后弹 `Delivery 已可验收` 通知，点击后 Desktop 恢复原 Goal / Layout。

**旁白**

> 负责人责任也不依赖一个前台窗口。已经授权的 Build、Test、Agent 或设备验证可以继续运行。重新打开 HyAgent，恢复的是 Project、Goal、Design 和工程事实，而不是要求用户重新读一遍聊天记录。

---

### Scene 9 · 154–170s · 不只是 Feature：Diagnosis

**画面**

HyRemoteView Diagnosis Workbench：Device Screen + Runtime/Stream observations；H2 “服务端断流”从 Evaluating → Ruled Out；H1 优先级提高；Long-run progress。

**旁白**

> HyAgent 也不只是一个 Feature 生成器。面对偶发故障，它可以持续组织现象、假设、Evidence、排除路径和长稳验证。一个假设被证伪，也是有效工程进展，不需要 Human 决定下一次“再试哪个模块”。

---

### Scene 10 · 170–188s · Desktop-native Workbench

**画面**

Huayan Preview 从主 Workbench Detach 到第二显示器；主屏继续看 Design / Evidence。Preview 操作形成 Observation。

**旁白**

> Desktop 让 HyAgent 不只是“装进一个窗口”。Design、Diff、Terminal、Evidence 和真实产品 Preview 可以分屏、多窗口协同；本地工程能力成为工作台本身，而不是浏览器之外的一堆人工搬运。

---

### Scene 11 · 188–206s · Team

**画面**

负责人 Desktop 与工程师 Desktop 并列。Engineer Local Runtime 运行 tests；Evidence Sync 到负责人，负责人看到 Review Ready。下方显示 Optional Team Shared Service；源码标记 `local only`。

**旁白**

> 到团队模式，正式入口仍然是 HyAgent Desktop。工程师的源码、工具链和设备可以继续留在本机；团队共享 Project、Goal、Design、Decision、Review、Delivery 和允许共享的 Evidence。Human 不再充当不同 Agent 和工程环境之间的消息中转。

---

### Scene 12 · 206–224s · 区别与收束

**画面**

最终 Workbench 收束。左侧短暂出现普通 Agent 心智：`Session / Prompt / Task`；右侧 HyAgent：`Project / Goal / Design / Engineering / Decision / Delivery`。随后回到 HyAgent Desktop 全屏。

**旁白**

> HyAgent 的产品力，不来自更多 Agent，也不来自夸张的“无人研发”。它来自持续负责人、可恢复的项目事实、受控执行、真实 Evidence、普通返工闭环，以及最终 Human 验收。不是让 Human 更会管理 Agent，而是让软件工程少依赖 Human 做低价值协调。

**结束字幕**

> **HyAgent Desktop**  
> `从真实目标，到可验收的工程结果。`

角标：`产品设计概念演示 · 当前为目标产品形态，不代表所有能力已实现`

---

## 3. 宣传红线

视频不得出现：

- “完全自动开发”；
- “无需工程师”；
- “100% 自动修复”；
- “效率提升 N 倍”；
- “零错误”；
- “所有 Agent 自主协作”；
- 把目标产品原型冒充成当前已发布功能。

统一使用：

`产品设计概念演示 · 目标产品形态`

---

## 4. 动态要求

不允许把静态 SVG 依次做成视频。

至少必须包含真实运动：

- OS 启动与窗口恢复；
- 鼠标移动 / 点击 / 拖拽；
- Onboarding discovery progress；
- Tab / Inspector / Bottom Dock；
- Build logs 实时变化；
- FAIL → REWORK → PASS；
- Decision Human click；
- 模型组件拖入与实例/绑定/动作形成；
- 主窗口关闭 / Tray / Background；
- notification / reopen；
- Hypothesis status 变化；
- Preview detach / multi-window；
- Team Evidence sync。

---

## 5. 最终验收

V3 交付前自检：

- 前 15 秒可判断 Desktop-first；
- 30 秒内能理解 Project / Goal 工作心智；
- Chat 没有成为主画面；
- Engineering failure 与 Human Decision 明确不同；
- Delivery 有可信目标产品 Preview；
- Background continuity 可见；
- Diagnosis 可见；
- Team Desktop 可见；
- 没有 Web-first 画面；
- 没有夸张承诺；
- 术语与 Desktop Usage Gate 一致。
