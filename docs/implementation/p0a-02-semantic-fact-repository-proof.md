# P0A-02 Semantic Fact Repository — 实现与验证 Evidence

> Issue：#87  
> 分支：`impl/p0a-02-semantic-fact-repository`  
> Draft PR：#94  
> 状态：**IMPLEMENTED / VALIDATION PENDING**  
> 结论：**当前不得标记 PASS，不得解锁 #88/#93**

## 1. 目的

本文件记录 #87 当前已经实现的事实库能力、对应系统不变量、验证入口以及尚未取得的真实运行 Evidence。

核心目标不是“SQLite 能存数据”，而是证明 HyAgent 的历史事实、当前真值、provenance 与责任边界可以被可靠持久化、演进、恢复和验证，并从事实层阻断：

> **Relation Fact → Responsibility Fact 的隐式责任升级。**

## 2. 当前实现

代码位于：`runtime/hyagentd/internal/factstore/`。

### 2.1 SQLite 事实底座

已实现：

- versioned SQLite schema；
- **真实 v1 → v2 migration**；
- `foreign_keys=ON`；
- WAL；
- `synchronous=FULL`；
- busy timeout；
- FTS5 `fact_search`；
- generic Fact + provenance；
- Fact Relation；
- `current_facts` 当前真值物化指针；
- outbox / inbox 最小表结构。

Schema V1 建立基础事实、关系、责任、搜索和 outbox/inbox；Schema V2 独立引入 `current_facts`。`Open()` 顺序执行所有未应用 migration，而不是把新增表静默塞回历史 V1。

### 2.2 Current Truth

`ResolveCurrentFact` 在单一事务内完成：

1. append 新 Fact；
2. 写入 FTS；
3. 写入 provenance relations；
4. 更新 `current_facts` pointer。

任一步失败全部回滚。

因此历史 Fact 不被覆盖，Current Truth 也不依赖“最后一条记录”猜测。

### 2.3 Relation / Responsibility 分型

事实层分别保存：

- `RelationFact`：calls / connects / supports / available / deployed_at / integrated 等关系；
- `ResponsibilityFact`：ownership / installation owner / lifecycle owner / resource owner / failure domain / packaging / requirement level / authority / data boundary。

责任状态：

- `KNOWN`
- `UNKNOWN`
- `CONFLICT`

`PutRelationFact` 没有写入 Responsibility 表的路径。

`SetResponsibility` 要求：

- 所有责任写入必须具有 provenance；
- 无依据可以保持 `UNKNOWN`；
- `UNKNOWN → KNOWN` 需要 provenance；
- 已知责任发生变化时，必须显式 supersede 当前版本并提供 derivation rule；
- 其他互斥候选只记录为 `CONFLICT`，不能改变 Current Responsibility；
- 同一冲突候选重试不得制造重复历史；
- conflict history 与后续 accepted supersession 使用独立递增历史版本，不采用 latest-write-wins。

### 2.4 Content-addressed Object

已实现：

- SHA-256 digest；
- `.agents/objects/<prefix>/<digest>`；
- temp + rename 写入；
- 读取时重新校验 digest；
- 内容被篡改时返回明确错误。

### 2.5 Deterministic Snapshot

当前 snapshot 按稳定 key 排序导出并恢复：

- Facts；
- Fact Relations；
- **Current Facts**；
- Relation Facts；
- Responsibility history；
- Current Responsibility pointers。

Fact payload 在 import 前重新计算 digest，摘要不一致拒绝导入。

## 3. 自动化验证用例

测试入口：

```bash
cd runtime/hyagentd
go mod download
go test ./... -count=1 -v
```

CI 还要求：

```bash
test -z "$(gofmt -l .)"
```

测试代码当前覆盖：

| 验证 | 对应要求 |
|---|---|
| fresh database reaches schema v2 | migration baseline |
| **existing schema v1 → v2 and V1 Fact survives** | forward migration |
| WAL | crash/durability basis |
| FTS search | FTS5 |
| object tamper detection | content-addressed integrity |
| snapshot export/import | deterministic recovery |
| snapshot restore `current_facts` | Current Truth recovery |
| current fact transaction rollback | current truth + provenance atomicity |
| transaction rollback | no partial fact write |
| abrupt process exit + reopen | crash recovery |
| remote → localhost does not alter Ownership | INV-RB-02 |
| available=true does not resolve Resource Owner | INV-RB-04 / 06 |
| responsibility write without provenance rejected | write-time invariant |
| implicit known responsibility change becomes conflict | fail-closed |
| repeated same conflict is idempotent | stable Evidence identity |
| explicit accepted supersession succeeds after conflict | history + current truth evolution |

## 4. 当前验证状态

GitHub Actions workflow：`.github/workflows/factstore-proof.yml`。

已观测到多次 workflow 被 GitHub 创建，但 job 在任何 step 执行前结束。已明确检查的代表性运行包括：

- run `36379997182` / job `108793602821`；
- run `36380283573` / job `108794457562`；
- run `36381072377` / job `108796779517`。

共同 Evidence：

- `runner_id = 0`；
- `steps = []`；
- 没有 checkout / setup-go / gofmt / `go test` 执行记录。

因此这些 workflow 的 `failure` **不能解释为代码测试失败**；它只证明当前 CI 没有实际取得执行 runner。

当前会话执行环境也不能替代这份 Evidence：可用 Go 版本不是项目要求的 Go 1.27，并且不能取得本项目当前 SQLite module 依赖，因此没有形成可信的本地 `go test` PASS。

## 5. Owner 自审中已发现并修复的问题

### 5.1 Conflict version collision

初版 conflict 使用 `currentVersion + 1`；这样 conflict history 占用版本后，合法 supersession 仍可能试图写同一版本。

已改为：

`next history version = MAX(version) + 1`

并补充冲突后合法 supersession 测试。

### 5.2 Current Truth 未进入 snapshot

初版 snapshot 只恢复 Fact history，没有恢复 `current_facts`。

已补：

- snapshot export/import `current_facts`；
- round-trip 后 `CurrentFact(...)` 必须恢复到原 current fact 的测试。

### 5.3 Schema 变化没有形成真实 forward migration

初版在同一个 V1 SQL 中追加 `current_facts`，只能验证 fresh database，不能证明已有 V1 Workspace 可以安全升级。

已改为：

- `schemaVersion = 2`；
- V1 保持基础 schema；
- V2 独立创建 `current_facts`；
- migration runner 顺序执行未应用版本；
- 新增 V1 → V2 测试，并验证旧 V1 Fact 升级后仍存在。

## 6. 仍需取得的 PASS Evidence

#87 在以下 Evidence 完成前保持 VALIDATION PENDING：

1. 在 Go 1.27 环境真实执行完整 `gofmt` 与 `go test ./... -count=1 -v`；
2. fresh schema + v1→v2 migration PASS；
3. 所有责任边界自动化不变量测试 PASS；
4. crash recovery helper PASS；
5. FTS5 在所选 SQLite driver/build 中真实可用；
6. snapshot / current truth round-trip PASS；
7. Owner Review 无 P0/P1 问题；
8. 对任何实际测试失败做修复后重跑，而不是降低验收条件。

## 7. Gate

当前判断：

```text
Implementation       READY FOR EXECUTION VALIDATION
Execution Evidence   MISSING
Owner Acceptance     NOT PASSED
#87                  ACTIVE
PR #94               DRAFT / DO NOT MERGE
#88 / #93            BLOCKED
```

**代码存在不等于技术验证通过；没有实际执行 Evidence 时不得把 #87 标记 PASS。**
