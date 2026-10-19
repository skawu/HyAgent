# HyAgent Desktop 安装、运行进程与资源预算 V1

> 状态：CURRENT TECHNOLOGY / IMPLEMENTATION CONSTRAINT
> 来源 Evidence：`HRE-20260928-014`、`HRE-20260928-015`
> 适用：Technology Selection V2 / TP-02 / #91 / MVS-01

## 1. 目标

HyAgent Desktop 必须是普通用户可理解、可安装、可运行、可卸载的专业桌面产品，而不是需要用户手工部署一组服务、数据库、容器和 Agent 进程的开发实验环境。

稳定原则：

> **安装时像一个桌面产品，运行时核心常驻进程保持最小，重能力按需启动；Agent 数量不能直接等价为常驻进程数量。**

同时明确模型边界：

> **模型推理 Runtime 属于模型 Provider / API 基础设施，不属于 HyAgent Core。HyAgent 负责接入模型 API、能力识别、资格评估与调用治理，不负责默认安装、拉起或管理本地大模型推理 Runtime。**

模型 API 可以位于公网、企业内网、局域网或 `localhost`；部署位置不改变这一责任边界。

## 2. 安装模型

默认单机安装包应同时携带并管理：

- HyAgent Desktop（Qt/C++）；
- `hyagentd` 本地运行时（Go）；
- Qt Runtime；
- 必需的 schema/migration 资源；
- 可选 IDE Companion 的安装入口。

用户不应为了运行单机 HyAgent 被要求另行安装：

- Go Runtime；
- PostgreSQL；
- Redis；
- Kafka；
- Docker / Kubernetes；
- Team Server。

HyAgent 安装包默认不捆绑任何本地大模型推理 Runtime。若用户已经自行部署 Ollama、vLLM、llama.cpp server、企业模型网关或其他本地/私有模型服务，HyAgent 只通过其 API / Provider Adapter 接入。

SQLite 为嵌入式库，不形成独立数据库服务进程。

Windows / Linux / macOS 的具体安装载体由 Phase 0 Packaging PoC 确定，但共同约束是：单包安装、版本协同、自动升级/回滚可验证，Workspace facts 与程序安装目录分离，卸载应用不得删除用户 Workspace facts。

## 3. 默认进程拓扑

### 3.1 核心常驻

正常交互态原则上只有两个 HyAgent 自有核心进程：

```text
HyAgent Desktop (Qt UI)
        │
        └── hyagentd (Go Runtime)
```

- Qt Desktop：只负责 Human-facing 产品工作台与本地交互；
- `hyagentd`：负责事实、Goal/ADS、模型接入与路由、MCP、工具调度、Evidence 等本地运行时职责。

### 3.2 不单独形成常驻进程

以下能力默认不得“一能力一个常驻进程”：

- SQLite；
- OpenAI / Anthropic / Gemini / Local Provider Adapter；
- Capability Router；
- 普通 Goal / Owner / Executor 状态对象；
- 大多数策略与 Authority 判断。

它们优先在 `hyagentd` 进程内实现。

### 3.3 按需进程

只有真实使用时才允许由 HyAgent 启动或管理：

- MCP Server；
- build / test / compiler；
- browser automation；
- terminal / shell command；
- 特定 Agent Framework worker；
- 外部 IDE（VS Code / Cursor / JetBrains 等）。

按需进程必须具有：

- 生命周期 Owner；
- idle timeout / reuse policy；
- 并发上限；
- CPU / 内存可观测性；
- cancel / cleanup；
- orphan process detection。

不得因为同时存在多个 Owner/Executor 对象就机械地产生同数量 OS 进程。

外部模型 Provider Runtime 不属于上述 HyAgent 子进程生命周期。即使模型 API 位于 `localhost`，HyAgent 默认也只把它视为一个 Provider endpoint；除非未来出现新的明确产品要求，否则 HyAgent 不负责启动、停止、升级或资源治理该推理服务。

## 4. 生命周期

### 启动

1. 用户启动 HyAgent Desktop；
2. Desktop 检查兼容版本 `hyagentd`；
3. 若不存在则由 Desktop 启动；若已有活动实例则安全重连；
4. Desktop 与 Runtime 完成版本、Workspace、Authority 握手；
5. 进入可用产品界面。

模型 Provider 的可用性在模型配置/调用时独立检测，不作为 HyAgent Desktop 自身启动的本地服务依赖。

### 关闭 UI

- 无活动执行：`hyagentd` 应在受控宽限期后退出，不长期静默驻留；
- 有活动执行：必须明确向用户显示“后台继续执行”状态，并允许停止；
- 默认不因安装 HyAgent 就永久开机自启动后台服务；自动启动属于可选用户设置。

### 崩溃

- UI 崩溃不得导致 Goal / facts 丢失；
- Runtime 崩溃后 UI 应可重新连接新实例并恢复事实；
- 工具子进程必须有 orphan cleanup / recovery 策略。

## 5. 资源治理

HyAgent 必须有统一 Resource Governor，而不是让 Agent、MCP 和 Tool 自由竞争宿主机资源。

至少管理 HyAgent 自己能够控制的资源：

- 同时 active Executor 数；
- 同时模型 API 请求数；
- MCP Server 数及 idle 回收；
- browser 实例数；
- build/test 子进程并发；
- CPU / RAM / disk pressure；
- 用户前台交互优先级；
- 电池模式 / 笔记本低功耗模式；
- 项目级和全局级并发上限。

HyAgent 可以基于宿主机压力降低自身模型请求并发或任务并发，但不对外部模型 Provider Runtime 的内部 GPU/CPU/显存调度负责。

资源紧张时优先采取排队、降并发、暂停后台低优先级工作，而不是让桌面 UI 卡死。

## 6. 初始资源预算（Phase 0 目标，不是当前实测结论）

以下数值作为第一轮工程预算，必须由 #91 / MVS 实测校正。2026-10-10 Human `HRE-20261010-002` 明确要求 **业务功能正常可用优先、性能从开发开始持续治理**；已接受客户端技术是 Vue 3 / Wails v2 + 分离的 Go `hyagentd`（`HYDEC-20261010-002`），旧 Qt 框架不再是本次基线。功能缺失、数据/授权不正确或跳过验收不能换来虚假性能 PASS。

### 基准宿主机

- 4 核 CPU；
- 8 GB RAM；
- SSD；
- HyAgent Core 不要求独立 GPU；
- Windows 作为首轮正式测量平台。

这里的配置只衡量 HyAgent Core。模型推理服务、IDE、编译器、浏览器测试以及项目 Toolchain 若部署在同一宿主机，其额外资源需求应单独统计，不能混入 HyAgent Core 最低配置。

### 暂定预算

- 空闲态 HyAgent 自有核心：平均 CPU < 1%；
- Wails v2 Go 工作台宿主 + **其 WebView2 相关全部子进程** + 独立 `hyagentd` 空闲总驻留内存：目标 <= 512 MB；要同时记录进程树、Working Set、Private Bytes 和共享页重复计数的处理方式，不能只统计两份 Go 可执行文件；
- 无执行、关闭 UI 后：不保留无意义常驻 Runtime；
- 首次启动到可交互：目标 <= 3 秒（基准机，冷启动）；
- 安装体积：目标控制在桌面专业应用合理范围，Phase 0 必须记录实际值并说明主要构成；
- 正常 Agent 编排时，HyAgent 自有 Runtime 的资源必须与外部 build/test/browser/IDE/Model Provider 分开统计；
- HyAgent Core 不承担模型推理，因此自身不以 GPU / NPU 作为最低硬件要求。

若上述目标明显无法达到，必须触发 Desktop/runtime 架构或实现复评，而不是简单提高“最低配置”。

## 7. 宿主机配置原则

最终产品应区分：

1. **HyAgent 核心最低配置**：运行产品工作台、模型 API 接入、基本 Git/MCP/Agent 调度；
2. **推荐开发配置**：同时运行 IDE、编译、测试、多 Agent；
3. **项目 Toolchain 配置**：例如大型 C++、Android、容器集群、浏览器矩阵测试等。

模型推理服务的硬件配置属于其 Provider/Runtime 自身要求。如果用户选择把模型 Provider Runtime 部署在同一台宿主机，应由该 Provider 单独说明资源要求，不应反向定义 HyAgent 核心最低配置。

## 8. #91 / TP-02 新增 PASS 条件

除现有 IPC / Packaging 条件外，必须提供：

- 真实安装包或接近真实安装包的 PoC；
- 进程树截图/采样记录；
- 空闲 5 分钟 CPU / RAM（包含 Wails/WebView2 完整归属进程树，分别测量 Working Set / Private Bytes）；
- 冷启动至可交互时间（记录多次试验及冷/热 WebView2 情况，真实用户操作可用而非空壳显示）；
- 8 小时有代表性使用（Product/Goal/Agent/日志/切换/恢复）的内存时间序列、泄漏趋势和进程回收；
- UI 关闭且无任务时 Runtime 生命周期；
- 并发 1 / 2 / 4 Executor 的资源曲线；
- MCP Server idle 回收；
- browser/build/test 资源与 HyAgent core 分项统计；
- Model Provider Runtime 与 HyAgent Core 的资源统计边界验证；
- 8GB RAM 基准机可用性；
- HyAgent Core 无 GPU 环境完整运行；
- 资源压力下 UI 响应性与后台降并发行为；
- **业务+性能联合证明**：真实 Product/Goal/Agent/Attention/Evidence/Delivery 操作、权限拒绝/工作区隔离、关窗后台任务与 IPC 恢复均可用；同时显示性能数据，不得删功能、停监测、隐藏子进程或转嫁给外部 Provider 来达标。

实际性能超标应归类为 `PERF_REWORK`、归因、优化并复测；若业务功能失败，则独立为 FUNCTIONAL_FAIL，绝不得凭低资源占用判 PASS。

## 9. 重新选型触发条件

以下任一情况可触发 Technology REWORK：

- 核心进程长期高 CPU；
- 空闲内存明显超过预算且无法解释；
- 双进程 IPC/packaging 带来不可接受复杂度；
- MCP/Agent 模式造成无法控制的进程爆炸；
- 8GB 基准机无法维持基本交互；
- 必须把 Docker、数据库服务或模型推理 Runtime 变成 HyAgent 默认内置依赖才能工作；
- 用户真实使用证明宿主机负担明显影响采用率。
