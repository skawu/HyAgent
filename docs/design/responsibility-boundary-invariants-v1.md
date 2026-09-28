# HyAgent 责任边界系统不变量 V1

> 状态：CURRENT DESIGN CONTRACT / ACTIVE
> 上游：`HRE-20260928-016`、`HRE-20260928-017`
> 分析：`.agents/requirements/analysis/responsibility-boundary-system-invariant-v1.md`
> 产品补充：`docs/product/product-baseline-amendment-responsibility-boundary-discipline-v1.md`

## 1. 设计目标

把“有关联不等于属于我”从 Agent 行为建议提升为系统可执行不变量，使模型即使在自然语言推理中产生错误联想，也不能直接污染 Current Fact、安装模型、进程模型、资源预算或技术方案。

## 2. 事实类型必须分离

### Relation Fact
描述组件之间存在什么关系，例如：

- calls / connects / integrates / supports / discovers / compatible_with / deployed_at。

### Responsibility Fact
描述谁承担责任，例如：

- ownership；
- installation_owner；
- lifecycle_owner；
- resource_owner；
- failure_domain；
- packaging；
- requirement_level；
- authority_boundary。

系统必须禁止 `Relation Fact -> Responsibility Fact` 的隐式升级。

## 3. Responsibility Fact 写入规则

责任事实只有以下写入来源：

- Human Evidence / Accepted Decision；
- 明确的结构化配置或部署事实；
- 官方契约/许可/产品交付定义；
- 已接受的架构/技术/产品事实；
- 具有明确规则 ID 和 provenance 的合法派生。

任何 LLM 输出若仅依据自然语言关联推断责任，只能成为 `Hypothesis/Candidate`，不得直接进入 Current Truth。

## 4. Unknown 是一等状态

责任字段必须允许 `UNKNOWN / UNRESOLVED`。

当依据不足时：

- 不允许填充“最可能值”；
- 不允许从 location / relation / naming convention 猜测；
- 若该未知不会影响当前方案，可保持 Unknown；
- 若会实质改变方案，先恢复上下文，仍未知再精准询问 Human。

## 5. 投影规则

### Installer Projection
组件只有存在明确 Packaging / Installation Owner 依据时，才能进入 HyAgent installer。

### Process Projection
组件只有存在明确 Lifecycle Owner=HyAgent 或 HyAgent-managed execution 依据时，才能归入 HyAgent process topology。

### Resource Projection
只有 Resource Owner=HyAgent 的资源才进入 HyAgent Core 最低配置/性能预算。

### Failure Projection
只有明确 Failure Domain/Responsibility 才能把故障归因为 HyAgent 产品故障。

### Authority Projection
可发现、可调用、可连接不等于有权执行。Authority 必须独立判断。

## 6. 冲突规则

同一 component + dimension 不能同时存在两个 ACTIVE current value。

出现冲突时：

1. 标记 semantic conflict；
2. 阻断受影响 projection；
3. 保留双方 provenance；
4. 进入 Owner analysis；
5. 只有在 Authority 足够时才形成新的 current fact。

禁止 latest-write-wins。

## 7. 必测系统不变量

### INV-RB-01
`calls(A,B)=true` 不改变 `ownership(B)`。

### INV-RB-02
`deployment_location(B): remote -> localhost` 不改变 ownership/lifecycle/resource/packaging。

### INV-RB-03
`supports(A,B)=true` 不改变 `requirement_level(B)` 与 `packaging(B)`。

### INV-RB-04
`available(B)=true` 不改变 `authorized(B)`。

### INV-RB-05
`integrated_with(A,B)=true` 不改变 `installation_owner(B)`。

### INV-RB-06
关系事实缺少责任 Evidence 时，责任字段保持 UNKNOWN，而不是自动填值。

### INV-RB-07
Architecture / Installation / Resource Budget 对同一 component 的责任投影必须来源于同一 current Responsibility Fact。

### INV-RB-08
责任事实冲突时，受影响方案输出必须 fail-closed，不得静默继续。

### INV-RB-09
改变一个 Relation Fact 时，除非新增独立 Responsibility Evidence，否则 Responsibility Fact 的内容/版本不得变化。

### INV-RB-10
任何 Responsibility Fact 的写入都必须能反查 provenance 或合法 derivation rule；没有 provenance 的责任写入直接拒绝。

## 8. Reference Case：Local Model Provider

```text
Component: local-model-provider
Capability Role: Model Provider
Deployment Location: localhost
Ownership: User / Enterprise / Third-party
Installation Owner: Provider/User
Lifecycle Owner: Provider/User
Resource Owner: Provider/User
Packaging: integration-only
HyAgent Responsibility: API Adapter / Capability Probe / Qualification / Policy / Evidence
```

系统必须保证 `localhost` 不把其他字段改成 HyAgent。

## 9. 与 Agent 推理的关系

LLM 可以提出候选关系或责任假设，但：

`LLM inference != accepted fact`

所有责任性推断进入事实层前必须通过：

`candidate → evidence check → invariant validation → conflict check → accepted/unknown`

## 10. 稳定原则

> **关联关系只描述联系，不赋予责任。责任必须有独立事实和独立 Authority。**

> **系统防错优先于 Prompt 提醒。**
