# HyAgent 安全、信任与部署边界

> 状态：Architecture Design V1 / TARGET-FIRST REWORK  
> 上游：`hyagent-technical-architecture-v1.md`  
> 约束：`target-first-architecture-charter.md`  
> 目的：从 HyAgent 最终产品责任重新定义身份、Authority、数据外发、执行隔离、审计和部署演进；不把 ADS 历史 workspace / worker 机制直接提升为长期安全架构。

---

## 1. 安全目标

HyAgent 的安全目标不是“把所有动作都禁止”，而是：

- Human 能知道哪些高风险动作真正需要自己决定；
- 负责人能在合法 Authority 内持续推进普通工程工作；
- Executor 只能在当前受控边界内 mutation；
- source、secret、device data 可以按 Project policy 控制外发；
- 外部模型、Tool、Provider、Worker 都被视为有能力但不天然可信的参与者；
- stale/ambiguous facts 不能继续驱动高风险 mutation；
- 审计能够回答谁、基于什么 Authority、对什么 Target 做了什么；
- Local → Team → Enterprise 演进时，不重写产品语义。

---

## 2. Principal 与责任不能混淆

架构至少区分：

- Human Principal；
- Owner responsibility；
- Owner runtime instance；
- Executor / Agent / Worker Principal；
- CI / Build / Device Principal；
- HyAgent service Principal；
- External Provider Principal。

同一个 Human 可以同时承担 Human + Owner responsibility。

同一个 Agent instance 也可能在不同 Goal 中承担不同责任。

Authority 来自当前项目和 Goal 的正式授权，不来自模型名称、运行位置或“本地 Agent”标签。

---

## 3. Authority 与 Capability

必须持续保持：

`Authority != Capability`

例如：

- Agent 能修改文件，不代表可以修改所有目录；
- Provider token 能 merge PR，不代表当前 Goal 授权 merge；
- Device Worker 能刷写，不代表当前任务允许升级固件；
- Owner 能形成工程方案，不代表有权修改 Human Acceptance；
- External model 能读文本，不代表 Project policy 允许把源码发给它。

Capability 描述“能做什么”；Authority 描述“当前允许做什么”。

---

## 4. Trust Zones

长期至少存在以下信任区：

1. Human / Workspace；
2. HyAgent Product & Governance trusted boundary；
3. Project Facts / Knowledge / Evidence metadata；
4. Local source / build environment；
5. Executor / Agent / Worker；
6. External model provider；
7. External engineering provider；
8. Device / runtime / deployment environment；
9. External tool / plugin / knowledge source。

这些区域可以部署在同一台机器，也可能跨网络。Trust Boundary 不等于 Network Boundary。

---

## 5. 数据分类与外发

Project policy 至少需要表达以下数据类别：

- public / unrestricted；
- internal project facts；
- source code；
- confidential docs；
- secret / credentials；
- device/runtime telemetry；
- production data；
- Evidence payload；
- Human-provided sensitive content。

需要定义：

- 哪些可以发给 external model；
- 哪些只能本地处理；
- 哪些只允许摘要/脱敏；
- 哪些绝不能进入模型 Context；
- 哪些 Evidence 只保存 local reference；
- 哪些 provider mutation 需要额外 approval。

---

## 6. Tool / Plugin / Connector Trust

Tool 已经安装不代表获得 mutation Authority。

每个可执行能力至少需要：

- tool identity；
- declared capability；
- target type；
- project allow/deny policy；
- current action boundary；
- observed result；
- high-risk readback（需要时）。

不把 Tool calling capability 当作产品 Authority。

---

## 7. Model Trust

Model 是概率性推理能力，不是事实源和 Authority 源。

目标架构要求：

- model identity / capability 可解析；
- data egress policy 可判断；
- model output 默认是 proposal / interpretation；
- 关键事实需要 tool/provider/human/accepted-process 支撑；
- model failure 可以 retry / alternate / takeover；
- 模型切换不改变 Owner responsibility；
- 模型私有 chain-of-thought 不作为项目事实。

---

## 8. Execution Safety

### 8.1 Execution Target

mutation 前必须解析真实目标：source、document、provider、device、runtime、deployment 等。

### 8.2 Mutation Isolation

冲突 mutation 必须被隔离。

可以按 Target 使用：

- exclusive writer；
- isolated workspace；
- branch/worktree；
- optimistic version；
- resource lock；
- device partition；
- compare-and-swap；
- idempotency key。

不规定全局 one-writer。

### 8.3 Stale Guard

高风险 action 需要确认相关 current facts 仍有效，例如：

- current Design Baseline；
- current source/version；
- current target identity；
- current Authority；
- destructive operation precondition。

具体使用 generation、etag、version、hash 或 transaction 在技术选型阶段决定。

---

## 9. Fail-closed 与 Degraded Mode

### Fail-closed

- Authority 无法解析；
- current accepted design 无法确定；
- execution target 不明确；
- destructive operation 缺少 required readback/recovery；
- mutation isolation 失败；
- secret/security boundary 无法保证；
- high-impact provider state stale 且动作依赖它。

### Degraded but continue

- optional external model unavailable；
- optional index stale；
- dashboard projection error；
- optional Experience mining unavailable；
- 某个 Provider outage，但当前工作与其无关；
- 非关键 telemetry 暂时不可用。

目标是“阻止危险动作”，不是“任何局部故障都让 Human 接管”。

---

## 10. Audit 与 Provenance

Audit 必须能够回答：

- 哪个 Principal；
- 在什么 Authority 下；
- 基于哪个 current Design / Decision / Work；
- 对哪个 Target；
- 发起了什么 Intent；
- 实际发生了什么 Observation；
- 产生哪些 Evidence；
- 谁做 Review / Acceptance。

Provenance 需要区分：

- Human confirmed；
- Project accepted；
- Provider observed；
- Tool observed；
- Device observed；
- Runtime observed；
- Owner inferred；
- Agent self-reported；
- Derived projection。

---

## 11. Local 部署

Local 形态的目标是：

- 源码可以完全留在本地；
- Project Facts / Goal / Design / Review 等可以恢复；
- external model 可选；
- local model / no-model degraded mode 可存在；
- 一个真实 execution path 可以访问本地 source/build/device；
- 不要求 Kubernetes、分布式 scheduler、remote worker pool。

逻辑边界存在，但可以同进程部署。

---

## 12. Team 部署

团队形态增加：

- shared canonical semantics；
- shared project / knowledge；
- multiple Human / Owner / Executor；
- remote execution；
- organization policy；
- centralized audit；
- collaboration / handoff。

需要重点解决：

- identity；
- concurrent mutation isolation；
- remote executor trust；
- local-only source boundary；
- shared vs local facts；
- provider credential isolation。

---

## 13. Enterprise 部署

企业形态按真实规模增加：

- enterprise identity federation；
- HA；
- network/region isolation；
- tenant/project isolation；
- policy federation；
- centralized/isolated model access；
- distributed executors；
- enterprise audit / retention；
- disaster recovery。

这些不是 Slice 0 前提。

---

## 14. Trust Boundary 的演进原则

Local → Team → Enterprise 允许部署和身份机制变化，但不允许改变以下产品语义：

- Goal；
- Owner responsibility；
- Design Baseline；
- Work / Execution boundary；
- Evidence；
- Review；
- Engineering Acceptance；
- Human Product Acceptance。

如果扩展到 Team/Enterprise 需要重新定义这些对象，说明 Local 架构设计错误。

---

## 15. Architecture Gate

安全与部署边界进入 PASS 前必须证明：

- Authority 不从 Capability 推导；
- model/tool/provider 安装或连接不自动获得 mutation 权限；
- local source 可以在不外发的情况下完成 Slice 0；
- secret / credential 不进入普通模型 Context；
- mutation isolation 不依赖全局 one-writer 假设；
- stale facts 能阻止高风险 mutation；
- provider outage 可以按依赖范围 degrade；
- remote executor 加入后不改变 Work/Evidence/Acceptance 语义；
- Enterprise 扩展不要求重写产品 Core；
- audit/provenance 可以解释关键工程动作。
