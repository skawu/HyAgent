# P0A-02 Semantic Fact Repository — 实现与验证 Evidence

> Issue：#87  
> 分支：`impl/p0a-02-semantic-fact-repository`  
> Draft PR：#94  
> Support Blocker：#95  
> 状态：**IMPLEMENTED / VALIDATION PENDING**  
> 结论：**当前不得标记 PASS，不得解锁 #88/#93**

## 1. 目的

本文件记录 #87 已实现的事实库能力、系统不变量、验证入口以及尚未取得的真实运行 Evidence。

核心目标不是“SQLite 能存数据”，而是证明 HyAgent 的历史事实、当前真值、provenance 与责任边界可以可靠持久化、演进、恢复和验证，并从事实层阻断：

> **Relation Fact → Responsibility Fact 的隐式责任升级。**

以及更强的不变量：

> **LLM / Candidate inference 不能因为是某个责任维度看到的第一个值，就成为 KNOWN Current Responsibility。**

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

- **V1**：基础事实、关系、责任、搜索、outbox/inbox；
- **V2**：独立增加 `current_facts`；
- **V3**：增加 Responsibility accepted-basis Gate，并对旧 V2 KNOWN responsibility 做 fail-closed migration guard；
- **V4**：在不回写 V3 的前提下继续收紧：accepted basis 必须有明确 source，`structured_fact / derived_rule` 要形成 KNOWN 必须有显式 derivation rule，同时对 FactRelation / RelationFact 空 provenance 增加 storage trigger 兜底。

Migration runner 顺序执行所有未应用版本，并检查最终版本必须等于 `schemaVersion`，防止“版本号已经升级，但某个 migration 忘记进入执行列表”的静默漂移。

### 2.2 Current Truth

`ResolveCurrentFact` 在单一事务内完成：

1. append 新 Fact；
2. 写入 FTS；
3. 写入 provenance relations；
4. 更新 `current_facts` pointer。

任一步失败全部回滚。因此历史 Fact 不被覆盖，Current Truth 也不依赖“最后一条记录”猜测。

### 2.3 Relation / Responsibility 分型

事实层分别保存：

- `RelationFact`：calls / connects / supports / available / deployed_at / integrated 等关系；
- `ResponsibilityFact`：ownership / installation owner / lifecycle owner / resource owner / failure domain / packaging / requirement level / authority / data boundary。

责任状态：`KNOWN / UNKNOWN / CONFLICT`。

稳定规则：

- `PutRelationFact` 没有修改 Responsibility current truth 的路径；
- 所有责任写入必须有 provenance；
- 没有充分依据时允许保持 `UNKNOWN`；
- KNOWN responsibility 只允许来自合格 basis；
- 合格 basis 必须标识实际 `source`；
- `candidate / LLM inference` 不能作为首次 KNOWN responsibility；
- `structured_fact / derived_rule` 若要形成 KNOWN responsibility，必须具有显式 `derivation_rule_id`；
- 已知责任变化必须显式 supersede 当前版本；
- 互斥候选记录为 `CONFLICT`，不能改变 Current Responsibility；
- 同一冲突候选重试不得制造重复历史；
- conflict history 与 accepted supersession 共用单调历史版本，不采用 latest-write-wins。

当前允许形成 KNOWN responsibility 的 basis 类别：Human Evidence、已接受 Decision、有合法 derivation rule 的结构化事实、正式契约、已接受事实、有明确规则的合法派生。

V3/V4 同时在应用写入路径与 SQLite trigger / migration guard 层 fail-closed；后续 #93 再负责验证 provenance reference、derivation rule 与具体 responsibility dimension 是否语义匹配。

### 2.4 Relation provenance

`FactRelation` 与 `RelationFact` 现在使用一致规则：

- API 写入缺 provenance 时拒绝；
- snapshot import 缺 provenance 时拒绝；
- V4 trigger 对绕过 API 的直接 SQL 空 provenance 再做兜底。

这消除了“运行时能写、恢复时不能导入”的不一致。

### 2.5 旧数据迁移安全

- V3 不会把 V2 中缺少合格 basis 的 KNOWN responsibility 自动“洗白”；失败时整个 V3 回滚并保持 schema V2。
- V4 不会把 V3 中 `structured_fact / derived_rule` 但缺 derivation rule、或缺 source 的 KNOWN responsibility 静默继承；失败时整个 V4 回滚并保持 schema V3。

Migration 版本形成后不再通过改写旧 migration 偷偷改变已经存在 Workspace 的升级语义。

### 2.6 Content-addressed Object

已实现 SHA-256、`.agents/objects/<prefix>/<digest>`、temp + rename、canonical 64-hex digest 校验、读取时 digest 重校验、篡改检测和非 canonical path 拒绝。

### 2.7 Deterministic Snapshot

当前 snapshot 按稳定 key 排序导出并恢复 Facts、Fact Relations、Current Facts、Relation Facts、Responsibility history 与 Current Responsibility pointers。

Import 会重新检查 Fact payload digest、Relation / responsibility provenance、responsibility state/value 以及 KNOWN responsibility basis，不允许 snapshot 成为绕过正常写入 Gate 的后门。

## 3. 自动化验证用例

执行入口：

```bash
cd runtime/hyagentd
go mod download
test -z "$(gofmt -l .)"
go test ./... -count=1 -v
```

测试代码当前覆盖：

| 验证 | 对应要求 |
|---|---|
| fresh database reaches schema v4 | migration baseline |
| V1 → V4 且旧 Fact 保留 | forward migration |
| V2 含不合格 KNOWN responsibility 时 V3 fail-closed | legacy responsibility guard |
| V3 含 structured KNOWN 但无 derivation rule 时 V4 fail-closed | incremental migration guard |
| migration registry == schemaVersion | migration completeness |
| WAL | crash/durability basis |
| FTS search | FTS5 |
| canonical digest / traversal rejection | object path safety |
| object tamper detection | content-addressed integrity |
| snapshot export/import | deterministic recovery |
| snapshot restore `current_facts` | Current Truth recovery |
| invalid responsibility snapshot import rejected | import invariant |
| current fact transaction rollback | current truth + provenance atomicity |
| transaction rollback | no partial fact write |
| abrupt process exit + reopen | crash recovery |
| remote → localhost does not alter Ownership | INV-RB-02 |
| available=true does not resolve Resource Owner | INV-RB-04 / 06 |
| responsibility write without provenance rejected | write-time invariant |
| LLM candidate cannot seed first KNOWN responsibility | system responsibility invariant |
| structured fact without derivation rule cannot become KNOWN responsibility | relation/responsibility separation |
| FactRelation / RelationFact empty provenance rejected at API and DB | provenance invariant |
| implicit known responsibility change becomes conflict | fail-closed |
| repeated same conflict is idempotent | stable Evidence identity |
| explicit accepted supersession succeeds after conflict | history + current truth evolution |
| Workspace→Product→Requirement→Goal→Outcome→Execution→Result→Validation relation round-trip | core semantic chain |

## 4. 当前执行验证状态

GitHub Actions workflow：`.github/workflows/factstore-proof.yml`，Go 版本固定为 `1.27.1`。

此前多个 workflow run 在任何 step 执行前结束；代表性运行包括：

- run `36379997182` / job `108793602821`；
- run `36380283573` / job `108794457562`；
- run `36381072377` / job `108796779517`；
- run `36382119927` / job `108799867109`；
- run `36383045048` / job `108802586205`。

这些运行没有形成有效 Go execution Evidence：没有 checkout/setup-go/gofmt/go test 的实际步骤日志，已单独建立 #95 Support Blocker。

当前会话的容器环境为 Go 1.23.2，低于项目 Go 1.27 基线；同时容器不能直接访问私有 GitHub 仓库网络，因此不能把当前会话本地执行冒充正式 Go 1.27 branch checkout Evidence。

## 5. Owner 静态 Review 已发现并修复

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
12. FactRelation runtime/import provenance 规则不一致；
13. schemaVersion 与 migration registry 可能静默失配。

## 6. 仍需取得的 PASS Evidence

#87 在以下 Evidence 完成前保持 VALIDATION PENDING：

1. 在 Go 1.27.1 环境真实执行完整 gofmt + `go test ./... -count=1 -v`；
2. V1→V4、V2→V3 失败回滚、V3→V4 失败回滚 tests PASS；
3. responsibility basis / relation-responsibility / relation provenance 不变量全部 PASS；
4. crash recovery helper PASS；
5. FTS5 在所选 SQLite driver/build 中真实可用；
6. snapshot / current truth / semantic relation round-trip PASS；
7. Owner Review 无 P0/P1；
8. 任一真实测试失败先修复并重跑，禁止降低验收条件。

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
