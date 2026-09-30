#!/usr/bin/env python3
"""Validate the long-term discipline of the CURRENT accepted product baseline.

Issue #113: this validator was hard-bound to Requirements V2 / Product Design V3 /
`target-requirements-product-design-map-v2.json` / the V1 realization roadmap, and it
demanded carrier structure that only those superseded documents had. Its REWORK therefore
said nothing about the accepted baseline (Requirements V4 / Product Design V5).

After rebinding, the long-term checks are derived from the accepted mapping itself, so the
discipline is version-independent:
- the mapping's family set must equal the family set actually present in the accepted
  requirements document (both directions, fail closed);
- per-family counts must match the accepted requirements document;
- no requirement may carry slice/release/priority sequencing metadata;
- every mapped product-design section must resolve to a heading in the accepted product
  design document, under the documented normalization below.

Removed carrier-specific checks (with reasons):
- `REQUIRED_FAMILIES` (PR-G/PR-U/...): the superseded V2 carrier's family vocabulary; the
  accepted mapping declares 15 `TPR-*` families and is the authority for coverage;
- `REQUIRED_DESIGN_TERMS` / `REQUIRED_LEARNING_DESIGN_TERMS`: V3-era design vocabulary
  (Portfolio / Program / Remote / Provider-Model-Tool Ecosystem / Learning Candidate ...)
  that the accepted Product Design V5 does not use; requiring it would be an old carrier
  expectation overriding an accepted baseline;
- `REQUIRED_ROADMAP_TERMS` (`Slice 0..4+`): the realization-roadmap slice vocabulary, which
  the accepted baseline does not use (the Slice-0 product framing was retired in #112);
- `registry canonical_source == ...requirements-v2.md` and the `canonical_extensions` check:
  hard-coded V2 binding; the real rule (the registry must point at the accepted requirements
  carrier) is now enforced through the resolved binding;
- the `**State：STATE/IMPORTANCE/HORIZON/provenance**` metadata requirement: V2 carrier
  structure, absent from the accepted V4 carrier by design.

Usage:
    python tools/requirements/validate_long_term_product_requirements.py --root .
"""
from __future__ import annotations
import argparse, json, re, sys
from collections import Counter
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
sys.dont_write_bytecode = True  # keep the repository free of __pycache__ noise (no .gitignore here)
import accepted_product_baseline as apb  # noqa: E402

REQ_HEADING_RE = re.compile(r"^###\s+(TPR-[A-Z]+-\d{3})\s*[—-]", re.M)
DESIGN_HEADING_RE = re.compile(r"^#{1,6}\s+(.+)$", re.M)
SEQ_METADATA_RE = re.compile(r"\*\*(?:优先级|Slice|Release|first_realization_slice)：")
NUMBERING_RE = re.compile(r"^\s*\d+(?:\.\d+)*[.、]?\s*")
QUOTE_FOLD = {"\u2018": "\u201c", "\u2019": "\u201d"}

COUNTER_KEYS = [
    "binding_error", "family_set_mismatch", "family_count_mismatch",
    "slice_coupling_in_requirement_metadata", "unresolved_design_section",
    "unparseable_requirements", "unparseable_design",
]


def normalize_heading(text: str) -> str:
    """Documented normalization for design-section matching.

    Two transformations only, both typographic:
    - strip a leading numeric section prefix ("15. ", "2.1 ") because the accepted Product
      Design V5 numbers its sections while the accepted mapping references them by title;
    - fold single curly quotes to double curly quotes because the mapping and the design
      document use different quote glyphs for the same title (verified character by
      character in #113 discovery: U+2018/U+2019 vs U+201C/U+201D).
    No word, term or ordering change is performed.
    """
    text = NUMBERING_RE.sub("", text.strip())
    for src, dst in QUOTE_FOLD.items():
        text = text.replace(src, dst)
    return text


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=str(Path(__file__).resolve().parents[2]))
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

    reqs_text = (root / binding["requirements"]).read_text(encoding="utf-8")
    design_text = (root / binding["product_design"]).read_text(encoding="utf-8")
    mapping = binding["mapping_data"]

    req_ids = REQ_HEADING_RE.findall(reqs_text)
    if not req_ids:
        err("UNPARSEABLE_REQUIREMENTS", f"no requirement headings in {binding['requirements']}")
    doc_families = Counter("-".join(i.split("-")[:-1]) for i in req_ids)
    map_families = {f: (s.get("requirement_count") or 0) for f, s in (mapping.get("families") or {}).items()}

    for fam in sorted(set(map_families) - set(doc_families)):
        err("FAMILY_SET_MISMATCH",
            f"mapping declares {fam} but it is absent from {binding['requirements']}")
    for fam in sorted(set(doc_families) - set(map_families)):
        err("FAMILY_SET_MISMATCH",
            f"{fam} present in {binding['requirements']} but not declared by the accepted mapping")
    for fam in sorted(set(map_families) & set(doc_families)):
        if map_families[fam] != doc_families[fam]:
            err("FAMILY_COUNT_MISMATCH",
                f"{fam}: mapping={map_families[fam]} requirements={doc_families[fam]}")

    hits = sorted({m.group(0) for m in SEQ_METADATA_RE.finditer(reqs_text)})
    if hits:
        err("SLICE_COUPLING_IN_REQUIREMENT_METADATA",
            f"found {len(hits)} field(s): {hits}")

    headings = {normalize_heading(h) for h in DESIGN_HEADING_RE.findall(design_text)}
    if not headings:
        err("UNPARSEABLE_DESIGN", f"no headings found in {binding['product_design']}")
    sections = sorted({s for spec in (mapping.get("families") or {}).values()
                       for s in (spec.get("product_design_sections") or [])})
    for s in [x for x in sections if normalize_heading(x) not in headings]:
        err("UNRESOLVED_DESIGN_SECTION", s)

    out = {
        "gate": "PASS" if not errors else "REWORK",
        "binding": {
            "registry": binding["registry"],
            "requirements": binding["requirements"],
            "product_design": binding["product_design"],
            "mapping": binding["mapping"],
            "gate_decision": binding["gate_decision"],
            "resolved_by": "accepted supersession chain (not filename age)",
        },
        "requirements_total": len(req_ids),
        "families": len(map_families),
        "design_sections_checked": len(sections),
        "p0_markers": len(re.findall(r"【P0】", reqs_text)),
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
