# HyAgent 独立 Windows 桌面发行构建（受控候选）

本目录服务于 [首个 Windows Release 交付门 #155](https://github.com/skawu/HyAgent/issues/155)。**交付形态是安装 Windows 程序 `HyAgent.exe` 的 Inno Setup 安装器**，不是 `.vsix` 或要求用户自行安装 Code-OSS、VS Code、浏览器插件。界面采用现有 Code-OSS 工作台能力并内置当前 HyAgent 原型界面。它是工作台集成候选，仍非可发行的完整产品。

## 架构和源码关系

- 原生宿主：上游 MIT 许可的 `microsoft/vscode`（Code-OSS），固定提交见 `desktop-config.json`；不使用 Microsoft 私有 VS Code 安装包。
- 发行身份：HyAgent 独立应用名、注册表 AppId、数据目录、互斥标识和 URI Scheme。覆盖上游 Inno 安装器的 Microsoft 发布商及更新 URL 文本，避免冒充官方产品。保留 Code-OSS 授权与第三方告知。
- 工作台实现：把本项目已有原型与 Code-OSS 适配逻辑作为**产品内置模块**放入 Code-OSS `extensions/hyagent-workbench`。`boot.js` 使用 `onStartupFinished` 自动打开工作台；**用户无需下载或安装扩展**。内置模块本身仍使用 Code-OSS 扩展 API，不得与完全原生 UI / 已冻结产品实现混淆。
- 工程核心：Rust WK-03 [PR #152](https://github.com/skawu/HyAgent/pull/152) 尚未完成机器验收，当前构建**不包含、也不伪造** Rust 事实库。未获授权的执行/费用/验收等仍禁用。

## 实际 Windows 构建（本机开发，不使用私有 CI）

要求：Windows 11 x64；本机 Git、Python 3.11+、官方 Code-OSS 所需 Node.js/pnpm/Visual Studio C++ 编译依赖与 Inno Setup 依赖可用。先在独立工作目录准备固定提交的 Code-OSS **干净 clone**；HyAgent 项目分支不被修改。

```powershell
pwsh -File .\desktop\codeoss\build_windows.ps1 `
  -CodeOssRoot C:\work\code-oss-source `
  -HyAgentRoot C:\work\HyAgent `
  -HyAgentCommit (git -C C:\work\HyAgent rev-parse HEAD) `
  -OutputDirectory C:\work\hyagent-build-output
```

过程：精确 `git HEAD` 与上游版本核对 → 完整原型来源与授权字段核验 → 在 Code-OSS checkout 中生成 HyAgent 发行覆盖及内置工作台 → `pnpm install --frozen-lockfile` → `pnpm run gulp vscode-win32-x64` → 检查真实 `HyAgent.exe`、品牌 `product.json` 与全部七项内置工作台资源（脚本及 HTML 字节一致、JSON 清单语义一致）→ `pnpm run gulp vscode-win32-x64-user-setup` → 只输出带 SHA256 的 `HyAgent-Windows-x64-Setup-UNTESTED.exe`，同时写明实际未完成的验收。

`prepare_codeoss.py` 只接受 **HEAD 精确匹配且完全干净**的 Code-OSS checkout，产品字段/上游 Inno 模板发生意外变化时拒绝继续；重复执行前必须重新准备干净 checkout，不会静默覆盖旧产品。生成的清单含四个 HyAgent 源文件及覆盖输出的 SHA256。构建入口还要求 HyAgent checkout 干净且 exact commit 匹配，不接受已有桌面构建输出或非空候选输出目录；只有实际包内七项工作台资源核对通过，才进入 Inno 安装器任务。该验证不代表 Electron 已启动或 Windows 实机通过。

## 测试与不可假冒的交付门禁

可在本地 Linux/Python 环境运行：`python3 -m unittest discover -s desktop/codeoss/tests -v`，针对干净源码、品牌隔离、目录冲突、输出完整性与异常拒绝做模拟检查。这些测试不证明 Code-OSS 上游真的可构建，也不生成 Windows 可运行 exe。

**Windows Release 必须另行通过：** 经验证的 Code-OSS 构建、Windows 实际安装/启动/重启/卸载、独立用户数据目录和文件冲突保护、已机器验收 Rust 工程核心、受控真实工程执行闭环与授权拒绝、独立验收与发布许可。任何缺项都保持 `NOT_RELEASE_READY`，禁止将候选 setup 上传 GitHub Releases。未实现的能力不以演示成功覆盖。

本目录不提供 CI、不构造伪造安装包，也不请求 Human 现在参与日常开发测试。

## 独立 Windows 实机安装冒烟（只限一次性测试虚拟机）

安装器构建成功后，开发测试环境执行 `smoke_windows.ps1`。该脚本**只允许一次性 Windows x64 虚拟机**（环境变量 `HYAGENT_EPHEMERAL_WINDOWS_VM=I_AM_A_DISPOSABLE_VM`），会以当前用户真实安装 Inno 安装器、检查 `HyAgent.exe` 与内置 HyAgent 工作台、实际启动程序、检测提前崩溃、执行卸载并保存机器证据。拒绝已存在的 HyAgent 安装及证据目录复用，避免破坏日常电脑上的真实工作。

即便该脚本全部通过，也只表示 **INSTALL_LAUNCH_UNINSTALL_PASS_PENDING_PRODUCT_E2E**，并不代表 Rust 核心、工程协作、撤权、文件冲突或产品验收通过；GitHub Release 仍保持阻断。

本地对源码使用 Node/Python 运行的 18 项自动化回归已通过，包含启动错误反馈、品牌隔离、无权覆盖拒绝和安装脚本静态安全门禁；这些**不是** Windows 实机执行结果。
