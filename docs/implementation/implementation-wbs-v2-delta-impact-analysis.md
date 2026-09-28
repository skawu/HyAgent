# HyAgent Implementation WBS V2 — Delta Impact Analysis

> 状态：**OWNER COMPLETE**  
> 上游：Product V5 / Architecture V3 / Detailed Design V2 / Technology Selection V3 — ALL PASS  
> 历史 WBS：`implementation-wbs-v1.md` — historical execution plan  
> 原则：**历史实现是 Evidence，不是 current authorization；先分类，再恢复执行。**

## 1. 总结

Technology V3 没有推翻实现主干，但改变了 Phase 0 的依赖图与 Acceptance Gate。

历史 WBS V1 不能直接继续，原因是新增了必须在 Agent 大规模执行前成立的系统契约：

- Goal Contract / Admission / Drift Guard；
- Blocking Boundary / Allowed Work Set / Deferred Work；
- Requirement Realization；
- Responsibility / Resource Attribution；
- Provider Runtime Binding；
- Engineering Solution / Feedback Impact Reconciliation。

因此形成 WBS V2，而不是修改历史 WBS V1 的语义。

## 2. Existing Items 分类

| Existing | V2 分类 | Current Result | V3 Delta |
|---|---|---|---|
| #87 P0A-02 Semantic Fact Repository / PR #94 | **REUSE + EXTEND + REVALIDATE** | 保留全部实现；不得自动 PASS | 现有 factstore 可复用，但需承载 V3 semantic families / traceability；先取得真实 runner Evidence，再做最小 delta，不允许继续无界 schema 膨胀 |
| #88 P0A-05 Native Agent Loop | **REUSE + EXTEND** | BLOCKED | 增加 deterministic Goal Guard integration；proposal != authorization；crash/restart 后 guard state 可恢复 |
| #89 P0A-03 Provider Router | **REUSE + EXTEND** | BLOCKED | 增加 Provider Runtime Binding；endpoint location 不推导 lifecycle/resource owner；覆盖 TP-25 |
| #90 P0A-04 MCP | **REUSE + EXTEND / REFRESH** | BLOCKED | 升级到 MCP 2026-07-28 negotiation/stateless path；不得依赖 deprecated roots/sampling/logging |
| #91 P0A-01 Desktop ↔ Runtime | **REUSE + EXTEND** | BLOCKED | 增加 managed resource registry、Resource Governor、resource attribution、background execution state |
| #92 P0A-06 Qt License/LTS | **REUSE AS-IS + FRESHNESS UPDATE** | PREP ALLOWED / final gate blocked by Desktop PoC | Qt 6.8 LTS 继续有效；需明确商业许可 vs LGPL 路线、LTS patch 获取、SBOM/notices |
| #93 Responsibility Boundary Gate | **REUSE + EXTEND** | BLOCKED | 提升为 TP-24 Responsibility / Resource Attribution；与 managed resource / provider binding 共用 current responsibility truth |
| #95 Actions Runner | **REUSE AS SUPPORT BLOCKER** | HUMAN ACTION REQUIRED | 仍是所有真实 Go Execution Evidence 的基础设施硬阻断 |
| #96 Continuous Execution Dogfood | **REUSE + PRODUCTIZE** | ACTIVE | 其缺陷由 TP-21/22 Goal Guard/Allowed Work Set 直接承接 |

强制 RETIRE：**0**。

## 3. #87 / PR #94 V3 Delta Review

### 3.1 可复用部分

PR #94 已经形成：

- SQLite/WAL/FTS5；
- generic Fact / FactRelation；
- RelationFact / ResponsibilityFact 分型；
- provenance fail-closed；
- Current Truth；
- KNOWN / UNKNOWN / CONFLICT；
- append-only responsibility history；
- snapshot / content-addressed objects；
- migration / crash / semantic invariant tests。

这些与 Technology V3 不冲突，应保留。

### 3.2 当前不能宣称已经覆盖的 V3 能力

静态检查 PR head 当前 `types.go` / `schema.go`：

- schemaVersion 已到 **V11**；
- 未发现专门的 Goal Contract / Admission / Drift / Blocking / Requirement Realization schema contract；
- generic facts/relations 可以成为承载机制，但必须通过新的 runtime contract 与 tests 证明，不能因为“能存 JSON”就视为实现完成；
- Goal Guard 本身不属于纯 factstore，应作为独立 runtime component 实现。

因此 #87 不应继续无限扩展为整个 Governance Kernel。

### 3.3 状态漂移缺陷

当前存在可观测状态不一致：

- PR #94 body 仍写 Schema V8；
- #87 body 曾写 V10；
- PR head `schema.go` 实际为 V11。

这证明聊天/Issue/PR projection 会落后于 canonical implementation facts。WBS V2 要求状态投影在每个 Gate 变化后同步，并把该现象并入 #96 dogfooding。

## 4. 新增 Implementation Items

WBS V2 新增三个独立项，避免把所有 V3 责任继续塞进 #87：

1. **Goal Guard / Admission / Drift / Blocking / Deferred Work** — TP-21/22；
2. **Requirement Realization Index** — TP-23；
3. **Engineering Solution / Feedback Impact Reconciliation** — TP-26。

Responsibility / Resource Attribution 继续由 #93 承接；Provider Runtime Binding 由 #89 承接。

## 5. 新依赖顺序

```text
#95 Execution Harness / Runner
        ↓
#87 Factstore base execution proof + V3 minimal persistence delta
        ├──────────────┐
        ↓              ↓
Goal Guard          #93 Responsibility/Resource Attribution
        ↓              ↓
Requirement Realization
        ↓
#88 Native Agent Loop integration
        ↓
#89 Provider Router + Runtime Binding
        ↓
#90 MCP 2026-07-28 interop
        ↓
#91 Desktop/Runtime + Resource Governor
        ↓
MVS path
```

#92 Qt licensing/supply-chain research can proceed in parallel, but final release-readiness PASS remains dependent on actual Desktop packaging evidence.

## 6. Blocker / Allowed Work Set

当前 #95 仍未解除，因此：

### BLOCKED

- 把 #87 / PR #94 宣布 Engineering PASS；
- merge PR #94；
- 依赖 Go 1.27.x runner 的真实 test claims；
- 在未验证现有 factstore 前继续大规模堆叠 schema/runtime implementation。

### ALLOWED

- WBS V2 / Issue dependency replan；
- #87 V3 delta review；
- #96 dogfooding 状态同步；
- #92 Qt license/LTS/supply-chain 资料准备；
- 恢复 #95 runner 的 Human/infra 操作；
- 不依赖 runner 的外部生态 freshness 检查。

这正是 Blocking Boundary / Allowed Work Set 的 dogfooding 实践：**一个 runner blocker 不应让所有无关工作停止，也不能被绕过去伪造 Engineering PASS。**

## 7. Owner Conclusion

**PASS。**

WBS V2 可以形成并成为 current implementation plan。当前没有新的 Product/Architecture/Technology Human 决策；唯一会阻断主执行链的外部条件仍是 #95 的真实 runner 恢复。