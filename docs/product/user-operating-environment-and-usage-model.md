# HyAgent 用户态使用环境与使用方式设计 V2

> 状态：**P0 产品设计补充 / DESKTOP-FIRST REWORK ACTIVE**  
> 上游产品定位：`hyagent-product-design-v1.md`  
> 产品形态：`product-form-factor-and-runtime-topology.md`  
> 目的：明确用户在哪里使用 HyAgent、打开产品以后看到什么、从一句需求开始怎样使用、什么时候需要介入、最后怎样验收。  
> 正式入口：**HyAgent Desktop**。Web 不作为主工作空间；Chat 是桌面工作台中的辅助交互能力。

---

## 1. 先把产品使用方式说清楚

HyAgent 最终不能要求用户先理解 ADS、Agent Runtime、Execution Contract、Provider Binding 等内部概念，才能开始使用。

从用户角度，产品应该非常直接：

> **打开 HyAgent Desktop，进入一个真实项目，说清楚自己想解决的问题；查看 HyAgent 对目标和场景的理解；让负责人持续组织工程工作；只在真正需要时做关键决策；最后直接体验交付结果并验收。**

用户态主路径不是：

`打开 Chat → 写 Prompt → 看 Agent 输出 → 再写 Prompt`

而是：

`打开 HyAgent Desktop → 进入 Project → 提出 Goal → 看当前理解/设计 → 系统持续推进 → 必要时做 Decision → 看完整 Delivery → Human Acceptance`

Chat 只是其中一种输入和解释方式，不是整个产品。

---

## 2. 用户到底在什么环境中使用 HyAgent

### 2.1 HyAgent Desktop Workspace

这是所有正式用户面对 HyAgent 的主要工作空间。

用户在这里做：

- 打开/切换项目；
- 创建 Goal；
- 说需求、问题和目标；
- 查看 HyAgent 当前理解；
- 查看 Design Baseline；
- 查看 Goal 当前进展；
- 处理真正的 Human Decision；
- 查看完整 Delivery；
- 最终验收；
- 必要时下钻 Task、Evidence、Change 和执行细节；
- 直接使用 Terminal / Build / Test / Device / Logs 等工程面板。

Desktop Workspace 需要充分利用本地软件能力：文件系统、拖拽、多窗口、快捷键、通知、Tray、第二屏、工作区恢复、本地凭证和设备访问。

### 2.2 本地工程环境

真实工程工作发生在：

- 本地源码目录；
- IDE / 编辑器；
- 编译和测试环境；
- Git / GitHub / GitLab；
- CI；
- 测试机；
- 嵌入式设备；
- 运行环境；
- 部署环境；
- 日志和诊断工具。

HyAgent Desktop 不是与这些系统平行的聊天工具，而是把它们组织到 Project / Goal 工作流中的工程工作台。

### 2.3 Local Background Runtime

为了让长期 Goal 不依赖前台窗口，HyAgent 在本机需要独立于 UI 生命周期的后台运行能力。

它负责 Goal / Design / Project Facts 持久化、Owner continuity、长时间 Agent / Build / Test / Device 工作、Evidence 收集、Provider / Device readback、Background REWORK、Crash/restart recovery 和 Notification。

用户不需要把它理解成“本地服务器”。它属于 HyAgent Desktop 产品的一部分，由安装包和客户端自动管理。

### 2.4 专业能力与项目知识

HyAgent 根据当前 Project 和 Goal 组合 Domain、Scenario、Skill、Pattern、Validation Recipe、Failure Signature、Experience、Project Facts 和 Tool Capability。

用户能查看当前用了哪些专业能力、为什么适用，但默认不需要手工配置一组 Agent。

---

## 3. 三种目标使用环境

### 3.1 Local / 个人工程环境

典型用户：高级开发者、个人项目负责人、需要本地源码和设备访问的工程师。

使用方式：

- 安装并启动 HyAgent Desktop；
- 打开本地 Project；
- Local Background Runtime 自动随产品运行；
- 源码、构建环境、设备凭证可以完全留在本地；
- 可使用本地模型，也可以按策略调用外部模型；
- 真实执行直接作用于本地项目、工具和设备；
- 主窗口关闭后，已授权后台工作可以继续；
- 再次打开 Desktop 后恢复 Goal、工作布局和后台状态。

Local 模式不要求中央 HyAgent Server。

### 3.2 Team / 团队协作环境

正式用户仍然通过 HyAgent Desktop 工作。

团队可以增加 Shared Service，用于共享 Project、Goal、Design Baseline、Decision、Review、Delivery、Evidence metadata、权限与通知。

每个工程师仍可保留自己的本地源码、Build 和 Device 环境。

产品负责人、技术负责人和工程师使用同一个 Desktop 产品，但默认工作面不同：

- 产品负责人更关注 Goal / Decision / Delivery；
- 技术负责人更关注 Design / Review / Architecture Decision；
- 工程师更关注 Work / Engineering Panel / Evidence。

Human 不成为跨机器人工 Dispatcher。

### 3.3 Enterprise / 企业环境

用户仍使用同一个 HyAgent Desktop。

企业侧增加企业身份、项目隔离、组织 Policy、私有模型、Remote Runtime / Executor、企业审计、高可用和多项目治理。

Enterprise 只增强后台和治理，不重新定义用户主入口。

---

## 4. 用户第一次打开 HyAgent

首屏是 HyAgent Desktop Home，不是空白 Chat。

Home 回答：我现在有哪些 Project、哪些 Goal 正在推进、现在有什么事情真的需要我处理、哪些结果已经可以直接体验和验收、哪些后台工程工作还在运行。

首页重点区域：Open / Recent Project、New Goal、需要我决定、等待我验收、正在推进的 Goal、Background Tasks、最近完成的 Delivery、项目风险 / 异常摘要。

“开始聊天”可以存在，但不是产品主入口。

---

## 5. 第一次接入项目

用户可以通过原生桌面操作：

- 拖入本地项目目录；
- 文件选择器打开目录；
- Clone/连接 Repository 后绑定本地目录；
- 导入设计资料；
- 连接 Device / Runtime；
- 加入团队共享 Project。

HyAgent 主动发现产品、模块、Repository、文档、Build/Test、技术栈、CI、Runtime/Device、ADR/Rules、安全边界和可用专业能力。

Human 只确认真正高影响 Unknown，例如哪个分支是当前正式开发事实、源码是否允许发给外部模型、两份冲突设计哪个是 current、某设备是否允许自动刷写。

Onboarding 完成后进入 Project Workspace，不进入“配置中心”。

---

## 6. 提出一个新需求怎么用

Human 可以直接在 Goal Workspace 或 Assistant Panel 输入需求，也可以拖入 Screenshot、File、Prototype、Log、Recording。

这些先成为 Requirement Evidence。

Goal Workspace 首先展示原始表达、当前理解、目标用户、Current / Desired State、用户场景、Scope / Non-goals、Constraints、Human Acceptance 和仍会改变设计的 Unknown。

不是立刻显示“已创建 8 个 Task”。

负责人继续完成 Silent Dimension Discovery、Impact Reconciliation 和 Design Baseline。

Human 可以随时纠正，但普通 Goal 不要求每一步点击“批准”才能继续。

---

## 7. 日常怎么知道系统没跑偏

Goal Workspace 固定保持四类对照：Human 原始需求、HyAgent 当前理解、Current Design Baseline、当前真实交付状态。

Desktop 可以让这四类内容以 Split / Compare / Tab 方式组织，而不是要求 Human 阅读聊天历史。

---

## 8. 系统什么时候打断 Human

只有真正影响产品范围、体验方向、长期架构、安全、高风险不可逆操作、Acceptance 冲突或无法恢复的关键业务事实，才进入 Decision Center。

Decision 卡片必须包含问题、为什么现在必须决定、选项、影响、Owner 建议、建议理由和不决定的后果。

Build failed、test failed、普通 Agent retry、ordinary REWORK 都不应频繁打断 Human。

---

## 9. 用户怎样看工程进展

默认看完整用户场景，而不是 Task 百分比。

需要时可以展开 Desktop 底部 Engineering Panel 查看 Work / Task、Action / Execution、Terminal、Build、Test、Device、Logs、Change、Validation、Evidence 和 Review。

原则：默认折叠复杂度，但专业工作和真实性永远可以下钻。

---

## 10. 工程师怎么用 HyAgent

一线工程师可以把 HyAgent Desktop 当成工程工作台，而不是 Agent 聊天软件。

当工程师作为 Executor 时，看到为什么做、Scope、Current Baseline、可修改范围、Project Context、可用工具、Validation、Evidence、Stop Conditions，以及本地工程面板。

工程师可以直接使用 Terminal / Build / Test / Device，并把真实结果挂回当前 Work / Goal。

不需要先阅读超长聊天恢复上下文。

---

## 11. 技术负责人怎么用

主要在 Goal / Design、Decision Center、Review 和 Engineering Drill-down 工作。

Desktop 允许并排查看 Design、Diff、Evidence、Project Files、Preview 和 Architecture Decision。

技术负责人不做所有 Executor 的人工 Dispatcher。

---

## 12. 产品负责人怎么用

主要使用 Home、Project、Goal、Decision、Delivery & Acceptance。

关心 Goal 是否解决用户问题、当前理解是否正确、场景是否可用、哪些事项需要业务取舍、当前版本是否值得真实使用。

不需要长期停留在 Task / Terminal 页面。

---

## 13. 用户最终怎么验收

Delivery & Acceptance 首先给 Human 看真实结果：可直接操作的产品、Preview / Demo、目标设备、Before / After、视频 / 截图、实际性能 / 诊断结果。

Desktop 可以把真实目标产品 Preview、Design 对照、Evidence 和 Acceptance Checklist 放在同一个工作布局中。

Human 最终操作：Accept、Reject + Feedback、Request Scope Change、Postpone。

Reject 后反馈重新进入 Requirement Evidence，由负责人判断应回到需求、设计、实现、Scope 还是 Acceptance 层。

---

## 14. 后台持续工作

关闭 Desktop 主窗口时，用户必须明确知道是否继续已授权 Background Work、哪些 Work 会暂停、是否有高风险 Device/Deploy 操作正在运行。

可以通过 Tray / Background Task Center / Notification 表达。

重新打开 Desktop 后，Goal、Design、Progress、Layout 和 Background Task 从持久事实恢复。

---

## 15. 多窗口和多屏

产品设计允许 Secondary Window、Pop-out Preview、独立 Engineering Panel、第二显示器和 Layout Save / Restore。

典型场景：主屏 Goal/Design，第二屏运行产品、Device、Logs 或 Evidence。

这类工作方式是选择 Desktop-first 的重要原因，不应在后续架构中被 Web 页面模型限制。

---

## 16. Web 的位置

当前产品基线不提供 Web 作为正式主工作入口。

未来如有真实需求，可以评估 Web Companion：Chat、通知、只读状态、简单 Decision/Acceptance、组织 Dashboard。

但 Desktop Workspace 不迁就 Web 限制，也不形成两套核心产品语义。

---

## 17. 一个用户真实的一天

09:10，用户打开 HyAgent Desktop。Home 显示：Huayan 有一个 Goal 正在推进；HyRemoteView 有一个结果等待验收；需要我决定 1 项；后台有若干 Work 正在运行。

09:15，用户进入 Huayan Goal，左侧是 Human 原始需求，中间 current Design Baseline 已更新“旧工程兼容”和“自定义模型缺省行为”，右侧 Project Context 给出相关设计和 Skill。没有异议，不需要点继续。

10:40，系统通知进入一个真正的 Decision。用户从通知 Deep Link 到 Decision Center，查看两个方案的 Design / Compatibility 影响后做决定。

下午，底部 Engineering Panel 中发生一次 Build Failure 和两轮 REWORK，负责人和 Executor 持续处理。Human 没有被打断。

用户中途关闭主窗口去开会，后台任务继续。回来重新打开 HyAgent Desktop，原 Goal、布局和进度恢复。

17:20，HyRemoteView Delivery 进入待验收。用户在第二窗口打开真实目标设备画面，与 Evidence/Acceptance Checklist 并排确认原问题消失，然后 Accept。

这一天 Human 真正需要操作的仍然很少，但整个过程发生在一个专业桌面工程环境中，而不是若干 Chat Session 中。

---

## 18. 用户态与内部架构的约束关系

| 用户体验 | 内部架构必须支撑 |
| --- | --- |
| Desktop 是正式入口 | Native/desktop product boundary |
| Chat 只是面板 | canonical Goal/Design/Decision/Delivery facts |
| 关闭窗口后台继续 | Local Background Runtime |
| 项目/Goal/布局恢复 | durable local state + workspace state |
| 本地源码/设备直接工作 | local capability / security boundary |
| 多窗口/多面板 | shared current facts / projection |
| Human 不做 Dispatcher | Goal Stewardship / execution coordination |
| Decision 稀缺 | decision classification / authority |
| Delivery 并排看真实产品 | preview/target/evidence integration |
| Team 仍然 Desktop-first | optional shared service |
| Local 无中央 Server 也可用 | local-first core |

如果内部架构不能解释它服务哪一种用户体验，就不应该因为“架构完整”存在。

---

## 19. Slice 0 的真实产品使用方式

Slice 0 用户必须真实完成：

1. 安装并打开 HyAgent Desktop；
2. 打开一个真实本地 Project；
3. 看见自动发现的 Project Facts；
4. 创建真实 Goal；
5. 看见 current understanding 和 Design Baseline；
6. 不管理底层 Task，让 Owner 持续推进；
7. 经历一次普通 REWORK 而无需 Human 点继续；
8. Engineering Panel 展示真实 Build/Test/Evidence；
9. 关闭并重开主窗口后状态恢复；
10. 如有真正 Decision，在 Decision Center 处理；
11. 收到完整 Delivery；
12. 在 Desktop 中打开真实产品/设备/Preview 验收；
13. Accept / Reject 形成正式结果。

这才是 HyAgent Slice 0 的用户态成功条件。
