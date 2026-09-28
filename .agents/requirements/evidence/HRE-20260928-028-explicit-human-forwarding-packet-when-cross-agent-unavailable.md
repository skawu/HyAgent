# HRE-20260928-028 — Cross-Agent Unavailable Requires Explicit Human Forwarding Packet

- Evidence ID: `HRE-20260928-028`
- Date: 2026-09-28
- Type: Human Requirement / Collaboration Governance Evidence
- Status: ACTIVE

## Human Input

Human requires: when work needs a local Executor, the Owner should use a direct cross-Agent invocation when that capability is actually available. If the Owner cannot invoke the local/cross Agent from the current environment, it must not merely say “please let the local Agent continue” or leave the Human to reconstruct context. It must provide a clear, self-contained Human forwarding instruction.

## Accepted Meaning

1. Direct Owner → Executor dispatch is preferred whenever an authorized cross-Agent/local-Agent channel is available.
2. Human is not the normal message bus between Owner and Executor.
3. When the current environment genuinely cannot invoke the required Executor, Human forwarding is an explicit fallback boundary, not an implicit collaboration model.
4. The forwarding packet must be copy/paste-ready and contain at minimum: repository/workspace, authoritative Issue/PR, target branch/worktree, current goal, allowed scope, forbidden scope, exact local validation commands or actions, required Evidence, stop conditions, and the exact result format to return.
5. The Owner must continue all work it can perform itself before invoking the Human-forwarding fallback; it may not use the fallback to offload Owner responsibilities.
6. After the Human returns Executor output, the Owner resumes synthesis/review/replan and must not require the Human to manually integrate or interpret Executor results.

## Current Application

The current #87 / PR #94 gate requires real local Go 1.27.x build/test Evidence. This chat environment has GitHub repository access but no authorized local-shell/local-Executor invocation channel. Therefore the next local execution request must be delivered as an explicit Human forwarding packet.
