/* HyAgent Code-OSS webview candidate: readonly workspace names, no file contents or writes. */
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
  heading.textContent = '真实工作区 · 仅目录信息';
  const disclaimer = document.createElement('p');
  disclaimer.textContent = '以下信息由当前编辑器提供；页面其他文件和任务仍为演示数据，未获得真实工程执行权限。';
  const refresh = document.createElement('button');
  refresh.type = 'button';
  refresh.id = 'hyagent-host-refresh';
  refresh.textContent = '重新读取';
  const data = document.createElement('div');
  data.id = 'hyagent-host-data';
  data.setAttribute('aria-live', 'polite');
  data.textContent = '尚未读取';
  content.append(heading, disclaimer, refresh, data);
  root.append(toggle, content);
  document.body.append(root);
  let generation = 0;
  function request() {
    generation += 1;
    data.textContent = '正在读取已打开的工作区…';
    api.postMessage({type: 'hyagent.prototype.workspace.read', requestId: generation});
  }
  toggle.addEventListener('click', function () {
    const opened = content.hidden;
    content.hidden = !opened;
    toggle.setAttribute('aria-expanded', String(opened));
    if (opened) request();
  });
  refresh.addEventListener('click', request);
  window.addEventListener('message', function (event) {
    const message = event.data;
    if (!message || message.type !== 'hyagent.prototype.workspace.snapshot' || message.requestId !== generation) return;
    data.replaceChildren();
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
    for (const folder of folders) {
      const group = document.createElement('section');
      const title = document.createElement('strong');
      title.textContent = String(folder.name || '未命名工作区');
      group.append(title);
      const entries = Array.isArray(folder.entries) ? folder.entries.slice(0, 40) : [];
      const list = document.createElement('ul');
      for (const entry of entries) {
        const line = document.createElement('li');
        line.textContent = (entry.directory ? '▸ ' : '· ') + String(entry.name || '').slice(0, 120);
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
  });
})();
