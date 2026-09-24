#!/usr/bin/env python3
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PRD = ROOT / "docs/product/hyagent-product-requirements-v2.md"
LEARNING_REQ = ROOT / "docs/product/requirements/target-product-learning-requirements-v1.md"
DESIGN = ROOT / "docs/product/hyagent-product-design-v3.md"
DESIGN_LEARNING = ROOT / "docs/product/hyagent-product-design-v3-learning-extension.md"
ROADMAP = ROOT / "docs/product/product-realization-roadmap-v1.md"
LEDGER = ROOT / "docs/product/requirements/requirement-evidence-ledger-v1.json"
MAP = ROOT / "docs/product/requirements/target-requirements-product-design-map-v2.json"
REGISTRY = ROOT / "docs/product/requirements/target-product-requirements-registry-v2.json"

ALLOWED_STATE = {"ACCEPTED", "CANDIDATE", "SUPERSEDED", "REJECTED"}
ALLOWED_IMPORTANCE = {"CORE", "STRATEGIC", "EXTENSION"}
ALLOWED_HORIZON = {"FOUNDATIONAL", "PLATFORM", "SCALE", "ECOSYSTEM"}
REQUIRED_FAMILIES = {
    "PR-G", "PR-U", "PR-FORM", "PR-PROJ", "PR-GOAL", "PR-REQ", "PR-DES", "PR-DEC",
    "PR-ROLE", "PR-COLLAB", "PR-ENG", "PR-VER", "PR-DEL", "PR-PI", "PR-CAP", "PR-LTE",
    "PR-SEC", "PR-ECO", "PR-NFR", "PR-OPS", "PR-UX", "PR-PORT", "PR-LEARN", "PR-ALIGN"
}
REQUIRED_DESIGN_TERMS = [
    "Portfolio", "Program", "Professional Capability", "Team 产品形态", "Enterprise 产品形态",
    "Remote", "Distributed", "Provider / Model / Tool Ecosystem", "Offline / Degraded Mode",
    "Product Ownership / Portability", "Product Upgrade / Compatibility"
]
REQUIRED_LEARNING_DESIGN_TERMS = [
    "Product Learning", "Human Correction", "Alignment Guard", "Learning Candidate", "Failure Signature",
    "Guard", "Pattern", "Experience", "Self-hosting", "LOCAL → CANDIDATE → ACCEPTED → DEPRECATED"
]
REQUIRED_ROADMAP_TERMS = ["Slice 0", "Slice 1", "Slice 2", "Slice 3", "Slice 4+", "NONE", "MINIMUM", "USABLE"]


def family(req_id: str) -> str:
    parts = req_id.split("-")
    if len(parts) < 3:
        return req_id
    return "-".join(parts[:-1])


def main() -> int:
    errors = []
    counters = {
        "duplicate_requirement_id": 0,
        "missing_metadata": 0,
        "invalid_state": 0,
        "invalid_importance": 0,
        "invalid_horizon": 0,
        "unknown_provenance": 0,
        "missing_family_mapping": 0,
        "missing_required_family": 0,
        "slice_coupling_in_requirement_metadata": 0,
        "missing_long_term_design_term": 0,
        "missing_learning_design_term": 0,
        "missing_roadmap_term": 0,
        "registry_count_mismatch": 0,
        "registry_extension_mismatch": 0,
    }

    requirement_texts = [PRD.read_text(encoding="utf-8"), LEARNING_REQ.read_text(encoding="utf-8")]
    all_requirements_text = "\n\n".join(requirement_texts)
    design = DESIGN.read_text(encoding="utf-8")
    design_learning = DESIGN_LEARNING.read_text(encoding="utf-8")
    roadmap = ROADMAP.read_text(encoding="utf-8")
    ledger = json.loads(LEDGER.read_text(encoding="utf-8"))
    mapping = json.loads(MAP.read_text(encoding="utf-8"))
    registry = json.loads(REGISTRY.read_text(encoding="utf-8"))

    evidence_ids = {e["id"] for e in ledger["evidence"]}
    family_map = mapping["families"]

    expected_extension = "docs/product/requirements/target-product-learning-requirements-v1.md"
    if expected_extension not in registry.get("canonical_extensions", []):
        counters["registry_extension_mismatch"] += 1
        errors.append("registry missing Product Learning canonical extension")

    heading_re = re.compile(r"^## (PR-[A-Z]+(?:-[A-Z]+)*-\d{3})\s+—\s+(.+)$", re.M)
    matches = list(heading_re.finditer(all_requirements_text))
    seen = set()
    families = set()
    requirements = []

    for i, m in enumerate(matches):
        req_id, title = m.group(1), m.group(2).strip()
        if req_id in seen:
            counters["duplicate_requirement_id"] += 1
            errors.append(f"duplicate id: {req_id}")
        seen.add(req_id)
        fam = family(req_id)
        families.add(fam)

        start = m.end()
        end = matches[i + 1].start() if i + 1 < len(matches) else len(all_requirements_text)
        block = all_requirements_text[start:end]
        meta = re.search(r"\*\*State：([^*]+)\*\*", block)
        if not meta:
            counters["missing_metadata"] += 1
            errors.append(f"missing State metadata: {req_id}")
            continue
        tokens = [x.strip() for x in meta.group(1).split("/")]
        if len(tokens) < 4:
            counters["missing_metadata"] += 1
            errors.append(f"metadata needs state/importance/horizon/provenance: {req_id}: {tokens}")
            continue
        state, importance, horizon = tokens[0], tokens[1], tokens[2]
        prov_text = "/".join(tokens[3:])
        prov_ids = re.findall(r"RE-[A-Z]+-\d{3}", prov_text)

        if state not in ALLOWED_STATE:
            counters["invalid_state"] += 1
            errors.append(f"invalid state {state}: {req_id}")
        if importance not in ALLOWED_IMPORTANCE:
            counters["invalid_importance"] += 1
            errors.append(f"invalid importance {importance}: {req_id}")
        if horizon not in ALLOWED_HORIZON:
            counters["invalid_horizon"] += 1
            errors.append(f"invalid horizon {horizon}: {req_id}")
        for p in prov_ids:
            if p not in evidence_ids:
                counters["unknown_provenance"] += 1
                errors.append(f"unknown provenance {p}: {req_id}")
        if fam not in family_map:
            counters["missing_family_mapping"] += 1
            errors.append(f"missing family mapping: {fam} for {req_id}")
        requirements.append((req_id, title, state, importance, horizon, prov_ids))

    for fam in sorted(REQUIRED_FAMILIES - families):
        counters["missing_required_family"] += 1
        errors.append(f"required long-term family absent: {fam}")

    if len(requirements) != registry.get("expected_requirement_count"):
        counters["registry_count_mismatch"] += 1
        errors.append(
            f"registry expected_requirement_count={registry.get('expected_requirement_count')} actual={len(requirements)}"
        )

    # Target requirement metadata must not encode release sequencing.
    if re.search(r"\*\*(?:优先级|Slice|Release|first_realization_slice)：", all_requirements_text):
        counters["slice_coupling_in_requirement_metadata"] += 1
        errors.append("target requirement metadata still contains priority/slice/release sequencing fields")

    for term in REQUIRED_DESIGN_TERMS:
        if term not in design:
            counters["missing_long_term_design_term"] += 1
            errors.append(f"product design missing long-term term: {term}")

    for term in REQUIRED_LEARNING_DESIGN_TERMS:
        if term not in design_learning:
            counters["missing_learning_design_term"] += 1
            errors.append(f"product learning design missing term: {term}")

    for term in REQUIRED_ROADMAP_TERMS:
        if term not in roadmap:
            counters["missing_roadmap_term"] += 1
            errors.append(f"roadmap missing term: {term}")

    result = {
        "gate": "PASS" if not errors else "REWORK",
        "requirements_total": len(requirements),
        "accepted": sum(1 for r in requirements if r[2] == "ACCEPTED"),
        "candidate": sum(1 for r in requirements if r[2] == "CANDIDATE"),
        "importance": {x: sum(1 for r in requirements if r[3] == x) for x in sorted(ALLOWED_IMPORTANCE)},
        "horizon": {x: sum(1 for r in requirements if r[4] == x) for x in sorted(ALLOWED_HORIZON)},
        "counters": counters,
        "errors": errors,
    }
    print(json.dumps(result, ensure_ascii=False, indent=2))
    return 0 if not errors else 1


if __name__ == "__main__":
    sys.exit(main())
