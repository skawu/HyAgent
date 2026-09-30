#!/usr/bin/env python3
"""#113 conformance: prove the rebinding is fail-closed, i.e. the PASS is not vacuous.

Builds synthetic product-baseline trees in a temporary directory and runs the real
resolver and both real validators (as subprocesses, so their CLI contract is exercised) on
each. Every negative case must produce the expected error code and a non-PASS gate.

Cases:
  01 current accepted chain resolves          -> resolver PASS
  02 missing registry                         -> MISSING_CURRENT_BASELINE
  03 unknown schema_version                   -> UNKNOWN_SCHEMA_VERSION
  04 ambiguous supersession (two currents)    -> AMBIGUOUS_SUPERSESSION
  05 mapping bound to a superseded registry   -> AMBIGUOUS_MAPPING
  06 gate decision not ACCEPTED               -> DECISION_NOT_ACCEPTED
  07 gate evidence missing                    -> MISSING_ARTIFACT
  08 declared evidence range incomplete       -> MISSING_EVIDENCE
  09 accepted decision names an unsuperseded baseline -> AUTHORITY_CONFLICT
  10 requirement count != registry expected   -> REQUIREMENTS_TOTAL_MISMATCH (validator 1 REWORK)
  11 family set mismatch                      -> FAMILY_SET_MISMATCH (validator 2 REWORK)
  12 mapped design section absent from design -> UNRESOLVED_DESIGN_SECTION (validator 2 REWORK)
  13 clean synthetic baseline                  -> both validators PASS

Usage:
    python tools/requirements/conformance_113_baseline_binding.py --root .
"""
from __future__ import annotations
import argparse, json, shutil, subprocess, sys, tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
RESOLVER = HERE / "accepted_product_baseline.py"
V1 = HERE / "validate_product_requirements.py"
V2 = HERE / "validate_long_term_product_requirements.py"

REQ_HEADING = "### TPR-CORE-{n:03d} — synthetic requirement\n"
DESIGN_HEADING = "# 1. 产品定义\n\n# 15. 要求执行闭环：设计必须回答“怎样保证做到”\n"
DESIGN_SECTION_A = "产品定义"
DESIGN_SECTION_B = "要求执行闭环：设计必须回答\u2018怎样保证做到\u2019"  # single-curly variant, as in the accepted map


def write(path: Path, text: str):
    path.parent.mkdir(parents=True, exist_ok=True)
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)


def registry(path: Path, *, status="ACCEPTED_TARGET_PRODUCT_REQUIREMENTS_BASELINE",
             schema=4, requirements="docs/product/hyagent-product-requirements-v4.md",
             design="docs/product/hyagent-product-design-v5.md",
             expected=2, supersedes=None,
             evidence=".agents/requirements/evidence/HRE-20260928-022-gate.md",
             decision=".agents/decisions/product/HYDEC-TEST-002.md", evidence_range=None):
    data = {
        "schema_version": schema,
        "registry_id": "HYREQ-TEST",
        "status": status,
        "canonical_source": requirements,
        "product_design": design,
        "human_product_gate": "PASS",
        "human_product_gate_evidence": evidence,
        "human_product_gate_decision": decision,
        "expected_requirement_count": expected,
        "supersedes": supersedes or [],
    }
    if evidence_range:
        data["new_human_evidence_range"] = evidence_range
    write(path, json.dumps(data, ensure_ascii=False, indent=2) + "\n")


def mapping(path: Path, *, registry_rel, families=None, expected=2, status="ACCEPTED_PRODUCT_BASELINE_MAPPING"):
    data = {
        "schema_version": 4,
        "status": status,
        "target_requirements": "docs/product/hyagent-product-requirements-v4.md",
        "target_requirements_registry": registry_rel,
        "product_design": "docs/product/hyagent-product-design-v5.md",
        "human_product_gate": "PASS",
        "families": families if families is not None else {
            "TPR-CORE": {"requirement_count": expected,
                         "product_design_sections": [DESIGN_SECTION_A, DESIGN_SECTION_B]},
        },
        "expected_requirement_count": expected,
        "mapped_requirement_count": expected,
        "coverage": "100% by family",
    }
    write(path, json.dumps(data, ensure_ascii=False, indent=2) + "\n")


def build(root: Path, *, count=2, design_text=DESIGN_HEADING, decision_status="ACCEPTED",
          evidence=True, evidence_range=None, expected=2, families=None,
          supersedes=None, extra_registry=None, map_registry_rel=None,
          decision_extra=""):
    write(root / "docs/product/hyagent-product-requirements-v4.md",
          "# Requirements\n\n" + "".join(REQ_HEADING.format(n=i) for i in range(1, count + 1)))
    write(root / "docs/product/hyagent-product-design-v5.md", design_text)
    reg_rel = "docs/product/requirements/target-product-requirements-registry-v4.json"
    registry(root / reg_rel, expected=expected, supersedes=supersedes, evidence_range=evidence_range)
    if extra_registry:
        name, kwargs = extra_registry
        registry(root / f"docs/product/requirements/{name}", **kwargs)
    mapping(root / "docs/product/requirements/target-requirements-product-design-map-v4.json",
            registry_rel=map_registry_rel or reg_rel, families=families, expected=expected)
    write(root / ".agents/decisions/product/HYDEC-TEST-002.md",
          f"# HYDEC-TEST-002\n\n> 状态：{decision_status}\n\n## Decision\n\n"
          f"- `docs/product/hyagent-product-requirements-v4.md`\n"
          f"- `docs/product/hyagent-product-design-v5.md`\n{decision_extra}")
    if evidence:
        write(root / ".agents/requirements/evidence/HRE-20260928-022-gate.md", "# gate evidence\n")
    return root


def run(script: Path, root: Path):
    p = subprocess.run([sys.executable, str(script), "--root", str(root)],
                       capture_output=True, text=True, encoding="utf-8", errors="replace")
    out = None
    try:
        out = json.loads(p.stdout)
    except Exception:
        pass
    if out is None:
        resolver = subprocess.run([sys.executable, str(script), "--root", str(root), "--json"],
                                  capture_output=True, text=True, encoding="utf-8", errors="replace")
        try:
            out = json.loads(resolver.stdout)
        except Exception:
            pass
    return p.returncode, out


def resolve(root: Path):
    code = (
        "import json,sys;"
        "sys.dont_write_bytecode=True;"
        "sys.path.insert(0, r'" + str(HERE) + "');"
        "import accepted_product_baseline as apb;"
        "from pathlib import Path;"
        "b,e=apb.resolve(Path(r'" + str(root) + "'));"
        "print(json.dumps({'resolved': bool(b), 'codes': sorted({c for c,_ in e}), 'errors': [m for _,m in e]}))"
    )
    p = subprocess.run([sys.executable, "-c", code], capture_output=True, text=True,
                       encoding="utf-8", errors="replace")
    try:
        return p.returncode, json.loads(p.stdout)
    except Exception:
        return p.returncode, None


CASES = []


def case(name, root, checks):
    CASES.append((name, root, checks))


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".")
    ap.add_argument("--report")
    a = ap.parse_args()

    tmp = Path(tempfile.mkdtemp(prefix="hy113-conformance-"))
    results = []

    def record(name, ok, detail):
        results.append({"case": name, "ok": bool(ok), "detail": detail})

    try:
        # 01 current chain resolves
        r = build(tmp / "c01")
        rc, out = resolve(r)
        record("01 current accepted chain resolves",
               out and out["resolved"] and not out["codes"], str(out))

        # 02 missing registry
        r = build(tmp / "c02")
        shutil.rmtree(r / "docs/product/requirements")
        rc, out = resolve(r)
        ok = out and not out["resolved"] and "MISSING_CURRENT_BASELINE" in out["codes"]
        record("02 missing registry -> MISSING_CURRENT_BASELINE", ok, str(out))

        # 03 unknown schema version
        r = build(tmp / "c03")
        registry(r / "docs/product/requirements/target-product-requirements-registry-v4.json",
                 schema=99, expected=2)
        rc, out = resolve(r)
        ok = out and "UNKNOWN_SCHEMA_VERSION" in out["codes"]
        record("03 unknown schema_version -> UNKNOWN_SCHEMA_VERSION", ok, str(out))

        # 04 ambiguous supersession
        r = build(tmp / "c04")
        registry(r / "docs/product/requirements/target-product-requirements-registry-v5.json",
                 expected=2, supersedes=[])
        rc, out = resolve(r)
        ok = out and "AMBIGUOUS_SUPERSESSION" in out["codes"]
        record("04 two ACCEPTED currents -> AMBIGUOUS_SUPERSESSION", ok, str(out))

        # 05 mapping bound to a superseded registry
        r = build(tmp / "c05")
        registry(r / "docs/product/requirements/target-product-requirements-registry-v3.json",
                 status="SUPERSEDED_BY_V4", schema=3, expected=2)
        mapping(r / "docs/product/requirements/target-requirements-product-design-map-v4.json",
                registry_rel="docs/product/requirements/target-product-requirements-registry-v3.json",
                expected=2)
        rc, out = resolve(r)
        ok = out and "AMBIGUOUS_MAPPING" in out["codes"]
        record("05 mapping bound to superseded registry -> AMBIGUOUS_MAPPING", ok, str(out))

        # 06 decision not accepted
        r = build(tmp / "c06", decision_status="REWORK")
        rc, out = resolve(r)
        ok = out and "DECISION_NOT_ACCEPTED" in out["codes"]
        record("06 gate decision not ACCEPTED -> DECISION_NOT_ACCEPTED", ok, str(out))

        # 07 gate evidence missing
        r = build(tmp / "c07", evidence=False)
        rc, out = resolve(r)
        ok = out and "MISSING_ARTIFACT" in out["codes"]
        record("07 gate evidence missing -> MISSING_ARTIFACT", ok, str(out))

        # 08 declared evidence range incomplete
        r = build(tmp / "c08", evidence_range="HRE-20260928-008..HRE-20260928-010")
        rc, out = resolve(r)
        ok = out and "MISSING_EVIDENCE" in out["codes"]
        record("08 evidence range incomplete -> MISSING_EVIDENCE", ok, str(out))

        # 09 accepted decision naming an unsuperseded baseline
        r = build(tmp / "c09")
        write(r / ".agents/decisions/product/HYDEC-TEST-003.md",
              "# HYDEC-TEST-003\n\n> 状态：ACCEPTED\n\n## Decision\n\n"
              "- `docs/product/hyagent-product-requirements-v6.md`\n")
        write(r / "docs/product/hyagent-product-requirements-v6.md", "# v6\n")
        rc, out = resolve(r)
        ok = out and "AUTHORITY_CONFLICT" in out["codes"]
        record("09 competing ACCEPTED baseline -> AUTHORITY_CONFLICT", ok, str(out))

        # 10 validator 1: count mismatch
        r = build(tmp / "c10", count=3, expected=2)
        rc, out = run(V1, r)
        ok = rc == 1 and out and out["gate"] == "REWORK" and "REQUIREMENTS_TOTAL_MISMATCH" in out["error_codes"]
        record("10 validator1 count mismatch -> REWORK/REQUIREMENTS_TOTAL_MISMATCH", ok,
               f"exit={rc} codes={out and out.get('error_codes')}")

        # 11 validator 2: family set mismatch
        r = build(tmp / "c11", count=2, expected=2,
                  families={"TPR-CORE": {"requirement_count": 1,
                                         "product_design_sections": [DESIGN_SECTION_A]},
                            "TPR-GHOST": {"requirement_count": 1,
                                          "product_design_sections": [DESIGN_SECTION_A]}})
        rc, out = run(V2, r)
        ok = rc == 1 and out and out["gate"] == "REWORK" and "FAMILY_SET_MISMATCH" in out["error_codes"]
        record("11 validator2 family set mismatch -> REWORK/FAMILY_SET_MISMATCH", ok,
               f"exit={rc} codes={out and out.get('error_codes')}")

        # 12 validator 2: mapped design section absent from the design document
        r = build(tmp / "c12", count=2, expected=2,
                  families={"TPR-CORE": {"requirement_count": 2,
                                         "product_design_sections": ["不存在的章节"]}})
        rc, out = run(V2, r)
        ok = rc == 1 and out and "UNRESOLVED_DESIGN_SECTION" in out["error_codes"]
        record("12 mapped section absent -> REWORK/UNRESOLVED_DESIGN_SECTION", ok,
               f"exit={rc} codes={out and out.get('error_codes')}")

        # 13 clean synthetic baseline: both validators PASS
        r = build(tmp / "c13")
        rc1, out1 = run(V1, r)
        rc2, out2 = run(V2, r)
        ok = (rc1 == 0 and out1 and out1["gate"] == "PASS"
              and rc2 == 0 and out2 and out2["gate"] == "PASS")
        record("13 clean synthetic baseline -> both validators PASS", ok,
               f"v1={rc1}/{out1 and out1.get('gate')} v2={rc2}/{out2 and out2.get('gate')}")

    finally:
        shutil.rmtree(tmp, ignore_errors=True)

    failed = [r for r in results if not r["ok"]]
    out = {
        "suite": "113-baseline-binding",
        "gate": "PASS" if not failed else "REWORK",
        "cases_total": len(results),
        "cases_failed": len(failed),
        "cases": results,
    }
    text = json.dumps(out, ensure_ascii=False, indent=2)
    print(text)
    if a.report:
        Path(a.report).write_text(text + "\n", encoding="utf-8")
    for r in results:
        print(f"  {'PASS' if r['ok'] else 'FAIL'}  {r['case']}")
    return 0 if not failed else 1


if __name__ == "__main__":
    sys.exit(main())
