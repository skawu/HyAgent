# HyAgent 目标优先架构设计章程

> 状态：Architecture Design Authority / ACTIVE  
> 上游唯一产品事实：`docs/product/hyagent-product-design-v1.md`  
> 目的：明确 HyAgent 技术架构必须从最终产品目标和产品愿景反推，不受 ADS 历史实现、Bootstrap 机制、既有模块命名和当前代码形态约束。

---

## 1. 本阶段真正要设计什么

技术架构阶段不是回答“怎样把 ADS 搬进 HyAgent”，也不是回答“现有代码怎样拆模块”。

本阶段只回答一个问题：

> **如果今天从零实现 HyAgent，为了长期稳定地实现已经通过的产品愿景，系统应该具备哪些稳定责任、事实边界、运行边界、信任边界和扩展边界？**

在这个问题回答清楚之前，现有 ADS 代码、Huayan 承载方式、历史 Worker Loop、GitHub 工作流、Python 工具、长 Prompt、Issue 字段和目录结构都只是参考证据，不是架构约束。

---

## 2. 不允许改变的内容

Clean-sheet 不等于重新讨论产品方向。

以下内容已经通过 Human Product Design Gate，是技术架构必须服务的上位约束。

### 2.1 产品定位

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

### 2.2 产品主闭环

`Human 提出需求 → HyAgent 负责人系统理解 → Design Baseline → 工程方案 → Task / Execution → Validation / Evidence → 负责人 Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

### 2.3 稳定产品原则

架构不能破坏以下原则：

- Human 不承担普通任务调度和消息中转；
- HyAgent 必须提供持续负责人能力；
- 负责人不能依赖单次聊天上下文维护产品理解；
- 需求理解、Design Baseline、Decision、Delivery 等关键结果必须可恢复、可追溯；
- 负责人责任、具体模型、具体 Agent、具体 Session 必须解耦；
- Task、Execution、Validation、Evidence、Review、Acceptance 不得因实现方便重新混成一个状态；
- Executor 自报不能替代 Evidence；
- 工程验收不能替代 Human 最终产品验收；
- ADS 的确定性治理语义必须存在，但实现可以全部重做；
- Domain × Scenario × Project × Task 的专业能力组合目标不变；
- 正式项目事实不能只存在 Chat；
- 产品面向最终愿景设计，实现采用真实可用的垂直切片。

这些是架构输入，不是可随历史实现调整的选项。

---

## 3. 可以全部重新设计的内容

除上面的产品目标和稳定语义外，以下内容全部重新开放，不因为历史上已经出现过就默认保留。

### 3.1 ADS 的代码和模块边界

以下都不是既定事实：

- ADS 是否作为独立服务存在；
- ADS 是否有单独进程；
- ADS 是否保留原目录结构；
- 现有 ADS Python / Rule / Schema / Tool 是否复用；
- Control Plane 是否是一个具体服务；
- 哪些治理能力属于 library、service、runtime guard 或 storage rule。

目标架构只要求存在“确定性工程治理能力”。是否复用 ADS 现有实现，在后续 Capability Mapping 时再决定。

### 3.2 Owner Runtime 的实现形态

产品要求的是“持续负责人能力”，不是一个永久运行的 Owner Agent 进程。

因此以下都保持开放：

- 长驻进程；
- 事件驱动；
- 请求驱动；
- durable workflow；
- 多模型协作；
- Human Owner 接管；
- 一个或多个运行实例共同承载责任。

架构必须稳定的是 Owner continuity contract，而不是某个 runtime 形式。

### 3.3 执行调度方式

以下都只是可能的执行策略：

- Owner push assignment；
- Worker pull / acquire；
- queue；
- scheduler；
- direct local invocation；
- CI trigger；
- device command；
- Human engineer assignment。

不能因为 ADS 曾经设计过 Claim / Lease / Worker Loop，就把它们变成所有 Execution 的基础设施。

### 3.4 一致性与并发机制

`Claim`、`Lease`、`generation`、`one writer`、`exactly-once` 都是解决具体一致性问题的机制，不是所有对象必须拥有的产品概念。

目标语义是：

- 同一个可变资源不能被未隔离的冲突写入破坏；
- stale result 不能覆盖 current result；
- 高风险外部 mutation 不能因为重试产生不可控副作用；
- 一个任务的责任归属和执行边界必须明确。

具体使用乐观锁、租约、事务、版本号、幂等键、独立 workspace 或其他机制，在技术选型阶段决定。

### 3.5 Provider 和 Git 工作流

GitHub、GitLab、PR、branch、Issue、Project Board 不是 HyAgent 架构中心。

HyAgent 必须同样能够面向：

- 源码变更；
- 配置；
- 构建；
- 测试；
- 设备；
- 文档；
- 设计；
- 诊断；
- 部署；
- 外部工程系统。

Provider 只是外部事实和动作的适配边界。

### 3.6 历史模块命名

`Composition Engine`、`Context Engine`、`Agent Runtime`、`Model Gateway`、`Tool Runtime` 等名称都不是架构前提。

只有当它们能够从产品责任和变化轴推导出来时才保留；否则可以合并、拆分或改名。

---

## 4. ADS 在本阶段怎样使用

ADS 有两类价值，必须保留，但不能越权成为目标架构模板。

### 4.1 作为经过真实运行验证的语义证据

例如：

- Authority 与 Capability 分离；
- Contract / Result / Evidence 需要持久化；
- Machine Validation 与 Semantic Review 分离；
- Accepted / Candidate / Superseded 需要区分；
- Provider-neutral；
- Project Profile；
- Knowledge lifecycle；
- fail-closed；
- 失败归因；
- 垂直切片和真实使用驱动。

这些是经过工程实践验证的设计输入。

### 4.2 作为失败样本

例如：

- Chat 搬运 Authority / Contract；
- GitHub 承担过多 canonical state；
- 长 Prompt bootstrap；
- procedural enforcement 过多；
- self-reported telemetry；
- Candidate / Accepted 混淆；
- 历史状态机和 Worker 机制过早进入通用模型。

这些是架构要避免的反例。

### 4.3 不允许的做法

禁止以下推导：

`ADS 现在有 X → HyAgent 必须有 X`

正确顺序是：

`产品目标 → 必要责任/事实/边界 → 目标架构能力 → 再检查 ADS 是否有可复用实现`

---

## 5. 目标架构的推导顺序

架构必须按以下顺序形成。

### 第一步：端到端产品场景

从真实 Goal 开始，而不是从组件开始：

- Human 提出新功能；
- 复杂 Feature 多 Task 落地；
- Bug / 诊断；
- Human Decision；
- Owner 切换 Agent / Model / Session；
- Local source 不允许外发；
- Device Worker；
- Provider outage；
- 多仓库 / 多环境；
- Human Reject 后重新设计。

### 第二步：稳定责任

识别哪些责任不能因为实现变化而消失，例如：

- Human Experience；
- Goal Stewardship / Owner Continuity；
- Requirement & Design Synthesis；
- Engineering Governance；
- Execution；
- Project Intelligence；
- Professional Capability；
- Evidence & Delivery；
- Integration；
- Trust / Audit / Provenance。

### 第三步：稳定事实

明确：

- 谁拥有事实；
- 谁可以改变；
- 怎样 version / supersede；
- 哪些来自外部系统；
- 哪些只是 projection / cache / telemetry；
- 哪些必须能够恢复 Owner responsibility。

### 第四步：变化轴

目标架构必须对以下变化保持稳定：

- 模型变化；
- Agent framework 变化；
- Provider 变化；
- 执行者变化；
- 单机到团队到企业；
- 单仓到多仓；
- 软件任务到设备任务；
- Domain / Skill 持续增长；
- 部分系统离线；
- Human / AI Owner 模式切换。

### 第五步：逻辑边界

只有完成前四步后，才决定哪些逻辑职责需要独立边界。

### 第六步：部署和技术选型

最后才决定进程、服务、数据库、协议、消息系统、SDK、模型接入和部署平台。

---

## 6. 目标架构应优先围绕“责任域”而不是“历史模块”组织

当前 Architecture V1 后续 Review 使用以下责任域作为第一性分析对象：

| 责任域 | 必须解决的问题 |
| --- | --- |
| Human Experience | Human 怎样表达需求、看 Decision、体验 Delivery、完成 Acceptance |
| Goal Stewardship | 谁持续对完整 Goal 负责，怎样跨 Agent/Model/Session 保持连续 |
| Requirement & Design | 怎样把持续输入转成 current Design Baseline |
| Engineering Governance | 怎样保证 Authority、边界、Evidence、Review、Acceptance 可信 |
| Engineering Execution | 怎样让 Human/Agent/CI/Device 在受控边界内完成真实工作 |
| Project Intelligence | 怎样维护项目当前真实情况，而不是反复从 Prompt 猜 |
| Professional Capability | 怎样组合 Domain / Scenario / Skill / Experience |
| Evidence & Delivery | 怎样把真实结果变成负责人 Review 和 Human 可验收结果 |
| Integration | 怎样连接代码托管、CI、文件、设备、模型和企业系统 |
| Trust & Assurance | 怎样处理身份、权限、安全、审计、provenance、stale facts 和故障降级 |

这些责任域不是微服务列表。

Slice 0 可以把多个责任域实现在一个进程中；Enterprise 也不要求机械地“一域一服务”。

---

## 7. 对当前 Architecture Draft 的即时纠偏

从本章程生效起，当前 PR #32 中以下内容需要按 target-first 原则重新审查。

### 7.1 `ADS Core` 改为语义责任，而不是代码复用前提

后续文档优先使用：

**Engineering Governance Kernel（ADS 语义）**

表示必须存在的确定性治理责任。

是否直接复用 ADS 代码，后置到 Capability Mapping。

### 7.2 `Owner Runtime` 改为“Owner Continuity / Goal Stewardship 能力”优先

`Owner Runtime` 可以继续作为候选运行形态，但不能暗示必须有一个长期驻留 Agent 进程。

### 7.3 `Claim / Lease / Writer` 从通用主链路降为按需一致性策略

只有出现竞争领取、共享 workspace、长运行占用等具体问题时才引入。

### 7.4 `Worker Acquisition` 不再继承历史 Candidate 地位

目标架构只要求支持可替换的 Assignment / Scheduling Strategy。

未来若 pull-based Worker acquisition 最适合某一阶段，再作为具体策略采用。

### 7.5 Execution Contract 保留“有界执行语义”，重新审查具体形态

目标要求是：任何受控执行都有明确输入、允许范围、验证、Evidence 和停止条件。

是否所有执行都序列化成同一个巨大 Contract 对象，需要通过 Reference Case 验证，不由 ADS 历史 Packet 决定。

### 7.6 Model Gateway / Composition / Context / Tool Runtime 全部重新证明必要性

这些名字只有在职责确实具有独立变化原因、独立安全边界或独立扩展需求时才成为稳定架构组件。

---

## 8. 架构 Review 的核心问题

后续每个逻辑组件都必须回答：

1. 如果删除它，哪个已经通过的产品能力会失败？
2. 它为什么需要独立边界，而不是当前实现的一部分？
3. 它拥有哪类事实，还是只消费事实？
4. 它拥有什么 Authority？
5. 它与模型、Provider、数据库、消息系统是否解耦？
6. Local Slice 0 是否必须存在？
7. Team / Enterprise 扩展时是否需要重新定义产品语义？
8. 这个设计来自产品需求，还是来自 ADS 历史习惯？

第 8 个问题回答不清楚时，该组件不能进入稳定架构基线。

---

## 9. 当前 Gate

本章程生效后，Architecture V1 进入一次 **Target-first Rework**。

技术选型继续 HOLD。

下一步不是增加更多组件，而是：

1. 用本章程重新审查当前逻辑架构；
2. 形成 clean-sheet responsibility map；
3. 重做关键对象归属和运行边界；
4. 用真实 Reference Case 证明边界；
5. 只有通过后，才进入 Architecture Review Candidate。
