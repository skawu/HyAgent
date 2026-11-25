'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const Module = require('node:module');
const path = require('node:path');
const fs = require('node:fs');
const os = require('node:os');
const staged = fs.mkdtempSync(path.join(os.tmpdir(), 'hyagent-editor-status-fixture-'));
fs.mkdirSync(path.join(staged, 'media'));
for (const file of ['index.html', 'local-state.js']) {
  fs.copyFileSync(path.join(__dirname, '../..', file), path.join(staged, 'media', file));
}
fs.copyFileSync(path.join(__dirname, '../bridge.js'), path.join(staged, 'media/bridge.js'));
test.after(() => fs.rmSync(staged, {recursive:true, force:true}));
function fixture() {
  const hooks = {};
  const messages = [];
  const folder = {name:'工程甲',uri:{path:'/private/repo',toString:()=> 'file:///private/repo'}};
  const doc = {uri:{path:'/private/repo/src/main.rs',toString:()=> 'file:///private/repo/src/main.rs'},isDirty:true,version:3,
    getText(){throw Error('document content must not be read');}};
  const panel = {webview:{html:'',postMessage:async msg=>{messages.push(msg);return true;},onDidReceiveMessage:fn=>{hooks.receive=fn;}},onDidDispose:fn=>{hooks.dispose=fn;}};
  const api = {ViewColumn:{One:1},workspace:{workspaceFolders:[folder],
    getWorkspaceFolder:uri=>uri.toString().startsWith('file:///private/repo/')?folder:undefined,
    onDidChangeTextDocument:fn=>register('change',fn),onDidSaveTextDocument:fn=>register('save',fn),
    onDidChangeWorkspaceFolders:fn=>register('folders',fn)},window:{activeTextEditor:{document:doc},
    onDidChangeActiveTextEditor:fn=>register('active',fn),createWebviewPanel:()=>panel},
    commands:{registerCommand:(_name,fn)=>{hooks.command=fn;return {dispose(){}};}}};
  function register(name,fn){hooks[name]=fn;return {dispose(){hooks[name]=()=>{};}};}
  const original=Module._load;
  Module._load=function(name,...args){return name==='vscode'?api:original.call(this,name,...args)};
  const id=path.resolve(__dirname,'../extension.js');delete require.cache[id];
  const ext=require(id);Module._load=original;
  return {ext,api,doc,folder,messages,hooks,start(){ext.activate({extensionPath:staged,subscriptions:[]});hooks.command();}};
}
test('native active editor state is metadata only',()=>{
  const f=fixture(), state=f.ext.readNativeEditorState();
  assert.deepEqual(state,{state:'tracked',fileName:'main.rs',workspaceName:'工程甲',dirty:true,documentVersion:3,
    diskRevision:'unverified',writeAuthority:'unverified'});
  assert.doesNotMatch(JSON.stringify(state),/\/private\/repo/);
});
test('unknown or outside workspace cannot leak filename',()=>{
  const f=fixture();f.api.workspace.getWorkspaceFolder=()=>undefined;
  assert.deepEqual(f.ext.readNativeEditorState(),{state:'outside_workspace'});
  f.api.workspace.getWorkspaceFolder=()=>{throw Error('unavailable')};
  assert.deepEqual(f.ext.readNativeEditorState(),{state:'workspace_unknown'});
});
test('read-only requests, buffer edits, saves and workspace changes are sequenced',async()=>{
  const f=fixture();f.start();
  await f.hooks.receive({type:'hyagent.prototype.editor.read'});
  f.hooks.change({document:f.doc});
  f.doc.isDirty=false;f.doc.version=4;f.hooks.save(f.doc);
  f.api.workspace.workspaceFolders=[];f.hooks.folders({});
  assert.deepEqual(f.messages.map(x=>x.sequence),[1,2,3,4]);
  assert.deepEqual(f.messages.map(x=>x.state),['tracked','tracked','tracked','outside_workspace']);
  assert.equal(f.messages[2].dirty,false);
  assert.ok(f.messages.every(x=>!JSON.stringify(x).includes('/private/repo')));
});
test('unrelated document changes do not publish',()=>{
  const f=fixture();f.start();f.hooks.change({document:{version:500}});
  assert.equal(f.messages.length,0);
});
test('no editor reports unknown rather than a saved state',()=>{
  const f=fixture();f.api.window.activeTextEditor=undefined;
  assert.deepEqual(f.ext.readNativeEditorState(),{state:'no_active_editor'});
});
test('disposal unregisters active editor notifications',()=>{
  const f=fixture();f.start();f.hooks.dispose();f.hooks.active();
  assert.equal(f.messages.length,0);
});
