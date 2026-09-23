# HyAgent Desktop Motion Review V2

> 状态：P0 / ACTUAL RENDER REVIEWED  
> 对象：已实际渲染的 Desktop Motion Prototype V2  
> 目的：基于真实连续画面而不是静态设计稿，判断 Desktop-first 使用方式是否成立，并为下一轮 Workbench V2 收敛提供事实。

---

## 1. 实际渲染覆盖

Motion V2 已连续表现：

1. HyAgent Desktop Home；
2. Project Onboarding；
3. Goal / Requirement / Current Understanding；
4. Design Baseline；
5. Engineering：Build FAIL；
6. Owner REWORK；
7. Build/Test PASS；
8. 真正 Human Decision；
9. Delivery / Acceptance；
10. 主窗口关闭；
11. Background Runtime 继续；
12. Delivery Ready 通知；
13. Multi-window / detached Preview；
14. Team：负责人 Desktop + 工程师 Desktop + Evidence Sync；
15. 最终产品定位收束。

该原型不是静态图轮播。关键状态和鼠标/窗口/构建/同步都发生真实连续变化。

---

## 2. 从连续画面确认的产品判断

### 2.1 Desktop-first 成立

画面不再有“这到底是 Web 还是 Desktop”的歧义：

- 原生标题栏；
- 长期 Workspace；
- Local Runtime；
- Bottom Engineering Panel；
- Background / Tray；
- Detached Preview；
- Team 多 Desktop。

因此 Product Form Factor 不需要重开。

### 2.2 HyAgent 与普通 Agent 的差异已经可见

连续画面能够自然表现：

- 普通 Agent 常见中心是 Session / Prompt；
- HyAgent 中心是 Project / Goal / Design / Engineering / Decision / Delivery；
- Human 不需要在每次失败后点“继续”；
- 真实工程执行和 Evidence 被重新组织回 Goal；
- 关闭前台窗口后工程责任仍然存在。

### 2.3 Background Continuity 不是抽象架构概念

实际画面已经证明：

`Close Desktop → Background Runtime → Build/Long-run Continue → Notification → Restore`

这应该成为 HyAgent Desktop 的公开产品特征之一，但宣传时只描述产品行为，不夸张成“完全无人值守”。

### 2.4 Multi-window 有实际意义

Detached Preview 与主窗口 Design / Engineering Evidence 并存，证明多窗口不是视觉装饰，而是软件工程验收与 Review 的实际工作方式。

### 2.5 Team 不要求 Web-first

团队画面已经证明：

- 负责人和工程师都可使用 Desktop；
- Engineer Local Runtime 持有 source/build；
- Shared Service 只承载需要共享的工程语义和 Evidence；
- 不需要 Human 在两个工作环境之间复制日志。

---

## 3. 实际渲染暴露的问题

### P0-A：V1 Workbench 的 Web 卡片感仍然明显

连续画面中，Home / Goal / Decision 仍然容易被理解为“一个很好的 Dashboard”。

静态时问题不突出，Motion 之后更加明显：用户在一张张大卡片之间切换，而不是在一个长期工程 Workbench 中操作。

因此已经建立 `hyagent-desktop-workbench-v2.md`，目标改为：

- Workbench Tab；
- Context Navigator；
- Main Document / Work Surface；
- Inspector；
- Split View；
- Dock / Bottom Panel；
- Detached Window。

### P0-B：场景切换仍有整屏替换感

V1 Motion 的 Home → Onboarding → Goal → Engineering → Decision → Delivery 变化过于“页面式”。

V2 Workbench 必须更多表现：

- 同一 Goal 内 Tab 切换；
- Design / Engineering / Preview 的 Split；
- Decision 临时 Tab；
- Bottom Panel 持续存在；
- Inspector 内容联动；
- Preview Detach。

### P0-C：Huayan Delivery Preview 不够可信

V1 Motion 中的 Preview 能解释实例/绑定/动作逻辑，但不足以支撑最终宣传视频。

已新增正式 Target Product Prototype：

`hyagent-huayan-designer-target-preview-v1.svg`

后续 Delivery / Promo 只能使用该级别或更高可信度的目标产品 Preview。

### P1-A：最终视觉品牌仍偏通用开发工具

颜色、导航和控件已经统一，但还没有形成强 HyAgent 视觉识别。

此项不改变产品工作方式，可继续在 Promo V3 前深化。

---

## 4. 本轮关闭的 Gate 缺口

基于实际 Motion V2，而不是仅靠文档：

- G8 Background Continuity：可以进入 PASS CANDIDATE；
- G9 Desktop-native Productivity：Multi-window / Detached Preview 已进入连续画面，可以进入 PASS CANDIDATE；
- G10 Local / Team Consistency：Team 双 Desktop + Shared Service + Local Runtime 已进入连续画面，并已有 Reference Walkthrough，可以进入 PASS CANDIDATE。

当前不再存在“Desktop 是否能覆盖 Team”和“多窗口是否只是概念”的 P0 未证实问题。

---

## 5. 下一轮只剩的核心整改

进入 Human Desktop Usage Review 前，必须完成：

1. Workbench V2 的连续 Motion（减少整屏替换与 card feed）；
2. Huayan Designer Target Preview 进入 Delivery Motion；
3. HyRemoteView Diagnosis Workbench 进入 Motion，证明产品不只适合 Feature；
4. 做一次最终视觉/术语一致性 Review；
5. 重新跑 Desktop Usage Gate。

---

## 6. 当前结论

> **Desktop-first 的方向已被真实 Motion 验证；当前 REWORK 已从“产品形态”收敛到“Workbench 成熟度和目标产品 Preview 可信度”。**

内部 Architecture / Technology Selection 继续 HOLD。
