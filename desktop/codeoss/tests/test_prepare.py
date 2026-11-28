"""Real file/git execution against synthetic upstream fixtures; never a desktop build."""
from __future__ import annotations
import hashlib
import os
import importlib.util
import json
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

BASE = Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location('hyagent_prepare',BASE/'prepare_codeoss.py')
mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
SOURCE_ROOT = Path(os.environ.get('HYAGENT_REPO_ROOT', str(BASE.parents[1]))).resolve()

def cmd(*args):
    result=subprocess.run(args,check=True,capture_output=True,text=True)
    return result.stdout.strip()

class OverlayTests(unittest.TestCase):
    def setUp(self):
        self.t=tempfile.TemporaryDirectory()
        self.addCleanup(self.t.cleanup)
        self.base=Path(self.t.name)
        self.oss=self.base/'oss'
        self.oss.mkdir()
        self.hy=self.base/'HyAgent'
        self.ext=self.hy/'prototypes'/'workbench-interactive'/'code-oss-extension'
        self.ext.mkdir(parents=True)
        self.receipt=self.base/'receipt.json'
        self.cfg=json.loads((BASE/'desktop-config.json').read_text(encoding='utf-8'))
        self.product={k:'stock' for k in mod.PRODUCT_FIELDS}
        self.product.update({'nameShort':'Code - OSS','applicationName':'code-oss','licenseName':'MIT'})
        (self.oss/'product.json').write_text(json.dumps(self.product),encoding='utf-8')
        (self.oss/'package.json').write_text(json.dumps({'version':'1.149.0'}),encoding='utf-8')
        (self.oss/'build'/'win32').mkdir(parents=True)
        self.inno='\n'.join(['[Setup]','AppPublisher=Microsoft Corporation',
            'AppPublisherURL=https://code.visualstudio.com/',
            'AppSupportURL=https://code.visualstudio.com/',
            'AppUpdatesURL=https://code.visualstudio.com/',
            'This User Installer is not meant to be run as an Administrator. If you would like to install VS Code for all users in this system, download the System Installer instead from https://code.visualstudio.com. Are you sure you want to continue?',''])
        (self.oss/'build'/'win32'/'code.iss').write_text(self.inno,encoding='utf-8')
        source = SOURCE_ROOT / 'prototypes/workbench-interactive'
        for origin,target in [
            (source/'code-oss-extension/extension.js',self.ext/'extension.js'),
            (source/'code-oss-extension/bridge.js',self.ext/'bridge.js'),
            (source/'index.html',self.ext.parent/'index.html'),
            (source/'local-state.js',self.ext.parent/'local-state.js'),
            (source/'code-oss-extension/package.json',self.ext/'package.json'),
        ]:
            if not origin.is_file():
                raise AssertionError(f'Missing canonical HyAgent repository source: {origin}')
            target.write_bytes(origin.read_bytes())
        cmd('git','-C',str(self.oss),'init','-q')
        cmd('git','-C',str(self.oss),'config','user.email','test@example.invalid')
        cmd('git','-C',str(self.oss),'config','user.name','Test Fixture')
        cmd('git','-C',str(self.oss),'add','-A')
        cmd('git','-C',str(self.oss),'commit','-q','-m','fixture')
        self.cfg['upstream']['commit']=cmd('git','-C',str(self.oss),'rev-parse','HEAD')
        self.config=self.base/'config.json'
        self.persist_config()

    def persist_config(self):
        self.config.write_text(json.dumps(self.cfg,ensure_ascii=False,indent=2),encoding='utf-8')

    def run_overlay(self):
        return mod.apply_overlay(self.oss,self.hy,self.config,self.receipt)

    def test_real_runtime_embedded_and_distinct_identity(self):
        r=self.run_overlay()
        self.assertEqual(r['result'],'PREPARED_SOURCE_NOT_COMPILED_NOT_RELEASE')
        branded=json.loads((self.oss/'product.json').read_text(encoding='utf-8'))
        self.assertEqual(branded['nameShort'],'HyAgent')
        self.assertEqual(branded['applicationName'],'hyagent')
        self.assertEqual(branded['dataFolderName'],'.hyagent')
        self.assertEqual(branded['licenseName'],'MIT')
        self.assertNotEqual(branded['win32x64AppId'],self.product['win32x64AppId'])
        inno=(self.oss/'build'/'win32'/'code.iss').read_text(encoding='utf-8')
        self.assertNotIn('AppPublisher=Microsoft',inno)
        self.assertIn('AppPublisher=HyAgent Project',inno)
        self.assertIn('This HyAgent User Installer',inno)
        self.assertNotIn('install VS Code for all users',inno)
        self.assertEqual(r, json.loads(self.receipt.read_text(encoding='utf-8')))
        dest=self.oss/'extensions/hyagent-workbench'
        package=json.loads((dest/'package.json').read_text(encoding='utf-8'))
        self.assertEqual(package['main'],'./boot.js')
        self.assertEqual(package['activationEvents'][0],'onStartupFinished')
        self.assertEqual(package['extensionKind'],['ui'])
        self.assertEqual((dest/'extension.js').read_bytes(),(self.ext/'extension.js').read_bytes())
        self.assertEqual((dest/'media/index.html').read_bytes(),(self.ext.parent/'index.html').read_bytes())
        self.assertEqual((dest/'media/local-state.js').read_bytes(),(self.ext.parent/'local-state.js').read_bytes())
        self.assertEqual((dest/'media/bridge.js').read_bytes(),(self.ext/'bridge.js').read_bytes())
        self.assertTrue(all(v==hashlib.sha256((self.oss/k).read_bytes()).hexdigest() for k,v in r['output_sha256'].items()))
        self.assertNotIn('release',r['result'].lower().replace('not_release',''))
        self.assertNotEqual(cmd('git','-C',str(self.oss),'status','--porcelain'),'')

    def test_exact_head_mismatch_blocked_and_no_mutation(self):
        self.cfg['upstream']['commit']='f'*40;self.persist_config()
        with self.assertRaisesRegex(ValueError,'HEAD'):self.run_overlay()
        self.assertEqual(json.loads((self.oss/'product.json').read_text(encoding='utf-8'))['nameShort'],'Code - OSS')
        self.assertFalse(self.receipt.exists())

    def test_dirty_source_blocked(self):
        (self.oss/'product.json').write_text('{}',encoding='utf-8')
        with self.assertRaisesRegex(ValueError,'dirty'):self.run_overlay()
        self.assertFalse((self.oss/'extensions').exists())

    def test_unexpected_brand_template_fails_closed(self):
        p=self.oss/'build/win32/code.iss'
        p.write_text(self.inno.replace('AppPublisher=Microsoft Corporation','AppPublisher=Someone Else'),encoding='utf-8')
        cmd('git','-C',str(self.oss),'add','-A');cmd('git','-C',str(self.oss),'commit','-q','-m','updated')
        self.cfg['upstream']['commit']=cmd('git','-C',str(self.oss),'rev-parse','HEAD');self.persist_config()
        with self.assertRaisesRegex(ValueError,'template drift'):self.run_overlay()
        self.assertEqual(json.loads((self.oss/'product.json').read_text(encoding='utf-8'))['nameShort'],'Code - OSS')

    def test_repeat_refused_without_clean_upstream(self):
        self.run_overlay()
        with self.assertRaisesRegex(ValueError,'dirty'):self.run_overlay()

    def test_missing_required_html_blocks_without_writing(self):
        (self.ext.parent/'index.html').unlink()
        with self.assertRaisesRegex(ValueError,'Missing'):self.run_overlay()
        self.assertEqual(json.loads((self.oss/'product.json').read_text(encoding='utf-8'))['nameShort'],'Code - OSS')

    def test_untrusted_extension_command_blocks(self):
        p=self.ext/'package.json'
        d=json.loads(p.read_text(encoding='utf-8'))
        d['contributes']['commands'][0]['command']='malicious.command'
        p.write_text(json.dumps(d),encoding='utf-8')
        with self.assertRaisesRegex(ValueError,'Boot command'):self.run_overlay()
        self.assertFalse((self.oss/'extensions').exists())

    def test_extension_preexistence_blocks(self):
        (self.oss/'extensions/hyagent-workbench').mkdir(parents=True)
        (self.oss/'extensions/hyagent-workbench/README').write_text('existing',encoding='utf-8')
        cmd('git','-C',str(self.oss),'add','-A');cmd('git','-C',str(self.oss),'commit','-q','-m','installed')
        self.cfg['upstream']['commit']=cmd('git','-C',str(self.oss),'rev-parse','HEAD');self.persist_config()
        with self.assertRaisesRegex(ValueError,'existing'):self.run_overlay()

    def test_brand_config_requires_exact_keys(self):
        self.cfg['product']['unknownNewKey']='yes';self.persist_config()
        with self.assertRaisesRegex(ValueError,'product fields'):self.run_overlay()

    def test_checkout_cannot_be_same_as_product(self):
        with self.assertRaisesRegex(ValueError,'Do not overwrite'):mod.make_overlay(self.oss,self.oss,self.cfg)

    def test_receipt_not_in_checkout(self):
        with self.assertRaisesRegex(ValueError,'outside upstream'):mod.apply_overlay(self.oss,self.hy,self.config,self.oss/'receipt.json')

    def test_core_source_is_unmodified(self):
        h_before=hashlib.sha256((self.ext/'extension.js').read_bytes()).hexdigest()
        self.run_overlay()
        self.assertEqual(h_before,hashlib.sha256((self.ext/'extension.js').read_bytes()).hexdigest())

if __name__=='__main__':unittest.main()
