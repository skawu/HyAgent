# HyAgent Implementation WBS V2

> 状态：**CURRENT IMPLEMENTATION PLAN / OWNER PASS**  
> 上游：Product V5 / Architecture V3 / Detailed Design V2 / Technology Selection V3 — PASS  
> Delta：`implementation-wbs-v2-delta-impact-analysis.md`  
> 技术验证：`../technology/technology-validation-plan-v3.md` — TP-01..TP-26  
> 历史：`implementation-wbs-v1.md` 保留 historical provenance

## 1. 执行原则

WBS V2 不以“更多任务”为目标，而以建立最小、可验证、不会跑偏的执行主干为目标。

稳定执行链：

```text
Goal Contract
→ Allowed Work Set
→ Authorized Work
→ Execution
→ Evidence
→ Validation
→ Acceptance
→ Replan / Next Work
```

禁止：

- 以聊天中的“继续”替代 execution authorization；
- 以代码提交替代 Engineering Acceptance；
- 以 Tool/MCP success 替代 Goal completion；
- 在 blocker 下无限扩大静态 Review；
- 由 localhost / calls / integration 自动推导 ownership/responsibility。

## 2. Phase 0A — Governance + Semantic Runtime Hard Blockers

### P0A-00 Execution Harness

Issue：#95

目标：提供真实、可复现的 Go 1.27.x execution environment。

PASS：workflow/job 有真实 runner，能看到 checkout/setup-go/gofmt/go test steps；`steps=[]`、`runner_id=0` 不构成代码 PASS/FAIL Evidence。

### P0A-01 Semantic Fact Repository V3 Base

Issue：#87 / PR #94

分类：REUSE + EXTEND + REVALIDATE。

对应：TP-03，兼顾 TP-24 的底层 responsibility persistence。

先验证现有 V11 factstore，再只做 V3 必需的最小 persistence delta。Goal Guard runtime 不塞入 factstore。

PASS：现有 migration/crash/provenance/current-truth/responsibility/snapshot/object tests 真实执行 PASS；V3 semantic families 能以明确 contract 持久化、恢复和追踪。

### P0A-02 Goal Guard / Admission / Drift / Blocking

新 Implementation Item。

对应：TP-21 / TP-22。

能力：

- Goal Contract revision；
- Work/Action Admission；
- ALLOW / DEFER / BLOCK / HUMAN AUTHORITY REQUIRED；
- Blocking Boundary；
- Allowed Work Set；
- Drift Assessment；
- freeze expansion → replan → resume；
- Deferred Work Candidate；
- crash/restart recovery。

PASS：out-of-scope valuable work 被 DEFER；blocker 只阻断依赖项；mutation 前存在 durable Admission Decision；Human 不成为普通 continue 按钮。

### P0A-03 Requirement Realization Index

新 Implementation Item。

对应：TP-23。

必须可查询：

`Requirement → mechanism → Evidence → Validation → Acceptance`

至少覆盖 deterministic enforcement / Owner review / runtime Evidence validation 三类 Requirement。

### P0A-04 Responsibility / Resource Attribution

Issue：#93。

对应：TP-24。

在现有 RelationFact / ResponsibilityFact 上实现：

- Responsibility Write Validator；
- Projection Guard；
- managed resource / resource owner；
- lifecycle/packaging/failure/data/authority boundary；
- cross-artifact consistency；
- metamorphic tests。

### P0A-05 Native Agent Loop + Guard Integration

Issue：#88。

对应：TP-11 / TP-12 部分。

V1 能力保留，并新增：

- proposal != authorization；
- 每次 mutation/tool action 前调用 Admission；
- blocker/allowed-work aware execution；
- model/session restart 不丢 Goal Guard state；
- Result/Evidence 不自我升级为 Acceptance。

### P0A-06 Provider Router + Runtime Binding

Issue：#89。

对应：TP-04 / TP-25。

至少覆盖 cloud / enterprise gateway / localhost-private endpoint；能力路由统一，但 runtime/lifecycle/resource owner 独立保存。

### P0A-07 MCP Interop + Protocol Refresh

Issue：#90。

对应：TP-06；后续治理包裹对应 TP-07。

必须覆盖 official Go SDK、2026-07-28 negotiation/stateless path、stdio/Streamable HTTP；deprecated roots/sampling/logging 不作为 core dependency。

### P0A-08 Desktop ↔ Runtime + Resource Governor

Issue：#91。

对应：TP-02 / TP-24 部分。

除 IPC/packaging 外，增加 managed resource registry、resource attribution、background execution visibility、concurrency/resource governor。

### P0A-09 Qt License / LTS / Supply Chain

Issue：#92。

对应：TP-20。

资料准备可与 P0A 主链并行；最终 PASS 需要结合真实 Desktop packaging。

## 3. Phase 0B — Product Workbench / IDE / MCP Governance

保留 WBS V1 的：

- Product Workbench ↔ IDE Bridge — TP-01；
- MCP Governance Wrapper — TP-07；
- HyAgent as MCP Server — TP-09；
- Git / worktree / LSP / DAP reuse — TP-13。

新增要求：所有 mutation path 必须经过 P0A Goal Guard / Authority / Evidence contracts。

## 4. Phase 0C — Qualification / Durability / Independent Validation

保留：

- Model Qualification — TP-05；
- Framework Adapter Boundary — TP-11；
- Local Durability / Temporal Threshold — TP-12；
- Playwright Validation — TP-14；
- Provider-managed vs HyAgent-managed MCP — TP-08。

新增：

### P0C-06 Engineering Solution / Feedback Impact Reconciliation

对应：TP-26。

验证 Solution Candidate → Evaluation → Accepted Solution → Technology Binding，以及 Feedback Evidence → Impact Reconciliation → Authority → accepted change。

## 5. MVS-01

单机 MVS 继续保持，但新增必须可见/可验证：

- 当前 Goal Contract；
- 当前 Allowed Work Set / blocker；
- scope drift / freeze / replan 状态；
- Requirement Realization；
- Human Attention 只显示真正需要 Human Authority 的事项；
- Responsibility/Resource projection 不混淆；
- current state 不依赖聊天上下文恢复。

## 6. Phase 0D — Team / Enterprise

保留 WBS V1 Team/Enterprise 路线：A2A、Semantic Sync、Team Server、OCI/ORAS、Sigstore/Cosign、offline wrapper。

V3 新 semantic facts 进入 Shared Truth 时必须保持 Authority / provenance / conflict / payload-reference separation。

## 7. Current Dependency Graph

```text
P0A-00 #95 Runner
   ↓
P0A-01 #87 Factstore
   ├─────────────┐
   ↓             ↓
P0A-02 Guard   P0A-04 #93 Responsibility/Resource
   ↓             │
P0A-03 Req Realization
   ↓
P0A-05 #88 Agent Loop
   ↓
P0A-06 #89 Provider
   ↓
P0A-07 #90 MCP
   ↓
P0A-08 #91 Desktop/Runtime
   ↓
P0B/P0C → MVS
```

P0A-09 #92 可以并行资料准备。

## 8. Current Blocker / Allowed Work Set

当前 #95 仍是主执行链硬阻断。

**BLOCKED：**真实 Go test Acceptance、#94 merge、依赖 #87 PASS 的 runtime implementation。

**ALLOWED：**WBS/Issue 重排、#87 V3 delta review、#92 licensing freshness、#96 dogfooding治理、runner 恢复。

如果 #95 持续存在且 Allowed Work Set 已耗尽，应明确请求 Human 恢复 runner，而不是制造新的静态工作。

## 9. Stop Conditions

每个 Implementation Item 必须同时具备：

- bounded scope；
- upstream mapping；
- reproducible Evidence；
- explicit PASS/FAIL；
- blocker boundary；
- stop condition。

当 Evidence 缺失且没有新的 allowed action 时停止；当真实 Evidence 暴露缺陷时才扩大修复范围。

## 10. Current Entry

当前执行入口：

1. 完成 WBS V2 / issue replan；
2. #87 / PR #94 V3 delta review；
3. 并行完成 #92 可独立资料准备；
4. 主链等待 #95 runner 恢复；
5. runner 恢复后，第一条真实执行仍是 #87 factstore proof，而不是跳到后续 Agent 功能。
