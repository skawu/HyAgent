# HyAgent 产品需求文档 V3 — Target Product Requirements

> 文档状态：**CURRENT TARGET PRODUCT REQUIREMENTS BASELINE / PRE-PRODUCT-GATE**  
> 前置分析：`.agents/requirements/analysis/`  
> 上一版：`hyagent-product-requirements-v2.md`（由本版替代为当前 Target Product Requirements 主基线）  
> Product Design：待基于本版重新收敛  
> Internal Architecture：HOLD  
> Technology / Detailed Design / WBS：HOLD

---

## 0. 文档定位

本文回答：

> **HyAgent 作为长期目标产品，必须具备哪些产品能力和行为，才能兑现当前已收敛的 Human 意图？**

本文不回答：

- 使用什么框架、数据库、IPC、Agent SDK；
- `.agents` 最终物理 Schema；
- Team Server 的同步协议；
- Agent 调度算法；
- 第一个版本的具体 Slice；
- 当前已有代码最容易实现什么。

正式主线：

`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Human Product Gate → Internal Architecture → Detailed Design → Technology Selection → WBS → Implementation → Validation / Evidence → Acceptance`

---

# 1. 产品使命与核心责任

## TPR-CORE-001 — 持续对完整软件工程目标负责

**State：CURRENT TARGET**  
**Priority：P0**  
**Source：Level-1 / L2-04 / P0-2**

HyAgent 必须对 Goal 从产品理解、需求分析、设计、执行组织、Review、REWORK、Validation、工程验收、Delivery 到 Human 产品验收的完整过程持续负责。

**Target Acceptance：** Human 不需要承担普通 Agent 调度、消息搬运、失败后的“继续”操作和多 Executor 结果人工汇总。

## TPR-CORE-002 — Human 保留产品 Authority

**State：CURRENT TARGET / P0 / Level-1 / P0-3**

Human 负责产品目标、范围、重要业务取舍、关键边界、高风险 / 不可逆事项、安全 / 合规和最终产品结果等 Authority-sensitive 决策。

**Target Acceptance：** Agent 的能力不能自动升级为改变产品事实的 Authority。

## TPR-CORE-003 — Human 语义优先

**State：CURRENT TARGET / P0 / Level-1 / P0-1**

HyAgent 必须默认用产品目的、用户场景、产品能力、产品变化、真实进度、风险、Decision 和产品结果与 Human 沟通，而不是要求 Human 先理解工程任务、代码或 Agent 内部状态。

## TPR-CORE-004 — Conversation is Evidence, not the Model

**State：CURRENT TARGET / P0 / Level-1 / L2-02 / P0-1**

聊天是交互通道和 Requirement Evidence 来源，不是产品事实、需求和 Goal 的唯一持久载体。

**Target Acceptance：** Human 重新打开产品时，无需阅读历史聊天即可恢复当前产品理解。

## TPR-CORE-005 — Result != Acceptance

**State：CURRENT TARGET / P0 / Level-1 / P0-2**

Executor Result、Review、Engineering Acceptance、Delivery、Human Product Acceptance 必须保持语义分离。

## TPR-CORE-006 — 主干稳定、枝杈开放

**State：CURRENT TARGET / P0 / Level-1 / P1**

HyAgent 的 Requirement、Product、Goal、Authority、ADS、Review、Evidence、Validation、Acceptance、Traceability、Experience Governance 等核心交付机制不可被扩展绕过；软件开发范式、工具链、验证方式、领域知识、Skill 等允许扩展。

---

# 2. 产品形态与 Desktop-first

## TPR-FORM-001 — HyAgent Desktop 是第一等完整产品

**State：CURRENT TARGET / P0 / L2-10**

HyAgent Desktop 必须能够在不依赖 Team Server 的情况下完成 Workspace、产品理解、Requirement、Goal、多 Agent 交付、Validation、Delivery 和 Experience 的完整闭环。

## TPR-FORM-002 — Desktop 是实际开发与 Agent 交付中心

**State：CURRENT TARGET / P0 / L2-10 / P0-3**

源码、Git、构建、测试、SDK、设备、工具链以及 Owner / Executor Agent 的主要开发执行发生在 Desktop 所在真实工程环境。

## TPR-FORM-003 — Chat 不是产品主界面模型

**State：CURRENT TARGET / P0 / P0-1**

HyAgent 的产品中心必须是当前 Product，而不是当前 Chat Session。

## TPR-FORM-004 — 本地资产不因团队协作默认上传中心

**State：CURRENT TARGET / P0 / L2-10 / P0-3**

启用团队能力不应默认要求把源码、完整开发环境、所有本地 Evidence 和工具资产上传 Team Server。

---

# 3. Workspace / Product / Goal 核心对象

## TPR-OBJ-001 — Workspace 是持久工程事实边界

**State：CURRENT TARGET / P0 / Level-1**

Workspace 承载一个持续软件工程工作的事实、产品、Goal 和工程资源上下文，不等于 Git Repository。

## TPR-OBJ-002 — 每个 Workspace 初始化 `AGENTS.md` 与 `.agents`

**State：CURRENT TARGET / P0 / Level-1**

即使只有一个模糊想法、尚无代码仓库，也应能够创建 HyAgent Workspace，并建立 `AGENTS.md` 与 `.agents` 事实基础。

## TPR-OBJ-003 — Product 承载长期产品意图

**State：CURRENT TARGET / P0 / Level-1 / L2-01**

Product 表达这个软件产品长期是什么、为谁解决什么、具有哪些产品能力和边界，不等于 Repository 或某个 Goal。

## TPR-OBJ-004 — Goal 承载阶段性产品变化

**State：CURRENT TARGET / P0 / L2-04 / P0-2**

Goal 表达“产品从当前状态 A 变化为目标状态 B”，而不是 Task 列表。

## TPR-OBJ-005 — Engineering Work / Task 只承载实现

**State：CURRENT TARGET / P0 / Level-1**

工程任务是 Goal 的实现机制，不能取代 Product Requirement、Goal 或 Human-facing Progress。

---

# 4. 产品理解与当前产品基线

## TPR-BASE-001 — 从模糊想法形成产品雏形

**State：CURRENT TARGET / P0 / L2-01**

Human 可以只从想法、问题或期望结果开始；HyAgent 必须通过分析、研究、澄清和合理扩展形成 Human 可理解的产品雏形。

## TPR-BASE-002 — 已有工程先恢复产品理解

**State：CURRENT TARGET / P0 / L2-01**

接入已有产品时，HyAgent 必须先重建当前产品模型，并区分 Human 已确认、正式文档、运行行为推断、代码推断、冲突和未知。

## TPR-BASE-003 — 代码现状不能自动定义产品需求

**State：CURRENT TARGET / P0 / L2-01 / L2-02**

已有实现只能作为 Evidence，不能未经 Human / Authority 语义判断自动成为 Product Requirement。

## TPR-BASE-004 — 当前产品基线可形成且持续演进

**State：CURRENT TARGET / P0 / L2-01**

当 HyAgent 已能稳定描述产品目的、用户、主要场景、核心能力、重要边界和期望结果，并已真实呈现给 Human 查看后，应形成当前产品基线；后续继续随产品变化演进。

---

# 5. Requirement Evidence、需求分析与演进

## TPR-REQ-001 — Human 原始需求必须事实记录

**State：CURRENT TARGET / P0 / L2-02**

Human 提出的需求、纠正、限制、确认和关键反馈必须先保存为可追溯 Requirement Evidence。

## TPR-REQ-002 — Raw Evidence 与 Owner Analysis 分离

**State：CURRENT TARGET / P0 / L2-02**

HyAgent 的推断、总结和建议不得伪装成 Human 原始表达。

## TPR-REQ-003 — 历史不可篡改，当前意图持续演进

**State：CURRENT TARGET / P0 / Level-1 / L2-02**

旧 Evidence 不因后续纠正而被静默覆盖；当前有效需求由完整 Evidence、上下文、适用范围和 Authority 综合形成。

## TPR-REQ-004 — 不采用“最后一句话覆盖前一句话”

**State：CURRENT TARGET / P0 / L2-02**

HyAgent 必须区分补充、澄清、范围细化、例外、纠正、否定、替代和真正冲突。

## TPR-REQ-005 — 二义性按产品影响分级

**State：CURRENT TARGET / P0 / L2-02**

低风险、不实质改变目标/范围/关键行为/验收的歧义可合理推导并主动展示；会造成实质差异的歧义必须由相应 Authority 的 Human 解决。

## TPR-REQ-006 — 当前产品功能可反向追溯

**State：CURRENT TARGET / P0 / L2-02 / P0-1**

Human 应能从产品功能追到当前需求、Requirements Analysis 和原始 Requirement Evidence。

---

# 6. Human-facing 当前产品工作区

## TPR-VIEW-001 — Product 是 Human-facing 工作中心

**State：CURRENT TARGET / P0 / P0-1**

Human 打开一个产品后，默认围绕当前 Product 工作，而不是围绕 Chat、Repository、Task 或 Agent 工作。

## TPR-VIEW-002 — 工作区必须回答七个核心问题

**State：CURRENT TARGET / P0 / P0-1**

Human 应能直接理解：产品是什么、能做什么、正在改变什么、离目标多远、是否走偏、什么需要 Human、什么已可交付。

## TPR-VIEW-003 — 产品能力是 Human-facing 语义中枢

**State：CURRENT TARGET / P0 / P0-1**

Product Capability / Function 必须连接 Requirement、Goal、Progress、Delivery 和 Traceability。

## TPR-VIEW-004 — Product Change 优先于通知流

**State：CURRENT TARGET / P0 / P0-1 / P0-3**

HyAgent 应优先呈现“从上次查看以来产品发生了哪些有意义的变化”，而不是 Agent 消息、Commit、Task 和重试数量。

## TPR-VIEW-005 — Home 是 Human Attention Center

**State：CURRENT TARGET / P0 / P0-1**

Home 应跨 Product / Workspace 聚合真正需要 Human 关注的 Decision、Acceptance、风险、Blocker 和关键产品变化，而不是以最近聊天或最近项目为核心价值。

## TPR-VIEW-006 — 工程详情按需渐进展开

**State：CURRENT TARGET / P0 / P0-1**

技术用户可以从 Product Result 逐步下钻到 Requirement、Design、Engineering Status、Agent Work、PR、Test、Log 和 Tool Evidence；非技术用户无需下钻也能完成产品判断。

## TPR-VIEW-007 — Human-facing 语言与用户一致

**State：CURRENT TARGET / P1 / L2-03**

用户使用中文时，Human-facing 产品信息、Decision、Status、Delivery 默认使用自然中文；标准、协议、代码标识可保留原文。

---

# 7. Goal 与持续交付

## TPR-GOAL-001 — Goal 必须明确期望产品结果

**State：CURRENT TARGET / P0 / P0-2**

Goal 至少表达为什么做、产品从 A 到 B 的变化、受影响能力、必须保持不变的边界、重要约束和完成判断。

## TPR-GOAL-002 — HyAgent 对 Goal 持续负责

**State：CURRENT TARGET / P0 / L2-04**

Human 把 Goal 交给 HyAgent 后，HyAgent 应持续推进直到可交付、真实 Blocked、取消或需要 Human Authority 决策。

## TPR-GOAL-003 — Human 不作为“继续”按钮

**State：CURRENT TARGET / P0 / L2-04**

Executor 完成、Owner Review、模型失败、任务重拆等内部事件不得要求 Human 普通确认后才能继续。

## TPR-GOAL-004 — Agent / Model 可替换，Goal 责任不可丢

**State：CURRENT TARGET / P0 / L2-04 / L2-07**

Goal 可以跨 Session、Agent、模型和工程上下文持续推进，Workspace Facts 与责任连续性必须保留。

## TPR-GOAL-005 — Goal 类型共享主干但拥有不同产品投影

**State：CURRENT TARGET / P1 / P0-2**

Feature、Bug Fix、Refactor、Migration、Release、Requirement / Product Design 等 Goal 共享核心生命周期，但产品结果和 Acceptance 语义允许不同。

---

# 8. 多 Agent / ADS 交付模型

## TPR-AGENT-001 — Human 面向 HyAgent，不面向固定 Owner Agent

**State：CURRENT TARGET / P0 / Level-1**

对 Human 持续负责的是 HyAgent 产品。

## TPR-AGENT-002 — HyAgent 可组织多个负责人 Agent

**State：CURRENT TARGET / P0 / L2-04**

HyAgent 根据 Goal 的责任边界和所需能力组织一个或多个负责人 Agent，而不是固定单 Owner 模式。

## TPR-AGENT-003 — Owner 依据 ADS 组织 Executor

**State：CURRENT TARGET / P0 / Level-1**

负责人负责理解、拆解、执行协调、Review、REWORK、工程验收与结果综合；执行者在授权边界内完成工作。

## TPR-AGENT-004 — Executor 不得自行改变产品 Authority 事实

**State：CURRENT TARGET / P0 / Level-1**

Executor 无权自行改变 Goal、Scope、Product Requirement、Architecture Decision 或 Acceptance 标准。

---

# 9. 产品进度、需求对齐与 Attention

## TPR-PROG-001 — 产品兑现进度独立存在

**State：CURRENT TARGET / P0 / P0-2**

HyAgent 必须按 Product Outcome / Capability Change 判断产品结果是否兑现，不能用 Task 完成率替代。

## TPR-PROG-002 — 工程实现进度与产品进度分离

**State：CURRENT TARGET / P0 / P0-2**

设计、代码、测试、构建等工程进展可以显示，但必须与产品兑现进度分开。

## TPR-PROG-003 — 持续维护需求对齐状态

**State：CURRENT TARGET / P0 / P0-2**

HyAgent 必须持续判断当前实现和设计是否仍与当前 Product Requirement / Baseline 对齐，并能解释偏差。

## TPR-PROG-004 — Scope Change 与 Progress 分离

**State：CURRENT TARGET / P0 / P0-2**

新增/修改 Scope 必须单独表达，不能通过重新计算百分比制造“项目倒退”的假象。

## TPR-PROG-005 — 主动识别假进度

**State：CURRENT TARGET / P0 / P0-2**

HyAgent 应识别 Task 假进度、Code 假进度、Validation 假进度、Scope Drift 和 Completion Illusion。

## TPR-PROG-006 — Human Attention 只聚合真正需要 Human 的事项

**State：CURRENT TARGET / P0 / P0-1 / P0-2**

Human Attention 应优先聚合 Authority Decision、产品语义冲突、高风险/不可逆、安全/合规、真实 Blocker 和待产品验收结果。

---

# 10. Delivery 与 Acceptance

## TPR-ACC-001 — Engineering Acceptance 由 HyAgent 交付体系负责

**State：CURRENT TARGET / P0 / P0-2**

Human 不负责替 Agent 审查专业工程正确性。Owner / HyAgent 必须基于 Evidence 判断工程实现、Validation、风险和需求对齐是否满足可交付条件。

## TPR-ACC-002 — 可交付不等于 Goal 完成

**State：CURRENT TARGET / P0 / P0-2**

工程验收通过后进入可交付状态；只有满足相应 Human Product Acceptance 规则后 Goal 才完成。

## TPR-ACC-003 — Delivery 以产品结果为主体

**State：CURRENT TARGET / P0 / P0-2**

Delivery 必须说明原来是什么、现在变成什么、哪些能力变化、为什么认为结果成立、关键 Evidence、限制/风险和 Human 如何判断。

## TPR-ACC-004 — Product Acceptance 分级

**State：CURRENT TARGET / P0 / P0-2 / P0-3**

低风险、符合既有产品基线的普通变化可以在真实展示给相应 Authority 后按无异议规则接受；核心范围、高风险、不可逆、安全/合规、重大版本和关键冲突必须显式 Human Acceptance / Decision。

## TPR-ACC-005 — Human Reject 必须进入 REWORK

**State：CURRENT TARGET / P0 / P0-2**

Human 认为结果不是自己想要的时，Goal 必须回到 REWORK；Engineering PASS 不能覆盖 Human 产品判断。

## TPR-ACC-006 — 完成必须更新当前产品基线

**State：CURRENT TARGET / P0 / P0-2**

Goal 完成后，其已接受产品变化必须进入新的 Product Baseline，而不是只关闭 Task / Issue。

---

# 11. 模型接入与能力资格

## TPR-MODEL-001 — HyAgent 不绑定单一模型供应商

**State：CURRENT TARGET / P0 / L2-07 / P1**

模型是可替换的推理/执行资源，不是 HyAgent 产品事实与长期责任的唯一载体。

## TPR-MODEL-002 — 模型按角色能力资格匹配

**State：CURRENT TARGET / P1 / P1**

Requirements、Owner、Executor、Review 等角色应按实际能力要求选择模型，而不是按供应商品牌硬编码。

## TPR-MODEL-003 — 模型支持等级必须可见

**State：CURRENT TARGET / P1 / P1**

HyAgent 应能表达某模型/组合对当前角色或能力是认证、兼容、实验或降级状态。

## TPR-MODEL-004 — 能力不足必须显式降级

**State：CURRENT TARGET / P0 / P1**

当模型能力不足时，HyAgent 应通过更细拆分、更多 Review / Validation、换模或降低承担范围控制风险，不能静默质量下降。

---

# 12. 软件开发能力与可扩展性

## TPR-CAP-001 — 内置经过验证的软件开发模式

**State：CURRENT TARGET / P0 / L2-08 / P1**

HyAgent 应内置一批完整的软件工程交付模式，而不是只宣称支持编程语言。

## TPR-CAP-002 — 开发能力具有可信等级

**State：CURRENT TARGET / P0 / L2-08 / P1**

至少区分 HyAgent 官方已验证、企业/用户已验证、实验/适配中、当前无法可靠支持。

## TPR-CAP-003 — 未知开发类型优先进入能力形成

**State：CURRENT TARGET / P1 / L2-08**

遇到未正式支持的软件类型时，应优先识别缺失能力和验证条件，尝试形成局部能力；只有无法形成可靠闭环时才拒绝承担交付。

## TPR-CAP-004 — 用户 / 团队 / 企业可自定义开发能力

**State：CURRENT TARGET / P1 / L2-08 / P1**

自定义能力可扩展开发范式、工具链、构建、部署、测试方法、领域知识和 Skill。

## TPR-CAP-005 — 自定义能力不能绕过主干

**State：CURRENT TARGET / P0 / P1**

任何扩展都必须遵守 Requirement、Product / Goal、Authority、ADS、Validation、Acceptance、Traceability 和 Experience Governance。

## TPR-CAP-006 — 能力可从 Workspace → Team → Enterprise 晋级

**State：CURRENT TARGET / P1 / L2-08 / P1**

成熟自定义能力可在验证后扩大适用范围，但不能自动污染 HyAgent 官方能力或其他组织。

---

# 13. Experience 与学习

## TPR-EXP-001 — 经验从真实工程事件中提炼

**State：CURRENT TARGET / P1 / L2-09 / P1**

成功、失败、REWORK、Review、Validation、Human Correction 和重复问题都可形成 Candidate Experience。

## TPR-EXP-002 — Experience 与 Fact / Requirement / Policy 分离

**State：CURRENT TARGET / P0 / L2-09 / P1**

经验可以影响“怎么做”，不能未经 Authority 改变 Human Requirement、Product Decision 或 Enterprise Policy。

## TPR-EXP-003 — Experience 必须具有适用范围与生命周期

**State：CURRENT TARGET / P1 / L2-09 / P1**

经验必须能够限制到 Workspace / Product / Team / Domain / Enterprise 等范围，并支持 Candidate、Accepted、Deprecated、Rejected、Superseded 等演进语义。

## TPR-EXP-004 — Accepted Experience 必须能够进入后续交付

**State：CURRENT TARGET / P1 / L2-09 / P1**

经过治理的经验应在相似 Goal 中被 HyAgent主动使用，而不是停留为知识库文档。

## TPR-EXP-005 — Human Correction 不自动全局化

**State：CURRENT TARGET / P0 / L2-09**

单次 Human 纠正必须结合场景和范围分析，不能自动成为所有未来工作的全局规则。

---

# 14. 团队协作版

## TPR-TEAM-001 — 团队版由多个完整 Desktop + 协作服务组成

**State：CURRENT TARGET / P0 / P0-3**

团队版不以 Team Server 取代 Desktop；每个 Desktop 保留完整产品开发与 Agent 交付能力。

## TPR-TEAM-002 — 协作集中，开发分布

**State：CURRENT TARGET / P0 / P0-3**

Team Server / Web 负责共享产品事实、成员、Authority、协作状态、Review、Decision、冲突、看板和审计；实际产品开发主要在 Desktop。

## TPR-TEAM-003 — 团队当前产品事实必须明确

**State：CURRENT TARGET / P0 / P0-3**

意见和候选变化可以并存，但团队正式当前产品事实必须可识别，不能长期存在多套互相矛盾的官方真相。

## TPR-TEAM-004 — 任何成员可贡献 Evidence，不是任何成员都能改变事实

**State：CURRENT TARGET / P0 / P0-3**

Evidence 贡献、候选变化、Review、普通接受、Authority Decision、Engineering Acceptance 和 Product Acceptance 必须保持不同协作语义。

## TPR-TEAM-005 — Authority 绑定语义范围而不是职位

**State：CURRENT TARGET / P0 / P0-3**

HyAgent 必须依据变化影响的产品/业务/架构/安全/发布/验收范围判断 Authority，而不是硬编码职位名称。

## TPR-TEAM-006 — 团队无异议接受必须经过相关 Authority

**State：CURRENT TARGET / P0 / P0-3**

任意成员看过且未反对不能代表团队认可；无异议规则只适用于普通事项且需覆盖相关 Authority。

## TPR-TEAM-007 — 支持产品语义冲突识别

**State：CURRENT TARGET / P0 / P0-3**

即使 Git 无文本冲突，HyAgent 也应能够发现候选变化与当前 Product Requirement / Decision / Goal 的语义冲突，并保持现有已接受事实直到冲突被相应 Authority 解决。

## TPR-TEAM-008 — 团队协作围绕事实变化而不是消息流

**State：CURRENT TARGET / P0 / P0-3**

成员重新上线时，应优先看到与自己相关的正式产品变化、候选变化、冲突、Decision 和 Acceptance，而不是所有聊天和 Agent 日志。

---

# 15. 企业版与企业核心能力

## TPR-ENT-001 — 企业版核心价值是沉淀企业软件工程能力

**State：CURRENT TARGET / P0 / L2-12 / P1**

企业版必须帮助企业把跨产品、跨组织验证有效的制度、规范、方法、Experience、Skill、Domain Knowledge、Development Mode 和 Validation Recipe 沉淀为可复用企业能力。

## TPR-ENT-002 — 企业能力需要 Authority、范围、证据和生命周期

**State：CURRENT TARGET / P0 / L2-12 / P1**

单个项目偶然成功不得自动升级成企业标准或 Policy。

## TPR-ENT-003 — 企业能力必须反向进入后续 Product / Goal

**State：CURRENT TARGET / P0 / L2-12 / P1**

企业能力不能只成为知识库，应能被 HyAgent 在新 Product / Goal 中自动识别、适配和应用。

## TPR-ENT-004 — 企业治理服务于能力沉淀和执行

**State：CURRENT TARGET / P1 / L2-12**

身份、权限、模型、安全、合规、发布等治理能力应支撑企业能力执行，而不是成为企业版唯一价值。

## TPR-ENT-005 — 企业能力严格组织隔离

**State：CURRENT TARGET / P0 / P1**

企业独有规则、经验、知识和能力不得未经授权泄漏、泛化或应用到其他企业。

---

# 16. 当前 Target Product Requirements 状态

本 V3 已覆盖当前已收敛一级产品模型和二级 Requirements Analysis 的核心产品需求。

当前尚未进入 Human Product Gate，因此：

- 本文是 **CURRENT TARGET PRODUCT REQUIREMENTS BASELINE**；
- 后续 Target Product Design 可以发现需要补充、细化或重组的需求；
- 若 Human 后续提出新需求、纠正或冲突，应先记录 Requirement Evidence，再进入 Requirements Analysis 并更新本基线；
- Internal Technical Architecture、Technology Selection、Implementation WBS 继续 HOLD。

下一主线：

**Target Product Requirements V3 → Target Product Design 新基线 → Human Product Gate。**
