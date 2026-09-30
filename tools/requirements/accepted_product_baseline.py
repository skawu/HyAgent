#!/usr/bin/env python3
"""Resolve the CURRENT accepted HyAgent product baseline from the accepted supersession chain.

Why this module exists (Issue #113): the two requirement validators were hard-bound to
superseded carriers (registry/manifest/PRD V1 for the first, Requirements V2 / Product
Design V3 / registry-map V2 for the second). Their REWORK therefore proved nothing about
the accepted baseline. Binding must follow the accepted Human authority
(`.agents/decisions/product/HYDEC-20260928-002`: Requirements V4 + Product Design V5),
expressed through the registry supersession chain -- never through filename age and never
through an older README projection.

Deterministic resolution rules (fail closed on anything ambiguous):

1. load every `target-product-requirements-registry-v*.json`;
2. a registry is CURRENT iff its `status` starts with ACCEPTED and it is not listed in any
   other registry's `supersedes`; zero or more than one candidate is an error;
3. the current registry must supersede every other ACCEPTED registry (chain completeness);
4. `canonical_source` (requirements), `product_design`, gate evidence and gate decision must
   exist; the decision must be status ACCEPTED;
5. the mapping is the ACCEPTED mapping bound to the current registry; exactly one must exist;
6. every accepted product decision's baseline must be superseded by the current baseline,
   otherwise two accepted Human authorities disagree -> conflict error.

Errors are returned as (code, message) pairs so callers can classify them; nothing here
mutates the repository.
"""
from __future__ import annotations
import json
import re
from pathlib import Path

REGISTRY_GLOB = "docs/product/requirements/target-product-requirements-registry-v*.json"
MAP_GLOB = "docs/product/requirements/target-requirements-product-design-map-v*.json"
EVIDENCE_DIR = ".agents/requirements/evidence"
DECISION_DIR = ".agents/decisions/product"
KNOWN_REGISTRY_SCHEMA_VERSIONS = {2, 3, 4}
ACCEPTED = "ACCEPTED"
DECISION_STATUS_RE = re.compile(r"^>\s*状态：\s*(\S+)", re.M)
RANGE_RE = re.compile(r"^(HRE-\d{8}-\d{3})\.\.(HRE-\d{8}-\d{3})$")


class BaselineError(Exception):
    """Raised only for unusable inputs (unparseable files). All semantic problems are
    reported as error codes so the caller stays in control of the verdict."""


def _load_json(path: Path):
    try:
        return json.loads(path.read_text(encoding="utf-8")), None
    except Exception as exc:
        return None, str(exc)


def _rel(root: Path, path: Path) -> str:
    return path.relative_to(root).as_posix()


def resolve(root: Path):
    """Return (baseline_dict_or_None, errors). baseline contains the effective binding."""
    root = Path(root).resolve()
    errors: list[tuple[str, str]] = []

    def err(code, msg):
        errors.append((code, msg))

    registry_paths = sorted(root.glob(REGISTRY_GLOB))
    if not registry_paths:
        err("MISSING_CURRENT_BASELINE", f"no registry matched {REGISTRY_GLOB}")
        return None, errors

    registries = []
    for p in registry_paths:
        data, problem = _load_json(p)
        if problem:
            err("INVALID_JSON", f"{_rel(root, p)}: {problem}")
            continue
        rel = _rel(root, p)
        sv = data.get("schema_version")
        if sv not in KNOWN_REGISTRY_SCHEMA_VERSIONS:
            err("UNKNOWN_SCHEMA_VERSION",
                f"{rel}: schema_version={sv!r} not in {sorted(KNOWN_REGISTRY_SCHEMA_VERSIONS)}")
        registries.append({"rel": rel, "path": p, "data": data})

    if errors:
        return None, errors

    superseded_paths = set()
    for r in registries:
        for target in (r["data"].get("supersedes") or []):
            superseded_paths.add(str(target))

    accepted = [r for r in registries if str(r["data"].get("status", "")).startswith(ACCEPTED)]
    if not accepted:
        err("MISSING_CURRENT_BASELINE", "no registry declares an ACCEPTED status")
        return None, errors

    candidates = [r for r in accepted if r["rel"] not in superseded_paths]
    if len(candidates) != 1:
        err("AMBIGUOUS_SUPERSESSION",
            "expected exactly one non-superseded ACCEPTED registry, found "
            + str([c["rel"] for c in candidates]))
        return None, errors
    current = candidates[0]
    reg = current["data"]

    # chain completeness: any ACCEPTED registry that is neither the current one nor listed in
    # some registry's `supersedes` would have made it a second candidate above, so reaching
    # this point already proves the chain is complete and unambiguous.

    for key in ("registry_id", "canonical_source", "product_design",
                "human_product_gate_evidence", "human_product_gate_decision",
                "expected_requirement_count"):
        if not reg.get(key):
            err("MISSING_REGISTRY_FIELD", f"{current['rel']}: missing {key}")
    if errors:
        return None, errors

    for key in ("canonical_source", "product_design", "human_product_gate_evidence",
                "human_product_gate_decision"):
        if not (root / reg[key]).exists():
            err("MISSING_ARTIFACT", f"{current['rel']}: {key} -> {reg[key]} does not exist")
    for src in (reg.get("analysis_sources") or []):
        if not (root / src).exists():
            err("MISSING_ARTIFACT", f"{current['rel']}: analysis_source {src} does not exist")
    if errors:
        return None, errors

    # gate decision must be ACCEPTED
    decision_text = (root / reg["human_product_gate_decision"]).read_text(encoding="utf-8")
    m = DECISION_STATUS_RE.search(decision_text)
    if not m:
        err("DECISION_STATUS_UNREADABLE",
            f"{reg['human_product_gate_decision']}: no '> 状态：' line found")
    elif not m.group(1).startswith(ACCEPTED):
        err("DECISION_NOT_ACCEPTED",
            f"{reg['human_product_gate_decision']}: status={m.group(1)}")

    # mapping bound to the current registry
    maps = []
    for p in sorted(root.glob(MAP_GLOB)):
        data, problem = _load_json(p)
        if problem:
            err("INVALID_JSON", f"{_rel(root, p)}: {problem}")
            continue
        maps.append({"rel": _rel(root, p), "data": data})
    bound = [m for m in maps
             if str(m["data"].get("status", "")).startswith(ACCEPTED)
             and m["data"].get("target_requirements_registry") == current["rel"]]
    if len(bound) != 1:
        err("AMBIGUOUS_MAPPING",
            f"expected exactly one ACCEPTED mapping bound to {current['rel']}, found "
            + str([b["rel"] for b in bound]))
    if errors:
        return None, errors
    mapping = bound[0]

    # evidence range: every declared Human Requirement Evidence id must exist as a file
    rng = reg.get("new_human_evidence_range")
    if rng:
        m = RANGE_RE.match(str(rng).strip())
        if not m:
            err("UNREADABLE_EVIDENCE_RANGE", f"{current['rel']}: new_human_evidence_range={rng!r}")
        else:
            prefix, lo, hi = m.group(1).rsplit("-", 1)[0], int(m.group(1).rsplit("-", 1)[1]), \
                int(m.group(2).rsplit("-", 1)[1])
            for n in range(lo, hi + 1):
                eid = f"{prefix}-{n:03d}"
                if not list((root / EVIDENCE_DIR).glob(f"{eid}-*.md")):
                    err("MISSING_EVIDENCE", f"{eid} has no file under {EVIDENCE_DIR}")

    # no accepted product decision may point at a baseline this baseline does not supersede
    decision_dir = root / DECISION_DIR
    if decision_dir.is_dir():
        # comparisons stay repository-relative (both sides use the registry's own path strings)
        current_pair = {reg["canonical_source"], reg["product_design"]}
        superseded = {str(t) for t in (reg.get("supersedes") or [])}
        for dp in sorted(decision_dir.glob("*.md")):
            text = dp.read_text(encoding="utf-8")
            st = DECISION_STATUS_RE.search(text)
            if not st or not st.group(1).startswith(ACCEPTED):
                continue
            named = set(re.findall(r"docs/product/(hyagent-product-(?:requirements|design)-v\d+)\.md", text))
            if not named:
                continue
            unknown = [n for n in sorted(named)
                       if f"docs/product/{n}.md" not in current_pair
                       and f"docs/product/{n}.md" not in superseded]
            if unknown:
                err("AUTHORITY_CONFLICT",
                    f"{_rel(root, dp)} (ACCEPTED) names product baselines that the current "
                    f"baseline neither is nor supersedes: {sorted(unknown)}")

    if errors:
        return None, errors

    return {
        "registry": current["rel"],
        "registry_id": reg["registry_id"],
        "schema_version": reg["schema_version"],
        "requirements": reg["canonical_source"],
        "product_design": reg["product_design"],
        "mapping": mapping["rel"],
        "gate_evidence": reg["human_product_gate_evidence"],
        "gate_decision": reg["human_product_gate_decision"],
        "expected_requirement_count": reg["expected_requirement_count"],
        "supersedes": list(reg.get("supersedes") or []),
        "registry_data": reg,
        "mapping_data": mapping["data"],
    }, errors
