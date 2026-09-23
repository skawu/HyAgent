# ADS Core 与 HyAgent 产品对象语义映射

> 状态：P0 产品设计一致性 Review  
> 上位主设计：[`HyAgent 产品设计文档 V1`](hyagent-product-design-v1.md)  
> 目的：检查 HyAgent 新增的需求理解、负责人能力、Delivery、Workspace 等产品能力是否破坏 ADS 已验证的工程治理边界，并明确哪些对象属于 ADS Core，哪些属于 HyAgent 上层产品能力。

## 1. 结论

当前产品设计与 ADS 已验证治理语义可以兼容，但必须保持一个清晰边界：

> **HyAgent 负责“理解正确的事情、设计正确的产品、组织专业能力和形成 Human 可验收结果”；ADS Core 负责“动作是否被允许、工程事实是否可信、执行是否有界、Evidence 是否可追溯、Review / Acceptance Authority 是否正确”。**

不能因为 HyAgent 产品体验需要更简单，就重新把 Goal、Task、Execution、Review、Acceptance 混成一个状态机；也不能因为 ADS 强调治理，就让 Human 暴露在底层 Claim、Lease、Packet、Provider 字段中。

## 2. 对象映射

| HyAgent 产品对象 | 主要责任层 | ADS Core 关系 | 继承 / 新增判断 | 必须保持的边界 |
| --- | --- | --- | --- | --- |
| Project | HyAgent + ADS | Project identity / Profile / Provider binding | 继承并扩展 | Project 不等于单一 Repository |
| Product Slice | HyAgent | Stage / Slice governance 输入 | HyAgent 产品层吸收 ADS vertical slice | Slice 不是 Sprint，也不是技术模块完成率 |
| Goal | HyAgent 主对象，ADS 治理 | WorkItem / outcome identity 的上位产品表达 | 语义延伸 | Goal 是 Human 最终验收对象，不等于 Task |
| Requirement Evidence | HyAgent | Provenance / durable fact 原则 | 新增产品对象 | Human 明确事实、Owner 推断、假设必须可区分 |
| Design Baseline | HyAgent | Version / provenance / supersession 原则 | 新增产品对象 | 当前有效设计不能只存在 Chat；变化可追溯 |
| Decision | HyAgent + ADS | Authority / accepted decision fact | 继承并产品化 | 普通不确定不等于 Human Decision |
| Task | ADS 治理 + HyAgent 组织 | Atomic Task / Work Contract | 直接继承 | Task 是执行单元，不是 Goal 完成状态 |
| Execution | ADS Core | Execution instance / Assignment / bounded execution | 直接继承 | 一个 Task 可有多次 Execution |
| Change | ADS Core / Provider | ChangeSet / ChangeRequest | 直接继承 | Change 不等于 Review，不等于 Acceptance |
| Validation | ADS Core / Tool | ValidationRun / machine validation | 直接继承 | Machine PASS 不等于 Semantic PASS |
| Evidence | ADS Core | Evidence + provenance | 直接继承 | Agent self-report 不能替代 Evidence |
| Review | HyAgent Owner + ADS Authority | Semantic Review / Review Authority | 直接继承并产品化 | Review 是判断，不等于 Acceptance |
| Delivery | HyAgent | 聚合 Goal 事实供 Human 验收 | 新增产品对象 | Delivery 不复制底层 canonical state，不等于 Artifact |
| Engineering Acceptance | Owner + ADS | Acceptance Authority / completion gate | 直接继承并上移到 Goal | 负责人通过不等于 Human 最终验收 |
| Human Product Acceptance | Human + ADS 记录 | Human Authority / final acceptance fact | HyAgent 新增产品层 | 必须保留 Human 最终价值判断权 |
| Domain | HyAgent | Knowledge namespace / applicability 输入 | 继承 ADS 长期方向 | Domain 不等于 Agent persona 或组织部门 |
| Scenario | HyAgent | Skill applicability / context | 继承并产品化 | Scenario 不是固定工作流 |
| Skill | HyAgent + ADS Knowledge | Skill identity / version / validation / provenance | 直接继承 | Skill 不等于 Prompt |
| Pattern | HyAgent + ADS Knowledge | Knowledge asset | 直接继承 | 需要适用范围和来源 |
| Validation Recipe | HyAgent + ADS Knowledge | Validation knowledge | 直接继承 | 说明怎样证明，不代替真实 ValidationRun |
| Failure Signature | HyAgent + ADS Knowledge | Failure knowledge / provenance | 直接继承 | 命中只形成诊断输入，不自动等于根因 |
| Experience | HyAgent + ADS Knowledge | LOCAL/CANDIDATE/ACCEPTED/DEPRECATED lifecycle | 直接继承 | 一次成功不能自动晋升 Accepted |
| Project Profile | ADS Core / HyAgent Project Intelligence | Project-specific contract | 直接继承并扩展 | 项目差异不污染 Generic Core |

## 3. Authority 与 Capability

当前产品设计继续完全继承 ADS 的关键原则：

`Authority != Capability`

含义包括：

- 模型能力更强，不自动拥有更高 Authority；
- 本地运行，不自动获得写权限；
- 能修改代码，不等于能改变 Goal、Scope 或 Human Acceptance；
- HyAgent 负责人能力强，不代表天然可以做生产发布、高风险数据删除或最终 Human Acceptance；
- Executor 能做某项操作，仍必须有当前 Goal / Task / Policy 授权。

HyAgent 负责人能力属于 Capability；Owner responsibility 和具体 Authority 必须由当前项目事实与 Goal 授权决定。

## 4. Goal / Task / Execution 三层不能合并

ADS Self-Hosting 已经验证：如果 Task、Execution 和完成状态混在一起，会产生 stale result、重复执行、错误 completion 和 Owner 责任缺失。

HyAgent 产品层进一步明确：

- Goal：Human 最终关心和验收的完整结果；
- Task：负责人拆分出的可执行工程单元；
- Execution：某个 Task 的一次实际执行尝试。

因此：

`Goal completed` 不能由 `Task count == closed` 推导；

`Task completed` 也不能由某一次 Execution 自报 PASS 自动推导。

## 5. Design Baseline 与 Execution Contract

Design Baseline 属于 HyAgent 上层；Execution Contract 属于 ADS 工程治理。

两者必须可追溯，但不能合并：

- Design Baseline 回答“当前产品 / Feature / 问题应该做成什么”；
- Execution Contract 回答“当前这个 Task 被授权具体做什么、怎么验证、何时停止”。

一个 Design Baseline 可以拆出多个 Task；一个 Task Contract 只引用当前相关的设计约束，不能复制整份产品设计作为 Prompt。

Design Baseline 更新后，需要判断哪些尚未完成的 Task Contract 受影响；不能静默继续执行 stale contract。

## 6. Delivery 与 ADS Result / Evidence

Delivery 是 HyAgent 产品层新增对象，目的是让 Human 不需要自己从 Task、PR、Build 和日志中拼接结果。

Delivery 不应成为第二套事实数据库。

它应该引用并组织：

- 当前 Goal；
- 当前 Design Baseline；
- 已接受 Review；
- 关键 Validation；
- Evidence；
- 当前限制；
- 可体验入口。

底层 Result / Evidence 仍由 ADS / Provider / Tool provenance 保证真实性；Delivery 只负责 Human-facing 综合。

## 7. Review 与两层 Acceptance

保持以下分层：

`Machine Validation -> Owner Semantic Review -> Engineering Acceptance -> Human Product Acceptance`

含义：

- Machine Validation：事实和自动化检查；
- Owner Review：完整工程语义和用户场景判断；
- Engineering Acceptance：负责人确认达到可交付条件；
- Human Product Acceptance：Human 判断是不是自己真正要的结果。

任何一层都不能被前一层自动替代。

## 8. Human Decision 与 ADS Gate

ADS 已经形成稳定顶层语义：

- PASS
- REWORK
- HUMAN_DECISION

HyAgent 产品层继续沿用。

Human-facing 不应暴露一大串内部 Gate 名称。内部可以有 Validation、Policy、Provenance、Compatibility 等 sub-gate，但对 Human 最终需要回答的仍是：

- 可以继续；
- 需要负责人 / Executor 返工；
- 现在确实需要 Human 决策。

`HOLD`、`PASS CANDIDATE` 等可以用于设计过程或内部 Review 状态，但不能无限扩展成产品顶层 lifecycle。

## 9. Accepted / Candidate / Superseded

这一点必须从 ADS 扩展到 HyAgent 全产品：

- Project Fact；
- Design Baseline；
- Decision；
- Skill；
- Pattern；
- Failure Signature；
- Experience；
- Architecture Decision。

都应能区分当前 Accepted、Candidate、Superseded 和过时事实。

尤其要求：

- Candidate 能力不能提前成为执行 Authority；
- 新 Baseline 生效时旧 Baseline 必须有明确 supersession 关系；
- Owner 高影响判断前需要 fresh-read 当前事实；
- Chat memory 不能高于当前正式事实。

## 10. Bounded Execution 与未来 Worker Acquisition

当前 accepted bounded Executor 与未来可能的 Worker Acquisition 不应形成两套 Core。

两者共享：

- Task identity；
- Execution Contract；
- Authority；
- Scope；
- Validation；
- Evidence；
- Result；
- Review；
- completion integrity。

差异只在任务如何被分配、领取和调度。

因此 HyAgent 产品设计不把“所有任务自动领取”写成默认能力，只把它作为后续 Execution Mode 候选。

## 11. Provider-neutral 与 Project Profile

HyAgent Workspace 可以展示 GitHub PR、GitLab MR、CI、设备和文件，但核心对象不能被任何 Provider 字段定义。

保持：

`HyAgent / ADS semantic -> Provider Binding -> Transport`

Project Profile 承载：

- 项目规则；
- Repository topology；
- Build / Test；
- Device；
- Provider；
- Security；
- Compatibility；
- Project-specific Domain / Skill；
- Authority policy。

这些差异不能进入 Generic ADS Core 成为全局默认。

## 12. 本轮一致性 Review 结论

P0 结论：**PASS**。

没有发现 HyAgent 最新产品设计与 ADS 已验证核心语义存在必须由 Human 决策的冲突。

已经确认的边界：

- Requirement Evidence / Design Baseline / Delivery / HyAgent Owner Capability 属于 HyAgent 上层新增产品能力；
- Task / Execution / Authority / Contract / Validation / Evidence / Review / Acceptance / provenance 等继续由 ADS 工程治理语义约束；
- Goal 是 Human-facing 上位交付对象，可以由 ADS WorkItem / Task 等更底层对象支撑，但不应被实现为单个 Task；
- Product Workspace 可以隐藏底层治理复杂度，但不能改变治理事实；
- 后续 Architecture Design 必须确保这些边界在技术实现中继续成立。
