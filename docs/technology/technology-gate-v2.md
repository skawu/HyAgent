# HyAgent 技术选型评审 V2

> 状态：**Human PASS / ACCEPTED**  
> 产品评审：PASS  
> 架构评审：PASS  
> 详细设计评审：PASS  
> 技术选型评审：**PASS**  
> 当前技术基线：`technology-selection-v2.md`  
> 选型方法：`technology-selection-criteria-v2.md`  
> 技术验证计划：`technology-validation-plan-v2.md`  
> Human Evidence：`../../.agents/requirements/evidence/HRE-20260928-013-human-technology-selection-gate-pass-v2.md`  
> Technology Decision：`../../.agents/decisions/technology/HYDEC-20260928-001-human-technology-selection-gate-pass-v2.md`  
> Implementation WBS：**ACTIVE / ALLOWED TO PROCEED**

说明：本文面向 Human 阅读，使用“自研 / 复用 / 适配 / 退役”等中文主称；`BUILD / REUSE / ADAPT / RETIRE` 仅作为机器枚举。

---

# 1. 评审目标

V2 不只判断“这些技术能不能实现 HyAgent”，还必须判断：

> **是否系统参考了主流产品、开放标准、官方 SDK 和成熟框架；是否明确了自研、复用、适配、退役边界；是否只把真正属于 HyAgent 差异化价值的产品/治理语义留给自研。**

---

# 2. 评审检查

| # | 条件 | 结论 | 主要证据 |
|---|---|---|---|
| V2-T1 | 产品 / 架构 / 详细设计仍是技术选型上游 Authority | PASS | `technology-selection-v2.md` |
| V2-T2 | 同时具备由内向外和由外向内两条证据链 | PASS | 选型标准 + 生态基准 |
| V2-T3 | 每个 P0 技术域明确自研 / 复用 / 适配 / 退役 | PASS | reuse boundary + V2 §17 |
| V2-T4 | Desktop 不因主流 IDE 反向退化成 editor plugin | PASS | `desktop-ide-benchmark-v1.md` |
| V2-T5 | 同时避免用 Qt 重造完整 IDE | PASS | Qt 产品工作台 + IDE Bridge + LSP/DAP |
| V2-T6 | VS Code Extension/Fork、Electron、Tauri、Qt 做过现实比较 | PASS | Desktop/IDE 基准 |
| V2-T7 | Model Provider 优先官方 SDK，不手写主流 Provider wire protocol | PASS | Model/MCP 基准 |
| V2-T8 | Provider-neutral 不退化成最低公分母模型 API | PASS | Capability Router / Qualification |
| V2-T9 | OpenAI / Anthropic / Gemini 均有现实 Go SDK 路线 | PASS | Model 基准 |
| V2-T10 | MCP 使用官方协议 / SDK，HyAgent 只增加治理包裹 | PASS | Model/MCP 基准 |
| V2-T11 | HyAgent-managed / Provider-managed / HyAgent-as-server 三类 MCP 模式边界明确 | PASS | Model/MCP 基准 |
| V2-T12 | A2A 用于外部 Agent，内部 ADS 不被通用协议取代 | PASS | Model/MCP/A2A 基准 |
| V2-T13 | Agent Framework 不成为 Product/Goal canonical truth | PASS | Agent Runtime 基准 |
| V2-T14 | OpenAI Agents / ADK / Microsoft Agent Framework / LangGraph / Temporal 有明确复用边界 | PASS | Agent Runtime 基准 |
| V2-T15 | Desktop V1 不为 durability 提前引入 Temporal Server | PASS | Runtime 基准 + TP-12 |
| V2-T16 | Git / LSP / DAP / Playwright / OpenTelemetry 等成熟能力优先复用 | PASS | Reuse boundary |
| V2-T17 | Capability 分发不再自研 registry / signature stack | PASS | OCI/ORAS + Sigstore/Cosign 基准 |
| V2-T18 | `.hycap` 从底层协议降级为可选 offline UX wrapper | PASS | Artifact 基准 |
| V2-T19 | Local facts / Team Shared Truth 仍符合 local-first 边界 | PASS | SQLite + semantic sync |
| V2-T20 | Team Server 仍不是 Coding Agent Farm | PASS | V2 Server boundary |
| V2-T21 | 用户软件工程方案遵循需求 / 架构 / 选型深度，不直接跳实现 | PASS | `solution-formation-discipline-v1.md` |
| V2-T22 | 关键选择均有 PoC / failure / fallback | PASS | `technology-validation-plan-v2.md` TP-01..TP-20 |
| V2-T23 | 明确“不自研什么” | PASS | Desktop / MCP / Model / Artifact / Runtime 基准 |
| V2-T24 | 未发现需要反向修改已接受产品 / 架构 / 详细设计的技术冲突 | PASS | V2 reconciliation |

---

# 3. V2 相对 V1 的实质修正

V1 主要完成：

`HyAgent 语义要求 → Qt / Go / SQLite / PostgreSQL / gRPC 等是否能够承载`

它解决的是“能不能做”，但外部主流生态基准不完整。

V2 修正为：

```text
HyAgent 语义要求
+
主流产品 / 开放标准 / 官方 SDK / 成熟框架
        ↓
自研 / 复用 / 适配 / 退役
        ↓
技术候选
```

关键变化：

1. Qt 从“完整 Desktop 技术”收敛为**产品工作台**；IDE 能力复用 external IDE + LSP / DAP；
2. Model Adapter 改为**官方 SDK 优先**；
3. MCP 改为**官方 MCP SDK 优先**，HyAgent 自研治理包裹；
4. A2A 纳入外部独立 Agent 互操作；
5. Agent Runtime 采用 HyAgent 薄核心 + 可选 Framework Adapter，不自研通用大框架；
6. Temporal 只在达到真实 durability / scale 阈值后引入；
7. `.hycap ZIP + Ed25519` 自定义底层方案退役，改用 OCI / ORAS + Sigstore / Cosign；
8. Technology Proof 从 11 项扩展为 20 项，并加入“是否真正复用了成熟生态”的验证。

---

# 4. 当前接受的技术基线

## HyAgent 自研

- Requirement / Product / Goal 语义；
- Goal Stewardship；
- ADS Governance；
- Authority / Authorized Action；
- Product Progress / Engineering Progress / Alignment；
- Evidence / Engineering Acceptance / Human Product Acceptance；
- Team Shared Semantic Truth；
- Experience / Capability Governance；
- Human-facing 产品工作台体验。

## 优先复用 / 适配

- Qt framework；
- 现有 IDE / VS Code companion；
- Git；
- LSP / DAP；
- Playwright；
- OpenAI / Anthropic / Gemini 官方 SDK；
- MCP 官方 SDK；
- A2A；
- 可选 OpenAI Agents SDK / Google ADK / Microsoft Agent Framework / LangGraph；
- SQLite / PostgreSQL；
- OIDC / OAuth2；
- OpenTelemetry；
- OCI / ORAS；
- Sigstore / Cosign；
- Temporal：只有达到真实耐久执行阈值后再适配。

---

# 5. 仍需 Phase 0 Evidence 的主要风险

技术选型评审 PASS 只表示“值得进入 PoC / WBS”，不代表所有技术已经生产验证。

主要风险：

- Qt 产品工作台 + IDE Bridge 的 UX 与维护成本；
- Qt/C++ + Go runtime packaging；
- Provider capability normalization；
- MCP governance；
- A2A SDK maturity；
- local durability 阈值；
- semantic sync；
- OCI / Sigstore 企业离线环境；
- Qt LTS / license / maintenance。

详见 TP-01..TP-20。

---

# 6. Owner 评审结论

Owner：**候选通过（PASS CANDIDATE）**。

理由：

1. “不能只在 HyAgent 小世界里选型、不能重复造轮子”的 Human Correction 已成为正式选型方法；
2. Desktop/IDE、Agent Runtime/Durability、Model/MCP/A2A、Capability Artifact/Signing 四个核心域已完成外部基准；
3. V1 中过度自定义的部分已经实际退役或降级；
4. 主流成熟机制被充分复用，但没有让外部 Framework / Protocol 获得 Product / Goal Authority；
5. 每项高风险判断都有 Phase 0 Proof 和失败后返回技术选型 REWORK 的路径；
6. 当时尚未进入 Implementation WBS，因此 PoC 失败不会造成大规模沉没成本。

# 7. Human 技术选型评审决议

Human 选择 **1 — 通过**。

因此：

- Technology Selection V2 = **ACCEPTED**；
- Human 技术选型评审 = **PASS**；
- Implementation WBS = **UNLOCKED / ACTIVE**；
- 第一阶段必须执行 Phase 0 技术验证；
- 技术验证通过后应尽快形成最小可用垂直切片，并进入真实用户试用；
- 当前技术路线不是永久冻结。若 PoC 或真实用户 Evidence 证明路线存在重大问题，允许按需求 / 架构 / 技术影响等级返回相应层级受控演进。

当前主线：

`Accepted Technology Selection V2 → Implementation WBS → Phase 0 技术验证 → 最小可用垂直切片 → 真实用户试用 → Evidence 驱动演进`
