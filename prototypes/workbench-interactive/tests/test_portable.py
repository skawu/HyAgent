"""Offline workbench portable-test interaction suite.

Browser DOM/click/typing/downloads are real Chromium operations. The localStorage
service is deliberately simulated because this test runner blocks file:// and
loopback navigation. This is NOT a Windows or real browser-origin storage test.
"""
import json
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
HTML = (ROOT / 'index.html').read_text(encoding='utf-8').replace(
    '<script src="local-state.js"></script>',
    '<script>'+(ROOT / 'local-state.js').read_text(encoding='utf-8')+'</script>')
KEY = 'hyagent.offline.prototype.state.v1'
RESULTS=[]

def check(tag, value):
    if not value:
        raise AssertionError(tag)
    RESULTS.append(tag)

def new_page(browser, stored=None):
    page = browser.new_page(viewport={'width': 1920, 'height': 1080}, accept_downloads=True)
    errors=[]
    requests=[]
    page.on('pageerror',lambda e: errors.append(str(e)))
    page.on('request',lambda r: requests.append(r.url))
    # An isolated in-memory replacement for window.localStorage, not the
    # browser's actual per-origin persistent storage implementation.
    seed={KEY:stored} if stored is not None else {}
    page.evaluate("""(seed) => {
       const store = new Map(Object.entries(seed));
       Object.defineProperty(window,'localStorage',{
         configurable:true, value: {
           getItem: k => store.has(k)?store.get(k):null,
           setItem: (k,v) => {store.set(k,String(v));},
           removeItem: k => {store.delete(k);},
           clear: () => store.clear(),
         }
       });
       window.__testStore=store;
    }""",seed)
    page.set_content(HTML, wait_until='load')
    return page,errors,requests

def serialized(page):
    return page.evaluate('(k)=>localStorage.getItem(k)',KEY)

with sync_playwright() as p:
    browser=p.chromium.launch(headless=True,executable_path='/usr/bin/chromium',args=['--no-sandbox'])
    page,errors,requests=new_page(browser)
    check('app-renders',page.locator('h1').inner_text()=='工作总览')
    check('local-management-visible',page.locator('#local-state').is_visible())
    check('not-blocked-in-fresh-tab',not page.evaluate('hyagentPrototypeState.isBlocked()'))
    page.locator('#new-goal').click()
    page.locator('#new-goal-title').fill('持续负责工程目标')
    page.locator('#new-goal-limit').fill('不得擅自写盘')
    page.locator('[data-modal-action="save-goal"]').click()
    check('goal-visible',page.get_by_text('持续负责工程目标').count()>0)
    state=json.loads(serialized(page))
    check('schema',state['schema']=='hyagent.offline.prototype.local-state.v1')
    check('persist-goal',state['data']['goalNotes']['hyagent'].startswith('持续负责工程目标'))
    check('no-authorization-in-snapshot',set(state['data'])=={'project','saved','drafts','goalNotes','layout'})
    page.locator('[data-domain="engineering"]').click()
    editor=page.locator('#code-editor')
    initial=editor.input_value()
    editor.fill(initial+'\n// unsaved-local-draft\n')
    check('dirty-button',page.locator('#save-file').is_enabled())
    check('draft-autosaved',json.loads(serialized(page))['data']['drafts']['hyagent']['src/workbench.ts'].endswith('// unsaved-local-draft\n'))
    page.locator('#project-trigger').click()
    page.locator('[data-project-choice="sample"]').click()
    check('project-switch-guard',page.get_by_text('切换工程前需要处理草稿').count()==1)
    page.locator('[data-modal-action="force-project"]').click()
    check('project-switched',page.locator('.project-selector strong').inner_text()=='identity-service')
    check('cross-project-not-leaked',page.get_by_text('持续负责工程目标').count()==0)
    page.locator('#project-trigger').click()
    page.locator('[data-project-choice="hyagent"]').click()
    page.locator('[data-domain="engineering"]').click()
    check('draft-returned',page.locator('#code-editor').input_value().endswith('// unsaved-local-draft\n'))
    saved_snapshot=serialized(page)
    check('browser-storage-content-bounded',len(saved_snapshot.encode())<1048576)
    page2,error2,requests2=new_page(browser,saved_snapshot)
    check('goal-after-fresh-document',page2.get_by_text('持续负责工程目标').count()>0)
    page2.locator('[data-domain="engineering"]').click()
    check('draft-after-fresh-document',page2.locator('#code-editor').input_value().endswith('// unsaved-local-draft\n'))
    check('dirty-after-fresh-document',page2.locator('#save-file').is_enabled())
    page2.locator('#save-file').click()
    check('memory-save-clears-dirty',page2.locator('#save-file').is_disabled())
    after_save=json.loads(serialized(page2))
    check('saved-demo-code',after_save['data']['saved']['hyagent']['src/workbench.ts'].endswith('// unsaved-local-draft\n'))
    page2.locator('#local-state').click()
    check('state-dialog-open',page2.get_by_role('dialog',name='本机演示数据').count()==1)
    with page2.expect_download() as pending:
        page2.locator('[data-modal-action="export-demo"]').click()
    download=pending.value
    check('export-filename',download.suggested_filename=='HyAgent-Prototype-Local-Data.json')
    target=ROOT/'tests'/'exported-demo-test.json';download.save_as(target)
    data=json.loads(target.read_text(encoding='utf-8'))
    check('export-is-local-demo',data['kind']=='LOCAL_DEMO_DATA_ONLY')
    page2.locator('[data-modal-action="clear-demo"]').click()
    check('clear-needs-confirm',page2.get_by_role('dialog',name='确认清空本机演示数据').count()==1)
    page2.locator('[data-modal-action="confirm-clear-demo"]').click()
    check('cleared-storage',serialized(page2) is None)
    check('cleared-visible-draft',page2.get_by_text('持续负责工程目标').count()==0)
    page2.locator('#local-state').click()
    page2.locator('[data-modal-action="import-demo"]').click()
    picker=page2.locator('input[type=file]')
    picker.set_input_files(str(target))
    page2.get_by_role('dialog',name='确认恢复演示数据').wait_for(timeout=5000)
    check('import-needs-confirm',page2.get_by_role('dialog',name='确认恢复演示数据').count()==1)
    page2.locator('[data-modal-action="confirm-import-demo"]').click()
    check('import-restores-draft',page2.get_by_text('持续负责工程目标').count()>0)
    check('import-authorization-not-added',set(json.loads(serialized(page2))['data'])=={'project','saved','drafts','goalNotes','layout'})
    page3,error3,requests3=new_page(browser,'{"schema":"hacker","data":{}}')
    check('corrupt-or-wrong-version-blocked',page3.evaluate('hyagentPrototypeState.isBlocked()'))
    check('corrupt-storage-not-overwritten',serialized(page3)=='{"schema":"hacker","data":{}}')
    page3.locator('#local-state').click()
    check('corruption-visible',page3.get_by_role('alert').count()>0)
    page3.locator('[data-modal-action="clear-demo"]').click()
    page3.locator('[data-modal-action="confirm-clear-demo"]').click()
    check('corruption-reset-unblocked',not page3.evaluate('hyagentPrototypeState.isBlocked()'))
    page4,error4,requests4=new_page(browser,saved_snapshot)
    page4.evaluate("""(key) => {
      const copy=localStorage.getItem(key);
      const foreign=JSON.parse(copy); foreign.savedAt='other-window-changed';
      localStorage.setItem(key,JSON.stringify(foreign));
      window.dispatchEvent(new StorageEvent('storage',{key,newValue:JSON.stringify(foreign)}));
    }""",KEY)
    check('cross-window-change-blocked',page4.evaluate('hyagentPrototypeState.isBlocked()'))
    page4.locator('[data-domain="engineering"]').click()
    page4.locator('#save-file').click()
    check('stale-window-save-refused',page4.get_by_role('dialog',name='本机演示数据').count()==1)
    for width,height in [(1920,1080),(1280,800),(768,720)]:
        page2.set_viewport_size({'width':width,'height':height})
        check('responsive-no-overflow-'+str(width),page2.evaluate('document.documentElement.scrollWidth <= innerWidth'))
    check('no-script-errors',not(errors+error2+error3+error4))
    check('zero-network-requests',not(requests+requests2+requests3+requests4))
    page2.set_viewport_size({'width':1920,'height':1080})
    page2.screenshot(path=str(ROOT/'preview-persistent.png'),full_page=True)
    for x in (page,page2,page3,page4): x.close()
    browser.close()

print('PASS',len(RESULTS),'explicit Chromium assertions; localStorage is mocked due to test environment browser policy')
