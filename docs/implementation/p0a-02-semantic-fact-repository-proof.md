# P0A-02 Semantic Fact Repository — 实现与验证 Evidence

> Issue：#87  
> 分支：`impl/p0a-02-semantic-fact-repository`  
> Draft PR：#94  
> Support Blocker：#95  
> 状态：**IMPLEMENTED / VALIDATION PENDING**  
> Static Owner Review：**CONTINUING / NO ACCEPTANCE YET**  
> 结论：**当前不得标记 PASS，不得解锁 #88/#93**

> **Reconciliation note（#117 integration refresh）**：本文件是 #87 unit 的**原始实现/验证 evidence**。
> 其上方的「状态 / Static Review / 结论」块与 §7 Gate 表反映**撰写当时**的状态，已被后续接受事实取代，
> 仅作溯源保留，不构成当前状态声明。
> 当前状态权威：`docs/implementation/README.md` —— #87 = **ENGINEERING ACCEPTED / INTEGRATED**（PR #118 已合并，merge `8e630c5`）；
> #100 / #93 / #101 = **HOLD — PRODUCT IMPLEMENTATION NOT STARTED**；#88 / #89 / #90 / #91 = BLOCKED。
> 集成载体：#117 授权的 replacement integration PR（原 PR #110 已在其建立并验证后标记 superseded）。
> 本文件的验收口径（§3 / §6）与技术证据（§2 / §5）继续有效。

## 1. 目的

#87 不是验证“SQLite 能存数据”，而是验证 HyAgent 的历史事实、Current Truth、provenance、Relation / Responsibility 分型、迁移、恢复和检索能够在单机事实底座上可靠成立。

当前必须系统阻断三类错误：

> **Relation Fact ≠ Responsibility Fact。**

> **LLM / Candidate inference 不能因为是第一个候选值，就成为 KNOWN Current Responsibility。**

> **Current Truth 是历史事实的受控投影，不是 latest-write-wins。**

## 2. 当前实现

代码：`runtime/hyagentd/internal/factstore/`

基础能力：SQLite、foreign keys、WAL、`synchronous=FULL`、busy timeout、FTS5、Fact / FactRelation / RelationFact / ResponsibilityFact、`current_facts`、outbox / inbox、content-addressed objects、deterministic snapshot。

### 2.1 Schema V1 → V8

- **V1**：基础 Fact / Relation / Responsibility / FTS / outbox / inbox；
- **V2**：增加 `current_facts`；
- **V3**：KNOWN Responsibility accepted-basis Gate；
- **V4**：basis source + structured/derived derivation rule + relation provenance；
- **V5**：generic Fact provenance；禁止 CONFLICT 成为 Current Responsibility；
- **V6**：provenance 必须是非空结构化 JSON；
- **V7**：Current Truth type/scope 投影、identity、append-only、current pointer controlled evolution；
- **V8**：Responsibility state/value 与历史 lineage 不变量。

历史 migration 一旦形成不回写；规则增强只能新增 migration。Migration runner 要求最终 registry version 与 `schemaVersion` 完全一致。

### 2.2 Current Truth

`ResolveCurrentFact` 在单一事务中追加新 Fact、写 FTS、写 provenance relation、移动 current pointer；任一步失败全部回滚。

V7 后进一步保证：

- current `kind == Fact.Type`；
- current `scope == Fact.Scope`；
- current identity 不允许原地偷换；
- current pointer 不允许直接删除；
- 历史 Fact 保留，变化通过追加历史 + 移动投影表达。

### 2.3 Relation / Responsibility

稳定规则：

- Relation mutation 没有修改 Responsibility Current Truth 的路径；
- 无充分责任依据时保持 `UNKNOWN`；
- `UNKNOWN` 不允许携带已经解析的责任 value；
- `KNOWN / CONFLICT` 必须有明确 value；
- Candidate / LLM inference 不能 seed 首个 KNOWN；
- KNOWN basis 必须有 source；
- structured / derived basis 形成 KNOWN 时必须有 `derivation_rule_id`；
- CONFLICT 不能成为 current；
- conflict history 只追加，不移动 current；
- accepted supersession 必须显式指向仍有效的非 CONFLICT 历史责任；
- responsibility history version 必须连续，不能伪造版本断层或不存在的 supersedes parent。

因此合法历史可以是：

```text
v1 KNOWN(current=enterprise)
  ↓
v2 CONFLICT(candidate=hyagent, supersedes v1)
  ↓
v3 KNOWN(accepted=hyagent, supersedes v1)

current: v1 → v3
```

冲突 v2 被永久保留，但从未成为 Current Truth。

### 2.4 Provenance 与历史不可篡改

Fact、FactRelation、RelationFact、ResponsibilityFact 都要求 provenance，并在 API、snapshot import、migration guard、SQLite trigger 多层 fail-closed。

V6 进一步拒绝 `{ }`、`[ ]`、非法 JSON 和标量等“形式有值、实际无结构化来源”的 provenance。

V7 对 `facts / fact_relations / relation_facts / responsibility_facts` 建立 append-only storage guard，禁止 UPDATE / DELETE 历史事实。

### 2.5 Snapshot / Import

Snapshot 恢复 Facts、Fact Relations、Current Facts、Relation Facts、Responsibility history、Current Responsibility pointers。

Import 不得绕过：

- payload digest；
- provenance；
- responsibility state/value/basis；
- responsibility history lineage；
- Current Fact type/scope projection；
- Current Responsibility conflict guard。

失败必须事务回滚，不能留下部分事实。

### 2.6 Content-addressed Object

已实现 canonical lowercase SHA-256、路径投影校验、traversal rejection、temp + rename、读取时 digest 重校验、tamper detection、相同 payload 并发写入幂等测试。

## 3. 自动化验证范围

验证命令（Issue #104 起，每条验证命令都必须经过
`command resolution → process invocation → exit-code validation → stdout/stderr capture → semantic assertion evaluation`；
只有 binary resolved ∧ process started ∧ exit status accepted ∧ semantic assertion satisfied 同时成立才允许 PASS）：

```bash
cd runtime/hyagentd
python ../../tools/execution/validation_result.py --assert exit-zero    -- go mod download
python ../../tools/execution/validation_result.py --assert empty-output -- gofmt -l .
python ../../tools/execution/validation_result.py --assert exit-zero    -- go test ./... -count=1 -v
```

分类器状态与退出码：`PASS`(0) / `ASSERTION_FAILED`(2，formatter 子类型 `FORMAT_DIRTY`) /
`COMMAND_FAILED`(3) / `TOOL_NOT_FOUND`(4)。

被禁止的旧写法（Issue #104）：`test -z "$(gofmt -l .)"`。
`gofmt` 不存在时命令替换产出空串，`test -z ""` 成功，于是"检查根本没执行"被读成"检查通过"。
空输出只有在 binary resolved ∧ process started ∧ exit status accepted 之后才允许参与判定，
`TOOL_NOT_FOUND` / `COMMAND_FAILED` 既不得降级为普通断言失败，更不得成为 PASS。

#104 符合性证据：`python tools/execution/conformance_104_command_result.py`（Case A–D + 原始 false-PASS 复现，8/8）。

当前测试代码覆盖：

| 验证 | 目的 |
|---|---|
| fresh DB schema v8 | migration baseline |
| V1 → V8 且旧 Fact 保留 | forward migration |
| V2→V3 invalid KNOWN rollback | responsibility basis |
| V3→V4 missing derivation rollback | derivation basis |
| V4→V5 missing provenance / conflict-current rollback | traceability/current |
| V5→V6 empty structured provenance rollback | provenance structure |
| V6→V7 mismatched current projection rollback | Current Truth projection |
| V7→V8 broken responsibility lineage rollback | responsibility history |
| WAL / FTS5 | durability/search |
| rollback / abrupt exit + reopen | crash recovery |
| snapshot round-trip / current truth restore | recovery |
| snapshot invalid current projection rejected | import invariant |
| snapshot CONFLICT-as-current rejected | responsibility current |
| snapshot broken responsibility lineage rejected atomically | history integrity |
| remote→localhost does not change Ownership | Relation ≠ Responsibility |
| available=true does not resolve Resource Owner | Relation ≠ Responsibility |
| Candidate cannot seed KNOWN | Authority boundary |
| structured fact without derivation rule rejected | derived responsibility |
| UNKNOWN with resolved value rejected | state/value invariant |
| first CONFLICT / bad supersedes / version gap rejected | lineage invariant |
| historical semantic tables reject UPDATE/DELETE | append-only |
| current pointer identity mutation/delete rejected | controlled evolution |
| object canonical/tamper/concurrent write | object integrity |
| Workspace→Product→Requirement→Goal→Outcome→Execution→Result→Validation | core semantic chain |

## 4. 当前执行验证状态

GitHub Actions workflow：`.github/workflows/factstore-proof.yml`，Go `1.27.1`。

已检查的多个 run 均出现同一模式：workflow 能创建，但 job 没有实际 steps。代表性 Evidence：

- `36379997182 / 108793602821`
- `36380283573 / 108794457562`
- `36381072377 / 108796779517`
- `36382119927 / 108799867109`
- `36383045048 / 108802586205`
- `36384442166 / 108806755192`

共同状态：没有 checkout / setup-go / gofmt / dependency / `go test` 实际执行记录。

因此这些 workflow `failure`：

- **不是代码测试失败 Evidence**；
- **也不是 PASS Evidence**；
- 只证明 #95 当前仍阻断真实 runner execution。

当前会话环境只有 Go 1.23.2，且没有 Go 1.27 toolchain / `modernc.org/sqlite` module cache；禁止降低项目 Go 基线来制造伪 PASS。

## 5. Owner 静态 Review 已发现并修复

截至 V8，至少处理：

1. conflict version collision；
2. current truth snapshot gap；
3. duplicate conflict history；
4. fake forward migration；
5. snapshot invariant bypass；
6. object path projection；
7. core semantic relation coverage gap；
8. first-write responsibility hole；
9. migration immutability violation；
10. legacy truth laundering；
11. structured-fact overreach；
12. relation provenance runtime/import inconsistency；
13. schemaVersion / migration registry drift；
14. generic Fact provenance bypass；
15. CONFLICT-as-current hole；
16. structurally-empty provenance bypass；
17. Current Truth wrong type/scope projection；
18. current pointer identity mutation/delete；
19. historical semantic UPDATE/DELETE；
20. content-addressed object canonical/concurrency boundary；
21. UNKNOWN 携带已解析责任值；
22. responsibility history version gap；
23. supersedes 指向不存在或 CONFLICT parent；
24. first responsibility 为 CONFLICT 的伪历史。

静态 Review **仍未宣布收敛**；发现新的 P0/P1 继续修，不因 #95 阻断而提前接受。

## 6. PASS Evidence 尚缺

#87 必须同时满足：

1. Go 1.27.1 环境真实执行 gofmt + complete tests；
2. V1→V8 与所有分段 fail-closed migration tests PASS；
3. responsibility / relation / provenance / lineage / append-only / current projection invariants PASS；
4. crash recovery PASS；
5. FTS5 PASS；
6. snapshot / current truth / semantic relation round-trip PASS；
7. object integrity / concurrent immutable write PASS；
8. 最终 Owner Review 无 P0/P1；
9. 任一真实测试失败先修复并重跑，禁止降低标准。

## 7. Gate

```text
Implementation       READY FOR EXECUTION VALIDATION
Static Owner Review  CONTINUING / NO ACCEPTANCE YET
Execution Evidence   MISSING
Owner Acceptance     NOT PASSED
#87                  ACTIVE
PR #94               DRAFT / DO NOT MERGE
#95                  SUPPORT BLOCKER
#88 / #93            BLOCKED
```

**代码存在不等于技术验证通过；没有实际执行 Evidence 时不得把 #87 标记 PASS。**
