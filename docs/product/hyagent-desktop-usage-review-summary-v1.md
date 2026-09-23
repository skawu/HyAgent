# HyAgent Desktop Usage Review Summary V1

> 状态：HUMAN REVIEW CANDIDATE  
> 范围：只审查“HyAgent 用户最终怎么用、为什么必须是 Desktop-first、是否体现产品愿景”。  
> 不在本次范围：内部服务拆分、数据库、IPC、Agent SDK、Qt/Electron/Tauri、Server 技术选型。

---

## 1. 需要 Human 判断的核心问题

> **HyAgent 是否应该作为一套 Desktop-first 软件工程工作产品存在：用户长期围绕 Project / Goal / Design / Engineering / Decision / Delivery 工作；Chat 只是辅助；本地源码、Build/Test、设备和工具自然进入桌面工作台；普通工程过程由负责人持续组织；Human 只承担目标、真正关键的取舍和最终验收？**

---

## 2. 最终用户入口

正式用户入口：**HyAgent Desktop**。

Local：

`HyAgent Desktop + Local Background Runtime + 本地 Source / Build / Test / Device / IDE / Model / Provider`

Local 不要求中央 HyAgent Server。

Team / Enterprise：

正式用户入口仍然是 **HyAgent Desktop**。可以增加 Shared Service，用于共享 Project / Goal / Design / Decision / Review / Delivery / Evidence metadata、身份、策略、审计或远程 Executor；源码、设备和原始 Evidence 仍可以按策略留在各工程师本机。

因此：

> Desktop 是产品；Background Runtime 是产品运行能力；Shared Server 是协作/组织能力，不是用户主入口。

---

## 3. Human 日常怎么用

### 打开 HyAgent

进入长期 Project，而不是创建一个新的 Chat Session。

首页首先回答：

- 有什么真的需要我决定；
- 什么已经可以验收；
- 哪些 Goal 正在推进；
- 后台有没有重要异常；
- 怎样开始新的 Goal。

### 提出目标

Human 用业务/产品语言描述目标。

HyAgent 不直接生成任务，而是：

`Requirement Evidence → Current Understanding → Design Baseline → Engineering Solution`

用户可以随时对照：

- 我最初说了什么；
- HyAgent 当前怎么理解；
- 当前产品准备怎么做；
- 最终真正做出来什么。

### 工程推进

Build、Test、Agent、Device、Provider、Evidence 都围绕同一个 Goal 组织。

普通：

- build fail；
- test fail；
- 局部实现问题；
- 普通 REWORK；

由负责人继续闭环，不要求 Human 逐步点击“继续”。

### Human Decision

只有真正改变：

- 产品行为；
- Scope；
- Compatibility；
- 长期架构方向；
- 高风险边界；
- Acceptance；

才进入 Decision 工作面。

### 最终验收

Delivery 第一屏不是 Task/PR/Test 统计，而是真实：

- 产品；
- Device；
- Runtime；
- Preview；
- Before / After。

Human 先体验结果，再下钻 Engineering Acceptance / Evidence，并做最终 Product Acceptance。

---

## 4. 为什么不是 Chat-first Agent

普通 Agent 常见心智：

`Session → Prompt → Task → Response`

HyAgent 稳定心智：

`Project → Goal → Design → Engineering → Decision → Delivery → Acceptance`

差异不只是 UI：

- Project 和 Goal 长期存在；
- 当前理解与 Design 不依赖 Session；
- Owner responsibility 可以跨 Agent / Model / Session 恢复；
- Human 不再做 Task dispatcher；
- Agent self-report 不替代 Evidence；
- Build/Test/PR PASS 不替代产品验收；
- Background work 不依赖主窗口一直打开。

---

## 5. 为什么是 Desktop-first

Desktop-first 不是视觉偏好，而是产品工作方式要求：

- 本地源码；
- Toolchain / SDK；
- Terminal；
- Build / Test；
- Device；
- Runtime；
- IDE / Debugger；
- 本地凭证；
- 拖拽 Screenshot / Log / File / Project；
- 多窗口 / 多显示器；
- Dock / Split / Detach；
- Background Task；
- Tray / Native Notification；
- Workspace Layout Recovery；
- Local-only / offline boundary。

Web 可以承担未来辅助访问能力，但不作为当前正式工作入口。

---

## 6. 两个 Reference Case

### Huayan Feature

`Goal → Understanding → Design → Engineering REWORK → Compatibility Decision → Designer Preview → Human Acceptance`

证明 HyAgent 能覆盖复杂产品 Feature，不把 Human 拉回 Task/Chat 调度。

### HyRemoteView Diagnosis

`Symptom → Evidence → Hypothesis → Experiment → Rule-out / Fix → Long-run → Device Result → Human Acceptance`

证明 HyAgent 不只是 Coding Agent，也能承担持续诊断型工程责任。

---

## 7. 当前已知边界

当前只是**产品设计与高保真目标原型**，不是声称以下能力已经全部工程实现：

- 后台 Runtime 的具体技术实现；
- Owner continuity persistence；
- 多窗口 UI framework；
- Team Shared Service；
- remote worker；
- Enterprise identity；
- 模型/Agent 选择；
- 数据库存储。

这些只有在用户态产品形态正式 PASS 后才进入内部架构和技术选型。

---

## 8. 建议 Human Gate

### A — PASS

确认 Desktop-first 用户态产品形态。下一阶段恢复内部架构设计，但内部架构必须反向服务本用户态基线。

### B — REWORK

产品入口、工作方式或用户主闭环仍然存在根本偏差，继续用户态设计，不进入内部架构。

### C — HUMAN_DECISION

存在尚未解决、会改变产品形态的关键取舍，需要先单独决策。

当前设计侧建议：**A — PASS**。

P1 视觉系统、快捷操作、Onboarding、Delivery、Team UX 可以继续并行深化，但不需要重新打开 Desktop-first 产品方向。