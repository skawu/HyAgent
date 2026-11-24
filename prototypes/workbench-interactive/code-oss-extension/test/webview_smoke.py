"""Exercise actual Chromium DOM/CSP, with fake VS Code host and fake localStorage.
NOT an actual Code-OSS host test. Run from this file's directory:
python webview_smoke.py
"""
import json
import subprocess
from pathlib import Path
from playwright.sync_api import sync_playwright

EXT = Path(__file__).resolve().parents[1]
JS = """
const Module=require('node:module'), fs=require('node:fs');
const saved=Module._load;
Module._load=function(id,...args){return id==='vscode' ? {} : saved.call(this,id,...args)};
const e=require('./extension.js');Module._load=saved;
process.stdout.write(e.webviewHtml({},process.argv[1]));
"""
# Package source app into a temporary fixture, just as the VSIX stage does.
import tempfile, shutil
with tempfile.TemporaryDirectory(prefix='hyagent-webview-test-') as stage:
    stage = Path(stage)
    media = stage / 'media'
    media.mkdir()
    for name in ('index.html', 'local-state.js'):
        shutil.copyfile(EXT.parent/name, media/name)
    shutil.copyfile(EXT/'bridge.js', media/'bridge.js')
    html = subprocess.check_output(['node', '-e', JS, str(stage)], cwd=EXT, text=True)
    assert "script-src 'nonce-" in html
    assert "connect-src 'none'" in html
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True, executable_path='/usr/bin/chromium', args=['--no-sandbox'])
        page = browser.new_page(viewport={'width': 1440, 'height': 900})
        errors = []
        requests = []
        page.on('pageerror', lambda error: errors.append(str(error)))
        page.on('request',lambda req: requests.append(req.url))
        page.add_init_script("""
          window.__hostMessages = [];
          window.acquireVsCodeApi = () => ({postMessage:(msg)=>window.__hostMessages.push(msg)});
          const fake = {};
          Object.defineProperty(window, 'localStorage', {configurable:true, value:{
            getItem: k=>Object.prototype.hasOwnProperty.call(fake,k)?fake[k]:null,
            setItem:(k,v)=>{fake[k]=String(v)}, removeItem:k=>{delete fake[k]}
          }});
        """)
        # about:blank navigated after injection so add_init_script is applied.
        page.goto('about:blank')
        page.set_content(html, wait_until='load')
        assert page.locator('#hyagent-host-toggle').count() == 1
        assert page.locator('h1').count() >= 1
        page.locator('#hyagent-host-toggle').click()
        assert page.locator('#hyagent-host-toggle').get_attribute('aria-expanded') == 'true'
        assert page.evaluate('window.__hostMessages').pop() == {'type':'hyagent.prototype.workspace.read','requestId':1}
        sid = 'a' * 36
        page.evaluate("""sid => window.dispatchEvent(new MessageEvent('message',{data:{
          type:'hyagent.prototype.workspace.snapshot',requestId:1,snapshotId:sid,
          folders:[{name:'work<script>alert(1)</script>',entries:[{name:'README.md',directory:false},{name:'src',directory:true}],truncated:false}]
        }}))""", sid)
        assert page.locator('#hyagent-host-data strong').inner_text() == 'work<script>alert(1)</script>'
        assert page.locator('#hyagent-host-data script').count() == 0
        assert page.locator('#hyagent-host-data .hyagent-host-file').count() == 1
        assert page.locator('#hyagent-host-data li', has_text='src').count() == 1
        page.locator('#hyagent-host-data .hyagent-host-file').click()
        opened = page.evaluate('window.__hostMessages.at(-1)')
        assert opened == {'type':'hyagent.prototype.workspace.open', 'snapshotId':sid,
                          'folderIndex':0,'entryIndex':0,'openId':1}, opened
        assert '正在交给原生编辑器打开' in page.locator('#hyagent-host-open-feedback').inner_text()
        page.evaluate("""window.dispatchEvent(new MessageEvent('message',{data:{
          type:'hyagent.prototype.workspace.open.result',openId:999,ok:true
        }}))""")
        assert '正在交给' in page.locator('#hyagent-host-open-feedback').inner_text(), 'wrong response ignored'
        page.evaluate("""window.dispatchEvent(new MessageEvent('message',{data:{
          type:'hyagent.prototype.workspace.open.result',openId:1,ok:true
        }}))""")
        assert '已在 Code-OSS 原生编辑器打开' in page.locator('#hyagent-host-open-feedback').inner_text()
        page.locator('#hyagent-host-refresh').click()
        assert page.evaluate('window.__hostMessages.at(-1).requestId') == 2
        # Refresh removes old clickable rows, and pending open acknowledgements are invalidated.
        before = page.evaluate('window.__hostMessages.length')
        assert page.locator('#hyagent-host-data .hyagent-host-file').count() == 0
        assert page.evaluate('window.__hostMessages.length') == before
        # A result from an old open must not be shown after refresh.
        page.evaluate("""window.dispatchEvent(new MessageEvent('message',{data:{
          type:'hyagent.prototype.workspace.open.result',openId:1,ok:true
        }}))""")
        assert '已在 Code-OSS' not in page.locator('#hyagent-host-open-feedback').inner_text()
        page.evaluate("""window.dispatchEvent(new MessageEvent('message',{data:{
          type:'hyagent.prototype.workspace.snapshot',requestId:2,snapshotId:'b'.repeat(36),
          folders:[{name:'work',entries:[{name:'README.md',directory:false}],truncated:false}]
        }}))""")
        page.locator('#hyagent-host-data .hyagent-host-file').click()
        assert page.evaluate('window.__hostMessages.at(-1).openId') == 2
        page.evaluate("""window.dispatchEvent(new MessageEvent('message',{data:{
          type:'hyagent.prototype.workspace.open.result',openId:2,ok:false,error:'工程身份已变化，请重新读取'
        }}))""")
        assert '工程身份已变化' in page.locator('#hyagent-host-open-feedback').inner_text()
        assert errors == [], errors
        assert requests == [], requests
        print('PASS: 20 Chromium webview interaction/security assertions (mock Code-OSS API); external calls 0; JS errors 0')
        browser.close()
