# MVS-Trial M4 evidence — 2026-10-20

> Produced by the trial loop itself (`hyagentctl run`), not written by hand.
> The last two sections were added by the Human after acceptance, and say so.

## What this run proves

1. A Human-confirmed plan was executed through the accepted Native Agent Loop in the real repository
   workspace, under Goal Guard admission and the responsibility gate.
2. The loop wrote this document as a real workspace mutation, and the write was verified by read-back.
3. A real bounded command was executed as evidence, with resolution, start, exit status and a named
   semantic assertion recorded by the loop.
4. The Human then recorded an acceptance through `hyagentctl accept`.

## Actual run (2026-10-20, real repository workspace)

```text
w.evidence     SUCCEEDED  WORK_COMPLETED  ok   (loop wrote this document)
w.tests.dir    SUCCEEDED  WORK_COMPLETED  ok   (go test of the three trial packages, exit 0)
w.verify       SUCCEEDED  WORK_COMPLETED  ok   (read the document back)
all 3 steps completed
```

## Reproducible command

```powershell
$env:PATH='C:\Qt\Tools\mingw1310_64\bin;C:\Users\maoxu\sdk\go1.27.1\go\bin;'+$env:PATH
$env:GOPROXY='https://goproxy.cn,direct'
cd F:\workspace\HyAgent\HyAgent\runtime\hyagentd
go test ./internal/trialrun/... ./internal/trialtools/... ./internal/trialaccept/... -count=1
```

## Honest limits of this run

- The plan was authored and confirmed by a Human. The loop did not decompose a goal on its own; that
  decomposer is still future work.
- The executed command is a test run, not a product build of the desktop client.
- The acceptance recorded here is a `trial.human_acceptance` fact. It is evidence of Human acceptance,
  not a Goal Guard, Requirement Realization or Engineering Acceptance.

## Finding 1 — a non-PASS command is fenced as an uncertain mutation (Human-added after acceptance)

The first attempt ran the command step from the repository root instead of the module directory. The
loop did **not** report a plain failure: it returned `RECOVERY_REQUIRED` with

```text
invocation inv:… started and did not complete; it may already have taken effect
```

That is the accepted `#130` fail-closed behaviour working as designed: `trial.cmd.run` declares
`CapabilityMutation`, so a command that did not reach PASS is treated as a mutation whose effect may be
partially applied, and the execution is fenced instead of being retried or declared failed. Two
consequences for the trial: a command step must name its working directory exactly, and the positive
exit from that fence is still `#130`'s open design question, not something this run settled.

## Finding 2 — the runtime's factstore lands inside the canonical `.agents/` root (Human-added)

The loop's durable state for this run was written to `<repo>/.agents/state/`. That is inside the
canonical HyAgent workspace fact root, whose README enumerates its areas and whose root contract says
not to invent additional `.agents` areas for convenience. The directory is currently excluded locally
through `.git/info/exclude` and kept as this run's evidence; where a trial runtime's database belongs is
an open workspace-contract question for the Human, not something to settle silently.

