# HyAgent Technology Gate V2

> 状态：**PASS CANDIDATE / READY FOR HUMAN TECHNOLOGY GATE**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> Detailed Design Gate：PASS  
> Technology Candidate：`technology-selection-v2.md`  
> Selection Method：`technology-selection-criteria-v2.md`  
> Validation Plan：`technology-validation-plan-v2.md`  
> V1 Gate：REWORK / superseded as gate input  
> Implementation WBS：HOLD

---

# 1. Gate 目标

Technology Gate V2 不只判断“这些技术能不能实现 HyAgent”，还判断：

> **是否系统参考了主流产品、开放标准、官方 SDK 和成熟 Framework，是否明确 BUILD/REUSE/ADAPT/RETIRE 边界，并且只把 HyAgent 真正差异化的产品/治理语义留给自研。**

---

# 2. Gate 检查

| # | 条件 | 结论 | 证据 |
|---|---|---|---|
| V2-T1 | Product / Architecture / Detailed Design 仍是技术上游 Authority | PASS | `technology-selection-v2.md` |
| V2-T2 | Technology Selection 同时具备 inside-out + outside-in 证据链 | PASS | `technology-selection-criteria-v2.md` + ecosystem benchmarks |
| V2-T3 | 每个 P0 域明确 BUILD / REUSE / ADAPT / RETIRE | PASS | `technology-reuse-boundary-v1.md` + V2 §17 |
| V2-T4 | Desktop 不因“主流 IDE”反向退化成 editor plugin | PASS | `desktop-ide-benchmark-v1.md` |
| V2-T5 | 同时避免用 Qt 重造完整 IDE | PASS | Qt Product Workbench + IDE Bridge + LSP/DAP/external IDE |
| V2-T6 | VS Code Extension/Fork、Electron、Tauri、Qt 做过现实候选比较 | PASS | `desktop-ide-benchmark-v1.md` |
| V2-T7 | Model Provider 优先官方 SDK，不手写 provider wire | PASS | `model-mcp-integration-benchmark-v1.md` |
| V2-T8 | Provider-neutral 不退化成最低公分母 API | PASS | Capability Router / Qualification |
| V2-T9 | OpenAI/Anthropic/Gemini 均有现实 Go SDK 路线 | PASS | Model benchmark |
| V2-T10 | MCP 使用官方协议/SDK，HyAgent 只包治理层 | PASS | Model/MCP benchmark |
| V2-T11 | HyAgent-managed / provider-managed / HyAgent-as-server 三种 MCP 模式边界明确 | PASS | Model/MCP benchmark |
| V2-T12 | A2A 用于外部 Agent，内部 ADS 不被通用协议取代 | PASS | Model/MCP/A2A benchmark |
| V2-T13 | Agent Framework 没有成为 Product/Goal canonical truth | PASS | `agent-runtime-durable-execution-benchmark-v1.md` |
| V2-T14 | OpenAI Agents / ADK / MS Agent Framework / LangGraph / Temporal 有复用边界 | PASS | runtime benchmark |
| V2-T15 | Desktop V1 不为 durability 提前引入 Temporal Server | PASS | runtime benchmark + TP-12 |
| V2-T16 | Git/LSP/DAP/Playwright/OpenTelemetry 等成熟工具优先复用 | PASS | reuse boundary + V2 |
| V2-T17 | Capability 分发不再自研 registry/signature stack | PASS | OCI/ORAS + Sigstore/Cosign benchmark |
| V2-T18 | `.hycap` 从底层协议降级为可选 offline UX wrapper | PASS | artifact benchmark |
| V2-T19 | Local facts / Team Shared Truth 技术边界仍符合 local-first | PASS | SQLite + semantic sync |
| V2-T20 | Team Server 仍不是 Coding Agent Farm | PASS | V2 server boundary |
| V2-T21 | 用户软件工程方案形成遵循需求/架构/选型深度，不直接跳实现 | PASS | Product Baseline Amendment `solution-formation-discipline-v1.md` |
| V2-T22 | 关键选择均有 runtime PoC / failure / fallback | PASS | `technology-validation-plan-v2.md` TP-01..TP-20 |
| V2-T23 | 明确“不自研什么” | PASS | Desktop / MCP / Model / Artifact / runtime benchmark |
| V2-T24 | 未发现需要反向修改 Accepted Product/Architecture/Detailed Design 的技术冲突 | PASS | V2 reconciliation |

---

# 3. V2 相对 V1 的实质修正

## V1

主要证明：

`HyAgent semantic requirements → Qt/Go/SQLite/PostgreSQL/gRPC 等能够承载`

不足：外部主流生态 benchmark 不完整。

## V2

修正为：

```text
HyAgent semantic requirements
+
mainstream products / standards / official SDK / frameworks
        ↓
BUILD / REUSE / ADAPT / RETIRE
        ↓
Technology Candidate
```

关键变化：

1. Qt 从“完整 Desktop 技术”收敛为 **Product Workbench**；IDE 复用 external IDE + LSP/DAP；
2. Provider adapters 改为 **official SDK first**；
3. MCP 改为 **official MCP SDK first**，Native contract 只剩 HyAgent governance wrapper；
4. A2A 纳入 external agent interoperability；
5. Agent Runtime 不自研“通用大框架”，采用 HyAgent thin core + optional framework adapters；
6. Temporal 从潜在通用 runtime 降为达到明确 durability/scale 阈值后再引入；
7. `.hycap ZIP + Ed25519` 自定义底层方案被 RETIRE，改用 OCI/ORAS + Sigstore/Cosign；
8. Technology Proof 从 11 项扩展为 20 项，并增加 ecosystem-reuse proof。

---

# 4. 当前候选基线

## BUILD / OWN

- Requirement / Product / Goal semantic；
- Goal Stewardship；
- ADS Governance；
- Authority / Authorized Action；
- Product Progress / Engineering Progress / Alignment；
- Evidence / Engineering Acceptance / Human Product Acceptance；
- Team Shared Semantic Truth；
- Experience / Capability Governance；
- Human-facing Product Workbench UX。

## REUSE / ADAPT

- Qt framework；
- existing IDE / VS Code companion；
- Git；
- LSP / DAP；
- Playwright；
- OpenAI/Anthropic/Gemini official SDK；
- MCP official SDK；
- A2A；
- optional OpenAI Agents SDK / Google ADK / MS Agent Framework / LangGraph；
- SQLite / PostgreSQL；
- OIDC/OAuth2；
- OpenTelemetry；
- OCI/ORAS；
- Sigstore/Cosign；
- Temporal only when justified。

---

# 5. 仍然需要 Phase 0 Evidence 的风险

Technology Gate PASS 只代表“值得进入 PoC/WBS”，不代表所有技术已被生产验证。

Hard risks：
- Qt Product Workbench + IDE Bridge UX；
- Qt/C++ + Go runtime packaging；
- provider capability normalization；
- MCP governance；
- A2A SDK maturity；
- local durability threshold；
- semantic sync；
- OCI/Sigstore enterprise offline；
- Qt LTS/license/maintenance。

详见 TP-01..TP-20。

---

# 6. Owner Gate 结论

Owner：**PASS CANDIDATE**。

理由：

1. Human 关于“不能在 HyAgent 小世界选型、不能重新造轮子”的纠正已被吸收为 Selection Method，而非补充说明；
2. 四个核心技术域完成外部 benchmark：Desktop/IDE、Agent Runtime/Durability、Model/MCP/A2A、Capability Artifact/Signing；
3. V1 中过度自定义的部分已被实际降级或 RETIRE；
4. 主流成熟机制被复用，但没有让 Framework/Protocol 获得 Product/Goal Authority；
5. 每项高风险判断均有 Phase 0 Proof 和失败返回 Technology REWORK 的路径；
6. 仍未进入 Implementation WBS，因此 PoC 失败不会造成大规模沉没成本。

Human Gate：

- **PASS**：Technology Selection V2 成为技术基线，解锁 Implementation WBS，但 WBS 第一阶段必须是 TP Proof；
- **REWORK**：继续扩展候选/benchmark/边界，Implementation WBS 保持 HOLD。
