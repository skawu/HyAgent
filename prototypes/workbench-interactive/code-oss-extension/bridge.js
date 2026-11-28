/* HyAgent Code-OSS webview: read-only workspace metadata and user-clicked native editor opening. */
(function () {
  'use strict';
  const api = acquireVsCodeApi();
  const root = document.createElement('aside');
  root.id = 'hyagent-host-widget';
  root.setAttribute('aria-label', '本机工程（只读）');
  const toggle = document.createElement('button');
  toggle.type = 'button';
  toggle.id = 'hyagent-host-toggle';
  toggle.textContent = '本机工程（只读）';
  toggle.setAttribute('aria-expanded', 'false');
  const content = document.createElement('div');
  content.id = 'hyagent-host-content';
  content.hidden = true;
  const heading = document.createElement('div');
  heading.className = 'hyagent-host-heading';
  heading.textContent = '真实工作区 · 本机编辑器';
  const disclaimer = document.createElement('p');
  disclaimer.textContent = '单击文件可在 Code-OSS 原生编辑器中打开；目录只读，原型不读取文件内容、不写入工程，页面其他项目与任务仍是演示数据。';
  const refresh = document.createElement('button');
  refresh.type = 'button';
  refresh.id = 'hyagent-host-refresh';
  refresh.textContent = '重新读取';
  const editorStatus = document.createElement('section');
  editorStatus.id = 'hyagent-native-editor-status';
  editorStatus.setAttribute('aria-live', 'polite');
  editorStatus.textContent = '原生编辑器状态尚未读取';
  const data = document.createElement('div');
  data.id = 'hyagent-host-data';
  data.setAttribute('aria-live', 'polite');
  data.textContent = '尚未读取';
  const openFeedback = document.createElement('p');
  openFeedback.id = 'hyagent-host-open-feedback';
  openFeedback.setAttribute('role', 'status');
  openFeedback.setAttribute('aria-live', 'polite');
  content.append(heading, disclaimer, editorStatus, refresh, data, openFeedback);
  root.append(toggle, content);
  document.body.append(root);
  let editorSequence = 0;
  function requestEditor() {
    api.postMessage({type: 'hyagent.prototype.editor.read'});
  }
  let generation = 0;
  let snapshotId = null;
  let openGeneration = 0;
  let pendingOpenId = null;
  let gitRows = [];
  let gitSequence = 0;
  let pendingGit = null;
  function request() {
    generation += 1;
    gitRows = [];
    pendingGit = null;
    gitSequence = 0;
    pendingOpenId = null; // Old native-editor responses cannot confirm an invalidated selection.
    snapshotId = null;
    openFeedback.textContent = '';
    data.textContent = '正在读取已打开的工作区…';
    api.postMessage({type: 'hyagent.prototype.workspace.read', requestId: generation});
  }
  toggle.addEventListener('click', function () {
    const opened = content.hidden;
    content.hidden = !opened;
    toggle.setAttribute('aria-expanded', String(opened));
    if (opened) { request(); requestEditor(); }
  });
  refresh.addEventListener('click', function () { request(); requestEditor(); });
  function renderGit(summary, git) {
  if (git?.state === 'observed') {
    const head = git.headState === 'branch' && typeof git.branch === 'string'
      ? git.branch.slice(0, 120) : git.headState === 'detached' ? '分离 HEAD' : 'HEAD 未核验';
    const revision = typeof git.commit === 'string' && /^(?:[0-9a-f]{40}|[0-9a-f]{64})$/.test(git.commit)
      ? git.commit.slice(0, 12) : '提交未知';
    const count = key => Number.isSafeInteger(git[key]) && git[key] >= 0 ? git[key] : '未知';
    summary.textContent = `Git 快照 · ${head} · ${revision} · 暂存 ${count('staged')} / 工作树 ${count('working')} / 未跟踪 ${count('untracked')} / 冲突 ${count('conflicts')}`;
  } else {
    summary.textContent = git?.state === 'root_unverified'
      ? 'Git 根目录未核验（可能存在嵌套仓库）'
      : 'Git 状态不可用，请在源代码管理初始化后重新读取';
  }
  }
  function applyGit(message) {
    if (!snapshotId || message.snapshotId !== snapshotId ||
        message.requestId !== generation || !Number.isSafeInteger(message.sequence) ||
        message.sequence <= gitSequence || !Array.isArray(message.git) ||
        message.git.length !== gitRows.length) return;
    gitSequence = message.sequence;
    gitRows.forEach((row, index) => renderGit(row, message.git[index]));
  }
  window.addEventListener('message', function (event) {
    const message = event.data;
    if (!message) return;
    if (message.type === 'hyagent.prototype.workspace.invalidated') {
      if (!content.hidden) request();
      else {
        generation += 1;
        gitRows = [];
        pendingGit = null;
        gitSequence = 0;
        snapshotId = null;
        pendingOpenId = null;
        data.textContent = '工程已切换，请重新读取';
        openFeedback.textContent = '';
      }
      return;
    }
    if (message.type === 'hyagent.prototype.git.snapshot') {
      if (message.requestId !== generation || !Number.isSafeInteger(message.sequence)) return;
      if (!snapshotId) {
        if (!pendingGit || message.sequence > pendingGit.sequence) pendingGit = message;
      } else applyGit(message);
      return;
    }
    if (message.type === 'hyagent.prototype.editor.snapshot') {
      // Out-of-order async postMessage completions must not roll back editor state.
      if (!Number.isSafeInteger(message.sequence) ||
          message.sequence <= editorSequence) return;
      editorSequence = message.sequence;
      editorStatus.replaceChildren();
      const label = document.createElement('strong');
      label.textContent = '原生编辑器状态';
      const details = document.createElement('p');
      if (message.state === 'tracked' &&
          typeof message.fileName === 'string' &&
          typeof message.workspaceName === 'string') {
        const version = Number.isSafeInteger(message.documentVersion)
          ? `缓冲修订 ${message.documentVersion}` : '缓冲修订未知';
        const name = message.fileName.slice(0, 120);
        const workspace = message.workspaceName.slice(0, 120);
        details.textContent = `${workspace} / ${name} · ` +
          (message.dirty === true ? '未保存' : '编辑缓冲无未保存改动') +
          ` · ${version} · 磁盘修订及写入权限未核验`;
      } else {
        const reasons = {
          no_active_editor: '当前没有活动的文本编辑器',
          outside_workspace: '活动文件不属于当前工程，已隐藏其信息',
          workspace_unknown: '无法核验活动文件所属工程'
        };
        details.textContent = reasons[message.state] || '编辑器状态未知';
      }
      editorStatus.append(label, details);
      return;
    }
    if (message.type === 'hyagent.prototype.workspace.open.result') {
      if (message.openId !== pendingOpenId) return;
      pendingOpenId = null;
      openFeedback.textContent = message.ok
        ? '已在 Code-OSS 原生编辑器打开（原型未修改文件）'
        : '打开失败：' + String(message.error || '请重新读取工程').slice(0, 120);
      return;
    }
    if (message.type !== 'hyagent.prototype.workspace.snapshot' || message.requestId !== generation) return;
    snapshotId = typeof message.snapshotId === 'string' && /^[a-f0-9]{36}$/.test(message.snapshotId)
      ? message.snapshotId : null;
    data.replaceChildren();
    gitRows = [];
    if (message.error) {
      const error = document.createElement('p');
      error.textContent = '只读读取失败：' + String(message.error).slice(0, 160);
      data.append(error);
      return;
    }
    const folders = Array.isArray(message.folders) ? message.folders.slice(0, 8) : [];
    if (folders.length === 0) {
      const empty = document.createElement('p');
      empty.textContent = '尚未在编辑器中打开工程目录';
      data.append(empty);
      return;
    }
    for (const [folderIndex, folder] of folders.entries()) {
      const group = document.createElement('section');
      const title = document.createElement('strong');
      title.textContent = String(folder.name || '未命名工作区');
      group.append(title);
      const git = folder.git;
      const summary = document.createElement('p');
      renderGit(summary, git);
      gitRows.push(summary);
      group.append(summary);
      const entries = Array.isArray(folder.entries) ? folder.entries.slice(0, 40) : [];
      const list = document.createElement('ul');
      for (const [entryIndex, entry] of entries.entries()) {
        const line = document.createElement('li');
        if (entry.directory) {
          line.textContent = '▸ ' + String(entry.name || '').slice(0, 120);
        } else {
          const open = document.createElement('button');
          open.type = 'button';
          open.className = 'hyagent-host-file';
          open.textContent = '· ' + String(entry.name || '').slice(0, 120);
          open.title = '在 Code-OSS 原生编辑器中打开（本原型不写入文件）';
          open.disabled = !snapshotId;
          open.addEventListener('click', function () {
            if (!snapshotId) return;
            openGeneration += 1;
            pendingOpenId = openGeneration;
            openFeedback.textContent = '正在交给原生编辑器打开…';
            api.postMessage({
              type: 'hyagent.prototype.workspace.open', snapshotId,
              folderIndex, entryIndex, openId: openGeneration
            });
          });
          line.append(open);
        }
        list.append(line);
      }
      group.append(list);
      if (folder.truncated) {
        const limit = document.createElement('small');
        limit.textContent = '只展示最多 40 项';
        group.append(limit);
      }
      data.append(group);
    }
    if (pendingGit) {
      applyGit(pendingGit);
      pendingGit = null;
    }
  });
})();
