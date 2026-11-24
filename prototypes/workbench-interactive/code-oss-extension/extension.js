/* HyAgent Code-OSS integration candidate. No real code modifications or Agent dispatch. */
'use strict';
const vscode = require('vscode');
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const MAX_FOLDERS = 8;
const MAX_ENTRIES = 40;

function escapeForInlineScript(source) {
  // Inline app JavaScript is trusted packaged code, but must not terminate the script tag.
  return source.replace(/<\/script/gi, '<\\/script');
}

function webviewHtml(webview, extensionPath) {
  const root = path.resolve(extensionPath);
  const page = fs.readFileSync(path.join(root, 'media', 'index.html'), 'utf8');
  const state = fs.readFileSync(path.join(root, 'media', 'local-state.js'), 'utf8');
  const bridge = fs.readFileSync(path.join(root, 'media', 'bridge.js'), 'utf8');
  if (page.split('<script src="local-state.js"></script>').length !== 2 ||
      page.split('<script>').length !== 2 || page.split('<style>').length !== 2) {
    throw new Error('HyAgent 原型脚本标记发生变化，拒绝打开未核验模板');
  }
  const nonce = crypto.randomBytes(24).toString('base64');
  const csp = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; ` +
    `form-action 'none'; connect-src 'none'; img-src data:; style-src 'unsafe-inline'; ` +
    `script-src 'nonce-${nonce}'; object-src 'none'; base-uri 'none'">`;
  const bridgeStyles = `
<style nonce="${nonce}">
#hyagent-host-widget{position:fixed;z-index:35;bottom:30px;right:18px;width:290px;
font:12px/1.5 system-ui, sans-serif;color:#253247;pointer-events:auto}
#hyagent-host-widget button{font:inherit;cursor:pointer;border:1px solid #cdd8e8;
border-radius:7px;padding:7px 12px;background:#fff;color:#294a84}
#hyagent-host-content{max-height:400px;overflow:auto;border:1px solid #d5deeb;border-radius:9px;
margin-bottom:6px;padding:13px;background:#fff;box-shadow:0 12px 35px #1c2f4e22}
#hyagent-host-content[hidden]{display:none}
#hyagent-host-content p{margin:7px 0;font-size:11px;color:#718097}
#hyagent-host-content ul{padding-left:12px;margin:4px 0 13px}
#hyagent-host-content li{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font:11px/1.7 monospace}
#hyagent-host-content section{padding-top:7px;border-top:1px solid #e6ebf1}
#hyagent-host-content small{color:#8a94a3}
</style>`;
  return page
    .replace('</head>', csp + bridgeStyles + '</head>')
    .replace('<script>', `<script nonce="${nonce}">`)
    .replace('<script src="local-state.js"></script>',
      `<script nonce="${nonce}">\n${escapeForInlineScript(state)}\n</script>\n` +
      `<script nonce="${nonce}">\n${escapeForInlineScript(bridge)}\n</script>`);
}

async function listWorkspace() {
  // Only user-opened workspace *root entry names*, never file bytes, hidden names, credentials or paths.
  const folders = (vscode.workspace.workspaceFolders || []).slice(0, MAX_FOLDERS);
  return Promise.all(folders.map(async folder => {
    const name = String(folder.name || '工作区').slice(0, 120);
    try {
      const contents = await vscode.workspace.fs.readDirectory(folder.uri);
      const visible = contents.filter(([n]) => typeof n === 'string' && !n.startsWith('.'))
        .sort(([a], [b]) => a.localeCompare(b, 'zh-CN'));
      return {name, entries: visible.slice(0, MAX_ENTRIES)
        .map(([name, type]) => ({name: name.slice(0, 120), directory: type === vscode.FileType.Directory})),
        truncated: visible.length > MAX_ENTRIES};
    } catch (err) {
      // Don't expose platform errors or paths in the webview.
      return {name, entries: [], error: '工程目录不可读取', truncated: false};
    }
  }));
}

function activate(context) {
  const disposable = vscode.commands.registerCommand('hyagent.prototype.open', () => {
    const panel = vscode.window.createWebviewPanel('hyagentPrototype',
      'HyAgent · 工作台交互候选', vscode.ViewColumn.One,
      {enableScripts: true, retainContextWhenHidden: true, localResourceRoots: []});
    panel.webview.html = webviewHtml(panel.webview, context.extensionPath);
    let newestRequest = 0;
    panel.webview.onDidReceiveMessage(async message => {
      if (!message || message.type !== 'hyagent.prototype.workspace.read') return;
      const id = message.requestId;
      if (!Number.isSafeInteger(id) || id < 1 || id <= newestRequest) return;
      newestRequest = id;
      try {
        const folders = await listWorkspace();
        if (id === newestRequest) await panel.webview.postMessage({
          type: 'hyagent.prototype.workspace.snapshot', requestId: id, folders
        });
      } catch (_err) {
        if (id === newestRequest) await panel.webview.postMessage({
          type: 'hyagent.prototype.workspace.snapshot', requestId: id, error: '无法读取工作区信息'
        });
      }
    });
  });
  context.subscriptions.push(disposable);
}

function deactivate() {}

module.exports = {activate, deactivate, webviewHtml, listWorkspace};
