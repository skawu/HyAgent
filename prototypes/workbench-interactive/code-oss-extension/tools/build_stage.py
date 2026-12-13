"""Produce a reproducible *source staging ZIP* for Code-OSS extension-host testing.
This is not a VSIX, Windows installer, product release or proof of host activation.
"""
import argparse
import hashlib
import json
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED, ZipInfo

ROOT = Path(__file__).resolve().parents[1]
PROTOTYPE = ROOT.parent
FILES = {
    'hyagent-workbench-prototype/package.json': ROOT / 'package.json',
    'hyagent-workbench-prototype/extension.js': ROOT / 'extension.js',
    'hyagent-workbench-prototype/media/index.html': PROTOTYPE / 'index.html',
    'hyagent-workbench-prototype/media/local-state.js': PROTOTYPE / 'local-state.js',
    'hyagent-workbench-prototype/media/bridge.js': ROOT / 'bridge.js',
}

def build(out: Path):
    out.parent.mkdir(parents=True, exist_ok=True)
    per_file = {}
    with ZipFile(out, 'w', ZIP_DEFLATED, compresslevel=9) as archive:
        for name, source in sorted(FILES.items()):
            payload = source.read_bytes()
            per_file[name] = hashlib.sha256(payload).hexdigest()
            info = ZipInfo(name, date_time=(2026, 1, 1, 0, 0, 0))
            info.compress_type = ZIP_DEFLATED
            info.external_attr = 0o100644 << 16
            archive.writestr(info, payload, compress_type=ZIP_DEFLATED, compresslevel=9)
    return {
        'artifact_type': 'CODE_OSS_EXTENSION_DEVELOPMENT_STAGE_NOT_VSIX',
        'byte_length': out.stat().st_size,
        'sha256': hashlib.sha256(out.read_bytes()).hexdigest(),
        'files': per_file,
        'validation': {'node_host_mock': 'REQUIRES_LOCAL_TEST', 'chromium_webview_mock': 'REQUIRES_LOCAL_TEST',
                       'code_oss_host_install': 'NOT_RUN', 'windows_host': 'NOT_RUN', 'product_release': 'NOT_AUTHORIZED'},
    }

if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    print(json.dumps(build(args.output), indent=2, ensure_ascii=False))
