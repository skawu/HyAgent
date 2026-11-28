'use strict';
const assert = require('node:assert/strict');
const test = require('node:test');
const path = require('node:path');
const fs = require('node:fs');
const os = require('node:os');
const Module = require('node:module');
const root = path.resolve(__dirname, '..');
const fixture = fs.mkdtempSync(path.join(os.tmpdir(), 'hyagent-codeoss-test-'));
fs.mkdirSync(path.join(fixture, 'media'));
for (const file of ['index.html', 'local-state.js']) {
  fs.copyFileSync(path.join(root, '..', file), path.join(fixture, 'media', file));
}
fs.copyFileSync(path.join(root, 'bridge.js'), path.join(fixture, 'media', 'bridge.js'));
const toUri = p => ({fsPath:p,toString(){return 'file://' + p;}});
const rootA = {name:'工程 <script>! &', uri:toUri('/hidden/private/path')};
const rootB = {name:'拒绝读取',uri:toUri('/secret')};
let registered = null;
let handler = null;
let onFoldersChanged = null;
let onDispose = null;
let revealCount = 0;
const panels = [];
const readCalls = [];
const statCalls = [];
const opened = [];
let raw = [['.env',1],['README.md',1],['src',2],['main.rs',1],['link.rs',5]];
const mock = {
  FileType: {File:1, Directory:2, SymbolicLink:4},
  ViewColumn: {One:1},
  Uri: {joinPath:(rootUri,name) => toUri(rootUri.fsPath + '/' + name)},
  workspace: {
    workspaceFolders: [rootA,rootB],
    onDidChangeWorkspaceFolders: fn => {onFoldersChanged = fn;return {dispose(){}};},
    fs: {
      readDirectory:async uri => {
        readCalls.push(uri.fsPath);
        if(uri.fsPath==='/secret') throw new Error('sensitive path /secret');
        return raw.map(([n,t])=>[n,t]);
      },
      stat:async uri => {
        statCalls.push(uri.fsPath);
        const name=uri.fsPath.split('/').at(-1);
        const entry=raw.find(([n])=>n===name);
        if(!entry)throw new Error('disappeared /sensitive');
        return {type:entry[1]};
      }
    }
  },
  commands: {registerCommand:(name,fn)=>{registered={name,fn};return{dispose(){}}}},
  window: {
    showTextDocument: async (uri, options) => {opened.push({uri,options});return {}},
    createWebviewPanel: (_id,_title,_column,options) => {
      const sent=[];
      const panel={options,sent,reveal:()=>{revealCount++;},onDidDispose:fn=>{onDispose=fn;return {dispose(){}};},webview:{html:'',onDidReceiveMessage:(callback)=>{handler=callback;},postMessage:async msg=>{sent.push(msg);}}};
      panels.push(panel);
      return panel;
    }
  }
};
const orig=Module._load;
Module._load=function(id,...args){return id==='vscode'?mock:orig.call(this,id,...args)};
const extension=require('../extension.js');
Module._load=orig;

function activate() {
  const context={subscriptions:[],extensionPath:fixture};
  extension.activate(context);
  registered.fn();
  return panels.at(-1);
}
async function refresh(panel,id=1) {
  await handler({type:'hyagent.prototype.workspace.read',requestId:id});
  const msg=panel.sent.at(-1);
  assert.equal(msg.type,'hyagent.prototype.workspace.snapshot');
  assert.equal(msg.requestId,id);
  assert.match(msg.snapshotId,/^[a-f0-9]{36}$/);
  return msg;
}
async function open(panel,snapshotId,folderIndex,entryIndex,openId=1) {
  const before=panel.sent.length;
  await handler({type:'hyagent.prototype.workspace.open',snapshotId,folderIndex,entryIndex,openId});
  if(panel.sent.length===before)return null;
  const msg=panel.sent.at(-1);
  assert.equal(msg.type,'hyagent.prototype.workspace.open.result');
  assert.equal(msg.openId,openId);
  return msg;
}

test('registers one independent prototype-only command',()=>{
  const panel=activate();
  assert.equal(registered.name,'hyagent.prototype.open');
  assert.equal(panel.options.enableScripts,true);
  assert.deepEqual(panel.options.localResourceRoots,[]);
});

test('webview denies network and uses nonced inline scripts',()=>{
  const html=extension.webviewHtml({},fixture);
  assert.match(html,/script-src 'nonce-[^']+'/);
  assert.match(html,/default-src 'none'/);
  assert.match(html,/connect-src 'none'/);
  assert.match(html,/function render\(\)/);
  assert.match(html,/本机工程（只读）/);
  assert.equal((html.match(/<script nonce="/g)||[]).length,3);
});

test('read snapshot filters hidden entries, bounds entries, does not expose paths or bytes',async()=>{
  const folders=await extension.listWorkspace();
  assert.equal(folders.length,2);
  assert.deepEqual(folders[0].entries,[
    {name:'main.rs',directory:false},{name:'README.md',directory:false},{name:'src',directory:true}
  ]);
  assert.equal(folders[1].error,'工程目录不可读取');
  assert.ok(!JSON.stringify(folders).includes('/secret'));
  assert.ok(!JSON.stringify(folders).includes('.env'));
});

test('native file click accepts only fresh snapshot indices and opens using native editor',async()=>{
  const panel=activate();
  await handler({type:'not-hyagent',requestId:1});
  await handler({type:'hyagent.prototype.workspace.read',requestId:'1'});
  const msg=await refresh(panel);
  assert.ok(!JSON.stringify(msg).includes('/hidden/private/path'));
  const result=await open(panel,msg.snapshotId,0,0);
  assert.equal(result.ok,true);
  assert.equal(opened.at(-1).uri.fsPath,'/hidden/private/path/main.rs');
  assert.deepEqual(opened.at(-1).options,{preview:true,preserveFocus:false});
  assert.ok(!JSON.stringify(result).includes('/hidden/private/path'));
  assert.equal(await open(panel,msg.snapshotId,0,0,1),null,'duplicate open ID ignored');
});

test('directory, symlink listing, hidden, wrong index, and forged snapshot cannot open',async()=>{
  const panel=activate(); const msg=await refresh(panel);
  const count=opened.length;
  assert.equal((await open(panel,msg.snapshotId,0,2)).ok,false,'directory');
  assert.ok(!msg.folders[0].entries.some(e=>e.name==='link.rs'),'symbolic links not exposed');
  assert.equal((await open(panel,msg.snapshotId,0,100,3)).ok,false,'out of range');
  assert.equal((await open(panel,'forged',0,1,4)).ok,false,'forged snapshot');
  assert.equal(opened.length,count);
});

test('workspace switch and refreshed snapshot invalidate old editor selections',async()=>{
  const panel=activate();const msg=await refresh(panel);
  const count=opened.length;
  mock.workspace.workspaceFolders=[{name:'different',uri:toUri('/another')}];
  const r=await open(panel,msg.snapshotId,0,1);
  assert.equal(r.ok,false);
  assert.match(r.error,/工程身份/);
  assert.equal(opened.length,count);
  mock.workspace.workspaceFolders=[rootA,rootB];
  await refresh(panel,2);
  assert.equal((await open(panel,msg.snapshotId,0,1,2)).ok,false);
  assert.equal(opened.length,count);
});

test('removed file rejects without disclosing filesystem path',async()=>{
  const panel=activate();const msg=await refresh(panel);
  const count=opened.length;
  raw=raw.filter(([name])=>name!=='main.rs');
  const r=await open(panel,msg.snapshotId,0,0);
  assert.equal(r.ok,false);
  assert.match(r.error,/文件已变化/);
  assert.ok(!JSON.stringify(r).includes('/hidden/private/path'));
  assert.equal(opened.length,count);
  raw.push(['main.rs',1]);
});

test('an invalid input cannot select a file by injected URI or string path',async()=>{
  const panel=activate();const msg=await refresh(panel);
  const count=opened.length;
  const forged={type:'hyagent.prototype.workspace.open',snapshotId:msg.snapshotId,
    folderIndex:0,entryIndex:'1',openId:1,path:'/secret',uri:'file:///secret'};
  await handler(forged);
  assert.equal(panel.sent.at(-1).ok,false);
  assert.equal(opened.length,count);
});

test('extension has no file write, tool execution, agent dispatch or network primitive',()=>{
  const code=fs.readFileSync(path.join(root,'extension.js'),'utf8');
  for(const op of ['writeFile(', 'delete(', 'rename(', 'applyEdit(', 'executeCommand(', 'spawn(', 'exec(', 'fetch('])
    assert.ok(!code.includes(op),`unexpected write/dispatch primitive ${op}`);
  assert.ok(statCalls.length>0,'file type checked before native open');
  assert.ok(readCalls.length>0,'live workspace metadata inspected');
});

test('reopening workbench preserves the existing panel; closing permits a new one',()=>{
  const panel=activate(), count=panels.length, before=revealCount;
  registered.fn();
  assert.equal(panels.length,count);
  assert.equal(revealCount,before+1);
  onDispose();
  registered.fn();
  assert.equal(panels.length,count+1);
  assert.notEqual(panels.at(-1),panel);
});

test('workspace switch during directory read discards old result',async()=>{
  const panel=activate();
  const old=mock.workspace.fs.readDirectory;
  let release;
  mock.workspace.fs.readDirectory=()=>new Promise(resolve=>{const previous=release;release=()=>{if(previous)previous();resolve([['old.rs',1]]);};});
  try {
    const pending=handler({type:'hyagent.prototype.workspace.read',requestId:1});
    mock.workspace.workspaceFolders=[];
    onFoldersChanged();
    release();
    await pending;
    assert.ok(panel.sent.some(x=>x.type==='hyagent.prototype.workspace.invalidated'));
    assert.ok(!panel.sent.some(x=>x.type==='hyagent.prototype.workspace.snapshot'));
  } finally {mock.workspace.fs.readDirectory=old;mock.workspace.workspaceFolders=[rootA,rootB];}
});

test('workspace switch during stat prevents opening the previous project file',async()=>{
  const panel=activate(), snapshot=await refresh(panel), count=opened.length;
  const old=mock.workspace.fs.stat;
  let release, entered;
  const waiting=new Promise(resolve=>{entered=resolve;});
  mock.workspace.fs.stat=()=>new Promise(resolve=>{release=()=>resolve({type:1});entered();});
  try {
    const pending=open(panel,snapshot.snapshotId,0,0);
    await waiting;
    mock.workspace.workspaceFolders=[];
    onFoldersChanged();
    release();
    assert.equal((await pending).ok,false);
    assert.equal(opened.length,count);
  } finally {mock.workspace.fs.stat=old;mock.workspace.workspaceFolders=[rootA,rootB];}
});

test('read-only Git projection uses exact workspace identity and native state',()=>{
  const before=mock.extensions;
  let activationCalls=0;
  const commit='a'.repeat(40);
  const repo={rootUri:rootA.uri,state:{HEAD:{name:'feature/demo',commit},
    indexChanges:[{}],workingTreeChanges:[{},{}],untrackedChanges:[{}],mergeChanges:[],
    remotes:[{fetchUrl:'private-remote'}]}};
  const api={state:'initialized',repositories:[repo]};
  mock.extensions={getExtension:id=>id==='vscode.git'?{isActive:true,
    activate(){activationCalls++;throw Error('must not activate');},
    exports:{enabled:true,getAPI:version=>{assert.equal(version,1);return api;}}}:null};
  try {
    assert.deepEqual(extension.readGitSummary(rootA),{state:'observed',headState:'branch',
      branch:'feature/demo',commit,staged:1,working:2,untracked:1,conflicts:0});
    assert.deepEqual(extension.readGitSummary(rootB),{state:'root_unverified'});
    delete repo.state.untrackedChanges;
    repo.state.HEAD={commit};
    const detached=extension.readGitSummary(rootA);
    assert.equal(detached.headState,'detached');
    assert.equal(detached.untracked,null);
    assert.ok(!JSON.stringify(detached).includes('private-remote'));
    api.state='uninitialized';
    assert.deepEqual(extension.readGitSummary(rootA),{state:'unavailable'});
    assert.equal(activationCalls,0);
  } finally {mock.extensions=before;}
});
test('Git projection never fabricates clean state when disabled or failed',()=>{
  const before=mock.extensions;
  try {
    mock.extensions={getExtension:()=>({isActive:false,exports:{enabled:true}})};
    assert.deepEqual(extension.readGitSummary(rootA),{state:'unavailable'});
    mock.extensions={getExtension:()=>({isActive:true,exports:{enabled:false}})};
    assert.deepEqual(extension.readGitSummary(rootA),{state:'unavailable'});
    mock.extensions={getExtension:()=>({isActive:true,exports:{enabled:true,getAPI(){throw Error('private path');}}})};
    assert.deepEqual(extension.readGitSummary(rootA),{state:'unavailable'});
  } finally {mock.extensions=before;}
});

test('native Git state events update only the selected workspace and release subscriptions',async()=>{
  const before=mock.extensions;
  const event=()=>{const hooks=new Set();return {hooks,register(fn){hooks.add(fn);return {dispose(){hooks.delete(fn);}};},fire(){for(const fn of [...hooks])fn();}};};
  const repoEvents=event(), otherEvents=event(), topology=event(), enabled=event(), extensionEvents=event();
  const repo={rootUri:rootA.uri,state:{onDidChange:fn=>repoEvents.register(fn)}};
  const outside={rootUri:toUri('/not-open'),state:{onDidChange:fn=>otherEvents.register(fn)}};
  const api={state:'initialized',repositories:[repo,outside],onDidOpenRepository:fn=>topology.register(fn)};
  const git={enabled:true,getAPI:()=>api,onDidChangeEnablement:fn=>enabled.register(fn)};
  mock.extensions={getExtension:()=>({isActive:true,exports:git}),onDidChange:fn=>extensionEvents.register(fn)};
  let updates=0; const observer=extension.observeGitState(()=>updates++);
  try {
    assert.equal(repoEvents.hooks.size,1);
    assert.equal(otherEvents.hooks.size,0);
    repoEvents.fire();repoEvents.fire();await Promise.resolve();
    assert.equal(updates,1);
    git.enabled=false;enabled.fire();await Promise.resolve();
    assert.equal(repoEvents.hooks.size,0);
    assert.equal(updates,2);
    git.enabled=true;enabled.fire();await Promise.resolve();
    assert.equal(repoEvents.hooks.size,1);
    assert.equal(updates,3);
    api.repositories=[];topology.fire();await Promise.resolve();
    assert.equal(repoEvents.hooks.size,0);
    assert.equal(updates,4);
  } finally {observer.dispose();mock.extensions=before;}
  assert.equal(topology.hooks.size,0);
  assert.equal(enabled.hooks.size,0);
  assert.equal(extensionEvents.hooks.size,0);
});
