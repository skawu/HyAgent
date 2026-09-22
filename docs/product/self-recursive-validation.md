# HyAgent 递归自验证：用 HyAgent 自身设计过程验证产品能力

> 状态：Business Design Draft  
> 目的：把 HyAgent 当前真实设计过程中的失误、纠正和改进要求转化为产品需求和验收案例。HyAgent 自己就是“需求理解、设计综合、工程治理”能力的第一个 Reference Case。

## 1. 为什么必须做递归自验证

HyAgent 的目标是帮助 Human 把持续、零散、带上下文的业务需求转成系统化设计和可交付工程结果。

如果 HyAgent 自己的产品设计仍然需要 Human 反复纠正基本方向、不断补充遗漏、频繁提醒负责人“不要只理解这一句话”，那么说明产品模型本身还没有把核心问题解决。

因此当前设计过程中的问题不能只视为沟通失误。它们应被记录为真实失败案例，用来反推 HyAgent 必须具备的业务能力。

---

## 2. 已经发生的关键问题

### 2.1 把 Candidate 能力误当成当前 Accepted 规范

曾出现把正在开发中的任务池持续消费能力，当成当前已经生效的 ADS 运行规范，并据此给本地执行者下发不合规初始化和调度指令。

#### 根因

- 没有在执行前重新读取当前事实源；
- 没有明确区分 Release Truth、Development Truth 和 Candidate；
- 过度依赖聊天记忆和历史上下文；
- Owner 没有先执行“当前规范确认”再做调度判断。

#### 对 HyAgent 的要求

- Project Facts 必须有当前事实来源和状态；
- Accepted / Candidate / Superseded 必须可区分；
- 负责人在高影响判断前要重新确认当前事实；
- Chat memory 不能高于仓库和正式 Gate；
- 新设计不能因为“方向合理”就提前变成执行 Authority。

---

### 2.2 先考虑 ADS 迁移，再思考 HyAgent 最终产品

一开始把“从 Huayan 抽出 ADS Core”作为主要开发方向，容易形成从现有代码反推未来产品的路径。

#### 根因

- 把已有资产误当成目标；
- 缺少完整产品定位和业务设计基线；
- Migration Task 先于 Target Design；
- 负责人没有先回答“最终要做成什么”。

#### 对 HyAgent 的要求

- 系统设计必须先有 Target Product / Business Baseline；
- 迁移只能是设计结果，不是产品目标；
- 现有代码只能作为来源证据和复用候选；
- 后续每个迁移单元都必须回答它服务哪个目标能力。

---

### 2.3 技术架构和技术选型提前进入主设计

在业务定位尚未稳定时，曾提前讨论后端语言、前端框架、数据库、消息系统、工作流等技术路线。

#### 根因

- 负责人把“技术先进性”误当成产品设计完整度；
- 没有 Business Design Gate；
- 缺少“技术必须逐项追溯到业务要求”的约束。

#### 对 HyAgent 的要求

- 业务设计、技术架构、技术选型必须分 Gate；
- 技术架构不能反向定义业务对象；
- 技术选型必须有明确的业务或架构需求来源；
- Human 一旦纠正设计顺序，负责人必须重构整个设计主线，而不是只在 Roadmap 上加说明。

---

### 2.4 Human 说一点，负责人改一点

当前设计过程中多次出现：Human 提出一个新要求，负责人立即在某个文档中增加一段对应内容，但没有先检查整个设计体系受到什么影响。

#### 典型表现

- “先业务设计”最初只被理解成阶段顺序；
- “成果必须落 GitHub”最初没有同步影响文档、Review、Decision 和素材管理；
- “去 AI 味”最初容易被理解成文风要求，而不是需求理解和设计产生方式；
- “中文为主”如果只改新文档，而不检查已有 Human-facing 内容，就会形成语言不一致。

#### 根因

- Conversation 被当成 Task Stream，而不是 Evidence Stream；
- 缺少整体 Business Understanding Model；
- 缺少 Impact Reconciliation；
- 文档按聊天轮次增长，而不是按业务主题重构。

#### 对 HyAgent 的要求

- 每条新 Human Input 先做影响分析；
- 发现旧结论失效时直接删除或重写；
- 同一原则必须结构性反映到多个相关设计点；
- 不允许长期堆“补充说明”。

---

### 2.5 设计成果一度只存在聊天或临时附件

宣传图最初只是生成给 Human 看，没有立即作为项目资产进入 GitHub。

#### 根因

- 没有明确“Chat 不是 canonical output”；
- 负责人完成了内容，却没有完成项目交付；
- 缺少文档、视觉素材和 Review 事实的统一落库规则。

#### 对 HyAgent 的要求

- 正式设计、视觉素材、Decision、Review、Acceptance、Evidence 都必须进入项目事实；
- Chat 只用于交互；
- Owner 的“完成”必须包含 canonical output 已落库；
- Human 不需要提醒负责人“把它放进项目”。

---

### 2.6 文档有变长倾向，但不等于理解更完整

随着设计推进，文件和篇幅快速增加。内容虽然更详细，但也出现重复解释 Human / Owner / Executor、Goal / Task / Review 等概念的风险。

#### 根因

- 为了解释完整而不断新增 supporting document；
- 缺少明确的主设计和 supporting 文档层级；
- 同一原则在多个文件重复展开；
- “详细”容易滑向“内容多”。

#### 对 HyAgent 的要求

- 必须有唯一当前 Design Baseline；
- supporting 文档只展开自己的责任，不重复定义上位结论；
- 术语表负责固定语义，不在所有文档重复定义；
- Editorial Gate 必须检查能否删除重复内容；
- 文档数量不是设计成熟度指标。

---

### 2.7 Human-facing 文档中英文混用过多

业务文档虽然以中文为主体，但仍大量使用英文标题、状态、术语串和整段英文 PR 正文，增加 Human 阅读负担。

#### 根因

- 沿用了软件工程内部表达习惯；
- 没有明确区分 Human presentation 与 machine semantics；
- canonical term 与正文语言没有分层。

#### 对 HyAgent 的要求

- Human-facing 内容中文主称优先；
- 英文 canonical term 首次定义后按需要使用；
- 内部机器字段、代码和协议保持英文；
- 代码注释中文优先；
- 原始 Evidence 保持原文，但 Human 结论中文表达。

---

### 2.8 “去 AI 味”被发现是设计质量问题，不只是语言问题

Human 对“AI 味”的不满意，本质并不是某几个词，而是内容如果缺少真实判断、真实取舍和真实场景，就会显得模板化。

#### 根因

- 在理解不完整时就开始写文档；
- 用抽象概念填补尚未完成的业务判断；
- 追求结构完整而机械凑能力、层级、列表；
- 不敢明确写 Non-goals 和取舍。

#### 对 HyAgent 的要求

- 先完成业务判断，再做 Editorial Pass；
- 删除换一个产品名仍然成立的句子；
- 每个能力要有真实场景支撑；
- 文档必须明确边界、异常、返工和验收；
- 宣传图服务快速理解，不能代替详细设计。

---

## 3. 这些问题共同指向什么

这些问题表面上分别属于治理、需求、文档、语言、素材和流程，实际上共同指向一个核心缺口：

> **负责人缺少一个持续维护“当前整体事实与整体设计”的工作模型。**

当这个模型不存在时，负责人容易：

- 从记忆而不是事实源工作；
- 从最新一句话而不是整体业务工作；
- 从现有代码而不是目标产品工作；
- 从技术偏好而不是用户价值工作；
- 从文档篇幅而不是设计完整性判断进展；
- 把聊天响应完成误认为项目交付完成。

因此 Requirement Understanding & Design Synthesis 不是一个前置小功能，而是 Owner 能否承担责任的核心能力。

---

## 4. 从失败案例反推出的 Owner 最小能力

一个合格的 HyAgent 负责人至少要具备以下业务能力：

1. **事实刷新**：高影响动作前读取当前 canonical facts；
2. **来源分层**：区分 Human 明确要求、项目事实、Accepted Design、Candidate、推断和假设；
3. **整体理解**：持续维护产品、用户、场景、对象、规则、Scope 和 Acceptance 的统一解释；
4. **静默维度发现**：主动检查 Human 未逐条说明的重要边界；
5. **影响协调**：新信息进入后重构受影响设计，不做补丁式追加；
6. **设计综合**：从证据形成 Design Baseline，而不是整理聊天；
7. **责任过滤**：能自己推导的事情不打断 Human；
8. **真实性验证**：使用真实项目、真实 Evidence 和真实场景自审；
9. **文档编辑**：删除通用、重复、模板化内容；
10. **canonical output**：正式成果落入 GitHub 或项目事实；
11. **Human 表达**：给 Human 的内容中文、清楚、可判断；
12. **自我纠错**：发现方向错误后允许重构，不保护自己之前写出的错误内容。

---

## 5. HyAgent 自身的递归验收场景

HyAgent Business Design V1 本身应成为第一个完整验收场景。

### 输入

Human 持续提出：

- 产品定位；
- 业务优先于技术；
- Human / Owner / Executor 主闭环；
- 项目成果必须落 GitHub；
- 设计文档要详细、系统、去 AI 味；
- 宣传图要一眼能看懂产品；
- 负责人必须系统理解需求，不能说一点理解一点；
- Human-facing 中文为主，内部机器语义英文为主。

### Owner 应完成的结果

负责人不应保留为八条零散要求，而应综合成一个一致设计：

- 产品定位与价值；
- Requirement Understanding；
- 责任模型；
- Design Synthesis；
- 文档规范；
- 语言规范；
- canonical output 规则；
- Workspace；
- Goal lifecycle；
- Domain solution；
- Slice 与 Gate；
- 对后续架构的输入。

### 自验证要求

在提交 Human 做 Business Design Gate 前，负责人要能够证明：

- 上述要求没有互相冲突；
- 旧的 migration-first / technology-first 设计已被 supersede；
- Human 不需要再提醒“这个结论也要落 GitHub”；
- Human 不需要再提醒“不要只改这一点”；
- 文档主体中文化；
- Supporting 文档没有形成多套主设计；
- 当前业务设计可以直接解释至少两个真实项目；
- 下一阶段技术架构能够从业务需求推导，而不是继续靠技术偏好。

---

## 6. 当前仍未解决的开放问题

递归自验证还没有完成。当前仍需要继续审查以下问题：

### 6.1 文档体系是否过度分散

当前 Business Design 已形成多篇 supporting 文档，需要判断哪些应该合并、哪些只保留引用，确保 Human 有明确主入口和主设计。

### 6.2 Human-facing 中文化是否真正完成

已有规范已经建立，但现有文档中仍有大量英文短语和术语串，需要进行一次系统 Editorial Rework，而不是只要求以后新增内容遵守。

### 6.3 Requirement Understanding 是否已经足够可操作

当前已经有原则和模型，但还需要验证负责人能否在真实新需求进入时稳定执行：证据分层、整体理解、场景综合、影响协调和 Design Baseline 更新。

### 6.4 Human 满意度如何避免变成主观“感觉不错”

需要通过 Review Summary、真实场景覆盖、明确取舍、Human Acceptance 和返工原因来判断，而不是引入一个虚假的百分制评分。

### 6.5 视觉材料是否和最新业务设计同步

宣传图已经进入项目，但产品主链已经从简单的 Human → Owner → Executor 扩展出 Requirement Discovery / Business Understanding / Design Baseline。需要判断宣传素材是否仍准确，是否需要第二张“需求到交付”的场景宣传图，而不是把所有信息塞进一张图。

这些开放问题应在 Business Design Gate 前继续处理。
