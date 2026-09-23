#!/usr/bin/env python3
from __future__ import annotations
import argparse, hashlib, json, re, sys
from collections import Counter
from pathlib import Path

ALLOWED_PRIORITY={"P0","P1","P2"}
ALLOWED_STATE={"ACCEPTED","CANDIDATE","SUPERSEDED","REJECTED"}
REQ_HEADING_RE=re.compile(r"^###\s+(PR-[A-Z]+-\d{3})[：:]",re.M)

def load_json(p:Path): return json.loads(p.read_text(encoding="utf-8"))
def git_blob_sha(p:Path):
    b=p.read_bytes()
    return hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest()

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--root",default=".")
    ap.add_argument("--report")
    a=ap.parse_args()
    root=Path(a.root).resolve()
    idxp=root/"docs/product/requirements/product-requirements-registry-v1.json"
    evp=root/"docs/product/requirements/requirement-evidence-ledger-v1.json"
    mapp=root/"docs/product/requirements/product-design-traceability-v1.json"
    manp=root/"docs/product/requirements/requirements-baseline-manifest-v1.json"
    prdp=root/"docs/product/hyagent-product-requirements-v1.md"
    required=[idxp,evp,mapp,manp,prdp]
    errors=[]
    counters={k:0 for k in [
        "duplicate_requirement_id","missing_p0_provenance","missing_p0_lifecycle",
        "missing_p0_acceptance","invalid_priority","unmapped_p0_requirement",
        "stale_mapping","missing_registry_id_in_prd","unregistered_prd_requirement",
        "unknown_provenance_ref","requirements_total_mismatch"
    ]}
    for p in required:
        if not p.exists(): errors.append(f"missing artifact: {p.relative_to(root)}")
    if errors:
        out={"gate":"REWORK","counters":counters,"errors":errors}
        print(json.dumps(out,ensure_ascii=False,indent=2)); return 1

    idx=load_json(idxp); ledger=load_json(evp); mapping=load_json(mapp); manifest=load_json(manp)
    reqs=[]
    for rel in idx["parts"]:
        p=root/rel
        if not p.exists():
            errors.append(f"missing registry part: {rel}"); continue
        reqs.extend(load_json(p)["requirements"])

    if len(reqs)!=idx.get("requirements_total"):
        counters["requirements_total_mismatch"]=1
        errors.append(f"requirements total mismatch: index={idx.get('requirements_total')} actual={len(reqs)}")

    ids=[r["id"] for r in reqs]
    dup=[rid for rid,n in Counter(ids).items() if n>1]
    counters["duplicate_requirement_id"]=len(dup)
    errors += [f"duplicate requirement id: {x}" for x in dup]

    eids={e["id"] for e in ledger["evidence"]}
    for r in reqs:
        rid=r["id"]; pr=r.get("priority"); st=r.get("state"); prov=r.get("provenance") or []
        if pr not in ALLOWED_PRIORITY:
            counters["invalid_priority"]+=1; errors.append(f"invalid priority: {rid}={pr}")
        if st not in ALLOWED_STATE:
            if pr=="P0": counters["missing_p0_lifecycle"]+=1
            errors.append(f"invalid/missing lifecycle: {rid}={st}")
        for ref in prov:
            if ref not in eids:
                counters["unknown_provenance_ref"]+=1; errors.append(f"unknown provenance: {rid}->{ref}")
        if pr=="P0":
            if not prov:
                counters["missing_p0_provenance"]+=1; errors.append(f"missing P0 provenance: {rid}")
            if not st:
                counters["missing_p0_lifecycle"]+=1; errors.append(f"missing P0 lifecycle: {rid}")
            if not str(r.get("acceptance") or "").strip():
                counters["missing_p0_acceptance"]+=1; errors.append(f"missing P0 acceptance: {rid}")
            if not r.get("product_design_refs"):
                counters["unmapped_p0_requirement"]+=1; errors.append(f"unmapped P0 requirement: {rid}")

    prd_ids=set(REQ_HEADING_RE.findall(prdp.read_text(encoding="utf-8")))
    reg_ids=set(ids)
    missing=sorted(reg_ids-prd_ids); extra=sorted(prd_ids-reg_ids)
    counters["missing_registry_id_in_prd"]=len(missing)
    counters["unregistered_prd_requirement"]=len(extra)
    errors += [f"registry id missing in PRD: {x}" for x in missing]
    errors += [f"PRD id missing in registry: {x}" for x in extra]

    if mapping.get("requirements_baseline_id")!=idx.get("baseline_id"):
        counters["stale_mapping"]+=1; errors.append("mapping baseline_id != registry baseline_id")

    for art in manifest.get("artifacts",[]):
        p=root/art["path"]
        if not p.exists():
            counters["stale_mapping"]+=1; errors.append(f"bound artifact missing: {art['path']}"); continue
        actual=git_blob_sha(p)
        if actual!=art["git_blob_sha"]:
            counters["stale_mapping"]+=1
            errors.append(f"stale binding: {art['path']} expected={art['git_blob_sha']} actual={actual}")

    out={
        "gate":"PASS" if not errors else "REWORK",
        "requirements_total":len(reqs),
        "p0_total":sum(r["priority"]=="P0" for r in reqs),
        "accepted_total":sum(r["state"]=="ACCEPTED" for r in reqs),
        "candidate_total":sum(r["state"]=="CANDIDATE" for r in reqs),
        "counters":counters,
        "errors":errors
    }
    text=json.dumps(out,ensure_ascii=False,indent=2)
    print(text)
    if a.report: Path(a.report).write_text(text+"\n",encoding="utf-8")
    return 0 if not errors else 1

if __name__=="__main__":
    sys.exit(main())
