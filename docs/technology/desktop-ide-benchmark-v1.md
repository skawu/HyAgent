# HyAgent Desktop / IDE 外部基准 V1

> 状态：ACTIVE TECHNOLOGY ANALYSIS
> 目的：回答 HyAgent Desktop 应采用何种工作台形态，以及怎样最大化复用既有 IDE / 编辑器生态而不把 HyAgent 变成“另一个 IDE”。

## 1. 核心问题

HyAgent 的 Human-facing 中心已经由 Product / Goal / Progress / Decision / Delivery 定义，而不是代码编辑器。因此 Desktop 选型必须同时满足：

1. Product-centered，而不是 Editor-centered；
2. 能深度访问本地 Workspace、Git、Build/Test、设备和凭据；
3. Windows / Linux / macOS；
4. 不重造语言服务、调试器、完整编辑器生态；
5. 可与用户已有 VS Code / Cursor / JetBrains 等开发环境共存；
6. 长期维护和安全更新成本可控。

## 2. 候选

### A. VS Code Extension

优势：
- 最大程度复用 VS Code 编辑、Terminal、Git、LSP/DAP、Extension 生态；
- 实现速度快；
- 用户开发习惯迁移成本低。

局限：
- Human-facing Product Workspace 被限制在 VS Code Workbench extension points / Webview / View Container 中；
- HyAgent 会天然被理解为“IDE 插件”，而不是独立软件工程工作台；
- 非代码角色、团队看板、产品验收、长期 Goal、跨产品工作区并不天然适合放进编辑器信息架构；
- Desktop 生命周期受宿主 IDE 约束。

结论：**ADAPT / Companion**。适合做 HyAgent IDE Bridge，不适合作为唯一正式 Desktop。

### B. Code - OSS Fork

外部证据：Cursor 明确基于 VS Code codebase，并复用大量 VS Code 使用习惯和扩展生态；当前扩展分发也需要处理 Open VSX、供应链扫描、企业 allowlist 等现实问题。

优势：
- 最大化现成 IDE / editor 体验；
- 可深度修改 Workbench；
- 可继承大量语言与调试生态。

代价：
- 必须持续跟随 Code - OSS 大型上游；
- 产品安全、扩展市场、供应链、更新通道都成为长期平台责任；
- Microsoft Visual Studio Marketplace / Microsoft 特定扩展并不等同于 Code - OSS 可自由再分发能力；
- Product-centered UX 很容易被 Editor-centered 结构反向塑形。

结论：**当前 RETIRE 作为 V1 主方向，保留战略备选。** 除非后续真实使用证明“用户绝大部分时间都必须在 HyAgent 内完成代码编辑/调试，独立 Product Workbench + 外部 IDE Bridge 造成不可接受割裂”，否则不承担 fork 成本。

### C. Electron 自定义 Workbench

优势：
- Web 前端生态成熟；
- 多平台桌面应用经验丰富；
- 与 Vue/TypeScript 团队 Web 技术共享较多。

局限：
- 仍然需要自己构建 Product Workbench；
- 不会自动得到 VS Code 的 IDE 能力；
- Chromium + Node 安全模型要求持续紧跟 Electron/Chromium，官方明确建议保持最新稳定版本；
- 本地高权限能力需严格 IPC / sandbox / context isolation。

结论：**不作为首选。** 它减少 UI 技术成本，但没有解决“不要重造 IDE”的核心问题。

### D. Tauri 2 自定义 Workbench

优势：
- Web UI + native shell；
- 体积和资源通常低于 Electron；
- 官方支持 sidecar，可承载独立本地 runtime。

局限：
- 引入 Rust + Web 前端 + 本地 runtime 多语言组合；
- 仍然没有直接继承 IDE 生态；
- 核心收益主要是 shell/资源模型，而不是 HyAgent 产品能力。

结论：**备选，不作为 V1 首选。** 若 Qt license/维护或跨平台包装 PoC 不满足要求，再进入复评。

### E. Qt Native Product Workbench

优势：
- 适合专业多窗口、多显示器、本地文件、系统托盘、原生集成和长期桌面运行；
- Qt 6.8 是当前长期支持线，官方维护至 2029；
- Product Workspace 可以完全按 Product / Goal / Decision / Delivery 设计，不被编辑器宿主约束；
- 与公司已有 Qt 工程能力相容，但这只是经济因素，不是唯一选型理由。

局限：
- 不继承 VS Code 的编辑器生态；
- 若试图自己实现完整 Code Editor / LSP UI / Debugger UI，会迅速重复造轮子；
- Commercial LTS patch / license 需要明确。

结论：**PREFERRED**，但附加硬边界：Qt Desktop 是 Product Workbench，不是从零重写 IDE。

## 3. V2 推荐形态

```text
HyAgent Desktop（Qt Product Workbench）
├─ Product / Goal / Progress / Decision / Delivery
├─ Requirement / Architecture / Technology views
├─ Engineering summary / diff / evidence / terminal projection
└─ IDE Bridge
    ├─ VS Code / Cursor extension（首个 companion）
    ├─ open file / location / diff / task
    ├─ HyAgent MCP server
    ├─ LSP / DAP adapters where useful
    └─ future JetBrains bridge

Existing IDE / Editor
├─ source editing
├─ language intelligence
├─ debugger
└─ specialized ecosystem
```

稳定原则：

> **HyAgent 自研产品工作台，复用专业开发工具。**

## 4. 明确不自研

V1 不自研：
- 通用 language server；
- 通用 debugger；
- 完整 IDE extension marketplace；
- 完整 Git implementation；
- 通用终端 emulator 内核；
- 一套 VS Code 级代码编辑器生态。

## 5. 需要 PoC 的问题

1. Qt Workbench ↔ VS Code/Cursor companion 的跳转、Context、Diff、Goal linkage 是否足够顺滑；
2. Qt 内轻量 code/diff viewer 是否足够满足 Review，而无需完整 editor；
3. LSP/DAP 是否只在 Engineering drilldown 使用，而不是重造 IDE；
4. Qt license / LTS patch 策略；
5. Windows/Linux/macOS 双进程与 companion packaging。

## 6. 外部参考

- VS Code Extension API: https://code.visualstudio.com/api/
- VS Code FAQ / Code - OSS: https://code.visualstudio.com/docs/supporting/faq
- Cursor VS Code migration: https://docs.cursor.com/get-started/migrate-from-vs-code
- Cursor Extensions: https://prod.cursor.com/help/customization/extensions
- Electron Process / Security: https://www.electronjs.org/docs/latest/tutorial/process-model , https://www.electronjs.org/docs/latest/tutorial/security
- Tauri Sidecar: https://v2.tauri.app/reference/javascript/shell/
- Qt Desktop Integration: https://doc.qt.io/qt-6.8/desktop-integration.html
- DAP: https://microsoft.github.io/debug-adapter-protocol/
