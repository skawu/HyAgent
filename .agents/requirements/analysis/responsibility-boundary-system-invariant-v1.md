# HyAgent Requirements Analysis — Responsibility Boundary System Invariant V1

> 状态：CURRENT ANALYSIS
> 来源 Evidence：`HRE-20260928-016`、`HRE-20260928-017`
> 目的：把“有关联不等于属于我”从经验提醒提升为系统级语义不变量。

## 1. 根因

此前错误不是单个“本地模型”知识点错误，而是推理链中发生了责任升级：

`关系事实 → 未经证据 → 责任事实`

典型错误包括：

- `calls(A,B)` 推导 `owns(A,B)`；
- `deployed_on(B, localhost)` 推导 `lifecycle_owner(B)=HyAgent`；
- `supports(A,B)` 推导 `bundled_with(B,A)`；
- `integrates(A,B)` 推导 `resource_owner(B)=A`；
- `available(B)` 推导 `required(B)`。

这些推导在语义上均不成立。

## 2. 系统不变量

### RB-I1 — Relation Does Not Imply Responsibility

调用、连接、部署位置、兼容、支持、集成、发现、可用性等关系事实，不得自动推出：

- Ownership；
- Installation Owner；
- Lifecycle Owner；
- Resource Owner；
- Failure Domain；
- Packaging；
- Requirement Level；
- Authority。

### RB-I2 — Responsibility Requires Explicit Evidence

任何责任事实必须来自以下至少一种来源：

1. Human 明确要求/确认；
2. 已接受 Product / Architecture / Technology Decision；
3. 可验证的产品/安装/配置/部署事实；
4. 官方契约/协议/许可等明确证据；
5. 由已知责任事实依据受控规则派生，并保留 provenance。

如果不存在，状态必须保持 `UNKNOWN / UNRESOLVED`，不能用模型常识补齐。

### RB-I3 — Orthogonal Dimensions Stay Orthogonal

以下维度彼此独立：

- Capability Role；
- Ownership；
- Deployment Location；
- Installation Owner；
- Lifecycle Owner；
- Resource Owner；
- Failure Domain；
- Data Boundary；
- Authority Boundary；
- Packaging；
- Requirement Level。

任何单一维度变化不得隐式修改其他维度。

### RB-I4 — Derived Projection Must Use Responsibility Facts

安装包、进程树、资源预算、最小配置、运维职责、安全边界等派生结果，只能从对应责任事实生成。

例如：

- 进入 HyAgent installer 必须有 Packaging / Installation Owner 依据；
- 进入 HyAgent Core resource budget 必须有 Resource Owner=HyAgent 依据；
- 被 HyAgent 启停必须有 Lifecycle Owner=HyAgent 依据。

不得仅因 `localhost`、`called_by_hyagent`、`supported=true` 进入这些投影。

### RB-I5 — Conflict Blocks Projection

同一组件若在不同事实/文档中出现 Ownership、Lifecycle、Resource Owner、Packaging 冲突，相关派生输出必须阻断并进入分析/澄清，不得采用“最新一句”或任意一份继续。

## 3. 推理层要求

HyAgent Agent 在生成方案时必须区分：

- Observed Fact；
- Explicit Responsibility Fact；
- Derived Fact；
- Hypothesis；
- Unknown。

责任维度上的 `Unknown` 是合法状态。错误地补成确定事实比保留 Unknown 更危险。

## 4. 反例测试 / Metamorphic Test

系统必须具备以下测试：

### Case A — Local Model Provider

初始：
- Deployment Location = remote LAN
- Ownership = Customer
- Lifecycle Owner = Provider
- Resource Owner = Provider
- Packaging = integration-only

只把 Deployment Location 改为 `localhost`。

预期：Ownership / Lifecycle Owner / Resource Owner / Packaging **全部保持不变**。

### Case B — MCP Server

把 `available=false` 改成 `available=true`。

预期：不得自动变成 required/bundled/authorized。

### Case C — IDE Integration

把 `integrated_with=HyAgent` 设为 true。

预期：IDE 仍可以由用户安装、用户维护、资源归用户环境，不进入 HyAgent Core package。

### Case D — Database

同一个 PostgreSQL endpoint 从远程改成 localhost。

预期：除非有新的明确部署/安装责任 Evidence，否则不得自动进入 HyAgent installer 或 core resource budget。

## 5. 实现影响

该要求不是 Prompt-only rule，必须落入：

1. Semantic Fact Repository schema；
2. Responsibility Boundary validation；
3. Solution / Architecture / Technology Gate；
4. Cross-artifact consistency；
5. Projection rules（installer/process/resource/security）；
6. automated tests / reference cases；
7. Human-facing conflict explanation。

## 6. 稳定结论

> **关系说明“它和我有什么联系”；责任说明“谁必须为它负责”。两者是不同事实类型，前者不能自动推出后者。**

> **HyAgent 必须宁可保留一个明确的 Unknown，也不能用关系事实臆造责任事实。**
