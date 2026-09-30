"""Reference-corpus harness (Issue #116 P2-H1/G3).

This conftest exists only for the reference corpus. It puts the migrated reference modules on
``sys.path`` so reference tests whose subject module *was* migrated can still be collected; it does
not make any reference test part of a Core or standalone PASS.

Reference tests whose subject module was never migrated (the origin-only runtime family:
``native_v2*``, ``executor_host_*``, ``owner_dispatcher``, ``acceptance_decision``,
``check_execution_contract``, ``check_text_encoding``) still fail to collect by design; that failure
is evidence, not a defect to paper over.
"""
from __future__ import annotations

import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
REFERENCE = HERE.parent
GOVERNANCE = REFERENCE.parent

for _p in (GOVERNANCE, REFERENCE, REFERENCE / "runtime-dependent", HERE):
    _s = str(_p)
    if _s not in sys.path:
        sys.path.insert(0, _s)
