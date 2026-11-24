# Code-OSS / VS Code 只读集成候选

这是对既有 HyAgent HTML 原型的受限集成验证，不是完整桌面程序，不是 WK-02 的已授权产品实施。

## 已实现

- 使用 `HyAgent: 打开交互原型（候选）` 命令在 Code-OSS / VS Code 的主编辑区域打开已有统一工作台原型（无新的平行设计系统）。
- Webview 使用随机 CSP nonce，禁止网络连接和外部资源，禁用 webview 任意文件资源读取。
- 提供“本机工程（只读）”浮层，通过 VS Code Workspace API 读取当前已打开工作区的**顶层可见文件/目录名称**。默认不展开或读取文件内容，隐藏以 `.` 开头的名称。
- 真实工程工作区身份与界面原有演示项目**明确分离**；编辑器原有“保存”仍是模拟存储，不会写入真实工程目录。
- Host 仅接受 `hyagent.prototype.workspace.read` 消息，不接受路径、命令、Agent、费用或授权输入，拒绝无效/重复请求。

## 构建／测试

`node --check extension.js`、`node --check bridge.js`，`node --test test/*.test.cjs`。

VS Code 扩展需把本目录 `extension.js`、`package.json`，以及从相邻原型复制的 `index.html`、`local-state.js` 与 `bridge.js` 打包到 `media/`。实际 Code-OSS/VS Code host 未在本容器安装，因此没有完成 VSIX 安装、激活、Webview 持久化或 Windows 实机验证。

## 明确限制

不读取文件内容，不执行编辑器命令，不调用代理、模型或远程平台；不建立项目权限，不允许外部写入；此候选不能作为第一款已验收的独立 Windows HyAgent 安装版或正式 Release。构建 VSIX 时应使用 `@vscode/vsce` 的受控版本并验证安装运行，而不是未经核验的手工 ZIP 直接发布。
