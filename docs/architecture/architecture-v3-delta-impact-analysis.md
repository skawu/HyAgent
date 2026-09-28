# HyAgent Architecture V3 — 增量影响分析

> 状态：ARCHITECTURE DELTA ANALYSIS COMPLETE  
> 上游：Accepted Requirements V4 / Product Design V5  
> 基线：Accepted Internal Architecture V2  
> 原则：不因 13 条新增产品需求推翻已通过 Human Architecture Gate 的 V2；逐条判断 KEEP / EXTEND / NEW RESPONSIBILITY / CONFLICT。

## 1. 结论摘要

13 条新增需求中：

- **直接由 V2 现有架构语义承接，仅需显式化：3 条**；
- **需要扩展既有责任域 / 事实模型 / 运行契约：10 条**；
- **需要新增第十个顶层责任域：0 条**；
- **与 V2 架构冲突：0 条**；
- **要求反向修改已接受产品基线：0 条**。

因此正确路线是：

> **保留 V2 的九责任域和两个运行平面，形成 Architecture V3 作为完整当前架构；增量重点落在 Goal Stewardship、Governance Kernel、Semantic Fact、Execution Runtime、Capability 与 Provider Boundary。**

## 2. 逐条影响

| 新需求 | V2 承接基础 | 影响 | V3 处理 |
|---|---|---|---|
| TPR-CORE-007 要求执行闭环 | A2/A3/A7/A9；Governance Kernel 已有 Authority/Evidence/Completion Integrity | EXTEND | 增加 Requirement Realization Contract：Requirement → Enforcement/Review → Evidence → Acceptance |
| TPR-CORE-008 关联不等于责任 | Canonical Facts 已区分 ownership / storage / projection；Trust 已区分 principal/responsibility | EXTEND | 增加 Relationship/Responsibility Facts，禁止从调用/部署位置推导 ownership/lifecycle/resource responsibility |
| TPR-FORM-005 Desktop 运行与资源边界 | A6 Execution；Local deployment；Desktop logical boundary | EXTEND | A6 增加 Host Runtime & Resource Supervision；安装/升级属于产品运行边界，资源归因区分 HyAgent / external runtime/tool |
| TPR-REQ-007 校正 Human 瑕疵 | Evidence / Analysis / Current Truth 分离 | KEEP+EXPLICIT | correction 作为 Analysis/Normalization，不覆盖 Raw Evidence；实质变化继续走 Authority |
| TPR-GOAL-006 目标合同 | Goal / Product Outcome / Work 已存在 | EXTEND | Goal Truth 增加 Goal Contract：scope/out-of-scope/invariants/required evidence/acceptance/stop/blocking/escalation |
| TPR-GOAL-007 动作准入 | Work Admission + Action Intent != Authorized Action 已存在 | EXTEND | Admission 增加 goal-contribution / evidence-contribution / scope-change 判断；非当前目标工作进入 Deferred Work Pool |
| TPR-GOAL-008 阻塞收缩与自动重规划 | Retry/Replan/REWORK/Degraded mode 已存在 | EXTEND | 增加 Blocking Boundary + Allowed Work Set；关键证据被阻塞时收缩动作空间并触发 replan |
| TPR-AGENT-005 提议 != 授权 | Intent != Authorized Action；Authority != Capability | KEEP | 作为架构不变量正式写入 V3 Gate |
| TPR-PROG-007 比较范围/证据/结果/阻塞 | Product progress/alignment/evidence 已分离 | EXTEND | A3 增加 Goal Drift Assessment，持续比较四类 delta |
| TPR-PROG-008 偏航纠正与恢复 | Replan/REWORK/fail-closed 已有 | EXTEND | 增加 Drift Guard：freeze expansion → re-evaluate contract → replan → resume；仅 Authority 缺失才 Human escalation |
| TPR-MODEL-005 外部模型运行时边界 | Provider abstraction + Trust Zone 已存在 | KEEP+EXPLICIT | Provider Binding 明确 service ownership / lifecycle / resource accounting；接口接入不转移责任 |
| TPR-CAP-007 方案形成纪律 | Capability Selection + current_solution_ref 已有，但未形成正式方案生命周期 | EXTEND | 增加 Engineering Solution Candidate / Evaluation / Accepted Solution；技术选型只能基于已形成的约束与候选方案比较 |
| TPR-CAP-008 用户反馈驱动演进 | Evidence → Analysis → Candidate → Accepted / Experience lifecycle 已有 | EXTEND | User Feedback 作为 Evidence；触发 Product/Engineering Impact Reconciliation，不直接改写 current truth |

## 3. 顶层架构是否需要重分域

不需要。

V2 九责任域仍然稳定：

- A1 Product Experience & Projection；
- A2 Semantic Fact & Product Model；
- A3 Goal Stewardship & ADS Governance；
- A4 Development Capability；
- A5 Model / Context / Provider Abstraction；
- A6 Execution & Integration；
- A7 Evidence / Acceptance / Learning；
- A8 Collaboration & Enterprise Governance；
- A9 Trust / Authority / Policy。

新增需求主要是“让既有责任更严格可执行”，不是出现新的产品子系统。

## 4. 必须新增的一等架构语义

V3 增加以下一等语义，但不预设数据库 Schema：

1. **Goal Contract**：持续执行的稳定锚点；
2. **Requirement Realization Contract**：把 P0 要求连接到执行与验证；
3. **Relationship / Responsibility Fact**：把关联、依赖、运行位置、所有权、生命周期责任、资源责任分开；
4. **Blocking Boundary / Allowed Work Set**：阻塞时限制仍可执行的工作；
5. **Goal Drift Assessment**：比较 scope/evidence/outcome/blocker delta；
6. **Deferred Work Candidate**：有价值但不属于当前目标的发现；
7. **Engineering Solution Candidate / Evaluation**：技术选型前的方案形成与比较；
8. **Resource Attribution**：区分 HyAgent Desktop、外部模型运行时、外部工具、用户服务的资源责任。

## 5. 现有 V2 哪些内容继续原样成立

以下 V2 核心判断无需修改：

- Desktop-first；
- Delivery / Execution Plane 与 Collaboration / Governance Plane；
- Canonical 不等于中央数据库；
- 九责任域；
- Workspace → Product → Goal → Engineering Work；
- Human 面向 HyAgent；
- Goal Stewardship 不绑定 Agent / Model / Session；
- ADS Governance 主干；
- Work / Action / Execution 分离；
- Intent != Authorized Action；
- Result != Acceptance；
- Authority != Capability；
- Team Server 不默认成为 Coding Agent farm；
- Provider-neutral；
- Evidence-based acceptance；
- Local sensitive payload 可留本地；
- Technology Selection 后置。

## 6. 需要特别防止的错误实现

### 6.1 把“目标守护”实现成新的大模型提示词
错误。目标守护必须同时由 durable Goal Contract、deterministic admission/guard、semantic Owner Review 和 Evidence 支撑。

### 6.2 把“连续比较”实现成单一进度百分比
错误。Scope、Evidence、Outcome、Blocker 是不同事实维度。

### 6.3 把“关联不等于责任”只写在文档里
错误。责任必须是可解析事实，未知责任保持 unknown。

### 6.4 把 Desktop 资源预算包含外部本地大模型
错误。必须分别归因；只有明确产品责任转移时才合并。

### 6.5 为了满足工程方案纪律现在就选择框架
错误。本阶段只稳定 Solution Formation Contract，具体框架继续 HOLD。

## 7. 架构推进判断

当前未发现需要 Human Architecture Decision 的 A/B 冲突。所有新增要求都可以在不改变 V2 顶层架构方向的前提下协调。

因此允许继续形成完整 `hyagent-internal-architecture-v3.md`、94 条需求追踪和增量 Reference Cases，然后再提交 Human Architecture Gate。
