# HyAgent V1 Independent Workbench — P0A-08 / #91

**Status: BUILT AND LOCALLY MACHINE-VERIFIED (R3, 2026-10-19) / NOT ENGINEERING ACCEPTED.**

Technology accepted by direct Human authority `HRE-20261010-002` / `HYDEC-20261010-002`: Vue 3, TypeScript, Vite, Vue Router, Pinia, selective Element Plus controls, Wails **v2 stable** Go host, independent Go `hyagentd` via versioned local gRPC. Human reads/edits code using a **separate IDE**. The Runtime remains the sole source of Goal, Work, Permission, Evidence and Process ownership; Wails is a window and narrow native read-only projection bridge.

## Branch integration

This implementation intentionally lives on a **stacked dependency branch** `impl/p0a-08-v1-wails2-workbench`, based on the Runtime PR #137 branch and kept current with normal, non-force merges. It has a separate PR targeting that branch. Do **not** merge the stacked UI into the accepted target or declare TP-02/24 PASS until PR #137 is independently machine-tested, reviewed, accepted and integrated. The UI branch adds no mutations to Goal Guard, Factstore V11, #93 responsibility schema or the Runtime's read-only protocol.

## Actual host behavior

- The user chooses a local folder in a native directory dialog. No last-project auto open and no hidden workspace reassignment.
- A trusted Wails Go bridge performs `desktopipc.DialWorkspace`, which validates the canonical workspace identity, active Runtime, current protocol, and secret endpoint file. The per-launch bearer stays in Go native memory and protected on-disk endpoint; it NEVER crosses to the browser renderer.
- The UI binds `ChooseWorkspace`, `Snapshot`, `FocusWork`, and `StartRuntime` only. `FocusWork` checks actual Goal Guard `AllowedWork` before selecting read-only Work details; it cannot authorize an Action or invoke a tool.
- `StartRuntime` is an explicit user interaction. It only starts the packaged sibling `hyagentd.exe` in the selected workspace, never a renderer-provided command or arbitrary program. An incompatible/insecure active endpoint is refused, not displaced. Closing the UI never kills active uncertain Work.
- Five-second bounded status refresh; one WebView and lazy fact projections; no unbounded log cache, per-Agent browser view, fake result or renderer authority state.
- Product catalog/full delivery file index are **not provided by the currently versioned proto**. The UI explicitly says so, rather than showing invented records. Real Work details are supported only for user-selected Work IDs accepted in the current Allowed Work Set. No user-initiated Goal/Work mutations are admitted in this slice.
- Human Attention highlights a required Human action only when `Goal.GuardState == HUMAN_AUTHORITY_REQUIRED`. Runtime's broad generic blocker flag is still rendered as context, never treated as a "press continue" instruction.

## Local build/validation prerequisites (proven on 2026-10-19)

Windows 10/11, Go **1.27.1**, Wails **v2.16.0**, Node.js 24.14.0/npm 11.9.0 with the Wails v2 native toolchain and WebView2. The resolved `frontend/package-lock.json` and this module's `go.sum` are committed; `wails build` resolves them without changing the accepted stack.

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

For real installed Windows end-to-end tests, package **both** the Wails GUI and real `hyagentd.exe` alongside one another, verify NSIS scripts, WebView2 absent/offline provisioning, signed/commercial release dependency manifest, and read-only host↔gRPC positive/negative authority tests. No single-Wails-exe "installer PASS" is accepted. A user-scope offline installer (bundled WebView2 Evergreen Standalone) has been built and installed/uninstalled/reinstalled locally; the WebView2-absent branch and 8-hour stability evidence remain **NOT_RUN**.

Budget targets requiring REAL profile on 4-core/8GB Windows SSD: full Wails+WebView2 child process tree+hyagentd idle CPU <1% over 5 minutes, total memory <=512 MB, cold-to-interactive <=3s, 8-hour memory growth and 1/2/4 Executor resource pressure, with true Product/Goal/Work/Attention usable while measuring.

**Evidence truth:** editing code in GitHub or running static review is not machine validation. Measured on 2026-10-19: Go 1.27 build/vet/test and `-race` pass; the real GUI opens, shares one Runtime across two windows and stops it only when the last viewer leaves; the user-scope offline installer installs, runs and uninstalls; the connected idle profile is 583.6 MB / 2.19 % of one core over five minutes. Still **NOT_RUN**: WebView2-absent install, 8-hour stability, 4-core/8 GB profile, 1/2/4 executor curve. Never enable hosted CI without later Human authorization. #92 release/OSS compliance remains open (no repository `LICENSE`, notices not shipped).
