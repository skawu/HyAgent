# HYDEC-20261010-002 — HyAgent V1 Workbench Client Technology and Performance Gate

- Decision ID: `HYDEC-20261010-002`
- Date: 2026-10-10
- Authority: Human confirmation `HRE-20261010-002`
- Status: ACCEPTED / CURRENT V1 CLIENT TECHNOLOGY BASELINE
- Builds on: `HYDEC-20261010-001` (standalone Workbench, external human IDE)
- Supersedes: Technology Selection V3 historical Qt/QML client binding and the intervening "UI host PENDING" V1 client state **only**; Go/Authority/Factstore/Resource contracts remain unchanged
- WBS/acceptance: #91 P0A-08 / TP-02 and TP-24 subset; third-party distribution gate #92

## Human authority

> 同意，注意开发时在保证业务功能正常可用的前提下多考虑性能问题

In direct response to accepting the Owner's proposal: Vue 3 + TypeScript + Vite + Element Plus + Wails v2 + separate Go `hyagentd` over guarded local gRPC. This is a **binding selection**, no second routine Human UI-stack confirmation needed.

## Accepted V1 client stack

- **Workbench frontend:** Vue 3, TypeScript strict mode, Vite, Vue Router, Pinia (UI-only ephemeral state), Element Plus (selected MIT primitives) + owned design tokens/styles. Resolve and pin actual compatible stable versions and lockfile; tree-shake import and audit all third-party packages, icons, fonts and components.
- **Windows desktop host:** Wails **v2 stable**, exact supported release pinned based on verified official release and local toolchain; no Wails v3 Beta. Wails host is a narrow trusted window/IPC bridge, **not** the Owner/Goal/Factstore/Execution runtime. Windows WebView2 is an explicit application dependency; one WebView/view tree by default; WebView2 children are real processes and must count in Core measurements. Do not misrepresent a two-EXE design as two OS PIDs.
- **Backend:** separately packaged and lifecycle-managed Go `hyagentd.exe`, typed `runtime.proto` / gRPC+Protobuf local host↔Runtime IPC. Wails host may use a Go gRPC client to communicate with the daemon. Version/workspace handshake and token stay entirely in trusted host/native path; never expose bearer tokens, privileged gRPC channel, arbitrary filesystem/shell/process execution, or data-store mutation to untrusted renderer. All mutable capabilities remain subject to accepted GoalGuard/Action admission/Responsibility.
- **Installer:** local Windows NSIS package with both application executables, required resources, WebView2 presence / legitimately redistributable offline install path, install/upgrade/uninstall/rollback and workspace data separation. No mandatory preinstalled Go, Node, Docker, inference runtime or preinstalled IDE. Preserve workspace/facts on uninstall/reinstall.
- **V1 Human UX:** independently installable Product/Goal/Work/Agent/Attention/Decision/Evidence/Delivery workbench; NO embedded code viewer/editor, debugger, VS Code extension/Code - OSS Fork or Theia IDE. Users inspect/edit code in separate IDE; optional open-project/file handoff has no implied lifecycle ownership or arbitrary executable execution.
- **OSS/commercial distribution:** Wails/Vue/Element Plus license and transitive dependency manifest, SPDX SBOM, notices and Windows WebView2 redistribution compliance must be evidenced. Prior Human ban on **Qt Commercial** remains; Qt-specific LGPL duties apply only if any Qt components actually shipped. No general zero-legal-risk guarantee.

## Function-first / continuous performance contract

**Functional P0 gates precede performance acceptance**: actual Product/Goal/Work/Attention/Decision/Evidence live from accepted current facts, authorized Agent action and truthful Result/Failure state, safe UI/runtime restart and background continuation, workspace identity isolation, Human external-IDE edits detected as changes rather than Agent results, real Windows installer/offline start. Feature removal, broken interaction, fabricated PASS, skipped GoalGuard, lost facts or forbidden process ownership **cannot** be counted as successful "optimization".

**Initial measurable engineering resource budgets (not a claim of current PASS):**
- Comparable reference PC: Windows 10/11, 4 physical/logical cores specified in evidence, 8 GB RAM, SSD, no required GPU; document exact CPU/OS/storage/WebView2 version.
- Combined idle **HyAgent Core CPU <1% mean over 5 minutes** and **combined memory <=512 MB** for Wails host, `hyagentd`, WebView2 browser/renderer/GPU/utility processes attributable to this Workbench. Record real per-PID tree/CPU/working set and Private Bytes with unambiguous shared-memory accounting; external provider/IDE/build/test/browser tooling reported separately, never silently hidden.
- Cold install-to-interactive/start benchmark **<=3 s after desktop launcher invocation**, show p50/p95 or repeated trial details and whether WebView2 is warm/cold. Fresh PC WebView2 provisioning time is a distinct installation measurement.
- **8-hour continuous-use memory stability**: real representative view transitions, Agent event/log load, background/reopen; show time-series/heap/process churn and absence of unexplained monotonic growth; no fabricated run length or forced early PASS.
- During 1/2/4 concurrent Executor scenarios, show actual resource curves and responsive Human interactions; guard concurrency/pressure throttling; do not require HyAgent Core to manage external provider/inference runtime.
- Maintain lightweight UI by lazy routes/loading heavy charts, bounded/virtualized logs, event batching and coalescing, controlled status polling/subscription and cleanup, no one-WebView-per-Agent, no unbounded state caches, no start of permanent background helper merely to improve benchmarks.
- Measurements and function tests are inseparable. **Business function failure fails gate regardless of low CPU/RAM**. When functional PASS but budget misses, classify `PERF_REWORK` with profiling evidence and corrective tests; don't claim Engineering Acceptance or quietly raise specs. Reassess host only on evidenced irreducible architecture mismatch, not conjecture. Never treat other apps' CPU/RAM as HyAgent ownership.

## Execution and scope

1. #91 Go Runtime PR #137 four existing P0 R1 defects must be corrected with real Windows negative tests; no merge until Owner accepts. This is independent authorized work and can proceed.
2. Begin UI host with **one bounded Wails v2/Vue real Product/Goal/Work/Attention vertical slice** communicating with actual `hyagentd`, including negative authority/security cases and resource data; NO requirement to implement competing Tauri/Electron apps now. Local spike is an Engineering Validation gate for the **already selected** Wails stack, not another Human route election.
3. After local P0 function/IPC/installation/resource baseline evidence, incrementally implement remaining accepted V1 Workbench UI. Performance monitored continuously as features are added, with per-page/component budget regressions.
4. UI cannot be fully Engineering Accepted while backend R1 defects remain. No CI/hosted workflows unless later Human opts in. Avoid concurrent local worktree mutation; ADS Scratch historical NOT_CLEAN stays separate.
5. Exact library/toolchain versions, external dependencies, binaries, install manifest and performance metrics are recorded after real successful local resolution/build/test, not invented from this decision.
