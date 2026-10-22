# HyAgent 核心整改 Owner 执行与验收合同（2026-10-22）

> **Owner governance baseline / NOT implementation evidence / NOT engineering acceptance.**
> Human Evidence: `HRE-20261022-001`（原话单独存档）。
> Work pool: [#143](https://github.com/skawu/HyAgent/issues/143)。Local Owner packets: [#144](https://github.com/skawu/HyAgent/issues/144)、[#145](https://github.com/skawu/HyAgent/issues/145)、[#146](https://github.com/skawu/HyAgent/issues/146)。
> Repo bootstrap: root `AGENTS.md` -> `.agents/` accepted facts -> WBS V2 / Issue -> exact Git branch/commit -> local Evidence.

## 1. 职责分界

| 事项 | Cloud Owner | Local Owner | Human |
|---|---|---|---|
| 事实/授权源检验，目标/范围/优先级及依赖 | Responsible, accountable | Supply local evidence | Decide only real scope changes |
| 产品/架构基线、技术路线候选与门槛解释 | Analysis, options, Review | PoC / data | Bind major technology or acceptance changes |
| 代码实现/变更、构建、静态/动态/负面与真实 Windows 测试 | Review & Gate, **不并行修改产品代码** | Implement & verify | Not a message relay |
| 本地安装/NSIS/WebView2/4C8GB/8h/进程树 | Define evidence & adjudicate | Run on authentic machine, attach raw data | Resource/irreversible decisions if necessary |
| 审查 PR、返工、合并、工作状态投影 | Owner of review and decisions; no unverified merge | Submit exact commits/result | Final product acceptance |

No local dispatch channel exists in this Cloud Owner conversation. Issuing GitHub task packets is `OWNER_PREPARED / AWAITING_LOCAL_OWNER_PICKUP`, **not** `DISPATCHED`.

## 2. Accepted truths (do not change by inference)

- `HRE-20261010-001 / HYDEC-20261010-001`: V1 independent AI engineering Workbench, Human code viewing/editing via external IDE; not a code editor/Fork/plugin task.
- `HRE-20261010-002 / HYDEC-20261010-002`: Vue3 + Wails v2 + separately supervised Go `hyagentd` is the last accepted V1 stack. Trial failure does not itself authorize a replacement implementation.
- `HRE-20261019-001 / HYDEC-20261019-001`: #91 **PERF FAIL**, <=512 MB and single-core CPU <1%, whole-tree; no reinterpreted passing budget, no Engineering Acceptance. Required metrology clarification cannot silently relax threshold.
- #92 TP-20 remains OPEN; no license/SBOM/installer release claim.
- #130 positive Work No-op/UNCERTAIN reconciliation remains unsupported and non-gating until justified. Unsafe positive retry is categorically forbidden.
- #126 ADS Scratch D1/D2 2026-10-20 implementation/cleanup evidence exists only in unmerged #137 branch; do not confuse branch implementation with integrated Acceptance.

## 3. Technical review and stage gates

### Gate S1 — RequestWork authority P0 ([#144](https://github.com/skawu/HyAgent/issues/144))
Accepted `WorkID` and immutable current action identity are mandatory. Guard `Admit` on caller declarations alone is insufficient. No accepted Work / mutation binding => no execution. Any stale/replayed/mismatched request => zero executor calls and no fact mutation. Single-use grant must remain runtime-owned. Formal daemon currently has no `Sources.ExecuteWork` callback, so report as **enablement blocker**, not a proven deployed exploit.

### Gate S2 — Workspace truthful rendering P0 ([#145](https://github.com/skawu/HyAgent/issues/145))
Invalidate old subscription epoch before Workspace switch / disconnect / close. Deliveries require current Workspace+RuntimeInstance+epoch; late A status/error cannot overwrite B. Confirm explicit launch-mode+viewer-lease controls before managed daemon stop; connection/viewership alone is not lifecycle ownership. Current new `runtime/workbench` slice has no proven GUI transfer of old #142 results.

### Gate S3 — candidate/PR topology, owned by Cloud Owner
- #137 current `b6fe382548b479fe3129822aa41fb1c291ec313c` is mixed Runtime, local trial CLI/Loop, Scratch and `runtime/workbench/`. #142 `c62d518aa8ca4c756e3554075695b26b38661019` carries a **distinct** `runtime/hyagentd/workbench/` Wails implementation, based on #137 `4bea7d1`. They are **not interchangeable**. Historical #142 GUI, package, perf evidence does not apply to new #137 code.
- Classification before integration: `CORE_BASELINE` (accepted #87/#88/#89/#90 etc), `A01_SECURITY_REWORK`, `A02_UI_STATE_REWORK`, `TRIAL_CANDIDATE`, `SCRATCH_P0_GOV`, `GUI_CANDIDATE`, `HISTORICAL`, `HOLD`. Map each changed path to its owning Issue, authority, validated SHA and missing Gate.
- No merged release path until duplicate client candidates are resolved by demonstrated functions/perf and appropriate Human technology authority; do not erase Git history through force/rebase/reset/amend.
- Branch `main` remains historical / default, architecture branch `docs/hyagent-architecture-design-v1` currently carries accepted implementation baseline; PR #32 still DRAFT. Do not assume branch name `docs/` makes implementation unreal, or fast-forward everything to `main` without independent integration review.

### Gate S4 — perf/local workload and release ([#146](https://github.com/skawu/HyAgent/issues/146))
Correctness -> 5m functional workload + WS/Private and CPU denominators + 4C/8GB/SSD + eight-hour trend + WebView2 absent installation + 1/2/4 active process/CPU curves. Historical connected 583.6 MB/2.19% single-core is a FAIL for tested SHA. WS-vs-Private acceptance interpretation is an unresolved measurement-contract issue, not license to change budget; real change must be Human-decided. No Qt/Wails/native change enacted as settled choice without approval.

### Gate S5 — scratch and actual MVS
#126 must test all enabled AI execution entrances for bind/preflight/postflight/orphan handling, no optional bypass in **managed** mode; keep unmanaged explicit CLI from silently claiming managed guarantee. `.agents/state` runtime DB location requires fact-root/ownership analysis. October 20 Trial M4 proves a bounded Human-authored plan, not automatic end-to-end planning. #130 uncertain-effect positive recovery still cannot be assumed.

## 4. Local Owner packet state machine

`OWNER_ADMITTED` -> `AWAITING_LOCAL_OWNER_PICKUP` -> (**only on actual pickup acknowledgement**) `DISPATCHED` -> `EXECUTOR_RESULT_SUBMITTED` -> `CLOUD_REVIEW` -> `REWORK` or `ENGINEERING_ACCEPTED`.

### Required returned evidence
- target/base/branch/HEAD-before and after, repository/worktree path, no unrelated dirty changes, ADS Scratch status; no concurrent mutation of one tree.
- exact OS/toolchain and external dependency version, command resolution/started/exit/semantic predicate; `TOOL_NOT_FOUND`, `COMMAND_FAILED`, `ASSERTION_FAILED`, `PASS` distinguish.
- code diff, tests (positive **and** adversarial), `go build`, `go vet`, `go test`, relevant `-race`, UI/Vue/Wails/NSIS and real resource evidence where applicable; `NOT_RUN` cannot be promoted to PASS.
- remaining P0/P1 and scope deviations, PR to requested owned base; Cloud Owner source review before any merge.

## 5. Priority and decision policy

1. #144 P0 authority seam: first; **no executor enabled until PASS**.
2. #145 P0 state isolation: second or separate verified worktree; no two unsupervised writers.
3. #143 S3 source/branch reconciliation by Cloud Owner; #126 Scratch P1 narrow conformance may be locally implemented without freezing A01.
4. #146 measurement gate: independent. A decision to replace V1 accepted stack is explicitly Human-reserved. Do not let performance fixes hide function/security failures.
5. #92 release compliance / installer / product MVS gates only after validated antecedents.

**Current status: Cloud Owner source assessment+contract done; local code/tests NOT_RUN in this round; #91 PERF FAIL remains; #137 OPEN / #142 DRAFT; no merge.**
