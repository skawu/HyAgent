# P0A Goal Guard Implementation Contract V1

> WBS V2：P0A-02  
> Technology Proof：TP-21 / TP-22  
> 状态：READY AS IMPLEMENTATION CONTRACT / EXECUTION BLOCKED UNTIL FACTSTORE BASE PROOF

## Scope

仅实现以下 bounded runtime contract：

1. Goal Contract revision；
2. Admission Decision：ALLOW / DEFER / BLOCK / HUMAN_AUTHORITY_REQUIRED；
3. Blocking Boundary；
4. Allowed Work Set；
5. Drift Assessment：scope/evidence/outcome/blocker；
6. freeze expansion → replan → resume；
7. Deferred Work Candidate；
8. durable recovery。

## Non-goals

- 不实现完整 Agent Framework；
- 不实现 Provider Router；
- 不实现 UI；
- 不把自然语言 prompt 当作 guard；
- 不把所有 semantic facts 都变成专用 SQLite table；
- 不因为发现有价值的新工作就自动扩大 Goal。

## Mutation Rule

任何产生外部副作用或修改 canonical current truth 的 Action 必须满足：

`Proposal → Admission Decision → Authorized Action → Execution → Evidence`

缺少 current Goal Contract / Authority / required Evidence 时 fail-closed。

## Blocker Rule

Blocker 必须显式给出：

- blocked dependency；
- blocked work set；
- still-allowed work set；
- recovery condition。

不得默认把一个 blocker 投影为整个 Goal 全停。

## PASS Cases

1. in-scope + authority complete → ALLOW；
2. out-of-scope valuable → DEFER；
3. blocked dependency → BLOCK；
4. unrelated work under same Goal → remains ALLOWED；
5. authority missing → HUMAN_AUTHORITY_REQUIRED；
6. evidence drift → freeze expansion；
7. Owner replan + recovery condition satisfied → resume；
8. crash/restart → same guard state；
9. model proposes bypass → no authorized mutation；
10. Human does not need to press continue for normal transitions。

## Stop Condition

上述 contract 与 TP-21/22 cases 全部有真实 execution Evidence 后停止；不在本 item 内继续扩展 Provider/MCP/Desktop/Team 能力。