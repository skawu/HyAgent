# HyAgent 技术架构 Reference Case Walkthroughs

> 状态：Architecture Design V1 / TARGET-FIRST VALIDATION  
> 依据：`target-first-architecture-charter.md`、`clean-sheet-responsibility-architecture.md`  
> 目的：不用“模块看起来完整”判断架构，而用真实软件工程场景检查责任、事实、执行、安全和演进边界是否成立。

---

## 1. 验证方法

每个案例都检查同一组问题：

- Human 输入怎样成为 Requirement Evidence；
- Goal Stewardship 怎样保持完整责任；
- Design Baseline 怎样形成和变化；
- Project Intelligence / Professional Capability 提供什么；
- Engineering Governance 控制什么，不控制什么；
- Execution Target 是什么；
- mutation 怎样隔离；
- Evidence 从哪里来；
- Review / REWORK / Decision 怎样发生；
- Delivery 怎样回到 Human；
- Agent / Model / Provider 切换后是否仍可恢复；
- 是否无意中依赖 ADS 历史 Worker / GitHub / long Prompt 机制。

如果案例只有在引入某个历史机制后才能成立，需要继续判断：是目标架构真的需要该机制，还是当前抽象还不够一般。

---

## 2. Case A：HyAgent 自身产品设计 Goal

### 2.1 场景

Human 持续描述 HyAgent 的产品定位、业务闭环、文档要求、ADS 关系、中文规范和“技术服务业务”等要求。

输入不是一次完整规格，而是跨多轮逐步补充。

### 2.2 架构路径

**Human Experience**

Human 只持续表达产品目标、纠正根本偏差并做 Product Design Gate。

**Requirement & Design**

每次输入先成为 Requirement Evidence，而不是直接追加到文档末尾。

Design Synthesis 维护 current Design Baseline，并做 Impact Reconciliation：

- “先业务后技术”影响设计阶段和 Gate；
- “最终成果落 GitHub”影响 canonical output；
- “中文为主”影响全部 Human-facing 文档；
- “ADS 值得吸收”影响产品边界和后续架构输入；
- “不要被历史带偏”影响 Architecture Authority。

**Goal Stewardship**

负责人持续维护：

- 当前产品定义；
- current Design Baseline；
- 未解决 Decision；
- Review 状态；
- next responsibility。

**Engineering Governance**

治理要求的是：哪些文档是 current accepted、哪些只是 Candidate、哪些已经 superseded，以及正式成果必须进入仓库。

它不决定产品定位。

### 2.3 Owner 切换测试

如果当前模型/Session 结束，新 Owner 不需要恢复私有推理过程，只需要恢复：

- Product Goal；
- current product baseline；
- Human decisions；
- accepted main commit；
- 当前 Architecture phase；
- open P1 items；
- next responsibility。

### 2.4 架构结论

PASS：Goal Stewardship、Design Baseline、supersession、canonical output 和 Owner Continuity 均能解释当前真实过程。

历史 ADS Worker Loop 对本案例没有任何必要性，证明 Worker scheduling 不能成为顶层架构中心。

---

## 3. Case B：Huayan Designer 跨模块 Feature

### 3.1 Human Goal

用户把模型组件拖入 Designer 后，希望默认实例、绑定和动作自动形成；结果透明可编辑，Runtime 能正确消费，并兼容旧工程。

### 3.2 目标架构路径

**Requirement & Design**

形成 current Design Baseline：

- 什么可以自动生成；
- 什么必须显式保存；
- 自定义模型缺信息怎样处理；
- 旧工程兼容边界；
- Human 最终验收场景。

**Project Intelligence**

提供：Designer / Runtime 模块、项目 Schema、模型表示、Qt/QML/C++ 事实、构建验证方式、兼容规则。

**Professional Capability**

可能组合：

`Qt/QML × Model-driven Designer × Huayan Project × 当前 Feature`

加载相关 Skill、Pattern、Validation Recipe，而不是固定“Qt Agent”。

**Goal Stewardship**

拆成多个 Work，但保持一个完整 Goal：

- project representation；
- Designer interaction；
- editability；
- Runtime consumption；
- compatibility validation。

### 3.3 Execution Target

本案例至少有多个 Target：

- project/schema source；
- Designer source；
- Runtime source；
- test/build environment；
- sample project / UI runtime。

因此“一次 Goal = 一个 branch/workspace”不是充分架构抽象。

### 3.4 Mutation Isolation

Designer 和 Runtime 若修改不同源码域，可以用独立 workspace/change 并行；若同时修改公共 schema，则该 mutation domain 需要串行化或基于版本冲突检测。

目标架构不需要全局 one-writer，只需要冲突域正确隔离。

### 3.5 Evidence 与 Review

Evidence 包括：

- actual source change；
- project/schema tests；
- Designer UI behavior；
- Runtime behavior；
- old project compatibility；
- screenshot / recording / runnable sample。

Owner Review 必须回到完整用户路径，而不是“五个 Task 都 PASS”。

### 3.6 Human Acceptance

Human 验收真实 Designer：拖入、看见默认配置、修改、保存、Runtime 运行、旧项目仍可用。

### 3.7 架构结论

PASS：Execution Target、Mutation Isolation、多 Work 单 Goal、Project Intelligence、Professional Capability 和 Delivery 都有必要。

同时证明 Git PR 只是 Change 的一种外部 Binding，不是产品工作模型本体。

---

## 4. Case C：HyRemoteView 偶发画面停滞诊断

### 4.1 Human Goal

某些工业设备远程连接后偶发画面停滞，重连恢复。要求定位并修复，不能影响正常设备稳定性。

### 4.2 关键特点

这是诊断 Goal，不应该一开始就生成“修改某个文件”的 Task。

**Design / Solution** 首先是诊断方案：

- 收集协议状态；
- 网络恢复；
- 帧处理；
- 渲染；
- 线程/生命周期；
- 设备差异 Evidence。

### 4.3 Execution Target

Target 可能包括：

- local source；
- test client；
- remote device；
- network environment；
- logs / traces；
- protocol session。

如果架构只支持 source mutation，就无法解释完整诊断过程。

### 4.4 Intent / Observation 分离

Owner 的“怀疑 RFB 状态异常”只是 hypothesis，不是 Fact。

Executor 的“看起来修好了”也不是 Acceptance。

需要真实 Observation：

- reproduction occurred / not occurred；
- frame stopped；
- reconnect recovered；
- thread state；
- target device behavior；
- regression results。

### 4.5 REWORK / Replan

若假设被 Evidence 否定，负责人 Replan，不把失败算成异常 Human Decision。

### 4.6 Experience

经过多个场景验证后，稳定特征可以形成 Failure Signature Candidate；不能因为一次定位成功自动晋升 Accepted。

### 4.7 架构结论

PASS：Fact/Intent/Observation、diagnostic target、Evidence provenance、Replan 和 Experience Candidate 都是长期需要。

---

## 5. Case D：Local Executor + Device Worker

### 5.1 场景

一个嵌入式项目源码必须保留在本地，需要编译后将产物刷写到设备并执行真实验证。

外部模型允许看到问题描述和脱敏上下文，但不允许看到完整源码。

### 5.2 架构路径

**Trust & Assurance**

Project policy 标记：source = local-only；secret = no-model；device telemetry = restricted。

**Project Intelligence**

维护：toolchain、build target、device identity、firmware compatibility、validation steps。

**Context Selection**

外部模型只得到允许的上下文；Local Executor 得到完整 source context。

**Execution Targets**

至少包含：

- local source workspace；
- build environment；
- firmware artifact；
- physical / remote device。

### 5.3 Mutation Isolation

源码可通过 isolated workspace 或版本检查隔离；设备刷写是单设备 slot 的 destructive mutation，需要更严格 precondition / readback。

不需要因为设备动作需要独占就把整个 Project 全局 one-writer。

### 5.4 Evidence

- local build result；
- artifact hash；
- device identity + old/new firmware；
- flash result；
- runtime observation；
- validation log。

Evidence payload 可留本地，但 metadata/provenance 必须能被 Owner Review 使用。

### 5.5 架构结论

PASS：Local-first、egress policy、Execution Target、risk-based mutation isolation、Evidence reference 都自然成立。

这比“Local Agent 收到 Git branch packet”更贴近最终产品目标。

---

## 6. Case E：Provider Outage / Stale Facts

### 6.1 场景

Goal 正在开发，Git Provider 暂时不可用。

当前工作同时包括：

- 本地代码分析；
- 设计修改；
- 构建测试；
- 后续创建/合并 Change Request。

### 6.2 目标行为

系统不应该把 Provider outage 等价成“整个 Goal BLOCKED”。

**可以继续：**

- Requirement / Design；
- local code work（如果当前 baseline 已知且隔离安全）；
- build/test；
- local Evidence；
- Project analysis。

**需要等待/Fail-closed：**

- 依赖最新 remote head 的 destructive push；
- 创建/修改远端 Change Request；
- merge；
- 依赖最新 Provider permission/state 的 Acceptance。

### 6.3 Fact 模型

Provider snapshot 标记 stale，但 HyAgent Goal/Design/Task identity 不消失。

恢复后 refresh readback，再判断当前 local work 是否仍基于有效 baseline。

### 6.4 Human

默认不打断 Human。

只有 Provider outage 引发真正的产品/范围/高风险决策时才升级 Human。

### 6.5 架构结论

PASS：External Fact 与 HyAgent Semantic Fact 分离、freshness、degraded mode 是必须的。

---

## 7. Case F：Owner 切换模型 / Agent / Session

### 7.1 场景

一个 Goal 已经完成需求理解、Design Baseline 和两个 Work，其中一个执行中。当前 Owner Agent/Model 不可用，需要由新的运行实例继续。

### 7.2 必须恢复的事实

新实例至少读取：

- Goal intent；
- current Accepted Design Baseline；
- Human Acceptance expectations；
- current Engineering Solution；
- Work graph；
- active executions/actions；
- Evidence / Review；
- open Decisions；
- Project Facts freshness；
- current Authority；
- next responsibility。

不要求拿到原模型 chain-of-thought。

### 7.3 必须避免

- 新模型重新理解后静默改变 Goal；
- Candidate design 覆盖 Accepted；
- 忘记已有 REWORK；
- 重复外部 destructive mutation；
- 因为模型换了就要求 Human 重新说明项目。

### 7.4 架构结论

PASS：持续负责人能力必须建立在 durable facts + responsibility 上，而不是 session memory。

这进一步说明 `Owner Runtime` 不应该在架构上等同于“一个常驻智能体进程”。

---

## 8. Case G：两个不冲突的并行源码 Work

### 8.1 场景

同一 Goal 有两个 Work：

- A 修改 Designer 模块；
- B 修改独立 Runtime adapter；

二者无公共 mutable files，也无顺序依赖。

### 8.2 目标行为

HyAgent 应允许并行执行，只要：

- 使用独立 mutation domains / workspaces；
- baseline 可比较；
- 最终组合 Review 检查集成结果；
- 合并时处理可能出现的新冲突。

### 8.3 反例

如果架构强制“一个 Project 同一时间只能一个 Writer”，会人为降低吞吐。

### 8.4 架构结论

PASS：目标抽象应该是 Mutation Isolation，而非全局 One Writer。

---

## 9. Case H：Human Reject 后返回正确层级

### 9.1 场景

所有 build/test 和 Owner Engineering Review 都通过，但 Human 体验 Delivery 后认为：

> “这不是我要的交互方式。”

### 9.2 目标行为

Human Reject 先形成正式 Acceptance Result。

Goal Stewardship 判断：

- Requirement misunderstanding？
- Design problem？
- Implementation defect？
- Scope changed？
- Acceptance expectation changed？
- New requirement？

如果是设计问题，回到 Requirement & Design 形成新的 Candidate Baseline；旧设计在新版本 Accepted 后 superseded。

不能简单创建一个“按 Human 原话修改”的 coding Task。

### 9.3 架构结论

PASS：Human Product Acceptance 是独立生命周期，Goal Stewardship 必须能把 Reject 路由回正确责任域。

---

## 10. Reference Case 综合结论

当前 target-first 架构在上述场景下没有发现需要恢复以下历史假设：

- 全局 Worker Loop；
- 所有任务都需要 Claim；
- 所有执行都需要 Lease；
- 全局 one-writer；
- GitHub 是 canonical store；
- Owner 必须是常驻 Agent；
- 所有执行必须使用 Git branch；
- 所有 Context 必须集中塞给模型。

相反，Reference Cases 反复证明以下边界需要稳定：

- Goal Stewardship / Owner Continuity；
- Requirement Evidence / Design Baseline / supersession；
- Engineering Governance Kernel；
- Fact / Intent / Observation；
- Execution Target；
- bounded action；
- Mutation Isolation；
- Evidence / provenance；
- Review / REWORK / Human Decision；
- Delivery / Human Product Acceptance；
- Project Intelligence；
- Professional Capability；
- Provider-neutral Integration；
- Trust / freshness / degraded mode。

### 当前结论

`REFERENCE CASE ROUND 1: PASS WITH REWORK ITEMS`

仍需继续细化的 P0 架构问题：

1. Goal Stewardship 的 ownership / handoff / concurrent owner 规则；
2. Engineering Governance Kernel 与产品事实 owner 的精确边界；
3. Action Boundary / Result / Evidence 的最小 contract；
4. Mutation Domain 的识别与冲突语义；
5. Project Intelligence 的 freshness / update ownership；
6. Local → Team 的 shared/local fact 边界。

这些问题解决前，Technology Selection 继续 HOLD。
