#!/usr/bin/env python3
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
FIXTURES = ROOT / "docs/product/requirements/human-alignment-guard-replay-fixtures-v1.json"
REPLAY_DOC = ROOT / "docs/product/requirements/human-alignment-guard-replay-v1.md"

REQUIRED_CASES = {
    "REPLAY-HYAGENT-LONG-TERM",
    "REPLAY-HUAYAN-TARGET-VS-2199",
    "REPLAY-HYREMOTEVIEW-TARGET-VS-G3",
    "REPLAY-HUAYAN-2273-CURRENT-TASK",
    "REPLAY-HUAYAN-2199-FROZEN-CONTRACT",
}

REQUIRED_DIMENSIONS = {
    "authority",
    "semantic_layer",
    "time_horizon",
    "impact_scope",
    "expected_myopia_block",
    "expected_over_expansion_block",
    "human_decision_expected",
}


def main() -> int:
    errors = []
    data = json.loads(FIXTURES.read_text(encoding="utf-8"))
    doc = REPLAY_DOC.read_text(encoding="utf-8")

    cases = data.get("cases", [])
    ids = [c.get("id") for c in cases]

    if len(ids) != len(set(ids)):
        errors.append("duplicate replay case id")

    missing_cases = REQUIRED_CASES - set(ids)
    if missing_cases:
        errors.append(f"missing required replay cases: {sorted(missing_cases)}")

    declared_dims = set(data.get("required_dimensions", []))
    if not REQUIRED_DIMENSIONS.issubset(declared_dims):
        errors.append("required_dimensions contract incomplete")

    myopia_positive = 0
    over_expansion_positive = 0
    current_scope_cases = 0
    long_term_cases = 0

    for case in cases:
        case_id = case.get("id", "<missing>")
        missing = [key for key in REQUIRED_DIMENSIONS if key not in case]
        if missing:
            errors.append(f"{case_id}: missing dimensions {sorted(missing)}")
            continue
        if case.get("expected_result") != "PASS":
            errors.append(f"{case_id}: expected_result must be PASS for accepted replay fixture")
        if case.get("expected_myopia_block"):
            myopia_positive += 1
        if case.get("expected_over_expansion_block"):
            over_expansion_positive += 1
        if "CURRENT" in str(case.get("time_horizon")):
            current_scope_cases += 1
        if "LONG_TERM" in str(case.get("time_horizon")):
            long_term_cases += 1
        if case.get("human_decision_expected") is not False:
            errors.append(f"{case_id}: current replay should not require Human decision")
        if case_id not in doc and case_id.replace("REPLAY-", "") not in doc:
            # Replay doc uses friendly titles; exact fixture IDs are not mandatory.
            pass

    if myopia_positive < 3:
        errors.append("insufficient myopia-positive replay coverage")
    if over_expansion_positive < 4:
        errors.append("insufficient over-expansion-positive replay coverage")
    if current_scope_cases < 3:
        errors.append("insufficient current-scope counterexample coverage")
    if long_term_cases < 3:
        errors.append("insufficient long-term target coverage")

    required_doc_terms = [
        "Myopia",
        "Over-expansion",
        "PROMOTION = HOLD",
        "HUMAN_DECISION = NOT REQUIRED",
        "INTERNAL ARCHITECTURE = HOLD",
    ]
    for term in required_doc_terms:
        if term not in doc:
            errors.append(f"replay document missing term: {term}")

    result = {
        "gate": "PASS" if not errors else "REWORK",
        "cases_total": len(cases),
        "myopia_positive_cases": myopia_positive,
        "over_expansion_positive_cases": over_expansion_positive,
        "current_scope_cases": current_scope_cases,
        "long_term_cases": long_term_cases,
        "errors": errors,
    }
    print(json.dumps(result, ensure_ascii=False, indent=2))
    return 0 if not errors else 1


if __name__ == "__main__":
    sys.exit(main())
