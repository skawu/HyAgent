#!/usr/bin/env python3
"""Offline deterministic VS Code/Code-OSS VSIX format candidate packager.

This is NOT @vscode/vsce and does not claim native Code-OSS host compatibility.
Only whitelisted runtime files are included; no dependencies or network needed.
"""
from __future__ import annotations
import argparse
import hashlib
import json
import mimetypes
import re
import sys
import xml.etree.ElementTree as ET
import zipfile
from pathlib import Path
from xml.sax.saxutils import escape

RUNTIME_FILES = (
    'package.json', 'extension.js', 'README.md',
    'media/index.html', 'media/local-state.js', 'media/bridge.js',
)
CONTENT_NS = 'http://schemas.openxmlformats.org/package/2006/content-types'
VSIX_NS = 'http://schemas.microsoft.com/developer/vsx-schema/2011'
ZIP_TIME = (2026, 1, 1, 0, 0, 0)


def sha256(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def load(src: Path) -> tuple[dict, dict[str, bytes]]:
    src = src.resolve(strict=True)
    # The Git repository keeps the HTML/state one directory above the extension.
    # The previous development bundle puts all three resources under media/.
    # Both layouts must yield *identical* runtime bytes; never mix stale sources.
    canonical = {
        'package.json': src / 'package.json',
        'extension.js': src / 'extension.js',
        'README.md': src / 'README.md',
        'media/index.html': src.parent / 'index.html',
        'media/local-state.js': src.parent / 'local-state.js',
        'media/bridge.js': src / 'bridge.js',
    }
    staged = {name: src / name for name in RUNTIME_FILES}
    has_canonical = all(p.is_file() and not p.is_symlink() for p in canonical.values())
    has_staged = all(p.is_file() and not p.is_symlink() for p in staged.values())
    if not (has_canonical or has_staged):
        raise ValueError('Incomplete repository/staged VSIX source layout')
    if has_canonical and has_staged:
        for name in RUNTIME_FILES:
            if canonical[name].read_bytes() != staged[name].read_bytes():
                raise ValueError(f'Conflicting repository/staged runtime source: {name}')
    result = {name: (canonical if has_canonical else staged)[name].read_bytes()
              for name in RUNTIME_FILES}
    meta = json.loads(result['package.json'])
    for k in ('name', 'publisher'):
        if not re.fullmatch(r'[a-z0-9][a-z0-9-]{1,99}', str(meta.get(k, ''))):
            raise ValueError(f'Invalid extension {k}')
    if not re.fullmatch(r'\d+\.\d+\.\d+', str(meta.get('version',''))):
        raise ValueError('Invalid extension version')
    if meta.get('main') != './extension.js' or meta.get('engines', {}).get('vscode') != '^1.90.0':
        raise ValueError('Unexpected extension entrypoint/engine')
    if meta.get('extensionKind') != ['ui'] or meta.get('private') is not True:
        raise ValueError('Unexpected extension kind or exposure')
    if meta.get('dependencies') or meta.get('devDependencies'):
        raise ValueError('Unexpected runtime dependencies')
    if 'hyagent.prototype.open' not in [c.get('command') for c in meta.get('contributes',{}).get('commands',[])]:
        raise ValueError('Missing activation command')
    return meta, result


def xml_manifest(meta: dict) -> bytes:
    name = escape(meta['name']); version = escape(meta['version']); publisher = escape(meta['publisher'])
    display = escape(meta.get('displayName', meta['name']))
    desc = escape(meta.get('description', ''))
    engine = escape(meta['engines']['vscode'])
    return f'''<?xml version="1.0" encoding="utf-8"?>
<PackageManifest Version="2.0.0" xmlns="{VSIX_NS}" xmlns:d="http://schemas.microsoft.com/developer/vsx-schema-design/2011">
  <Metadata>
    <Identity Language="zh-CN" Id="{name}" Version="{version}" Publisher="{publisher}" />
    <DisplayName>{display}</DisplayName>
    <Description xml:space="preserve">{desc}</Description>
    <Tags></Tags><Categories>Other</Categories><GalleryFlags></GalleryFlags>
    <Properties>
      <Property Id="Microsoft.VisualStudio.Code.Engine" Value="{engine}" />
      <Property Id="Microsoft.VisualStudio.Code.ExtensionDependencies" Value="" />
      <Property Id="Microsoft.VisualStudio.Code.ExtensionPack" Value="" />
      <Property Id="Microsoft.VisualStudio.Code.ExtensionKind" Value="ui" />
      <Property Id="Microsoft.VisualStudio.Code.ExecutesCode" Value="true" />
    </Properties>
  </Metadata>
  <Installation><InstallationTarget Id="Microsoft.VisualStudio.Code" /></Installation>
  <Dependencies />
  <Assets>
    <Asset Type="Microsoft.VisualStudio.Code.Manifest" Path="extension/package.json" Addressable="true" />
    <Asset Type="Microsoft.VisualStudio.Code.Readme" Path="extension/README.md" Addressable="true" />
  </Assets>
</PackageManifest>
'''.encode('utf-8')


def content_types() -> bytes:
    mimes = {'.json': 'application/json', '.vsixmanifest': 'text/xml'}
    for name in RUNTIME_FILES:
        ext = Path(name).suffix
        mimes[ext] = {'.js':'application/javascript','.html':'text/html','.md':'text/markdown','.json':'application/json'}.get(ext, mimetypes.guess_type(name)[0] or 'application/octet-stream')
    entries = ''.join(f'<Default Extension="{escape(ext)}" ContentType="{escape(mime)}"/>' for ext, mime in sorted(mimes.items()))
    return f'<?xml version="1.0" encoding="utf-8"?><Types xmlns="{CONTENT_NS}">{entries}</Types>\n'.encode()


def build(source_dir: Path, output: Path) -> dict:
    meta, sources = load(source_dir)
    items = {
        '[Content_Types].xml': content_types(),
        'extension.vsixmanifest': xml_manifest(meta),
        **{f'extension/{k}': v for k,v in sources.items()},
    }
    output.parent.mkdir(parents=True,exist_ok=True)
    with zipfile.ZipFile(output, 'w', compression=zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for name, content in sorted(items.items()):
            info = zipfile.ZipInfo(name, date_time=ZIP_TIME)
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = (0o100644 << 16)
            z.writestr(info, content, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
    report = verify(output)
    report['sha256'] = sha256(output.read_bytes())
    report['bytes'] = output.stat().st_size
    return report


def verify(output: Path) -> dict:
    with zipfile.ZipFile(output) as z:
        if z.testzip() is not None:
            raise ValueError('ZIP CRC violation')
        names = z.namelist()
        expected = {'[Content_Types].xml', 'extension.vsixmanifest', *(f'extension/{x}' for x in RUNTIME_FILES)}
        if set(names) != expected or len(names) != len(expected):
            raise ValueError('Unexpected/missing VSIX paths')
        if any(n.startswith('/') or '..' in Path(n).parts or '\\' in n for n in names):
            raise ValueError('Unsafe archive name')
        meta = json.loads(z.read('extension/package.json'))
        try:
            manifest = ET.fromstring(z.read('extension.vsixmanifest'))
            types = ET.fromstring(z.read('[Content_Types].xml'))
        except ET.ParseError as exc:
            raise ValueError('Malformed VSIX XML') from exc
        ns = {'v':VSIX_NS}
        identity = manifest.find('./v:Metadata/v:Identity', ns)
        target = manifest.find('./v:Installation/v:InstallationTarget',ns)
        if identity is None or target is None or target.attrib.get('Id')!='Microsoft.VisualStudio.Code':
            raise ValueError('Invalid VS Code manifest identity/target')
        if any(identity.attrib.get(k) != meta.get(m) for k,m in [('Id','name'),('Version','version'),('Publisher','publisher')]):
            raise ValueError('Extension manifest differs from package.json')
        if types.tag != f'{{{CONTENT_NS}}}Types':
            raise ValueError('Invalid OPC content type XML')
        entries = {x.attrib.get('Extension') for x in types}
        if not {'.vsixmanifest','.json','.js','.html','.md'}.issubset(entries):
            raise ValueError('Missing OPC content types')
        assets = manifest.findall('./v:Assets/v:Asset',ns)
        if not any(a.attrib.get('Path')=='extension/package.json' for a in assets):
            raise ValueError('Missing package manifest asset')
        script = z.read('extension/extension.js')
        if b'module.exports' not in script or b'function activate(' not in script:
            raise ValueError('Extension main export missing')
        for resource in ['media/index.html','media/local-state.js','media/bridge.js']:
            if not z.read('extension/'+resource):
                raise ValueError('Empty webview resource')
        return {'result':'STRUCTURE_VERIFIED_NOT_HOST_INSTALLED','extension':meta['name'], 'version':meta['version'],
                'files':{name:sha256(z.read(name)) for name in names}}


def main():
    ap=argparse.ArgumentParser()
    ap.add_argument('--source',type=Path,required=True)
    ap.add_argument('--output',type=Path,required=True)
    args=ap.parse_args()
    print(json.dumps(build(args.source,args.output),ensure_ascii=False,indent=2))

if __name__=='__main__': main()
