# HyAgent V1 Independent Workbench — P0A-08 / #91

**Status: SOURCE IMPLEMENTATION IN PROGRESS / NOT BUILT / NOT ENGINEERING ACCEPTED.**

Technology accepted by direct Human authority `HRE-20261010-002` / `HYDEC-20261010-002`: Vue 3, TypeScript, Vite, Vue Router, Pinia, selective Element Plus controls, Wails **v2 stable** Go host, independent Go `hyagentd` via versioned local gRPC. Human reads/edits code using a **separate IDE**. The Runtime remains the sole source of Goal, Work, Permission, Evidence and Process ownership; Wails is a window and narrow native read-only projection bridge.

## Branch integration

This implementation intentionally lives on a **stacked dependency branch** `impl/p0a-08-v1-wails2-workbench`, based on R1 Runtime PR #137 head `ac72177f55fb5d113da414521ca2e0b3f57b5f9c`. It has a separate PR targeting that branch. Do **not** merge the stacked UI into the accepted target or declare TP-02/24 PASS until PR #137 is independently machine-tested, reviewed, accepted and integrated. The UI branch adds no mutations to Goal Guard, Factstore V11, #93 responsibility schema or the Runtime's read-only protocol.

## Actual host behavior

- The user chooses a local folder in a native directory dialog. No last-project auto open and no hidden workspace reassignment.
- A trusted Wails Go bridge performs `desktopipc.DialWorkspace`, which validates the canonical workspace identity, active Runtime, current protocol, and secret endpoint file. The per-launch bearer stays in Go native memory and protected on-disk endpoint; it NEVER crosses to the browser renderer.
- The UI binds `ChooseWorkspace`, `Snapshot`, `FocusWork`, and `StartRuntime` only. `FocusWork` checks actual Goal Guard `AllowedWork` before selecting read-only Work details; it cannot authorize an Action or invoke a tool.
- `StartRuntime` is an explicit user interaction. It only starts the packaged sibling `hyagentd.exe` in the selected workspace, never a renderer-provided command or arbitrary program. An incompatible/insecure active endpoint is refused, not displaced. Closing the UI never kills active uncertain Work.
- Five-second bounded status refresh; one WebView and lazy fact projections; no unbounded log cache, per-Agent browser view, fake result or renderer authority state.
- Product catalog/full delivery file index are **not provided by the currently versioned proto**. The UI explicitly says so, rather than showing invented records. Real Work details are supported only for user-selected Work IDs accepted in the current Allowed Work Set. No user-initiated Goal/Work mutations are admitted in this slice.
- Human Attention highlights a required Human action only when `Goal.GuardState == HUMAN_AUTHORITY_REQUIRED`. Runtime's broad generic blocker flag is still rendered as context, never treated as a "press continue" instruction.

## First local build/validation prerequisites (NOT yet proven)

Windows 10/11, Go **1.27**, Wails **v2.16.0** exact approved stable release, Node.js/npm and Wails v2 native toolchain, WebView2, actual installed local dependencies. The source names fixed compatible candidate npm releases, but a **resolved package-lock.json and go.sum for this nested desktop module are not yet available** because the Owner environment has no npm/Go module network. A real Windows Executor must resolve, audit and commit these lock artifacts, without changing accepted stack or claiming a missing-tool command PASS.

From this directory after fresh tool-resolution checks:

```sh
cd frontend
npm install --ignore-scripts
npm run typecheck
npm run build
cd ..
go mod tidy
go test ./...
wails build
```

For real installed Windows end-to-end tests, package **both** the Wails GUI and real `hyagentd.exe` alongside one another, verify NSIS scripts, WebView2 absent/offline provisioning, signed/commercial release dependency manifest, and read-only host↔gRPC positive/negative authority tests. No single-Wails-exe "installer PASS" is accepted. The current branch contains **NO tested NSIS packaging or 8-hour performance evidence**.

Budget targets requiring REAL profile on 4-core/8GB Windows SSD: full Wails+WebView2 child process tree+hyagentd idle CPU <1% over 5 minutes, total memory <=512 MB, cold-to-interactive <=3s, 8-hour memory growth and 1/2/4 Executor resource pressure, with true Product/Goal/Work/Attention usable while measuring.

**Evidence truth:** editing code in GitHub or running static review is not machine validation; current status = Go1.27 build NOT_RUN, Windows behavior NOT_RUN, desktop UI NOT_RUN, license/installer/performance gates NOT_RUN. Never enable hosted CI without later Human authorization. #92 release/OSS compliance remains open.
