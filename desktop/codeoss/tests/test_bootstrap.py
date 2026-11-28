"""Exercise the actual generated Code-OSS built-in boot.js with Node mocks."""
from __future__ import annotations
import importlib.util
import json
import subprocess
import tempfile
import unittest
from pathlib import Path
BASE=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location('hyagent_overlay',BASE/'prepare_codeoss.py')
mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)

SCRIPT=r'''
'use strict';
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');
const assert=require('node:assert/strict');
(async () => {
 const boot=fs.readFileSync(process.argv[2], 'utf8');
 const events=[];
 const fake={
   commands:{executeCommand:async command=>{events.push('open:'+command);if(process.argv[3]==='reject')throw Error('expected')},},
   window:{showWarningMessage:message=>events.push('warning:'+message)}
 };
 const sub={activate:ctx=>{events.push('register');ctx.active=true},deactivate:()=>events.push('deactivate')};
 const context={subscriptions:[]};
 const m={exports:{}};
 vm.runInNewContext(boot,{
   require:id=>id==='vscode'?fake:id==='./extension.js'?sub:(()=>{throw Error('forbidden require')})(),
   module:m,exports:m.exports,Promise:Promise
 },{filename:'boot.js'});
 const exports=m.exports;
 exports.activate(context);
 exports.activate(context);
 await new Promise(resolve=>setImmediate(resolve));
 assert.equal(events.filter(x=>x.startsWith('open:')).length,1);
 assert.equal(events[0],'register');
 assert.equal(context.active,true);
 if(process.argv[3]==='reject')assert.ok(events.some(x=>x.startsWith('warning:')));
 else assert.equal(events.filter(x=>x.startsWith('warning:')).length,0);
 exports.deactivate();
 assert.equal(events.at(-1),'deactivate');
 process.stdout.write(JSON.stringify(events));
})().catch(e=>{console.error(e);process.exit(1)});
'''

class BootstrapTests(unittest.TestCase):
    def test_bootstrap_activates_internal_workbench_once(self):
        with tempfile.TemporaryDirectory() as td:
            boot=Path(td)/'boot.js';boot.write_text(mod.BOOTSTRAP,encoding='utf-8')
            probe=Path(td)/'probe.cjs';probe.write_text(SCRIPT,encoding='utf-8')
            p=subprocess.run(['node',str(probe),str(boot)],capture_output=True,text=True,encoding='utf-8')
            self.assertEqual(p.returncode,0,p.stderr)
            trace=json.loads(p.stdout)
            self.assertEqual(trace,['register','register','open:hyagent.prototype.open','deactivate'])

    def test_bootstrap_failure_is_not_reported_as_success(self):
        with tempfile.TemporaryDirectory() as td:
            boot=Path(td)/'boot.js';boot.write_text(mod.BOOTSTRAP,encoding='utf-8')
            probe=Path(td)/'probe.cjs';probe.write_text(SCRIPT,encoding='utf-8')
            p=subprocess.run(['node',str(probe),str(boot),'reject'],capture_output=True,text=True,encoding='utf-8')
            self.assertEqual(p.returncode,0,p.stderr)
            trace=json.loads(p.stdout)
            self.assertTrue(any(x.startswith('warning:') for x in trace))
            self.assertEqual(sum(x.startswith('open:') for x in trace),1)

    def test_windows_script_has_no_vsix_or_ci_release_shortcut(self):
        txt=(BASE/'build_windows.ps1').read_text(encoding='utf-8')
        self.assertIn('vscode-win32-x64-user-setup',txt)
        self.assertIn('VSCodeSetup.exe',txt)
        self.assertIn('HyAgent.exe',txt)
        for required in ('release_authorized = $false',
                         'rust_core_machine_acceptance = $false',
                         'extension_host_installed = $false',
                         'github_release_uploaded = $false'):
            self.assertIn(required,txt)
        self.assertNotIn('gh release create',txt)
        self.assertNotIn('vsce package',txt)
        self.assertNotIn('.vsix',txt.lower())

if __name__=='__main__':unittest.main()
