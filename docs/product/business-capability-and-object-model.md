# HyAgent 长期产品能力与对象模型 V2

> 状态：**SUPPORTING PRODUCT MODEL / V3 DOWNSTREAM CANDIDATE**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Parent：#84  
> Authority：本文整理产品能力域和稳定对象边界，不决定软件模块、服务拆分、数据库表、API、消息协议，也不拥有独立修改长期主基线的 Authority。

---

## 1. 设计原则

HyAgent 的产品能力服务同一条长期价值闭环：

`Human Intent → Current Understanding → Design → Engineering → Validation / Evidence → Review / REWORK → Decision（必要时）→ Delivery → Human Acceptance → Learning`

能力域按**用户责任和产品价值**划分，不按未来代码目录划分。

必须避免两个常见错误：

1. 把 ADS/执行内部对象直接提升成普通用户的产品模块；
2. 把当前 Slice / 当前实现范围写成长期 Capability Model。

---

## 2. 长期产品能力域

### 2.1 Desktop Workspace & Human Attention

负责把长期产品能力组织成专业桌面工作台。

核心能力：

- Home / Human Attention Center；
- Project / Goal navigation；
- role/responsibility-aware projection；
- Goal Operating View；
- Context / Assistant；
- Engineering Panel；
- multi-window / multi-monitor；
- command / keyboard / deep link；
- notifications；
- workspace restore；
- meaningful change summary；
- Human interruption explainability。

它解决“用户每天怎样工作”，不是“Agent 怎样运行”。

### 2.2 Project Intelligence

负责长期 Project Facts 和工程环境理解。

核心能力：

- Project identity / product scope；
- repositories / assets；
- docs / ADR / accepted design；
- build / test / CI；
- runtime / device / deployment；
- provider bindings；
- security / policy / egress；
- Domain / Capability；
- known risks / failures；
- freshness / provenance / visibility；
- onboarding / import / migration；
- local/shared/private/external fact boundary。

### 2.3 Goal Stewardship

负责让 Human 从真实目标开始，并持续对完整结果负责。

核心能力：

- Goal capture；
- original intent / correction；
- Current Understanding；
- target user / scenario；
- scope / non-goals；
- acceptance；
- risk；
- Plan & Progress；
- Goal Type-aware projection；
- dependency / Program relation；
- long-running continuity；
- Delivery readiness。

### 2.4 Requirement & Product Design

负责“到底要做成什么、为什么这样设计”。

核心能力：

- Requirement Evidence；
- requirement synthesis；
- Current / Desired State；
- scenario / rule / boundary；
- Design Baseline；
- diagram / document / prototype 等同源 representation；
- Impact Reconciliation；
- assumption / unknown；
- design version / supersession；
- acceptance definition；
- design semantic review。

### 2.5 Owner Capability & Orchestration

Owner 是产品能力，不是 Agent Persona。

核心能力：

- fresh-read；
- requirement/design synthesis；
- professional capability composition；
- engineering solution；
- work breakdown；
- executor selection；
- coordination；
- blocker classification；
- Review / REWORK；
- Decision escalation；
- engineering acceptance；
- Delivery synthesis；
- owner continuity / handoff。

Orchestration 表示“持续组织工程责任”，不预设某种 workflow engine。

### 2.6 Engineering Execution

负责真实工程落地。

核心能力：

- Work / Task Contract；
- Execution / Action；
- executor identity / capability；
- source / document / runtime / device / provider target；
- workspace / environment；
- change；
- build / test / logs / diff；
- device / runtime / deploy；
- retry / recovery；
- human takeover；
- local / remote execution；
- mutation isolation。

### 2.7 Validation / Evidence / Review

负责回答“有没有真的做成”。

核心能力：

- Validation Plan / Run；
- multiple validation types；
- Evidence capture；
- provenance / freshness / identity；
- Result vs Acceptance separation；
- Owner Review；
- PASS / REWORK / HUMAN_DECISION；
- Engineering Acceptance；
- remaining risk；
- partial validation blocker。

### 2.8 Decision & Authority

负责真正需要明确 Authority 的取舍。

核心能力：

- decision question；
- options / impact；
- why now / why Human；
- Owner Recommendation；
- evidence / preview；
- authority；
- defer consequence；
- supersession / revisit；
- organization / security / compliance approval extension。

### 2.9 Delivery & Human Product Acceptance

负责把完整 Goal 返回真实产品结果。

核心能力：

- Product / Runtime / Device / Preview；
- Goal / Design comparison；
- completed scenarios；
- known limitations；
- evidence summary；
- Engineering Acceptance；
- Human Product Acceptance；
- reject classification；
- release/deployment relation。

Delivery 不等于 Artifact，也不等于 Merge。

### 2.10 Professional Capability

负责从通用智能工程平台发展成专业解决方案平台。

核心能力：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Guard；
- applicable scope；
- version / compatibility；
- capability package；
- private capability；
- distribution boundary。

### 2.11 Product Learning & Experience

负责把真实工程实践转化为受治理能力。

核心能力：

- Human Correction / Failure / Success learning trigger；
- Failure Attribution；
- Learning Candidate；
- PROJECT / SCENARIO / DOMAIN / PRODUCT / GOVERNANCE / ORGANIZATION scope；
- counterexample；
- replay / validation；
- promotion / rejection / deprecation；
- Experience reuse；
- self-hosting / dogfooding；
- alignment guards。

Learning 不等于 Memory，单次事件不自动变成全局规则。

### 2.12 Collaboration / Team / Enterprise

负责从 Local 连续扩展到 Team / Enterprise，而不重写核心 Goal 心智。

核心能力：

- shared Project / Goal / Design / Decision / Delivery；
- handoff / review / approval；
- shared/local/private/external fact visibility；
- identity；
- organization hierarchy；
- policy；
- audit / retention；
- remote executor；
- private model / capability；
- compliance extension；
- portfolio / program governance。

### 2.13 Provider / Model / Tool Ecosystem

核心能力：

- VCS / GitHub / GitLab；
- model provider / local model；
- CI / artifact；
- IDE / editor；
- issue system；
- build/test toolchain；
- device / deployment；
- observability / knowledge source；
- integration API / automation；
- custom provider/tool boundary。

稳定原则：

`External Capability != HyAgent Authority`

`External Object != HyAgent Product Object`

### 2.14 Reliability / Continuity / Portability

核心能力：

- Owner continuity；
- background work；
- crash/restart recovery；
- offline / degraded；
- partial degradation explanation；
- stale fact / reauthorization / revalidation；
- backup / restore / DR；
- export / migration；
- schema / version compatibility；
- provider/model rebinding。

---

## 3. 长期核心产品对象

Canonical Product Design 当前至少稳定以下对象：

- Organization；
- User / Principal；
- Project；
- Portfolio；
- Program；
- Goal；
- Requirement Evidence；
- Product Requirement；
- Design Baseline；
- Decision；
- Work / Task；
- Execution / Action；
- Change；
- Validation；
- Evidence；
- Review；
- Engineering Acceptance；
- Delivery；
- Human Product Acceptance；
- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Guard；
- Experience；
- Learning Candidate；
- Project Profile；
- Policy；
- Provider Binding；
- Executor Capability。

以下是 **projection / planning / representation**，不自动新增 canonical product object：

- Home card；
- Plan & Progress；
- Dashboard；
- Timeline；
- Workspace Tab；
- current Slice / Release realization view；
- Agent chat thread；
- Provider PR / CI page。

---

## 4. 关键对象边界

必须保持：

- Project ≠ Repository；
- Goal ≠ Program；
- Goal ≠ Task ≠ Execution；
- Requirement Evidence ≠ Product Requirement；
- Design ≠ Decision；
- Execution ≠ Executor；
- Change ≠ Provider Change Request；
- Validation ≠ Evidence；
- Evidence ≠ Agent self-report；
- Result ≠ Acceptance；
- Review ≠ Acceptance；
- Engineering Acceptance ≠ Human Product Acceptance；
- Delivery ≠ Artifact；
- Merge ≠ Goal Completed；
- Capability ≠ Authority；
- Domain ≠ Agent Role；
- Skill ≠ Prompt；
- Experience ≠ Chat History；
- Learning ≠ Memory；
- Human Correction ≠ Accepted Global Rule；
- Product Progress ≠ Task Completion Percentage；
- Support Blocker ≠ Goal Blocker。

这些边界直接防止系统把“实现动作成功”误判成“产品目标完成”。

---

## 5. 主要对象关系

| 上层对象 | 下层 / 关联对象 | 关系 |
| --- | --- | --- |
| Organization | Project / Policy / Capability | 组织提供治理与共享边界 |
| Portfolio | Project / Program | 聚合，不吞掉 Project/Goal lifecycle |
| Project | Goal | Project 持续承载多个 Goal |
| Program | Goal | 组合相关 Goal，但每个 Goal 独立负责与验收 |
| Goal | Requirement Evidence / Design / Decision / Work / Delivery | Goal 聚合完整产品责任 |
| Goal | Work / Task | 一个 Goal 由一个或多个可执行 Work 支撑 |
| Work / Task | Execution | 一个 Work 可有多次执行尝试 |
| Execution | Change / Validation / Evidence | 执行产生真实变化与观察 |
| Validation | Evidence | Validation 产生或引用可追溯事实 |
| Goal / Work | Review | Owner/Reviewer 对结果做语义判断 |
| Goal | Engineering Acceptance / Human Acceptance | 两层验收分离 |
| Domain / Scenario | Skill / Pattern / Recipe / Failure Signature | 专业能力组织 |
| Goal / Execution | Learning Candidate | 真实实践可形成候选经验 |
| Learning Candidate | Experience / Guard / Pattern 等 | 经 scope/replay/review 后 Promotion |

---

## 6. Goal Type 与 Capability 的关系

Goal Type 影响默认产品 projection，不改变核心对象模型。

| Goal Type | 默认关注面 |
| --- | --- |
| Feature | User Scenario / Interaction / Compatibility / Acceptance |
| Diagnosis | Symptom / Hypothesis / Experiment / Root Cause / Regression |
| Refactor | Behavior Preservation / Boundary / Regression Evidence |
| Migration / Upgrade | Current/Target State / Compatibility / Migration / Rollback |
| Release / Deployment | Candidate / Readiness / Rollout / Rollback / Verification |
| Requirements / Product Design | Evidence / Understanding / Target Product / Design / Semantic Review |

Domain / Scenario Capability 可以增强这些默认 projection，但不创建另一套 Goal lifecycle。

---

## 7. Domain × Scenario × Project × Work

四个维度共同决定当前工程工作需要什么专业能力：

| 维度 | 回答的问题 |
| --- | --- |
| Domain | 需要哪些长期专业知识 |
| Scenario | 当前属于什么具体工程情境 |
| Project | 本项目有哪些事实、规则和安全边界 |
| Work | 当前最小充分上下文、Skill、Tool、Validation 是什么 |

Owner 首先消费完整组合能力；Executor 只得到当前 Work 的最小充分上下文。

---

## 8. Realization / Slice 的正确位置

Slice / Release 仍然有价值，但属于 **Realization Profile / Roadmap**。

它回答：

- 当前阶段哪些长期 Requirement 达到 NONE / MINIMUM / USABLE / REPEATABLE / SCALE-READY / COMPLETE；
- 当前阶段用哪些真实场景验证；
- 什么事实决定下一阶段。

它不能：

- 删除长期 Target Requirement；
- 成为 Project identity；
- 成为普通用户所有工作的顶层对象；
- 因当前不实现而宣布长期产品“不需要”。

---

## 9. Capability Model Review

本 V2 对旧 Business Design Draft 的主要修正：

1. 主闭环加入 Current Understanding / Design / Delivery / Learning，而不以 Task/Execution 为中心；
2. Slice 从长期核心业务对象降回 Realization/Planning 语义；
3. 增加 Human Attention / Goal Operating View / Goal Type-aware Projection；
4. 增加 Decision / Delivery 独立能力域；
5. Product Learning 与 Memory 分离；
6. Team/Enterprise、Ecosystem、Reliability/Portability 进入长期完整 Capability Model；
7. Support blocker 不再拥有 Product Mainline Authority。

当前：

`CAPABILITY COVERAGE = PASS CANDIDATE`

`CORE OBJECT COHERENCE = PASS CANDIDATE`

`NEW HUMAN DECISION = NOT REQUIRED`

下一步继续检查 Product Design Supporting Documents 的旧 Authority / Slice-centric / Task-centric 表达，并回收稳定细节。