/* HyAgent offline prototype local state; no external fetch, credentials or engineering access. */
(function () {
  'use strict';
  const KEY = 'hyagent.offline.prototype.state.v1';
  const SCHEMA = 'hyagent.offline.prototype.local-state.v1';
  const MAX_BYTES = 1048576;
  let observedRaw = null;
  let blocked = false;
  let problem = '';
  let pendingImport = null;

  const own = (obj, key) => Object.prototype.hasOwnProperty.call(obj, key);
  const obj = value => value && typeof value === 'object' && !Array.isArray(value) ? value : {};
  const byteLength = value => new TextEncoder().encode(value).length;
  const validProject = key => own(projects, key);
  const knownFile = (project, name) => validProject(project) && own(projects[project].files, name);

  function validate(raw) {
    if (typeof raw !== 'string' || byteLength(raw) > MAX_BYTES) throw new Error('文件过大或格式不正确');
    const parsed = JSON.parse(raw);
    if (!parsed || parsed.schema !== SCHEMA || !obj(parsed.data)) throw new Error('不支持的数据版本');
    const data = parsed.data;
    const clean = {project: validProject(data.project) ? data.project : 'hyagent',
      saved: {}, drafts: {}, goalNotes: {}, layout: {}};
    for (const project of Object.keys(projects)) {
      for (const kind of ['saved', 'drafts']) {
        const source = obj(obj(data[kind])[project]);
        const target = Object.create(null);
        for (const file of Object.keys(projects[project].files)) {
          if (own(source, file) && typeof source[file] === 'string' && source[file].length <= 120000) {
            target[file] = source[file];
          }
        }
        clean[kind][project] = target;
      }
      const note = obj(data.goalNotes)[project];
      if (typeof note === 'string') clean.goalNotes[project] = note.slice(0, 6000);
    }
    for (const key of ['left','right','bottom']) {
      if (typeof obj(data.layout)[key] === 'boolean') clean.layout[key] = data.layout[key];
    }
    return clean;
  }

  function snapshot() {
    const data = { project: UI.project, saved: {}, drafts: {}, goalNotes: {},
      layout: {left: UI.left, right: UI.right, bottom: UI.bottom} };
    for (const project of Object.keys(projects)) {
      for (const kind of ['saved', 'drafts']) {
        const target = Object.create(null);
        for (const file of Object.keys(projects[project].files)) {
          const value = obj(obj(UI[kind])[project])[file];
          if (typeof value === 'string') target[file] = value;
        }
        data[kind][project] = target;
      }
      if (typeof UI.goalNotes[project] === 'string') data.goalNotes[project] = UI.goalNotes[project];
    }
    return {schema:SCHEMA, kind:'LOCAL_DEMO_DATA_ONLY', savedAt:new Date().toISOString(), data};
  }

  function setProblem(text, doBlock) {
    problem = text;
    if (doBlock) blocked = true;
    updateIndicator();
  }

  function restore(raw) {
    const clean = validate(raw);
    UI.project = clean.project;
    UI.file = Object.keys(projects[UI.project].files)[0];
    UI.saved = clean.saved;
    UI.drafts = clean.drafts;
    UI.goalNotes = clean.goalNotes;
    UI.dirty = {};
    for (const project of Object.keys(projects)) {
      UI.dirty[project] = {};
      for (const file of Object.keys(projects[project].files)) {
        const draft = clean.drafts[project][file];
        const saved = clean.saved[project][file] ?? projects[project].files[file];
        UI.dirty[project][file] = typeof draft === 'string' && draft !== saved;
      }
    }
    UI.left = clean.layout.left ?? true;
    UI.right = clean.layout.right ?? true;
    UI.bottom = clean.layout.bottom ?? false;
    UI.externalChanged = {}; // Never infer live disk authority from a local demo snapshot.
  }

  function persist() {
    if (blocked) return false;
    try {
      const currentlyStored = localStorage.getItem(KEY);
      if (currentlyStored !== observedRaw) {
        setProblem('另一个窗口或外部操作更改了本机数据：本窗口已停止保存。请先导出，再重新打开。', true);
        return false;
      }
      const raw = JSON.stringify(snapshot());
      if (byteLength(raw) > MAX_BYTES) {
        setProblem('演示数据已超过 1 MiB 上限，请导出后整理。', true);
        return false;
      }
      localStorage.setItem(KEY, raw);
      observedRaw = raw;
      problem = '';
      updateIndicator();
      return true;
    } catch (error) {
      setProblem('本机浏览器存储不可用，刷新后可能丢失草稿。请立即导出。', true);
      return false;
    }
  }

  function updateIndicator() {
    const button = document.querySelector('#local-state');
    if (!button) return;
    button.textContent = blocked ? '本地保存受阻' : '本机演示数据';
    button.title = problem || '演示数据仅保存在此浏览器中，非真实工程文件；可导出 JSON。';
    button.style.borderColor = blocked ? '#de8e8e' : '';
    button.style.color = blocked ? '#b23c3c' : '';
  }

  function download(name, text) {
    const blob = new Blob([text], {type:'application/json;charset=utf-8'});
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = name;
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1500);
  }

  function localPanel() {
    const state = blocked ? `<div class="modal-warning" role="alert">${esc(problem)}</div>` :
      '<div class="modal-warning">当前演示草稿保存在此浏览器的本机存储中。这里没有真实项目文件、Agent 权限、模型凭据或工程验收结果。不要输入敏感资料。</div>';
    modal('本机演示数据', '可在试用前导出备份，恢复时只导入本原型的演示数据。',
      state + '<p style="line-height:1.8;color:#728198">更换电脑、浏览器或移动原型文件后，原有数据未必自动跟随。导出 JSON 仅包含演示草稿、编辑缓冲与界面布局，不包含真实工程授权。</p>',
      [{id:'close',label:'返回工作台'}, {id:'export-demo',label:'导出演示数据'},
       {id:'import-demo',label:'导入备份',cls:'soft'}, {id:'clear-demo',label:'清空本机数据',cls:'danger'}]);
  }

  function importPicker() {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.json,application/json';
    input.style.display = 'none';
    input.onchange = async () => {
      try {
        const file = input.files?.[0];
        if (!file) return;
        if (file.size > MAX_BYTES) throw new Error('备份文件超过 1 MiB 限额');
        const raw = await file.text();
        validate(raw); // Imports can never inject permission or platform state.
        pendingImport = raw;
        modal('确认恢复演示数据', '即将替换当前浏览器内的演示草稿与编辑缓冲。',
          '<div class="modal-warning">这不是恢复真实工程权限或外部执行状态。请先导出当前草稿备份，再执行替换。</div>',
          [{id:'close',label:'取消'},{id:'confirm-import-demo',label:'确认替换',cls:'primary'}]);
      } catch (error) {
        pendingImport = null;
        openInfo('导入失败','没有修改当前数据。', String(error.message || error));
      } finally {input.remove();}
    };
    document.body.append(input);
    input.click();
  }

  const savedRender = render;
  render = function () { const result = savedRender.apply(this, arguments); updateIndicator(); return result; };
  const savedSaveFile = saveFile;
  saveFile = function () {
    if (blocked) { localPanel(); return; }
    savedSaveFile.apply(this, arguments);
    persist();
  };
  const savedModalAction = modalAction;
  modalAction = function (action) {
    if (action === 'export-demo') {
      try {
        // Export the current in-memory buffers, including edits made after a cross-window conflict.
        const raw = JSON.stringify(snapshot());
        download('HyAgent-Prototype-Local-Data.json', raw);
        toast('已发起本机演示数据下载；不会发送到外部服务。');
      } catch (error) { openInfo('导出失败','数据没有被发送。',String(error.message||error)); }
      return;
    }
    if (action === 'import-demo') { importPicker(); return; }
    if (action === 'confirm-import-demo') {
      if (!pendingImport) {openInfo('导入取消','没有待导入数据。','请重新选择备份文件。');return;}
      try {
        const clean = validate(pendingImport);
        const raw = JSON.stringify({schema:SCHEMA,kind:'LOCAL_DEMO_DATA_ONLY',
          savedAt:new Date().toISOString(),data:clean});
        localStorage.setItem(KEY,raw);
        observedRaw = raw;
        blocked = false;
        problem = '';
        pendingImport = null;
        restore(raw);
        closeModal(); render();
        toast('已恢复本机演示草稿，不代表恢复任何真实工程权限。');
      } catch (error) {openInfo('导入失败','原有草稿仍在。',String(error.message||error));}
      return;
    }
    if (action === 'clear-demo') {
      modal('确认清空本机演示数据','此动作不可撤销；请先导出备份。',
        '<div class="modal-warning">将删除当前浏览器保存的全部演示草稿、缓冲和项目导航位置，不会删除真实工程文件。</div>',
        [{id:'close',label:'取消'},{id:'confirm-clear-demo',label:'确认清空',cls:'danger'}]);
      return;
    }
    if (action === 'confirm-clear-demo') {
      try {
        localStorage.removeItem(KEY);
        observedRaw = null; blocked = false; problem = '';
        UI.project = 'hyagent'; UI.file = Object.keys(projects.hyagent.files)[0];
        UI.saved={};UI.drafts={};UI.goalNotes={};UI.dirty={};UI.externalChanged={};
        UI.domain='work'; UI.view='home'; UI.left=true;UI.right=true;UI.bottom=false;UI.focus=false;UI.selectedTask=null;
        closeModal(); render();
        toast('本机演示数据已清空；真实工程文件没有变化。');
      } catch(error) { openInfo('清空失败','浏览器禁止访问本机存储。',String(error.message||error)); }
      return;
    }
    savedModalAction.apply(this, arguments);
    if (action === 'save-goal' || action === 'force-project' || action.startsWith('project-')) persist();
  };

  document.addEventListener('input', event => {
    if (event.target?.id === 'code-editor') persist();
  });
  document.addEventListener('click', event => {
    if (event.target?.closest('#local-state')) {localPanel(); return;}
    // Record layout and file context after existing click handlers have run.
    if (event.target?.closest('#focus,#show-right,#hide-right,#hide-left,#toggle-left,#toggle-bottom')) {
      setTimeout(persist, 0);
    }
  });
  window.addEventListener('storage', event => {
    if (event.key === KEY && event.newValue !== observedRaw) {
      setProblem('另一个窗口更新了本机演示数据。本窗口禁止覆盖，请导出草稿后再重新打开。', true);
    }
  });

  try {
    observedRaw = localStorage.getItem(KEY);
    if (observedRaw !== null) restore(observedRaw);
  } catch (error) { setProblem('本机数据不可读取或格式不受支持，已停止覆盖。请导出数据或清空后重试。',true); }
  render();
  window.hyagentPrototypeState = {schema:SCHEMA, isBlocked:()=>blocked, hasProblem:()=>Boolean(problem)};
})();
