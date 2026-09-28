# P0A-02 Semantic Fact Repository — 实现与验证 Evidence

> Issue：#87  
> 分支：`impl/p0a-02-semantic-fact-repository`  
> Draft PR：#94  
> Support Blocker：#95  
> 状态：**IMPLEMENTED / VALIDATION PENDING**  
> 结论：**当前不得标记 PASS，不得解锁 #88/#93**

## 1. 目的

本文件记录 #87 已实现的事实库能力、系统不变量、验证入口以及尚未取得的真实运行 Evidence。

核心目标不是“SQLite 能存数据”，而是证明 HyAgent 的历史事实、当前真值、provenance 与责任边界可以可靠持久化、演进、恢复和验证，并在系统层阻断：

> **Relation Fact ≠ Responsibility Fact。**

以及更强的不变量：

> **LLM / Candidate inference 不能因为是某个责任维度看到的第一个值，就成为 KNOWN Current Responsibility。**

> **Current Truth 是历史事实的受控投影，不是 latest-write-wins。**

## 2. 当前实现

代码位于：`runtime/hyagentd/internal/factstore/`。

### 2.1 SQLite 事实底座

已实现：

- versioned SQLite schema；
- `foreign_keys=ON`；
- WAL；
- `synchronous=FULL`；
- busy timeout；
- FTS5 `fact_search`；
- generic Fact + provenance；
- Fact Relation；
- `current_facts` 当前真值物化指针；
- outbox / inbox 最小表结构。

当前 schema：

- **V1**：基础 Fact、FactRelation、RelationFact、ResponsibilityFact、搜索、outbox/inbox；
- **V2**：独立增加 `current_facts`；
- **V3**：增加 Responsibility accepted-basis Gate，并对旧 V2 KNOWN responsibility 做 fail-closed migration guard；
- **V4**：accepted basis 必须有明确 source；`structured_fact / derived_rule` 形成 KNOWN 时必须有显式 derivation rule；FactRelation / RelationFact provenance 增加 storage guard；
- **V5**：generic Fact provenance 增加 migration/storage guard；禁止 `CONFLICT` 被投影为 Current Responsibility；
- **V6**：把 provenance 从简单字符串判空提升为“非空结构化 JSON”，覆盖 Fact、FactRelation、RelationFact、ResponsibilityFact；
- **V7**：Current Truth 投影必须与被引用 Fact 的 type/scope 一致；历史语义表 append-only；Current pointer identity 不允许被原地改写/删除；增加语义 identity/storage guard。

Migration runner 顺序执行所有未应用版本，并检查最终版本必须等于 `schemaVersion`，防止“版本号已升级但 migration 未进入执行链”的静默漂移。

### 2.2 Current Truth

`ResolveCurrentFact` 在单一事务内完成：

1. append 新 Fact；
2. 写入 FTS；
3. 写入 provenance relations；
4. 更新 `current_facts` pointer。

任一步失败全部回滚。

V7 进一步要求：

- `kind` 必须等于被引用 Fact 的 `fact_type`；
- `scope` 必须一致；
- 当前指针自身的 identity 不允许通过 UPDATE 偷换；
- 不允许直接 DELETE 当前指针，必须通过 materialize 新 current fact 演进；
- 历史 Fact 保留，Current Truth 只移动投影。

因此历史事实不会因“当前值变化”被覆盖。

### 2.3 Relation / Responsibility 分型

事实层分别保存：

- `RelationFact`：calls / connects / supports / available / deployed_at / integrated 等关系；
- `ResponsibilityFact`：ownership / installation owner / lifecycle owner / resource owner / failure domain / packaging / requirement level / authority / data boundary。

责任状态：`KNOWN / UNKNOWN / CONFLICT`。

稳定规则：

- Relation mutation 没有修改 Responsibility current truth 的路径；
- 所有责任写入必须有 provenance；
- 没有充分依据时保持 `UNKNOWN`；
- KNOWN responsibility 只允许来自合格 basis；
- 合格 basis 必须标识实际 `source`；
- `candidate / LLM inference` 不能作为首次 KNOWN responsibility；
- `structured_fact / derived_rule` 若形成 KNOWN，必须具有显式 `derivation_rule_id`；
- 已知责任变化必须显式 supersede 当前版本；
- 互斥候选记录为 `CONFLICT`，不能改变 Current Responsibility；
- `CONFLICT` 在数据库投影层也不能成为 current；
- 同一冲突候选重试不得制造重复历史；
- conflict history 与 accepted supersession 共用单调历史版本，不采用 latest-write-wins。

当前允许形成 KNOWN responsibility 的 basis 类别：Human Evidence、已接受 Decision、有合法 derivation rule 的结构化事实、正式契约、已接受事实、有明确规则的合法派生。

后续 #93 负责进一步验证 provenance reference、derivation rule 与具体 responsibility dimension 的语义匹配，而 #87 负责先把存储层 fail-closed 不变量固定住。

### 2.4 Provenance 不变量

Fact、FactRelation、RelationFact、ResponsibilityFact 现在都要求 provenance。

防线包括：

- 正常 API 写入校验；
- snapshot import 校验；
- migration guard；
- SQLite trigger 兜底；
- V6 对 `{ }`、`[ ]`、非法 JSON、标量等“形式上有值但实际上没有结构化来源”的数据 fail-closed。

这消除了“运行时能写、恢复时不能导入”以及“绕过 API 直接 SQL 写入”的一致性漏洞。

### 2.5 历史不可篡改

V7 对历史语义表建立 append-only storage guard：

- `facts`；
- `fact_relations`；
- `relation_facts`；
- `responsibility_facts`。

禁止 UPDATE / DELETE 历史事实。变化通过追加新事实、supersession 和 current projection 表达。

### 2.6 旧数据迁移安全

- V3：V2 中缺少合格 basis 的 KNOWN responsibility 不允许被自动“洗白”；失败时保持 schema V2；
- V4：V3 中 structured/derived KNOWN 缺 derivation rule 或 source 时 fail-closed；
- V5：旧 Fact 缺 provenance 或 Current Responsibility 指向 CONFLICT 时 fail-closed；
- V6：结构化 provenance 为空/非法时 fail-closed；
- V7：Current Truth type/scope 投影不一致或历史 identity 非法时 fail-closed。

Migration 版本形成后不回写历史 migration；新增规则通过新版本演进。

### 2.7 Content-addressed Object

已实现：

- SHA-256；
- `.agents/objects/<prefix>/<digest>`；
- canonical 64-hex lowercase digest；
- traversal / non-canonical digest 拒绝；
- temp + rename；
- 读取时重新校验 digest；
- 内容篡改检测；
- 相同 payload 并发写入的幂等测试代码。

### 2.8 Deterministic Snapshot

Snapshot 按稳定 key 导出并恢复：

- Facts；
- Fact Relations；
- Current Facts；
- Relation Facts；
- Responsibility history；
- Current Responsibility pointers。

Import 会重新检查 payload digest、provenance、responsibility state/value/basis、Current Fact projection 以及 Current Responsibility projection；失败必须保持事务原子性，不允许 snapshot 成为绕过正常 Gate 的后门。

## 3. 自动化验证用例

执行入口：

```bash
cd runtime/hyagentd
go mod download
test -z "$(gofmt -l .)"
go test ./... -count=1 -v
```

当前测试代码覆盖至少包括：

| 验证 | 对应要求 |
|---|---|
| fresh database reaches schema v7 | migration baseline |
| V1 → V7 且旧 Fact 保留 | forward migration |
| V2 → V3 不合格 KNOWN responsibility 失败回滚 | legacy responsibility guard |
| V3 → V4 structured KNOWN 无 derivation rule 失败回滚 | responsibility derivation guard |
| V4 → V5 Fact 无 provenance / CONFLICT current 失败回滚 | traceability/current guard |
| V5 → V6 结构化空 provenance 失败回滚 | structured provenance guard |
| V6 → V7 mismatched current projection 失败回滚 | current truth projection guard |
| migration registry == schemaVersion | migration completeness |
| WAL | crash/durability basis |
| FTS search | FTS5 |
| canonical digest / traversal / uppercase rejection | object path safety |
| concurrent same-object write idempotency | immutable object concurrency |
| object tamper detection | content-addressed integrity |
| snapshot export/import | deterministic recovery |
| snapshot restore `current_facts` | Current Truth recovery |
| invalid responsibility snapshot import rejected | import invariant |
| snapshot cannot project CONFLICT as current responsibility | current responsibility guard |
| snapshot cannot project Evidence as Current Requirement | current fact projection guard |
| current fact transaction rollback | current truth + provenance atomicity |
| historical tables reject UPDATE/DELETE | append-only invariant |
| current pointer identity mutation/delete rejected | controlled evolution |
| transaction rollback | no partial fact write |
| abrupt process exit + reopen | crash recovery |
| remote → localhost does not alter Ownership | relation ≠ responsibility |
| available=true does not resolve Resource Owner | relation ≠ responsibility |
| responsibility write without provenance rejected | write-time invariant |
| LLM candidate cannot seed first KNOWN responsibility | responsibility authority invariant |
| structured fact without derivation rule cannot become KNOWN responsibility | derivation invariant |
| Fact / FactRelation / RelationFact empty provenance rejected | provenance invariant |
| implicit known responsibility change becomes conflict | fail-closed |
| repeated same conflict is idempotent | stable Evidence identity |
| explicit accepted supersession succeeds after conflict | history + current truth evolution |
| Workspace→Product→Requirement→Goal→Outcome→Execution→Result→Validation relation round-trip | core semantic chain |

## 4. 当前执行验证状态

GitHub Actions workflow：`.github/workflows/factstore-proof.yml`，Go 版本固定为 `1.27.1`。

多个 workflow run 能被 GitHub 创建，但 job 在任何实际 step 执行前结束。代表性 Evidence 包括：

- run `36379997182` / job `108793602821`；
- run `36380283573` / job `108794457562`；
- run `36381072377` / job `108796779517`；
- run `36382119927` / job `108799867109`；
- run `36383045048` / job `108802586205`；
- run `36384442166` / job `108806755192`。

最新检查仍是 `steps=[]`，没有 checkout / setup-go / gofmt / dependency / `go test` 的实际执行记录。因此这些 workflow `failure`：

- **不是代码测试失败 Evidence**；
- **也不是 PASS Evidence**；
- 只证明当前 GitHub Actions 执行入口没有取得实际 runner/step execution。

已单独建立 #95 Support Blocker。

当前会话环境只有 Go 1.23.2，没有 Go 1.27 toolchain，也没有所需 `modernc.org/sqlite` module cache；不能把降低 Go 版本或缺依赖的临时运行冒充正式验证。

## 5. Owner 静态 Review 已发现并修复

截至 schema V7，已发现并处理：

1. Conflict version collision；
2. Current Truth snapshot gap；
3. Conflict retry duplication；
4. Fake migration；
5. Import invariant bypass；
6. Object path projection；
7. Core semantic coverage gap；
8. First-write responsibility hole；
9. Migration immutability violation；
10. Legacy truth laundering；
11. Structured-fact overreach；
12. FactRelation runtime/import provenance 不一致；
13. schemaVersion / migration registry 静默失配风险；
14. generic Fact provenance import/storage bypass；
15. `CONFLICT` 被错误投影为 Current Responsibility 的风险；
16. provenance 仅做文本判空导致 `{ }` 等空结构穿透；
17. Current Truth 可错误指向不同 fact type/scope 的风险；
18. Current pointer identity 原地修改/删除破坏历史演进；
19. 历史语义表可 UPDATE/DELETE 的篡改风险；
20. content-addressed object canonical/concurrent write 边界。

## 6. 仍需取得的 PASS Evidence

#87 在以下 Evidence 完成前保持 VALIDATION PENDING：

1. 在 Go 1.27.1 环境真实执行完整 gofmt + `go test ./... -count=1 -v`；
2. V1→V7 与所有分段 fail-closed migration tests PASS；
3. responsibility / relation / provenance / append-only / current projection 不变量全部 PASS；
4. crash recovery helper PASS；
5. FTS5 在所选 SQLite driver/build 中真实可用；
6. snapshot / current truth / semantic relation round-trip PASS；
7. object integrity / concurrent immutable write tests PASS；
8. Owner Review 无 P0/P1；
9. 任一真实测试失败先修复并重跑，禁止降低验收条件。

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
