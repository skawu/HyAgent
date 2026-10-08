# HRE-20261008-001 — Local Workspace Temporary Artifact Hygiene

- Evidence ID: `HRE-20261008-001`
- Date: 2026-10-08
- Type: Human Feedback / Engineering Governance Requirement Evidence
- Status: CAPTURED — pending interpretation and authority review
- Source: Human statement in HyAgent conversation on 2026-10-08, accompanied by a screenshot of the active local Agent's VS Code workspace.

## Raw Human Input (verbatim)

> 本地Agent没有按照ADS规范执行吗？如果执行了说明ADS对本地开发环境的管理是缺失的，临时文件乱放且不及时清理

## Accompanying Observed Material

The Human supplied a screenshot. In the visible VS Code Explorer, the top-level workspace labelled HYAGENT shows a nested `HyAgent` folder, `.codebuddy`, `.tmp-g4`, `.toolchains`, `.vscode`, `huayan` and multiple `fixal*.py` files. The active local Agent interface also shows newly generated `fixb1.py` and `fixb4.py` files.

This is a description of visible screenshot contents only. Absolute filesystem ownership, generated-file provenance, git-tracking status, and whether any file is safe to remove remain unverified until local read-only inventory.

## Evidence Boundary

This document preserves the Human's statement and provenance. Any Owner diagnosis, implementation decision, classification of artifacts, or acceptance criterion must be derived separately through the existing governance path. Nothing here authorizes deletion of files, modification of unrelated repositories, or interruption of active execution.
