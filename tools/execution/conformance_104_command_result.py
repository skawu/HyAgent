#!/usr/bin/env python3
"""Conformance cases for Issue #104 — command-not-found must never be validation PASS.

Every case below is really executed: the classifier is invoked as a subprocess so
that the CLI contract (STATE line + exit code) is what gets verified, not just an
in-process helper call.

Cases
-----
    Case A  binary cannot be resolved                  -> TOOL_NOT_FOUND   (must not PASS)
    Case B  resolves, but start fails / exit rejected   -> COMMAND_FAILED   (must not PASS)
    Case C  runs and exits acceptably, assertion false  -> ASSERTION_FAILED / FORMAT_DIRTY
    Case D  resolved + started + exit accepted + asserted -> PASS
    Case R  original #104 reproduction: the legacy wrapper reports GOFMT_PASS for a
            missing gofmt, while the classifier reports TOOL_NOT_FOUND.

Exit code is 0 only when every required case holds. A case that cannot be
constructed is reported as FAIL (never silently skipped), because "could not
execute the check" must never read as success.
"""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
CLASSIFIER = HERE / "validation_result.py"
REPO_ROOT = HERE.parent.parent
HYAGENTD = REPO_ROOT / "runtime" / "hyagentd"

TOOL_NOT_FOUND = "TOOL_NOT_FOUND"
COMMAND_FAILED = "COMMAND_FAILED"
ASSERTION_FAILED = "ASSERTION_FAILED"
FORMAT_DIRTY = "FORMAT_DIRTY"
PASS = "PASS"

results = []


def classify(argv, assertion="exit-zero", cwd=None, env=None, timeout=600):
    """Invoke the classifier CLI as a subprocess and parse its contract."""
    proc = subprocess.run(
        [sys.executable, str(CLASSIFIER), "--assert", assertion, "--cwd", cwd or str(REPO_ROOT),
         "--timeout", str(timeout), "--"] + list(argv),
        capture_output=True, text=True, encoding="utf-8", errors="replace", env=env,
    )
    state = ""
    detail = ""
    for line in proc.stdout.splitlines():
        if line.startswith("STATE=") and not state:
            state = line.split("=", 1)[1].strip()
        elif line.startswith("DETAIL="):
            detail = line.split("=", 1)[1].strip()
    return {"state": state, "exit": proc.returncode, "detail": detail,
            "stdout": proc.stdout, "stderr": proc.stderr}


def write_lf(path, content):
    """Write a text fixture with LF endings.

    Plain write_text() applies platform newline translation, which would make a
    deliberately formatted Go fixture dirty for the wrong reason (EOL instead of
    formatting), turning the check into a false gate.
    """
    with open(path, "w", encoding="utf-8", newline="\n") as handle:
        handle.write(content)


def record(case, requirement, outcome, expected_states, must_not_be_pass, res, note=""):
    ok = res["state"] in expected_states
    if must_not_be_pass and res["state"] == PASS:
        ok = False
    if res["state"] in expected_states and res["exit"] == 0 and res["state"] != PASS:
        ok = False  # a non-PASS state must never carry a success exit code
    results.append({"case": case, "requirement": requirement, "outcome": outcome,
                    "expect": "/".join(sorted(expected_states)), "actual": res["state"],
                    "exit": res["exit"], "ok": ok, "note": note, "detail": res["detail"]})


def case_a():
    res = classify(["hyagent-104-absent-binary", "-l", "."], assertion="empty-output")
    record("A", "missing binary", "TOOL_NOT_FOUND", {TOOL_NOT_FOUND}, True, res,
           "empty output from a non-existent tool must not read as success")


def case_b_exit_rejected():
    res = classify([sys.executable, "-c", "import sys; sys.exit(7)"], assertion="exit-zero")
    record("B1", "exit status rejected", "COMMAND_FAILED", {COMMAND_FAILED}, True, res)


def case_b_start_failed():
    tmp = tempfile.mkdtemp(prefix="hyagent-104-startfail-")
    target = Path(tmp) / ("bad104.exe" if os.name == "nt" else "bad104")
    target.write_text("this is not a runnable program\n", encoding="utf-8")
    if os.name != "nt":
        target.chmod(0o755)
    env = dict(os.environ)
    env["PATH"] = tmp + os.pathsep + env.get("PATH", "")
    try:
        res = classify(["bad104"], assertion="exit-zero", env=env)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    record("B2", "process could not be started", "COMMAND_FAILED", {COMMAND_FAILED}, True, res,
           "resolved but not runnable")


def case_c_assertion_false():
    res = classify([sys.executable, "-c", "print('dirty.go')"], assertion="empty-output")
    record("C1", "semantic assertion false (generic)", "ASSERTION_FAILED", {FORMAT_DIRTY}, True, res)


def case_c_formatter_dirty():
    gofmt = shutil.which("gofmt")
    if not gofmt:
        res = classify(["gofmt", "-l", "."], assertion="empty-output")
        record("C2", "formatter gate (gofmt unavailable)", "TOOL_NOT_FOUND", {TOOL_NOT_FOUND}, True, res,
               "gofmt not on PATH: reported as TOOL_NOT_FOUND, never as FORMAT_PASS")
        return
    tmp = tempfile.mkdtemp(prefix="hyagent-104-fmtdirty-")
    try:
        write_lf(Path(tmp) / "unformatted.go",
                 "package demo\n\nfunc  F( )  int {return 1}\n")
        res = classify([gofmt, "-l", "."], assertion="empty-output", cwd=tmp)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    record("C2", "formatter gate (real gofmt, dirty tree)", "FORMAT_DIRTY", {FORMAT_DIRTY}, True, res)


def case_d_pass():
    res = classify([sys.executable, "-c", "pass"], assertion="exit-zero")
    ok_exit = res["exit"] == 0
    record("D", "resolved + started + exit accepted + assertion true", "PASS", {PASS}, False, res)
    if not ok_exit:
        results[-1]["ok"] = False


def case_d_formatter_pass():
    gofmt = shutil.which("gofmt")
    if not gofmt:
        res = classify(["gofmt", "-l", "."], assertion="empty-output")
        record("D2", "formatter gate clean tree", "TOOL_NOT_FOUND (gofmt absent)",
               {TOOL_NOT_FOUND}, True, res, "gofmt unavailable; cannot claim FORMAT_PASS")
        return
    tmp = tempfile.mkdtemp(prefix="hyagent-104-fmtclean-")
    try:
        # derive the fixture from gofmt itself so "clean" is a fact, not an assumption
        draft = subprocess.run([gofmt], input="package demo\n\nfunc F() int { return 1 }\n",
                               capture_output=True, text=True, encoding="utf-8")
        write_lf(Path(tmp) / "clean.go", draft.stdout)
        res = classify([gofmt, "-l", "."], assertion="empty-output", cwd=tmp)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)
    record("D2", "formatter gate (real gofmt, clean tree)", "PASS", {PASS}, False, res)


LEGACY_PS = (
    "$fmt = @({cmd} -l .)\n"
    "if ($fmt.Count -ne 0) {{ Write-Host 'GOFMT_FAIL'; $fmt; exit 2 }}\n"
    "Write-Host 'GOFMT_PASS'\n"
)


def case_r_original_false_pass():
    """Reproduce the exact #104 condition: gofmt absent, legacy wrapper says PASS."""
    gofmt = shutil.which("gofmt")
    if not gofmt:
        note = "gofmt already absent from PATH"
        env = dict(os.environ)
    else:
        # remove every PATH entry that provides gofmt, so the condition is exact
        keep = [d for d in os.environ.get("PATH", "").split(os.pathsep)
                if d and not (Path(d) / ("gofmt.exe" if os.name == "nt" else "gofmt")).exists()]
        env = dict(os.environ)
        env["PATH"] = os.pathsep.join(keep)
        note = "PATH sanitized to remove gofmt"

    env_absent = shutil.which("gofmt", path=env["PATH"]) is None

    legacy_state = "NOT_EXECUTED"
    legacy_exit = None
    if os.name == "nt":
        powershell = shutil.which("powershell") or shutil.which("pwsh")
        if powershell:
            proc = subprocess.run(
                [powershell, "-NoProfile", "-NonInteractive", "-Command",
                 LEGACY_PS.format(cmd="gofmt")],
                capture_output=True, text=True, encoding="utf-8", errors="replace", env=env)
            if "GOFMT_PASS" in proc.stdout:
                legacy_state = "GOFMT_PASS"
            elif "GOFMT_FAIL" in proc.stdout:
                legacy_state = "GOFMT_FAIL"
            else:
                legacy_state = "UNKNOWN"
            legacy_exit = proc.returncode

    res = classify(["gofmt", "-l", "."], assertion="empty-output", env=env)
    ok = env_absent and legacy_state == "GOFMT_PASS" and res["state"] == TOOL_NOT_FOUND and res["state"] != FORMAT_DIRTY
    results.append({
        "case": "R", "requirement": "original #104 false-PASS reproduction",
        "outcome": "legacy=GOFMT_PASS vs classifier=TOOL_NOT_FOUND",
        "expect": TOOL_NOT_FOUND, "actual": res["state"], "exit": res["exit"], "ok": ok,
        "note": f"gofmt absent={env_absent}; legacy wrapper={legacy_state} exit={legacy_exit}; {note}",
        "detail": res["detail"],
    })


def main():
    case_a()
    case_b_exit_rejected()
    case_b_start_failed()
    case_c_assertion_false()
    case_c_formatter_dirty()
    case_d_pass()
    case_d_formatter_pass()
    case_r_original_false_pass()

    width = max(len(r["requirement"]) for r in results)
    print("=== #104 command-result classification conformance ===")
    print(f"{'case':<5} {'requirement':<{width}}  {'expected':<24} {'actual':<18} {'exit':>4}  result")
    for r in results:
        print(f"{r['case']:<5} {r['requirement']:<{width}}  {r['expect']:<24} {r['actual']:<18} {r['exit']:>4}  "
              f"{'PASS' if r['ok'] else 'FAIL'}")
    print()
    for r in results:
        if r["note"]:
            print(f"  [{r['case']}] {r['note']}")
    print()
    print("  1 assert: PASS is produced only when binary resolved AND process started "
          "AND exit status accepted AND semantic assertion satisfied.")
    print("  2 assert: TOOL_NOT_FOUND and COMMAND_FAILED never terminate with exit 0.")
    print("  3 assert: an empty-output gate evaluates emptiness only after 1-3 succeeded, "
          "so missing gofmt != FORMAT_PASS.")

    failed = [r for r in results if not r["ok"]]
    print()
    print(f"CONFORMANCE: {len(results) - len(failed)}/{len(results)} PASS")
    if failed:
        for r in failed:
            print(f"  FAILED case {r['case']}: expected {r['expect']}, got {r['actual']} "
                  f"(exit {r['exit']}) {r['detail']}")
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
