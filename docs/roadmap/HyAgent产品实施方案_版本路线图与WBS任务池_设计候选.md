# HyAgent 产品实施方案、版本路线图与 WBS 任务池（设计候选）

> **状态：DESIGN CANDIDATE / TASK POOL CANDIDATE / NO NEW IMPLEMENTATION AUTHORIZATION**
>
> **基准日期：** 2026-12-13
>
> **权威入口：** GitHub skawu/HyAgent #149（正式设计基线、授权与纠偏）、#155（首个 Windows 试用交付门）、#151（WK-03）、PR #158（完整技术方案候选）。
>
> 本方案以已批准《产品设计说明书》V2、《总体架构设计说明书》V3、《开源复用与技术选型报告》V8 和《完整产品工程实施方案》V5 为正式输入；吸收 #149 2026-12-12 最新用户价值与技术路线重审。本文是实施计划和 WBS 候选，不修改正式原件、不解除现有门禁、不扩大任何代码授权。

---

## 最新权威状态校正（2026-12-13）

本节优先于历史状态摘要，按 #149 最新有效决定及其已批准评论核正；只更新事实状态，不修改任何批准范围：

- **SRS / F-01：** Human 已于 R101 明确暂停 SRS 编制。R100/R139 状态记录显示 V19 是最新独立重编评审候选，统计为 25 UC、159 FR/159 AT、65 BR、20 NFR、11 E2E；其中 147 组既有 FR/AT 加 12 组 R92 新增候选。V19 不是 V8 原始 DOCX 的编辑副本，整份 SRS 未获批准；本轮未取得 V19 DOCX 原始字节，不能声称逐条追溯完成。只允许只读来源/状态核验，不恢复 SRS 编制。
- **V22 / F-02：** R114 已核验当前可访问的 Library、已连接 Drive、GitHub 默认分支和历史来源线索，未找到可证明同版的正式 V22 原件；结论为 NOT_LOCATED_IN_ACCESSIBLE_SURFACES_NOT_PROOF_OF_NONEXISTENCE。不得重复相同搜索；只有出现新的真实原件或访问权限才重启逐屏核验。
- **F-03：** R110 已获 Human 正式认可的五项工程合同内容；完整《工程实施方案》V5 内容又于 R139 获 Human 正式批准，绑定 SHA 4ed679ce6a606e9ba6a3443234ff91da34bc4a7de809e0e419a843aa2b7dab96。V5 的 Windows WPS/OfficeKit 实机签发仍未完成。F-03 合同批准不等于 G5 或产品代码授权。
- **F-04：** R113/R116 已批准相应质量设计目标、量化测量合同和首次用户样本设计；实际性能/用户测量仍未执行。AT-23-01 导航层级候选仍因 V22 原件和正式批准缺失而阻断，不得写成已通过。
- **F-05/G5：** 仍为 NOT_AUTHORIZED。WK-03 的有限例外和 C1 的条件批准不得扩展为 WK-04+ 或全产品代码授权。
- **WK-03 / #151 / PR #152：** exact HEAD b95feb375d79781f01d378914a8a2f4d35d59c1c 已有 Windows x64 107 项、Linux x86_64 115 项真实机器测试回执，均零失败、fmt/check/test/clippy 命令退出码为 0；状态仍为 MACHINE_COMMANDS_EXIT_ZERO_PENDING_INDEPENDENT_REVIEW。#152 的原始证据脱敏导出请求尚无回执；不重跑测试，先完成原始证据独立复核。
- **C1 / #155：** Human 条件批准仍有效，但 IMPLEMENTATION_NOT_ADMITTED；前置是 WK-03 原始证据独立复核和唯一集成分支协调。现有 #152/#154/#156 不得改写或擅自合并。
- **执行环境：** 私有 GitHub Actions CI 禁用；测试 VM 暂缓。不得把旧环境缺工具链记录覆盖 11 月 28 日已完成的真实 Windows/Linux 机器回执。

## 1. 执行结论

### 1.1 产品方向判断

HyAgent 的产品方向正确，无需推翻完整产品定位。真正需要纠正的不是“产品要做什么”，而是如何把完整设计转化为真实用户能够持续使用的产品体验，以及如何避免技术架构反过来绑架产品。

HyAgent 应当是：

**一款由 AI Owner 持续承担软件研发目标责任、组织现有 AI 助手和工程工具协作、在受控本地/远程环境中完成真实工程工作，并以可核验成果交付的软件研发工作空间。**

它不是：
- 仅集成聊天窗口的 IDE；
- 只负责启动、监视和排列 Coding Agent 的管理面板；
- 要求用户手工选择“架构师/开发/测试”角色并协调消息的 Agent 编排器；
- 只生成代码、不负责构建测试和交付的代码生成器；
- 以任务对象、审批表单、日志和治理流程取代实际研发成果的工程管理系统。

### 1.2 产品审查结论

产品设计 V2 覆盖完整生命周期。V5 将工程合同映射到 WK-01～WK-12、25 UC 和历史 147 组 FR/AT。后续 SRS V19 状态记录为 25 UC / 159 FR / 159 AT / 65 BR / 20 NFR / 11 E2E 候选（147 组既有 +12 组新增候选）；SRS 仍暂停且未批准，不能把候选数量当作正式基线。

本轮未发现需要推翻产品设计的根本性方向错误，但发现以下落地风险必须纳入实施合同：

1. **产品入口必须真正 Goal/Outcome-first。** 用户打开应用首先看到项目目标、进展、风险、待决和成果；代码编辑器是深度工作面，而不是默认产品心智。
2. **Owner 必须替用户承担日常研发组织。** 用户不应手动拆任务、挑选 Agent、搬运聊天记录、追问进度或逐个确认普通动作。
3. **完整生命周期必须是连续工作流。** 需求、产品设计、架构、实现、测试、审查、交付和维护围绕同一项目/目标衔接；不强制所有任务走固定线性流程。
4. **Agent 团队是系统内部资源，不是用户必须管理的组织。** 简单任务由 Owner 或单一执行者完成；复杂任务才动态并行。
5. **用户只看到必要的业务语义。** Goal、WorkItem、Attempt、Evidence 等是内部一致性对象，不应成为普通用户必须学习的导航和操作术语。
6. **真实进度必须可证明。** 需求理解、执行中、测试中、Review、交付、正式接受是不同状态；模型自述、工具 ACK、CI 绿灯不能代替业务验收。
7. **首个试用必须证明 HyAgent 的核心价值。** 普通文件查询或人工完成的动作不能证明 AI Owner 协作能力。建议以真实 Owner→Executor→代码差异→测试→Review/Evidence→重启恢复作为首个试用核心旅程；该强化条款目前仍是 #155 评论中的验收候选，尚未修改正式门禁。
8. **资源和成本必须前置透明。** 优先复用用户已经拥有的 Agent/模型认证与订阅；明确真实账号、模型、计费来源、估算/实际/未知费用，不得静默替换。
9. **治理应内嵌，不应成为产品负担。** 低风险、已授权工作自动推进；重大设计、不可逆操作、权限/费用变化和正式验收才需要用户决策。

### 1.3 竞争价值假设

HyAgent 的差异化不能以“支持更多 Agent”作为结论。必须验证以下组合是否比直接使用原生 Coding Agent 更有价值：

- 持续项目 Owner，而不是单次会话；
- 跨 Harness 的助手选择和结果综合；
- 需求/设计到工程交付的生命周期；
- 对真实项目、代码、环境和历史决策的持续理解；
- 本地/远程执行统一管理；
- 质量、权限、费用和交付证据可追溯；
- 失败、断网、重启后仍能正确恢复。

价值验证统一比较同一任务下的原生 Agent 使用方式与 HyAgent 协作方式，观察最终质量、完成时间、Human 介入、返工、费用、恢复和安全负例。

---

## 2. 实际用户与典型旅程

### 2.1 用户类型与主要目标

| 用户类型 | 主要目标 | 主要关注 | 不应承担 |
|---|---|---|---|
| 个人研发者 | 快速完成真实软件工程目标 | 目标理解、代码结果、测试、费用、环境 | 手工管理多个 Agent 和上下文 |
| 技术负责人/项目负责人 | 掌握项目进展并处理重要决策 | 目标完成度、依赖、风险、质量、资源 | 逐条跟踪 Agent 调用 |
| 产品/架构人员 | 将业务意图转化为可执行设计 | 需求理解、方案比较、设计基线、变更影响 | 在多个工具间重复搬运资料 |
| 测试/质量人员 | 独立验证成果并控制交付风险 | 测试范围、真实环境、证据、缺陷和验收 | 依赖执行者自报成功 |
| 团队/企业管理者 | 控制身份、资源、费用和数据边界 | 成员、策略、预算、审计、部署和数据位置 | 介入每个普通研发任务 |

### 2.2 端到端用户旅程

| 旅程 | 用户动作 | HyAgent 应承担的工作 | 用户看到的结果 |
|---|---|---|---|
| 首次使用 | 安装、启动、接入已有工程和 Agent | 环境发现、仓库识别、能力检测、认证状态核对、权限/费用说明 | 哪些资源已连接、哪些能力可用、哪些未知 |
| 提出目标 | 自然语言描述目标、约束和期望结果 | 结合项目上下文理解意图，提出必要澄清，形成验收条件 | 可读的目标理解、范围、假设和下一步 |
| 需求/设计 | 讨论需求、产品方案、架构和变更 | 分析影响、组织方案比较、维护设计版本和待决事项 | 可审查的需求/设计成果和决策依据 |
| 研发组织 | 用户确认必要决策 | Owner 自动拆分依赖、选择能力和执行者、安排并行 | 工作计划、预计资源、当前执行状态 |
| 工程执行 | 用户查看或干预 | 准备工作区、按授权执行、回收代码/工具/环境事实 | 真实代码差异、运行状态和执行结果 |
| 质量验证 | 用户查看测试和 Review | 按需求组织测试、独立核验、处理失败和返工 | 通过/失败/未知的证据和影响范围 |
| 交付 | 用户审查成果并作正式接受 | 形成制品、文档、版本和交付清单 | 可下载/可安装/可复核的交付物 |
| 持续维护 | 用户提出新问题或继续工作 | 继承有效上下文，识别变更影响，复用已验证经验 | 连续的项目状态和后续工作 |

### 2.3 推荐的用户工作空间

产品主导航以用户任务为中心，避免将内部服务拆成一堆管理页面：

1. **项目与目标**：项目状态、目标、下一步、风险、待决和成果。
2. **需求与设计**：需求理解、原型、架构方案、设计决策和版本差异。
3. **工作执行**：当前工作、执行者、进度、代码差异、终端、构建和测试。
4. **质量与交付**：验收条件、独立验证、证据、制品、发布和已知问题。
5. **资源与设置**：已有 Agent/模型发现、连接状态、账号、权限、费用、数据位置和组织策略。

AI 团队视图应作为目标工作区中的上下文面板或可展开详情，不应强迫用户先进入“团队管理”选择多个 Agent 才能开始工作。

### 2.4 关键交互规则

- 一个自然语言输入可同时包含目标、问题、约束、纠错和决定；系统应保留原话和修订来源。
- 只追问影响范围、权限、费用、不可逆结果或重要设计的必要信息。
- 项目接入先识别事实，不因发现目录或 Agent 进程就自动授权。
- 普通进度聚合展示；真正需要决定的事项单独呈现，并说明不决定的影响。
- 用户说“继续”时，Owner 应先检查既有目标和可推进工作；不得机械新建任务或把“继续”解释成扩大授权。
- 用户可以随时查看 Agent、模型、执行环境、费用和详细日志，但普通用户默认无需阅读底层协议和内部状态。
- UI 不允许以静态数据、假进度或不可执行按钮伪装产品能力。

---

### 2.5 Code-OSS 当前能力边界（PR #156 精确源码只读核查）

核查基线：PR #156 exact HEAD `9797542018aaa666ff414110b05bd7e463cab825`；上游 Code-OSS 固定版本 1.149.0，commit `d8b0b6fc93e3027e3dae61d348d73f8b3f33c59c`。本节是源码能力边界审查，不是 Windows 构建/运行或用户体验验收。

| 能力域 | Code-OSS 平台可复用能力 | 当前 HyAgent 候选的实际接入 | 产品边界判断 |
|---|---|---|---|
| 桌面宿主与发行 | 可复用 Electron 桌面壳、Workbench、扩展宿主及官方 Windows 打包流程 | #156 提供精确上游 checkout 检查、产品身份覆盖、内置扩展注入和 Inno Setup 构建脚本；脚本当前声明 `PREPARED_SOURCE_NOT_COMPILED_NOT_RELEASE` | 复用桌面/编辑器平台，不代表已有可安装制品或产品已运行 |
| 用户界面 | Workbench 可提供 Activity Bar、Views、Editor、Diff、Terminal、SCM、Command Palette、Webview 等扩展面 | 当前只注册 `hyagent.prototype.open` 命令并打开一个 WebviewPanel；没有注册自有 Tree/View/Custom Editor Provider | 当前产品主体验仍由 Webview 原型承载；后续按真实用户旅程决定哪些留在 Workbench、哪些属于 HyAgent 自有界面 |
| 工程接入 | 扩展 API 可读取当前 Workspace Folders、文件系统元数据并调用原生 Editor | 当前仅读取已打开根目录的顶层名称/类型和 Git 扩展只读摘要；用户显式点击后交给原生编辑器打开文件 | 适合作为工程编辑/只读观察入口；不是完整仓库/Worktree 身份或写入租约实现 |
| 项目与目标事实 | Workbench 不应成为工程业务事实权威 | #154/#156 的 Goal、WorkItem、Agent、预算和证据均为本地演示数据；当前扩展没有 Rust IPC/sidecar 客户端；#152 的 `create_project` 仍每次创建新 ID，Workspace Binding 尚未接入 | 真实项目绑定和目标事实必须由 Core 提供，不能用 Webview/localStorage 自行生成 |
| Owner 与 Agent | 扩展宿主可承载与外部 Agent Host 的适配，但不等于 Owner Runtime | 当前无真实 Agent Host/AHP 会话、无模型调用、无任务派发和结果回收；“持续负责人活动”只是原型视图 | Owner Intelligence 与 Agent Host 是独立产品子系统，不能因采用 Code-OSS 就自动获得 |
| 执行与权限 | 原生 Terminal/SCM 能力存在，但使用它们仍需 HyAgent 权限与执行边界 | 当前扩展不创建 Terminal、不执行 Shell、不写 Git、不派发 Agent；原型编辑保存只进入本机演示缓冲 | 真实执行必须经 Core Broker/Execution Guard；不能把原生终端可用当作 HyAgent 已具备受控执行 |
| 持久化与恢复 | Code-OSS 提供用户级存储扩展点 | 当前 `local-state.js` 使用 localStorage，数据标记为 `LOCAL_DEMO_DATA_ONLY`；不连接 Rust Store，也不提供权威跨会话工程恢复 | 本地演示状态与工程事实严格分离；真实恢复依赖 Core 事务和 Owner Runtime checkpoint |
| 质量、权限、费用、证据 | Workbench 可呈现状态和报告 | 当前均为演示/占位；无真实授权、预算账本、Acceptance 或 Evidence 权威服务 | 必须由 WK-03/04/06/09/10 等工作包接入，不能通过静态页面宣称已实现 |

#### 从用户旅程得出的结论

1. 当前原型默认进入“工作总览”，顶层分为“工作/工程/设计/验证/管理”，并把 Agent/模型、预算和权限放在管理域；这是 Goal-first 信息架构的有效候选，不需要因为采用 Code-OSS 而退回 IDE-first。
2. 原型已明确显示“离线交互演示/无真实连接”“本机演示数据”“授权未核验”“不执行写入/派发/付费”，这有助于避免把演示冒充真实业务；这些提示必须在真实集成后按实际状态替换，不能永久保留为产品功能。
3. “持续负责人活动”、目标进展、风险/待决和交付证据是用户价值核心；当前这些视图仍由静态对象/本地演示状态驱动，没有真实 Owner Loop。
4. 工程编辑、Diff、Terminal、SCM 是深度研发工作面，不应替代目标主页；Agent/模型/权限等内部资源按需展开，不应要求用户手工组织多个助手。
5. 当前静态源码审查不等于 UI 运行评价；V22 原件仍未取得，禁止据此定稿缺失页面、导航层级或逐屏交互。

**结论：** Code-OSS 适合作为当前 C1 已批准的桌面工作台/编辑器宿主候选，复用其成熟工程编辑能力；它不是 HyAgent Owner、工程事实核心、权限执行器或完整业务 UI。当前 #156 是可复用的发行准备与界面集成候选，不是可试用产品。C1 仍须按 #155 完成 WK-03 原始证据独立复核和分支协调后，才进入有限的 Rust Core/Workspace Binding 集成；真实 Agent 派发及外部副作用不属于 C1。

## 3. 技术路线与架构决策

### 3.1 当前技术方案的纠偏结论

PR #158 已按 #149 2026-12-12 最新重审修订，以下均为候选比较，不是已批准最终选型：

| 子系统 | 候选路线 | 当前策略 |
|---|---|---|
| 桌面客户端 | Code-OSS 产品化客户端、Tauri、Electron、Web-first + Local/Remote Host | 同一真实用户旅程对照，不预设胜者 |
| Owner Agent Framework | Mastra、Google ADK 2.0、Deep Agents | 同任务对照；OpenAI Agents SDK 作基准 |
| Durable Execution Runtime | Restate、Temporal、Inngest、框架内建 Workflow/Checkpoint | 长任务 journal/checkpoint、重试、暂停/恢复、幂等、并发和运维 |
| Agent Host | Code-OSS Agent Host/AHP、ahpd SDK、原生 SDK/App Server、ACP | 优先核验现有 Code-OSS Host/AHP；不满足再比较替代 |
| 工程事实核心 | 当前 Rust Core；TypeScript Control Plane 作为比较项 | 当前 WK-03/C1 按既有 Rust 授权继续；替换须正式变更 |
| 执行环境 | Windows/Linux 原生限制、Rootless OCI、gVisor、MicroVM、WSL/SSH | 按信任等级选择，真实验证负例 |
| 模型接入 | Provider 原生 SDK + Adapter/Registry/Router | 保留原生能力，固定实际模型/账号/渠道 |
| 工具接入 | 原生受控 Connector + MCP | 权威写操作走原生 Connector；MCP 不绕过授权核心 |
| 远程 Agent | A2A | 有独立远程 Agent 场景再启用 |
| 专业能力 | Agent Skills | 版本、来源、许可证、权限和验证记录齐全 |

不因 Theia、Mastra、Deep Agents、ahpd 或任何单一技术的新颖性而直接冻结路线。技术选择必须说明用户收益、替代方案、许可证、集成成本、安全边界、资源成本和真实验证证据。

### 3.1.1 桌面客户端路线比较（用户旅程候选，不冻结最终选型）

| 路线 | 用户体验与 IDE 能力 | 本地/远程与跨平台 | 成本、风险和产品边界 |
|---|---|---|---|
| **Code-OSS 产品化客户端** | 直接复用成熟 Workbench、编辑器、Diff、Terminal、SCM、Debug、Extension Host 和原生视图；可通过 Extension API 自定义工作区。Goal-first 首页可以作为产品工作台，不必退回 IDE-first | 本地工程和深度编码体验最强；可接本地/远程 Host，但必须处理 Fork 版本维护和 Host 连接 | 避免重造 IDE；代价是跟进上游、构建依赖较重、Workbench 信息架构受约束。Code-OSS 源码为 MIT，但 VS Code 正式发行版含 Microsoft 专有定制/Marketplace；不能假定 Microsoft Marketplace 和所有 Microsoft 扩展可用于 HyAgent，需采用合规扩展源并逐项核许可证 |
| **Tauri 2** | 可完全掌控 Goal-first 产品 UI；Rust IPC 与现有 Core 语言接近。但没有完整 IDE/调试器/终端/SCM 扩展生态，需自建或外接编辑工作面 | Windows 使用 WebView2，Linux 使用 WebKitGTK；运行时版本/渲染行为受系统 WebView 影响；Rust 后端适合本地服务集成 | 安装体积和资源占用有优势，但需建设编辑器、LSP、Diff、Terminal、Git 和调试体验；Capabilities 必须显式最小授权，不能默认合并过宽 |
| **Electron 自研客户端** | Web 技术栈自由度高，Goal-first UI 易定制；可嵌 Monaco 等编辑组件，但终端、SCM、Debug、扩展和 IDE 生命周期仍需自建 | Windows/Linux 运行行为更一致；Node 生态和原生模块丰富；远程客户端可自行构建 | Chromium/Node 运行时和打包维护成本较高；必须强制 sandbox、contextIsolation、禁用 renderer Node integration、CSP 和安全 IPC；仍需重建大量 IDE 能力 |
| **Web-first + Local/Remote Host** | 统一 Web 产品体验，适合多客户端、团队共享和远程协作；代码编辑/终端/调试通过 Web IDE 或 Host 代理提供 | 远程/多设备最灵活；本地文件、进程、离线和深度 OS 集成必须依赖 Local Host/桌面伴侣；浏览器权限与网络安全成为额外边界 | 有利于后续团队/企业和云端控制面，但必须先建设可靠 Host、身份、凭据、断线恢复和安全通道；不能把浏览器直接当本地执行器 |

#### 同一用户旅程的初步判断

| 用户旅程 | 当前更有优势的路线 | 仍需验证的问题 |
|---|---|---|
| 首次接入本地工程并立即进行真实编码 | Code-OSS | 内置工作台与 Rust Core/Agent Host 的真实集成和安装体验 |
| Goal-first 项目总览、设计决策和质量交付 | Code-OSS 可定制工作台；Tauri/Electron UI 自由度更高 | 是否能用原生 View/Tree/Editor API 避免单一巨型 Webview |
| 深度代码编辑、Diff、Terminal、SCM、Debug | Code-OSS | 上游扩展能力、许可证和产品 Fork 维护成本 |
| Windows/Linux 本地统一执行 | Code-OSS + Core/Execution Node；Tauri 可作为轻壳候选 | Windows/Linux OS Guard、工具链和 WebView 差异 |
| 远程节点、多客户端和团队协作 | Web-first + Remote Host | 身份、租约、断线恢复、远程凭据和多租户隔离 |
| 独立产品 UI 和低资源桌面壳 | Tauri | IDE 能力外接/重建成本，Linux WebKitGTK 兼容性 |
| 完全自主的 Web UI 和统一 Chromium 运行时 | Electron | 包体/内存、原生模块、renderer 安全边界和自建 IDE 成本 |

#### 当前决策边界

1. **首个 Windows Trial 不切换底座。** #155 C1 已条件批准 Code-OSS + Rust Core 有限集成；在当前阶段改成 Tauri/Electron 会丢弃已完成的桌面候选和 IDE 能力复用，造成无必要的路线回退。
2. **Code-OSS 不等于产品本身。** HyAgent 必须拥有 Goal/Owner/工程事实/授权/费用/证据等产品能力；Workbench 只是编辑器和桌面宿主。
3. **优先使用原生 Workbench 扩展面。** 项目/目标导航、活动、资源和状态优先评估 View/Tree/Editor/Command 等原生 API；只有复杂、确有必要的业务表面使用 Webview。Microsoft 官方 UX 指南明确要求 Webview 只在必要时使用，不应成为默认的所有扩展界面。
4. **扩展分发需独立治理。** Code-OSS MIT 不等于 Microsoft Marketplace/所有扩展可自由再分发；采用 Open VSX/自建扩展源或原生 SDK，并逐项检查许可证、认证和供应链。
5. **完整产品保留 Web-first 能力。** 远程/团队/企业客户端可采用 Web-first + Remote Host，与本地 Code-OSS Workbench 共用 Core/Owner/Host 合同；不要求首个 Windows 客户端同时承担所有远程 Web UX。
6. 当前只形成候选比较和架构边界；未运行 Tauri/Electron/Web-first PoC，未测量包体、内存、启动时间和用户任务完成率，不冻结最终产品客户端路线。

官方参考：
- [Code-OSS 与 VS Code 发行差异及 MIT 许可](https://code.visualstudio.com/Docs/supporting/faq)
- [VS Code Extension API](https://code.visualstudio.com/api)
- [Webview UX Guidelines](https://code.visualstudio.com/api/ux-guidelines/webviews)
- [Tauri Capabilities](https://tauri.app/security/capabilities/)
- [Tauri WebView Versions](https://tauri.app/reference/webview-versions/)
- [Electron Process Sandboxing](https://www.electronjs.org/docs/latest/tutorial/sandbox)
- [Electron Context Isolation](https://www.electronjs.org/docs/latest/tutorial/context-isolation)
- [Microsoft Extension Licenses](https://code.visualstudio.com/docs/supporting/oss-extensions)

### 3.2 Owner Agent Framework 对照合同

Mastra、Google ADK 2.0、Deep Agents 与 OpenAI Agents SDK 基准使用相同真实项目、目标、模型能力级别、工具权限和预算，验证：

1. 需求理解与必要澄清；
2. 项目上下文读取与事实引用；
3. 计划质量、依赖识别和单/多执行者选择；
4. 一个真实 Coding Agent 的委派和结果回收；
5. 人工等待、取消、失败、重试和未知副作用处理；
6. 进程终止后的持续 Owner 恢复；
7. 代码质量、测试结果、费用、Human 介入和安全负例。

评价标准以最终工程质量和用户负担为核心，不以 Agent 数量或框架自带功能数量作为胜负依据。

### 3.3 Durable Execution Runtime 对照合同

该层独立比较 Restate、Temporal、Inngest，以及 Mastra Workflow、ADK Resumability、LangGraph Checkpoint 等框架内建路径。它不决定 Agent 如何推理，也不拥有 HyAgent 工程事实和授权。

统一验证：
1. 进程/机器崩溃后，能否从最后已持久化步骤恢复；恢复时哪些 LLM/工具调用会重放。
2. 外部副作用完成但执行结果尚未持久化时，如何避免重复写入；是否支持幂等键、EffectIntent 和对账。
3. 人工审批、长时间等待、外部 Webhook/事件、取消和超时的恢复语义。
4. 并发执行、单目标串行化、跨进程所有权、租约/fencing 和多实例故障。
5. 本地 Windows 桌面、单机服务、远程节点和企业部署的运行/运维成本。
6. 持久化存储、日志保留、可观测性、升级兼容、许可证和商业部署边界。

**特别区分会话恢复、运行恢复和业务恢复。** 只恢复对话/Checkpoint 不等于继续执行；继续执行也不等于外部业务副作用已经正确对账。最终必须用相同故障注入矩阵实测，不能以“支持 Durable/Checkpoint”宣传页判定通过。

### 3.4 Agent Host 对照合同

先核验 Code-OSS 1.149.0 中的 Agent Host/AHP 在当前 Fork 的实际可用性和发行边界，再与 ahpd SDK、原生 SDK/App Server、ACP 比较：

- 真实会话、流式事件、取消、断线重连、恢复和多客户端；
- Windows/Linux 构建与运行；
- Harness/Agent 插件许可、认证和供应链；
- 工具调用能否受 HyAgent Broker/Execution Guard 控制；
- 进程权限、文件/网络隔离、用量采集和证据完整性。

AHP 是 Host 与客户端的会话协议，不是 Owner 工作流；ACP 是 Agent 适配方式，不是工程事实协议；MCP 是工具连接协议，不是 Agent 任务授权；A2A 不强制用于本地 Subagent。

### 3.5 逻辑架构边界

| 逻辑层 | 职责 | 权威边界 |
|---|---|---|
| Product Client | Goal-first 用户体验、代码工作面、决策和交付呈现 | 不保存第二份业务事实 |
| Engineering Core | 项目、Goal、WorkItem、Attempt、Grant、Decision、Evidence、Acceptance、事务和审计 | 唯一工程事实和授权权威 |
| Owner Intelligence / Agent Framework | 需求理解、计划、动态选择、委派、Review、Replan | 只能提交提案/意图，不能越权修改正式事实 |
| Durable Execution Runtime | 持久化运行步骤、等待、重试、恢复、并发和调度 | 只管理执行恢复材料，不拥有 Goal/Attempt/Grant/Acceptance 权威 |
| Agent Host/Harness | 原生 Agent 生命周期、Session、消息、流、取消、恢复 | 不决定 Goal 是否验收 |
| Execution Node | 工作区、进程、网络、资源和 OS 隔离 | 仅按短期授权执行 |
| Connectors | Git、Issue、CI、文档、设计、发布等平台交互 | 外部系统仍是自身数据的权威 |
| Knowledge | 代码/文档索引、项目规则、经验和 Skills | 检索索引是派生数据，不是事实源 |
| Quality & Delivery | 测试、独立 Review、制品、SBOM、交付和验收 | 验收证据与正式接受分离 |

逻辑层可以在合理范围内同进程部署，不为追求微服务而增加复杂度；但授权、工程事实、Owner 推理和 Agent 执行的信任边界必须保留。

---

## 4. 版本路线图（候选）

> 以下版本号仅为规划候选。#155 已明确正式版本号和发布日期尚未批准；未通过正式门禁前不得对外宣称版本已具备发布资格。

| 候选版本 | 产品交付目标 | 核心用户旅程 | 必须通过的交付门 |
|---|---|---|---|
| **0.1.0 Windows Trial** | 可独立安装、运行和体验的 Windows x64 试用产品 | 真实工程接入 → 自然语言目标 → Owner 计划 → 真实 Agent 执行代码变更 → 真实测试 → Owner Review/Evidence → 重启恢复 | #155 真实安装、运行、恢复、安全负例、卸载和制品证据；正式发布另行批准 |
| **0.2.0 Personal Engineering Workspace** | 个人本地完整研发工作空间 | 项目接入、需求/设计、研发执行、测试审查、交付、维护的完整个人闭环 | Windows/Linux 本地体验、模型/Agent 资源、项目知识、成本和质量证据 |
| **0.3.0 Remote Engineering** | 本地与远程工程环境统一 | 同一 Goal 在 Windows/Linux/WSL2/SSH/远程节点执行和恢复 | 远程身份、短期凭据、工作区隔离、断网恢复和多客户端证据 |
| **0.4.0 Team & Enterprise Foundation** | 团队共享与企业治理 | 多人共享项目/目标、审批、预算、审计和受管部署 | 身份/组织权限、租户隔离、策略、数据位置、费用和恢复负例 |
| **1.0.0 Complete Product** | 完整商业产品 | 完整产品设计范围内的个人、团队、企业全生命周期工作 | V2/V3/V8/V5 适用要求全追溯、安装升级迁移、真实用户验收、SBOM/许可证/签名和正式发布授权 |

### 4.1 版本边界原则

- 0.1.0 是真实可试用的产品交付，不是静态原型或“仅能打开的 IDE”。
- 后续版本是完整产品能力的递进交付，不是缩小最终产品范围。
- 远程、团队和企业能力按依赖顺序交付，但从架构上避免将个人模式写死为不可扩展。
- A2A、复杂多 Agent Swarm、云端重型消息中间件等不作为早期前置条件；必须有真实用户场景和收益证据。
- 正式版本号、发布日期和发布权限均由 Human 单独批准。

---

## 5. 实施阶段与开发顺序

### 阶段 P0：产品/技术基线与实施准入收口

目标：关闭或明确保留正式需求、原型、技术接口和 G5 门禁，形成可执行的设计基线。

交付：
- F-01：正式 SRS 来源和 Human 审批；
- F-02：正式 V22 原型原件和逐屏追溯；
- F-03：接口、对象、不变量、工作包依赖正式评审；
- F-04：Q01 数值正式批准或逐项暂缓；
- F-05：G5 冻结及代码实施授权。

当前不允许因任务池登记而绕过任何门禁。

### 阶段 P1：现有受限核心与桌面集成（沿用既有授权）

目标：完成 WK-03 已批准范围及 C1 条件批准的有限集成。

当前权威：
- #151 / PR #152：WK-03 Rust 工程事实与持久化事务。
- #155：C1 桌面工作台与 Rust 核心有限集成批准记录及其实施前置。
- PR #154/#156：现有工作台原型和 Code-OSS 桌面候选。

必须先完成 WK-03 原始证据独立审查、适用退出门和唯一集成分支协调。C1 有限纵向交付必须同时覆盖：Workspace Binding、Rust sidecar IPC、exact source SHA 构建、二进制 SHA-256/来源清单、随 Code-OSS 安装包部署、绝对路径启动/进程生命周期、版本/协议兼容、Core 数据目录 ACL 和真实 Goal/WorkItem 持久化。不能只在开发机手工启动 Rust 服务；安装包缺 sidecar 即不构成 C1 集成。

当前 #156 只打包 Code-OSS + prototype extension，`build-candidate.json` 明确 `rust_core_machine_acceptance=false`；C1 准入后必须同步改造 `prepare_codeoss.py`、`build_windows.ps1`、payload/manifest、安装器和卸载/升级流程。Sidecar 不得运行时下载未校验二进制，不得回退 localStorage demo；sidecar 崩溃、数据库不可读或协议不兼容必须 fail-closed。

C1 仍不包含真实 Agent 派发、Shell/Git 外部副作用、WK-04+ 全量实现或正式 Release。

### 阶段 P2：首个 Windows 真实纵向试用

目标：在 #155 正式门禁范围内交付可安装、可运行的真实产品。

建议核心旅程候选：
真实项目 → 用户自然语言目标 → Owner 理解/计划 → 一个真实 AI 执行者 → 真实代码差异 → 真实测试 → Owner Review/Evidence → 重启恢复。

验收还需覆盖安装/卸载、异常恢复、项目身份、权限拒绝、真实环境、版本与制品哈希。不得用模拟 Agent、人工代做或静态页面替代。

### 阶段 P3：个人完整研发工作空间

目标：完整打通个人本地研发闭环：
- 需求分析、产品设计、架构方案和变更影响；
- Owner 持续责任、动态助手/模型选择；
- 代码工作面、构建、测试、独立 Review；
- 项目知识、Skills、真实证据和经验复用；
- 成本/预算、模型账号和资源透明；
- Windows/Linux 本地运行、升级、修复和卸载。

### 阶段 P4：远程与团队协作

目标：
- WSL2、Remote-SSH 和远程执行节点；
- 同一 Goal 的多客户端查看、控制和恢复；
- 团队项目、成员身份、授权、审批和共享知识；
- 离线修改、修订冲突和跨设备权限重验；
- 团队费用、预算、审计和数据治理。

### 阶段 P5：企业部署与完整商业交付

目标：
- 企业自托管/云端控制面；
- 多租户、组织身份、RBAC/ABAC、策略和审计；
- 本地/远程/云执行统一治理；
- 企业模型 Provider、数据区域、密钥和保留策略；
- 安全、性能、资源、恢复、升级、迁移和运维；
- 完整用户文档、签名、SBOM、许可证和正式发布。

---

## 6. WBS 工作包与独立任务池

### 6.1 任务池说明

保留 V5 原有 WK-01～WK-12，不创建第二套工作包。以下 WBS-ID 是可独立领取的叶子任务标识；每项应在 GitHub 任务池有独立 Issue，具有明确责任范围、输入、输出、依赖、验收和证据。

当前已有权威任务：
- **WBS-03-01 / WK-03**：现有 #151 / PR #152，不重复创建。
- **WBS-03-02 / C1**：现有 #155 C1 实施合同和前置门禁，不重复创建。
- **Windows 首个试用交付**：由 #155 统一管理，不建立第二个发布主线。

其余叶子任务均为设计/实施候选。除 #151 的既有有限授权和 #155 的 C1 条件授权外，未取得对应授权前不得修改产品代码。

### 6.2 叶子任务总表

| WBS-ID | 工作包 | 独立任务 | 前置依赖 | 并行边界 |
|---|---|---|---|---|
| 01-01 | WK-01 | SRS 来源与有效状态核验（保持 Human 暂停） | #149 F-01 / R101 | 与 V22 既有来源状态并行；不恢复 SRS 编制 |
| 01-02 | WK-01 | V22 原型来源门禁（等待新原件/权限） | #149 F-02 / R114 | 已完成当前可访问范围搜索；无新来源不重复搜索 |
| 01-03 | WK-01 | 25 UC / 159 FR/AT 候选、65 BR、20 NFR、11 E2E 的来源分层追溯 | 01-01、01-02 | 只读候选矩阵；V19 原始字节/V22 缺失，正式追溯不得关闭 |
| 02-01 | WK-02 | Code-OSS 受控界面能力边界与 Goal-first 旅程约束核查 | V2 已批准产品目标；#149 最新方向决定 | 只做只读能力研究和高层约束；不定稿 V22 缺失页面行为 |
| 02-02 | WK-02 | 桌面客户端/IDE 集成路线比较与架构 | 02-01、现有 #156 | 与 Owner/Host 技术比较并行 |
| 03-01 | WK-03 | Rust 核心对象、事务、迁移与恢复 | 01-01 | 现有 #151 唯一任务 |
| 03-02 | WK-03/C1 | Workspace Binding、Rust sidecar IPC、Core 数据目录 ACL、Code-OSS 安装包内 sidecar 构建/哈希/启动/生命周期与真实工作台接入 | #151 退出门、#155 C1 前置 | 现有 #155 管理，不重复开单；必须验证同一安装包真实闭环 |
| 04-01 | WK-04 | 联合授权、策略、审批与拒绝合同 | 03-01 | 与 Agent 能力研究并行 |
| 04-02 | WK-04 | Windows/Linux Execution Guard 与 OS 隔离 | 04-01 | 与 Host 适配设计并行，代码待授权 |
| 04-03 | WK-04 | 凭据、短期授权和密钥生命周期 | 04-01 | 与执行隔离并行 |
| 05-01 | WK-05 | Owner Agent Framework 同任务比较（Mastra/ADK/Deep Agents/OpenAI SDK） | 03-01、04-01 的接口合同 | 与桌面/Host 比较并行 |
| 05-02 | WK-05 | Code-OSS Agent Host/AHP、ahpd、Native SDK、ACP 对照 | #156 源码基线 | 与 Owner Agent Framework 比较并行 |
| 05-03 | WK-05 | Agent Capability Registry 与原生适配器 | 05-02 | 可按 Agent 厂商分支独立实现 |
| 05-04 | WK-05 | Model/Provider Registry、账号和路由 | 05-01、05-03 | 各 Provider Adapter 可独立 |
| 05-05 | WK-05 | Agent Skills 来源、版本、权限和验证体系 | 05-03 | Skills 可按领域并行 |
| 06-01 | WK-06 | 持续 Owner 工作循环和目标级状态推进 | 05-01、03-01 | Owner Loop 与 UI 可分线 |
| 06-02 | WK-06 | 计划 DAG、调度、执行派发和结果回收 | 04-01、05-02、05-03、10-01 | Agent 适配与调度核心分离 |
| 06-03 | WK-06 | Durable Runtime 比较、取消/重试/崩溃恢复和副作用对账 | 06-02；运行时研究可先行 | Restate/Temporal/Inngest/框架内建路径分层比较；Core EffectIntent 统一对账 |
| 07-01 | WK-07 | Worktree、物理路径身份和写入租约 | 04-02、06-02 | 每个执行 Attempt 独立工作区 |
| 07-02 | WK-07 | Git-flow、提交、Push、PR 和保护分支治理 | 07-01 | 不与 Connector 重复实现授权 |
| 08-01 | WK-08 | GitHub/GitLab 项目、Issue、PR、Release 连接器 | 03-01、04-01、06-02 | 按平台适配器独立 |
| 08-02 | WK-08 | 构建、测试、CI 和研发平台连接器 | 03-01、04-01、06-02 | 按工具/平台独立 |
| 08-03 | WK-08 | 文档、设计、代码索引和项目知识集成 | 03-01、06-01 | 索引为派生数据，不成为事实库 |
| 09-01 | WK-09 | 需求追溯、Evidence、验证与审查合同 | 01-03、06-02 | 可与集成开发并行准备 |
| 09-02 | WK-09 | 独立质量验证、Acceptance 与交付门 | 07-02、08-01、08-02、09-01 | 验证者与执行者职责分离 |
| 10-01 | WK-10 | 预算预留、实际/估算/未知费用和账单对账 | 03-01、04-01 | Provider 用量接入并行 |
| 10-02 | WK-10 | 模型路由、资源成本可视化和用户控制 | 05-04、10-01 | UI 与账本分离 |
| 11-01 | WK-11 | Windows/Linux 安装、升级、修复和卸载 | 02-02、03-01、06-01、09-02 | 平台打包可独立并行 |
| 11-02 | WK-11 | WSL2/SSH/远程执行节点和多客户端 | 04-02、05-02、06-03、09-02 | 不要求测试 VM；使用实际可用环境 |
| 11-03 | WK-11 | 团队/企业身份、策略、数据和部署 | 04-01、06-03、09-02、10-01 | 与个人本地模式保持同一业务合同 |
| 12-01 | WK-12 | 完整 E2E、跨平台、恢复和安全回归 | 02～11 适用任务 | 按真实旅程分组并行 |
| 12-02 | WK-12 | 版本迁移、交付文档、安装包和正式验收 | 12-01、11-01、11-02、11-03 | 独立验收与发布授权分离 |

### 6.3 工作包责任与退出证据

| 工作包 | 主要责任 | 退出证据 |
|---|---|---|
| WK-01 | 权威需求、正式原型和需求追溯 | SRS 批准、V22 可读原件、逐屏/逐需求追溯 |
| WK-02 | 产品客户端、Goal-first 交互、IDE 工作面 | Windows/Linux 操作级交互、完整旅程、远程工作场景和 UI 质量证据 |
| WK-03 | Rust 工程事实、持久化事务 | 对象/修订/事务/迁移/崩溃/冲突/备份恢复真实证据 |
| WK-04 | 联合准入、凭据、OS 隔离 | 未授权动作拒绝、绕过 Agent Hook 的间接路径负例 |
| WK-05 | Agent/模型/Host/Skills | 真实能力矩阵、适配证据、未知组合拒绝和许可清单 |
| WK-06 | Owner、调度、派发、恢复 | 真实任务状态机、断电/网络超时/取消/重试和副作用对账 |
| WK-07 | Git 工作区和变更治理 | 双写、路径逃逸、受保护分支和未知提交状态负例 |
| WK-08 | 外部研发平台、CI、设计和知识 | 权威平台回读、乱序/重复/只读/超时处理证据 |
| WK-09 | 独立质量、逐需求验收和交付 | 证据适用修订、独立 Review、业务接受和发布身份隔离 |
| WK-10 | 费用、预算和资源经济性 | 订阅/API 费用区分、并发预留、未知费用不为零、账单对账 |
| WK-11 | Windows/Linux、本地/远程、团队/企业部署 | 安装/升级/卸载、断网/撤权/跨项目和跨租户负例 |
| WK-12 | 全产品 E2E、迁移和完整验收 | 25 UC / 159 FR/AT 候选、65 BR、20 NFR、11 E2E 全追溯；未批准候选明确分层，真实旅程和交付证据 |

---

#### 跨工作包安全约束：Core 数据库与 Agent 执行身份隔离

PR #152 exact HEAD 的只读源码审查发现，WK-03 Store 在 Unix 新建数据库使用 0600 并检查硬链接别名；Windows 新建数据库依赖父目录 ACL，硬链接拒绝目前仅有 Unix 实现/测试。Windows 路径预检也明确不是并发路径替换的 TOCTOU 防护。

因此：
- Core 数据库、备份和运行状态必须放在应用私有 per-user data directory，Windows 首次启动和打开时验证 DACL。
- Core 数据目录不得位于 Agent Workspace，不得向 Agent Host/子进程继承可读写 Core DB 的句柄。
- 未来真实 Agent 执行必须使用独立受限身份/AppContainer/Execution Guard；同一用户进程的 Job Object 不能阻止它读取同用户可访问的 Core DB。
- Windows DACL、reparse-point/junction、hard-link、跨用户目录访问和备份 ACL 必须作为 WK-04/WK-11 安全负例。
- 测试 VM 仍暂缓；未在真实 Windows 环境执行的安全负例不得标记 PASS。

### 6.4 V5 八条业务旅程与需求编号独立核验（阶段性结果）

本节使用已批准 V5 的附录 A 业务旅程索引和可实际读取的 SRS V16 候选原件做只读交叉核验。它不是 SRS 修订，不改变 R101 暂停决定；V19 是 R139 状态记录中的最新候选，但其 DOCX 原始字节本轮未取得，因此不能宣称 V19 已完成逐条复核。

| 业务旅程 | V5 用例 | 对应工作包（实施映射） | 用户价值主线 |
|---|---|---|---|
| J01 自然语言建立工程目标、设计决策与正式基线 | UC01–UC05 | WK-01、WK-02、WK-03、WK-04 | 用户表达目标；Owner 理解意图、维护设计决策和工程基线 |
| J02 多编码代理、模型与费用授权的受控工作 | UC06–UC09、UC21 | WK-04、WK-05、WK-06、WK-10 | 资源动态选择，权限/费用先于执行控制 |
| J03 多执行者编码、Git 与研发记录回收 | UC05、UC09、UC10、UC12–UC14、UC25 | WK-03、WK-04、WK-06、WK-07、WK-08 | 并行编码、工作区隔离、Git 回读和成果回收 |
| J04 独立测试、业务验收与发布维护 | UC16–UC18、UC24 | WK-08、WK-09、WK-11、WK-12 | 独立验证、证据、接受、版本和交付 |
| J05 故障、停机、取消及跨会话/跨设备恢复 | UC02、UC10、UC11、UC13、UC17、UC19、UC20 | WK-03、WK-04、WK-06、WK-07、WK-09、WK-11 | 恢复前对账，防止重复副作用，跨会话连续负责 |
| J06 设计资料、知识经验与平台间成果回写 | UC03、UC04、UC14、UC15、UC22、UC24 | WK-03、WK-06、WK-08、WK-09 | 设计和知识有来源，平台回写可核验 |
| J07 完整 IDE 工作台的高效连续工程使用 | UC01、UC08、UC09、UC11、UC19、UC20、UC23 | WK-02、WK-03、WK-05、WK-06、WK-07、WK-08、WK-09、WK-11 | Goal-first 主体验与原生 IDE 深度工作面协同 |
| J08 个人团队企业协作与费用/数据治理 | UC07、UC19、UC20、UC21、UC23、UC24 | WK-04、WK-05、WK-06、WK-08、WK-10、WK-11 | 个人到团队/企业的身份、费用、数据和协作边界 |

#### 需求编号交叉核验

| 来源 | UC | FR | AT | BR | NFR | E2E | 证据状态 |
|---|---:|---:|---:|---:|---:|---:|---|
| V5 附录 A（实际列举唯一编号） | 25 | 147 | 未在该附录单列 | **62** | 不在该附录单列 | 不在该附录单列 | 原件可读；正文声称 65 BR，但附录实际只枚举 62 个唯一 BR |
| V16 SRS 候选原件（实际字节可读） | 25 | 159 | 159 | 65 | 20 | 11 | 候选原件可读，不代表正式批准 |
| V19 最新状态记录（R100/R139） | 25 | 159 | 159 | 65 | 20 | 11 | 最新候选元数据；V19 DOCX 原始字节本轮未取得，不能逐条验真 |

V5 147 组 FR/AT 与 V16 的 159 组相比，新增的 12 个 FR 编号为：

`FR-10-05`, `FR-10-06`, `FR-13-10`, `FR-13-11`, `FR-14-06`, `FR-14-07`, `FR-15-06`, `FR-16-06`, `FR-17-06`, `FR-18-05`, `FR-18-06`, `FR-19-06`。

V5 附录未列出、但 V16 候选原件中存在的三个 BR 编号为：

- `BR-12-03`
- `BR-22-01`
- `BR-25-02`

此外，V5 的 GAP-03 已记录 `BR-13-03` 与 `FR-13-05` 的错误关联清理失败。该问题必须保留为需求追溯缺陷，不得静默视为已修复。

**处理结论：**
1. 25 UC 的八条旅程索引完整；V5 的 147 FR/AT 编号可复核。
2. V5 声称的 65 BR 与附录实际列举的 62 个唯一编号不一致；缺失的三个编号在 V16 中可找到。
3. V16 的 159 FR/AT、65 BR、20 NFR、11 E2E 候选统计可由原件复核；V19 最新候选仍需取得原始 DOCX 后逐条核验。
4. R92 新增 12 项不能仅因编号存在而视为正式批准；SRS 继续按 R101 暂停。
5. 本次只登记差异与追溯映射，不修改 V5/V16/V19 正式或候选原件，不生成新 SRS 版本。

## 7. 多线并行开发组织

### 7.1 并行研发主线

| 主线 | 覆盖工作包 | 主要产出 | 并行前提 |
|---|---|---|---|
| A. 产品体验与客户端 | WK-01、WK-02 | 用户旅程、信息架构、客户端路线、桌面工作台 | 正式原型来源和用户旅程边界明确 |
| B. 工程核心与安全 | WK-03、WK-04 | 工程事实、事务、授权、执行隔离 | WK-03 退出门；C1 仍按条件授权 |
| C. Owner 与 Agent | WK-05、WK-06 | Owner Runtime、Agent Host、模型/助手适配、调度和恢复 | Core/Policy 接口合同可用 |
| D. 工程平台集成 | WK-07、WK-08 | Git 工作区、Connector、CI/设计/知识集成 | 执行授权和副作用合同明确 |
| E. 质量与成本 | WK-09、WK-10 | Evidence、Review、验收、预算和成本 | 工程核心和资源接口明确 |
| F. 部署与协作 | WK-11 | Windows/Linux、WSL/SSH、团队/企业部署 | 客户端、Owner、Host、执行节点接口稳定 |
| G. 全产品验收 | WK-12 | 端到端回归、迁移、正式交付 | 各工作包达到可验收状态 |

### 7.2 任务独立性规则

1. 每个叶子任务有唯一 WBS-ID、唯一 Issue、唯一责任边界和一个可核验交付物集合。
2. 每项任务明确允许修改的模块/目录；跨任务共享接口先形成版本化合同。
3. 同一物理工作区同一时刻只有一个写入者；并行编码使用独立、登记的 Worktree/分支。
4. Agent Host、Owner、Core、Execution Guard 和 Connector 不得各自维护第二套业务状态。
5. 任务之间通过稳定 API/事件/数据合同集成，不通过共享临时文件或聊天内容传递权威事实。
6. 一项任务的测试不得重复执行无关工作包的全量套件；按变更影响和风险执行最小充分验证。
7. 共享文件冲突、依赖变更或接口不兼容必须先回到对应责任任务，不允许直接在集成分支隐式扩大范围。
8. 任务领取、开发、测试、Review 和验收分离；任务登记不等于已接单，提交不等于集成，构建成功不等于业务验收。

### 7.3 任务状态

- **DESIGN_ONLY**：只有研究/设计权限，禁止产品代码。
- **BLOCKED**：依赖、授权或证据未满足。
- **READY**：依赖、基线、授权、资源和验收合同全部满足。
- **IN_PROGRESS**：已有真实执行者领取并确认。
- **REVIEW**：实现和证据已提交，等待独立审查。
- **REWORK**：审查指出需整改。
- **ACCEPTED**：源码、运行和证据均满足任务退出标准。
- **CLOSED**：权威任务记录完成。

不得将 GitHub Issue Open、PR Draft、代码已提交或本地口头回执自动转换为 READY/ACCEPTED。

### 7.4 Definition of Ready

任务进入 READY 前必须具备：
- 有效的产品/技术基线及精确来源；
- 所有前置任务的可核验证据；
- 明确的范围、排除项和修改边界；
- 唯一责任主体与独立审查责任；
- 可执行的成功和拒绝/恢复验收条件；
- 所需环境、账号、权限和预算；
- 不与现有任务重复，不与其他任务争用同一写入空间；
- 对应的 Human 授权或明确的既有授权覆盖范围。

### 7.5 Definition of Done

任务完成必须交付：
- exact source SHA 和完整变更清单；
- 实际构建/运行/测试命令、环境和退出码；
- 成功、拒绝、失败、取消、恢复等适用证据；
- 制品 SHA-256、来源和依赖/许可证信息；
- 需求/设计修订与验收条件关联；
- 独立源码/证据审查结论；
- 未解决风险和下一依赖；
- 权威 GitHub Issue/PR 状态回写。

---

## 8. 依赖主链与关键门禁

~~~mermaid
flowchart TD
    A[WK-01 权威需求与原型] --> B[WK-02 产品客户端与UX]
    A --> C[WK-03 工程事实核心]
    C --> D[WK-04 联合准入与OS边界]
    C --> E[WK-05 Agent/模型/Host]
    D --> E
    D --> F[WK-10 预算与资源]
    E --> G[WK-06 Owner执行与恢复]
    F --> G
    D --> H[WK-07 Git工作空间]
    G --> H
    G --> I[WK-08 外部平台集成]
    D --> I
    H --> J[WK-09 独立质量与交付]
    I --> J
    B --> K[WK-11 部署与团队协作]
    D --> K
    G --> K
    J --> K
    B --> L[WK-12 全产品验收]
    H --> L
    I --> L
    J --> L
    F --> L
    K --> L
~~~

### 8.1 不可绕过的门禁

- F-01：正式 SRS 来源核验与审批仍阻断；SRS 编制按 Human R101 决定保持暂停。
- F-02：正式 V22 原型原件及逐屏追溯；R114 已完成当前可访问范围搜索，仅在新来源/权限出现时恢复。
- F-03：R110 五项工程合同内容及 V5 完整工程方案内容已获 Human 批准；WPS/OfficeKit 实机签发未完成，不构成 G5。
- F-04：R113/R116 质量设计目标和量化测量合同已批准；实际测量未执行，AT-23-01 仍受 F-02 阻断。
- F-05：G5 正式冻结和实施授权。
- WK-03：独立原始证据审查及适用退出门。
- C1：仅在 #155 条件满足后按已批准有限范围实施。
- #155：首个 Windows 试用产品的真实安装、运行、业务闭环、恢复、安全负例、卸载和制品证据。
- Release：正式发布权限单独审批。

当前不得因 WBS 任务已拆分而认为以上门禁已关闭。

---

## 9. 成本、质量与进度管理

### 9.1 进度衡量

以可验证的产品增量为准：
- 用户旅程完成度；
- 已实现并通过真实验收的需求数；
- 真实端到端任务成功率；
- 失败/恢复/权限拒绝负例结果；
- 未关闭的关键依赖和阻塞；
- 真实安装制品和用户可体验成果。

不以 Issue 数量、PR 数量、文档字数、Agent 调用次数或模拟界面数量作为研发进度。

### 9.2 成本衡量

分别记录：
- Provider 实际用量和账单；
- 订阅与按量 API 费用；
- Owner/Agent/Host 运行资源；
- 本地/云端 CPU、内存、磁盘和网络；
- 容器/VM/远程节点资源；
- Artifact 和外部服务费用。

估算、实际和未知分开记录；未知费用不得视为零；并发预算必须原子预留。不得静默切换用户固定的 Agent、模型或认证渠道。

### 9.3 测试策略

- 每次变更执行最小充分测试，不要求每个小任务重复全量测试。
- 状态机、授权、持久化、跨进程、外部副作用和安全边界必须覆盖针对性负例。
- 关键集成节点执行真实端到端旅程。
- 试用/正式发布执行完整适用验收、安装升级卸载和独立证据审查。
- 私有仓库 GitHub Actions CI 禁用；测试 VM 按 Human 最新决定暂缓。
- 未执行测试明确 NOT_RUN，不得写成 PASS。

---

## 10. 当前项目实况与任务池启用状态

截至 2026-12-13，本计划遵守以下权威事实：

| 对象 | 当前事实 | 本计划处置 |
|---|---|---|
| #149 | F-01 SRS 暂停、F-02 V22 原件未定位、F-04 设计已批准但实测未执行/AT-23-01 阻断、F-05/G5 未授权；F-03 合同与 V5 内容已批准 | 继续作为最高门禁，不绕过 |
| #151 / PR #152 | WK-03 唯一受限实施；b95feb exact HEAD 已有 Windows/Linux 机器测试零失败回执，原始证据独立复核仍待完成 | 保留，不新建第二份 WK-03 |
| #155 | 首个 Windows 试用交付门；C1 条件批准仍有效但 IMPLEMENTATION_NOT_ADMITTED，等待 WK-03 原始证据复核及集成分支协调 | 保留为首版交付与 C1 权威入口 |
| PR #154 | 工作台原型候选，含本地模拟数据 | 仅作为 UI/UX 参考和源码审查对象 |
| PR #156 | Code-OSS 独立桌面候选；当前 build 只包含 Code-OSS + prototype extension，不含 Rust sidecar；Windows smoke 脚本仅允许 disposable VM | 不等同产品完成；C1 必须补 sidecar 构建/打包/启动/生命周期；测试 VM 暂缓，需另行设计安全的真实主机临时用户数据目录安装验证方式 |
| PR #158 | 完整技术方案候选，已按最新 #149 纠正路线比较 | 评审候选，不是正式架构冻结 |
| Local Owner | 2026-12-13 已接单并完成基础环境盘点；Git/Rust/Python/Node/pnpm READY，gh 未安装，MSVC/Windows SDK/Spectre 两次安装均被 Security Center 阻断（exit 1602），Inno Setup 未安装；本地仓库报告仍在 main，需按最新 GitHub 实况对齐 develop；WK-03 脱敏原始证据导出待回执 | 不宣称 Windows 构建工具链 READY；不再尝试被拦截的安装器、不重跑 WK-03 测试、不启动 C1 编码 |
| 测试环境 | 测试 VM 暂不考虑 | 不将 VM 作为研发前置 |
| 私有 CI | GitHub Actions CI 停用 | 使用本地/受管执行环境实测 |

任务池中除 #151 和 #155 已有授权边界外，其他任务先登记为 DESIGN_ONLY 或 BLOCKED。只有对应门禁和依赖满足后，才能单独转换为 READY 并实际派发。

---

## 11. 风险与控制

| 风险 | 影响 | 控制 |
|---|---|---|
| 过早冻结桌面技术 | 产品体验被 IDE 心智限制或产生重复客户端 | 同一真实旅程比较 Code-OSS/Tauri/Electron/Web-first |
| Agent Framework 选择错误 | Owner 无法持续负责、规划/委派质量不足 | 同任务对照 Mastra/ADK/Deep Agents，以 OpenAI SDK 作基准 |
| Durable Runtime 选择错误 | 崩溃后重复副作用、运行无法恢复或运维成本过高 | 独立对照 Restate/Temporal/Inngest/框架内建 Runtime，并做故障注入 |
| Agent Host 重复建设 | 会话、协议、恢复和适配维护成本增加 | 优先验证 Code-OSS Agent Host/AHP，再比较替代 |
| 多 Agent 默认并行 | 协作开销超过质量/时间收益 | 动态并行，按真实任务比较 1/2/多 Agent |
| 权限依赖 Prompt | 文件、Shell、网络和秘密越权 | Core Broker + OS Execution Guard + 真实负例 |
| 业务事实分裂 | Owner/Host/Agent/客户端状态互相矛盾 | 唯一 Engineering Core，其他均为运行投影 |
| 过度治理 | 用户必须承担项目经理工作 | 低风险自动推进，重要决策才请求 Human |
| 伪进度/伪交付 | 用户无法判断产品是否真正完成 | 以真实源码、运行、测试、证据和制品验收 |
| Windows 安装验证路径与测试环境冲突 | 当前 smoke_windows.ps1 只允许一次性测试 VM，而 Human 已决定测试 VM 暂缓；首个安装/启动/卸载验收尚无可执行替代路径 | 不绕过 VM guard；设计唯一的临时 per-user 安装目录和独立 user-data-dir/配置隔离的真实主机验证方案，明确安装器权限、注册表/URI/快捷方式清理和回滚；未批准/未实测前不声称安装验收通过 |
| 过早引入团队/云端复杂度 | 阻塞首个可试用产品 | 保留完整架构边界，按版本路线渐进实现 |

---

## 12. 独立自审结论

### 12.1 产品完整性

没有把产品缩小为 AI IDE、Agent 面板或代码生成器；需求、设计、研发、验证、交付、维护、成本、组织协作和企业部署仍属于完整产品目标。

### 12.2 用户体验

默认入口、自然语言交互、Owner 自动组织、按需显示 Agent 团队、重要决策提醒、真实成果和用户控制均有明确规则；内部治理对象不会成为用户必须操作的产品界面。

### 12.3 技术一致性

已将 #149 最新技术比较吸收到 #158：不预选桌面客户端、Owner Agent Framework 或 Durable Execution Runtime；优先核验现有 Code-OSS Agent Host/AHP，保留当前 C1 Rust 路线。没有将 Theia、Mastra、Deep Agents、ahpd 或任意协议写成已批准的最终技术基线。

### 12.4 WBS 完整性

V5 WK-01～WK-12 全部保留，并拆成可独立领取、实施、验证和审查的叶子任务。现有 #151/#155 不重复建单；任务之间有依赖、并行边界、DoR/DoD 和真实证据要求。

### 12.5 授权与证据

本文和任务池均不改变 #149/#155/#151 的正式权限。未验证内容标记为候选或阻塞；没有把规划、Issue、PR Draft 或模拟界面描述成产品完成。

**最终结论：本方案可作为完整产品实施计划和 WBS 任务池的评审候选；尚未达到 G5 冻结、全产品代码授权或正式版本发布条件。**

---

## 13.1 WBS 叶子任务 GitHub Issue 索引

| WBS-ID | GitHub Issue | 状态 |
|---|---|---|
| 01-01 | [#160](https://github.com/skawu/HyAgent/issues/160) | DESIGN_ONLY / SRS_PAUSED |
| 01-02 | [#161](https://github.com/skawu/HyAgent/issues/161) | BLOCKED_SOURCE |
| 01-03 | [#162](https://github.com/skawu/HyAgent/issues/162) | DESIGN_ONLY / SOURCE_LIMITED |
| 02-01 | [#163](https://github.com/skawu/HyAgent/issues/163) | DESIGN_ONLY / READ_ONLY |
| 02-02 | [#164](https://github.com/skawu/HyAgent/issues/164) | DESIGN_ONLY |
| 03-01 | [#151](https://github.com/skawu/HyAgent/issues/151) | 既有 WK-03 受限任务 |
| 03-02 | [#155](https://github.com/skawu/HyAgent/issues/155) | 既有 C1 条件批准，前置未关闭 |
| 04-01 | [#165](https://github.com/skawu/HyAgent/issues/165) | DESIGN_ONLY |
| 04-02 | [#166](https://github.com/skawu/HyAgent/issues/166) | DESIGN_ONLY |
| 04-03 | [#167](https://github.com/skawu/HyAgent/issues/167) | DESIGN_ONLY |
| 05-01 | [#168](https://github.com/skawu/HyAgent/issues/168) | DESIGN_ONLY / FRAMEWORK_ONLY |
| 05-02 | [#169](https://github.com/skawu/HyAgent/issues/169) | DESIGN_ONLY |
| 05-03 | [#170](https://github.com/skawu/HyAgent/issues/170) | DESIGN_ONLY |
| 05-04 | [#171](https://github.com/skawu/HyAgent/issues/171) | DESIGN_ONLY |
| 05-05 | [#172](https://github.com/skawu/HyAgent/issues/172) | DESIGN_ONLY |
| 06-01 | [#173](https://github.com/skawu/HyAgent/issues/173) | DESIGN_ONLY |
| 06-02 | [#174](https://github.com/skawu/HyAgent/issues/174) | DESIGN_ONLY |
| 06-03 | [#175](https://github.com/skawu/HyAgent/issues/175) | DESIGN_ONLY / DURABLE_RUNTIME |
| 07-01 | [#176](https://github.com/skawu/HyAgent/issues/176) | DESIGN_ONLY |
| 07-02 | [#177](https://github.com/skawu/HyAgent/issues/177) | DESIGN_ONLY |
| 08-01 | [#178](https://github.com/skawu/HyAgent/issues/178) | DESIGN_ONLY |
| 08-02 | [#179](https://github.com/skawu/HyAgent/issues/179) | DESIGN_ONLY |
| 08-03 | [#180](https://github.com/skawu/HyAgent/issues/180) | DESIGN_ONLY |
| 09-01 | [#181](https://github.com/skawu/HyAgent/issues/181) | DESIGN_ONLY |
| 09-02 | [#182](https://github.com/skawu/HyAgent/issues/182) | DESIGN_ONLY |
| 10-01 | [#183](https://github.com/skawu/HyAgent/issues/183) | DESIGN_ONLY |
| 10-02 | [#184](https://github.com/skawu/HyAgent/issues/184) | DESIGN_ONLY |
| 11-01 | [#185](https://github.com/skawu/HyAgent/issues/185) | DESIGN_ONLY |
| 11-02 | [#186](https://github.com/skawu/HyAgent/issues/186) | DESIGN_ONLY |
| 11-03 | [#187](https://github.com/skawu/HyAgent/issues/187) | DESIGN_ONLY |
| 12-01 | [#188](https://github.com/skawu/HyAgent/issues/188) | DESIGN_ONLY |
| 12-02 | [#189](https://github.com/skawu/HyAgent/issues/189) | DESIGN_ONLY |

这些 Issue 均由总控 #159 统一治理。除 #151/#155 既有范围外，叶子 Issue 仅代表可独立领取的设计/实施任务合同，不代表当前可以写产品代码或已被执行者领取。

## 13. 关联权威记录

- [#149 正式设计基线、授权和 G5 门禁](https://github.com/skawu/HyAgent/issues/149)
- [#155 首个 Windows 试用交付门和 C1 条件授权](https://github.com/skawu/HyAgent/issues/155)
- [#151 WK-03 Rust 核心实施任务](https://github.com/skawu/HyAgent/issues/151)
- [PR #152 Rust Core](https://github.com/skawu/HyAgent/pull/152)
- [PR #154 工作台原型](https://github.com/skawu/HyAgent/pull/154)
- [PR #156 Code-OSS 桌面候选](https://github.com/skawu/HyAgent/pull/156)
- [PR #158 完整技术方案候选](https://github.com/skawu/HyAgent/pull/158)
- [#159 本实施方案与 WBS 任务池总控](https://github.com/skawu/HyAgent/issues/159)
