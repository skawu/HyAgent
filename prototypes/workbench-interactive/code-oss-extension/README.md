# HyAgent 统一工作台 · Code-OSS / VS Code 原生编辑器只读接入候选

此目录是 [HyAgent 首个 Windows 测试版交付任务 #155](https://github.com/skawu/HyAgent/issues/155) 的一个独立**集成候选**。它在 Code-OSS / VS Code 主编辑区打开既有 HyAgent 工作台原型，能够读取当前用户已打开工作区的顶层文件名，并通过明确的用户点击将普通文件交给编辑器**原生标签页**打开。

**不能将此扩展候选认定为独立 Windows 桌面程序、WK-02 已验收、正式产品测试版或 GitHub Release**。网页其它目标、任务、费用、Agent、保存/恢复行为仍是演示数据。

## 主要用户操作

1. 在扩展开发宿主中执行命令 `HyAgent: 打开交互原型（候选）`。
2. 展开右下角 `本机工程（只读）`，查看当前 Code-OSS / VS Code 已打开工程的前 40 个顶层普通文件或目录（最多 8 个工作区）。
3. 单击蓝色文件名，**只有经过宿主重新验证后**才在原生编辑器中打开。目录不可点开，隐藏名称与符号链接不展示。
4. 文件的实际读取、编辑、撤销和保存由 Code-OSS 原生编辑器承担；HyAgent 扩展不会复制文件字节到 Webview，也不会独立写入工作区。
5. 切换工作区或目录有变化时选择“重新读取”。旧快照、伪造路径、非法索引、符号链接和已消失文件均被拒绝。
6. 原生编辑器状态反馈仅包含活动文件名、所属工程、未保存标记与缓冲修订；磁盘修订及写入权限均标记为未核验。

## 安全和权威边界

- Webview 不能调用文件系统 API；只发送 `workspace.read`、`workspace.open` 和 `editor.read` 三类受限消息。`open` 仅携带**本次快照随机标识和数字索引**，不接受 Webview 传入的路径和 URI。
- 宿主以当前编辑器的 `workspaceFolders` 为权威，重新核对工作区身份、目录项及 `stat` 文件类型，防止目录项换位、已删除文件与路径注入。符号链接不展示/不打开；快照有效期最多 2 分钟。
- Host 调用 `vscode.window.showTextDocument` 只是用户明确点击后的原生打开操作。用户后续**手动编辑、保存**属于 Code-OSS 原生行为，不是 HyAgent 自动执行/写入授权。
- Webview CSP 使用随机 nonce；`connect-src 'none'`，不加载外部网络资源，也不允许任意 `localResourceRoots`。
- 目录读取错误与文件打开错误只显示固定安全提示，不传递本机绝对路径或内部栈信息。
- 仍没有连接真实 WK-03、Agent 实例或授权/费用/验收机制；任何自动副作用均禁用。

## 本地开发验证

从 `code-oss-extension/` 运行：

```bash
npm test
python test/webview_smoke.py
python tools/build_stage.py /tmp/hyagent-codeoss-dev-stage.zip
```

- `npm test` 运行 Node Mock 宿主的 15 项测试，覆盖真实文件选择的安全拒绝分支；**不是实际 Code-OSS Extension Host 测试**。
- `test/webview_smoke.py` 用真实 Chromium DOM 点击验证 Webview CSP、快照/打开回执和刷新后的旧结果拒绝；Code-OSS API 为注入模拟，**不是 Windows 或 Code-OSS 安装测试**。
- `tools/build_stage.py` 产生源码阶段包（ZIP）；这不是 `.vsix`、独立桌面应用或正式发行包。

扩展开发宿主需要用 `media/` 目录收纳相邻原型的 `index.html`、`local-state.js` 及本目录 `bridge.js`，同时复制 `package.json` 和 `extension.js`。当前环境没有安装 Code-OSS / VS Code 桌面宿主，真实扩展激活与 Windows x64 机器验证仍未完成。

## 设计来源和发布门禁

设计依据为可读取的《HyAgent 完整原型设计大纲》评审稿 V1、《HyAgent 产品原型与交互设计说明书》历史整改资料及已批准的产品设计原则；正式 V22 原件仍待独立核验。保留独立分支/PR；不合并、不宣称 G5 已解锁，不用私有仓库 GitHub Actions CI。

## 离线 VSIX 格式候选与可复现验证（2026-11-25）

从 GitHub 仓库克隆后，可直接在本目录运行：

    python3 tools/build_vsix.py --source . --output hyagent-workbench-prototype-0.0.2.vsix
    python3 test/test_build_vsix.py
    node --test test/*.test.cjs

打包器自动将上级原型目录的 `index.html`、`local-state.js` 与本目录的
`bridge.js` 装配为扩展运行时的 `media/`，无需手工复制或保存第二份原型。
它也接受已整理好的阶段包 `media/` 目录；若仓库原始资源与阶段资源同时存在、
却有任何字节冲突，将拒绝打包。

测试会核对 VSIX 的入口清单、ZIP 完整性、严格文件白名单、重复构建哈希，
以及故意删除、污染和篡改资源时的失败路径。此产物是**扩展格式候选**，
不含 Code-OSS 桌面主程序，不能独立作为 Windows 安装包。
本执行环境没有 Code-OSS/VS Code 真正的 Extension Host，也没有 Rust/Cargo，
因此安装、真实工作区 E2E、Rust 核心及正式 Release 均仍为 **NOT_RUN**。
私有仓库不使用 GitHub Actions CI。
