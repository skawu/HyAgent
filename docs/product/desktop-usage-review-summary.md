# HyAgent Desktop Usage Review Summary

> 状态：**READY FOR HUMAN REVIEW / VIDEO V3.1 READY**  
> 目标：让 Human 在不阅读全部产品与原型文档的情况下，判断 HyAgent Desktop 是否就是希望构建的工作型 Agent 产品。

---

## 1. 产品现在是什么

HyAgent 的正式用户入口已经确定为：

> **Desktop-first Engineering Workspace + Local Background Runtime + Team/Enterprise Optional Shared Service。**

用户打开的是 HyAgent Desktop，而不是浏览器 Chat。

桌面工作台围绕：

`Project → Goal → Design → Engineering → Decision → Delivery → Human Acceptance`

组织长期软件工程工作。

Chat 仍然存在，但只负责需求输入、解释、补充上下文和问答；它不承担项目主页、设计事实、Evidence 或 Acceptance。

---

## 2. 用户每天怎样用

### 打开产品

Home 首先显示：

- 真正需要 Human 的 Decision；
- 已经可以直接体验和验收的 Delivery；
- 正在推进的 Goal；
- 后台高价值状态。

### 接入项目

Human 打开本地工程。HyAgent 发现 Project、模块、工具链、Build/Test、Device、Security Boundary。

可靠可发现的问题由系统自己处理；只有会改变产品、安全或正式项目事实的问题才请求 Human。

### 提新需求

Human 直接说真实业务目标。

Goal 保留：

- Human 原始需求；
- HyAgent 当前理解；
- Current Design Baseline；
- 用户场景；
- 当前真实进展。

不会把一句需求直接翻译成一批 Task。

### 系统推进

Build/Test/Agent/Device 工作在真实工程环境执行。

普通失败：

`FAIL → Owner Review → REWORK → 再验证`

不会让 Human 反复点“继续”。

### Human Decision

只有产品范围、兼容、长期架构、安全、高风险不可逆操作或 Acceptance 冲突才打断 Human。

Decision 与 Design、Preview、Evidence 同屏判断。

### 最终验收

Delivery 先给 Human 看真实产品、设备或运行结果，再看工程 Evidence。

Human 判断的是：

> “这是不是我真正想要的产品结果？”

而不是检查多少 Task 已关闭。

---

## 3. 为什么是 Desktop，而不是 Web

Desktop 不是视觉偏好，而是工作方式。

HyAgent 需要长期连接：

- 本地源码 / 多 Repository；
- IDE / Editor；
- Terminal；
- Build / Test；
- Device / Runtime；
- Logs；
- 本地凭证；
- 文件、截图、日志拖拽；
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

HyAgent Desktop 背后存在独立于主窗口生命周期的 Local Background Runtime，用来承担：

- Goal / Design / Project Facts 恢复；
- 长时间 Agent / Build / Test / Device；
- Evidence；
- Background REWORK；
- Crash / restart recovery；
- Notification。

主窗口关闭后，已授权工程工作可以继续；重新打开后恢复 Project / Goal / Design / Evidence / Layout，而不是恢复一段聊天记录。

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

这些场景没有发现需要恢复 Web-first、Chat-first 或 Human-as-dispatcher 的 P0 问题。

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

## 9. Human Review 主材料

正式 Review 主材料已经齐备：

1. `HyAgent Desktop 产品演示宣传视频 V3.1`：140 秒动态中文讲解；
2. `desktop-usage-gate-v1.md`：10 项 Desktop Usage Gate；
3. 本 Summary：产品使用方式与 Review 问题。

视频基线目录：

`docs/assets/marketing/video/hyagent-promo-video-v3/`

正式 Review Build 已完成同步抽帧 QC，画面顺序与旁白对应：Desktop/Home → Onboarding → Goal/Design → Engineering/REWORK → Decision → Delivery → Background Continuity → Multi-window/Team → Agent 差异 → Human 角色。

---

## 10. Human 正式 Review 的问题

Human 现在只需要判断：

> **这套 Desktop-first 工作方式，是否就是希望用户未来真正使用 HyAgent 的方式？**

重点不是配色和单个控件，而是判断以下产品关系是否正确：

- Desktop 是正式用户入口；
- Project 是长期工程环境；
- Goal 是用户工作中心；
- Design 在执行前形成并持续可见；
- Human 不负责普通执行调度；
- Decision 是稀缺、高价值打断；
- Delivery 回到真实产品结果；
- Local Runtime 支撑真实本地工程与后台连续性；
- Team/Enterprise 不改变 Desktop / Goal / Acceptance 心智。

若 Human PASS，内部技术架构才恢复 ACTIVE，并必须从这套用户态反推；不能再让某个历史 ADS 实现或某个 Web 技术选择反向改变产品使用方式。
