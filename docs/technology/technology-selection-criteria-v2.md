# HyAgent Technology Selection Criteria V2

> 状态：**CURRENT TECHNOLOGY SELECTION METHOD**  
> 触发：`HRE-20260928-008`  
> 上游：Accepted Product / Architecture / Detailed Design  
> 下游：Technology Selection V2 / Human Technology Gate

---

# 1. 目的

Technology Selection 不再采用：

`HyAgent 需要什么 → 找一个能做的技术 → 定稿`

改为：

```text
Accepted Product / Architecture / Detailed Design
        ↓
形成技术能力与非功能约束
        ↓
External Ecosystem Benchmark
        ↓
标准 / 官方 SDK / 成熟产品 / Framework / Protocol 候选
        ↓
BUILD / REUSE / ADAPT / RETIRE
        ↓
PoC / Compatibility / Operations / License / Security Evidence
        ↓
Technology Selection
```

---

# 2. 五级评价

每个技术域都必须从以下五层评价。

## L1 — Product / Semantic Fit

它是否保持已经通过 Gate 的 Product / Goal / Authority / Evidence / Acceptance 语义？

如果技术要求反向修改产品语义，直接淘汰或触发 Technology REWORK，不允许产品迁就实现。

## L2 — Ecosystem Leverage

行业是否已经存在：

- 开放标准；
- 官方 SDK；
- 主流 Framework；
- 可维护开源实现；
- 成熟开发者生态；
- IDE / Debug / Browser / Artifact / Identity 等现有基础设施。

若存在，默认假设是 REUSE / ADAPT，而不是 BUILD。

## L3 — Reliability / Security / Operations

检查：

- 成熟度；
- 发布与兼容政策；
- 安全更新；
- observability；
- crash/recovery；
- offline/local-first；
- auth/credential/data-egress；
- 企业私有化；
- license / supply chain；
- upgrade / migration。

## L4 — Engineering Economics

检查：

- 开发成本；
- 维护成本；
- upstream 跟随成本；
- 跨平台 packaging；
- 调试复杂度；
- 招聘/团队技能；
- 性能与资源；
- vendor lock-in；
- escape hatch。

## L5 — Strategic Differentiation

只有当某能力属于 HyAgent 的产品护城河，或者现有方案无法满足关键语义时，BUILD 才获得正向加分。

核心问题：

> **用户是否会因为我们自己重新实现这个东西而获得 HyAgent 独有价值？**

如果答案是否定的，应优先复用。

---

# 3. BUILD / REUSE / ADAPT / RETIRE 决策规则

## REUSE

标准或成熟实现可以直接满足需求，HyAgent 只配置/调用。

典型：Git、SQLite、PostgreSQL、OIDC、OpenTelemetry、LSP、DAP。

## ADAPT

成熟生态解决了 70%–95% 通用问题，HyAgent 只增加自己的 product/governance adapter。

典型：Provider SDK、MCP、A2A、Playwright、IDE bridge、Agent runtime framework。

## BUILD

满足至少一个条件：

1. 属于 HyAgent 核心产品语义；
2. 外部方案无法表达关键 Authority / Product / Acceptance 语义；
3. 外部方案的约束会破坏 Desktop-first / local-first / sensitive-data boundary；
4. 可证明自研总成本低于适配/锁定成本；
5. 需要稳定、长期、供应商中立的业务内核。

## RETIRE

历史自研或候选能力已有成熟生态替代，而且保留会产生双重协议、双重事实源或额外维护成本时，应退役。

---

# 4. 各技术域 Gate 必答问题

## Desktop / IDE

- HyAgent 是否真的需要内置完整代码编辑器？
- VS Code Extension / Fork 能复用多少？
- Qt 独立 Product Workbench 是否更符合 Product-centered？
- 如果用 Qt，怎样复用 IDE/LSP/DAP，而不是自己造 IDE？

## Model

- 是否有官方 SDK？
- streaming/tool calling/structured output/MCP/multimodal/reasoning 怎么映射？
- provider-specific capability 如何保留？
- model qualification / fallback 如何实现？
- data egress / enterprise endpoint / local model 如何兼容？

## Agent Runtime

- turn loop、tool loop、handoff、checkpoint、interrupt、HITL、tracing、durability 哪些已有成熟框架？
- 哪些是 Framework 能提供的机制，哪些必须由 ADS/Goal Stewardship 拥有 Authority？
- 是否需要 Temporal 级 durable execution，还是本地数据库 + state machine 足够？

## Tool / MCP

- 能否直接用 MCP？
- local stdio / remote Streamable HTTP / OAuth 是否满足？
- HyAgent policy / approval / audit / evidence 放在哪一层？
- provider-side MCP connector 何时允许？
- Native Tool Contract 是否真的必要？

## Agent Interop

- 外部独立 Agent 是否可用 A2A？
- 内部 Owner/Executor 是否需要 A2A，还是内部治理 contract 更合适？

## Code Intelligence

- LSP / DAP / Tree-sitter / existing IDE 是否足够？
- 禁止无明确差异化价值地重造 language server / debugger。

## Artifact / Capability Package

- OCI Artifact / ORAS 能否承载 capability package？
- Sigstore/Cosign 能否承担签名/验证？
- 什么 HyAgent metadata 需要另加 manifest？

---

# 5. 评分原则

定量评分只做辅助，避免“总分最高自动获胜”。建议维度：

| 维度 | 权重倾向 |
|---|---:|
| Product / semantic fit | 极高 |
| Ecosystem reuse / interoperability | 高 |
| Reliability / maturity | 高 |
| Security / data boundary | 极高 |
| Long-term maintainability | 高 |
| Local / offline / cross-platform | 高 |
| Engineering cost | 中高 |
| Performance | 按场景 |
| Vendor neutrality / escape hatch | 中高 |
| Strategic differentiation | 高 |

任何 Security / Product Semantic 硬约束失败，即使总分高也不能入选。

---

# 6. Technology Gate 证据要求

每个 P0 技术选择必须有：

1. Requirement / Detailed Design mapping；
2. 至少 2–3 个现实候选（若确实只有一个标准，说明原因）；
3. 外部权威/官方资料；
4. REUSE / ADAPT / BUILD 决策；
5. license / lifecycle / compatibility 说明；
6. PoC 或可执行验证计划；
7. failure / fallback / migration path；
8. 明确“不自研什么”。

没有这些材料，不得只凭“熟悉”“流行”“最新”“看起来合适”通过 Technology Gate。
