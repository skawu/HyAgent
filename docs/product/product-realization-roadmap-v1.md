# HyAgent Product Realization Roadmap V1

> 状态：**CANDIDATE / REWORK INPUT**  
> 上游：`hyagent-product-requirements-v2.md`  
> 原则：Roadmap 只决定兑现顺序与成熟度，不拥有修改长期 Product Requirement 的 Authority。

---

## 1. 为什么单独建立 Roadmap

Product Requirements 回答“最终产品必须是什么”。

Roadmap 回答“我们怎样从简单到复杂，把最终产品逐步做出来”。

两者必须分离：

`Target Requirement Truth != Current Release Scope`

因此一个长期 Requirement 即使在当前 Slice 不实现，也仍然可以是 CORE / STRATEGIC Requirement；当前 Slice 只是将其标记为 `NONE / MINIMUM / USABLE / REPEATABLE / SCALE-READY / COMPLETE` 的某一种成熟度。

---

## 2. 成熟度模型

每个 Target Requirement 在某个 Slice 可处于：

- `NONE`：尚不提供；
- `MINIMUM`：只实现未来兼容所需的最小语义/边界；
- `USABLE`：用户可真实使用，形成完整场景；
- `REPEATABLE`：在多个真实 Goal/Project 中重复成立；
- `SCALE-READY`：已经验证团队/规模化边界；
- `COMPLETE`：达到当前长期目标定义的完整产品行为。

`NONE` 不表示 Requirement 不存在。

---

## 3. Slice 0 — 单项目真实闭环

目标不是“做一个 Demo”，而是验证 HyAgent 最核心产品假设：

> 一个 Human 在一个真实 Project 中，可以从 Goal 开始，HyAgent 持续承担 Owner responsibility，完成 Design → Engineering → Evidence → Review/REWORK → Delivery → Human Acceptance，并从真实纠偏/失败中形成受治理的 Learning Candidate。

### 必须达到 USABLE

- Desktop-first 正式入口；
- Project；
- Goal；
- Requirement Evidence / Current Understanding；
- Design Baseline；
- Owner Capability / Continuity；
- 一个真实 Engineering Workbench 路径；
- Work / Execution；
- Validation / Evidence；
- Review / REWORK；
- Human Decision；
- Delivery / Human Acceptance；
- Human Correction durable capture + 当前 Goal Impact Reconciliation；
- Local-sensitive / Authority / Provenance 基础；
- Crash/Restart 后正式 facts 可恢复。

### 只需 MINIMUM

- Professional Capability：能选择/使用少量内置 Skill/Recipe，但不要求完整生态；
- Project Onboarding：能够真实接入一个项目，但不要求覆盖所有 Provider；
- Background Runtime：支持真实长期任务，但不要求分布式调度；
- Provider Binding：至少一个真实 VCS/CI/Tool 路径；
- Product Learning：能够从 Correction/Failure/Success 提出 Project-level Learning Candidate，并明确 Candidate 不自动 Promotion；
- Human Intent Alignment Guard：在高影响 Requirement/Product Gate 至少能够区分 Target Product 与 Current Task/Realization，阻止明显 Horizon Collapse，同时不把 bounded task 强行扩成长期重构。

### 可以 NONE

- Enterprise HA；
- multi-tenant；
- remote distributed worker pool；
- public marketplace；
- organization-wide analytics；
- cross-region；
- full portfolio management。

---

## 4. Slice 1 — 多 Goal / 多 Executor / 团队最小协作

目标：验证 HyAgent 不只适合一个人一次 Goal，同时让 Product Learning 从“能提出 Candidate”发展到 Project 内可重复治理。

达到 USABLE：

- 同 Project 多 Goal；
- Goal dependency；
- 多 Executor；
- Human Engineer handoff；
- parallel non-conflicting work；
- shared Decision / Review / Delivery；
- Team shared facts；
- basic identity / project permissions；
- remote executor 最小路径；
- multi-window/multi-monitor desktop productivity；
- basic portfolio view；
- Project 内 Learning Candidate Queue；
- Project 内 Replay / Counterexample Review；
- Owner Gate Alignment Guard 可重复执行；
- Human/Team Review 后的 scoped Promotion 最小路径。

保持 MINIMUM：

- organization policy；
- audit / retention；
- remote execution scheduling；
- capability package versioning；
- cross-project learning distribution。

---

## 5. Slice 2 — 专业能力与跨项目复用

目标：验证 HyAgent 真正成为“领域解决方案平台”，而不是单项目工程 Agent；同时验证经验可以跨 Project 复用而不错误泛化。

达到 USABLE：

- Domain / Scenario；
- Skill / Pattern / Validation Recipe；
- Failure Signature；
- Experience Candidate / Promotion；
- Guard / Pattern scoped reuse；
- Cross-project Learning Replay / Counterexample；
- PROJECT / SCENARIO / DOMAIN / PRODUCT / GOVERNANCE scope 区分；
- Capability version / compatibility；
- Cross-project Knowledge；
- Project Template / Profile；
- 多 Project Portfolio；
- organization private capability；
- context/capability selection；
- cross-project replay / validation。

---

## 6. Slice 3 — Organization / Enterprise

目标：让 HyAgent 成为组织级软件工程基础设施，而不改变普通用户的 Desktop/Goal 心智；Learning 从跨项目复用发展到受组织策略治理。

达到 USABLE：

- enterprise identity；
- organization/project policy；
- audit / retention；
- isolated/private model access；
- shared / remote executors；
- centralized service where needed；
- backup / disaster recovery；
- organization capability distribution；
- portfolio / program / release governance；
- enterprise provider integration；
- hybrid/local-only project policy；
- Organization-level Learning Promotion Policy；
- organization private Failure Signature / Guard / Pattern / Experience；
- learning asset audit / retirement / supersession / compatibility。

---

## 7. Slice 4+ — Ecosystem / Scale

根据真实使用再推进：

- stable public integration API；
- Custom Provider/Tool SDK；
- Capability distribution / marketplace-ready；
- advanced automation / event-driven engineering；
- large-scale remote execution；
- organization analytics；
- compliance extensions；
- cross-organization capability sharing（若未来有价值）。

这些能力必须建立在已经验证的 Goal / Authority / Evidence / Acceptance / Learning Promotion 语义上，不能为了生态扩展重写 Core。

---

## 8. Roadmap Gate

每个 Slice 进入实现前分别检查：

- `Usable`：Human 能实际完成目标；
- `Repeatable`：第二次不是重新手工拼；
- `Observable`：能知道正在发生什么；
- `Verifiable`：有真实 Evidence；
- `Bounded`：Authority / scope 清楚；
- `Learned`：Correction / Success / Failure 能形成 scoped Learning Candidate，验证后才 Promotion；
- `Forward-compatible`：没有为了当前方便破坏已 Accepted Target Requirement；
- `Alignment-safe`：既没有 Current Slice 污染 Target Product，也没有把长期考虑错误扩张到明确 bounded task。

最后两条是 `RE-HUM-009 / RE-HUM-010` 之后的硬规则。
