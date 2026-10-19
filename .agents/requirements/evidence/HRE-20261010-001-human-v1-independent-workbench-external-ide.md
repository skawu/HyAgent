# HRE-20261010-001 — Human V1 standalone HyAgent workbench / external IDE boundary

- Evidence ID: `HRE-20261010-001`
- Date: 2026-10-10
- Type: Human Product Form Decision
- Status: ACTIVE / RESOLVES `HRE-20261009-002` UI-route candidate for V1 product form
- Source: direct Human statement in the current HyAgent conversation
- Scope: #91 P0A-08, Product Requirements V4 / Design V5, Architecture V3 A1, Technology Selection V3 client binding, WBS V2

## Raw Human input (verbatim)

> 我的想法是先做HyAgent工作台，暂不支持在工作台中进行代码编辑，意味着AI功能和人工查看编辑代码是两个应用，如果后续工作台效果比较好且对一个应用中集成代码编辑查看功能需求强烈再进行重构开发

## Provenance and authority

This resolves V1 product form only: deliver **an independently installable HyAgent AI engineering workbench**, while manual source reading/editing stays in a separate application chosen by the user. Do not infer a choice of Qt, Vue, React, Tauri, Wails, Electron, Theia, VS Code, or a Fork. The earlier `HRE-20261009-002` remains preserved as the initiating candidate, not binding implementation approval. Historical Product Design and Technology Selection decisions remain provenance, but conflicting client/editor binding must be replanned before further UI implementation.

## Interpretation (not part of the Human quote)

- Workbench first: Product, Goal, Work/Agent, risk/attention, execution, test/evidence, decision and acceptance views; no embedded source editor or code-reading IDE surface in V1.
- HyAgent Executors may still read/modify source through authorized tools in the real local workspace. The Human uses an external IDE/editor to inspect and manually change source. Optional `open project / locate file` action can hand off without adopting IDE ownership.
- A later built-in editor/IDE needs real user evidence of strong demand and a fresh product/engineering decision; it is **not** a promised V1 backlog item, nor automatic scope expansion.
- Accepted Go hyagentd/factstore/Goal Guard/provider/MCP and the four outstanding #91 Go Runtime R1 safety fixes remain in scope. Qt-only Desktop/QtGrpc/build/packaging work should not be continued under the old task packet. Final frontend and desktop host require a bounded host/IPC/install comparison and local PoC.
- #92 open-source commercial-distribution compliance remains fail-closed for whichever client dependencies actually ship; Qt-specific obligations apply only if Qt is in the deliverable. No commercial Qt authority, GPL-only dependencies or CI approval implied.
