# HyAgent Implementation WBS V2 — Delta Impact Analysis

> 状态：**OWNER COMPLETE / AMENDED 2026-09-28 — HISTORICAL PLANNING SNAPSHOT**（当前执行状态以 `docs/implementation/README.md` 与 `.agents/decisions/` 为准；文中 #92 的 Commercial Qt 路线已被 2026-10-09 决策取代）  
> 上游：Product V5 / Architecture V3 / Detailed Design V2 / Technology Selection V3 — ALL PASS  
> 历史 WBS：`implementation-wbs-v1.md` — historical execution plan  
> 原则：**历史实现是 Evidence，不是 current authorization；先分类，再恢复执行。**  
> Human Validation Policy：`HRE-20260928-027` — **LOCAL BUILD/TEST DEFAULT; WORKFLOW OPT-IN ONLY**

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

2026-09-28 Human 进一步明确：Machine Validation 默认通过本地构建/测试完成，不依赖 workflow/CI。此前 #95 runner 被当成主链 hard blocker 的判断已被新 Human policy supersede；该历史事实保留，但不再作为 current dependency。

## 2. Existing Items 分类

| Existing | V2 分类 | Current Result | V3 Delta |
|---|---|---|---|
| #87 P0A-01 Semantic Fact Repository / PR #94 | **REUSE + EXTEND + REVALIDATE** | ACTIVE / LOCAL RUN PENDING | 现有 factstore 可复用，但需承载 V3 semantic families / traceability；先取得真实本地 Go 1.27.x Evidence，再做最小 delta，不允许继续无界 schema 膨胀 |
| #88 P0A-05 Native Agent Loop | **REUSE + EXTEND** | BLOCKED | 增加 deterministic Goal Guard integration；proposal != authorization；crash/restart 后 guard state 可恢复 |
| #89 P0A-06 Provider Router | **REUSE + EXTEND** | BLOCKED | 增加 Provider Runtime Binding；endpoint location 不推导 lifecycle/resource owner；覆盖 TP-25 |
| #90 P0A-07 MCP | **REUSE + EXTEND / REFRESH** | BLOCKED | 升级到 MCP 2026-07-28 negotiation/stateless path；不得依赖 deprecated roots/sampling/logging |
| #91 P0A-08 Desktop ↔ Runtime | **REUSE + EXTEND** | BLOCKED | 增加 managed resource registry、Resource Governor、resource attribution、background execution state |
| #92 P0A-09 Qt License/LTS | **REUSE + ACCEPTED POLICY** | ACTIVE / Commercial Qt | Human 已选择 Commercial Qt；后续补 entitlement、packaging、SBOM/notices、patch intake、next-LTS Evidence |
| #93 Responsibility Boundary Gate | **REUSE + EXTEND** | BLOCKED BY #87 | 提升为 TP-24 Responsibility / Resource Attribution；与 managed resource / provider binding 共用 current responsibility truth |
| #95 Actions Runner | **RETIRED AS BLOCKER** | CLOSED / NOT PLANNED | workflow runner 不是默认验证依赖；仅保留历史 Evidence。未来只有 Human 明确要求 workflow 并完成 pipeline design 才可新建对应工作 |
| #96 Continuous Execution Dogfood | **REUSE + PRODUCTIZE** | ACTIVE | 其缺陷由 TP-21/22 Goal Guard/Allowed Work Set 直接承接；新增“Evidence semantics != execution transport”案例 |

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

曾存在可观测状态不一致：

- PR #94 body 写过 Schema V8；
- #87 body 曾写 V10；
- PR head `schema.go` 实际为 V11。

这证明聊天/Issue/PR projection 会落后于 canonical implementation facts。WBS V2 要求状态投影在每个 Gate 变化后同步，并把该现象并入 #96 dogfooding。

## 4. 新增 Implementation Items

WBS V2 新增三个独立项，避免把所有 V3 责任继续塞进 #87：

1. **#100 Goal Guard / Admission / Drift / Blocking / Deferred Work** — TP-21/22；
2. **#101 Requirement Realization Index** — TP-23；
3. **#102 Engineering Solution / Feedback Impact Reconciliation** — TP-26。

Responsibility / Resource Attribution 继续由 #93 承接；Provider Runtime Binding 由 #89 承接。

`HRE-20260928-027` 还新增一条必须被 #100/#101 系统化验证的规则：Evidence Requirement 与 Execution Transport Binding 分离；LOCAL 是当前默认授权路径，WORKFLOW 需要 Human explicit authority + pipeline design。

## 5. 新依赖顺序

```text
Local Execution Harness
        ↓
#87 Factstore base local execution proof + V3 minimal persistence delta
        ├──────────────┐
        ↓              ↓
#100 Goal Guard     #93 Responsibility/Resource Attribution
        ↓              ↓
#101 Requirement Realization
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

#92 Qt licensing/supply-chain work can proceed in parallel；Commercial Qt route 已由 Human 接受，最终 release-readiness PASS 仍依赖 actual Desktop packaging / entitlement Evidence。

## 6. Blocker / Allowed Work Set

### 当前真实 blocker

#95 已退休。当前主链只缺 #87 在目标 HEAD 上的真实本地 Go 1.27.x Execution Evidence。

### BLOCKED

- 在本地 Evidence 完整前把 #87 / PR #94 宣布 Engineering PASS；
- merge PR #94；
- 在未验证现有 factstore 前继续大规模堆叠 schema/runtime implementation。

### ALLOWED / NEXT

- Executor 在本地工作树运行 #87 V11 全量测试；
- PASS 后实现 V3 minimum persistence delta 并本地重测；
- FAIL 时只修复 Evidence 暴露的确定性缺陷；
- #92 Commercial Qt release-readiness Evidence 可并行准备；
- #96 dogfooding 持续验证 blocker boundary / state projection / validation transport。

这次本身是 Blocking Boundary 的 dogfooding纠正：**workflow runner 不可用不应阻断可以通过已授权本地路径产生的等价 Machine Evidence。**

## 7. Owner Conclusion

**PASS / AMENDED。**

WBS V2 继续作为 current implementation plan。当前没有新的 Product/Architecture/Technology Human 决策等待；主执行链下一步是 #87 本地真实验证，而不是恢复 workflow runner。
