# HyAgent Responsibility Boundary Confusion Prevention Analysis V1

> 状态：ACTIVE REQUIREMENTS ANALYSIS
> 来源 Evidence：`HRE-20260928-016`
> 目的：解释为什么软件工程 Agent 容易把外部能力、部署位置和产品责任混为一谈，并形成可执行的防错机制。

## 1. 问题本质

本次“本地大模型”误归入 HyAgent 自身资源负担，不是单一术语错误，而是把多个独立维度压成了一个模糊的“本地组件”概念。

至少存在四种常见错误等式：

1. `HyAgent 调用某能力 = HyAgent 拥有该能力`；
2. `某服务运行在 localhost = 它属于 HyAgent 子进程`；
3. `HyAgent 支持某能力 = HyAgent 安装包必须捆绑该能力`；
4. `用户完成任务时消耗的总资源 = HyAgent Core 的资源要求`。

这些等式都不成立。

## 2. 为什么 Agent 容易犯这种错误

### 2.1 单维度描述替代多维度事实

自然语言常把“本地模型”“本地数据库”“本地工具”作为一个标签，但这个标签只说明部署位置的一部分，不能说明所有权、安装责任、生命周期、资源归属和故障域。

### 2.2 从调用关系错误推导责任关系

系统 A 调用系统 B，只能证明依赖/集成关系，不能自动证明 A 应安装、启动、升级、监控或承担 B 的资源成本。

### 2.3 为回答当前问题而临时扩大系统边界

当分析“桌面应用会不会卡”时，容易把用户任务链上的所有本地进程都纳入桌面应用进程模型，导致把 IDE、模型 Provider、Compiler 等外部运行时误算为 HyAgent Core。

### 2.4 缺少跨文档的一致性约束

即使模型接入文档已把 Local Model 定义为 Provider Adapter，如果资源预算文档没有读取同一个组件边界事实，仍可能生成冲突结论。

## 3. 必须引入的结构：责任边界卡

任何进入方案的非纯内部对象（Provider、Tool、Runtime、Database、IDE、MCP Server、Agent Framework、Team Service、Compiler 等）都必须先建立 Responsibility Boundary Card。

最小字段：

| 字段 | 含义 |
|---|---|
| Component | 组件/能力名称 |
| Capability Role | 它提供什么能力 |
| Ownership | HyAgent / User / Enterprise / Third-party / Project Toolchain |
| Deployment Location | 同进程 / 本机外部 / 局域网 / 云端 / 可变 |
| Installation Owner | 谁负责安装 |
| Lifecycle Owner | 谁负责启动、停止、升级、回收 |
| Resource Owner | CPU/RAM/GPU/磁盘应归入谁的预算 |
| Failure Domain | 它失败算谁的故障 |
| Data Boundary | 哪些数据会进入该组件 |
| Authority Boundary | 它能做什么，谁授权 |
| Packaging | bundled / optional bundled / external / integration-only |
| Requirement Level | required / default / optional / experimental |
| Evidence | 当前结论依据 |

部署位置必须与 Ownership/Lifecycle/Resource 分开建模。

## 4. 稳定判定规则

HyAgent 必须内建以下非等价规则：

- `called_by_hyagent != owned_by_hyagent`
- `localhost != hyagent_process`
- `supported != bundled`
- `available != required`
- `integration != lifecycle_ownership`
- `user_environment_resource != hyagent_core_resource`
- `tool_success != engineering_acceptance`

Human-facing 表达使用中文：

> 被 HyAgent 调用，不代表由 HyAgent 拥有；运行在本机，不代表属于 HyAgent；支持接入，不代表必须捆绑；用户环境的总负载，不等于 HyAgent Core 的负载。

## 5. 方案形成 Gate

对于 L1 及以上方案变化，在进入技术方案/技术选型前必须检查：

1. 系统边界是否明确；
2. 责任边界卡是否完整；
3. 安装模型是否只包含 HyAgent 实际拥有的组件；
4. 资源预算是否按 Resource Owner 分项；
5. 故障归因是否按 Failure Domain 分项；
6. 部署位置变化是否会错误改变 Ownership；
7. 是否存在“支持即捆绑”“本机即自有”等隐式推断。

若关键字段未知且会影响方案，HyAgent 应先恢复上下文；仍未知时再向 Human 询问。

## 6. 跨文档一致性检查

同一组件的 Responsibility Boundary Card 应成为多个派生文档的共同事实来源：

- Architecture：依赖与边界；
- Technology Selection：复用/适配/自研；
- Installation：哪些组件被打包；
- Runtime Topology：哪些进程属于 HyAgent；
- Resource Budget：资源算到谁；
- Security/Data Egress：数据去哪；
- Validation：失败如何归因。

若不同文档对同一组件的 Ownership / Lifecycle / Resource Owner 描述冲突，应阻断 Gate，而不是任选一个继续。

## 7. 实现层防错

后续可执行 HyAgent 至少应具备：

- 结构化 Component/Integration Boundary facts；
- 方案生成前的 Boundary Gate；
- 关键文档从同一事实投影；
- 跨文档 contradiction lint；
- Installation manifest / process tree / SBOM / resource metrics 与设计事实对照；
- Human Correction 进入 Experience 时只推广为“边界判定方法”，不把某个具体案例过度泛化。

## 8. 对当前案例的正确表示

`Local Model Provider`：

- Capability Role：模型推理 API；
- Ownership：User / Enterprise / Third-party；
- Deployment Location：localhost / LAN / remote 均可；
- Installation Owner：非 HyAgent 默认责任；
- Lifecycle Owner：Provider Runtime owner；
- Resource Owner：Provider Runtime；
- Packaging：integration-only；
- HyAgent Responsibility：endpoint、credential、adapter、capability probe、qualification、policy、调用 Evidence。

因此，本地模型运行在用户宿主机上，也不能进入 HyAgent Core 的默认进程树和资源预算。

## 9. 结论

防止此类错误不能依赖“模型更聪明”或“Prompt 多提醒一句”，而应把系统/责任边界变成结构化事实与 Gate。

稳定原则：

> **先判定责任，再讨论部署；先确定谁拥有，再计算谁的资源。位置不能替代责任，调用不能替代所有权。**
