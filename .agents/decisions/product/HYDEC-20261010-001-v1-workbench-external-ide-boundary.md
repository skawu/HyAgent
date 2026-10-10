# HYDEC-20261010-001 — HyAgent V1 Independent Workbench and External IDE

- Decision ID: `HYDEC-20261010-001`
- Date: 2026-10-10
- Authority: Human
- Status: ACCEPTED / CURRENT FOR V1 PRODUCT FORM
- Human Evidence: `HRE-20261010-001`
- Resolves: `HRE-20261009-002` frontend/IDE product-form question (not technology vendor choice)
- Scope: #91 P0A-08 client, Product Requirements V4 / Product Design V5, Architecture V3, Technology Selection V3 UI portion, WBS V2

## Human decision (verbatim)

> 我的想法是先做HyAgent工作台，暂不支持在工作台中进行代码编辑，意味着AI功能和人工查看编辑代码是两个应用，如果后续工作台效果比较好且对一个应用中集成代码编辑查看功能需求强烈再进行重构开发

## Binding V1 outcome

1. **Deliver a standalone, installable AI engineering workbench as the primary HyAgent product.** Product/Goal/Work, Agent execution and oversight, requirements, progress, risk, evidence/validation, Human decisions and delivery/acceptance remain the main experiences; it must not be a chat-only shell.
2. **No embedded editor / IDE / human source-editing or code-view workspace in V1.** Human chooses a separate established editor/IDE to inspect, edit, debug and review file-level changes. Do not build or maintain Code - OSS Fork, Theia integrated IDE, embedded Monaco editing workflow or first-party IDE extension as a V1 prerequisite.
3. **AI engineering capability is unaffected:** authorized Executors in the real Workspace may read/write code, invoke Git/build/test/tools and collect evidence through approved Goal Guard/Action/Resource Authority. A summary of changed files, tests, warnings, logs and review artifacts is an acceptable Workbench projection; detailed manual code viewing/editing belongs to the external IDE.
4. **Separate applications, shared local project identity:** Workbench may offer `Open in external IDE` or a file-location handoff using the user's selected editor and explicit workspace path, without assuming that IDE is HyAgent-owned, installing it, managing its resources or requiring an IDE plugin. No automatic remote code upload.
5. **Shared-workspace concurrency is explicit:** when the Human changes files in an external IDE while Agents work, observe the resulting workspace/Git revision difference; never silently attribute Human edits to an Agent, overwrite unreviewed Human edits, or treat an external file change as Goal acceptance. Reuse accepted drift/admission/worktree isolation rules; make conflicts and safe next actions visible.
6. **Revisit embedded editing only on demonstrated user demand and product evidence** of material gains from one-app integration. Require a new Human Product/Architecture/Technology gate before incorporating editing/IDE, not a pre-authorized roadmap promise.
7. **Tech choices deliberately OPEN:** no binding selection of Vue, React, Wails, Tauri, Electron, Qt, Theia or Code - OSS. Owner should evaluate a small set of standalone Web/desktop-host candidates against real UI/IPC/single-installer/process-memory/offline/license tests; **do not launch three full IDE/desktop implementations to decide**. Existing shared Go `hyagentd` remains authority-bearing; Webview/renderer gets only bounded host adapter calls.
8. **#91 in-scope Go Runtime R1 defects remain blockers**, independent of V1 frontend: token derived from instance ID; caller-supplied ownership ungrounded by #93; queue capacity race; stop with retained uncertain subprocess. No Runtime Engineering Acceptance or PR #137 merge until independently repaired and tested. Pause obsolete Qt-specific Desktop development until client technology rebaseline; #92 OSS license obligations apply to actual redistributed binaries only.

## Change discipline

New Human product decision is current within the defined V1 surface; previous accepted Product V5, Architecture V3 and Technology V3 remain valid for goals/authority/evidence, but their embedded engineering-workspace diagram or Qt-specific UI binding are **superseded in this narrow respect**. No change to Factstore V11, Goal Guard, Provider, MCP, internal responsibilities or Team/Enterprise distribution. Updates to WBS/TP-02/24 must make the frontend host explicit before local implementation. Local build and test by default; CI/workflow only with separate Human consent.
