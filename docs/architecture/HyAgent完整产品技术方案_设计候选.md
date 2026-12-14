# HyAgent 完整产品技术方案（设计候选）

> **状态：DESIGN CANDIDATE / FOR HUMAN REVIEW / NO IMPLEMENTATION AUTHORIZATION**
>
> **产品定位：** HyAgent 是一款面向软件研发的 AI 应用，能够组织和管理多个 AI 助手组成协作团队，帮助用户完成从需求分析、产品设计、软件开发、测试验证到产品交付的全过程，让软件研发变得更加智能、高效和简单。
>
> **基准日期：** 2026-12-12
>
> **权威门禁：** GitHub skawu/HyAgent #149（正式基线、授权与纠偏）及 #155（首个 Windows 试用交付门）。
>
> 本文从产品定位和当前行业技术能力重新形成技术方案。已批准的 V2/V3/V8/V5 是重要输入，不是技术研究的先验限制。本文不修改正式原件、不解除任何门禁、不授权产品代码实施。

---

## 1. 方案结论

### 1.1 产品技术定位

HyAgent 的技术目标不是开发一个集成聊天窗口的 IDE，也不是把多个 Coding Agent 放进一个管理面板，而是构建一个**目标驱动、AI Owner 负责、异构助手协作、可在本地与远程工程环境执行、以可验证交付为终点的软件研发工作空间**。

产品的核心竞争力由五项能力共同形成：

1. **持续项目理解**：准确掌握项目需求、架构、代码、环境、决策和历史工作，不要求 Human 反复提供上下文。
2. **自主研发组织**：Owner 理解目标、制定计划、动态选择助手和模型、协调并行工作、审查结果并持续纠偏。
3. **真实工程执行**：能够在受控的本地、远程和云端环境中操作真实代码、构建、测试及研发工具。
4. **可信质量与交付**：每项成果具有可复核的代码差异、测试、审查、制品和证据。
5. **连续可靠运行**：应用关闭、进程崩溃、网络中断、执行器离线后仍能恢复任务并对账，不重复产生危险副作用。

### 1.2 技术路线候选矩阵（尚未选定最终组合）

| 子系统 | 进入比较的路线 | 主要职责 | 当前判断 |
|---|---|---|---|
| Goal-first 产品客户端 | Code-OSS 客户端化、Tauri 自建、Electron 自建、Web-first + Local/Remote Host | 项目/目标/设计/执行/质量/交付的用户工作空间 | 同一真实旅程对照，不预设胜者 |
| 代码工作环境 | Code-OSS/VS Code 生态、外部 IDE 深度集成 | 编辑、调试、终端、Diff、Git | 与产品主入口解耦 |
| 工程事实核心 | 当前 Rust Core；必要时对照 TypeScript Control Plane | Goal、WorkItem、Attempt、授权、事务、审计、Evidence、Acceptance | C1 继续按既有条件批准范围；全产品是否调整需独立决策 |
| Owner Agent Framework | Mastra、Google ADK 2.0、Deep Agents；OpenAI Agents SDK 作基准 | 需求理解、计划、动态委派、结果综合、Review、Replan | 同任务实测，不预选框架 |
| Durable Execution Runtime | Restate、Temporal、Inngest、框架内建 Workflow/Checkpoint（Mastra、ADK、LangGraph） | 长任务、journal/checkpoint、重试、暂停/恢复、幂等、并发和运维 | 与 Agent Framework 分层评估，不把 Restate 视为 Agent Harness |
| Agent Host | Code-OSS Agent Host/AHP、ahpd SDK、原生 SDK/App Server、ACP Host | 会话、流、取消、恢复、多客户端与 Harness 适配 | 先验证现有 Code-OSS Host；不满足再选替代 |
| 本地/远程执行节点 | 原生 OS 限制、Rootless OCI、gVisor、MicroVM、SSH/WSL 节点 | 工作区、进程、网络、资源和权限隔离 | 按信任等级分层，不宣称单一容器即强沙箱 |
| 模型接入 | Provider 原生 SDK + 统一 Adapter/Registry/Router | 模型能力、账号、路由、成本和用量 | 保留原生能力，禁止静默替换 |
| 项目知识 | Tree-sitter、LSP、Git/文档索引、全文/向量混合检索 | 项目理解、来源追溯、上下文装配 | 自有领域模型，索引可重建 |
| 工具和平台集成 | 原生连接器 + MCP | Git、Issue、文档、设计、构建、测试、CI/CD | 权威写操作走原生受控连接器 |
| 远程 Agent 互操作 | A2A | 跨系统、跨组织的独立 Agent 协作 | 有明确场景再启用 |

技术候选、许可证和源码快照必须固定到精确版本/Commit。路线进入候选矩阵不表示已经兼容、可发行或安全通过。

### 1.3 当前实施约束与待决架构选择

- **不提前替换现有 C1 实施路径。** Human 已条件批准的 Code-OSS 工作台与 Rust Core 有限集成继续按 #155 的范围和前置门禁执行；这不是对完整商业产品最终桌面架构的冻结。
- **不把 Code-OSS 等同完整产品。** 最终产品应具有独立 Goal-first 主体验，并能进入 IDE 深度工作面；Code-OSS 可作为代码工作环境和当前受控集成资产。
- **不重复建设 Agent Host。** 优先核验 Code-OSS Agent Host/AHP 的真实扩展点、许可和发行能力；不能满足时，再比较 ahpd SDK、原生 SDK/App Server 与 ACP 适配。
- **Owner Agent Framework 不预选。** 使用同一真实任务对照 Mastra、ADK 2.0、Deep Agents，并以 OpenAI Agents SDK 作为基准；Restate/Temporal/Inngest 等 Durable Execution Runtime 单独比较。任何 Framework 或 Runtime 均不得成为工程事实或授权核心。
- **保持单一工程事实权威。** 当前 C1 继续使用获批 Rust Core；若未来考虑 TypeScript Core，必须证明其事务、安全和恢复能力并按正式变更流程批准。不能出现两套互相冲突的 Goal/WorkItem 状态。

---

## 2. 产品能力与用户工作方式

### 2.1 用户与 AI 团队的责任边界

| 角色 | 应承担的责任 | 不应承担的工作 |
|---|---|---|
| Human | 提出目标、约束、重大决策、授权和最终验收 | 日常任务拆分、逐个 Agent 调度、反复催办、代替研发测试 |
| AI Owner | 理解目标、组织研发、选择资源、综合结果、质量审查、持续推进 | 自行扩大授权、伪造证据、代替 Human 作重大决策 |
| 专业 AI 助手 | 按能力完成需求、设计、编码、测试、审查和文档等工作 | 自行创建不受控的正式项目事实或突破任务范围 |
| 工程执行节点 | 提供工作区、运行环境、工具、隔离和证据采集 | 自行决定业务目标和验收结论 |
| 工程核心 | 管理权威事实、事务、权限、预算、审计和状态转换 | 代替模型做语义推理 |

Owner 是持续责任，不是一个固定模型、固定 Agent 名称或长期打开的聊天窗口。一个 Goal 始终有一个权威 Owner 责任归属，但 Owner 可以调用不同模型、不同 Harness 和不同专业助手。

### 2.2 用户主工作空间

产品采用 Goal-first，而不是 IDE-first。默认启动进入项目和目标工作区；需要查看代码时才进入代码工作面。

| 工作面 | 主要内容 |
|---|---|
| 项目首页 | 项目状态、目标进度、当前 AI 工作、风险、待决策事项、最近成果 |
| 需求与设计 | 需求澄清、需求基线、产品设计、架构方案、设计决策和原型 |
| AI 团队 | 当前参与的助手、能力、任务分工、运行状态、成本和异常 |
| 工程执行 | 代码、差异、终端、构建、测试、工作区和执行环境 |
| 质量与审查 | 需求追溯、测试证据、独立审查、缺陷和风险 |
| 成果交付 | 交付物、版本、安装包、发布记录、用户文档和验收 |
| 项目知识 | 架构、规范、技术决策、历史经验、Skills 和来源 |
| 资源与策略 | 模型、Agent、Host、环境、凭据、预算、授权和集成 |

这些是同一项目工作流的不同工作面，不是相互独立的管理模块。用户看到目标、进展、风险和成果；Goal、WorkItem、Attempt、Evidence 等内部对象不应直接成为用户必须学习的产品语言。

### 2.3 完整研发闭环

1. Human 用自然语言提出目标、问题和约束。
2. Owner 检索项目事实，理解需求，识别不确定性；只有重大歧义才向 Human 澄清。
3. Owner 形成需求理解、范围、假设、验收条件和设计建议。
4. 按权限要求形成正式设计基线或等待 Human 决策。
5. Owner 生成带依赖关系的工作计划，评估是否需要并行助手。
6. 调度器依据能力、可用性、历史质量、环境、权限和预算选择执行资源。
7. 工程核心创建 Attempt、授权凭证和预算预留；执行节点准备隔离工作区。
8. Agent Host 启动原生 Harness，助手完成分析、设计、代码、测试或文档工作。
9. 收集代码差异、命令记录、构建和测试结果、制品及其他 Evidence。
10. 独立验证者和 Owner 对照验收条件进行审查；失败时生成新的 Attempt 或调整计划。
11. 形成可交付成果，展示已完成、未完成、风险和证据。
12. Human 执行需要其权限的最终验收；项目知识只从可信、可追溯的来源晋升。

简单任务允许 Owner 直接完成；复杂任务才使用多助手并行。并行工作必须具有独立范围和隔离工作区，不允许多个 Agent 无约束地同时修改同一工作树。

---

## 3. 总体系统架构

### 3.1 逻辑架构

~~~mermaid
flowchart TB
    H[Human] --> C[HyAgent Workbench]
    C --> CORE[Rust Engineering Core]
    C --> AHPC[AHP Client / Session UI]

    CORE <--> OWNER[Owner Runtime - Selected Harness]
    OWNER <--> MR[Model Registry / Router]
    OWNER <--> HOST[Agent Host - Selected AHP / Native SDK / ACP Host]

    HOST --> AD[Native SDK / App Server / ACP / CLI Adapters]
    AD --> EX[Execution Guard - Rust]
    EX --> ENV[Local / WSL / Remote / Cloud Execution Environments]

    OWNER --> KNOW[Project Knowledge and Skills]
    CORE <--> INT[Git / Issue / Design / Docs / CI Integrations]

    HOST --> EVID[Session Events / ChangeSets / Artifacts]
    EX --> EVID
    EVID --> CORE

    CORE --> DB[(SQLite Local / PostgreSQL Team)]
    CORE --> BLOB[(Local Artifact Store / S3)]
    OWNER --> RT[(Runtime Checkpoints)]
    KNOW --> IDX[(Derived Search Index)]
~~~

### 3.2 子系统职责边界

| 子系统 | 唯一职责 | 明确禁止 |
|---|---|---|
| Workbench | 用户体验、项目工作面、人工决策入口 | 保存第二份权威 Goal/Task 状态 |
| Engineering Core | 工程对象、事务、授权、审计、预算、证据和验收 | 承担 LLM 推理和 Agent Loop |
| Owner Runtime | 需求理解、计划、选择、委派、审查和 Replan | 直接获得无限文件、Shell 或网络权限 |
| Agent Host | Harness 生命周期、会话、消息、流、取消、重连 | 代替 Core 决定任务是否验收 |
| Execution Guard | 工作区、进程、沙箱、资源和凭据注入 | 自行创建业务授权 |
| Model Gateway | Provider 访问、模型目录、路由和用量采集 | 静默替换模型或绕过预算预留 |
| Knowledge Service | 建立可追溯的检索索引和上下文 | 把向量结果当成权威事实 |
| Integration Service | 对外部平台执行受控读写和回读 | 仅凭本地提交推定外部操作成功 |

### 3.3 进程和信任边界

逻辑分层不等于必须拆成大量微服务。首期采用模块化服务，只有在独立部署、资源隔离、扩展或安全边界确有需要时才拆分。

建议的运行边界：

- Product Client：候选 Code-OSS/Tauri/Electron/Web-first；客户端只承载用户体验，不拥有业务事实。
- HyAgent Core：独立 Rust 服务，拥有唯一工程数据库。
- Owner Worker：独立 TypeScript 进程，负责长任务和恢复。
- Agent Host：独立 Node 服务，加载经过审核的 Agent 插件。
- Execution Node：每台执行机器上的 Rust 服务，按短期许可执行进程和工作区操作。
- 数据库和对象存储：按个人本地、团队服务和企业部署选择。

Agent Host 插件不应和 Core 处于同一权限域；执行 Agent 的进程不应拥有 Core 数据库文件、管理员凭据或其他项目的文件权限。

---

## 4. 产品客户端、桌面工作台与 IDE 集成

### 4.1 先确定产品体验，再决定桌面容器

HyAgent 的产品主入口是 Goal/Outcome Home，不是 IDE Explorer。用户进入后应先知道项目当前目标、真实进展、风险、待决事项和交付结果；需要查看或修改代码时，再进入代码工作面。桌面容器不能决定产品信息架构。

| 路线 | 用户体验优势 | 主要成本/风险 | 必须验证 |
|---|---|---|---|
| Code-OSS 产品化客户端 | 可复用编辑、调试、终端、Diff、Git 等成熟工程体验；现有 #154/#156 资产可复核 | Fork 维护、Marketplace/微软扩展限制、IDE 心智容易覆盖 Goal-first 主体验 | Goal-first 主界面、AHP/Agent Host 实际可用能力、许可证与发行边界 |
| Tauri + 自建前端 | 桌面产品体验控制力强，Rust 本地集成自然 | 需自建 IDE 深度能力；Windows WebView2 与 Linux WebKit 差异 | 外部 IDE 深度集成是否足够，避免重复造 IDE |
| Electron + 自建前端 | 跨平台渲染一致，Web/Node 生态丰富 | 包体、内存和后台运行资源成本；需集成成熟编辑器能力 | 真实任务下启动、内存、安装升级、编辑器集成和维护成本 |
| Web-first + Local/Remote Host | 多设备、远程协作和云端扩展自然 | 本地执行仍需 Companion/Host；离线体验和本机凭据边界复杂 | 本地任务、断网恢复、远程任务切换和安全边界 |

Theia 不再作为默认产品底座。只有在其能以可验证优势解决上述路线无法满足的具体用户需求时，才重新纳入比较。

### 4.2 当前 C1 与最终产品架构的关系

- 当前 C1 是已获条件批准的有限集成：Code-OSS 工作台 + Rust Core；按 #155 的前置条件和退出标准推进，不擅自改成 Theia/Tauri/Electron。
- C1 证明的是真实项目身份、Goal/WorkItem 权威读取与持久化等有限能力，不等于完整 Goal-first 产品体验、Owner 智能运行、真实 Agent 派发或全产品桌面架构已验收。
- C1 的实现资产应保持模块边界：产品首页/Goal 工作区、IDE 编辑能力、Agent Host、Rust Core 可独立替换和演进，避免把业务逻辑写死在 Code-OSS Extension 或 Webview。
- 最终客户端技术选择由同一真实用户旅程、资源占用、可访问性、扩展许可、安装升级、远程能力和维护成本共同决定。

### 4.3 产品工作空间与 IDE 工作面的关系

产品界面围绕用户目标组织，工作面按需进入，不把内部工程对象直接暴露为导航：

1. **项目与目标**：项目状态、目标、下一步、风险、待决和结果。
2. **需求与设计**：需求理解、原型、架构方案、设计决策和版本差异。
3. **工作执行**：当前工作、AI 执行者、进度、代码差异、终端、构建和测试；Agent 团队作为上下文信息，不要求用户手工编排。
4. **质量与交付**：验收条件、独立验证、Evidence、制品、发布和已知问题。
5. **资源与设置**：已有 Agent/模型发现、连接状态、账号、权限、费用、数据位置和组织策略。

用户可从任意目标继续自然语言对话。系统自动维持上下文和责任链；普通执行事件聚合展示，重大风险和真正需要有权主体决定的事项单独提醒。

### 4.4 桌面与远程运行形态

- Windows 首个可试用交付沿用 #155 的 Windows x64 真实安装与运行门。
- Linux 桌面属于完整产品目标，按同一核心合同实现，不因首个 Windows 交付而取消。
- WSL2/Remote-SSH 是执行环境，不是独立产品主线；用户从同一 Goal 查看本地与远程任务。
- Web/远程客户端可作为团队/云端形态扩展；本地项目和凭据默认留在本地，远程执行必须由用户明确配置和授权。

### 4.5 UI/UX 质量原则

- 先完成用户任务流、信息架构和状态语义，再确定页面布局；不以漂亮的孤立页面代替真实业务交互。
- 中文用户态使用自然、准确、简洁的中文；内部协议、字节数、数据库字段和调试状态不直接呈现给普通用户。
- 目标进度、执行状态、验证状态、正式接受状态分开呈现；未知不得伪装成功或失败。
- 所有交互必须连接真实后端能力；演示数据明确标记，正式产品不允许模拟成功。
- 统一键盘、可访问性、窗口尺寸、长文本、错误/空/加载/离线状态的真实 UI 验收。

---

## 5. AI Owner 与智能运行层

### 5.1 Owner Agent Framework 与 Durable Execution Runtime 分层选型

Owner 是产品级持续责任，不是某个框架或单独聊天实例。选型必须证明框架能让 Owner 完成用户旅程，而不把日常规划、任务拆分、Agent 选择、结果汇总和恢复工作重新交给 Human。

先分成两个不可混淆的选型层：

- **Agent Framework / Harness：** 决定模型调用循环、上下文组织、工具/Skill、子 Agent、handoff、guardrail 和 Agent 内部协作。
- **Durable Execution Runtime：** 决定长任务如何持久化步骤、重试、等待外部事件/人工审批、崩溃恢复、并发与多实例运行。

两层可以组合，但不能把某一层的能力误认为另一层已经提供。Core 仍是 Goal、Attempt、Grant、EffectIntent、Evidence 和 Acceptance 的唯一权威；Runtime checkpoint/journal 只是执行恢复材料。

Agent Framework 使用同一真实任务进入对照矩阵：

| 候选 | 重点验证能力 | 主要风险/成本 |
|---|---|---|
| Mastra OSS | Agent、Workflow、Memory、Model Router、Tracing、工具审批和 TypeScript 集成 | Durable Agents 目前为 Beta；默认恢复配置、共享存储/缓存和工具幂等必须实测 |
| Google ADK 2.0 | Runner、SessionService、LongRunningFunctionTool、Workflow/RequestInput、ResumabilityConfig | 会话持久化不等于 invocation 自动恢复；需外部 trigger/Runner 和状态对账 |
| Deep Agents | 规划、任务分解、Subagent、Skills、上下文管理和记忆 | 基于 LangGraph；文件权限中间件不等于后端安全边界，Sandbox 不等于授权核心 |
| OpenAI Agents SDK（基准） | Handoff、Guardrails、Sessions、RunState/HITL、Tracing | Session/RunState 可保存对话与中断状态，但长期调度、运行恢复和工具副作用对账仍由应用负责 |
| Mastra OSS | Agent、Workflow、Memory、Model Router、Tracing、工具审批和 TypeScript 集成 | Runtime Checkpoint 与业务事实边界、恢复重跑、框架内外工具权限一致性 |
| Google ADK 2.0 | Graph/Dynamic/Collaborative Workflow、多语言和模型适配 | 与桌面本地运行、持久化和 TypeScript 产品栈的集成成本 |
| Deep Agents | 规划、任务分解、Subagent、Skills、上下文管理和记忆 | 默认文件系统/Shell 能力必须替换或受限；需核对底层 Runtime 与状态恢复 |
| OpenAI Agents SDK（基准） | Handoff、Guardrails、Sessions、Tracing、Sandbox Agent | 作为同任务基准，不因供应商归属而预设唯一选择 |

LangGraph 是 Deep Agents 的底层图执行/Checkpoint Runtime，不等同于完整的分布式 Durable Execution 服务。Restate、Temporal、Inngest 应在 Durable Execution 层单独比较；Mastra Workflow、ADK Resumability 和 LangGraph Checkpoint 则作为框架内建执行/恢复路径比较。不得把它们与 Agent Framework 混成一张无分层评分表。

### 5.1.1 统一 Owner 评测任务

每种候选使用同一真实项目、同一目标、同一模型能力级别、同一工具权限和相同预算：

1. 从自然语言目标理解现有工程和约束，输出可审查的目标理解及验收条件。
2. 在存在必要歧义时提出最少的关键澄清；不必要的歧义保留假设，不阻塞其他工作。
3. 形成可执行计划，自动决定单执行者或并行执行，解释依赖和选择依据。
4. 调用一个真实 Coding Agent，收集真实代码差异、测试和证据。
5. 处理中途人工决策、取消、失败和重试；不重复未知副作用。
6. 进程终止并重启后恢复 Owner 责任、任务状态和执行上下文。
7. 综合质量、耗时、Human 介入、返工、费用、恢复正确性和安全负例。

评分关注最终工程质量与用户负担，不以 Agent 数量、Workflow 节点数或框架自带功能数量决定胜负。

### 5.1.2 官方资料核验：框架与持久化能力的真实边界

本轮按 2026-12-13 可访问的官方资料核验，结果只用于定义对照合同，不构成技术选型：

| 候选层 | 已核实能力 | 关键限制/风险 | 对 HyAgent 的含义 |
|---|---|---|---|
| Restate Durable Runtime | Durable journal/replay、durable RPC、keyed state、promises/timers、跨进程/长时间等待；官方 AI Examples 已提供 OpenAI Agents SDK、Google ADK、Pydantic AI、LangChain 等集成样例 | 业务副作用若在完成后、journal 记录前崩溃，重试仍可能再次执行；工具必须幂等。Server 为 BSL 1.1，须按产品商业部署方式逐项审查 | 适合验证为 Owner 的长期执行/恢复底座，不应承担 HyAgent 工程事实、授权或验收权威 |
| Mastra Durable Agents | Workflow 包装 Agent Loop、断线重连与事件重放、工具审批暂停/恢复、可配置 checkpoint 和自动恢复 | Durable Agents 标记 Beta；默认 recovery.durableAgents 为 off；跨进程需共享存储、PubSub、Cache 和运行所有权/fencing；恢复可能重跑未持久化的工具结果 | 候选 TypeScript Agent Framework；必须把恢复配置、存储、重试和副作用幂等作为实测项 |
| Google ADK 2 | Runner/SessionService、LongRunningFunctionTool、ResumabilityConfig、Workflow/RequestInput 人工中断和恢复 | 会话存储可存活不等于原 invocation 自动续跑；需要外部触发器/Runner 重新驱动，并对工具副作用对账 | 适合比较多 Agent/Workflow 设计；必须单独补足持续调度和执行恢复控制面 |
| Deep Agents / LangGraph | 计划、Subagent、文件系统上下文、Skills、长期记忆、图状态 checkpoint 和 interrupt/resume | 内建 filesystem permission 只约束指定中间件工具，直接 backend 调用可绕过；Sandbox 是执行能力，不是授权边界；执行工具需外部隔离 | 可复用规划/上下文能力，但文件/命令权限必须由 HyAgent Core Broker + OS Execution Guard 强制 |
| OpenAI Agents SDK | Agent Loop、handoff、function/MCP tools、guardrails、sessions、RunState/HITL 和 tracing | Session 保存对话历史；RunState 可序列化中断执行状态，但应用仍需负责持久化、恢复调度、会话授权、外部副作用幂等和账本 | 作为高质量基准与原生 Agent Loop 候选；不能把 SDK session 当作 HyAgent Core 或完整 Durable Runtime |

#### 对照测试必须区分的三种“恢复”

1. **会话恢复：** 能否恢复历史消息、工具状态和 UI 流事件。
2. **运行恢复：** 进程崩溃后能否从已完成步骤继续，哪些模型调用/工具调用会重新执行。
3. **业务恢复：** 外部副作用是否已发生、是否需要回读、能否防止重复写入、Core 状态是否与外部系统一致。

三者不能用一个“支持 checkpoint/resume”标签代替。所有候选必须使用同一真实任务，注入进程终止、工具超时、审批等待、重复事件、断网和重启；记录重复模型费用、重复工具副作用、恢复耗时、数据一致性及 Human 介入。

### 5.2 Owner 工作循环

Owner 以事件触发和可恢复工作流运行：

1. **Observe**：从 Core 读取 Goal、最新决策、授权、WorkItem、Attempt 和 Evidence。
2. **Understand**：装配项目上下文，识别目标、约束、依赖、未知项和风险。
3. **Propose**：生成结构化需求理解、设计建议或任务计划。
4. **Validate**：Core 检查对象关系、权限、预算、范围和状态转换；需要 Human 决策的项目进入等待。
5. **Plan**：生成 DAG 工作计划，明确每项工作输入、输出、依赖、能力、环境和验收条件。
6. **Select**：根据 Agent Capability Registry 选择助手、模型、Skills、Host 和 Execution Environment。
7. **Dispatch**：Core 创建 Attempt、Grant、BudgetReservation 和 EffectIntent，Agent Host 创建会话。
8. **Observe Execution**：收集会话事件、进度、工具结果、代码变化和运行状态。
9. **Review**：独立验证结果，检查需求覆盖、代码质量、测试和安全边界。
10. **Replan**：失败时定位原因，调整计划、资源或环境；不重复执行未知副作用。
11. **Deliver**：汇总成果、Evidence、剩余风险和需要 Human 的决定。
12. **Recover**：进程或机器重启后，从 Core 重新读取权威事实，从选定 Owner Runtime 的持久化检查点恢复运行，先对账再继续。

### 5.3 Owner 与工程核心的边界

Owner 只能通过结构化工具提出意图或提案：

- ReadProjectContext
- ReadGoal / ReadDecision / ReadWorkItem
- ProposeRequirement
- ProposeDesignDecision
- ProposeWorkPlan
- RequestAgentDispatch
- RequestApproval
- SubmitReview
- SubmitDeliveryCandidate

Core 负责验证和提交正式状态转换。模型生成的 JSON、计划、文本或工具调用不能直接修改授权、正式设计基线或 Acceptance。

### 5.4 持久化和副作用

Owner Agent Framework 的 Workflow/Runtime Checkpoint 仅是运行恢复数据，不是工程事实。Core 中的 Attempt、EffectIntent、Event、Evidence 和 Acceptance 才是权威事实。

所有外部副作用必须具备：
- 幂等键；
- 操作前授权；
- 操作意图持久化；
- 操作后回读；
- 超时后的 Unknown 状态；
- 重试前对账；
- 可审计的操作者、范围和结果。

不同 Owner Runtime 在恢复时可能重放中断步骤，因此不能依赖“Workflow 只执行一次”；必须在 Core 和 Connector 层落实幂等与对账。

### 5.5 多助手调度

调度器由确定性约束和模型辅助决策组成：

- 硬约束：授权、能力、数据范围、环境、预算、并发、供应商可用性。
- 评分因素：任务能力匹配、历史质量、成功率、时延、成本、上下文容量和资源负载。
- 资源选择：Agent Instance + Harness + Model + Skill + Host + Environment 的组合。
- 并行条件：工作依赖可拆分、文件写范围不重叠、预算足够、结果可独立验证。
- 冲突处理：使用独立 Worktree 和写租约；合并由 Owner/Review 负责。
- 失败处理：保留 Attempt 和证据，不覆盖失败记录；可重新分配执行者。

不建立固定“架构师 Agent / 开发 Agent / 测试 Agent”人格清单。角色是任务能力描述，执行者根据能力和约束动态选择。

### 5.6 端到端执行时序

~~~mermaid
sequenceDiagram
    actor Human
    participant UI as Goal-first Product Client
    participant Core as Rust Core
    participant Owner as Selected Owner Agent Framework
    participant Host as Selected Agent Host
    participant Guard as Rust Execution Guard
    participant Agent as Native Agent
    participant Verify as Test and Review

    Human->>UI: 提出目标与约束
    UI->>Core: 创建/修订 Goal
    Core-->>Owner: GoalChanged 事件
    Owner->>Core: 读取项目事实和授权
    Owner->>Core: 提交需求理解与计划提案
    Core-->>UI: 需要决策时请求 Human 审批
    UI-->>Core: Human 决策/授权
    Owner->>Core: 创建 WorkItem、Attempt、Grant、BudgetReservation
    Owner->>Host: 创建 Agent Session
    Host->>Guard: 请求隔离工作区和执行许可
    Guard-->>Host: Workspace / Permit
    Host->>Agent: 启动 Harness 并发送任务
    Agent->>Guard: 文件/命令/测试操作
    Guard-->>Agent: 执行结果
    Agent-->>Host: 会话事件和结果
    Host-->>Core: Session、Usage、ChangeSet、Artifact
    Verify->>Guard: 独立测试/只读审查
    Guard-->>Verify: 测试与审查 Evidence
    Verify-->>Core: Verification Evidence
    Owner->>Core: 综合审查和交付候选
    Core-->>UI: 交付结果、风险和验收请求
    Human->>UI: 最终验收
    UI->>Core: 记录 Acceptance
~~~

---

## 6. Agent Host 与成熟技术复用

### 6.1 Agent Host 路线与复用优先级

Agent Host 管理 Harness 进程、Agent Session、流式事件、取消、恢复和多客户端连接；Harness 承担具体 Agent Loop、工具和模型行为。二者都不拥有 HyAgent Goal、WorkItem、授权或验收事实。

**第一验证对象：当前 Code-OSS 1.149.0 源码所包含的 Agent Host/AHP。** #156 固定的上游源码快照已发现 Agent Host/AHP 相关实现，但 Fork 中存在源码不代表产品构建可直接启用完整 Host、所有 Harness 或 VS Code 正式发行版服务。必须核验：

- Agent Host 的构建开关、扩展点、API 稳定性及跨进程生命周期；
- AHP 连接、快照、增量事件、断线重连、取消、恢复、多客户端和远程连接；
- 可合法发行的 Host 代码、Agent 适配器、模型/账号认证及第三方依赖；
- 与当前 #156 桌面产品构建、Windows/Linux 运行和升级的实际兼容性；
- Host 插件与 Agent 进程的权限边界、工具调用可拦截性和证据完整性。

**替代与补充路线：**

1. 原生 Agent SDK / App Server：优先用于能够提供稳定会话、取消、结构化事件和恢复能力的厂商 Agent。
2. ahpd SDK：作为 AHP Host 与多 Agent 插件的可复用候选，固定 Commit/包哈希并验证其插件、Computer、Policy、Usage 和发行边界；不直接复用其产品 UI、Tasks 权威或预算授权账本。
3. ACP：作为未提供 AHP 路径的独立 Coding Agent 适配方式；需核验协议版本、能力协商、取消、会话恢复和工具权限。
4. CLI：只有非交互输入、机器可读事件、退出码、取消和会话恢复足够稳定时，才纳入自动执行等级。
5. GUI 自动化：只作人工辅助或最后备选，不作为产品调度主路径。

不得为了“统一”而强行把所有厂商 Agent 包装成相同功能。必须保留各 Harness 的真实能力、认证和限制。

### 6.2 ahpd 不应成为 HyAgent 的产品 Owner 或事实核心

以下功能不应直接作为 HyAgent 权威业务能力：

- ahpd Tasks/Plans：不作为 HyAgent WorkItem 权威库；避免第二套任务状态。Claude 插件的 hostTasks 默认开启，集成时必须关闭，不能让 Agent 的任务工具落入 ahpd 自有任务清单。
- ahpd Host Tools：ACP/Claude 插件默认可向 Agent 提供 Host Tools；集成时必须显式关闭默认 hostTools，或将其替换为仅包含 HyAgent Core Work API 的受控工具集合。
- ahpd Policies/Usage：不作为 HyAgent 唯一授权与预算账本；其策略开关默认关闭。源码显示模型 USD/Token 用量在调用结束后记账，并发模型调用可能同时通过剩余额度检查；Calls/Turns 则在调用开始时计数，部分 Session Tool 已有调用前预留。
- ahpd Computer：已有 Git 对象只读挂载、符号链接检查、镜像 allowlist 和可选 gVisor 等防护，但不能把项目路径目录登记等同于完整文件系统/网络沙箱。
- ahpd Plugin：插件在 daemon 权限下运行，不能加载不可信代码。
- ahpd Model Gateway：可评估作为 Provider 代理和凭据转发，但预算预留与最终账单对账仍由 Core 负责。

HyAgent 应提供自己的 Core Work API / MCP Server，Agent 只能在分配的 WorkItem 范围内读取任务和提交进度/成果，不得绕过 Owner 创建正式工作项或修改验收状态。

### 6.3 ahpd 安全限制和加固条件

源码和官方文档发现以下明确边界：

- Session 选择 Host 本机执行时，Host 用户权限范围不是沙箱；Docker Computer 会隔离进程和文件系统，但显式 bind mount 仍暴露挂载路径。
- Docker 容器默认共享 Host Kernel；只有明确使用 gVisor 等 OCI Runtime 才能获得额外系统调用隔离。
- Docker 容器本身不隔离网络；网络出口需要单独限制。
- Computer 插件的某些配置允许广泛镜像、Dev Container 和挂载；必须显式 allowlist。
- computer:write 等高权限能力可能触及 Host 资源；不能向普通 Agent 暴露。
- Host 插件执行于 daemon 权限域；不可信插件必须隔离进程或拒绝加载。
- 策略系统默认关闭，必须显式启用并验证部署配置。其模型 USD/Token 限额仍存在并发在途调用的超额窗口（实际用量在调用后入账）；Calls/Turns 在调用开始时计数，部分 Session Tool 已实现调用前预留。

因此集成必须满足：

1. Agent Host 使用独立低权限运行身份。
2. 仅允许审核并固定哈希的 Agent/Host 插件；Claude/ACP 默认 Host Tools 与 Claude Host Tasks 必须关闭，或显式替换为 HyAgent Broker。
3. 默认每个 Attempt 使用独立工作区和隔离执行环境。
4. 复用其已有的 fetch-mode Git 对象只读挂载、符号链接检查、镜像 allowlist 等防护；Docker/OCI 镜像按 digest allowlist，禁止任意镜像和任意 bind mount。
5. 默认关闭不必要的外网、宿主机目录、Docker Socket、SSH Agent 和凭据访问。
6. 使用独立 Execution Guard 执行文件/进程权限；不能仅依赖 Host 插件 Policy。
7. 预算由 Core 预留和结算；对模型 USD/Token 这类调用后才知道的实际费用，执行前按保守估算预留并限制在途并发，执行后按 Provider/Host 回报和账单回读结算。Agent Host 用量只作为采集来源。
8. 在权限拒绝、越权访问、恶意项目配置、符号链接逃逸、容器逃逸尝试和并发超额等负例上完成真实验证。

### 6.4 协议分层

| 协议 | 适用层 | 不承担的职责 |
|---|---|---|
| AHP | 多客户端与 Agent Host 的会话状态同步、快照、重连和动作序列 | 不负责 Owner 计划和项目工程事实 |
| ACP | Agent Host 与单个 Coding Agent 的消息、工具和权限交互 | 不负责多客户端会话协调 |
| MCP | Agent 与工具/数据服务连接 | 不作为 Agent-to-Agent 或项目任务状态协议 |
| A2A | 独立远程 Agent 的发现、任务和 Artifact 交换 | 不强制用于同一 Owner 内部的子 Agent |
| Agent Skills | 专业知识和工作流程能力包 | 不作为权限或可信执行边界 |

MCP 必须进行协议版本协商；2026-07-28 规格已调整为无状态核心并将 Tasks 作为扩展，不能简单沿用旧版有状态会话假设。

### 6.4.1 AHP/ACP 协议版本治理与工具生命周期合同（2026-12-14）

近期官方 Agent Host 文档进一步明确了 AHP 的进程边界和客户端工具生命周期；ACP 仓库也明确区分稳定 v1 与预览中的 v2。两项事实会直接影响 HyAgent 的长任务连续性和适配器兼容策略。

#### AHP：Host 会话权威与 Client 工具贡献必须分开

- Agent Host 是 Session 的权威持有者；Client 通过 URI-addressed channels 订阅资源初始快照和有序 actions。重连时 Host 提供遗漏 actions 或新的完整快照。HyAgent Client 必须按序号应用、拒绝重复/过期 action，并在检测到序列缺口时重新同步。
- 当前 VS Code 架构中，本机 Client↔Host 使用 message port；远程 Client↔Host 使用 AHP JSON-RPC over WebSocket。AHP Host 可作为本机 utility process，也可作为独立远程 server。
- **关键连续性约束：由某个编辑器窗口/Extension Host 贡献的工具，只在该 Client 仍连接时可用。** 因此，任何保证长任务自主继续所必需的工具、权限检查、Core API 和执行能力，必须部署在 Agent Host 或独立 Execution Node/Connector；不能只实现为 Workbench Extension 的临时工具。Extension 提供的交互工具可以作为可选能力，断开后应明确标记 unavailable，不得让 Host 假定其仍可调用。
- 官方 `code agent host` 命令默认启动 localhost 并使用连接 token；`--tunnel` 使用 VS Code dev tunnel。不得推定 Code-OSS 1.149.0 Fork 已包含可发行的该 CLI/Server，也不得把 VS Code dev tunnel 当作 HyAgent 通用远程接入方案；必须在固定 Fork 的实际构建产物中核验命令、组件、许可、认证和升级生命周期。

#### ACP：稳定基线与预览协议分开治理

- ACP 官方仓库当前将 **Protocol v1 标记为 stable**；v2 schema/协议处于 Preview，尚未冻结。首个正式适配基线应采用 v1；v2 只允许作为显式 opt-in 的实验适配，不得因仓库已有 v2 schema 就默认启用。
- 每次连接必须完成 `initialize` 协议版本协商和 capability negotiation。缺失的 capability 视为不支持；不能根据 Agent 名称或文档宣传推断其具备 `session/list`、`session/resume`、取消、文件系统、终端或认证能力。
- v2 适配必须按其 migration guide 处理 API 变更，不能把 v1 的 Client 文件系统/Terminal 能力直接映射到 v2；未协商/未实现的能力必须拒绝或降级为明确的只读状态。
- AHP 与 ACP 仍是互补层：AHP 管理多 Client↔Host 的会话权威与状态同步；ACP 是 Host↔单个 Agent 的适配协议。ACP Session 不是 HyAgent Goal/WorkItem/Attempt，AHP 的状态也不是 HyAgent Grant/Evidence/Acceptance。

#### 产品验收必须增加的协议负例

1. Client UI 断开后，Host 会话按合同继续；所有依赖 Client 工具的调用立即标记不可用，不得假成功或无限等待。
2. 重新连接后，先补齐遗漏 actions；若 Host 无法补齐，则下发完整快照；重复、乱序、序列缺口和 Host 重启后恢复均验证幂等。
3. 两个 Client 同时观察/控制同一 Session，状态一致；一个 Client 退出不终止 Host Session。
4. Host 侧工具在 Client 断开期间仍可安全工作；Client 侧工具在断开后必须拒绝。
5. ACP v1 Agent 完成 initialize、能力协商、new/prompt/cancel/resume（仅在其 capability 明确支持时）；不支持的能力必须 fail-closed。
6. ACP v2 在默认配置下不被协商；仅显式启用后按 v2 schema/migration 合同执行，且不能把 v2 Preview 描述为稳定兼容性承诺。
7. Host/Agent 认证、短期连接 token、远程 TLS、权限请求和 Core Grant 独立验证；协议层的 permission request 不能直接生成 HyAgent Grant。

本节只细化技术候选和 POC 验收合同，不冻结最终 Agent Host/ACP 选型，不改变 #149/#155/#151 授权或 C1 准入状态。

### 6.5 Harness 接入等级与 CodeBuddy 状态

每个 Agent 的接入方式必须按能力等级登记，不能只显示“已连接”：

1. Native SDK：可获得结构化事件、取消、会话恢复和用量时优先采用。
2. App Server：使用官方会话服务协议，核对审批、恢复、权限和事件完整性。
3. ACP：适用于提供 ACP Server 的独立 Coding Agent；必须做版本和能力协商。
4. CLI：只有具备稳定非交互输入、机器可读事件、退出码、取消和会话恢复能力时，才可进入受控自动化等级。
5. GUI 自动化：只作为人工辅助或最后备选，不作为核心研发调度基础。

CodeBuddy 的公开、稳定 CLI/SDK/App Server 能力尚未由当前项目证据确认。接入状态必须标为 UNKNOWN，等待核验实际版本和官方接口；不得因为本地桌面客户端可用就宣称具备可调度集成。没有稳定接口时，不能把坐标点击或非公开协议当作正式产品能力。

---

## 7. 执行环境与安全架构

### 7.1 Execution Node

每个本地或远程执行节点运行 HyAgent Execution Node，负责：

- 发现操作系统、CPU、内存、磁盘、编译器、SDK、容器运行时和工具版本；
- 创建/回收 Git Worktree、临时目录和测试环境；
- 按 Grant 启动 Agent/Harness 进程树；
- 文件系统访问控制、命令执行、网络限制和凭据注入；
- CPU、内存、磁盘、进程数、执行时长和并发限制；
- 采集 stdout/stderr、进程退出码、文件变化、测试报告和资源使用；
- 取消、清理、恢复和异常回收。

Execution Node 是操作系统执行边界，不拥有 Goal/WorkItem 的业务决策权。

### 7.2 工作区隔离

- 每个可写 Attempt 独立 Worktree 或独立容器卷。
- 分析/审查任务默认只读挂载。
- 多 Agent 并行时每个 Agent 拥有自己的写范围。
- 工作区必须进行真实路径解析和符号链接检查，防止路径穿越。
- 共享 Git 对象可以只读复用；不同 Agent 的 refs/index/worktree 写操作必须隔离。
- 合并前审查嵌套 Git、Git hooks、submodule、配置和脚本等可能影响 Host 的文件。
- Worktree 只提供文件版本隔离，不等于操作系统安全沙箱。

### 7.3 不同操作系统的执行策略

**Windows：**

- 普通用户权限运行，不要求日常使用管理员身份。
- 使用受限访问令牌、文件 ACL、Job Objects 和受控进程启动。
- 对兼容的任务评估 AppContainer；不能满足隔离时使用 WSL2/容器/受控 VM。
- 需要访问宿主机目录时使用明确挂载清单，禁止任意目录访问。
- 对不能被强制约束的第三方 Harness 标记为 Trusted Local Execution，不宣称具备强沙箱能力。

**Linux：**

- 使用非 root 用户、user/mount/pid/network namespace、seccomp、Landlock、cgroups v2。
- 优先 rootless OCI Runtime；根据兼容性和风险选择 gVisor。
- 高风险、不可信代码或多租户云任务使用 Firecracker/Kata 等 microVM 路线。
- 默认无外网；按任务授权域名/代理出口。
- 禁止挂载宿主机 Docker Socket、SSH Agent 和宿主机敏感目录。

**WSL2 / Remote SSH：**

- 在对应 Linux/远程机器运行 Execution Node。
- Windows UI 只负责连接和展示，不假设 Windows 文件路径与 Linux 路径语义相同。
- 远程节点通过主动出站 mTLS/HTTPS 连接控制面，不要求用户开放公网入站端口。
- 远程主机的 Host Key、证书、凭据、环境和工具版本必须可核验。

### 7.3.1 OS 隔离机制的真实保证与限制

不同 OS 机制不能互相替代，也不能把“使用容器/Job Object”直接等同于强沙箱：

| 机制 | 能提供的保证 | 不提供的保证 / 已知限制 | HyAgent 使用边界 |
|---|---|---|---|
| Windows Restricted Token + ACL | 以低权限身份运行，限制可访问对象、目录和系统权限；通过独立 SID/DACL 限定项目、临时目录和缓存 | 同一用户身份下的其他资源仍可能可达；路径检查若不使用已打开句柄会有重解析点/TOCTOU 风险 | Windows 本地受限执行的基础；每个 Attempt 使用独立低权限身份/授权范围 |
| Windows AppContainer | 通过 AppContainer SID、能力声明和对象 ACL 限制文件、网络及系统资源访问 | 并非所有开发工具/第三方 Harness 都兼容；能力配置错误会扩大访问；需验证未打包/打包进程的实际启动方式 | 作为兼容任务的更强本地隔离候选；必须实机验证编译器、终端、调试器和文件访问 |
| Windows Job Objects | 进程树归组、生命周期控制、Kill-on-close、CPU/内存/进程等资源限制 | 不是文件/网络访问安全边界；旧版 Job Security Limitations 已不再作为现代 Windows 的安全限制机制 | 仅用于进程回收和资源治理，必须与 Token/ACL/AppContainer 组合 |
| Linux namespaces + rootless OCI | 隔离 PID、mount、network、user 等视图和身份；降低对宿主机 root 的依赖 | 容器仍共享宿主 Linux Kernel；错误的 privileged、host mount、host network 或 Docker Socket 会破坏隔离 | 普通受限任务的基础执行层；默认无特权、无任意挂载、无宿主 Socket |
| Linux Landlock | 非特权进程可叠加文件系统/网络访问规则，限制当前进程及未来子进程的 ambient rights | 预先打开的 FD 不受新规则限制；部分 /proc FD、特殊文件系统和文件操作不能被完整限制；需核对内核 ABI | 启动前关闭不需要的继承 FD，再应用规则；对 Landlock 不支持项使用其他 OS 控制补足 |
| Linux seccomp | 通过 BPF 过滤系统调用，减少暴露的 Kernel syscall 面 | Kernel 文档明确指出 seccomp filter 本身不是 sandbox；不负责文件/网络业务策略 | 与 namespaces、Landlock、LSM、cgroups 组合使用，不单独宣称强隔离 |
| cgroups v2 | 对 CPU、memory、IO、process 等资源进行层级限制和委派 | 资源治理不是文件/网络安全边界；错误委派可能让子进程修改不应修改的父级资源 | 用于资源上限、并发和失控进程治理 |
| gVisor / microVM | gVisor 通过用户态 Kernel 降低直接暴露宿主 Kernel 的系统调用面；microVM 提供更强虚拟化边界 | 额外运行时/兼容性/资源成本；仍需网络、凭据和挂载策略；不能把产品权限逻辑交给沙箱 | 高风险/不可信代码和多租户云执行候选，按场景选择，不要求首个本地原型必须具备 |

#### WK-03 当前源码的 Windows 持久化安全前置（exact HEAD 只读审查）

对 PR #152 exact HEAD `b95feb375d79781f01d378914a8a2f4d35d59c1c` 的 `store.rs` 和 `persistence.rs` 做了只读源码核验：

- Unix 新建数据库通过 mode `0600` 限制 group/world 权限，并拒绝 `nlink != 1` 的硬链接别名；T52/T79 对应测试均为 `cfg(unix)`。
- Windows 新建数据库不设置显式 DACL，文件权限继承父目录 ACL；源码注释明确要求部署方验证包含目录 ACL。当前 Store 未提供 Windows DACL 自检。
- 硬链接别名检查目前仅在 `cfg(unix)` 生效；Windows 没有等价 link-count 检查和对应负例测试。
- Windows 路径拒绝依赖逐级 `symlink_metadata` 预检；代码明确承认该预检不是对并发路径替换的 TOCTOU 防护。不能只依赖路径字符串检查。
- 因此 Windows C1 必须把 Core 数据库和备份固定在 ACL 已验证的 per-user data directory（如应用私有 LocalAppData 子目录），并补 Windows DACL/reparse-point/hard-link 负例；后续真实 Agent 执行必须使用与 Core 不同的受限身份/AppContainer/OS Guard，不能让同用户 Agent 进程直接读写 Core DB。
- 这些要求不改变当前 WK-03 既有代码授权，也不意味着本轮已完成 Windows 安全实测。107 项 Windows 机器测试回执不能自动证明 DACL 或硬链接安全。

#### C1 Windows WorkspaceIdentity v1（设计合同，尚未实现）

首个 Windows C1 仅支持本地 NTFS/ReFS 目录；工作区身份以 OS 文件对象身份为权威，不使用 folder name 或绝对路径哈希。Rust Core 必须自行打开并核验目录句柄，不接受 Webview/扩展传入的路径字符串作为最终身份。

- 使用 `CreateFileW` 打开目录（`FILE_READ_ATTRIBUTES`、`OPEN_EXISTING`、`FILE_FLAG_BACKUP_SEMANTICS`），不设置 `FILE_FLAG_OPEN_REPARSE_POINT`，使 symlink/junction 解析到实际目标；从同一个 handle 读取 `FILE_ID_INFO`，以 `VolumeSerialNumber + 128-bit FileId` 作为本机对象身份。查询卷类型，拒绝 UNC/网络/设备路径、非目录、非 NTFS/ReFS、未知文件系统及 API 不支持。
- `FILE_ID_INFO` 能识别单台计算机上的文件对象，但文件系统不保证 File ID 跨时间永久唯一，可能复用/变化；`CreationTime` 可由 `SetFileTime` 修改且文件系统精度不同。若使用 CreationTime，只能作为辅助防误绑见证，不能宣称永久 UUID 或安全防伪。任何 ID/见证缺失或不一致均 fail-closed，转为用户显式 rebind。
- 保留目录句柄直到 workspace binding 事务提交；提交前重新打开用户选择的原路径并比较 `FILE_ID_INFO`，路径若已被替换成另一对象则中止。句柄与路径的竞态不得靠预先 canonicalize 字符串掩盖。
- junction/symlink 等别名只要最终解析到同一目录对象就得到相同身份；路径大小写差异不能通过字符串 lower-case 推断同一性（Windows case-sensitive directory 可能包含不同对象）。同卷改名保留对象身份；跨卷复制/移动得到新身份，C1 不按目录名自动认领旧 Project，后续必须显式 rebind 并写审计事件。
- 多根工作区：逐根取得对象身份，按固定字节序排序、去重并使用根数量/长度前缀与 `hyagent.workspace.win32.v1\0` 域分离后计算 SHA-256；如果 C1 无法可靠支持多根则明确拒绝，不退化为 URI/folder name。
- Core DB 只保存 `identity_version + identity_digest`、ProjectId 与必要的时间/展示字段；不保存绝对根路径，不把根路径输出到 Webview、审计事件或普通日志。digest 仅为身份键，不是加密或同用户保密边界。
- Store 增加 schema v6 `workspace_bindings`，`identity_digest` 唯一，`project_id` 外键/唯一约束；`resolve_or_create_workspace(identity, display_name)` 在 IMMEDIATE SQLite 事务内完成查询/新建 Project、`PROJECT_CREATED`、`WORKSPACE_BOUND` 和绑定回执。并发首次打开只能产生一个 ProjectId；提交后 IPC 响应丢失时重试只读回既有绑定；同名不同根绝不合并；旧 Project 默认未绑定，只有用户明确选择并确认后才可建立绑定。

官方 API 依据：[FILE_ID_INFO](https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_id_info)、[GetFileInformationByHandleEx](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getfileinformationbyhandleex)、[SetFileTime](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-setfiletime)。

该算法与事务要求是 C1 设计合同；未执行 Windows API 实测、并发替换测试或 schema v6 迁移，不得标记实现/验收通过。

#### Code-OSS Extension Host 的同用户信任边界（C1 必须遵守）

Code-OSS/VS Code Extension Host 不是扩展沙箱。Microsoft 官方运行时安全说明明确：Extension Host 与产品本身具有相同 OS 权限，扩展可以读取/写入本机文件、访问网络、启动外部进程和修改工作区设置。因此，C1 的 per-user DACL 只提供跨 OS 用户保护和目录完整性保护，**不能隔离同一用户权限下的其他扩展**；`globalStorageUri`、扩展 API、Webview CSP 也不能替代 OS 安全边界。

- **固定上游能力及限制（Code-OSS 1.149.0 exact commit）：** 上游已提供 `extensions.allowed` 应用级配置和企业策略 `AllowedExtensions`（policy minimumVersion 1.96）；但默认值是 `'*'`，未配置策略时即允许全部扩展。`AllowedExtensionsService` 会在 Gallery 安装准入和本地 VSIX 安装路径执行检查，CLI 安装也进入同一管理服务；因此可以复用该机制，但不能把“存在 allowlist 设置”误认为默认已经安全。
- **安装准入与激活准入均有上游机制，但覆盖对象不同：** Gallery 安装由 `canInstall()` 检查；本地 VSIX 安装由 `ExtensionManagementService.install(vsix)` 检查；CLI 进入相同管理服务。Workbench 的 `src/vs/workbench/services/extensionManagement/browser/extensionEnablementService.ts` 也注入 `IAllowedExtensionsService`，对已安装的 `ExtensionType.User` 扩展执行 `isAllowed()`，不允许时置为 `DisabledByAllowlist`；配置变化会触发扩展状态重新计算。因此该固定版本已有安装与用户扩展激活双重控制，不需要另造平行机制。
- **Gallery 版本策略存在上游缺陷：** 固定 1.149.0 的 `AbstractExtensionManagementService.canInstall(IGalleryExtension)` 调用 `AllowedExtensionsService.isAllowed()` 时只传 `{ id, publisherDisplayName }`，丢弃 Gallery 对象中的 `version`、`prerelease`、`targetPlatform`；`isAllowed()` 因版本为 `'*'` 而跳过版本数组校验，也无法识别 prerelease。因此 `extensions.allowed` 的版本数组/`stable` 规则在该 Gallery 实际安装路径中不能证明有效（VSIX 路径会从 manifest 传入版本，行为不同）。若未来开放第三方扩展，产品 fork 必须传递完整 `IGalleryExtension` 并在最终兼容版本解析后再次校验，覆盖依赖、扩展包和自动更新；C1 deny-all 默认路径不受此缺陷影响。
- **版本策略负例：** 稳定版 allowlist 拒绝 prerelease；精确版本数组拒绝未列版本；target-platform 后缀不匹配拒绝；Gallery、VSIX、CLI、依赖/extension pack、更新路径结果一致。未修复并实测前，不把版本 pin 作为有效安全保证。
- **系统扩展的例外边界：** Workbench 激活检查仅对 `ExtensionType.User` 执行 allowlist；随应用包安装的 `ExtensionType.System` 不走该限制。因此 HyAgent 自有内置扩展必须是随包固定版本/哈希的系统扩展，并在构建/启动时验证包内文件身份；不能把任意第三方扩展伪装成 system/builtin。
- **当前桌面候选的实际缺口：** PR #156 exact HEAD 的 `desktop-config.json`、`prepare_codeoss.py` 和 `verify_packaged_workbench.py` 尚未设置或验证 `extensions.allowed` deny-all 默认；`product.json` overlay 也未包含此策略。不得把上游已有机制误认为当前安装包已经启用。C1 必须把源策略 patch、provenance receipt、打包产物校验和首次启动安装/激活负例纳入同一纵向验收。
- **C1 默认信任策略：** `extensions.allowed` 默认 `'*'`，不配置策略时允许全部扩展。C1 必须在首次启动前将其覆盖为 deny-by-default 的明确允许列表；应用级企业策略 `AllowedExtensions` 可用于受管设备，但普通用户设置仍可被用户修改，不能将可编辑设置描述成抵御用户本人或恶意同用户代码的 OS 安全边界。产品应明确允许列表的权威来源、用户例外授权/撤销方式，并验证 Gallery、VSIX、CLI、自动更新、依赖/扩展包和工作区推荐路径；已安装用户扩展应由 `DisabledByAllowlist` 实际拒绝激活。
- **用户例外授权：** 用户主动启用第三方扩展前，明确提示该扩展可获得当前用户权限并可能读取 Core DB、WAL/SHM、备份、项目文件和可访问凭据；记录扩展 ID、来源、版本、包哈希、许可证和授权时间。撤销授权后扩展必须停止激活；不能只从安装界面隐藏它。
- **Core 数据边界：** Core DB 的 DACL 只保护其他 OS 用户、意外路径重定向和目录完整性；同一用户下的其他扩展仍视为可访问 Core 数据的潜在主体。C1 不把该模型宣称为防御同用户恶意扩展的隔离方案。若未来必须抵御同用户恶意扩展，需把 Core/敏感凭据迁移到独立受限 OS 身份或受控服务，并通过窄 IPC 提供授权 API。
- **Marketplace 与扩展来源：** Microsoft 明确不允许 Code-OSS fork 等替代产品访问 Visual Studio Marketplace；不得复用微软 Marketplace endpoint、品牌、服务或安全背书。Open VSX/自建 registry 仅为独立候选，必须单独建立来源校验、签名/哈希固定、漏洞与恶意代码扫描、撤销、更新和许可证审查；在这些能力形成前，C1 不接入外部扩展市场。
- **产品验证：** 至少验证未经授权 VSIX 的 GUI/CLI/推荐扩展/自动更新入口均被拒绝；篡改内置扩展文件或哈希不匹配时启动 fail-closed；显式授权后扩展权限风险提示可见且授权可撤销；Core 数据目录权限不能被误报为扩展级隔离。

官方依据：Microsoft [Extension runtime security](https://code.visualstudio.com/docs/configure/extensions/extension-runtime-security)；[Visual Studio Code FAQ—Marketplace access](https://code.visualstudio.com/docs/supporting/faq)。

#### 当前产品的分级策略

- **Trusted Local Execution：** 用户明确接入的本地工程和可信 Agent；使用用户权限、Core Grant、独立工作区和资源控制。不得宣传为能够抵御恶意代码。
- **Restricted Local Execution：** 独立低权限身份、ACL/Restricted Token、Job Object；兼容时增加 AppContainer；文件句柄、网络和秘密由 Execution Guard 限制。
- **Strong Isolation：** 对不可信 Skill/Agent/项目脚本或多租户任务，使用受限 OCI + gVisor 或 microVM/远程隔离节点；网络默认拒绝，按任务授权出口。

Windows Sandbox/测试 VM 目前不作为开发前置，按 Human 最新决定暂缓；没有实测的 AppContainer/gVisor/microVM 组合不得标记为 PASS。强隔离能力可在后续真实部署环境具备时验证，不得以 Worktree、Prompt、Docker 默认容器或 Job Object 单独代替。

### 7.4 分级授权

| 动作 | 默认策略 |
|---|---|
| 项目只读、代码检索、文档读取 | 自动执行 |
| 授权工作区内文件修改 | 按 Goal/Attempt 授权 |
| 构建、测试和临时进程 | 按环境策略和资源预算执行 |
| 访问网络、外部 API、第三方服务 | 最小 allowlist，按连接器授权 |
| Git Commit / Push、Issue/PR 写入 | 分级授权和回读 |
| 发布、删除、权限变更、重要数据操作 | 严格审批 |
| 越权文件访问、未知命令或策略不确定 | Fail Closed |

授权凭证必须短期、限范围、可撤销，包含 Subject、Action、Resource、Workspace、Goal/Attempt、Budget、Expiry、Policy Revision 和 Idempotency Key。

### 7.5 安全威胁模型

覆盖提示注入、恶意仓库配置、Skill 供应链、Agent 插件、工具越权、秘密泄露、文件路径逃逸、子进程逃逸、网络外传、模型替换、预算绕过、记忆污染、重放攻击和跨租户数据访问。

Prompt 不是安全边界。必须通过操作系统、执行代理、连接器、授权核心和审计证据实施。

### 7.6 工具调用的强制执行路径

受控工具的调用链固定为：

模型/Agent 提出 Tool Call → Agent Host 解析并校验 Schema → Core Policy Broker 校验 Goal、Attempt、Grant、数据范围和预算 → Execution Guard 或原生 Connector 执行 → 回传结果和 Evidence → Core 记录结果并更新 Attempt。

- MCP Server 不直接向 Agent 暴露宿主机任意文件和 Shell。
- 对原生 SDK 可替换工具的 Harness，工具调用必须经过 HyAgent Broker。
- 对自带 Shell/文件工具且无法逐次拦截的 CLI/Harness，必须将整个进程树放进受限环境；无法强制隔离时只能标记为 Trusted Local Execution。
- 外部副作用（推送、PR、发布、删除、权限变更）由 Core Connector 执行，Coding Agent 的工作区凭据不具备这些权限。
- 工具清单、授权结果、实际执行环境和结果摘要必须与 Attempt 关联。

---

## 8. 模型、Agent、Skills 与项目知识

### 8.1 模型注册和路由

模型目录不能只保存模型名称，必须记录：

- Provider、Endpoint、Account/Subscription、Region；
- 实际模型 ID、版本和可用性；
- Context Window、输入/输出模态；
- Tool Calling、Structured Output、Reasoning、Streaming、Embeddings 等能力；
- 价格、限流、配额、数据保留和隐私属性；
- 支持的 Agent Harness 和运行环境。

模型选择遵循任务能力、质量历史、延迟、预算、数据合规和用户固定偏好。模型/Provider/账号切换必须可见；未经授权不得静默降级或切换付费来源。

Provider Adapter 优先调用原生 API/SDK；统一抽象不得抹掉模型特有能力。支持 OpenAI、Anthropic、Gemini、Azure/OpenAI-compatible、OpenRouter、Ollama/vLLM 等，实际接入按许可证和真实兼容验证。

### 8.2 Agent Capability Registry

Agent 资源不等同于模型。每个可执行 Agent Instance 需要描述：

- Harness 类型和版本；
- Provider/Model 能力；
- 支持的任务类别；
- 文件、Shell、浏览器、MCP、Git、测试和子 Agent 能力；
- 上下文长度、并发、取消和恢复能力；
- 会话持久化、事件可观测性、成本数据质量；
- 支持的操作系统和执行环境；
- 权限需求、沙箱兼容性、认证方式；
- 历史任务质量和已知限制。

同一模型可通过不同 Harness 运行；同一 Harness 可绑定不同模型。两者不能混为一个 Agent 名称。

### 8.3 Skills

采用开放 Agent Skills 格式作为可移植专业能力包的基础。每个 Skill 至少包含：

- 目标和适用范围；
- 前置条件和输入输出；
- 执行步骤、参考资料和脚本；
- 所需工具和权限；
- 版本、来源、许可证和维护责任；
- 验证样例、回归结果和已知限制。

Skill 中的脚本和命令仍需经过 Execution Guard；Skill 文本本身不产生授权。项目级 Skills 可以覆盖通用 Skills，但必须保留来源和版本。

### 8.4 项目知识系统

知识不能退化为聊天摘要或单一向量数据库。建立以下知识类型：

| 类型 | 内容 | 权威来源 |
|---|---|---|
| 项目事实 | 模块、依赖、环境、构建和测试方式 | 实际源码、构建结果、环境探测 |
| 需求与设计 | 需求、原型、架构、决策和基线 | Human 批准原件和正式记录 |
| 工程历史 | PR、Commit、Attempt、Review、故障 | Git 与工程核心 |
| 运行经验 | 失败原因、修复方法、验证结果 | 已审查 Evidence |
| 用户偏好 | 工作方式、资源和交互偏好 | Human 明确确认 |
| 候选记忆 | Agent 推断、待确认经验 | 必须标记未验证 |

检索使用混合方式：

1. Git/文件名/路径/符号精确检索。
2. Tree-sitter AST 与语言服务器符号/引用索引。
3. BM25/全文检索。
4. 向量语义检索和 Reranker。
5. 元数据过滤和版本/来源约束。
6. 返回原始来源、版本、行号或链接，便于核验。

向量索引和搜索索引都是可重建派生数据，不是权威事实。错误推断不得自动晋升为项目记忆或正式设计。

### 8.5 Model Gateway 与凭据管理

Model Gateway 提供统一目录和路由，但保留 Provider 原生能力：

- Provider Adapter 覆盖原生 Responses API、Anthropic Messages、Gemini API、OpenAI-compatible、本地 Ollama/vLLM 等。
- 模型目录按能力描述工具调用、结构化输出、上下文、多模态、推理、流式和 Embedding，不只按名称匹配。
- Router 先应用用户固定选择、组织策略、数据区域、授权和预算硬约束，再按任务质量、时延、费用和历史表现排序。
- 模型/Provider/账号的实际解析结果写入 Attempt；未经授权不得静默降级或跨账号切换。
- 用户可使用 BYOK、组织托管密钥或本地模型；凭据存 OS Vault/服务端 Secret Manager，不进入 Prompt、Skill、日志或 Artifact。
- 对支持短期凭证的 Provider 优先使用短期 Token；需要代理的请求由 Model Gateway 处理，模型账单回读与 Core 预算账本分开记录。
- ahpd Model Gateway 可以作为候选 Provider Proxy，但不能直接承担 HyAgent 的预算权威；它的用量记录需与 Provider 账单和 Core Reservation 对账。

---

## 9. 工程核心、数据和持久化

### 9.1 唯一工程事实核心

保留 Rust Core 作为权威工程事实服务的优先路线，但将职责明确限定为：

- Project、Goal、Requirement、Decision、WorkItem、Dependency；
- Agent Resource、Model Binding、Skill、Host、Environment；
- Workspace、Lease、Attempt、Grant、Approval；
- EffectIntent、ChangeSet、Evidence、Verification、Acceptance；
- BudgetReservation、Usage、Artifact、Audit Event；
- 事务、CAS、幂等、状态转换、授权判定和外部对账。

Rust Core 不执行 LLM 推理，不管理 Agent 内部聊天，不承担模型 Provider 适配，不成为 UI 逻辑层。

### 9.2 数据权威关系

| 数据 | 权威位置 | 备注 |
|---|---|---|
| Goal/WorkItem/Attempt/Grant/Acceptance | Rust Core DB | 唯一业务事实 |
| Agent Session/Chat/Turn/Stream | Agent Host | 会话事实，不等同任务验收 |
| Owner Workflow Checkpoint | Selected Owner Runtime Storage | 可恢复运行状态，不等同业务事实 |
| 文件/测试/构建/安装包 | Artifact Store | 内容哈希和来源 |
| 项目搜索索引 | Knowledge Index | 派生，可重建 |
| GitHub/GitLab/CI 等状态 | 对应外部平台 | 本地记录保存引用和回读快照 |

### 9.3 数据库和存储

- 个人本地模式：SQLite WAL 保存 Core 业务状态；运行检查点使用独立 SQLite 数据库/表域；不把 SQLite 文件放在网络共享盘。
- 团队/企业模式：PostgreSQL 保存共享业务状态；选定 Owner Runtime 的检查点使用独立 Schema 或独立数据库。
- 本地 Artifact：内容寻址目录，按 SHA-256 校验。
- 云端 Artifact：S3-compatible 对象存储，元数据仍保存在 Core。
- 事件：事务内写入 Event + Outbox，保证状态和待处理事件一致。
- 检索：本地 FTS5/BM25 与代码索引；团队模式 PostgreSQL FTS/pgvector。向量组件保持可替换，不为引入向量库而改变权威数据模型。
- 迁移：版本化 Schema、备份、迁移前快照、向前迁移和可验证恢复。

### 9.4 事件和消息

首期不引入 Kafka 等重型基础设施。Core 事务 Outbox + Worker Claim/Lease 足以承载初始任务调度。团队规模和吞吐量经实测达到瓶颈后，再评估 NATS JetStream 等消息系统。

消息总线只负责投递，不成为 Goal、授权、预算和验收的事实库。所有消费必须幂等，所有任务必须有可恢复的业务状态。

### 9.5 关键状态机

Attempt 至少区分：

- CREATED
- AUTHORIZED
- DISPATCHING
- RUNNING
- WAITING_APPROVAL
- SUCCEEDED
- FAILED
- CANCEL_REQUESTED
- CANCELLED
- UNKNOWN / RECONCILIATION_REQUIRED

超时或连接断开不能直接推定失败；必须读取 Host/Execution Node 状态并对账。任何未知副作用在确认前不得盲目重试。

### 9.6 核心对象关系

| 对象 | 关键关系 | 说明 |
|---|---|---|
| Project | 包含多个 Goal 和项目知识 | 项目级授权、资源和环境范围 |
| Goal | 关联 Requirement、Decision、WorkItem | Human 目标及其修订、范围和验收目标 |
| Requirement / Decision | 关联来源和版本 | 需求、产品/技术设计、正式决策和批准记录 |
| WorkItem | Goal 下的 DAG 节点 | 输入、输出、依赖、能力要求和验收条件 |
| Attempt | WorkItem 的一次执行尝试 | Agent/Model/Host/Environment/Workspace 的实际绑定 |
| AgentResource | 由 Harness、Model、Capability 和 Skill 组合 | 可替换资源，不等于固定角色 |
| Host / Environment / Workspace | Attempt 的执行承载 | 位置、版本、权限、隔离和资源限制 |
| Grant / Approval / BudgetReservation | 约束 Attempt 和 EffectIntent | 授权、审批、预算预留和撤销 |
| AgentSession | 关联一个或多个 Attempt | Host 的会话事实，不决定 WorkItem 验收 |
| EffectIntent | 关联外部写操作 | 幂等、回读和未知状态对账 |
| ChangeSet / Evidence / Verification | 关联 Attempt 和 WorkItem | 代码变化、测试、审查和运行证据 |
| Artifact | 内容哈希和来源 | 文档、报告、安装包、SBOM、日志和截图 |
| Acceptance | 关联 Goal/Requirement/Artifact | Human 或授权验收者的正式验收 |
| Usage / AuditEvent | 关联 Actor、Goal、Attempt、Provider | 成本、资源和审计记录 |

核心不变量：
- 每个正式 WorkItem 必须属于一个 Goal；每个 Attempt 必须属于一个 WorkItem。
- Attempt 的执行者、模型、Host、环境、Workspace、授权和预算必须可追溯。
- Agent Session 可以跨窗口/客户端继续，但不能代替 Attempt 或 Acceptance。
- Evidence 不可被模型文本覆盖；原始来源和哈希必须保留。
- 正式验收必须关联明确的 Requirement/Acceptance Criteria 和 Evidence。
- 派生知识、Embedding 和 Runtime Checkpoint 不得覆盖权威业务对象。

### 9.7 Rust Core 与 TypeScript Control Plane 的独立比较

不能因为现有 V8 选择 Rust 就默认它永远是唯一正确答案。两条路线需要用同一业务合同进行比较：

| 维度 | Rust Engineering Core | TypeScript Control Plane |
|---|---|---|
| 与 Owner Runtime/产品客户端/Agent Host 的集成 | 需要明确 IPC/API 边界 | 语言和类型生态一致 |
| 事务、CAS、审计 | 可提供强类型、明确事务边界 | Node/PostgreSQL/SQLite 同样可实现 |
| OS 和进程安全 | 可复用 Rust 系统能力，但业务 Core 不应拥有管理员权限 | 由独立 Rust Execution Guard 实现，不要求 Control Plane 本身是 Rust |
| 开发与调试成本 | 双语言、协议和构建链增加成本 | Owner 与 Control Plane 共用 TypeScript 生态 |
| 本地/云端复用 | Rust 服务可在两种模式运行 | Node 服务也可在两种模式运行 |
| 现有资产 | #152 有真实候选源码和测试 | 需要重新建立领域核心 |
| 主要风险 | IPC/Schema 演进、PostgreSQL 后端尚需验证 | 业务权限边界容易与 Owner Runtime 混合，需严格模块隔离 |

**当前推荐仍保留 Rust Core 为优先候选，但不是冻结决定。** 理由是已有 #152 可复用、可将工程事实和授权边界与模型推理隔离；代价是跨语言 API 和数据库后端适配。POC-05 必须用同一组事务、并发、恢复、授权拒绝、SQLite/PostgreSQL 和调用延迟测试比较两种实现。如果 TypeScript 能以更低的系统复杂度达到同等事务和安全边界，应允许调整为 TypeScript Control Plane + Rust Execution Guard。语言本身不构成安全保证，真正的安全边界是最小权限、不可绕过的执行代理和数据库授权。

---

## 10. API 与协议设计

| 接口 | 技术 | 主要用途 |
|---|---|---|
| Workbench → Core | 版本化 REST/JSON + OpenAPI | 查询和命令 |
| Owner → Core | 受认证内部 API / 本地 IPC | 读取事实、提交提案和申请执行 |
| Core → Owner | Outbox/Event + SSE/内部消息 | Goal/WorkItem/Approval 事件 |
| Workbench → Agent Host | AHP WebSocket | 会话、流、审批、重连和多客户端同步 |
| Agent Host → Harness | Native SDK / App Server / ACP / CLI | 原生 Agent 交互 |
| Agent → Tools | MCP | 受控工具和数据访问 |
| HyAgent ↔ Remote Agent | A2A | 独立远程 Agent 互操作 |
| Core/Owner → Execution Node | 本地 Named Pipe/Unix Domain Socket；远程 mTLS HTTPS/WebSocket | 执行许可、环境和证据 |

不为追求协议数量引入 gRPC。内部请求优先使用类型明确、可版本化的 HTTP/JSON；只有实测证明高频二进制流或性能成为瓶颈时再评估 gRPC。

本地 IPC 使用 Windows Named Pipe / Linux Unix Domain Socket，绑定 OS ACL 和一次性握手凭证；不默认开放本机 TCP 端口。远程节点主动向控制面建立 TLS/mTLS 连接，使用短期凭证和证书轮换。

### 10.1 业务 API 和命令合同

Core API 采用 Query / Command 分离，禁止客户端直接 PATCH 正式状态：

- 查询：Project、Goal、Requirement、Decision、WorkItem、Attempt、Grant、Evidence、Artifact、Acceptance、Agent Resource、Host、Environment、Usage。
- 命令：CreateGoal、ReviseGoal、ProposeRequirement、ProposeDesignDecision、ApproveDecision、CreateWorkPlan、DispatchAttempt、CancelAttempt、GrantPermission、RevokeGrant、SubmitEvidence、RequestAcceptance、RecordAcceptance。
- 每个命令携带 Actor、Scope、ExpectedRevision、IdempotencyKey 和 CorrelationId。
- Core 校验状态机、权限、范围、预算和并发后再提交事务。
- 事件通过 Outbox 发布，例如 GoalChanged、WorkItemReady、AttemptStateChanged、ApprovalRequested、EvidenceAdded、HostLost、BudgetThresholdReached。
- 外部系统的写操作由 Connector Command 执行，必须有回读结果。

这些是接口能力分组，不在设计候选阶段冻结最终 URL 或 JSON Schema；正式冻结前应形成版本化 OpenAPI/AsyncAPI 合同和契约测试。

所有协议版本均需要能力协商和向后兼容测试。协议层的 Session ID、Task ID、Resource URI 不得直接替代 HyAgent 的 Goal/WorkItem/Attempt 主键。

---

## 11. 外部研发平台与交付集成

采用“核心平台原生连接器 + MCP 扩展”的双层方案。

### 11.1 原生连接器

优先实现并维护具有权威状态、强类型操作和审计需求的连接器：

- GitHub/GitLab：仓库、分支、Commit、Issue、PR、Review、Release。
- 构建/测试：本地 CLI、构建系统、测试报告、CI 平台。
- 文档：Markdown、Office 文档、知识库和项目文档。
- 设计：原型、图表、架构图、设计源文件。
- 发布：安装包、版本、签名、SBOM、发布说明和交付记录。

外部系统保持自己的权威性。写操作使用 EffectIntent、授权、幂等键和回读；仅收到 HTTP 成功不能推定业务完成。

### 11.2 MCP 扩展

通用第三方工具可通过 MCP 接入，但所有工具必须注册：

- 来源、版本和许可证；
- 输入输出 Schema；
- 副作用等级；
- 所需授权；
- 数据分类和网络范围；
- 超时、重试和幂等能力；
- Evidence 采集方式。

MCP 工具不应绕过 Core 直接修改工程权威状态。

### 11.3 交付体系

每个交付候选建立 Artifact Manifest：

- 来源 Goal / WorkItem / Attempt；
- 源码 Commit 和工作区快照；
- 构建环境和依赖版本；
- 构建/测试/安全检查结果；
- 制品 SHA-256；
- SBOM、许可证和供应链证明；
- Review、验收和未解决风险。

产品不能把“Agent 回复完成”或“构建命令退出码为 0”当作最终交付。

---

## 12. 部署形态

### 12.1 独立桌面模式

~~~mermaid
flowchart TB
    UI[Selected Goal-first Desktop Client]
    UI --> API[Local Rust Core]
    API --> DB[(SQLite)]
    API <--> OWNER[Selected Owner Runtime Worker]
    OWNER <--> HOST[Selected Agent Host]
    HOST --> EXEC[Rust Execution Node]
    EXEC --> WORK[Local Worktree / Container / WSL]
    OWNER --> MODEL[Cloud or Local Model Providers]
    HOST --> MODEL
    API --> ART[Local Artifact Store]
~~~

特点：
- 不要求用户先部署云服务器。
- 项目代码和工程事实可以留在本机。
- Owner Worker、Agent Host 可在窗口关闭后继续运行，用户可通过托盘/服务控制。
- 模型可使用用户自己的订阅/API Key 或本地模型。
- 远程能力不启用时仍可完成本地工程任务。

### 12.2 混合协作模式

- 团队 Control Plane 保存共享项目、Goal、WorkItem、授权、审计和预算。
- PostgreSQL 为共享事实库。
- 每个用户可将本地 Windows/Linux、WSL、SSH 主机注册为 Execution Node。
- 节点主动出站连接控制面；控制面不直接访问用户本机文件。
- Owner 可以选择本地或远程 Node 执行任务。
- 客户端可在不同设备查看同一 Goal 和 Agent Session。

### 12.3 企业自托管/云端模式

- Rust Core API 和 TypeScript Owner Worker 容器化部署。
- PostgreSQL、对象存储、身份认证和审计服务集中部署。
- Agent Host/Execution Node 按项目或安全域部署。
- 云端任务使用 OCI 容器；高风险多租户场景评估 gVisor/Firecracker。
- 通过租户 ID、RBAC/ABAC、独立密钥和存储策略实现租户隔离。
- 企业可选择自有模型 Provider、私有模型和网络出口策略。

### 12.4 数据位置和隐私

用户必须能够清楚选择：
- 源码仅本地；
- 源码在企业远程节点；
- 允许同步选定文件或索引到云端；
- 模型请求使用哪家 Provider、哪个区域和哪个账号；
- 日志/Trace 是否保存提示词正文、工具输入和文件片段。

默认不把整个源码库或凭据上传到云端。数据最小化和用户可见性优先。

### 12.5 身份、凭据和安装运行时

- 本地个人模式使用当前 OS 用户身份和本地授权策略；团队/企业模式使用 OIDC/OAuth2、组织/团队/项目角色和 ABAC 条件。
- Windows 凭据优先存 Windows Credential Manager/DPAPI；macOS 使用 Keychain；Linux 使用 Secret Service/libsecret；服务端使用受管 Secret Manager/KMS。
- Agent 只接收当前 Attempt 所需的短期凭据；不将长期 API Key、SSH 私钥、PAT 或完整用户环境变量写入 Prompt、Skill、日志和 Artifact。
- Windows/Linux 安装包应包含受支持的 Node/Rust 运行组件和必要依赖，不要求普通用户自行配置开发工具链。
- 安装、升级、修复和卸载都必须处理桌面应用、Owner Worker、Agent Host、Execution Node、用户数据和后台服务生命周期。
- 安装包和自动更新使用代码签名、签名清单、SHA-256、SBOM 和版本回滚保护；具体打包工具在桌面客户端路线对照后冻结。

### 12.6 本地离线与团队数据同步

- 个人本地模式以本机 Core 为权威。
- 团队模式以服务端 Core/PostgreSQL 为权威；桌面端保留只读缓存和离线待提交命令。
- 离线命令携带 ExpectedRevision、Actor、Scope 和 IdempotencyKey；重新联网后由服务端重新校验，不允许直接覆盖共享事实。
- 版本冲突进入明确的 Conflict/Review 流程，不做无提示的最后写入覆盖。
- Artifact 按内容哈希增量上传；默认不同步整个工作区和无关文件。
- 本地缓存可清理重建，不能成为团队项目的第二事实库。

---

## 13. 可观测性、成本和质量评价

### 13.1 全链路 Trace

统一关联：

Goal → Plan → WorkItem → Attempt → Agent Session → Model Call → Tool Call → Execution → Test Run → Evidence → Review → Delivery。

每个节点记录：
- 时间、耗时、状态和错误；
- 模型、Harness、Agent、Host、环境和版本；
- 输入/输出 Token、模型费用、执行时间和资源用量；
- 授权决策、审批和拒绝原因；
- Evidence 和 Artifact 引用。

敏感内容按数据分类脱敏；Trace 不默认记录密钥、完整环境变量和不必要的源代码。

### 13.2 成本账本

至少分别记录：
- 模型输入/输出和缓存 Token；
- Agent/Host 运行时长；
- 本地/云端 CPU、内存和存储；
- 容器/VM 资源；
- 网络出口和制品存储；
- 第三方连接器或商业服务费用。

区分估算值、Provider 实际用量、账单回读和未知费用。预算采用预留—执行—结算模式；并发预留必须原子化。

### 13.3 产品价值评价

对同一真实工程任务，对比原生 Coding Agent 与 HyAgent 协作：

- 最终需求验收质量；
- 端到端完成时间；
- Human 介入次数和等待时间；
- 返工和失败恢复次数；
- 模型与执行环境总成本；
- 任务重启恢复率；
- 证据完整率；
- 权限违规和数据泄露负例。

同时比较单 Agent、Owner + 单 Executor、Owner + 多 Executor，只有多 Agent 的质量/时间收益超过其协调成本时才采用并行。

外部基准（如 SWE-Bench Pro、Terminal-Bench）只作为参考，必须建立 HyAgent 自己的真实项目回归集。

### 13.4 测试体系

- Unit：核心状态机、权限决策、调度评分、解析和转换。
- Contract：Core API、AHP、ACP、MCP、Provider Adapter。
- Integration：真实模型、Agent Host、执行节点、数据库和外部平台。
- Recovery：进程崩溃、网络断开、主机重启、重复事件、未知副作用。
- Security Negative：越权、路径逃逸、提示注入、秘密泄露、插件恶意行为、容器和网络逃逸。
- E2E：从自然语言需求到代码差异、测试、审查、交付和重启恢复。
- UI E2E：使用 Playwright 等工具覆盖真实桌面/浏览器工作流、键盘操作、可访问性树、弹窗、长内容和错误态。
- Compatibility：Windows、Linux、WSL2、远程 SSH、不同 Agent/Model/Host 版本。

不要求每次提交全量测试。测试范围按风险和变更影响选择；正式试用和发布门执行完整适用验收。

---

## 14. 关键技术选型与取舍

| 技术 | 本方案判断 | 采用方式/边界 |
|---|---|---|
| Code-OSS 产品化客户端 | 重要候选，受现有 C1 约束 | 当前有限集成沿用已批准范围；最终产品主体验需独立评估 |
| Tauri 自建客户端 | 重要候选 | 评估桌面资源、外部 IDE 深度集成和跨平台差异 |
| Electron 自建客户端 | 重要候选 | 评估 Chromium 一致性、资源成本和编辑器复用 |
| Web-first + Local/Remote Host | 重要候选 | 评估多端协作、离线能力和本地执行 |
| Theia Platform | 非默认候选 | 只有证明其相对上述路线有明确用户价值时才进入 PoC |
| Rust | 当前 C1 实施路线 | 当前授权范围内继续承担工程事实核心；完整产品是否变更须正式决策 |
| TypeScript | Owner/客户端主要生态 | Owner Runtime、前端和 Agent Host 适配；不得形成第二业务事实库 |
| Python | 按需 | 模型评估和特定 AI 工具；不作为桌面强制依赖 |
| Restate Durable Runtime | Durable Execution 候选 | 验证 journal/replay、外部副作用幂等、BSL 许可、部署和真实恢复成本 |
| Mastra OSS | Owner 候选 | 验证 Workflow/Agent、持久化、工具权限与恢复 |
| Google ADK 2.0 | Owner 候选 | 同任务评估 Graph/Dynamic/Collaborative Workflow |
| Deep Agents | Owner 候选 | 验证规划/子 Agent；必须替换默认文件系统和 Shell 工具 |
| OpenAI Agents SDK | 基准参考 | 用同任务比较 Handoff、Guardrails、Session、Tracing 和成本 |
| Temporal | 长流程备选 | 仅当实际恢复/调度要求证明需要独立持久化服务时再引入 |
| Code-OSS Agent Host/AHP | Agent Host 第一验证对象 | 先验证当前 Fork 可发行、可运行的真实能力，不假定源码存在即完整可用 |
| ahpd SDK | Agent Host 备选 | 固定源码/包哈希，复用 Host/插件；不复用其业务权威和 UI |
| Native SDK / App Server | Agent Host 适配路径 | 保留厂商原生会话、认证和工具能力 |
| OpenHands SDK/Server | 可选 Executor | 对特定编码执行和沙箱能力进行对照，不替代 Owner |
| MCP | 工具连接标准 | 版本协商、权限和副作用审查 |
| ACP | Coding Agent 适配 | 保留原生 Harness 能力 |
| AHP | 会话同步 | 多客户端和远程 Session |
| A2A | 远程 Agent 互操作 | 不强制用于内部 Subagent |
| Agent Skills | 专业能力包 | 版本、来源、许可和安全检查 |

### 14.1 许可证与供应链

- Restate SDK 与 Server 是不同分发物，必须按实际锁定版本分别核对许可证；不得把 Server 许可证推定为全部 SDK 或示例仓库的许可证。

以下许可证核查项只适用于最终进入候选的组件，不表示它们已被选定或成为当前发行依赖。

- Theia：EPL-2.0 或 GPL-2.0-only WITH Classpath-exception-2.0；Theia 商标属于 Eclipse Foundation。需要核对每个分发组件、修改文件、扩展和第三方依赖。
- ahpd：主仓和核心包 MIT；仍需逐项核对 Agent SDK、运行时、插件、模型和容器依赖的许可证。
- Mastra：大部分核心代码 Apache-2.0；任何 ee 目录属于 Mastra Enterprise License，不纳入未经授权的商业发行。
- Restate Server：Business Source License 1.1（BSL 1.1），不是 OSI 开源许可证。其 Additional Use Grant 允许许可方自己的生产工作流，以及通过 GUI/DSL/专有 API 提供的抽象平台（前提是第三方用户不直接访问 Restate API）；禁止允许第三方开发者直接注册并调用其 Restate service endpoint 的 Public Restate Platform Service。HyAgent 的商业/云端部署模型必须逐条对照实际许可证条款并完成法律审查，不能简单判定“完全不可用”或“无限制可用”。
- 所有依赖固定版本和哈希，生成 SBOM，执行许可证、漏洞、来源和构建产物审查。
- 第三方扩展和 Skills 不因“开源”就自动可信；默认不允许未经审核的运行时代码安装。
- Code-OSS Extension Host 与产品具有相同 OS 权限，扩展可读写本机文件、访问网络并启动外部进程；DACL 不隔离同一用户的其他扩展。C1 默认只启用随包固定哈希的 HyAgent 自有扩展，第三方扩展安装/自动更新必须由产品级允许列表和显式授权控制。
- Code-OSS fork 不得访问 Microsoft Visual Studio Marketplace；Open VSX/自建 registry 需单独完成供应链、签名、撤销和更新安全评估，不能继承 Microsoft Marketplace 的扫描或信任背书。

### 14.2 关键路线比较与推荐理由

**桌面平台**

| 路线 | 适用优势 | 关键成本 | 同一旅程必须证明 |
|---|---|---|---|
| Code-OSS 产品化客户端 | 复用工程编辑能力，当前 C1 已有条件批准资产 | Fork/Marketplace/发行限制、IDE-first 风险 | Goal-first 主体验、Host/AHP、安装升级 |
| Tauri 自建客户端 | 本地集成和轻量桌面潜力 | 编辑/调试/扩展能力需复用或外接 | 真实代码工作流、WebView 跨平台一致性 |
| Electron 自建客户端 | Chromium 一致性和 Node 生态 | 资源、包体和编辑器集成 | 启动/内存、编辑体验、更新和后台恢复 |
| Web-first + Local/Remote Host | 多端和远程协作自然 | Companion、离线和本机安全复杂 | 本地/远程切换、断网恢复、凭据边界 |

**Owner Agent Framework / Durable Execution Runtime**

| 路线 | 关键验证 | 不能预设 |
|---|---|---|
| Restate Durable Runtime | Durable journal/replay、工具副作用、恢复、暂停审批和许可证 | 厂商自测基准不等于独立性能结论 |
| Mastra OSS | TypeScript 集成、Agent/Workflow、Memory、Tracing、存储和工具审批 | Checkpoint 不等于工程事实；恢复可能重跑 |
| Google ADK 2.0 | 动态/图/协作工作流、多语言和部署成本 | 不因多语言能力强就自动适合桌面 Owner |
| Deep Agents | 规划、分解、Subagent、Skills 和上下文管理 | 默认文件系统/Shell 不能直接拥有工程权限 |
| OpenAI Agents SDK | Handoff、Guardrails、Session、Tracing、Sandbox Agent | 作为基准，不预设唯一供应商 |
| Temporal | 持久化工作流和服务端规模化 | 不在证明本地桌面需要前引入额外服务 |

**Agent Host**

| 路线 | 优点 | 主要代价 | 判断 |
|---|---|---|---|
| 自研 AHP Host | 可完全控制产品和安全边界 | 重复开发会话、流、快照、重连和多客户端状态同步 | 仅在 SDK 不满足时补足 |
| ahpd SDK + 插件 | 已有 AHP Host、Claude/ACP 适配和 Computer/SSH/VM 能力，MIT | 版本演进快；插件权限和 Computer 默认安全边界不足 | 备选，按缺口验证 |
| 直接部署 ahpd Server | 最快获得完整 Agent Host | 其 Tasks/Policy/Usage/Computer 不等于 HyAgent 产品事实和安全控制 | 可用于隔离 PoC，不直接成为产品核心 |

**执行隔离**

| 级别 | 适用场景 | 技术路径 |
|---|---|---|
| Trusted Local | 用户明确授权的个人可信工具 | 当前用户权限、限定目录、进程监控；明确标注非强沙箱 |
| Restricted Local | 日常编码和测试 | 受限 OS Token/ACL、Job Objects 或 Linux namespaces/seccomp/Landlock/cgroups |
| Container Sandbox | 可复现的隔离工程执行 | Rootless OCI、镜像 digest allowlist、只读根文件系统、受限挂载和网络 |
| High Isolation | 不可信代码、多租户和高风险任务 | gVisor 或 Firecracker/Kata microVM，单任务销毁 |

不能把 Docker 容器、Git Worktree 或 Prompt 限制单独称为安全沙箱。

---

## 15. 现有 HyAgent 资产的处理建议

| 资产 | 当前事实 | 本方案处置 |
|---|---|---|
| 正式产品设计 V2 | Human 已批准内容基线 | 保留完整生命周期和责任模型；按新方案做差异修订 |
| 总体架构 V3 | 已批准 | 重新审查组件边界和部署拓扑，必要时正式变更 |
| 技术选型 V8 | 已批准 | 重新评估 Code-OSS、Rust Core 和 Agent 接入路线 |
| 工程实施方案 V5 | 内容已批准 | 重新映射工作包、接口和依赖 |
| PR #152 Rust Core | open/Draft，HEAD b95feb375d79781f01d378914a8a2f4d35d59c1c | 保留为工程核心候选；审查 SQLite、PostgreSQL、Workspace Binding 和接口完整性 |
| PR #154 工作台原型 | open/Draft，HEAD 3af507be24077fdb5963ec4909250f0c306994ba | 保留 UI/业务原型资产，不能当作产品验收 |
| PR #156 Code-OSS 桌面 | open/Draft，HEAD 9797542018aaa666ff414110b05bd7e463cab825 | 保留安装构建候选；与 Tauri/Electron/Web-first 同一旅程对照后决定保留或调整 |
| PR #157 产品定位/文档索引 | open，HEAD 472767eca51299a9b8106a4185f234dc961f9199 | 继续独立审查，不与本技术方案混合 |

复用规则：必须按 exact SHA 审查源码、实际依赖、许可证、技术语义和真实测试证据。旧 Issue 的 PASS 不自动迁移为新架构验收。

---

## 16. 技术验证和实施顺序

以下是完整产品建设的工程依赖顺序，不是缩小产品目标的发布版本划分。

### 阶段 A：用户旅程与架构候选验证

1. 以真实软件研发用户旅程为基准，确定项目接入、Goal Home、需求/设计、执行、质量和交付的操作级验收合同。
2. 对 Code-OSS、Tauri、Electron、Web-first + Local/Remote Host 进行桌面产品客户端对照；Theia 仅在有明确差异化价值时纳入。
3. 对 Mastra、Google ADK 2.0、Deep Agents 做同任务 Owner Framework 对照，以 OpenAI Agents SDK 作基准；Restate/Temporal/Inngest 在 Durable Execution 层单独对照。
4. 核验 Code-OSS Agent Host/AHP 的实际构建、会话、取消、恢复、远程和发行许可；与 ahpd SDK、原生 SDK/App Server、ACP 路径比较。
5. 对照当前 Rust Core 与 TypeScript Control Plane 的整体成本和一致性；当前 C1 继续遵循已批准 Rust 范围，架构替换需正式变更。
6. 对 Windows/Linux 执行隔离、WSL2、SSH、容器和远程节点进行安全负例设计与真实验证计划。
7. 确认本地/团队数据存储、运行检查点和 Artifact 的权威关系；不得预先冻结未验证的数据库/消息系统。

### 阶段 B：核心纵向集成

完成一个真实项目的端到端旅程：

自然语言需求 → Owner 理解 → 计划 → Core 授权 → Agent Host → 真实 Agent → 隔离工作区 → 代码差异 → 构建/测试 → 独立审查 → Evidence → 交付 → 应用重启恢复。

该旅程必须使用真实模型、真实 Harness、真实代码和真实测试，不允许模拟结果替代。

### 阶段 C：完整产品能力扩展

在同一架构和事实模型上扩展：
- 多 Agent 和动态协作；
- 需求与产品设计工作区；
- 项目知识与 Skills；
- 多模型与成本路由；
- 本地/远程/云端执行；
- Git/Issue/文档/设计/CI/CD 集成；
- 团队协作、身份、授权、审计和企业部署；
- 完整测试、发布和维护能力。

### 阶段 D：产品化与正式交付

- Windows/Linux 安装、升级、修复和卸载；
- 首次启动、项目导入、环境发现和模型配置；
- 真实工程旅程验收；
- 崩溃、断网和重启恢复；
- 安全负例、资源和成本验证；
- 用户文档、SBOM、许可证和签名；
- 独立源码审查、制品哈希和正式验收。

---

## 17. PoC 必须通过的关键验证

| 编号 | 验证问题 | 通过证据 |
|---|---|---|
| POC-01 | 哪种桌面客户端最能完成 Goal-first 旅程并兼顾 IDE 深度能力？ | 同一任务在 Code-OSS/Tauri/Electron/Web-first 的真实交互、启动/内存、安装和跨平台对照 |
| POC-02 | 哪种 Owner Agent Framework 能承担目标理解、计划、委派、Review 和 Replan？ | Mastra/ADK 2.0/Deep Agents + OpenAI SDK 基准的同任务质量、权限、成本和 Human 介入 |
| POC-02B | 哪种 Durable Execution Runtime 能可靠承载跨会话长任务？ | Restate/Temporal/Inngest/框架内建 Workflow 的崩溃恢复、重放、幂等、人工等待、并发、运维和许可证 |
| POC-03 | Code-OSS Agent Host/AHP 在当前 Fork 中是否可实际发行和使用？ | 构建产物、真实会话、取消、断线恢复、多客户端、许可和依赖清单 |
| POC-04 | ahpd SDK、原生 SDK/App Server、ACP 是否能补齐 Host 适配缺口？ | 真实 Agent 会话、能力矩阵、插件权限、许可证和恢复证据 |
| POC-05 | 当前 Rust Core 与备选 Control Plane 如何保持单一工程事实？ | 事务/CAS、授权负例、恢复、并发和跨语言接口成本；不改变当前 C1 授权 |
| POC-06 | Execution Node 是否能真正限制 Agent？ | Windows/Linux 文件/命令/网络/进程越权负例全部拒绝 |
| POC-07 | 多 Agent 并行是否带来实际收益？ | 同任务单 Agent/2 Agent/多 Agent 的质量、时间、成本和返工对照 |
| POC-08 | 应用退出或节点断线后是否能恢复？ | 重启后恢复 Goal、Attempt、Session、Artifact 和未知副作用对账 |
| POC-09 | HyAgent 是否比直接使用原生 Agent 更有价值？ | 同项目质量、时长、Human 介入、返工、费用、安全和交付证据 |

任何 PoC 的 PASS 只代表明确的验证范围，不自动代表正式架构批准或产品试用验收。

---

## 18. 主要风险和控制措施

| 风险 | 影响 | 控制措施 |
|---|---|---|
| 桌面路线兼容性不足 | 编辑器生态和工具能力缺失 | 建立扩展兼容清单和关键语言/调试矩阵 |
| 桌面/编辑器扩展 API 演进较快 | 依赖接口变化 | 不把 Owner 建立在未稳定接口上；自有 Provider/Owner API |
| 候选 Agent Host 快速演进 | SDK/插件接口变化和维护负担 | 固定 Commit/包版本，建立适配边界和升级回归 |
| 候选 Host 默认安全策略不足 | Agent 可能访问宿主资源 | 独立 Execution Guard、低权限 Host、容器和安全负例 |
| Owner Runtime 恢复重放 | 外部副作用重复 | Core EffectIntent、幂等键、回读和未知状态对账 |
| Rust/TypeScript 状态分裂 | 业务事实不一致 | Rust Core 唯一业务权威；其他状态只作运行投影 |
| 模型和 Harness 静默切换 | 质量、费用和隐私不可控 | 绑定实际 Provider/Model/Account，显式授权和审计 |
| 多 Agent 协作成本过高 | 时间和费用反而增加 | 动态并行、独立工作区、收益对照和预算限制 |
| 外部协议快速演进 | 适配器维护成本 | 版本协商、协议适配层、契约测试 |
| 多租户和远程执行风险 | 数据泄露和权限越界 | 租户隔离、短期凭证、出站连接、沙箱和审计 |

---

## 19. 与当前正式门禁的关系

截至本方案设计时，权威事实如下：

- #149 仍为 DESIGN-ONLY / BLOCKED；F-01 正式 SRS 原件、F-02 V22 原型来源、F-05 G5 实施授权等门禁未关闭。
- #155 首个 Windows 试用交付门仍有效。
- C1 桌面工作台与 Rust 核心有限集成已条件批准，但仍为 IMPLEMENTATION_NOT_ADMITTED；WK-03 独立证据审查和退出门未完成。
- #152、#154、#156 仍为 open/Draft，不能当作已集成产品。
- 本地 CodeBuddy 新环境初始化任务已登记，尚不能视为环境已完成。
- 测试虚拟机按 Human 最新决定暂缓。
- 私有仓库 GitHub Actions CI 停用。

本方案仅作为新的完整技术设计候选。是否替换 V3/V8、是否调整 C1、是否正式授权实施，均须按 #149 的正式决策流程处理。

---

## 20. 本方案的独立自审结论

### 20.1 完整性审查

已覆盖产品定位与用户旅程、桌面/IDE 工作台、Owner 智能运行、多 Agent、模型和 Skills、Agent Host 与协议、本地/远程/云端执行、工程事实、事务和持久化、项目知识、外部研发工具、安全、授权、预算、审计、团队部署、可观测性、测试、交付和维护。

### 20.2 方向性审查

本方案没有将产品缩小为 AI IDE、Agent 管理面板或 Coding Agent 编排器。需求分析、产品设计、软件开发、测试验证、产品交付和持续维护仍属于完整产品目标。

### 20.3 技术复用审查

重点复用可证明有价值的成熟组件和协议：Code-OSS Agent Host/AHP、原生 SDK/App Server、ahpd SDK、ACP/MCP/A2A、Agent Skills 及经对照胜出的 Owner Agent Framework；不预设 Theia 或某个 Owner 框架成为正式底座。

### 20.4 事实和授权审查

所有未完成的技术验证明确标记为候选；正式设计原件、产品代码和发布门禁没有被本方案修改；没有将 PoC、文档或候选技术包装成已实现成果。

### 20.5 最终审查结论

**本方案达到进入正式技术方案评审的完整度，但尚未达到技术基线冻结条件。**

冻结前必须取得 POC-01 至 POC-09 的适用证据，完成许可证/供应链审查，并由 Human 审议涉及产品架构和正式技术基线的重大取舍。

---

## 21. 参考资料与源码审查入口

### 产品和桌面平台
- [Eclipse Theia](https://theia-ide.org/)
- [Theia Architecture](https://github.com/eclipse-theia/theia-website/blob/master/src/docs/architecture.md)
- [Theia AI](https://theia-ide.org/docs/theia_ai/)
- [Theia 1.78.0 Release](https://projects.eclipse.org/projects/ecd.theia/releases/1.78.0)
- [Theia License / NOTICE](https://github.com/eclipse-theia/theia/blob/master/NOTICE.md)
- [Code-OSS / VS Code Fork Marketplace FAQ](https://code.visualstudio.com/docs/supporting/faq)

### Owner Runtime / Agent
- [Mastra Agents](https://mastra.ai/ai-agent-framework)
- [Mastra Storage](https://mastra.ai/docs/storage)
- [Mastra Workflows](https://mastra.ai/docs/workflows/overview)
- [Mastra Durable Agents](https://mastra.ai/docs/harness/durable-agents)
- [Mastra License](https://github.com/mastra-ai/mastra/blob/main/LICENSE.md)
- [Google ADK 2.0](https://google.github.io/adk-docs/2.0/)
- [Temporal TypeScript SDK](https://docs.temporal.io/develop/typescript)
- [Restate License](https://github.com/restatedev/restate/blob/main/LICENSE)
- [Restate Durable Workflows](https://github.com/restatedev/docs-restate/blob/main/docs/tour/workflows.mdx)
- [Restate AI Examples（当前示例仓库；旧 restatedev/agent 已标记过时）](https://github.com/restatedev/ai-examples)
- [Restate Server BSL 1.1 License](https://github.com/restatedev/restate/blob/main/LICENSE)
- [Mastra Durable Agents](https://mastra.ai/docs/harness/durable-agents)
- [Google ADK 2 Long-Running Agents Codelab](https://codelabs.developers.google.com/codelabs/long-running-agents/instructions)
- [Google ADK Runner and Session Lifecycle](https://github.com/google/adk-python/blob/main/docs/guides/runners/runner/index.md)
- [Deep Agents Permissions and Backend Boundary](https://github.com/langchain-ai/deepagents/blob/main/openwiki/workflows/build-a-deep-agent.md)
- [OpenAI Agents SDK Sessions](https://openai.github.io/openai-agents-python/sessions/)
- [OpenAI Agents SDK Human-in-the-Loop](https://openai.github.io/openai-agents-python/human_in_the_loop/)
- [VS Code Agent Host Architecture](https://code.visualstudio.com/docs/agents/concepts/agent-host)
- [Windows AppContainer isolation](https://learn.microsoft.com/en-us/windows/win32/secauthz/appcontainer-isolation)
- [Windows Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects)
- [Windows process access tokens and security descriptors](https://learn.microsoft.com/en-us/windows/win32/procthread/process-security-and-access-rights)
- [Linux Landlock](https://docs.kernel.org/userspace-api/landlock.html)
- [Linux seccomp filters（明确不是完整 sandbox）](https://docs.kernel.org/userspace-api/seccomp_filter.html)
- [Linux cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- [gVisor security model](https://gvisor.dev/docs/architecture_guide/security/)
- [ACP Protocol v2 Overview](https://github.com/agentclientprotocol/agent-client-protocol/blob/main/docs/protocol/v2/overview.mdx)

### Agent Host / 协议
- [ahpd Repository](https://github.com/ahpio/ahpd)
- [ahpd exact inspected commit](https://github.com/ahpio/ahpd/commit/8019ca59b396c84bc3a7728b31fc7f50f386b69c)
- [ahpd AGENTS.md / Package map](https://github.com/ahpio/ahpd/blob/main/AGENTS.md)
- [ahpd Agent Claude](https://ahpio.github.io/ahpd/plugins/agent-claude)
- [ahpd Agent ACP](https://ahpio.github.io/ahpd/plugins/agent-acp)
- [ahpd Computer](https://ahpio.github.io/ahpd/plugins/COMPUTERS)
- [ahpd Policies](https://ahpio.github.io/ahpd/sdk/POLICY)
- [ahpd Model Gateway](https://ahpio.github.io/ahpd/server/GATEWAY)
- [AHP Specification](https://github.com/microsoft/agent-host-protocol)
- [AHP and ACP Layering](https://microsoft.github.io/agent-host-protocol/guide/ahp-and-acp.html)
- [MCP Specification](https://modelcontextprotocol.io/specification/)
- [A2A Specification](https://a2a-protocol.org/latest/specification/)
- [Agent Skills](https://agentskills.io/)

### 执行环境和安全
- [gVisor Architecture](https://gvisor.dev/docs/architecture_guide/intro/)
- [Firecracker Design](https://github.com/firecracker-microvm/firecracker/blob/main/docs/design.md)
- [Linux Landlock](https://docs.kernel.org/security/landlock.html)
- [OWASP Agentic Applications](https://genai.owasp.org/)
