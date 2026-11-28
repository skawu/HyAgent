/* HyAgent Code-OSS integration candidate. No real code modifications or Agent dispatch. */
'use strict';
const vscode = require('vscode');
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const MAX_FOLDERS = 8;
const MAX_ENTRIES = 40;
const MAX_SNAPSHOT_AGE_MS = 120000;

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
#hyagent-host-content .hyagent-host-file{padding:2px 4px;border:0;background:none;
font:11px/1.65 monospace;text-align:left;color:#265c9a;max-width:100%;
white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
#hyagent-host-content .hyagent-host-file:hover{text-decoration:underline}
#hyagent-host-content .hyagent-host-file:disabled{opacity:.45;cursor:default}
</style>`;
  return page
    .replace('</head>', csp + bridgeStyles + '</head>')
    .replace('<script>', `<script nonce="${nonce}">`)
    .replace('<script src="local-state.js"></script>',
      `<script nonce="${nonce}">\n${escapeForInlineScript(state)}\n</script>\n` +
      `<script nonce="${nonce}">\n${escapeForInlineScript(bridge)}\n</script>`);
}

// Observe the native Git extension's read model only. Do not activate it, run Git,
// enumerate remote URLs or infer a clean repository from unavailable information.
function readGitSummary(folder) {
  try {
    const extension = vscode.extensions?.getExtension('vscode.git');
    if (!extension || !extension.isActive || extension.exports?.enabled !== true) {
      return {state: 'unavailable'};
    }
    const api = extension.exports.getAPI(1);
    if (api.state !== 'initialized' || !Array.isArray(api.repositories)) {
      return {state: 'unavailable'};
    }
    const identity = workspaceIdentity(folder);
    if (!identity) return {state: 'unavailable'};
    const matches = api.repositories.filter(repo => repo.rootUri &&
      workspaceIdentity({uri: repo.rootUri}) === identity);
    // An absent exact root is not proof that a folder has no Git repository.
    // Nested repositories are not silently attributed to the selected workspace.
    if (matches.length !== 1) return {state: 'root_unverified'};
    const state = matches[0].state;
    if (!state) return {state: 'unavailable'};
    const count = key => Array.isArray(state[key]) ? state[key].length : null;
    const head = state.HEAD;
    const commit = typeof head?.commit === 'string' &&
      /^(?:[0-9a-f]{40}|[0-9a-f]{64})$/i.test(head.commit) ? head.commit.toLowerCase() : null;
    const branch = typeof head?.name === 'string' && head.name.length
      ? head.name.slice(0, 120) : null;
    return {
      state: 'observed',
      headState: branch ? 'branch' : commit ? 'detached' : 'unknown',
      branch,
      commit,
      staged: count('indexChanges'),
      working: count('workingTreeChanges'),
      untracked: count('untrackedChanges'),
      conflicts: count('mergeChanges')
    };
  } catch (_) {
    return {state: 'unavailable'};
  }
}

// Subscribe to native Git state only. No polling, Git command, activation or write.
// Rebind on extension/API/repository topology changes and release all listeners.
function observeGitState(onChanged) {
  let closed = false;
  let pending = false;
  let scoped = [];
  let global;
  const notify = () => {
    if (closed || pending) return;
    pending = true;
    void Promise.resolve().then(() => {
      pending = false;
      if (!closed) onChanged();
    });
  };
  const clear = () => {
    for (const subscription of scoped.splice(0)) subscription.dispose();
  };
  const listen = (owner, key, handler) => {
    if (typeof owner?.[key] === 'function') scoped.push(owner[key](handler));
  };
  const rebind = () => {
    if (closed) return;
    clear();
    try {
      const extension = vscode.extensions?.getExtension('vscode.git');
      if (!extension?.isActive) return;
      const git = extension.exports;
      listen(git, 'onDidChangeEnablement', rebindAndNotify);
      if (git?.enabled !== true) return;
      const api = git.getAPI(1);
      listen(api, 'onDidChangeState', rebindAndNotify);
      listen(api, 'onDidOpenRepository', rebindAndNotify);
      listen(api, 'onDidCloseRepository', rebindAndNotify);
      if (api.state !== 'initialized' || !Array.isArray(api.repositories)) return;
      const roots = new Set((vscode.workspace.workspaceFolders || []).slice(0, MAX_FOLDERS)
        .map(workspaceIdentity));
      for (const repo of api.repositories) {
        if (repo.rootUri && roots.has(workspaceIdentity({uri: repo.rootUri}))) {
          listen(repo.state, 'onDidChange', notify);
        }
      }
    } catch (_) {
      // A disabled or unavailable Git API is not a clean repository.
    }
  };
  function rebindAndNotify() {
    rebind();
    notify();
  }
  try {
    if (typeof vscode.extensions?.onDidChange === 'function') {
      global = vscode.extensions.onDidChange(rebindAndNotify);
    }
  } catch (_) { /* Extension discovery may be unavailable. */ }
  rebind();
  return {
    refresh: rebindAndNotify,
    dispose() {
      closed = true;
      clear();
      global?.dispose();
    }
  };
}

async function listWorkspace(rootFolders) {
  // Only user-opened workspace *root entry names*, never file bytes, hidden names, credentials or paths.
  const folders = (rootFolders || vscode.workspace.workspaceFolders || []).slice(0, MAX_FOLDERS);
  return Promise.all(folders.map(async folder => {
    const name = String(folder.name || '工作区').slice(0, 120);
    try {
      const contents = await vscode.workspace.fs.readDirectory(folder.uri);
      const visible = contents.filter(([n,t]) => typeof n === 'string' && n.length <= 120 &&
        !n.startsWith('.') && !(t & vscode.FileType.SymbolicLink) &&
        Boolean(t & (vscode.FileType.File | vscode.FileType.Directory)))
        .sort(([a], [b]) => a.localeCompare(b, 'zh-CN'));
      return {name, git: readGitSummary(folder), entries: visible.slice(0, MAX_ENTRIES)
        .map(([name, type]) => ({name: name.slice(0, 120), directory: type === vscode.FileType.Directory})),
        truncated: visible.length > MAX_ENTRIES};
    } catch (err) {
      // Don't expose platform errors or paths in the webview.
      return {name, git: {state: 'unavailable'}, entries: [], error: '工程目录不可读取', truncated: false};
    }
  }));
}

function workspaceIdentity(folder) {
  // Identity is never sent to the webview. It prevents cross-workspace index reuse.
  return folder && folder.uri && typeof folder.uri.toString === 'function'
    ? folder.uri.toString() : String(folder && folder.uri && folder.uri.fsPath || '');
}

function isSafeFileName(name) {
  return typeof name === 'string' && name.length > 0 && name.length <= 120 &&
    !name.startsWith('.') && name !== '..' &&
    !name.includes('/') && !name.includes('\\') && !name.includes('\0');
}

async function openNativeEditor(snapshot, folderIndex, entryIndex, stillCurrent = () => true) {
  if (!snapshot || Date.now() - snapshot.createdAt > MAX_SNAPSHOT_AGE_MS) {
    throw new Error('目录信息已过期，请重新读取');
  }
  if (!Number.isSafeInteger(folderIndex) || folderIndex < 0 ||
      !Number.isSafeInteger(entryIndex) || entryIndex < 0) {
    throw new Error('文件选择无效');
  }
  const original = snapshot.folders[folderIndex];
  const opened = snapshot.roots[folderIndex];
  const roots = (vscode.workspace.workspaceFolders || []).slice(0, MAX_FOLDERS);
  const current = roots[folderIndex];
  if (!original || !opened || !current ||
      workspaceIdentity(opened) !== workspaceIdentity(current)) {
    throw new Error('工程身份已变化，请重新读取');
  }
  const entry = original.entries && original.entries[entryIndex];
  if (!entry || entry.directory || !isSafeFileName(entry.name) || original.error) {
    throw new Error('该目录项不可在编辑器中打开');
  }
  // Never trust a client-supplied filename or URI: only a host-side snapshot index.
  const actual = await vscode.workspace.fs.readDirectory(current.uri);
  const type = actual.find(([name]) => name === entry.name)?.[1];
  if (type === undefined || !(type & vscode.FileType.File) ||
      (type & vscode.FileType.SymbolicLink)) {
    throw new Error('文件已变化或不是普通文件，请重新读取');
  }
  const uri = vscode.Uri.joinPath(current.uri, entry.name);
  const stat = await vscode.workspace.fs.stat(uri);
  if (!(stat.type & vscode.FileType.File) || (stat.type & vscode.FileType.SymbolicLink)) {
    throw new Error('文件已变化或不是普通文件，请重新读取');
  }
  if (!stillCurrent()) throw new Error('目录信息已过期，请重新读取');
  // Native VS Code editor handles its own dirty buffers and writes; HyAgent never writes.
  await vscode.window.showTextDocument(uri, {preview: true, preserveFocus: false});
}


// Active editor metadata is observational only: no document content, absolute path,
// implicit write authority or on-disk revision is sent to the webview.
function readNativeEditorState() {
  const editor = vscode.window.activeTextEditor;
  if (!editor || !editor.document || !editor.document.uri) {
    return {state: 'no_active_editor'};
  }
  const document = editor.document;
  let folder;
  try {
    folder = vscode.workspace.getWorkspaceFolder(document.uri);
  } catch (_) {
    return {state: 'workspace_unknown'};
  }
  const allowed = (vscode.workspace.workspaceFolders || []).some(
    root => workspaceIdentity(root) === workspaceIdentity(folder));
  if (!folder || !allowed) {
    return {state: 'outside_workspace'};
  }
  const uriPath = document.uri.path;
  if (typeof uriPath !== 'string' || !uriPath.length) {
    return {state: 'workspace_unknown'};
  }
  const fileName = path.posix.basename(uriPath);
  if (!fileName || fileName === '.' || fileName === '..') {
    return {state: 'workspace_unknown'};
  }
  return {
    state: 'tracked',
    fileName: fileName.slice(0, 120),
    workspaceName: String(folder.name || '工作区').slice(0, 120),
    dirty: document.isDirty === true,
    documentVersion: Number.isSafeInteger(document.version) && document.version >= 0
      ? document.version : null,
    // VS Code document.version is NOT an authoritative filesystem revision.
    diskRevision: 'unverified',
    writeAuthority: 'unverified'
  };
}

function activate(context) {
  let activePanel = null;
  const disposable = vscode.commands.registerCommand('hyagent.prototype.open', () => {
    if (activePanel) {
      activePanel.reveal(vscode.ViewColumn.One);
      return;
    }
    const panel = vscode.window.createWebviewPanel('hyagentPrototype',
      'HyAgent · 工作台交互候选', vscode.ViewColumn.One,
      {enableScripts: true, retainContextWhenHidden: true, localResourceRoots: []});
    try {
      panel.webview.html = webviewHtml(panel.webview, context.extensionPath);
    } catch (error) {
      panel.dispose();
      throw error;
    }
    activePanel = panel;
    let disposed = false;
    let workspaceEpoch = 0;
    let newestRequest = 0;
    let newestOpen = 0;
    let currentSnapshot = null;
    let editorSequence = 0;
    let gitSequence = 0;
    const gitObserver = observeGitState(() => {
      const snapshot = currentSnapshot;
      if (disposed || !snapshot) return;
      const git = snapshot.roots.map(readGitSummary);
      void Promise.resolve(panel.webview.postMessage({
        type: 'hyagent.prototype.git.snapshot', requestId: newestRequest,
        snapshotId: snapshot.snapshotId, sequence: ++gitSequence, git
      })).catch(() => { /* A closing panel may reject a notification. */ });
    });
    const emitEditor = async () => {
      if (disposed) return;
      const seq = ++editorSequence;
      await panel.webview.postMessage({
        type: 'hyagent.prototype.editor.snapshot',
        sequence: seq,
        ...readNativeEditorState()
      });
    };
    const listeners = [];
    const listen = (register, handler) => {
      if (typeof register === 'function') listeners.push(register(handler));
    };
    listen(vscode.window.onDidChangeActiveTextEditor, () => { void emitEditor(); });
    listen(vscode.workspace.onDidChangeTextDocument, event => {
      const current = vscode.window.activeTextEditor;
      if (current && current.document === event.document) void emitEditor();
    });
    listen(vscode.workspace.onDidSaveTextDocument, document => {
      const current = vscode.window.activeTextEditor;
      if (current && current.document === document) void emitEditor();
    });
    listen(vscode.workspace.onDidCloseTextDocument, document => {
      const current = vscode.window.activeTextEditor;
      if (current && current.document === document) void emitEditor();
    });
    listen(vscode.workspace.onDidChangeWorkspaceFolders, () => {
      ++workspaceEpoch;
      currentSnapshot = null;
      gitObserver.refresh();
      if (!disposed && newestRequest > 0) {
        void panel.webview.postMessage({type: 'hyagent.prototype.workspace.invalidated'});
      }
      void emitEditor();
    });
    if (typeof panel.onDidDispose === 'function') {
      panel.onDidDispose(() => {
        disposed = true;
        ++workspaceEpoch;
        currentSnapshot = null;
        if (activePanel === panel) activePanel = null;
        gitObserver.dispose();
        listeners.forEach(disposable => disposable.dispose());
      });
    }
    panel.webview.onDidReceiveMessage(async message => {
      if (disposed || !message || typeof message !== 'object') return;
      if (message.type === 'hyagent.prototype.editor.read') {
        // Read-only and non-authoritative: never maps this request to a write.
        await emitEditor();
      } else if (message.type === 'hyagent.prototype.workspace.read') {
        const id = message.requestId;
        if (!Number.isSafeInteger(id) || id < 1 || id <= newestRequest) return;
        newestRequest = id;
        currentSnapshot = null; // A refresh invalidates every prior clickable row.
        const epoch = workspaceEpoch;
        try {
          const roots = (vscode.workspace.workspaceFolders || []).slice(0, MAX_FOLDERS);
          const folders = await listWorkspace(roots);
          if (disposed || epoch !== workspaceEpoch || id !== newestRequest) return;
          const snapshotId = crypto.randomBytes(18).toString('hex');
          currentSnapshot = {snapshotId, createdAt: Date.now(), roots, folders};
          await panel.webview.postMessage({
            type: 'hyagent.prototype.workspace.snapshot', requestId: id, snapshotId, folders
          });
        } catch (_err) {
          if (!disposed && epoch === workspaceEpoch && id === newestRequest) await panel.webview.postMessage({
            type: 'hyagent.prototype.workspace.snapshot', requestId: id, error: '无法读取工作区信息'
          });
        }
      } else if (message.type === 'hyagent.prototype.workspace.open') {
        const openId = message.openId;
        if (!Number.isSafeInteger(openId) || openId < 1 || openId <= newestOpen) return;
        newestOpen = openId;
        let result = {type: 'hyagent.prototype.workspace.open.result', openId, ok: false};
        try {
          if (typeof message.snapshotId !== 'string' || !currentSnapshot ||
              message.snapshotId !== currentSnapshot.snapshotId) {
            throw new Error('目录信息已过期，请重新读取');
          }
          const selected = currentSnapshot;
          await openNativeEditor(selected, message.folderIndex, message.entryIndex,
            () => !disposed && currentSnapshot === selected && newestOpen === openId);
          result = {...result, ok: true};
        } catch (err) {
          // UI receives a bounded reason, never raw paths, workspace URIs or stack traces.
          const safe = new Set([
            '目录信息已过期，请重新读取', '文件选择无效',
            '工程身份已变化，请重新读取', '该目录项不可在编辑器中打开',
            '文件已变化或不是普通文件，请重新读取'
          ]);
          result.error = safe.has(err.message) ? err.message : '无法打开文件，请在原生编辑器中检查';
        }
        if (!disposed) await panel.webview.postMessage(result);
      }
    });
  });
  context.subscriptions.push(disposable);
}

function deactivate() {}

module.exports = {activate, deactivate, webviewHtml, listWorkspace, openNativeEditor, readNativeEditorState, readGitSummary, observeGitState};
