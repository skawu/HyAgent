# HyAgent Desktop 高保真原型 Review V1

> 状态：**REWORK / MOTION PROTOTYPE REVIEWED**  
> 上游：`hyagent-desktop-product-design-v1.md`  
> 目的：检查 Desktop 高保真工作面和实际 Motion Prototype 是否真实体现 HyAgent 产品愿景，而不是变成“高级 IDE + Chat”或传统 Dashboard。

---

## 1. 已形成并实际用于 Motion 的工作面

目录：`docs/assets/prototype/desktop/`

- `hyagent-desktop-home-v1.svg`
- `hyagent-desktop-onboarding-v1.svg`
- `hyagent-desktop-goal-design-v1.svg`
- `hyagent-desktop-engineering-v1.svg`
- `hyagent-desktop-decision-v1.svg`
- `hyagent-desktop-delivery-v1.svg`
- `hyagent-desktop-background-continuity-v1.svg`
- `hyagent-desktop-multiwindow-v1.svg`
- `hyagent-desktop-motion-v1.html`

Motion Prototype 已经实际渲染并抽帧复审，覆盖：

`Home → Onboarding → Goal / Understanding → Design Baseline → Engineering FAIL / REWORK / PASS → Decision → Delivery / Acceptance → Close Window → Background Continue → Notification → Restore`

---

## 2. Motion 已经证明的产品特征

### 2.1 Desktop Identity 成立

从原生窗口标题栏、Project Context、Local Runtime 状态到 Bottom Engineering Panel，第一眼已经可以判断这是桌面工程工作台，而不是浏览器页面。

### 2.2 Chat 不再是产品中心

Chat 被限制在 Context / Assistant 区；主工作区始终属于 Project / Goal / Design / Engineering / Decision / Delivery。

这与普通 Agent 产品的差异在画面中已经成立。

### 2.3 Requirement → Design 成立

Human 原始需求与 HyAgent 当前理解并排出现；Design Baseline 随后形成，没有直接跳转到 Task List。

### 2.4 普通工程失败不会错误打断 Human

Motion 中实际表现：

`Build FAIL → Owner REWORK → Build/Test PASS`

期间没有弹出 Human Decision。

Engineering 工作面能够同时解释：

- 为什么返工；
- 当前允许修改什么；
- Change / Diff；
- Validation；
- Evidence；
- 为什么这仍属于负责人可以继续处理的普通工程问题。

### 2.5 Decision 的稀缺性成立

Motion 中只在“旧工程是否自动升级 Schema”这种真正改变兼容产品策略的问题上请求 Human。

Decision 与 Design / Acceptance Context 同屏，因此 Human 不需要靠长 Chat 想象选项差异。

### 2.6 Delivery 回到真实产品结果

Delivery 首先出现 Designer 产品 Preview，然后才出现 Goal 对照、工程 Acceptance 和 Evidence。

这证明产品最终对象是“做成什么”，不是“Agent 执行了多少 Task”。

### 2.7 Background Continuity 已经可视化成立

实际 Motion 已演示：

- 主窗口关闭；
- HyAgent Background 继续运行；
- Build/Test/Long-run Validation 继续；
- 普通 transient error 自动 retry；
- Delivery Ready 后系统通知；
- 点击通知重新打开 HyAgent；
- 回到可验收 Goal，而不是恢复一段 Chat history。

这一点是 Desktop-first 与 Session-first Agent 的核心差异之一。

---

## 3. 本轮暴露出的真实问题

### P0-1：视觉信息密度仍偏“工程 Dashboard”

当前原型已经不是 Chat，但部分页面仍然呈现较多卡片和文本块。

尤其：

- Home；
- Goal Design；
- Decision。

下一轮应更多利用 Desktop 工作区能力：

- Tab / Split View；
- Dock；
- resizable pane；
- selected-detail relation；
- actual Preview / Diff；

减少“大卡片堆叠”的 Web SaaS 感。

### P0-2：页面间转换仍然偏 Demo 跳转

Motion 已经有 Cursor、Build 状态变化、拖拽和 Background，但：

- Home → Onboarding；
- Onboarding → Goal；
- Goal → Engineering；

仍然更像状态切换，而不是成熟桌面产品中的 Tab / Dock / Navigation / Pane transition。

下一轮要减少整屏替换。

### P0-3：真实目标产品 Preview 仍然太抽象

当前 Delivery 中的 Huayan Designer Preview 能说明逻辑，但还不像真正准备实现的 Huayan Designer。

宣传视频 V3 前必须：

- 使用更可信的真实目标产品界面；
- 或明确使用经过产品基线确认的高保真 Target App Prototype。

不能用一个抽象白框代替“真实 Delivery”。

### P0-4：Multi-window 只有静态视觉，尚未进入连续 Motion

多窗口/双屏视觉已经完成，但当前渲染 Motion 尚未演示：

`Detach Preview → 拖到第二显示器 → 主窗口切 Evidence → Preview 保持同一 Goal Context`

G9 仍不能 PASS。

### P0-5：Team 使用方式还未进入 Motion

Desktop-first 已经确定 Team 仍以 Desktop 为正式入口，但当前 Motion 只验证 Local。

需要一个短 Reference Motion 验证：

- 产品/技术负责人 Desktop；
- 工程师 Desktop + Local Runtime；
- Optional Shared Service；
- Project / Goal / Decision / Delivery 共享；
- source/build/device 可以继续留工程师本机。

### P1-1：品牌与视觉语言仍可继续收敛

当前颜色和控件语言已经统一，但仍比较接近“现代开发工具通用视觉”。

后续可以形成 HyAgent 自己的：

- icon language；
- Goal/Decision/Delivery 状态视觉；
- Background / Evidence 表达；
- selected context highlight；
- Preview / Engineering transition。

这不阻塞产品形态，但会影响宣传视频最终品质。

---

## 4. 已关闭的上一轮缺口

以下问题本轮已不再属于 P0 缺失：

- Onboarding 没有独立视觉：**已完成**；
- Decision Center 没有完整视觉：**已完成**；
- Background Continuity 没有可视化：**已完成并进入 Motion**；
- 高保真工作面不足：**已覆盖核心责任面**。

Multi-window 已有静态视觉，但仍需要 Motion。

---

## 5. 下一轮正式 Rework

顺序：

1. 把 Main Workbench 从“卡片页面”进一步重构为 Desktop Split / Dock / Tab 心智；
2. 做 Multi-window / Multi-monitor 连续 Motion；
3. 做 Team Desktop Reference Motion；
4. 用 Huayan 真实 Designer 高保真结果替换当前抽象 Preview；
5. 用 HyRemoteView Bug/Diagnosis 再走一次完整产品闭环；
6. 重新跑 Desktop Usage Gate；
7. 只有达到 PASS CANDIDATE 才进入宣传视频 V3。

---

## 6. 当前结论

**REWORK，但 Desktop-first 方向稳定。**

没有发现需要回退 Web-first、恢复 Chat-first 或让 Human 管理 Agent/Task 的证据。

当前主要问题已经从“产品形态是否正确”收敛为“Desktop 工作方式是否足够成熟、原生和可信”。

内部技术架构与技术选型继续 HOLD。
