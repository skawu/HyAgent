# HyAgent Workbench V1 (Wails + Vue) — Design Note

- Status: scaffolded 2026-10-20; compiles and links end-to-end. Not Engineering Accepted.
- Authority: `HYDEC-20261010-002` (V1 client stack: Vue 3 + TypeScript + Vite + Element Plus + Wails v2 +
  separate `hyagentd` over guarded local gRPC). This note records the *implementation* of that stack's
  first bounded vertical slice (`HYDEC-20261010-002` execution step 2).

## Scope of the slice

The workbench is a **Human workbench**, not an execution console. It is bound to the `Runtime` gRPC
service (`runtime.proto`), which is a **projection / control** surface only:

- `Handshake` / `GetStatus` / `WatchStatus(stream)` / `ListOwnedResources` / `RequestGraceStop` /
  `RequestWork`.
- The contract exposes **NO** goal or acceptance write, no arbitrary shell, no authority minting. The only
  admitted mutation is `RequestWork`: a Goal-Guard-gated request to execute one governed Work. The runtime's
  Goal Guard decides admission; the workbench/extension never mints authority, and a non-admitted request is
  refused closed and never dispatched.

Therefore the V1 slice implements: connect to a workspace runtime, render the Goal / Work /
Human-Attention projection and the owned-resource budget, request a graceful stop, request a governed Work
execution, and watch for live changes. Plan execution and acceptance remain in `hyagentctl` / the daemon loop.

## Module layout

- `runtime/workbench/` — separate Go module (Wails host + Vue frontend). The host is a thin bridge; it
  holds no business logic.
- `runtime/hyagentd/pkg/runtimeclient/` — **public client SDK** exposing the projection view models and a
  typed `Client` over `internal/desktopipc`. Added so the desktop (and any other local consumer) can use
  the contract without reaching into `hyagentd`'s `internal` packages.

## Honesty / limits

- Build PASS (`go build`, `npm run build`, `wails build`) is Machine Evidence only.
- The desktop backend SDK (`runtime/hyagentd/pkg/runtimeclient`) is **additionally proven end-to-end** by an
  integration test (`pkg/runtimeclient/integration_test.go`) that boots a real hyagentd-equivalent runtime
  (accepted Goal Guard + Factstore projection + #93 responsibility reader + resource governor, over loopback
  gRPC + workspace endpoint) and drives `Status` / `Resources` / `Watch` / `GraceStop` / `RequestWork` over
  the wire. `TestRequestWorkAdmissionGate` and `TestRuntimeClientRequestWork` in particular prove the new
  managed-Work-execution surface is governed by the real Goal Guard: an in-scope request is admitted and
  dispatched, an out-of-scope-but-valuable one is deferred, an undeclared one is treated as drift
  (require replan), and a human-authority-required one is refused — and a refused request is never dispatched.
  So the "front ↔ back" projection/control contract genuinely works, not merely that the structs map.
- The Windows **WebView2 runtime** is a hard system prerequisite to *launch* the window; it was absent on
  the build machine on 2026-10-20, so the desktop window has not been launched. This blocks #92's
  "real Windows installer/offline start" acceptance, not the code.
- The desktop performance gate (#91) and the distribution/license gate (#92) are still open; see WBS V2.
