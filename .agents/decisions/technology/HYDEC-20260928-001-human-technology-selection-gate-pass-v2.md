# HYDEC-20260928-001 — Human 技术选型评审通过：Technology Selection V2

> Decision Type：Human Technology Selection Gate
> 状态：ACTIVE / ACCEPTED
> Authority：Human Product / Engineering Technology Authority
> Evidence：`../../requirements/evidence/HRE-20260928-013-human-technology-selection-gate-pass-v2.md`

## Decision

Human 明确认可当前 HyAgent Technology Selection V2：

- `docs/technology/technology-selection-v2.md` 成为当前技术基线；
- `docs/technology/technology-selection-criteria-v2.md` 成为当前技术选型方法；
- `docs/technology/technology-validation-plan-v2.md` 的 TP-01..TP-20 成为 Phase 0 技术验证基线；
- `docs/technology/desktop-ide-benchmark-v1.md`、`agent-runtime-durable-execution-benchmark-v1.md`、`model-mcp-integration-benchmark-v1.md`、`capability-artifact-signing-benchmark-v1.md` 继续作为当前外部生态证据；
- Human 技术选型评审 = **PASS**；
- Implementation WBS 从 HOLD 转为 ACTIVE / ALLOWED TO PROCEED；
- 第一阶段必须优先执行技术验证，而不是直接展开大规模业务实现。

## 当前技术原则

- **复用机制，自有语义**；
- 通用基础设施优先复用或适配成熟生态；
- Requirement / Product / Goal / ADS / Authority / Alignment / Acceptance / Shared Semantic Truth / Experience Governance 等 HyAgent 核心产品语义由 HyAgent 自有；
- 当前 Qt 产品工作台 + 外部 IDE Bridge、Go 本地运行时、官方模型 SDK、MCP、A2A、SQLite/PostgreSQL、OCI/ORAS、Sigstore/Cosign 等均为进入真实工程验证的当前技术基线；
- 技术基线是可验证、可演进的工程判断，不是永久冻结。

## Boundaries

本 Decision 不代表：

- TP-01..TP-20 已经验证成功；
- Qt / Go / gRPC / SQLite / MCP / A2A / OCI 等技术路线永久锁死；
- 可以跳过 Phase 0 技术验证直接进行完整产品实现；
- 用户反馈可以绕过需求、架构和技术影响分析直接改变主线。

若技术验证或真实用户使用 Evidence 证明当前路线存在重大问题，必须返回对应 Technology / Architecture / Product 层做受控演进。

## Mainline after this decision

`Accepted Product → Accepted Architecture V2 → Accepted Detailed Design V1 → Accepted Technology Selection V2 → Implementation WBS → Phase 0 技术验证 → 最小可用垂直切片 → 真实用户试用 → Evidence 驱动演进`
