# HyAgent Technology Gate V1

> 状态：**REWORK / EXTERNAL BENCHMARK REQUIRED**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> Detailed Design Gate：PASS  
> Technology V1：`technology-selection-v1.md`（内部约束驱动的第一轮候选，不再作为可提交 Human Gate 的充分基线）  
> External Benchmark：`technology-ecosystem-benchmark-v1.md`  
> Implementation WBS：**HOLD**

---

## 1. Gate 退回原因

Human 在 `HRE-20260928-008` 指出 Technology Selection 方法存在重要缺口：

> 技术方案不能只在 HyAgent 自身产品/架构约束里闭环，还必须回答主流方案如何做、哪些能力应直接复用成熟生态、如何与大模型对接、如何使用 MCP，以及怎样避免重复造轮子。

Owner 复核结论：**该纠正成立。**

V1 已完成的部分是 inside-out：

`Accepted Product / Architecture / Detailed Design → implementation constraints → candidate stack`

但 Technology Gate 还必须补齐 outside-in：

`mainstream products / open standards / official SDKs / mature frameworks → benchmark → Build / Reuse / Adapt decision`

在两条证据链同时成立之前，Technology Selection 不能进入 Human PASS。

---

## 2. V1 仍然保留的价值

V1 不作废，因为它正确建立了以下内部评价约束：

- Desktop-first / local-first；
- Product-centered，而非 editor/task/chat-centered；
- Desktop = Delivery / Execution Plane；
- Team Server = Collaboration / Governance Plane；
- Team Shared Truth / Authority；
- sensitive source 可留本地；
- Capability / Model / Tool 有可信边界；
- 基础设施复杂度受控。

但这些只能证明“某技术能不能满足 HyAgent”，不能单独证明“是不是应该自己这样实现”。

---

## 3. Technology Gate 新增硬条件

Technology Gate 重新开放前必须新增以下检查：

| # | 条件 | 当前状态 |
|---|---|---|
| E1 | Desktop 与主流 AI IDE / Workbench 路线完成横向比较 | REWORK |
| E2 | Model Provider 接入优先评估官方 SDK / API，而非自定义 wire protocol | REWORK |
| E3 | MCP 的 Host / Client / Server / Provider-side connector 定位明确 | REWORK |
| E4 | Agent runtime / durable execution 对 OpenAI Agents SDK / LangGraph / Temporal / AutoGen / Microsoft Agent Framework / Google ADK 等完成复用评估 | REWORK |
| E5 | 外部 Agent interoperability 评估 A2A，而非先造私有 Agent-to-Agent 协议 | REWORK |
| E6 | Code intelligence / debugger / syntax analysis 评估 LSP / DAP / Tree-sitter | REWORK |
| E7 | Browser automation / UI validation 评估 Playwright / MCP 等成熟能力 | REWORK |
| E8 | Capability artifact / signing 评估 OCI/ORAS/Sigstore，而非默认自定义 `.hycap` 分发体系 | REWORK |
| E9 | 每个核心技术都有 BUILD / REUSE / ADAPT / RETIRE 结论与理由 | REWORK |
| E10 | 自研范围只保留 HyAgent 产品语义与工程治理差异化主干 | REWORK |

---

## 4. 当前 Build / Reuse 原则

当前原则调整为：

> **通用基础设施尽量买/用/适配；只有 HyAgent 的产品语义与治理主干才自研。**

### HyAgent 必须自有

- Requirement Evidence / evolution / current intent；
- Workspace / Product / Goal semantic model；
- Product Capability / Outcome / Delta；
- Goal Stewardship；
- ADS Authority / Owner / Executor / Review / REWORK；
- Product / Engineering Progress 与 Alignment；
- Engineering Acceptance / Human Product Acceptance；
- Team Shared Semantic Truth / Authority conflict；
- Experience / Capability Governance 与 enterprise promotion；
- Human-facing Product projection。

### 原则上优先复用

- Provider 官方 SDK；
- MCP；
- A2A；
- Git；
- LSP / DAP；
- Tree-sitter；
- Playwright；
- SQLite / PostgreSQL；
- OIDC / OAuth2；
- OpenTelemetry；
- OCI / ORAS / Sigstore 等成熟制品生态。

---

## 5. 当前 Technology V1 需要重新验证的重点

1. **Qt Desktop**：降级为 preferred candidate，必须与 VS Code Extension / VS Code Fork / Electron / Tauri 路线比较；若保留 Qt，不允许重造完整 editor / language service / debugger，必须复用 IDE、LSP、DAP、Git、Terminal 等生态。
2. **Go `hyagentd`**：继续作为强候选，但必须结合官方 Provider Go SDK、MCP Go SDK 和 Agent runtime framework 评估其边界。
3. **Custom Model Adapter JSON-RPC**：降级为 escape hatch；主流 Provider 优先官方 SDK。
4. **MCP + Native Tool Contract**：调整为 MCP-first；HyAgent Native 只补 Authority / Evidence / execution metadata 或 MCP 无法表达的本地特有能力。
5. **`.hycap` ZIP + custom signing**：不得直接定稿，先与 OCI Artifact + ORAS + Sigstore/Cosign 比较。
6. **Agent-to-Agent**：优先评估 A2A 1.0，不先定义通用私有协议。

---

## 6. Gate 结论

Owner Technology Gate 当前结论：**REWORK**。

Implementation WBS 继续 HOLD。

重新提交 Human Technology Gate 前必须至少形成：

1. `technology-ecosystem-benchmark-v1.md`；
2. Technology Selection Criteria V2；
3. Desktop architecture benchmark；
4. Model / Agent runtime benchmark；
5. MCP / A2A / LSP / DAP / Tool reuse map；
6. Capability packaging benchmark；
7. Technology Selection V2；
8. 更新后的 Technology Proof Plan。

本 REWORK 不修改已通过的 Product / Architecture / Detailed Design；它只修正“如何选择实现技术”的证据标准。
