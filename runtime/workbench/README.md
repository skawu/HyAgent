# HyAgent Workbench (`runtime/workbench`)

The desktop workbench is the **frontend + backend** Human surface for HyAgent. It is a
**Wails v2 (Go host) + Vue 3 (frontend)** application, bound to one `hyagentd` runtime instance over
the local gRPC projection contract (`runtime.proto` / `internal/desktopipc`).

## What it is — and is not

The workbench is a **read-only projection + control console**, by contract:

- It connects to a running `hyagentd` for one workspace root (`Connect` → `desktopipc.DialWorkspace`).
- It reads the accepted **Goal / Work / Human-Attention / Owned-Resource** projection and the resource
  budget (`Status`, `Resources`).
- It can request a **graceful stop** of the runtime (`GraceStop`) and watch for live changes (`Watch`).
- It does **NOT** execute plans or accept goals. Those operations are explicitly outside the projection
  contract (`runtime.proto` states the desktop "never the canonical fact store and never the source of
  Goal truth"). Plan execution and acceptance remain the responsibility of `hyagentctl` and the daemon's
  own loop. Do not add plan execution to this UI without extending the contract and obtaining Human
  authority — faking it would violate the contract's categorical refusals.

## Architecture

```
Vue 3 frontend ──(Wails JS bridge)──> Go host (runtime/workbench)
                                          │  pkg/runtimeclient (public SDK)
                                          ▼
                                   hyagentd gRPC (desktopipc, loopback + session token)
```

- `app.go` / `main.go` — the Wails app; a thin, typed bridge. It owns no business logic.
- `frontend/` — Vue 3 + TypeScript + Vite + Element Plus. The generated `frontend/wailsjs` bindings are
  produced by `wails generate module` / `wails build`.
- `runtime/hyagentd/pkg/runtimeclient` — the **public client SDK** for the projection contract. It wraps
  the internal `desktopipc` client and exposes the view models, so the workbench (a separate Go module)
  does not reach into `hyagentd`'s `internal` packages.

## Build prerequisites

- Go 1.27 toolchain.
- Node 18+ and npm (the frontend uses Vite 7 + Vue 3).
- The Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`.
- A **C/C++ compiler** for CGO (Wails v2 links the WebView2 loader; `hyagentd` pulls in CGO paths too):
  e.g. MinGW-w64 (`gcc`). Set `CGO_ENABLED=1` and put `gcc` on `PATH`.
- To **run** the desktop window, the **Windows WebView2 runtime** must be installed. The build links the
  WebView2 loader but does not require the runtime; launching the app without WebView2 installed fails at
  startup. This is a system dependency, not a code defect.

## Build / run

```powershell
# from runtime/workbench
wails build            # compiles host + frontend, links workbench.exe (no installer)
wails dev              # live dev server + hot reload (still needs WebView2 to open the window)
```

`wails build` regenerates the `wailsjs` bindings from `app.go`, installs frontend deps, builds the Vue
bundle, then compiles and links the Go host. Output: `build/bin/workbench.exe`.

## Status (2026-10-20)

Scaffolded and verified to **compile and link** end-to-end (`go build`, `npm run build`, `wails build`
all pass). The vertical slice (connect → status/resources/budget → graceful stop → live watch) is
implemented against the real `hyagentd` gRPC contract. The desktop backend SDK
(`runtime/hyagentd/pkg/runtimeclient`) is **additionally proven end-to-end** by an integration test that
boots a real runtime and drives `Status`/`Resources`/`Watch`/`GraceStop` over real gRPC. It is **not yet
Engineering Accepted**: the desktop performance gate (#91) is on `PERF_HOLD`/`REWORK`, the WebView2
runtime is not installed on the build machine (so the window has not been launched), and #92 (NSIS
installer / WebView2 redistribution / license SBOM) is `NOT_RUN`. Treat the build PASS and the contract
integration test as Machine Evidence only — not Engineering Acceptance.
