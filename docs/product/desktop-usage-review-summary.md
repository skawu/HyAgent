# HyAgent Desktop Usage Review Summary

> 状态：**READY FOR HUMAN REVIEW / VIDEO V3 PENDING**  
> 目标：让 Human 在不阅读全部产品与原型文档的情况下，判断 HyAgent Desktop 是否就是希望构建的工作型 Agent 产品。

---

## 1. 产品现在是什么

HyAgent 的正式用户入口已经确定为：

> **Desktop-first Engineering Workspace + Local Background Runtime + Team/Enterprise Optional Shared Service。**

用户打开的是 HyAgent Desktop，而不是一个浏览器 Chat。

桌面工作台围绕：

`Project → Goal → Design → Engineering → Decision → Delivery → Human Acceptance`

组织长期软件工程工作。

Chat 仍然存在，但只负责需求输入、解释、补充上下文和问答；它不再承担项目主页、任务数据库、设计事实、Evidence 或 Acceptance。

---

## 2. 用户每天怎样用

### 打开产品

Home 首先显示：

- 真正需要 Human 的 Decision；
- 已经可以直接体验和验收的 Delivery；
- 正在推进的 Goal；
- 后台高价值状态。

### 提新需求

Human 直接说业务目标。

Goal 中保留：

- 原始需求；
- HyAgent 当前理解；
- Current Design Baseline；
- 用户场景；
- 当前真实进展。

不会直接把一句需求翻成一批 Task。

### 系统推进

Build/Test/Agent/Device 工作在本地工程环境真实执行。

普通失败：

`FAIL → Owner Review → REWORK → 再验证`

不会让 Human 反复点“继续”。

### Human Decision

只有产品范围、兼容、长期架构、安全、高风险不可逆操作或 Acceptance 冲突才打断 Human。

Decision 可以与 Design、Preview、Evidence 同屏判断。

### 最终验收

Delivery 先给 Human 看真实产品、设备或运行结果，再看工程 Evidence。

Human 判断的是：

> “这是不是我真正想要的产品结果？”

而不是检查 20 个 Task 是否都关闭。

---

## 3. 为什么是 Desktop，而不是 Web

Desktop 不是视觉偏好，而是工作方式。

HyAgent 需要长期连接：

- 本地源码；
- 多 Repository；
- IDE / Editor；
- Terminal；
- Build / Test；
- Device / Runtime；
- Logs；
- 本地凭证；
- 拖拽文件、截图、日志；
- 多窗口 / 多显示器；
- Background Tasks；
- 系统通知；
- Workspace Layout。

这些能力应该成为产品体验，而不是浏览器外面的附属 Bridge。

因此：

> **Chat 更适合轻交互；HyAgent 要解决的是工作。**

---

## 4. Desktop 不等于只有一个前台进程

Local 模式用户只需要安装 HyAgent，不需要中央 Server。

但 HyAgent Desktop 背后必须存在独立于主窗口生命周期的 Local Background Runtime，用来承担：

- Goal / Design / Project Facts 恢复；
- 长时间 Agent / Build / Test / Device；
- Evidence；
- Background REWORK；
- Crash / restart recovery；
- Notification。

因此用户关闭主窗口后，可以选择让已授权工程工作继续。

重新打开后恢复 Project / Goal / Layout / Facts，而不是恢复一段聊天记录。

---

## 5. Team / Enterprise 怎样用

正式用户仍使用 HyAgent Desktop。

Team 可以增加 Optional Shared Service，同步：

- Project；
- Goal；
- Design；
- Decision；
- Review；
- Delivery；
- Authority / Audit；
- Evidence metadata / allowed evidence。

工程师机器上的 source、toolchain、device 可以继续留在本地。

产品负责人不再充当日志和消息搬运者。

Enterprise 在此基础上增加 identity、policy、isolation、HA、private model 等能力，不重新定义用户怎么使用 Goal / Design / Delivery。

---

## 6. 与普通 Agent 的核心差异

普通 Agent 常以：

`Session / Prompt / Agent / Task`

为中心。

HyAgent 以：

`Project / Goal / Design / Engineering / Decision / Delivery`

为中心。

区别不是“Agent 更多”或“模型更强”，而是：

- Project 有长期事实；
- Goal 跨 Session 持续；
- 负责人持续对完整 Goal 负责；
- Requirement 先进入整体理解和 Design；
- Executor 只做有界工程工作；
- 真实 Evidence 支撑 Review；
- 普通 REWORK 内部闭环；
- Human 只做值得做的 Decision；
- 最终回到真实产品 Acceptance。

---

## 7. 已用真实类型验证

### Huayan Feature

验证：Requirement → Design → Build FAIL → REWORK → Compatibility Decision → Designer real result → Acceptance。

### HyRemoteView Bug / Diagnosis

验证：Symptom → Hypotheses → Evidence → Ruled Out → Candidate Fix → Device / Long-run → Delivery。

### Team Collaboration

验证：负责人 Desktop + 工程师 Desktop + Local Runtime + Evidence Sync + Optional Shared Service。

三个场景没有发现需要恢复 Web-first、Chat-first 或 Human-as-dispatcher 的 P0 问题。

---

## 8. 当前产品边界

当前不宣传：

- 完全无人值守研发；
- Agent 自主改变产品方向；
- 所有失败都能自动修好；
- 所有工程环境天然可接入；
- Team 不需要任何共享服务；
- Desktop 一开始就包含完整 IDE 能力。

HyAgent 的目标是把工程责任和工作闭环产品化，而不是承诺模型永远正确。

---

## 9. Human 正式 Review 的问题

最终视频 V3 完成后，Human 只需要判断：

> **这套 Desktop-first 工作方式，是否就是你希望用户未来真正使用 HyAgent 的方式？**

如果 PASS，后续内部技术架构必须从这里反推；不能再让某个历史 ADS 实现或某个 Web 技术选择反向改变产品使用方式。
