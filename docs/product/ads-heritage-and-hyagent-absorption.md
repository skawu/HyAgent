# ADS 设计遗产复盘与 HyAgent 吸收矩阵

> 状态：业务设计输入 / ACTIVE  
> 关联：#17、#22、#23、#24、#25、#26、#27、#28、#29  
> 目的：系统复盘 ADS 已有设计、Self-Hosting 运行经验和失败记录，明确哪些能力应由 HyAgent 直接继承，哪些只继承语义但重做技术承载，哪些不再延续，以及 ADS Core 与 HyAgent 上层能力的长期边界。

## 1. 结论先行

ADS 与 HyAgent 不是两个目的不同的系统。

ADS 从一开始就在解决同一个核心问题：怎样把软件工程工作从“靠聊天、靠人记、靠执行者自报”转成可治理、可验证、可审查、可验收、可复用的工程过程。它已经形成了很多与 HyAgent 最终愿景一致的核心设计：负责人对结果负责、执行者有界执行、Authority 与 Capability 分离、Evidence 不等于自报、Review 与 Acceptance 分层、Provider-neutral、Project Profile、Knowledge/Skill 生命周期、Self-Hosting、垂直切片和真实使用驱动。

真正暴露问题的，不是这些目标本身，而是 ADS 当前阶段的技术承载方式难以继续支撑完整产品愿景：大量 Authority / Contract / Result 依赖聊天传递，仓库本地发现能力不足，确定性强制有限，状态与规则分散在 Issue / PR / Rule / Agent 上下文中，Human 需要理解过多治理细节；同时 ADS 重点解决的是“工程动作如何被治理”，并没有完整解决“负责人怎样理解 Human、形成业务设计、构造场景、组织专业能力并把结果交给 Human 验收”这一更上层问题。

因此，HyAgent 对 ADS 的正确态度不是“推倒重来”，也不是“整体搬迁”，而是：

> **继承 ADS 已经通过真实工程验证的治理语义和工程经验；把 ADS 保留为 HyAgent 内部工程治理内核；重新设计需求理解、负责人运行模型、领域解决方案、上下文、执行组织、Human Workspace 和机器化承载。**

关系应稳定为：

`HyAgent = 产品与 Human 交互 + 负责人智能与设计综合 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

ADS 是 HyAgent 的核心组成，不再作为与 HyAgent 并列的完整对外产品阶段。

---

## 2. 本次复盘的 ADS 来源

本次吸收不是凭印象回顾，而以当前仓库中 ADS 阶段已落库事实为输入，重点包括：

- 历史《业务功能设计方案》：已经明确 `Domain × Scenario × Project × Task`、ADS Core、Project Profile、Skill、Experience、Provider-neutral 等长期产品方向；
- 历史《目标技术架构方案》：已经提出 ADS Control Plane、Context、Composition、Agent Runtime、Model Gateway、Tool Runtime、Provider Runtime、Evidence、Experience 的分层；
- 历史《ADS 当前阶段收口范围与 Huayan → ADS 迁移方案》：建立 Generic Core、Provider Semantic、Project Profile、Knowledge Contract、Conformance、Packaging 等边界；
- #4：Portability Audit / Exact Provenance Extraction；
- #5：ADS Self-Hosting Bootstrap；
- #6 / #7：canonical authority、Gate vocabulary、durable fact；
- #8：Execution Contract / Result & Evidence Packet；
- #9：repo-local discovery、enforcement boundary、trusted telemetry；
- #10 / #12：垂直切片、Consumer Project Slice Contract、真实使用驱动；
- #11：Bootstrap 0.1 可用闭环；
- #13：accepted Owner-centric execution 与 candidate Worker Assignment Loop 的纠错；
- Self-Hosting 中已经暴露的 Contract / System / Tool / Agent / provenance failure。

这些来源具有不同状态，必须继续遵守 ADS 已经建立的原则：**Accepted、Candidate、Legacy、Superseded 不得混为一谈。**

---

## 3. ADS 已经验证过、应直接继承的设计

以下内容不是“历史参考”，而应继续作为 HyAgent / ADS Core 的稳定设计输入。

### 3.1 Human、负责人、执行者的责任分离

ADS Self-Hosting 已经证明：

- Human 不应该成为普通流程的继续按钮；
- 负责人对 Goal / outcome / lifecycle 负责；
- 执行者只负责被授权 Task 的实际执行；
- 普通失败和返工应该在负责人和执行者之间闭环；
- 只有真正的产品、范围、风险、架构或不可逆问题才升级 Human Decision。

这与当前 HyAgent 主闭环完全一致，应视为连续设计，而不是新发明。

### 3.2 Authority 与 Capability 必须分离

ADS 已经多次验证：

- 模型更强，不代表 Authority 更高；
- 在本地运行，不代表自动获得项目写权限；
- 能修改代码，不代表能修改 Goal、架构方向或 Acceptance；
- workspace、client、location、model 都是能力事实，不应自动生成 Authority。

HyAgent 后续的 Agent Runtime、Worker、Human、CI、Device Worker 都必须沿用这一原则。

### 3.3 “执行完成”与“工程完成”必须分层

ADS 已经形成一组非常重要的边界：

- Task != Execution；
- Result != Acceptance；
- Machine PASS != Semantic PASS；
- Merge != Completed；
- Executor self-report != Evidence Authority。

HyAgent 当前业务设计已经继续扩大为：

- Task Acceptance；
- Goal Engineering Acceptance；
- Human Product Acceptance。

这是 ADS 经验在产品层的自然延伸。

### 3.4 顶层 Gate 保持极少且稳定

ADS 已经把顶层 Gate 收敛为：

- `PASS`
- `REWORK`
- `HUMAN_DECISION`

Machine Validation、Semantic Review、Provenance、Release 等可以是 sub-gate，但不能持续创造 `PASS_CANDIDATE`、`HOLD`、`SEMANTIC PASS` 等平行顶层状态。

HyAgent 应继承这一思想：Human-facing 的最终判断应该少、清楚、稳定；复杂性放在内部证据和 sub-gate，而不是把内部状态全部暴露给 Human。

### 3.5 Contract、Result、Evidence 必须持久化

ADS Self-Hosting 最直接的失败之一就是：Execution Contract、Result Packet、Validation Evidence 主要通过 Chat 中转，导致 replay、审计、Owner 交接和 Authority 恢复困难。

因此 HyAgent 必须直接继承 ADS 已经得出的结论：

- Execution Contract 是一等事实；
- Result / Evidence 是一等事实；
- amendment 必须可追踪；
- Chat 可以 transport，但不能成为唯一 canonical storage；
- Human-facing summary 可以简化，底层事实不能丢。

### 3.6 Deterministic Validation 与 Semantic Review 分开

ADS 实际运行已经证明，validator 21/21 PASS 仍然可能存在：

- dependency closure 缺陷；
- prose count mismatch；
- selector grammar 问题；
- stale provenance metadata；
- 设计语义问题。

因此 HyAgent 必须继续保留：

`机器验证事实正确性` 与 `负责人判断整体工程结果是否成立` 两套责任。

模型不能因为“测试全绿”自动宣布产品做成。

### 3.7 Accepted / Candidate / Superseded / Provenance

#13 暴露的 accepted bounded executor 与 candidate worker loop 混淆，是非常有价值的经验。

HyAgent 后续所有高影响决策都必须能够回答：

- 当前哪个事实是 Accepted；
- 哪个只是 Candidate；
- 哪个已经 Superseded；
- 当前判断来自哪个 exact source / version；
- 新设计是否覆盖旧设计。

这个原则不仅适用于治理规则，也适用于 Skill、Pattern、Experience、Project Fact、Architecture Decision。

### 3.8 Provider-neutral 与 Project Profile

ADS 已经明确证明，GitHub Issue / PR、Huayan Project 字段、Qt Build、某个分支策略都不能成为 Generic Core 的核心语义。

应继续保留：

`Engineering Semantic -> Provider Binding -> Transport`

以及：

`Generic Core + Project Profile / Rules / Skills`

这两组边界仍然是未来 HyAgent 能服务不同项目和不同平台的关键。

### 3.9 Knowledge / Skill / Experience 生命周期

ADS 早期设计已经正确地把 Skill 定义成有版本、适用范围、Validation、Evidence、Provenance 和 Lifecycle 的工程资产，而不是 Prompt。

经验也已经明确：一次成功只能产生 Candidate，不能自动晋升组织标准。

这一设计应直接进入 HyAgent 的领域能力和 Experience System。

### 3.10 垂直切片与真实使用驱动

#10 / #12 是 ADS 最值得保留的产品原则之一：

> 系统设计完整，实施采用垂直切片；每个阶段形成真实可用版本；下一步由真实使用决定。

阶段 Gate：

- Usable；
- Repeatable；
- Observable；
- Verifiable；
- Bounded；
- Learned。

HyAgent 不需要重新发明另一套版本完成标准。

---

## 4. 设计正确，但承载方式必须重做的 ADS 内容

这类内容不能丢掉其设计意图，但不能原样搬到 HyAgent。

### 4.1 Chat 作为 Authority / Contract Transport

ADS Bootstrap 在没有 standalone runtime 时，很多 Contract、Packet、Result 依赖 Chat 传递。它帮助验证了业务语义，但也直接证明这种方式不能成为最终产品形态。

HyAgent 应保留：

- bounded assignment；
- exact contract；
- stop conditions；
- evidence requirements。

但应重做：

- Authority publication；
- assignment discovery；
- identity provisioning；
- result readback；
- owner continuity。

Human 不应该复制长 Prompt 来“初始化执行者”。

### 4.2 GitHub Issue / PR 承担过多 canonical state

GitHub 在 ADS 阶段很好地充当了 durable external fact source，但这不等于未来 HyAgent 的全部事实都必须以 GitHub 为中心。

应该保留：

- external provider readback；
- exact commit / PR / Issue / CI provenance；
- formal change lifecycle。

但后续 Architecture 必须重新回答：

- 哪些事实属于 HyAgent 自己的 canonical business fact；
- 哪些是 Provider projection；
- provider unavailable 时如何继续；
- 多 Provider / 多 repo 如何工作。

### 4.3 procedural enforcement 多于 deterministic enforcement

ADS Bootstrap 大量依靠“规则写清楚 + Owner/Executor 自律”。这在自举阶段可接受，但不能成为长期产品的安全边界。

HyAgent 必须继承 fail-closed 原则，但把关键 Gate 逐步变成机器可验证：

- wrong workspace；
- stale baseline；
- ambiguous authority；
- missing required evidence；
- disallowed mutation；
- conflicting writer。

同时不能把所有普通问题都升级成全局停工。

### 4.4 Agent self-reported telemetry

ADS 已明确区分：

- runtime/tool observed；
- provider observed；
- agent self-reported；
- human observed；
- user feedback。

HyAgent 应保留 provenance model，并把 Agent self-report 视为解释性数据而不是关键事实来源。

### 4.5 Bounded Local Execution Packet

当前 accepted bounded execution 语义非常重要，但它是一个执行模式，不是最终唯一产品形态。

应该继承：

- Owner admitted work；
- assignment boundary；
- scope / forbidden scope；
- exact baseline；
- stop conditions；
- result/evidence；
- zero mutation on stale/ambiguous facts。

但 HyAgent 未来可以同时支持：

- Owner direct execution；
- bounded delegated execution；
- registered Worker mechanical acquisition；
- CI / device automation。

这些执行模式必须共用统一的 Authority / Contract / Evidence 语义，而不能各自形成第二套系统。

### 4.6 单一状态机倾向

ADS 早期文档中出现 `DEFINED -> READY -> CLAIMED -> EXECUTING -> VALIDATING -> REVIEWING -> ACCEPTED -> COMPLETED` 这类大状态机表达，它帮助梳理阶段，但长期容易把 Goal、Task、Execution、Review、Acceptance 混成一个状态字段。

当前 HyAgent Business Design 已经修正为多生命周期：

- Goal lifecycle；
- Task lifecycle；
- Execution lifecycle；
- Change lifecycle；
- Review / Acceptance lifecycle；
- Knowledge lifecycle。

应保留 ADS 的阶段语义，不继承“一个状态机承载一切”的技术假设。

---

## 5. 不应继续作为 HyAgent 通用事实的 ADS 历史内容

以下内容只具有历史/参考价值，不应再成为当前设计 Authority。

### 5.1 ADS 作为独立最终产品阶段

项目现在已经正式统一为 HyAgent。ADS 继续作为内部工程治理内核概念，而不是一个先独立完成、以后再“变成 HyAgent”的产品阶段。

### 5.2 固定 GitHub Store / strict Git Flow

Issue #1 中的 one canonical GitHub Store、strict Git Flow universal default 等假设，已经与后续 Provider-neutral、Project Profile 设计冲突。

它们最多属于某些 Project Profile / Provider Policy，不进入 Generic Core。

### 5.3 Huayan-specific 实现事实

包括：

- Huayan Project 字段；
- 固定 Role ID；
- 固定目录；
- build command；
- product version；
- 特定状态字段；
- GitHub Project Board 结构。

这些只能进入 Project Profile / Rule / Skill / Provider Binding。

### 5.4 未 Acceptance 的 Worker Loop

Worker Assignment Loop 是很有价值的候选能力，但在其对应 accepted source / merge / provenance / portability review 完成之前，不能作为当前 HyAgent 事实。

HyAgent 应吸收它要解决的产品问题——减少 Owner/Human 每个 Task 重新触发执行的摩擦——而不是提前承诺某个具体实现。

### 5.5 migration-first / horizontal-completion-first

“先把 Core/Schema/Provider 全部完成，再第一次可用”的路线已经被 #10 明确否定。

同样，“先迁移 ADS，再设计 HyAgent”也已经被当前 Business Design 修正。

迁移必须服务 Target Capability，而不是定义 Target Capability。

---

## 6. ADS 没有充分解决、HyAgent 必须新增的能力

ADS 的价值主要集中在工程治理和执行可信度。HyAgent 需要在其上补齐产品真正面向 Human 的前半段和后半段。

### 6.1 需求理解与设计综合

ADS 有 Goal / Task / Contract，但并没有完整定义：

- Human 的自然语言需求怎样成为 Requirement Evidence；
- 如何维护整体 Business Understanding；
- 如何主动发现未说出的业务维度；
- 如何综合用户场景；
- 如何形成 Design Baseline；
- 新输入如何做 Impact Reconciliation。

这是当前 HyAgent 最重要的新增能力之一。

### 6.2 负责人设计完整性责任

ADS 的 Owner 更偏 outcome / lifecycle / review。HyAgent 需要进一步明确：负责人对 Design Baseline 的完整性、一致性、可追溯性负责。

### 6.3 Human-facing Product Experience

ADS 解决了“工程是否合规”，但 Human 真正需要的是：

- 需求理解摘要；
- 用户场景；
- Design Review；
- 真正 Decision；
- 最终产品效果；
- Acceptance。

Human 不应该看到 Claim、Lease、Packet、workspace fence 等大量内部治理细节。

### 6.4 领域解决方案组合

ADS 已经设计了 Domain / Skill / Knowledge Contract，但 HyAgent 还需要负责真正把：

`Domain × Scenario × Project × Task`

组合成当前负责人和执行者可用的专业解决方案。

### 6.5 Context / Project Intelligence

ADS 已经意识到 repo-local discoverability 和 Project Profile 的问题，但 HyAgent 需要把项目事实、设计、ADR、Source、Skill、Failure Signature、Evidence 组合成最小充分上下文。

### 6.6 Experience 发现与复用体验

ADS 定义了 Experience lifecycle；HyAgent 需要进一步完成 candidate discovery、deduplication、replay、promotion proposal、版本适用性和用户可见解释。

---

## 7. ADS Core 与 HyAgent 上层能力的长期分工

### ADS 工程治理内核

长期负责确定性、可验证、与模型无关的工程语义：

- Authority / Capability boundary；
- Work / Task / Execution 的治理语义；
- Execution Contract / Assignment；
- Claim / Lease / writer safety（具体执行模式需要时）；
- Gate / Policy；
- Validation / Evidence provenance；
- Review / Acceptance authorization；
- Result / Completion integrity；
- Release / Successor；
- idempotency / exactly-once constraints；
- Provider-neutral semantic；
- Project Profile contract；
- Version / Compatibility / Conformance；
- Knowledge asset identity / lifecycle / provenance。

### HyAgent 产品与负责人层

长期负责概率性理解、设计综合和 Human-facing 体验：

- Requirement Evidence intake；
- Business Understanding；
- Scenario Synthesis；
- Design Baseline；
- Owner planning / solution / task breakdown；
- Domain / Scenario / Skill composition；
- Project Intelligence / Context Assembly；
- Executor capability matching；
- 多执行者工作组织；
- Owner semantic review；
- Human Decision / Design Review / Product Acceptance；
- Experience candidate discovery / replay proposal；
- Workspace 和中文 Human presentation。

这两个层次不能互相替代：

- ADS 不能替负责人做业务设计；
- 负责人不能绕过 ADS 的 Authority / Evidence / Acceptance。

---

## 8. ADS 实际运行给 HyAgent 的产品教训

### 8.1 治理复杂度应该由系统吸收，而不是转嫁 Human

长 Prompt、复制 Packet、人工判断 current contract、手工搬 Result，都是 Bootstrap 技术限制，不应成为未来用户操作方式。

HyAgent 的目标是让这些正确但复杂的治理语义自动发生，Human 只看真正需要自己的内容。

### 8.2 fresh-read 是产品能力，不是操作习惯

#13 证明“负责人记得之前怎么做”并不可靠。

未来需要从产品层保证：高影响动作使用当前 Accepted facts，而不是靠模型记忆判断 current truth。

### 8.3 failure attribution 必须公平

ADS 真实运行中出现过：

- Contract Failure；
- parallel same-file write race；
- Schema / selector gap；
- stale provenance metadata；
- accepted/candidate interpretation failure；
- bootstrap long-prompt friction。

这些都不是同一种“Agent 失败”。

HyAgent 应长期区分：

- Requirement / Contract Failure；
- Owner / Design Failure；
- Executor / Agent Failure；
- System / Governance Failure；
- Project Fact / Context Failure；
- Tool / Environment Failure；
- Provider Failure。

否则系统会错误地把所有问题都转成“换更强模型”。

### 8.4 Self-Hosting 必须保留

ADS 最有价值的一点是用自身治理自身。

HyAgent 也应继续把自身开发作为第一个长期 Reference Case。任何新设计都应该优先问：

> 如果 HyAgent 自己使用这项能力，我们当前遇到的问题会不会真正减少？

---

## 9. ADS Source 的后续复用方式

后续不再采用：

`现有 ADS 有什么 -> 搬进 HyAgent`

而采用：

`HyAgent Target Capability`
`-> Required Business Semantics`
`-> ADS Heritage Evidence`
`-> Exact Source Provenance`
`-> Reuse Decision`

复用结论至少区分：

- `REUSE_EXACT`：语义和实现边界都满足目标；
- `ADAPT_TO_TARGET`：核心语义保留，接口/承载方式适配；
- `REWRITE_FROM_CONTRACT`：实现不复用，但契约、测试、失败经验必须继承；
- `PROJECT_SPECIFIC`：保留在 Consumer Project；
- `PROVIDER_SPECIFIC`：进入 Provider Binding；
- `REFERENCE_ONLY`：作为历史经验或对照；
- `RETIRE_REJECT`：已被证伪或 superseded。

Portability Audit / Extraction Manifest 仍有价值，但它的角色从“搬迁施工图”变成“来源证据和复用候选清单”。

---

## 10. 对后续技术架构的输入

Business Design Gate 通过后，Architecture Design 必须回答以下问题，但当前阶段不提前指定技术实现：

1. canonical fact / authority / supersession 怎样持久化和恢复；
2. Owner continuity 如何脱离单次 chat session；
3. Execution Contract / Result / Evidence 如何版本化；
4. 多种 execution mode 如何共用统一 Authority / Contract；
5. accepted / candidate / stale facts 怎样可靠区分；
6. repo-local / project-local discovery 怎样让 Executor 不依赖长 Prompt；
7. Provider-neutral semantic 与 GitHub/GitLab 等 Binding 如何隔离；
8. Project Profile 如何表达真实项目差异；
9. telemetry provenance 怎样区分 tool/provider/agent/human；
10. machine validation 与 semantic review 怎样分层；
11. workspace / writer / source / device / external model 的 trust boundary；
12. Knowledge / Skill / Experience 的 version、applicability、provenance；
13. Chat 怎样只做交互，不成为唯一事实库；
14. Human-facing 中文语义与内部英文 machine semantic 怎样分层；
15. Local bounded execution 与 future Worker acquisition 如何共享一套内核，而不是形成两套 runtime。

---

## 11. 对当前 Business Design V1 的直接影响

本轮复盘后，当前 Business Design 应做以下调整：

- 不再把 ADS 仅写成“内部治理能力来源”；明确它是 HyAgent 的可复用工程治理内核和长期设计遗产；
- 负责人模型继续继承 ADS outcome/lifecycle/review 责任，并增加 Design Baseline 完整性责任；
- Requirement Understanding 的 durable fact 设计要复用 ADS 对 Contract / Evidence / provenance 的经验；
- Goal / Task / Execution / Review / Acceptance 对象边界与 ADS 成熟语义做一致性审查；
- Workspace 设计应隐藏 Claim / Lease / Packet 等内部复杂度，但不得丢失其安全语义；
- Slice Gate 直接吸收 ADS 的 Usable / Repeatable / Observable / Verifiable / Bounded / Learned；
- Experience System 吸收 ADS 的 provenance、candidate promotion 和 failure attribution；
- Business Design Gate 在 ADS Heritage Review 收敛前保持 REWORK。

---

## 12. 当前判断

本轮重新审视后，ADS 的价值比“一个待迁移 Core”更大。

它已经证明了 HyAgent 最难替代的一部分：**如何让工程执行变得有责任、有 Authority、有 Evidence、有 Review、有 Acceptance、有 provenance、有失败归因。**

HyAgent 真正需要补的是：

> 在这套可信工程治理内核之上，解决 Human 需求理解、业务设计、专业能力组合、执行组织和产品体验，让正确治理不再依赖 Human 手工驱动。

因此后续路线不是“ADS 结束，HyAgent 开始”，而是：

> **ADS 的成熟治理语义进入 HyAgent 内核；ADS 的 Bootstrap 技术限制成为 HyAgent 需要消除的产品与架构问题；HyAgent 在其上完成从 Human Intent 到 Human Acceptance 的完整产品。**
