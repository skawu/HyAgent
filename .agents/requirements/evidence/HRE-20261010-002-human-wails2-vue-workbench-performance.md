# HRE-20261010-002 — Human approval of V1 workbench client stack and function-first performance discipline

- Evidence ID: `HRE-20261010-002`
- Date: 2026-10-10
- Type: Human Technology Decision and Nonfunctional Engineering Requirement
- Status: ACTIVE / TECHNOLOGY ROUTE CONFIRMED
- Scope: #91 P0A-08 TP-02/24, standalone V1 workbench/client, #92 actual distribution license evidence
- Source: direct Human reply to the Owner's exact client technology proposal

## Human statement (verbatim)

> 同意，注意开发时在保证业务功能正常可用的前提下多考虑性能问题

## Confirmed proposal (the immediately preceding Owner question)

> 是否正式批准 HyAgent V1 采用 Vue 3 + TypeScript + Vite + Element Plus + Wails 2，并与独立 Go `hyagentd` 通过受控本地 gRPC 通信？

Owner also proposed Vue Router + Pinia, separate `hyagentd`, Windows NSIS/WebView2 and a functional/performance validation policy, including Phase-0 4-core/8GB/SSD baseline, combined idle CPU below 1%, combined idle memory <=512MB, cold start <=3s, and real 8-hour memory-trend observation.

## Authority, boundaries and interpretation

- Human **accepted** the concrete stack for independent V1 Workbench. This is no longer a candidate needing another route choice. New binding technology decision is `HYDEC-20261010-002`.
- Human explicitly makes **normal, usable business functionality a prerequisite** while requiring performance considered throughout development. Do not optimize by omitting Goal/Work/Attention/Evidence/Acceptance, suppressing truthful failures, truncating required durable facts, lowering authorization correctness, or hiding auxiliary CPU/RAM.
- Resource targets are **engineering budgets requiring actual Windows measurement**, not pre-verified performance claims or guaranteed results. For any genuine miss, diagnose/optimize while preserving correctness, then record comparative evidence and seek replan only if unresolved; do not quietly raise minimum specs.
- V1 no embedded code editor remains binding (`HRE-20261010-001`, `HYDEC-20261010-001`). Human uses an external IDE; AI's authorized source modifications continue.
- Go Runtime R1 faults in PR #137 remain independently mandatory; the frontend technology choice does not excuse them. Existing Qt-commercial ban remains binding, with licensing checks on the dependencies actually shipped.
- This agreement does **not** authorize cloud development/CI workflows, new SDK toolchain-management product, IDE Fork, model runtime ownership or release without third-party license compliance evidence.
