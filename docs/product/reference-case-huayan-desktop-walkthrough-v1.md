# Huayan Feature Goal · HyAgent Desktop 连续使用 Walkthrough V1

> 状态：PASS CANDIDATE  
> 目的：用 Huayan Designer 的真实 Feature Goal 验证 HyAgent Desktop 是否以 Project / Goal / Design / Engineering / Decision / Delivery 为中心，而不是退化成 Chat / Task / Agent 控制台。

---

## 1. Reference Goal

Human 目标：

> Designer 中拖入模型组件后，希望实例、绑定和默认动作自动形成，第一次使用不要配置一堆东西，但不能把模型和界面耦死；自动形成的结果必须可见、可编辑、可撤销，并考虑旧工程兼容。

该 Goal 适合验证 HyAgent，因为它同时包含：

- 产品体验；
- Designer / Runtime 边界；
- 默认行为；
- Undo / Redo；
- 兼容性；
- Schema 迁移；
- Build / Test / Evidence；
- Human 产品取舍。

---

## 2. 用户连续使用路径

### 2.1 打开 Project

Human 打开 HyAgent Desktop，进入长期 Project `Huayan`。

Desktop 自动恢复：

- 当前 Project；
- 最近 Goal；
- 本地 Runtime 状态；
- Build / Test / Toolchain；
- 当前 Project Facts；
- 上次 Workspace Layout。

Human 不需要先打开聊天重新解释 Huayan 是什么。

### 2.2 提出 Goal

Human 直接描述期望的用户结果，而不是创建技术 Task。

HyAgent 首先保存 Requirement Evidence，并在 Goal Workspace 中并排展示：

- Human 原始表达；
- HyAgent 当前理解。

Human 可以立即发现理解偏差，而不是等实现完成后才纠正。

### 2.3 Design Baseline

负责人综合形成当前 Design Baseline，覆盖：

- 首次拖入；
- 默认实例；
- 默认 Binding；
- 默认 Action；
- 自动结果可见 / 可改；
- Undo / Redo；
- 自定义模型；
- Designer / Runtime 一致性；
- 老工程兼容；
- Human Acceptance。

Goal / Design Workspace 默认展示结构化设计；正式设计文档作为同一设计事实的另一种视图，而不是第二套真相。

### 2.4 Engineering 与普通 REWORK

负责人基于 Design Baseline 形成工程工作。

某次兼容回归出现：

`legacy_schema_open FAIL`

HyAgent Desktop 在 Engineering Panel 中展示：

- 当前 Work / Action；
- Change / Diff；
- Validation；
- Evidence；
- 当前 Action Boundary；
- Owner REWORK 原因。

因为失败仍处于既定 Goal、Scope 和 Acceptance 内，所以负责人继续组织 REWORK；Human 不收到“是否继续”的打断。

整改后：

- build PASS；
- new project PASS；
- legacy schema PASS；
- undo PASS；
- Runtime consume PASS。

### 2.5 Human Decision

直到出现产品层取舍：

> 旧工程第一次打开时，是否允许自动升级项目 Schema？

此时才进入 Decision 工作面。

Human 同屏看到：

- 为什么现在必须决定；
- 选项 A / B；
- 用户影响；
- compatibility；
- risk；
- Owner Recommendation；
- Design / Preview / Evidence context。

Decision 结束后回到同一个 Goal，而不是创建另一条聊天线程。

### 2.6 Delivery 与 Human Acceptance

负责人完成 Engineering Review 后形成 Delivery。

Human 首先面对的是 Huayan Designer 真实目标结果：

- 拖入模型组件；
- 实例形成；
- Binding 可见；
- Action 可见；
- 自动结果可编辑；
- Undo / 兼容路径可验证。

随后才查看：

- Goal 对照；
- Engineering Acceptance；
- Validation；
- Evidence；
- Known Limitation。

Human 最终执行 Product Acceptance。

---

## 3. Desktop-first 价值验证

该场景证明 Desktop 不是 Web 页面壳：

- Project 与本地源码 / Toolchain 同时存在；
- Design / Engineering / Preview 可以在同一 Workbench 中切换或 Split；
- Bottom Panel 持续显示 Build / Test；
- Preview 可以 Detach 到第二窗口 / 第二显示器；
- Human 可以在主窗口看 Goal / Evidence，同时操作目标产品；
- 外部 IDE 可以作为专业工程环境，但结果重新归入当前 Goal。

---

## 4. 与普通 Agent 的区别

普通 Agent 常见路径：

`Prompt → 生成 Task / Code → Human 看输出 → Human 告诉下一步`

HyAgent Desktop 在该 Reference Case 中表现为：

`Goal → Understanding → Design Baseline → Engineering → REWORK → Decision（仅必要时）→ Delivery → Human Acceptance`

Human 没有承担：

- 技术 Task 拆分；
- Build 失败后的 continue；
- Executor 消息转发；
- 多 Task 结果整合；
- “PR merged 是否等于产品完成”的人工推理。

---

## 5. 结论

**PASS CANDIDATE。**

未发现需要回退 Chat-first、Web-first 或 Human-as-dispatcher 的产品证据。

剩余工作主要属于视觉系统、Preview 真实性和 Desktop-native 细节深化，不改变该用户闭环。