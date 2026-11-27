"""Verify the built-in HyAgent payload after the upstream Code-OSS packaging task.

Code-OSS minifies JSON resources. Compare the package manifest semantically, but
require byte identity for runtime scripts, HTML and notices. This does not launch
Electron or certify an installer.
"""
import argparse
import hashlib
import json
from pathlib import Path

RUNTIME = ('boot.js', 'extension.js', 'media/index.html', 'media/local-state.js',
           'media/bridge.js', 'NOTICE.txt')
PREFIX = 'extensions/hyagent-workbench/'


def checked_file(root, relative):
    path = root / relative
    if path.is_symlink() or not path.is_file() or not path.resolve().is_relative_to(root):
        raise ValueError(f'Missing or linked packaged input: {relative}')
    return path


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def verify(source, app, receipt):
    source = source.resolve(strict=True)
    app = app.resolve(strict=True)
    if source == app or app.is_relative_to(source):
        raise ValueError('Expected separate Code-OSS packaged app directory')
    proof = json.loads(receipt.read_text(encoding='utf-8-sig'))
    if proof.get('result') != 'PREPARED_SOURCE_NOT_COMPILED_NOT_RELEASE':
        raise ValueError('Invalid overlay receipt')
    expected = proof['output_sha256']
    files = RUNTIME + ('package.json',)
    observed = {}
    for name in files:
        relative = PREFIX + name
        original = checked_file(source, relative)
        packaged = checked_file(app, relative)
        if expected.get(relative) != digest(original):
            raise ValueError(f'Overlay source changed: {relative}')
        if name == 'package.json':
            if json.loads(original.read_text('utf-8')) != json.loads(packaged.read_text('utf-8')):
                raise ValueError('Packaged workbench manifest differs from prepared source')
        elif digest(original) != digest(packaged):
            raise ValueError(f'Packaged runtime differs from prepared source: {relative}')
        observed[relative] = digest(packaged)
    return {'status': 'WORKBENCH_PAYLOAD_VERIFIED_NOT_LAUNCHED', 'packaged_sha256': observed}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--app', type=Path, required=True)
    parser.add_argument('--receipt', type=Path, required=True)
    args = parser.parse_args()
    print(json.dumps(verify(args.source, args.app, args.receipt), ensure_ascii=False))


if __name__ == '__main__':
    main()
