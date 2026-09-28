# HyAgent 一级产品模型总收敛 V1

> 类型：Requirements Analysis / 一级产品模型收敛
>
> 状态：CURRENT ANALYSIS BASELINE
>
> 范围：仅收敛一级产品方向、产品边界、核心对象与核心原则；不进入内部技术架构、详细 Schema、同步协议、Agent 调度算法、验证采集实现、技术选型或 WBS。
>
> 依据：`.agents/requirements/evidence/` 中截至 2026-09-28 的 Human Requirement Evidence，以及围绕这些 Evidence 形成并经 Human 查看/确认的 Owner 分析。
>
> 重要：本文件是 Owner Requirements Analysis，不是 Human 原始 Evidence，不替代任何历史 Evidence。

---

## 1. 产品定位

HyAgent 定位为：

**持续对完整软件工程目标负责的 Desktop-first 智能工程工作台。**

Human 面向的是 HyAgent 产品，而不是某个固定 Agent。Human 主要表达产品目标、产品需求、产品结果和必要的 Authority 决策；HyAgent 在内部依据 ADS 组织一个或多个负责人 Agent 与执行者 Agent 持续完成工程交付。

核心价值不是“让 Agent 写更多代码”，而是：

**减少 Human 的中间协调负担，同时让产品目的、当前事实、真实进度、关键决策和最终结果比传统开发更透明、更可追溯。**

HyAgent 的完成标准不是 Agent 停止工作，而是产品达到 Human 想要的状态，并具有足够工程证据支撑。

---

## 2. 一级核心原则

### 2.1 Human 语义优先

Human 不应因为使用 AI 开发而失去对产品的理解和控制。HyAgent 应将复杂工程细节下沉，同时把以下内容清晰呈现给 Human：

- 为什么做；
- 产品现在是什么；
- 用户能做什么；
- 当前目标是什么；
- 产品发生了什么变化；
- 距离期望结果还有多远；
- 是否仍与需求对齐；
- 哪些事项真正需要 Human 决策；
- 最终结果是否可以被 Human 判断“是不是我要的”。

Human 默认看产品功能和产品结果；对某项功能、需求或决策有疑问时，再反向追溯分析、原始 Evidence、工程实现和验证证据。

### 2.2 Conversation is Evidence, not the Model

聊天是交互通道和 Evidence 来源，不是需求系统本身，也不是产品事实的唯一载体。

Human 的原始需求必须先保存为 Requirement Evidence，再进行需求分析、正式需求、产品设计与实现。

### 2.3 历史不可篡改，当前意图持续演进

HyAgent 必须同时维护：

1. Human 曾经表达过什么；
2. 当前有效产品意图是什么。

原始历史不因后续纠正而被覆盖。补充、澄清、纠正、否定、替代、冲突等形成显式演进关系；HyAgent 持续根据完整历史、上下文、适用范围和 Authority 计算当前有效需求。

当前有效需求不是“最后一句话”，而是对全部有效 Evidence 的综合。

### 2.4 Authority != Capability

有能力完成某件事，不代表有权改变某个产品事实。

Human 负责真正的产品 Authority：产品目标、范围、重要业务取舍、关键边界、高风险/不可逆事项以及最终产品结果。

负责人和执行者 Agent 的工程能力不能替代 Human Authority；团队成员也不能仅因技术能力强就越权改变产品范围。

### 2.5 Result != Acceptance

执行者完成任务不等于目标完成；自动化测试 PASS 不等于产品语义 PASS；工程验收不等于 Human 产品验收。

HyAgent 必须区分：

- 执行结果；
- 工程验收；
- 可交付；
- Human 产品验收；
- 目标完成。

### 2.6 产品进度 != 任务完成百分比

进度至少分为：

- 产品兑现进度；
- 工程实现进度；
- 需求对齐状态。

HyAgent 的进度要回答“产品距离 Human 想要的结果还有多远，以及当前是否仍走在正确方向上”，而不是“完成了多少任务”。

### 2.7 越做越有经验，而不是越做越自以为是

经验不是事实，学习不是记住聊天，一次成功、失败或 Human 纠正不能自动成为全局规则。

经验应具有来源、证据、适用范围、可信级别和生命周期。经验可以影响“怎么做”，但不能未经 Authority 改变“要做什么”。

### 2.8 核心主干稳定，扩展枝杈开放

HyAgent 内置经过验证的软件开发模式，但不可能覆盖全部软件开发。

HyAgent 必须同时保持：

- 核心交付主干稳定；
- 开发能力可扩展。

主干定义“什么叫正确的软件工程交付”，包括产品事实、Goal、Authority、ADS、Review、Evidence、Validation、Acceptance、需求对齐、经验治理等。

枝杈定义“某类软件具体怎么开发”，包括开发范式、语言框架、工具链、构建、部署、测试方法、领域知识、组织规范、Skill 和特定工程能力。

**扩展可以定义内容和方法，但不能绕过主干规则。**

---

## 3. 核心产品对象

一级对象模型收敛为：

```text
Workspace
└─ Product
   ├─ 当前产品事实 / 当前产品模型
   ├─ 产品能力
   ├─ 产品变化
   └─ Goal
      └─ Engineering Work / Tasks
```

稳定语义：

**工作空间承载事实，产品承载长期意图，目标承载阶段变化，工程任务承载实现。**

边界：

- Workspace 不等于 Git 仓库；
- Product 不等于 Git 仓库；
- Goal 不等于 Issue；
- Goal 不等于任务集合；
- 一个产品可关联多个仓库、目录、设备或工程资源；
- Human 日常主要生活在 Product + Goal 层，而不是任务层。

每个 HyAgent Workspace 需要初始化 `AGENTS.md` 与 `.agents/`，即使处于只有模糊想法、尚无正式 Project 或代码仓库的阶段。

---

## 4. 两类一级使用场景

### 4.1 从零形成产品

Human 可以从一个模糊想法开始，而不是先创建传统 Project。

高层旅程：

```text
Human 想法
→ Workspace 自动建立
→ 原始需求 Evidence
→ 需求分析 / 研究 / 澄清
→ 产品雏形
→ 向 Human 呈现当前产品理解
→ Human 查看 / 纠正
→ 当前产品基线
→ Goal
→ HyAgent 持续交付
→ 工程验收
→ Human 产品验收
→ 更新当前产品基线
→ 下一 Goal
```

产品形成的标志不是“所有需求讨论结束”，而是已经形成一个 Human 能理解、判断和纠正的当前产品模型。

### 4.2 已有产品持续演进

已有项目不能直接把代码现状当成产品需求。

高层旅程：

```text
接入已有工程 / Workspace
→ 恢复或初始化 HyAgent Workspace
→ 读取已有事实、代码、文档、测试、配置等
→ 重建当前产品模型
→ 区分 Human 已确认 / 文档定义 / HyAgent 推断 / 冲突 / 缺失
→ 向 Human 呈现当前产品理解
→ Human 查看 / 纠正
→ 当前产品基线
→ 新增功能 / Bug / 重构 / 升级 / 发布等 Goal
→ HyAgent 持续交付
→ 验收
→ 更新当前产品基线
```

统一抽象：

**从零场景帮助 Human 发现产品是什么；已有产品场景先恢复产品是什么，再帮助 Human 改变它。最终两条路径都汇合到“当前产品 → 新 Goal → 产品变化 → 验收 → 新产品基线”。**

---

## 5. HyAgent 与多 Agent 的责任关系

正确拓扑：

```text
Human
  ↕
HyAgent
  ↓
一个或多个负责人 Agent
  ↓
一个或多个执行者 Agent
```

对 Human 持续负责的是 HyAgent 产品，而不是某个固定负责人 Agent。

HyAgent 负责：

- 理解 Goal；
- 维护产品事实连续性；
- 判断所需交付能力；
- 组织负责人 Agent；
- 让负责人依据 ADS 组织执行者；
- 监控阻塞、失败、偏离和 REWORK；
- 在需要时更换 Agent 或模型；
- 汇总工程结果；
- 保持交付连续性；
- 只把真正需要 Human Authority 的事项提升给 Human。

核心原则：

**Agent 是可替换的工作实例，产品事实、Goal 责任和交付连续性不是。**

---

## 6. Requirement Evidence、当前需求与产品功能

要求形成稳定链路：

```text
Human 原始表达
→ Requirement Evidence
→ Requirements Analysis
→ 当前有效 Product Requirement
→ Product Function / Capability
→ Engineering Implementation
→ Validation / Result
```

Human 默认看经过分析整合后的产品功能，而不是原始聊天历史。

当对产品功能有疑问时，应能反向追溯：

```text
产品功能
→ 当前需求
→ 需求分析
→ Human 原始 Evidence
```

HyAgent 自动维护当前产品模型，Human 有最终纠正权。

普通、低风险、合理的推导可在真实展示给 Human 后，若无异议则进入当前产品事实；涉及产品边界、重大业务取舍、高风险、不可逆、安全、合规、冲突等事项必须显式 Human 决策。

---

## 7. 二义性、矛盾与需求演进

遇到前后不一致时，不允许简单采用“后一句覆盖前一句”。应先判断：

- 补充；
- 范围细化；
- 增加例外条件；
- 澄清；
- 明确纠正；
- 替代；
- 真正冲突。

对于不会实质改变产品目标、范围、关键行为或验收结果的低风险歧义，可由 HyAgent 合理推导后主动呈现。

如果不同理解会造成产品目标、范围、用户行为、重要约束或验收结果发生实质差异，则必须让相应 Authority 的 Human 消除歧义。

实现、代码或最新技术文档不能反向偷偷重定义 Human 已确认的产品需求；若实现与当前产品意图冲突，应标记为工程偏离，而不是把实现升级成新需求。

---

## 8. 产品完成、交付与验收

目标生命周期高层模型：

```text
Goal
→ 期望产品结果明确
→ 工程实现
→ 工程验证
→ 负责人工程验收
→ 可交付
→ 向 Human 呈现产品结果
→ Human 产品验收或按规则无异议接受
→ Goal 完成
→ 更新当前产品基线
```

Human 默认验收产品语义：

- 原来是什么；
- 现在变成什么；
- 哪些能力已经兑现；
- 有哪些限制和风险；
- 为什么 HyAgent 认为可以交付；
- Human 应如何判断是否是自己想要的结果。

工程证据可按需向下追溯，但不把代码细节、测试数量、PR 数量当成 Human 的主要验收对象。

---

## 9. 模型接入与跨模型能力

HyAgent 不依赖某个特定大模型建立产品能力。

模型是可替换的智能推理与执行资源；持久产品事实、ADS、工具体系、任务分解、验证复核、经验与 Human Authority 属于 HyAgent 自身能力。

目标：

**模型可替换，产品核心能力不随模型一起崩掉；不可消除的模型质量差异必须可见、可管理、可降级。**

不承诺不同能力等级模型最终效果完全一致，但应通过能力契约、角色适配、验证、重试、分解、换模和降级等机制，使合格模型提供一致的核心产品行为。

模型与角色不能按供应商品牌硬编码，应按实际能力匹配。

---

## 10. 单机版、团队版、企业版

三者不是三套不同产品，而是同一 HyAgent 的三个协作与能力范围。

### 10.1 单机版

类比 Git 的本地完整能力。

HyAgent Desktop 必须是第一等完整产品，具备本地 Workspace、产品理解、需求事实、Goal、多 Agent 交付、工具调用、Review、Validation、Acceptance 和经验积累能力。

不应把“连接中心服务器”作为 HyAgent 核心产品成立的前提。

### 10.2 团队版

类比“多个本地完整 HyAgent + 类似 GitHub/GitLab 的协作层”。

关键原则：

**协作集中，开发分布。**

- HyAgent Desktop 是实际开发与 Agent 交付中心；
- Team Server 负责共享产品事实、成员、Authority、协作状态、Review、决策、冲突、审计、团队经验等；
- Web 主要承担查看、看板、讨论、决策、治理和产品验收入口；
- 当前基线下，Team Server / Web 不直接调度 Agent 完成产品开发。

如未来确有无人值守测试、集中算力等真实需求，应作为专门 Runner / 执行节点能力另行定义，而不是默认让团队服务器成为开发主机。

团队协作核心不是共享聊天，而是：

**多个 Human 和多个 HyAgent/Agent 独立工作，同时共同维护一个可追溯、权责受控的团队当前产品事实。**

### 10.3 企业版

企业版不只是“更大的团队版”，也不只是权限与审计平台。

核心价值：

**帮助企业把长期软件开发中形成的、符合本企业流程和规范、能够跨产品、跨组织复用的独有方法、规范、制度、经验、Skill、领域知识与工程能力，沉淀为企业自己的核心工程能力资产，并反向增强后续所有产品的交付。**

稳定原则：

**单机版积累产品能力，团队版形成协作能力，企业版沉淀企业能力。**

企业能力必须具有来源、证据、适用范围、Authority 与生命周期，不能把一个项目的偶然成功自动升级成全企业规则。

---

## 11. 学习、经验与企业能力沉淀

学习链路：

```text
真实工程事件
→ 成功 / 失败 / Review / Human 纠正 / Validation
→ 候选经验
→ 判断适用范围
→ 再次验证
→ Accepted Experience
→ 持续复核
→ Deprecate / Reject / Promote
```

经验和正式规则必须区分。

例如：

- “禁止源代码上传公网”可属于企业制度；
- “ARM64 迁移优先验证依赖可用性可减少返工”可属于工程经验；
- “新产品开发前形成 Human 可理解的产品基线”可能从经验逐步上升为组织研发规范。

企业版的关键不是建立一个更大的知识库，而是让经过治理的企业能力真正进入后续 HyAgent 交付过程。

**沉淀不是终点，再使用才产生价值。**

---

## 12. 已验证开发模式与扩展性

HyAgent 应内置大量经过验证的特定软件开发模式，但不能宣称覆盖所有开发类型。

能力支持不采用简单“支持 / 不支持”二元模型，而应区分例如：

- HyAgent 官方已验证能力；
- 组织 / 用户已验证能力；
- 实验 / 适配中能力；
- 缺失关键条件而当前不支持。

关键原则：

**可运行 != 已支持。**

遇到未知开发类型时，优先尝试形成新的开发能力，而不是立即拒绝；但如果缺失关键工具、环境、验证能力、必要权限或存在明确安全/合规限制，则应明确说明当前不能可靠承担交付，不能假装无所不能。

用户、团队和企业应能够二次开发 / 自定义新的开发能力，并通过真实项目验证逐步提升可信级别。

能力范围可逐步从 Workspace → Team → Enterprise 提升，但不能自动污染 HyAgent 官方能力或其他组织。

---

## 13. 主干 / 枝杈模型

### 13.1 不可被扩展绕过的核心主干

- Human 语义优先；
- 原始 Requirement Evidence 与历史不可静默改写；
- 当前产品意图可持续演进；
- Workspace / Product / Goal 的责任层次；
- Authority 与 Capability 分离；
- ADS 负责人 / 执行者责任模型；
- Result / Review / Engineering Acceptance / Human Product Acceptance 分离；
- Evidence-based Validation；
- Product Progress 与需求对齐；
- 交付连续性；
- 经验治理与防错误泛化；
- 扩展能力必须具有来源、范围与可信边界。

### 13.2 可扩展枝杈

- 软件开发范式；
- 编程语言 / 框架；
- 构建工具链；
- SDK / 设备 / 仿真器；
- 调试方式；
- 部署方式；
- 测试与验证方法；
- 领域知识；
- 企业规范与制度内容；
- 团队 / 企业 Skill；
- 特定工程经验；
- 特定开发能力包。

核心抽象：

**主干定义机制，枝杈定义内容；所有枝杈必须接在主干上。**

---

## 14. 当前一级产品模型

可以把已收敛的 HyAgent 一级产品模型概括为：

```text
Human
  ↕
HyAgent Desktop / Human-facing Product
  ├─ 当前产品模型
  │   ├─ 产品目的 / 用户 / 场景
  │   ├─ 产品能力 / 行为
  │   ├─ 当前 Goal
  │   ├─ 产品变化
  │   ├─ 产品兑现进度
  │   ├─ 需求对齐
  │   ├─ 风险 / Human Decisions
  │   └─ Delivery / Acceptance
  │
  ├─ HyAgent Delivery Capability
  │   ├─ Requirements Analysis
  │   ├─ Owner Agents
  │   ├─ Executor Agents
  │   ├─ Tool / Development Capabilities
  │   ├─ Review / REWORK
  │   ├─ Validation / Evidence
  │   └─ Engineering Acceptance
  │
  └─ Workspace Facts
      ├─ AGENTS.md
      └─ .agents
          ├─ Requirement Evidence
          ├─ Analysis
          ├─ 后续经语义确认再扩展的其他事实域
          └─ Traceability / History

团队版：多个完整 Desktop + Team Collaboration / Shared Truth
企业版：在团队协作之上沉淀跨产品、跨组织的 Enterprise Capability
```

---

## 15. 一级冲突检查

当前没有发现需要 Human 立即决策的一级原则冲突。

### 15.1 “本地完整能力”与“团队协作”不冲突

团队版不是服务器接管 Desktop，而是在多个完整 Desktop 上增加共享与治理。

### 15.2 “官方验证”与“可扩展性”不冲突

通过能力来源、适用范围和可信级别区分官方能力、自定义能力和实验能力。

### 15.3 “自动推进”与“Human Authority”不冲突

HyAgent 对工程交付持续负责；只有真正属于 Human Authority 的事项才停止等待决策。

### 15.4 “自动维护当前产品”与“历史不可篡改”不冲突

当前产品模型是由历史 Evidence 持续推导出的 Materialized Current Truth；历史 Evidence 保持可追溯，不被当前状态覆盖。

### 15.5 “学习”与“稳定规则”不冲突

经验只能在适用范围内影响怎么做，不能未经治理修改产品需求、企业制度或 HyAgent 核心主干。

---

## 16. 一级空白检查

经过本轮收敛，目前未发现阻止进入二级需求分析的一级产品空白。

以下问题仍然重要，但已经属于二级需求或后续产品设计，不应继续阻塞一级方向：

1. 当前产品模型的具体字段、对象关系与 Schema；
2. Requirement Evidence / Analysis / Requirement / Decision 的详细状态和关系类型；
3. Team Server 的具体同步协议、离线冲突和共享范围；
4. 团队 Authority 的具体角色模型和授权机制；
5. Owner / Executor 的调度、并发、生命周期和跨 Owner 协调机制；
6. HyAgent 如何获取实际运行结果、截图、设备状态等验证证据；
7. 开发模式 / 开发能力包的具体组成、扩展 API、认证与验证方法；
8. 模型能力认证、模型切换与降级的具体策略；
9. Team / Enterprise Experience 与 Capability 的晋级、Review 和淘汰机制；
10. Web、Desktop、Team Server 的具体界面与功能边界；
11. 专用远程 Runner 是否需要、何时引入以及安全边界；
12. Product / Goal / Delivery 的具体状态机与交互。

这些事项应在一级产品模型确认后进入二级需求，而不是继续作为一级方向争论。

---

## 17. 一级产品结论

当前可以形成以下稳定结论：

1. **HyAgent 是持续对完整软件工程 Goal 负责的 Desktop-first 智能工程工作台。**
2. **Human 通过产品语义控制结果，HyAgent 负责把复杂工程持续推进到可验证、可交付的产品结果。**
3. **聊天只是 Evidence 来源，`.agents` / Workspace 承载可恢复、可追溯、可演进的工程事实。**
4. **Human 面向 HyAgent；HyAgent 内部按 ADS 动态组织多个负责人和执行者 Agent。**
5. **从零形成产品和已有产品持续演进是两个一级入口，但最终统一到“当前产品 → Goal → 产品变化 → 验收 → 新基线”。**
6. **历史不可篡改，当前意图持续演进；当前有效需求必须可反向追溯到 Human 原始 Evidence。**
7. **产品进度必须反映产品兑现和需求对齐，不能用任务完成率制造完成错觉。**
8. **工程验收与 Human 产品验收分离；产品达到 Human 想要的状态才是真正完成。**
9. **HyAgent 不依赖单一模型；模型可替换，但产品事实和交付连续性必须由 HyAgent 保持。**
10. **单机版是完整产品；团队版是多个完整 Desktop 上的协作增强；企业版沉淀跨产品、跨组织的企业核心工程能力。**
11. **协作集中、开发分布；当前基线下 Server / Web 不直接承担 Agent 产品开发执行。**
12. **HyAgent 要越做越有经验，而不是越做越自以为是。**
13. **HyAgent 保持稳定主干，同时允许软件开发能力作为枝杈扩展；扩展不能绕过核心交付规则。**
14. **HyAgent 既不能因为能力边界拒绝成长，也不能因为追求扩展而假装无所不能。**

---

## 18. Owner 建议

一级产品方向已经具备进入下一阶段的条件。

建议后续顺序：

```text
一级产品模型确认
→ 二级需求分解
→ Target Product Requirements 收敛
→ Target Product Design
→ Human Product Gate
→ Internal Technical Architecture
```

当前仍应保持 Architecture / Technology Selection / Implementation WBS 为 HOLD，不应因为一级方向清晰就提前进入技术实现。
