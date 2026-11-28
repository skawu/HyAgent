#!/usr/bin/env python3
"""Prepare a pinned, clean Code-OSS checkout as the HyAgent *standalone desktop*.

Not an extension installer, not a Windows binary builder. The official Code-OSS
Windows Inno Setup gulp task must later produce and validate the actual .exe.

Inputs: exact upstream source checkout and exact HyAgent prototype source tree.
Output: changed Code-OSS source tree (separate from HyAgent repo), signed-off
input digest receipt, and startup-integrated built-in workbench source files.
"""
from __future__ import annotations
import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

PRODUCT_FIELDS = (
    'nameShort', 'nameLong', 'applicationName', 'dataFolderName',
    'sharedDataFolderName', 'win32MutexName', 'win32DirName',
    'win32NameVersion', 'win32RegValueName', 'win32ShellNameShort',
    'win32AppUserModelId', 'win32x64AppId', 'win32x64UserAppId',
    'win32arm64AppId', 'win32arm64UserAppId', 'urlProtocol', 'reportIssueUrl',
)
WORKBENCH_RUNTIME = ('extension.js', 'bridge.js', 'index.html', 'local-state.js')

BOOTSTRAP = r'''/* HyAgent built-in startup contribution; bundled with desktop app, not user-installed VSIX. */
'use strict';
const vscode = require('vscode');
const workbench = require('./extension.js');
let activated = false;
function activate(context) {
  workbench.activate(context);
  if (activated) return;
  activated = true;
  // Open HyAgent's workbench on desktop startup, without touching real files.
  // A failed open is not allowed to masquerade as an accepted engineering action.
  Promise.resolve().then(() => vscode.commands.executeCommand('hyagent.prototype.open'))
    .catch(() => vscode.window.showWarningMessage('HyAgent 工作台未能打开，请从命令面板重试'));
}
function deactivate() {
  if (typeof workbench.deactivate === 'function') workbench.deactivate();
}
module.exports = {activate, deactivate};
'''

def sha(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def canonical_file(root: Path, relative: str) -> Path:
    p = root / relative
    if p.is_symlink() or not p.is_file():
        raise ValueError(f'Missing/linked input: {relative}')
    resolved = p.resolve(strict=True)
    if not resolved.is_relative_to(root.resolve()):
        raise ValueError(f'Input escapes checkout: {relative}')
    return p


def run_git(root: Path, *args: str) -> str:
    cp = subprocess.run(['git', '-C', str(root), *args], capture_output=True, text=True)
    if cp.returncode != 0:
        raise ValueError('Git source identity cannot be verified')
    return cp.stdout.strip()


def make_overlay(codeoss: Path, hyagent: Path, cfg: dict) -> tuple[dict[str, bytes], dict]:
    if codeoss.resolve() == hyagent.resolve() or codeoss.resolve().is_relative_to(hyagent.resolve()):
        raise ValueError('Do not overwrite the HyAgent product repository with upstream checkout')
    upstream = cfg['upstream']
    exact = upstream['commit']
    if not re.fullmatch(r'[0-9a-f]{40}', exact):
        raise ValueError('Upstream exact source SHA required')
    if run_git(codeoss, 'rev-parse', '--verify', 'HEAD') != exact:
        raise ValueError('Code-OSS HEAD does not match pinned upstream SHA')
    if run_git(codeoss, 'status', '--porcelain', '--untracked-files=all'):
        raise ValueError('Code-OSS source is dirty; fresh checkout required')
    product_file = canonical_file(codeoss, 'product.json')
    pkg = json.loads(canonical_file(codeoss, 'package.json').read_text('utf-8'))
    if pkg.get('version') != upstream['version']:
        raise ValueError('Unexpected Code-OSS source version')
    original = json.loads(product_file.read_text('utf-8'))
    if original.get('applicationName') != 'code-oss' or original.get('nameShort') != 'Code - OSS':
        raise ValueError('Code-OSS product identity mismatch')
    if original.get('licenseName') != 'MIT':
        raise ValueError('Upstream license unexpectedly changed')
    # Never mutate unknown upstream configuration: only whitelisted identity keys.
    branded = dict(original)
    expected_fields = cfg['product']
    if set(expected_fields) != set(PRODUCT_FIELDS):
        raise ValueError('Incomplete or unexpected branded product fields')
    for k, value in expected_fields.items():
        if not isinstance(value, str) or not value or k not in original:
            raise ValueError(f'Unsupported product field: {k}')
        branded[k] = value
    if branded['applicationName'] == original['applicationName']:
        raise ValueError('Distinct product application identity required')
    inno_file = canonical_file(codeoss, 'build/win32/code.iss')
    inno = inno_file.read_text('utf-8')
    replacements = {
        'AppPublisher=Microsoft Corporation': f'AppPublisher={cfg["publisher"]}',
        'AppPublisherURL=https://code.visualstudio.com/': f'AppPublisherURL={cfg["support_url"]}',
        'AppSupportURL=https://code.visualstudio.com/': f'AppSupportURL={cfg["support_url"]}',
        'AppUpdatesURL=https://code.visualstudio.com/': f'AppUpdatesURL={cfg["support_url"]}',
        'This User Installer is not meant to be run as an Administrator. If you would like to install VS Code for all users in this system, download the System Installer instead from https://code.visualstudio.com. Are you sure you want to continue?':
            'This HyAgent User Installer is intended for non-administrator use. For an all-users installation, use the separate HyAgent System Installer. Continue?',
    }
    for old, new in replacements.items():
        if inno.count(old) != 1:
            raise ValueError('Inno setup branding template drift: ' + old.split('=')[0])
        inno = inno.replace(old, new)
    if 'AppPublisher=Microsoft Corporation' in inno:
        raise ValueError('Misleading original publisher persisted')
    runtime_root = hyagent / 'prototypes' / 'workbench-interactive'
    runtime_ext = runtime_root / 'code-oss-extension'
    origins = {
        'extension.js': canonical_file(runtime_ext, 'extension.js'),
        'bridge.js': canonical_file(runtime_ext, 'bridge.js'),
        'index.html': canonical_file(runtime_root, 'index.html'),
        'local-state.js': canonical_file(runtime_root, 'local-state.js'),
    }
    for f, p in origins.items():
        if not p.read_bytes():
            raise ValueError(f'Empty integrated source: {f}')
    manifest = json.loads(canonical_file(runtime_ext, 'package.json').read_text('utf-8'))
    if manifest.get('main') != './extension.js' or manifest.get('extensionKind') != ['ui']:
        raise ValueError('Unreviewed prototype extension entrypoint')
    if cfg['built_in_extension'] != 'hyagent-workbench':
        raise ValueError('Unrecognized built-in extension name')
    ext_manifest = dict(manifest)
    ext_manifest.update({
        'name': 'hyagent-workbench', 'publisher': 'hyagent',
        'displayName': 'HyAgent 工作台（桌面内置）',
        'description': 'HyAgent 自有桌面工作台内置入口（候选，部分工程能力未连接）',
        'main': './boot.js', 'activationEvents': ['onStartupFinished', 'onCommand:hyagent.prototype.open'],
        'private': True,
    })
    if not ext_manifest['contributes']['commands'][0]['command'] == 'hyagent.prototype.open':
        raise ValueError('Boot command does not match packaged workbench command')
    dest = 'extensions/hyagent-workbench'
    outputs = {
        'product.json': (json.dumps(branded, ensure_ascii=False, indent=2) + '\n').encode('utf-8'),
        'build/win32/code.iss': inno.encode('utf-8'),
        f'{dest}/package.json': (json.dumps(ext_manifest, ensure_ascii=False, indent=2) + '\n').encode('utf-8'),
        f'{dest}/boot.js': BOOTSTRAP.encode('utf-8'),
        f'{dest}/extension.js': origins['extension.js'].read_bytes(),
        f'{dest}/media/index.html': origins['index.html'].read_bytes(),
        f'{dest}/media/local-state.js': origins['local-state.js'].read_bytes(),
        f'{dest}/media/bridge.js': origins['bridge.js'].read_bytes(),
        f'{dest}/NOTICE.txt': (
            'HyAgent Code-OSS derived desktop source candidate.\n'
            'Preserve the upstream MIT license and THIRD_PARTY_NOTICES.\n'
            'This built-in workbench is not a separately user-installed plugin.\n'
            'Real Rust persistence and Agent execution are not connected.\n'
        ).encode('utf-8'),
    }
    # Refuse any pre-existing destination directory, even if it contains no
    # file of the names we generate (avoids mixing unrelated extensions).
    if (codeoss / dest).exists() or (codeoss / dest).is_symlink():
        raise ValueError('Refuse to overwrite existing Code-OSS built-in extension')
    evidence = {
        'schema':'hyagent.desktop.overlay.provenance.v1',
        'upstream_commit': exact,
        'upstream_version': upstream['version'],
        'hyagent_inputs_sha256': {k:sha(v.read_bytes()) for k,v in sorted(origins.items())},
        'output_sha256': {k:sha(v) for k,v in sorted(outputs.items())},
        'result':'PREPARED_SOURCE_NOT_COMPILED_NOT_RELEASE',
    }
    return outputs, evidence


def apply_overlay(codeoss: Path, hyagent: Path, config: Path, receipt: Path) -> dict:
    codeoss = codeoss.resolve(strict=True)
    hyagent = hyagent.resolve(strict=True)
    config = config.resolve(strict=True)
    if not receipt.parent.is_dir():
        raise ValueError('Receipt parent must already exist')
    if receipt.resolve().is_relative_to(codeoss) or receipt.is_symlink():
        raise ValueError('Receipt must be outside upstream source tree')
    cfg = json.loads(config.read_text('utf-8'))
    if cfg.get('schema') != 'hyagent.desktop.codeoss-build-candidate.v1':
        raise ValueError('Unsupported desktop config schema')
    outputs, evidence = make_overlay(codeoss, hyagent, cfg)
    # Validate everything before the first mutation. Writes are atomic per file.
    for relative, content in outputs.items():
        target = codeoss / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        with tempfile.NamedTemporaryFile(dir=target.parent, delete=False) as tmp:
            tmp.write(content)
            temp_name = tmp.name
        os.replace(temp_name, target)
    receipt.write_text(json.dumps(evidence, ensure_ascii=False, indent=2) + '\n',encoding='utf-8')
    return evidence


def main() -> int:
    p=argparse.ArgumentParser()
    p.add_argument('--codeoss-root', type=Path, required=True)
    p.add_argument('--hyagent-root', type=Path, required=True)
    p.add_argument('--config', type=Path, default=Path(__file__).with_name('desktop-config.json'))
    p.add_argument('--receipt', type=Path, required=True)
    args=p.parse_args()
    try:
        proof=apply_overlay(args.codeoss_root,args.hyagent_root,args.config,args.receipt)
    except (ValueError,FileNotFoundError,KeyError,subprocess.CalledProcessError) as e:
        print('BLOCKED:', e, file=sys.stderr)
        return 2
    print(json.dumps(proof,ensure_ascii=False,indent=2))
    return 0

if __name__=='__main__':sys.exit(main())
