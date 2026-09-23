# HyAgent 用户态产品架构 V2

> 状态：**DESKTOP-FIRST / USER-STATE REWORK ACTIVE**  
> 上游产品基线：`hyagent-product-design-v1.md`  
> 产品形态：`product-form-factor-and-runtime-topology.md`  
> 目的：从用户真实工作方式出发，定义 HyAgent Desktop 的产品表面、工作区、窗口关系、专业工程下钻和与本地/团队运行环境的连接方式。  
> 注意：本文是用户态产品架构，不做 Desktop Framework、数据库、IPC、Server 技术选型。

---

## 1. 产品入口已经明确

HyAgent 的正式用户入口是 **HyAgent Desktop**。

它不是 Web Workspace 套壳，也不是以 Chat 为中心的桌面聊天应用。

用户打开 HyAgent 后进入的是一个长期软件工程工作台：

> **以 Project 为环境，以 Goal 为工作中心，以 Design Baseline 保持理解一致，以 Desktop 工具面连接真实工程环境，以 Decision 控制 Human 打断，以 Delivery 完成真实产品验收。**

Chat 只是其中一种输入、追问、解释和临时探索方式。

---

## 2. 用户态总体架构

```mermaid
flowchart LR
    H[Human\n产品负责人 / 技术负责人 / 工程师]

    subgraph D[HyAgent Desktop]
      NAV[Project / Goal Navigation]
      MAIN[Main Workspace\nHome / Goal / Design / Decision / Delivery]
      CTX[Context & Assistant\nChat / Facts / Skills / Evidence]
      ENG[Engineering Panel\nTerminal / Build / Test / Device / Logs]
      BG[Background Tasks\nNotifications / Restore]
    end

    subgraph L[Local Engineering Environment]
      SRC[Source / Docs]
      IDE[IDE / Editor]
      TOOL[Build / Test / Toolchain]
      DEV[Device / Runtime]
      GIT[Git / Provider]
    end

    subgraph S[Optional Shared Service]
      SH[Shared Project / Goal / Design / Decision / Review / Delivery]
    end

    H <--> D
    D <--> L
    D -.Team / Enterprise.-> S
```

用户心智只有一个产品：**HyAgent Desktop**。

Local Runtime 和 Shared Service 是支撑产品连续性与协作的运行能力，不是第二套用户产品。

---

## 3. 主窗口结构

V2 用户态架构采用“专业桌面工作台”而不是“Dashboard + Chat”。

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ HyAgent Desktop  | Project / Goal | Global Search | Command | Notifications │
├────────────────┬─────────────────────────────────────┬───────────────────────┤
│ Navigation     │ Main Workspace                      │ Context & Assistant   │
│                │                                     │                       │
│ Home           │ Home / Project / Goal / Design      │ Current Understanding │
│ Projects       │ Decision / Review / Delivery        │ Project Facts         │
│ Goals          │                                     │ Chat                  │
│ Decisions      │ 支持 Tab / Split / Compare           │ Skills / Evidence     │
│ Delivery       │                                     │                       │
│ Engineering    │                                     │                       │
├────────────────┴─────────────────────────────────────┴───────────────────────┤
│ Engineering Panel: Terminal | Build | Test | Device | Logs | Background     │
├──────────────────────────────────────────────────────────────────────────────┤
│ Status: Project | Branch/Target | Runtime | Device | Background Work | Sync  │
└──────────────────────────────────────────────────────────────────────────────┘
```

具体视觉比例后续由高保真原型确定，但产品职责保持：

- 左侧：长期工作对象导航；
- 中央：真正的 Goal / Design / Delivery 工作；
- 右侧：上下文和对话，不抢占主工作面；
- 底部：专业工程执行与观察；
- 状态栏：让用户知道当前操作作用在哪个真实工程环境。

---

## 4. Home：打开桌面软件后首先看到什么

Home 回答的不是“最近聊了什么”，而是：

- 现在什么真的需要我决定；
- 什么已经可以验收；
- 哪些 Goal 正在推进；
- 哪个 Project 存在高风险或阻塞；
- 哪些后台任务仍在运行；
- 最近有哪些真实交付。

Home 同时提供：Open Project、New Goal、Resume Workspace、Recent Project、Background Tasks、Notifications。

用户从 Home 进入工作，不从“新建聊天”开始工作。

---

## 5. Project Onboarding：桌面端应充分利用本地环境

Project Onboarding 是 Desktop-first 最明显的优势之一。

用户可以：

- 拖入一个本地目录；
- 通过原生文件选择器打开 Project；
- 打开最近工作区；
- 连接一个远程 Repository 后选择本地工作目录；
- 导入设计资料；
- 连接设备/Runtime；
- 加入团队共享 Project 并绑定自己的本地工程环境。

HyAgent 主动发现 repositories、modules、build system、test entry、toolchains、runtime/device、docs / ADR / project rules、Git provider、security boundary、existing Goal/Design 和 applicable Domain / Skill。

用户看到的是“已发现 / 需要确认 / 以后再补”。不把可机器发现的信息做成表单让 Human 填。

---

## 6. Project Workspace：长期项目工作台

Project Workspace 回答：

> “这个工程现在真实是什么，我在什么环境里工作？”

Desktop 允许它同时展示产品事实和本地工程事实：产品定位 / Current Slice、Goals、Design / ADR、Modules、Repositories、Local Workspace、Build / Test、Toolchain、Device / Runtime、Project Rules、Security Boundary、Domains / Skills、Known Failures / Risks 和 Team Sync（如果启用）。

用户修正 Project Fact 时，不需要重新写 Prompt。

---

## 7. Goal Workspace：HyAgent Desktop 的核心页面

Goal Workspace 要像工作台，而不是一篇报告。

```text
┌───────────────────────────────────────────────────────────────┐
│ Goal: 模型组件拖入后自动形成实例、绑定和默认动作    [阶段状态] │
├────────────────────────────┬──────────────────────────────────┤
│ Human 原始需求             │ HyAgent 当前理解                 │
│ 保留原文 / 截图 / 文件      │ 问题 / 用户 / Desired State      │
├────────────────────────────┴──────────────────────────────────┤
│ User Scenarios | Scope | Non-goals | Constraints | Acceptance │
├───────────────────────────────────────────────────────────────┤
│ Current Design Baseline                                      │
│ 可编辑 / 可对照 / 可查看版本变化                              │
├────────────────────────────────────┬──────────────────────────┤
│ 场景级工程进展                     │ Decision / Risk          │
│ 完成 / 验证中 / REWORK             │ 只放真正需要 Human 的项   │
└────────────────────────────────────┴──────────────────────────┘
```

Goal 可以与 Design、Project File、Diff、Preview、Evidence、Runtime / Device view 形成 Split View。用户可以保存工作布局，下次进入同一 Goal 恢复。

---

## 8. Chat 的正确位置

Chat 默认存在于右侧 Assistant Panel 或可弹出的 Secondary Window。

适合：输入需求、补充背景、追问设计理由、解释 Evidence、临时探索、请求 Owner 说明下一步。

Chat 不负责保存 Goal 状态、替代 Design Baseline、保存 Decision、承担 Evidence、表达最终 Delivery 或形成 Task database。

产品原则：

> **对话可以浮动，工程事实必须落在工作区。**

---

## 9. Requirement & Design 工作方式

Human 提出 Goal 后，系统不直接切到 Task。

中央工作区先显示原始需求、当前理解、Target User、Current / Desired State、User Scenarios、Scope / Non-goals、Constraints、Acceptance 和 Unknown / Decision。

负责人完成 Impact Reconciliation 后更新 current Design Baseline。

桌面端允许原始需求与 current understanding 并排、Design 与相关文件/截图并排、新旧 Design diff、引用本地文件而不要求上传云端，以及拖拽现场截图/日志直接形成 Requirement Evidence。

---

## 10. Engineering Progress：默认看场景，专业用户可下钻

Human 默认看用户场景是否完成、当前风险、是否 REWORK、是否有 Decision、是否接近 Delivery。

例如：拖入模型组件已完成、默认实例形成已完成、默认绑定可编辑验证中、Runtime 消费已完成、旧工程兼容 REWORK、自定义模型缺省行为等待 Decision。

工程人员可以展开下方 Engineering Panel：`Work / Action / Execution / Change / Validation / Evidence`。

这样既不把 Human 淹没在底层细节中，也不把专业用户限制成黑盒使用。

---

## 11. Engineering Panel：Desktop 的关键产品力

底部工程面板是正式专业能力，建议包含 Terminal、Build、Test、Device、Logs、Background Tasks、Problems 和 Evidence Capture。

用户可以展开/折叠、拖动高度、独立成窗口、固定到第二屏、从失败日志跳到对应 Work/Evidence、从 Device 状态跳到相关 Goal，并可手工接管需要 Human Engineer 的 Action。

这部分是纯 Web 方案难以提供同等级体验的关键原因之一。

---

## 12. Decision Center：稀缺的人类注意力入口

Decision 可以从系统通知、Home 或 Goal 进入。

每个 Decision 显示问题、为什么负责人不能自行合法决定、为什么现在必须决定、选项、产品/架构/范围/风险影响、Owner Recommendation、Evidence 和不决策的后果。

桌面端可以 Side-by-side 比较方案，打开相关 Design / Diff / Preview，完成决定后回到原工作布局。

---

## 13. Delivery & Acceptance：Human 先看真实产品

Delivery 在 Desktop 内形成专业验收工作台。

先看真实结果：可运行产品 Preview、本地/远程 Demo、目标设备、Before / After、Screenshot / Recording、Runtime、性能/诊断结果。

再看设计对照：原始 Goal、Accepted Design、完成用户场景、Non-goals、已知限制。

最后看工程证据：Change、Validation、Evidence、Review、Engineering Acceptance、Remaining Risk。

Human 操作保持：Accept / Reject + Feedback / Scope Change / Postpone。

桌面端可将目标产品 Preview、Evidence 与 Acceptance Checklist 并排，减少用户在多个浏览器、终端和文件之间来回切换。

---

## 14. Background Continuity

用户关闭主窗口时，HyAgent 必须明确显示当前后台行为：停止未完成工作，或最小化到 Tray 并继续已授权后台 Work；某些高风险 Device/Deploy Action 可以要求关闭窗口时暂停。

默认策略后续细化，但不能发生“关窗口后工作悄悄消失”。

再次打开 Desktop 后，Project、Goal、Layout、Background Task、Notification、current Design / Decision 都从正式事实恢复，而不是依赖旧 Chat Session。

---

## 15. 多窗口与多屏

HyAgent 面向复杂工程工作，Desktop V1 设计需要保留 Secondary Window、Pop-out Preview、Pop-out Engineering Panel、多显示器和 Layout Save / Restore。

不要求 Slice 0 一次实现全部，但产品信息架构不能假设永远只有单一页面。

典型双屏：主屏用于 Goal / Design / Decision；第二屏用于目标产品 Preview / Device / Logs / Evidence。

---

## 16. Local、Team、Enterprise 的用户体验

**Local：** “HyAgent 就是我开发机上的软件工程工作台。”所有核心产品能力可以本机使用，不需要中央 Server。

**Team：** “每个人都在自己的 HyAgent Desktop 中工作，但共享同一个 Project / Goal / Design / Decision / Review / Delivery。”工程师本地源码/设备可以保持独立。

**Enterprise：** “还是同一个 HyAgent Desktop，只是身份、策略、审计、知识和远程执行由企业平台支撑。”

三种模式不是三套 UI。

---

## 17. Shared Service 在用户态的存在感

Shared Service 不是用户每天打开的后台管理网站。

它只通过 Team Sync、远程成员、Shared Goal / Decision、Remote Executor、Organization Policy、Knowledge / Experience Sync、Audit / Permission 等能力体现。

如果 Team 用户需要先进入一个 Web Portal 才能开始工作，说明产品重新分裂成两套入口，应避免。

---

## 18. Web 的后续边界

Web Companion 可以未来独立评估，但当前不是核心工作入口。

可能适用于 Chat、通知、只读状态、简单 Decision、简单 Acceptance 和组织 Dashboard。

它不作为当前 Slice 0 设计约束，也不能要求 Desktop UI 迁就浏览器限制。

---

## 19. 用户态对内部架构的硬约束

| 用户体验 | 内部必须支撑 |
| --- | --- |
| Desktop 关闭后继续后台工作 | Local Background Runtime + durable state |
| Project/Goal/布局恢复 | local persistent facts + workspace state |
| 多面板/多窗口共享 current facts | consistent local state / projection |
| 本地源码不出网 | local tool/model/execution boundary |
| Project 直接访问 Build/Test/Device | native local capability integration |
| Chat 不承担事实 | canonical project/goal/design facts |
| Human 不做 Dispatcher | Goal Stewardship + execution coordination |
| Decision 只在必要时出现 | authority + decision classification |
| Preview/Evidence 并排验收 | Delivery aggregation + target integration |
| Team 仍用 Desktop | optional shared service + local runtime federation |
| Local 不依赖中央 Server | offline/local-first core capability |

内部组件如果不能服务这些体验，就不能因为“架构完整”存在。

---

## 20. Slice 0 用户态最小闭环

Slice 0 至少真实完成：

1. 安装并启动 HyAgent Desktop；
2. 打开一个已经存在的本地 Project；
3. Desktop 自动识别基本 Project Facts；
4. Human 创建真实 Goal；
5. Goal Workspace 显示原始需求和 current understanding；
6. 形成 current Design Baseline；
7. 后台完成至少一次真实工程执行；
8. 发生一次普通 REWORK，Human 不需要点继续；
9. Engineering Panel 可以看到真实 Build/Test/Evidence；
10. 关闭/重开主窗口后 Goal 与后台状态恢复；
11. 形成真实 Delivery；
12. Human 在 Desktop 中进入实际产品/设备/Preview 验收；
13. Accept / Reject 能进入正式 Goal lifecycle。

这比“后端 API 跑通”更能证明 HyAgent 产品成立。

---

## 21. 当前状态

产品形态已经由 Human 明确：**Desktop-first**。

当前用户态继续 REWORK 的重点：Desktop 主窗口高保真、Home、Project Onboarding、Goal / Design、Engineering Panel、Decision Center、Delivery / Acceptance、Background / Tray / Restore、Team Desktop collaboration，以及宣传视频 V3。

这些稳定后，才重新进入内部 Architecture Gate。
