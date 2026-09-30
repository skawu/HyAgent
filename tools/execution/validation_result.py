#!/usr/bin/env python3
"""Deterministic validation-command result classifier (Issue #104).

Why this exists
---------------
A validation gate must never derive success from the *emptiness of captured
output*. The pre-#104 pattern

    $fmt = @(gofmt -l .)
    if ($fmt.Count -ne 0) { "GOFMT_FAIL"; exit 2 }
    "GOFMT_PASS"

reports PASS when ``gofmt`` does not exist at all: the command raises
``CommandNotFoundException``, nothing is written to stdout, the array is empty
and the length check succeeds. "The environment could not execute the check"
silently becomes "the check succeeded".

Required execution model (Issue #104)
-------------------------------------
    command resolution
      -> process invocation
      -> exit-code validation
      -> stdout/stderr capture
      -> semantic result evaluation

PASS is produced only when ALL of the following hold:

    binary resolved
    AND process started
    AND exit status accepted
    AND semantic assertion satisfied

States (mutually distinct, never collapsed)
-------------------------------------------
    TOOL_NOT_FOUND    the binary could not be resolved
    COMMAND_FAILED    the process could not be started, or its exit status was rejected
    ASSERTION_FAILED  the command ran and exited acceptably, but the assertion did not hold
    PASS              resolved + started + exit accepted + assertion satisfied

``FORMAT_DIRTY`` is reported as the ``ASSERTION_FAILED`` subtype of the
``empty-output`` assertion (formatter gate), never as a bare failure and never
as PASS.

Exit codes
----------
    0   PASS
    2   ASSERTION_FAILED (subtype FORMAT_DIRTY for the formatter gate)
    3   COMMAND_FAILED
    4   TOOL_NOT_FOUND
    64  usage error

Usage
-----
    python tools/execution/validation_result.py --assert exit-zero  -- go test ./... -count=1 -v
    python tools/execution/validation_result.py --assert empty-output -- gofmt -l .

The wrapper around this script must only propagate the exit code. It must never
re-interpret stdout to decide PASS: the classification already happened here.
"""

from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import sys

PASS = "PASS"
ASSERTION_FAILED = "ASSERTION_FAILED"
FORMAT_DIRTY = "FORMAT_DIRTY"
COMMAND_FAILED = "COMMAND_FAILED"
TOOL_NOT_FOUND = "TOOL_NOT_FOUND"

EXIT_CODES = {
    PASS: 0,
    ASSERTION_FAILED: 2,
    FORMAT_DIRTY: 2,
    COMMAND_FAILED: 3,
    TOOL_NOT_FOUND: 4,
}
USAGE_ERROR = 64

ASSERTIONS = ("exit-zero", "empty-output")


def classify(argv, assertion="exit-zero", cwd=None, timeout=None):
    """Run one validation command and return a deterministic result dict.

    The ordering below is the contract: resolution, then invocation, then exit
    acceptance, and only then semantic evaluation of the captured output.
    """
    result = {
        "command": " ".join(argv),
        "cwd": cwd or os.getcwd(),
        "assertion": assertion,
        "resolved": "",
        "exit": None,
        "stdout": "",
        "stderr": "",
        "state": None,
        "detail": "",
    }
    if assertion not in ASSERTIONS:
        result["state"] = COMMAND_FAILED
        result["detail"] = "unknown assertion: %r" % (assertion,)
        return result

    # 1. command resolution
    resolved = shutil.which(argv[0])
    if resolved is None:
        result["state"] = TOOL_NOT_FOUND
        result["detail"] = "binary could not be resolved on PATH: %r" % (argv[0],)
        return result
    result["resolved"] = resolved

    # 2. process invocation (a start failure is COMMAND_FAILED, never PASS)
    try:
        completed = subprocess.run(
            argv,
            cwd=cwd,
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=timeout,
        )
    except OSError as exc:
        result["state"] = COMMAND_FAILED
        result["detail"] = "process could not be started: %s" % (exc,)
        return result
    except subprocess.TimeoutExpired as exc:
        result["state"] = COMMAND_FAILED
        result["detail"] = "process did not finish within %ss" % (timeout,)
        return result

    # 3. stdout/stderr capture
    result["stdout"] = completed.stdout or ""
    result["stderr"] = completed.stderr or ""
    result["exit"] = completed.returncode

    # 4. exit-code validation
    if completed.returncode != 0:
        result["state"] = COMMAND_FAILED
        result["detail"] = "exit status rejected (got %d, required 0)" % completed.returncode
        return result

    # 5. semantic result evaluation (only reached once the command really ran)
    if assertion == "exit-zero":
        result["state"] = PASS
        result["detail"] = "exit status accepted (0)"
        return result

    dirty_lines = [line for line in result["stdout"].splitlines() if line.strip()]
    if dirty_lines:
        result["state"] = FORMAT_DIRTY
        result["detail"] = "%d file(s) require formatting" % len(dirty_lines)
        return result
    result["state"] = PASS
    result["detail"] = "exit status accepted (0) and the assertion held"
    return result


def render(result, stream=sys.stdout):
    print("STATE=%s" % result["state"], file=stream)
    if result["state"] == FORMAT_DIRTY:
        print("STATE_SUBTYPE=ASSERTION_FAILED", file=stream)
    print("COMMAND=%s" % result["command"], file=stream)
    print("CWD=%s" % result["cwd"], file=stream)
    print("RESOLVED=%s" % (result["resolved"] or "-"), file=stream)
    print("EXIT=%s" % ("-" if result["exit"] is None else result["exit"]), file=stream)
    print("ASSERTION=%s" % result["assertion"], file=stream)
    print("DETAIL=%s" % result["detail"], file=stream)
    print("--- stdout ---", file=stream)
    sys.stdout.write(result["stdout"] if result["stdout"].endswith("\n") or not result["stdout"]
                     else result["stdout"] + "\n")
    print("--- stderr ---", file=stream)
    sys.stderr.write(result["stderr"] if result["stderr"].endswith("\n") or not result["stderr"]
                     else result["stderr"] + "\n")
    return EXIT_CODES[result["state"]]


def main(argv=None):
    parser = argparse.ArgumentParser(
        prog="validation_result.py",
        description="Deterministic validation-command result classifier (Issue #104).",
    )
    parser.add_argument("--assert", dest="assertion", choices=ASSERTIONS, default="exit-zero",
                        help="exit-zero: require exit 0; empty-output: require exit 0 AND no stdout")
    parser.add_argument("--cwd", default=None, help="working directory for the command")
    parser.add_argument("--timeout", type=float, default=None, help="seconds before COMMAND_FAILED")
    parser.add_argument("command", nargs=argparse.REMAINDER,
                        help="-- <command> [args...]")
    args = parser.parse_args(argv)

    command = list(args.command)
    if command and command[0] == "--":
        command = command[1:]
    if not command:
        parser.print_usage(sys.stderr)
        print("error: no command given (use: ... -- <command> [args...])", file=sys.stderr)
        return USAGE_ERROR

    result = classify(command, assertion=args.assertion, cwd=args.cwd, timeout=args.timeout)
    return render(result)


if __name__ == "__main__":
    sys.exit(main())
