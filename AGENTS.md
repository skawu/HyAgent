## HyAgent repository operating rules

- Before any work, fresh-read GitHub Issues #149 and #155 and the exact relevant PR heads. GitHub is authoritative for approvals, scope, status and evidence.
- Follow [`docs/development/git-flow.md`](docs/development/git-flow.md). `main` is release-only; `develop` is the sole integration branch; new task branches start from `origin/develop` and PR into `develop`, except release/hotfix.
- Do not push directly to `main` or `develop`; do not force-push shared refs. Do not create new `impl/`, `governance/`, `integration/`, `docs/`, `planning/` or `audit/` top-level branches.
- One task/work package, one clearly owned branch/PR. Check active PRs, worktrees and file ownership before starting. Avoid stacked PRs unless dependency is explicit.
- A branch or PR does not grant implementation authority. Respect #149 design/G5 gates, #155 release gates, and the latest Human decision. Do not infer scope from historical README text.
- Private-repository GitHub Actions CI is not used. Report real local/managed machine commands, exit codes, exact source SHA and evidence; mark unexecuted checks NOT_RUN/NOT_VERIFIED.
- Never delete a branch based only on age or naming. Require merged/ancestry proof, no open PR references, no active worktree, and a recorded exact-SHA cleanup receipt.
- Keep commits focused. Prefer Conventional Commit type/scope with concise Chinese summary, e.g. `feat(wk03): 增加工作区身份绑定`.
- Never commit secrets, local credentials, machine-specific absolute paths, generated build output, or user data.
