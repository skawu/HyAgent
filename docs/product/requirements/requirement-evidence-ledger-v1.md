# HyAgent Requirement Evidence Ledger V1

> 状态：ACTIVE  
> 目的：保存影响 HyAgent 产品需求、产品设计、阶段顺序和治理结论的原始 Evidence。Evidence 证明“谁说了什么/项目发生了什么”，不自动等于 Product Requirement。

---

## Human Evidence

### RE-HUM-001 — 目标优先，历史实现可以全部重来

Human 原始表达：

> “继续下一步，但不要有负担，要以HyAgent和ADS的最终目标设计，不要被历史记忆带偏，全部都可以重新来，但目标和产品愿景不能变”

影响：目标和产品愿景高于历史实现；ADS 现有模块、Worker/Claim/Lease、GitHub 工作流等不能反向定义 HyAgent。

### RE-HUM-002 — 先明确用户怎么用，再谈内部技术架构

Human 原始表达：

> “我还没看到你的架构图和基于HyAgent产品愿景推到出的用户态使用环境与使用方式，先明确设计的产品用户怎么用、如何用再说内部技术架构”

影响：用户态产品设计先于内部技术架构。

### RE-HUM-003 — Desktop-first 正式入口

Human 原始表达：

> “不赞同你的方案，我觉得应该是纯桌面客户端，至少用户入口是桌面客户端，这样可以做很多功能与优化，web适合聊天，不适合工作”

影响：HyAgent 正式用户入口采用 Desktop-first；Web 不能定义专业工程工作空间上限。

### RE-HUM-004 — 回到系统性产品设计

Human 原始表达：

> “从宣传视频的制作重新切换回HyAgent产品的设计，形成系统性的详细的产品设计文档”

影响：宣传片/原型是表达与验证资产，不拥有产品定义 Authority。

### RE-HUM-005 — 建立需求到设计的完整事实对照

Human 原始表达：

> “在下一步开始前我还希望你能将产品的需求文档也写一下，从需求到产品再到技术架构再到设计要形成完整的事实对照”

影响：建立 Product Requirements 层，以及 Requirement → Product → Architecture → Detailed Design → Validation/Acceptance 的正式追溯。

### RE-HUM-006 — 按 ADS 规范复盘

Human 原始表达：

> “按照ADS规范，复盘审查一下你完成的工作，然后再对下一步工作进行审查”

影响：不能把“文档完成”当 Gate；必须检查 provenance、Accepted/Candidate、Review、Validation、Task Admission。

### RE-HUM-007 — 按复盘结果执行下一步

Human 原始表达：

> “根据复盘，按照ADS规范进行下一步工作”

影响：授权 Owner 按 bounded REWORK Contract 连续推进，除非出现真正 HUMAN_DECISION。

### RE-HUM-008 — 宣传片不能替代产品事实

Human 原始表达：

> “宣传视频！！！宣传视频应该具备哪些特点？如何体现产品的核心价值？如何抓住用户的眼球？”

随后明确：

> “从宣传视频的制作重新切换回HyAgent产品的设计，形成系统性的详细的产品设计文档”

影响：宣传资产可以帮助验证产品价值是否容易理解，但不能为了镜头效果发明新的产品事实。

### RE-HUM-009 — Product Requirements 必须面向长期目标，而不是当前 Slice

Human 原始表达：

> “REWORK，产品需求设计按照长远发展规划，不是只局限于眼前”

影响：

- 当前 Human Joint Gate 结论为 `REWORK`；
- Product Requirements 的定义域必须从“Slice 0 当前可做什么”提升为“HyAgent 长期目标产品必须成为什么”；
- `Priority / Requirement Truth` 与 `Release / Slice Sequencing` 必须分离；
- Slice 0/1/2/3 只能描述实现顺序、验证顺序和阶段性最小兑现，不得反向削弱长期 Requirement；
- Local、Team、Enterprise、Professional Capability、Multi-project、Distributed Execution、Organization Governance、Ecosystem/Integration 等长期产品责任必须在 Product Requirements 层有明确位置，即使当前阶段不实现；
- Product Design 必须同时表达 Target Product Model 与 staged realization，不能把 Slice 0 的 UI/能力边界误写成产品终态；
- Internal Architecture 继续 HOLD，直到长周期 Requirements / Product Design 完成新的 ADS Review 和 Human Gate。

### RE-HUM-010 — 开发与沟通中的纠偏必须反哺 ADS 与 HyAgent

Human 原始表达：

> “从本次的沟通校对来看，ADS后续如何避免在和用户沟通时出现这样的问题，HyAgent如何避免出现这样的问题，这个是需要你根据本产品的开发逐步进化的，要反哺HyAgent”

影响：

- 本次 `RE-HUM-009` 不能只作为一次文档返工结束；必须抽象成可复用的 Failure Signature / Guard / Experience Candidate；
- ADS 需要建立 Human communication alignment / horizon guard，避免把“当前 Slice / 当前实现”误当成“长期目标产品”；
- HyAgent 产品需要具备从真实 Goal、Human Correction、REWORK、Failure/Success、Evidence 中形成 Learning Candidate，并经过 replay/validation 后反哺治理、Skill、Pattern、Failure Signature、Requirement/Design 方法的能力；
- 单次失败只能形成 Candidate，不能因为一次纠偏就自动晋升为全局 Accepted 规则；
- 学习必须有作用域：Project-specific / Domain / Governance / Product-wide，避免把局部经验错误泛化；
- HyAgent 自身开发必须作为长期 dogfooding/self-hosting 输入，持续检验并进化 HyAgent 的产品模型和 ADS 治理方式；
- 后续 Product Requirements / Product Design 必须把“从开发实践中受控进化”作为长期产品能力，而不是仅作为研发团队内部习惯。

### RE-HUM-011 — “继续”必须沿 Requirements / Product Design 主线推进

Human 原始表达：

> “继续是让你回归HyAgent需求分析与产品设计主线的”

影响：

- GitHub Actions、validator、Runner、Promotion 等属于支撑 Gate 的验证/治理工作流，不得因为出现阻塞而取代 HyAgent 需求分析与产品设计成为主线；
- 在不存在真正 Human Decision 的情况下，Owner 应继续深化长期 Product Requirements、用户态产品模型、用户旅程、关键工作面、异常/恢复路径、角色协作与长期产品边界；
- Machine Validation 可以阻塞某个 Gate 的最终 PASS，但不能自动冻结仍可继续的 Requirement/Product Design Discovery 与 REWORK；
- 后续“继续”默认解释为：沿当前最高优先级产品主线连续推进，支撑性基础设施问题独立跟踪，不把 Human 拉去充当基础设施排障调度者；
- Product Learning 必须吸收本次偏航：除了防止 Horizon Collapse，还应防止“Support Work / Gate Blocker 抢占 Product Mainline”的执行偏航；
- 当前主线重新明确为：`Requirement Evidence → Requirements Analysis → Target Product Requirements → Target Product Design → Human Product Gate`；Architecture/Technology 仍保持 HOLD。

补充校正：Human 本轮再次明确“继续”的语义不是继续处理 GitHub Actions / Runner，而是**回归 HyAgent 需求分析与产品设计主线本身**。因此后续 Owner 在主线仍有合法 Product Discovery / Design Work 时，不得把 support blocker 解释为“当前唯一下一步”。

---

## Accepted Project / Decision Evidence

### RE-DEC-001 — Product Design V1 Human Gate

来源：GitHub Issue #30 / merge commit `1a89a4b49c73e98e7984920c9ae3a957af757e83`。

已 Accepted 的核心包括：

- Goal-first；
- Human / Owner / Executor；
- Human 不做普通调度；
- Design Baseline；
- Goal / Task / Execution 分离；
- Validation / Evidence / Review / REWORK；
- Engineering Acceptance / Human Product Acceptance；
- Owner Continuity；
- Domain × Scenario × Project × Task；
- real-use-driven vertical slice；
- Provider-neutral。

### RE-ADS-001 — ADS 已验证治理语义

来源：`docs/product/ads-heritage-and-hyagent-absorption.md` 及关联 ADS Self-Hosting/Governance facts。

可作为 Requirement provenance 的稳定治理语义包括：

- Authority != Capability；
- Goal != Task != Execution；
- Result != Acceptance；
- Machine PASS != Semantic PASS；
- Executor self-report != Evidence；
- PASS / REWORK / HUMAN_DECISION；
- Accepted / Candidate / Superseded；
- exact provenance；
- fail-closed；
- Provider-neutral；
- Knowledge/Skill/Experience lifecycle。

---

## Owner-derived Evidence

Owner-derived evidence 只代表经过综合分析得到的 Candidate，不拥有 Human Authority。

### RE-OWN-001 — Desktop 用户角色与 JTBD 综合

来自 Product Design V2、Desktop Usage Reference Cases、Huayan Feature 和 HyRemoteView Diagnosis 等综合设计。

### RE-OWN-002 — Desktop Local 产品边界综合

包括 Local no-central-server、background continuity、workspace recovery、native engineering workbench、restricted-egress 等目标产品假设。受 `RE-HUM-009` 影响：这些内容不能只按 Slice 0 是否需要判断，必须重新放入长期产品模型判断其终态价值。

### RE-OWN-003 — Team / Enterprise 演进综合

包括 shared semantic、remote executor、organization policy、audit、identity、HA 等。受 `RE-HUM-009` 影响：不得再因为“非 Slice 0”而降低其作为长期产品需求的完整性；实现优先级与产品需求重要性必须分开表达。

### RE-OWN-004 — Professional Capability 扩展综合

包括 Failure Signature、Capability Maintenance、Experience Promotion 等。受 `RE-HUM-009` 影响：长期领域解决方案能力必须进入 Target Product Requirements，而不是被放在 P1/P2 后置区后失去产品终态约束力。

### RE-OWN-005 — Role Journey Review V1

来源：`docs/product/role-journey-review-v1.md`。

通过产品负责人、技术/架构负责人、一线工程师、Capability Maintainer、Reviewer/Approver、Organization Admin 六类角色，发现 Resume/Change Digest、Goal Intake synthesis-first、Design Impact Lens、Human Takeover Work Package、Capability Promotion Queue、Authority-aware Review Package、Fact Visibility/Ownership、Policy Explainability 八类长期产品细化项。

这些是 Owner-derived Candidate，不拥有 Human Accepted Authority；其价值必须继续通过真实 Project/Goal replay 验证后再收敛为稳定 Requirement/Product Design。

---

## Evidence 规则

1. Evidence 不是 Requirement；
2. Human correction 优先于 Owner inference；
3. 新 Evidence 若推翻旧 Evidence，必须显式 supersede；
4. Requirement 必须引用稳定 `RE-*` provenance；
5. Product Requirement 是否属于当前 Release，与它是否属于长期目标产品，是两个独立维度；
6. 宣传片、Architecture Draft、Implementation convenience 不得反向创造 Requirement；
7. Human Correction / REWORK 需要进入 Product Learning Loop，不能只修当前 Artifact；
8. 单次纠偏只产生 Candidate Guard/Pattern/Failure Signature，必须经过 replay/validation 才能推广为 Accepted 经验；
9. Gate blocker / support work 不能自动获得 Product Mainline Authority；阻塞验证不等于阻塞仍可继续的产品分析与设计。