"""Offline candidate-format checks, not a Code-OSS host installation test."""
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZIP_DEFLATED
import importlib.util
import hashlib
import json
import shutil

ROOT = Path(__file__).resolve().parents[1]
mod_path = ROOT / 'tools' / 'build_vsix.py'
spec = importlib.util.spec_from_file_location('hyagent_vsix_build', mod_path)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
checks=[]

def check(name, condition):
    if not condition:
        raise AssertionError(name)
    checks.append(name)

with TemporaryDirectory() as tmp:
    td=Path(tmp)
    vsix=td/'first.vsix'
    r=module.build(ROOT, vsix)
    check('normal format verifies',r['result']=='STRUCTURE_VERIFIED_NOT_HOST_INSTALLED')
    check('identity match',r['extension']=='hyagent-workbench-prototype' and r['version']=='0.0.2')
    second=td/'second.vsix'
    r2=module.build(ROOT, second)
    check('repeat build identical',vsix.read_bytes()==second.read_bytes())
    check('SHA256 stable',r['sha256']==r2['sha256']==hashlib.sha256(vsix.read_bytes()).hexdigest())
    with ZipFile(vsix) as z:
        files={name:z.read(name) for name in z.namelist()}
    check('eight exact VSIX entries',len(files)==8)
    check('no test scripts packaged',not any('/test/' in name for name in files))
    check('extension entrypoint identical',files['extension/extension.js']==(ROOT/'extension.js').read_bytes())
    check('bridge bytes identical',files['extension/media/bridge.js']==(ROOT/'media/bridge.js').read_bytes())
    check('no network dependency',not json.loads(files['extension/package.json']).get('dependencies'))
    def reject(label, mutation):
        broken=dict(files);mutation(broken)
        candidate=td/(label.replace(' ','_')+'.vsix')
        with ZipFile(candidate,'w',ZIP_DEFLATED) as z:
            for name,contents in broken.items(): z.writestr(name,contents)
        try: module.verify(candidate)
        except (ValueError,KeyError): checks.append(label)
        else: raise AssertionError(label+' unexpectedly accepted')
    reject('missing extension main rejected',lambda f:f.pop('extension/extension.js'))
    reject('missing bridge rejected',lambda f:f.pop('extension/media/bridge.js'))
    reject('identity tamper rejected',lambda f:f.__setitem__('extension/package.json', f['extension/package.json'].replace(b'hyagent-workbench-prototype',b'incorrect-identity')))
    reject('invalid XML rejected',lambda f:f.__setitem__('extension.vsixmanifest',b'broken xml'))
    reject('extra archive entry rejected',lambda f:f.__setitem__('extension/unapproved.txt',b'danger'))
    reject('empty runtime page rejected',lambda f:f.__setitem__('extension/media/index.html',b''))
    missing=td/'missing';shutil.copytree(ROOT,missing,ignore=shutil.ignore_patterns('.git','node_modules','__pycache__'))
    (missing/'media/bridge.js').unlink()
    try: module.build(missing,td/'invalid.vsix')
    except ValueError: checks.append('source missing rejected')
    else: raise AssertionError('missing source accepted')

print('PASS',len(checks),'VSIX packaging assertions, Code-OSS installation NOT_RUN')
