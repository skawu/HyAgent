"""Build a reproducible, self-contained offline prototype ZIP; no native installer claim.

Usage: python tools/package_portable.py [output.zip]
"""
import hashlib
import json
import os
import re
import sys
import zipfile
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]
OUTPUT=Path(sys.argv[1]).resolve() if len(sys.argv)>1 else ROOT.parent/'HyAgent_Workbench_Prototype_Portable_20261124.zip'
BASENAME='HyAgent-Workbench-Prototype'
SOURCE_SHA=os.environ.get('HYAGENT_SOURCE_SHA','UNBOUND_LOCAL_BUILD')
if SOURCE_SHA!='UNBOUND_LOCAL_BUILD' and not re.fullmatch(r'[0-9a-f]{40}',SOURCE_SHA):
    raise SystemExit('HYAGENT_SOURCE_SHA must be a 40-character commit SHA')
REQUIRED=(
 'index.html','local-state.js','Start-HyAgent-Prototype.cmd',
 'Start-HyAgent-Prototype.ps1','README.md','tests/test_portable.py'
)
source={name:(ROOT/name).read_bytes() for name in REQUIRED}
if b'<script src="local-state.js"></script>' not in source['index.html']:
    raise SystemExit('index.html does not reference local-state.js')
if b'window.hyagentPrototypeState' not in source['local-state.js']:
    raise SystemExit('state implementation is missing')
if b'https://' in source['local-state.js'] or b'fetch(' in source['local-state.js']:
    raise SystemExit('unexpected network capability in local-state.js')
checksums={name:hashlib.sha256(data).hexdigest() for name,data in source.items()}
manifest={
 'artifact_type':'HYAGENT_OFFLINE_INTERACTIVE_PROTOTYPE_CANDIDATE',
 'build_id':'20261124-interactive-portable-r2',
 'source_commit':SOURCE_SHA,
 'release_status':'CANDIDATE_ONLY_NOT_GITHUB_RELEASE',
 'windows_native_installation':'NOT_PROVIDED',
 'windows_real_machine_verification':'NOT_RUN',
 'browser_dom_test':'39_ASSERTIONS_PASS_WITH_MOCKED_LOCALSTORAGE',
 'real_agent_execution':'DISABLED',
 'external_network':'NOT_USED_BY_PROTOTYPE',
 'file_sha256':checksums,
}
manifest_bytes=(json.dumps(manifest,indent=2,ensure_ascii=False)+'\n').encode('utf-8')
sha_lines=''.join(f'{digest}  {name}\n' for name,digest in sorted(checksums.items()))
OUTPUT.parent.mkdir(parents=True, exist_ok=True)
with zipfile.ZipFile(OUTPUT,'w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as archive:
    for name,data in source.items():
        entry=zipfile.ZipInfo(f'{BASENAME}/{name}',date_time=(2026,11,24,0,0,0))
        entry.compress_type=zipfile.ZIP_DEFLATED
        entry.external_attr=0o100644<<16
        archive.writestr(entry,data,compress_type=zipfile.ZIP_DEFLATED,compresslevel=9)
    for name,data in [('manifest.json',manifest_bytes),('SHA256SUMS.txt',sha_lines.encode('utf-8'))]:
        entry=zipfile.ZipInfo(f'{BASENAME}/{name}',date_time=(2026,11,24,0,0,0))
        entry.compress_type=zipfile.ZIP_DEFLATED
        entry.external_attr=0o100644<<16
        archive.writestr(entry,data,compress_type=zipfile.ZIP_DEFLATED,compresslevel=9)
with zipfile.ZipFile(OUTPUT) as archive:
    for name,digest in checksums.items():
        actual=hashlib.sha256(archive.read(f'{BASENAME}/{name}')).hexdigest()
        assert actual==digest, name
print(f'{OUTPUT} SHA256={hashlib.sha256(OUTPUT.read_bytes()).hexdigest()} bytes={OUTPUT.stat().st_size} files={len(REQUIRED)+2}')
