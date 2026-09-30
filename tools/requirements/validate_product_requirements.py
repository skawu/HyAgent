#!/usr/bin/env python3
"""Validate the CURRENT accepted product-requirements baseline: structure and binding integrity.

Issue #113: this validator was hard-bound to the superseded V1 carriers
(`product-requirements-registry-v1.json`, `requirements-baseline-manifest-v1.json`,
`product-design-traceability-v1.json`, `hyagent-product-requirements-v1.md`) and to a
byte-level `git_blob_sha` manifest. Its REWORK therefore said nothing about the accepted
baseline. Binding is now resolved from the accepted supersession chain
(`accepted_product_baseline.resolve`), and the checks that remain semantically valid are
applied to whatever carrier that chain designates.

Carrier-specific checks that were removed (Issue #113), with reasons:
- `requirements-baseline-manifest-v1.json` byte-level `git_blob_sha` bindings: the V1
  manifest binds V1/V2 artifacts; blob-pinning every accepted document would make the
  validator fail on any legitimate projection edit (it is a carrier artifact, not product
  semantics) and V4/V5 declares no such manifest;
- V1 registry `parts[]` indirection and `baseline_id` equality with the V1 traceability
  mapping: the accepted V4 registry has no `parts`/`baseline_id`; the equivalent integrity
  is now the registry <-> mapping <-> requirements cross-binding below;
- `**State：**`-style per-requirement lifecycle metadata: the accepted V4 carrier expresses
  importance/provenance in its own structure, so demanding V1 metadata would be a carrier
  expectation overriding accepted product baselines.

Usage:
    python tools/requirements/validate_product_requirements.py --root .
"""
from __future__ import annotations
import argparse, json, re, sys
from collections import Counter
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
sys.dont_write_bytecode = True  # keep the repository free of __pycache__ noise (no .gitignore here)
import accepted_product_baseline as apb  # noqa: E402

REQ_HEADING_RE = re.compile(r"^###\s+(TPR-[A-Z]+-\d{3})\s*[—-]", re.M)

COUNTER_KEYS = [
    "binding_error", "missing_artifact", "duplicate_requirement_id", "requirements_total_mismatch",
    "mapping_registry_mismatch", "family_count_mismatch", "family_coverage_mismatch",
    "empty_design_sections", "unparseable_requirements",
]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--report")
    a = ap.parse_args()
    root = Path(a.root).resolve()

    counters = {k: 0 for k in COUNTER_KEYS}
    errors: list[str] = []
    codes: list[str] = []

    def err(code, msg):
        codes.append(code)
        if code in counters:
            counters[code] += 1
        else:
            counters["binding_error"] += 1
        errors.append(f"[{code}] {msg}")

    binding, binding_errors = apb.resolve(root)
    for code, msg in binding_errors:
        err(code, msg)
    if binding is None:
        out = {"gate": "REWORK", "binding": None, "counters": counters, "errors": errors}
        text = json.dumps(out, ensure_ascii=False, indent=2)
        print(text)
        if a.report:
            Path(a.report).write_text(text + "\n", encoding="utf-8")
        return 1

    reg = binding["registry_data"]
    mapping = binding["mapping_data"]
    reqs_path = root / binding["requirements"]
    design_path = root / binding["product_design"]

    for rel in (binding["requirements"], binding["product_design"],
                binding["mapping"], binding["gate_evidence"], binding["gate_decision"]):
        if not (root / rel).exists():
            err("MISSING_ARTIFACT", rel)

    req_ids = REQ_HEADING_RE.findall(reqs_path.read_text(encoding="utf-8"))
    if not req_ids:
        err("UNPARSEABLE_REQUIREMENTS",
            f"no requirement headings found in {binding['requirements']}")

    for x in sorted(r for r, n in Counter(req_ids).items() if n > 1):
        err("DUPLICATE_REQUIREMENT_ID", x)

    if len(req_ids) != binding["expected_requirement_count"]:
        err("REQUIREMENTS_TOTAL_MISMATCH",
            f"registry expected={binding['expected_requirement_count']} actual={len(req_ids)}")

    if mapping.get("target_requirements_registry") != binding["registry"]:
        err("MAPPING_REGISTRY_MISMATCH",
            f"{binding['mapping']} binds {mapping.get('target_requirements_registry')} "
            f"instead of {binding['registry']}")

    actual_families = Counter("-".join(i.split("-")[:-1]) for i in req_ids)
    families = mapping.get("families") or {}
    for fam, spec in families.items():
        want = spec.get("requirement_count")
        got = actual_families.get(fam, 0)
        if want != got:
            err("FAMILY_COUNT_MISMATCH", f"{fam}: mapping={want} requirements={got}")
        if not spec.get("product_design_sections"):
            err("EMPTY_DESIGN_SECTIONS", f"{fam} maps to no product design section")
    for fam in sorted(set(actual_families) - set(families)):
        err("FAMILY_COVERAGE_MISMATCH", f"{fam} present in requirements but unmapped")

    declared = sum((s.get("requirement_count") or 0) for s in families.values())
    if declared != binding["expected_requirement_count"]:
        err("FAMILY_COUNT_MISMATCH",
            f"mapping families sum={declared} registry expected={binding['expected_requirement_count']}")
    for key in ("expected_requirement_count", "mapped_requirement_count"):
        if mapping.get(key) != binding["expected_requirement_count"]:
            err("REQUIREMENTS_TOTAL_MISMATCH",
                f"mapping {key}={mapping.get(key)} registry expected={binding['expected_requirement_count']}")

    out = {
        "gate": "PASS" if not errors else "REWORK",
        "binding": {
            "registry": binding["registry"],
            "registry_id": binding["registry_id"],
            "requirements": binding["requirements"],
            "product_design": binding["product_design"],
            "mapping": binding["mapping"],
            "gate_decision": binding["gate_decision"],
            "resolved_by": "accepted supersession chain (not filename age)",
        },
        "requirements_total": len(req_ids),
        "families_total": len(families),
        "p0_markers": len(re.findall(r"【P0】", reqs_path.read_text(encoding="utf-8"))),
        "mapping_declared_total": declared,
        "counters": counters,
        "error_codes": sorted(set(codes)),
        "errors": errors,
    }
    text = json.dumps(out, ensure_ascii=False, indent=2)
    print(text)
    if a.report:
        Path(a.report).write_text(text + "\n", encoding="utf-8")
    return 0 if not errors else 1


if __name__ == "__main__":
    sys.exit(main())
