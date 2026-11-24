'use strict';
const assert = require('node:assert/strict');
const test = require('node:test');
const path = require('node:path');
const fs = require('node:fs');
const os = require('node:os');
const Module = require('node:module');
const root = path.resolve(__dirname, '..');
const fixture = fs.mkdtempSync(path.join(os.tmpdir(), 'hyagent-codeoss-test-'));
fs.mkdirSync(path.join(fixture,'media'));
for(const file of ['index.html', 'local-state.js']) fs.copyFileSync(path.join(root, '..', file), path.join(fixture, 'media', file));
fs.copyFileSync(path.join(root,'bridge.js'),path.join(fixture,'media','bridge.js'));
let registered = null;
let handler = null;
let panels = [];
const readCalls = [];
const mock = {
  FileType: {File:1, Directory:2},
  ViewColumn: {One:1},
  workspace: {
    workspaceFolders: [{name:'工程 <script>! &',uri:{fsPath:'/hidden/private/path'}}, {name:'拒绝读取',uri:{fsPath:'/secret'}}],
    fs: {readDirectory: async uri => {
      readCalls.push(uri.fsPath);
      if(uri.fsPath==='/secret')throw new Error('sensitive /secret absolute path');
      return [['.env',1], ['README.md',1], ['src',2], ['main.rs',1]];
    }}
  },
  commands: {registerCommand: (name, fn) => {registered={name,fn};return{dispose(){}}}},
  window: {createWebviewPanel: (_id,_title,_column,options) => {
    const sent=[];
    const panel={options,sent,webview:{html:'',onDidReceiveMessage:(callback)=>{handler=callback;},postMessage:async msg=>{sent.push(msg);}}};
    panels.push(panel);
    return panel;
  }}
};
const orig = Module._load;
Module._load = function (id,...args) {return id === 'vscode' ? mock : orig.call(this,id,...args);};
const extension = require('../extension.js');
Module._load = orig;

test('code-oss activation registers one prototype-only command', () => {
  const context={subscriptions:[],extensionPath:fixture};
  extension.activate(context);
  assert.equal(registered.name,'hyagent.prototype.open');
  assert.equal(context.subscriptions.length,1);
});

test('webview CSP uses nonce and refuses all external resource loads', () => {
  const html=extension.webviewHtml({},fixture);
  assert.match(html,/script-src 'nonce-[^']+'/);
  assert.match(html,/default-src 'none'/);
  assert.match(html,/connect-src 'none'/);
  assert.match(html,/localStorage/);
  assert.match(html,/function render\(\)/);
  assert.match(html,/本机工程（只读）/);
  assert.doesNotMatch(html,/<script src="local-state\.js"><\/script>/);
  assert.match(html,/<script nonce="[^"]+">/);
  assert.equal((html.match(/<script nonce="/g)||[]).length,3);
});

test('workspace read returns only root visible names without content/path', async () => {
  const folders=await extension.listWorkspace();
  assert.equal(folders.length,2);
  assert.deepEqual(folders[0].entries,[{name:'main.rs',directory:false},{name:'README.md',directory:false},{name:'src',directory:true}]);
  assert.equal(folders[0].name,'工程 <script>! &');
  assert.equal(folders[1].error,'工程目录不可读取');
  assert.equal(folders[1].entries.length,0);
  assert.ok(!JSON.stringify(folders).includes('/secret'));
  assert.ok(!JSON.stringify(folders).includes('.env'));
});

test('webview can request read-only snapshot; duplicate/unknown requests ignored', async () => {
  registered.fn();
  const panel=panels.at(-1);
  assert.equal(panel.options.enableScripts,true);
  assert.deepEqual(panel.options.localResourceRoots,[]);
  assert.ok(handler);
  await handler({type:'not-hyagent',requestId:1});
  await handler({type:'hyagent.prototype.workspace.read',requestId:'1'});
  await handler({type:'hyagent.prototype.workspace.read',requestId:1});
  await handler({type:'hyagent.prototype.workspace.read',requestId:1});
  assert.equal(panel.sent.length,1);
  assert.equal(panel.sent[0].type,'hyagent.prototype.workspace.snapshot');
  assert.equal(panel.sent[0].requestId,1);
  assert.ok(!JSON.stringify(panel.sent).includes('/hidden/private/path'));
  assert.ok(!JSON.stringify(panel.sent).includes('.env'));
});

test('read-only extension has no external action or write commands', () => {
  const code=require('node:fs').readFileSync(path.join(root,'extension.js'),'utf8');
  for(const op of ['writeFile(', 'delete(', 'rename(', 'applyEdit(', 'executeCommand(', 'spawn(', 'exec(', 'fetch('])
    assert.ok(!code.includes(op),`unexpected write/dispatch primitive ${op}`);
  assert.deepEqual(readCalls,['/hidden/private/path','/secret','/hidden/private/path','/secret']);
});
