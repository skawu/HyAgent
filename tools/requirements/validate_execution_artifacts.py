#!/usr/bin/env python3
"""Fail-closed validator for the ADS Execution Contract v1 / Result-Evidence v1 artifacts (Issue #8).

Authority relationship (no duplicate authority):

    AGENTS.md canonical policy
      -> docs/implementation/execution-contract-v1.md + result-evidence-contract-v1.md   (human readable)
      -> docs/implementation/execution-artifacts-schema-v1.json                          (machine readable)
      -> this validator                                                                  (deterministic)
      -> bounded packet/result instances                                                 (per execution)

This validator checks structure, versions and truth-value self-consistency only.
It does not re-implement command-result classification (Issue #104) nor the
execution-truthfulness rule (Issue #105 / AGENTS.md); it verifies that a recorded
result does not *contradict* those semantics.

Usage:
    python tools/requirements/validate_execution_artifacts.py --root .
    python tools/requirements/validate_execution_artifacts.py --root . --conformance
"""
from __future__ import annotations
import argparse, json, sys
from pathlib import Path

SCHEMA_REL = "docs/implementation/execution-artifacts-schema-v1.json"
DOC_RELS = [
    "docs/implementation/execution-contract-v1.md",
    "docs/implementation/result-evidence-contract-v1.md",
]
FIXTURE_DIR_REL = "tools/requirements/fixtures/execution-artifacts"
EXPECTED_REL = FIXTURE_DIR_REL + "/expected-v1.json"
VALID_CASES = ["case-valid-contract.json", "case-valid-result.json"]


def load_json(p: Path):
    try:
        return json.loads(p.read_text(encoding="utf-8")), None
    except Exception as exc:  # parse or read failure -> fail closed
        return None, str(exc)


def is_int(v) -> bool:
    return isinstance(v, int) and not isinstance(v, bool)


def non_empty(v) -> bool:
    if isinstance(v, str):
        return bool(v.strip())
    if isinstance(v, (list, dict)):
        return len(v) > 0
    return v is not None


def validate_instance(inst, schema: dict):
    """Return a list of (error_code, message). Collects every problem; never stops early."""
    errors = []

    def add(code, msg):
        errors.append((code, msg))

    if not isinstance(inst, dict):
        add("INVALID_FIELD_TYPE", "instance is not a JSON object")
        return errors

    kinds = schema.get("artifact_kinds", {})
    kind = inst.get("artifact_kind")
    if kind not in kinds:
        add("UNKNOWN_ARTIFACT_KIND", f"artifact_kind={kind!r}")
        return errors
    spec = kinds[kind]

    for key, value in spec.get("required_const", {}).items():
        if inst.get(key) != value:
            add("MISSING_FIELD", f"{key} must be {value!r} (got {inst.get(key)!r})")

    for key in spec.get("required_int", []):
        if key not in inst:
            add("MISSING_FIELD", key)
        elif not is_int(inst[key]):
            add("INVALID_FIELD_TYPE", f"{key} must be an integer")

    version = inst.get("contract_version")
    if is_int(version) and version not in schema.get("known_versions", []):
        add("UNKNOWN_VERSION", f"contract_version={version} not in {schema.get('known_versions')}")

    for key in spec.get("required_non_empty_strings", []):
        if key not in inst:
            add("MISSING_FIELD", key)
        elif not isinstance(inst[key], str):
            add("INVALID_FIELD_TYPE", f"{key} must be a string")
        elif not inst[key].strip():
            add("EMPTY_FIELD", key)

    for key in spec.get("required_lists", []):
        if key not in inst:
            add("MISSING_FIELD", key)
        elif not isinstance(inst[key], list):
            add("INVALID_FIELD_TYPE", f"{key} must be a list")

    for key in spec.get("required_non_empty_lists", []):
        if key not in inst:
            add("MISSING_FIELD", key)
        elif not isinstance(inst[key], list):
            add("INVALID_FIELD_TYPE", f"{key} must be a list")
        elif not inst[key]:
            add("EMPTY_FIELD", key)

    for key, rule in spec.get("required_objects", {}).items():
        if key not in inst:
            add("MISSING_FIELD", key)
            continue
        value = inst[key]
        if not isinstance(value, dict):
            add("INVALID_FIELD_TYPE", f"{key} must be an object")
            continue
        if "any_of_keys" in rule:
            matched = any(all(k in value for k in alt) for alt in rule["any_of_keys"])
            if not matched:
                add("NOT_APPLICABLE_NOT_DECLARED",
                    f"{key} must contain one of {rule['any_of_keys']}")
            elif not all(non_empty(value[k]) for k in value if k in
                         [kk for alt in rule["any_of_keys"] for kk in alt]):
                add("EMPTY_FIELD", f"{key} declares an alternative but leaves a listed value empty")
        for nested in rule.get("required_keys", []):
            if nested not in value:
                add("MISSING_FIELD", f"{key}.{nested}")
            elif not non_empty(value[nested]):
                add("EMPTY_FIELD", f"{key}.{nested}")

    for key, rule in spec.get("optional_objects", {}).items():
        if key not in inst:
            continue
        value = inst[key]
        if not isinstance(value, dict):
            add("INVALID_FIELD_TYPE", f"{key} must be an object")
            continue
        for nested in rule.get("required_keys", []):
            if nested not in value:
                add("MISSING_FIELD", f"{key}.{nested}")
            elif not non_empty(value[nested]):
                add("EMPTY_FIELD", f"{key}.{nested}")

    for key in spec.get("optional_bools", []):
        if key in inst and not isinstance(inst[key], bool):
            add("INVALID_FIELD_TYPE", f"{key} must be a boolean")

    for key in schema.get("forbidden_self_acceptance_fields", []):
        if key in inst:
            add("SELF_REPORT_ACCEPTANCE",
                f"{key} present: executor self-report is evidence input, not Acceptance authority")

    if kind == "execution_result":
        errors.extend(validate_results(inst, schema))

    errors.extend(validate_ads_scratch(inst, schema))

    return errors


def validate_ads_scratch(inst: dict, schema: dict):
    """#126 Gate D1 rules (v2 projection). Structure is checked by the generic rules above; these are the
    semantic ones that a self-report could otherwise satisfy on paper:

    - a v1 instance must not carry the v2 fields (v1 is not an escape hatch from the binding);
    - the bound execution directory must be inside the declared scratch root;
    - the binding's execution id must be the artifact's execution id;
    - a postflight status must be a known status, and CLEAN is only honest when nothing is unknown,
      missing or failed;
    - a retained entry must carry a reason and a release condition.
    """
    errors = []

    def add(code, msg):
        errors.append((code, msg))

    spec = schema.get("ads_scratch", {})
    binding_field = spec.get("binding_field", "ads_scratch_binding")
    report_field = spec.get("report_field", "ads_scratch_report")
    version = inst.get("contract_version")
    is_v1 = version == 1
    has_binding = binding_field in inst
    has_report = report_field in inst

    if is_v1 and spec.get("v1_must_not_declare", True) and (has_binding or has_report):
        add("V1_WITH_V2_FIELD",
            f"contract_version=1 must not declare {binding_field}/{report_field}: "
            "v1 is not an escape hatch from the ADS-scratch binding")

    if has_binding:
        binding = inst.get(binding_field)
        if not isinstance(binding, dict):
            add("INVALID_FIELD_TYPE", f"{binding_field} must be an object")
        else:
            scratch_root = str(binding.get("scratch_root", "")).replace("\\", "/").rstrip("/")
            execution_dir = str(binding.get("execution_dir", "")).replace("\\", "/").rstrip("/")
            if scratch_root and execution_dir and not execution_dir.startswith(scratch_root + "/"):
                add("SCRATCH_BINDING_OUTSIDE_ROOT",
                    f"execution_dir {execution_dir!r} is not inside scratch_root {scratch_root!r}")
            if binding.get("execution_id") and binding.get("execution_id") != inst.get("execution_id"):
                add("SCRATCH_BINDING_ID_MISMATCH",
                    f"binding execution_id {binding.get('execution_id')!r} != artifact "
                    f"{inst.get('execution_id')!r}")
            policy = binding.get("cleanup_policy")
            allowed_policies = spec.get("cleanup_policies", [])
            if policy not in allowed_policies:
                if policy == "NOT_APPLICABLE" and not str(binding.get("cleanup_not_applicable_reason", "")).strip():
                    add("NOT_APPLICABLE_NOT_DECLARED",
                        "cleanup_policy=NOT_APPLICABLE requires a non-empty reason")
                else:
                    add("INVALID_FIELD_TYPE",
                        f"cleanup_policy must be one of {allowed_policies} (got {policy!r})")

    if has_report:
        report = inst.get(report_field)
        if not isinstance(report, dict):
            add("INVALID_FIELD_TYPE", f"{report_field} must be an object")
        else:
            statuses = spec.get("postflight_statuses", [])
            status = report.get("postflight_status")
            if status not in statuses:
                add("INVALID_FIELD_TYPE",
                    f"postflight_status must be one of {statuses} (got {status!r})")
            for key in ("owned_count", "cleaned_count", "unknown", "cleanup_failures"):
                if key in report and not is_int(report[key]):
                    add("INVALID_FIELD_TYPE", f"{report_field}.{key} must be an integer")
                elif key in report and report[key] < 0:
                    add("INVALID_FIELD_TYPE", f"{report_field}.{key} must not be negative")
            if status == "CLEAN":
                blocking = []
                for key in ("unknown", "cleanup_failures"):
                    if report.get(key):
                        blocking.append(f"{key}={report.get(key)}")
                if report.get("missing"):
                    blocking.append(f"missing={report.get('missing')}")
                if blocking:
                    add("FALSE_PASS",
                        f"postflight CLEAN is claimed while {', '.join(blocking)}")
            retained = report.get("retained")
            if retained is not None:
                if not isinstance(retained, list):
                    add("INVALID_FIELD_TYPE", f"{report_field}.retained must be a list")
                else:
                    required = spec.get("retained_entry_required_keys", [])
                    for entry in retained:
                        if not isinstance(entry, dict):
                            add("INVALID_FIELD_TYPE", "a retained entry must be an object")
                            continue
                        for key in required:
                            if not non_empty(entry.get(key)):
                                add("EMPTY_FIELD", f"retained entry missing {key}")

    return errors


def validate_results(inst: dict, schema: dict):
    """Truth-value rules for the validation records (projection of the #105 invariant)."""
    errors = []

    def add(code, msg):
        errors.append((code, msg))

    rec_spec = schema["validation_record"]
    state_field = rec_spec["state_field"]
    pass_field = rec_spec["pass_claim_field"]
    exit_field = rec_spec["exit_code_field"]
    states = schema["validation_states"]
    records = inst.get("validation")
    claim = inst.get("verification_claim")

    if claim not in schema["verification_claims"]:
        add("INVALID_VERIFICATION_CLAIM", f"verification_claim={claim!r}")

    if not isinstance(records, list):
        return errors

    states_seen = []
    for idx, rec in enumerate(records):
        where = f"validation[{idx}]"
        if not isinstance(rec, dict):
            add("INVALID_FIELD_TYPE", f"{where} must be an object")
            continue
        for key in rec_spec["required_non_empty_strings"]:
            if key not in rec:
                add("MISSING_FIELD", f"{where}.{key}")
            elif not isinstance(rec[key], str):
                add("INVALID_FIELD_TYPE", f"{where}.{key} must be a string")
            elif not rec[key].strip():
                add("EMPTY_FIELD", f"{where}.{key}")
        for key in rec_spec["required_keys"]:
            if key not in rec:
                add("MISSING_FIELD", f"{where}.{key}")
        for key in rec_spec["required_bools"]:
            if key not in rec:
                add("MISSING_FIELD", f"{where}.{key}")
            elif not isinstance(rec[key], bool):
                add("INVALID_FIELD_TYPE", f"{where}.{key} must be a boolean")

        state = rec.get(state_field)
        if state not in states:
            add("INVALID_STATE", f"{where}.{state_field}={state!r} not in {states}")
            continue
        states_seen.append(state)

        if rec.get(pass_field) is True and state != rec_spec["pass_state"]:
            add("FALSE_PASS",
                f"{where}.{pass_field}=true while {state_field}={state} "
                f"(only {rec_spec['pass_state']} may claim PASS)")

        if exit_field in rec:
            code = rec[exit_field]
            if state == rec_spec["pass_state"]:
                if code not in rec_spec["exit_code_accepted"]:
                    add("EXIT_CODE_INVALID_FOR_STATE", f"{where}.{exit_field}={code!r} for {state}")
            elif state in rec_spec["exit_code_required_null_states"]:
                if code is not None:
                    add("EXIT_CODE_INVALID_FOR_STATE",
                        f"{where}.{exit_field} must be null for {state} (got {code!r})")
            elif not is_int(code):
                add("INVALID_FIELD_TYPE", f"{where}.{exit_field} must be an integer")

    if claim == "PASS":
        if not states_seen:
            add("NOT_RUN_AS_PASS",
                "verification_claim=PASS with no validation records: NOT_RUN must not collapse into PASS")
        elif any(s != "PASS" for s in states_seen):
            add("PASS_WITH_NON_PASS_RECORD",
                f"verification_claim=PASS while records report {sorted(set(states_seen))}")

    return errors


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--report")
    ap.add_argument("--conformance", action="store_true",
                    help="run every fixture in the fixture directory and compare with expected-v1.json")
    a = ap.parse_args()
    root = Path(a.root).resolve()

    counters = {k: 0 for k in [
        "missing_artifact", "invalid_json", "unknown_version", "unknown_artifact_kind",
        "missing_field", "empty_field", "invalid_field_type", "not_applicable_not_declared",
        "invalid_state", "false_pass", "not_run_as_pass", "pass_with_non_pass_record",
        "invalid_verification_claim", "self_report_acceptance", "exit_code_invalid_for_state",
        "v1_with_v2_field", "scratch_binding_outside_root", "scratch_binding_id_mismatch",
        "cases_total", "cases_failed",
    ]}
    code_to_counter = {
        "MISSING_ARTIFACT": "missing_artifact", "INVALID_JSON": "invalid_json",
        "UNKNOWN_VERSION": "unknown_version", "UNKNOWN_ARTIFACT_KIND": "unknown_artifact_kind",
        "MISSING_FIELD": "missing_field", "EMPTY_FIELD": "empty_field",
        "INVALID_FIELD_TYPE": "invalid_field_type",
        "NOT_APPLICABLE_NOT_DECLARED": "not_applicable_not_declared",
        "INVALID_STATE": "invalid_state", "FALSE_PASS": "false_pass",
        "NOT_RUN_AS_PASS": "not_run_as_pass",
        "PASS_WITH_NON_PASS_RECORD": "pass_with_non_pass_record",
        "INVALID_VERIFICATION_CLAIM": "invalid_verification_claim",
        "SELF_REPORT_ACCEPTANCE": "self_report_acceptance",
        "EXIT_CODE_INVALID_FOR_STATE": "exit_code_invalid_for_state",
        "V1_WITH_V2_FIELD": "v1_with_v2_field",
        "SCRATCH_BINDING_OUTSIDE_ROOT": "scratch_binding_outside_root",
        "SCRATCH_BINDING_ID_MISMATCH": "scratch_binding_id_mismatch",
    }

    errors: list[str] = []
    detailed: list[dict] = []

    def record(where, problems, fail=True):
        """Tally problems. In conformance mode an expected problem is telemetry, not failure:
        only a mismatch between fixture expectation and behaviour fails the suite."""
        for code, msg in problems:
            counters[code_to_counter.get(code, "missing_field")] += 1
            detailed.append({"where": where, "code": code, "message": msg})
            if fail:
                errors.append(f"[{code}] {where}: {msg}")

    for rel in [SCHEMA_REL] + DOC_RELS:
        if not (root / rel).exists():
            counters["missing_artifact"] += 1
            errors.append(f"[MISSING_ARTIFACT] {rel}")
    schema, err = load_json(root / SCHEMA_REL)
    if err:
        counters["invalid_json"] += 1
        errors.append(f"[INVALID_JSON] {SCHEMA_REL}: {err}")
        print(json.dumps({"gate": "REWORK", "counters": counters, "errors": errors}, ensure_ascii=False, indent=2))
        return 1

    cases = []
    if a.conformance:
        expected, err = load_json(root / EXPECTED_REL)
        if err:
            counters["missing_artifact"] += 1
            errors.append(f"[MISSING_ARTIFACT] {EXPECTED_REL}: {err}")
            expected = {}
        for name in sorted(expected):
            inst, err = load_json(root / FIXTURE_DIR_REL / name)
            if err:
                counters["invalid_json"] += 1
                errors.append(f"[INVALID_JSON] {name}: {err}")
                counters["cases_total"] += 1
                counters["cases_failed"] += 1
                cases.append({"case": name, "ok": False, "detail": "unparseable"})
                continue
            problems = validate_instance(inst, schema)
            codes = sorted({c for c, _ in problems})
            messages = " | ".join(f"{c}: {m}" for c, m in problems)
            record(name, problems, fail=False)
            want = expected[name]
            gate = "PASS" if not problems else "REWORK"
            missing_mention = [frag for frag in want.get("must_mention", []) if frag not in messages]
            ok = (codes == sorted(want["must_include"])
                  and gate == want["gate"]
                  and not missing_mention)
            counters["cases_total"] += 1
            if not ok:
                counters["cases_failed"] += 1
                errors.append(
                    f"[CONFORMANCE_MISMATCH] {name}: expected gate={want['gate']} "
                    f"codes={sorted(want['must_include'])} "
                    f"mention={want.get('must_mention', [])} got gate={gate} codes={codes} "
                    f"missing_mention={missing_mention}")
            cases.append({"case": name, "gate": gate, "codes": codes,
                          "expected_gate": want["gate"],
                          "expected_codes": sorted(want["must_include"]),
                          "missing_mention": missing_mention, "ok": ok})
    else:
        for name in VALID_CASES:
            inst, err = load_json(root / FIXTURE_DIR_REL / name)
            if err:
                counters["missing_artifact"] += 1
                counters["cases_total"] += 1
                counters["cases_failed"] += 1
                errors.append(f"[MISSING_ARTIFACT] {FIXTURE_DIR_REL}/{name}: {err}")
                continue
            problems = validate_instance(inst, schema)
            record(name, problems)
            counters["cases_total"] += 1
            if problems:
                counters["cases_failed"] += 1
            cases.append({"case": name, "gate": "PASS" if not problems else "REWORK",
                          "codes": sorted({c for c, _ in problems}), "ok": not problems})

    out = {
        "gate": "PASS" if not errors else "REWORK",
        "mode": "conformance" if a.conformance else "instances",
        "schema_version": schema.get("current_version"),
        "counters": counters,
        "cases": cases,
        "errors": errors,
    }
    text = json.dumps(out, ensure_ascii=False, indent=2)
    print(text)
    if a.report:
        Path(a.report).write_text(text + "\n", encoding="utf-8")
    return 0 if not errors else 1


if __name__ == "__main__":
    sys.exit(main())
