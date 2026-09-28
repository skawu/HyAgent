# HyAgent Technology Selection V1

> 状态：**TECHNOLOGY SELECTION CANDIDATE / PRE-TECHNOLOGY-GATE**  
> 上游 Product：`docs/product/hyagent-product-requirements-v3.md` + `docs/product/hyagent-product-design-v4.md`  
> 上游 Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`  
> 上游 Detailed Design：`docs/design/hyagent-detailed-design-v1.md`  
> Implementation WBS：HOLD

---

# 1. 选型目标

Technology Selection V1 不重新讨论产品对象、Authority、Goal 生命周期、Shared Truth 或 Acceptance 语义，只选择能够可靠承载这些既定契约的实现技术。

核心评价维度：

1. Desktop-first 与真实本地工程环境集成；
2. Windows / Linux / macOS 跨平台与长期维护；
3. 本地长任务、Agent/Tool 调度和 UI 生命周期解耦；
4. `.agents` local-first、事务一致性、全文检索与可恢复；
5. Team Shared Truth / Authority / offline reconnect / semantic conflict；
6. 未上传源码也能团队协作；
7. Development Capability / Model / Tool 可扩展但有可信边界；
8. 企业部署、审计、安全和长期运维成本；
9. 不引入没有真实价值的分布式基础设施；
10. 能够从单机自然演进到团队/企业，而不是两套重写。

---

# 2. 总体技术栈结论

```text
HyAgent Desktop UI
Qt 6.8 LTS + C++20 + Qt Quick/QML
        │
        │ local typed IPC
        ▼
HyAgent Local Runtime（hyagentd）
Go 1.27
        │
        ├─ SQLite + FTS5              local semantic repository
        ├─ content-addressed files    evidence / large payload
        ├─ Model adapters             provider-neutral
        ├─ MCP client                 external tool ecosystem
        ├─ system Git                 source/change isolation
        └─ execution worker           local tools / build / test / device
        │
        │ optional team semantic sync
        ▼
Team / Enterprise Server
Go 1.27 modular monolith
        │
        ├─ PostgreSQL 18
        ├─ optional S3-compatible object storage
        ├─ gRPC / Protobuf Desktop API
        ├─ HTTP/JSON + SSE Web API
        └─ OIDC identity integration
        │
        ▼
Web Collaboration UI
Vue 3 + TypeScript + Vite
Node.js 24 LTS build toolchain
```

V1 明确**不**把 Redis、Kafka、Kubernetes、ElasticSearch、独立向量数据库、通用 CRDT、微服务拆分作为基础依赖。

---

# 3. Desktop：Qt 6.8 LTS + C++20 + Qt Quick/QML

## 3.1 选择

HyAgent Desktop 采用：

- **Qt 6.8 LTS 系列**，生产使用时跟随当前可获得的受支持 6.8.x patch；
- **C++20**；
- **Qt Quick / QML** 作为主要 Human-facing UI；
- 必要的 OS / device / native integration 通过 C++ adapter；
- 核心产品语义不直接写进 QML，QML 只承担 presentation / interaction。

## 3.2 原因

HyAgent Desktop 需要长期承担：

- 多窗口 / 多显示器专业工作台；
- 本地文件与拖拽；
- 终端、Build/Test、Git、设备、调试器等深度本地集成；
- 长时间运行产品；
- Windows / Linux / macOS；
- x64 / ARM64；
- 企业环境中的原生凭证、通知、文件权限与安全边界。

Qt 对这些要求比 Electron 更接近原生 Desktop，对本产品也比 Tauri 的 WebView + Rust bridge 更少增加跨语言 UI 适配层。

Qt 6.8 是 5 年 LTS 线，官方标准支持到 2029-10；截至 2026-09 已持续发布 6.8 LTS patch。版本策略采用“固定 6.8 LTS minor、持续升级 patch”，不追逐每个 Qt feature minor。

## 3.3 Qt 边界

Qt 不应渗透全部业务核心：

```text
QML / Qt View
    ↓
C++ Presentation Adapter
    ↓
Typed local API
    ↓
hyagentd semantic / goal / capability runtime
```

这样 UI 可以独立重构，后台长任务不因 Desktop UI crash/restart 丢失。

## 3.4 Licensing / Maintenance 风险

Qt 6.8 长期 patch 维护与商业 LTS 权益有关。Technology Gate 通过不等于完成采购/法律判断；正式发布前必须确认公司实际 Qt license 与维护策略满足发布、patch 与安全维护要求。

---

# 4. Local Runtime：Go 1.27 独立后台进程

## 4.1 选择

Desktop 内置一个本机后台运行时：`hyagentd`。

采用 **Go 1.27**，职责包括：

- Workspace registry；
- Semantic Fact / Product Model runtime；
- Goal Stewardship；
- ADS Governance；
- Model / Context Gateway；
- Development Capability runtime；
- Tool / Execution coordination；
- Evidence / Acceptance / Learning；
- Team Sync Client；
- background jobs / restart recovery。

Qt Desktop 是正式 Human-facing 产品，但不是后台责任的唯一生命载体。

## 4.2 为什么不把全部 Runtime 写在 Qt/C++ 进程

UI 进程与长期运行责任解耦后可以获得：

- Desktop UI 更新/重启不影响 Goal persistence；
- 模型 HTTP streaming、并发任务、长连接、后台协程实现成本更低；
- Team Server 与 local runtime 可以共享 Protobuf contracts 和部分纯 Go semantic libraries；
- Provider / web / network ecosystem 变化时无需让 UI 主进程承担全部 SDK 复杂度；
- Go 单二进制跨平台部署适合 Desktop sidecar。

这不是把 Desktop 变成薄客户端：`hyagentd` 与 Qt Desktop 都是本机 HyAgent Desktop 产品组成部分，源码、工具、Agent delivery 仍发生在用户机器。

## 4.3 进程原则

V1 采用：

- 一个 user-level `hyagentd` 管理多个 Workspace；
- 每个 Workspace 独立 local database / payload root；
- UI 可以启动、发现、重连本地 runtime；
- runtime crash 后从持久事实恢复，不依赖模型上下文；
- 高风险/特权 Execution 可以再启动短生命周期 worker process。

---

# 5. Desktop ↔ Local Runtime IPC：gRPC + Protobuf

## 5.1 选择

采用 **Protocol Buffers + gRPC** 作为 Qt/C++ ↔ Go 本地 Runtime 的 typed contract。

V1 transport 优先：

- loopback-only HTTP/2；
- runtime 启动时分配随机端口；
- per-install / per-session local authentication token；
- 不监听外部网卡；
- contract package versioned。

未来可按平台替换为 Unix Domain Socket 等更本地的 transport，但不改变 Proto contract。

## 5.2 原因

- C++ / Go 均有官方成熟支持；
- streaming 适合模型输出、Goal event、log / progress projection；
- 强类型 contract 降低 UI 与 Runtime 语义漂移；
- 同一 Protobuf family 可用于 Desktop ↔ Team Server 的部分语义 API；
- 比自定义 WebSocket JSON 协议更容易做兼容性测试。

---

# 6. `.agents` 本地事实存储：SQLite + Content-addressed Payload

## 6.1 选择

每个 Workspace 的 `.agents/` 最终采用混合存储：

```text
.agents/
├─ state/
│  └─ hyagent.db           SQLite structured facts
├─ objects/
│  └─ <sha256>/...         large/raw evidence payloads
├─ exports/                deterministic portable exports
└─ runtime/                locks / transient runtime files
```

根目录 `AGENTS.md` 继续承担稳定 Workspace entry contract。

当前 dogfooding 的 Markdown Evidence/Decision 文件可以作为 bootstrap importer / export source 演进，不要求未来所有机器事实永久按 Markdown 文件逐条存储。

## 6.2 SQLite 使用方式

- SQLite 是**本机 structured semantic repository**；
- 开启 WAL，用于本机 reader/writer 并发；
- `hyagentd` 作为 semantic write coordinator，避免多个任意进程直接竞争写入；
- FTS5 用于本地全文检索；
- JSON/JSONB 字段只用于扩展 metadata，不把所有核心数据塞进无 Schema JSON；
- migration 必须版本化；
- SQLite 不放在网络共享目录；团队协作通过 semantic sync，而不是共享 `.db` 文件。

## 6.3 为什么不采用 file-only

纯 Markdown/JSON 文件作为 canonical store 会使以下问题复杂：

- 原子跨对象 mutation；
- Requirement relation / Authority / lifecycle 查询；
- 当前事实 materialization；
- 多视图索引；
- background runtime 并发；
- offline outbox / inbox。

因此文件适合作为 Human-readable projection、export、payload，而 SQLite 负责 structured semantic truth。

## 6.4 为什么不采用 RocksDB / LevelDB

HyAgent 核心事实天然存在关系、版本、Authority 和查询需求。SQLite 的事务、关系查询、FTS 和运维简单度更适合作为 local-first 默认。

---

# 7. Team / Enterprise Server：Go 1.27 Modular Monolith

## 7.1 选择

Team / Enterprise Server V1 采用 **Go 1.27 modular monolith**。

逻辑模块仍按 Architecture V2 划分：

- identity / membership；
- shared semantic truth；
- semantic change / conflict；
- authority / decision / review；
- team / enterprise capability；
- policy；
- audit / provenance；
- notification / human attention；
- API / Web projection。

但不因为逻辑域不同就直接拆成微服务。

## 7.2 原因

- 并发网络服务和 streaming 适配度高；
- 单二进制部署、企业私有化交付简单；
- 与 local runtime 共用语言和 contract tooling；
- 模块化 monolith 易于先保持事务边界和 Shared Truth 一致性；
- 后续只有真实独立伸缩/安全/发布边界出现时才拆服务。

---

# 8. Team Server Database：PostgreSQL 18

## 8.1 选择

采用 **PostgreSQL 18 当前稳定 minor**。

不采用 PostgreSQL 19 beta。

用途：

- Shared Product / Goal semantic truth；
- Semantic Change / revision；
- Authority / membership；
- Review / Decision / Acceptance；
- Team / Enterprise Capability metadata；
- Audit / provenance；
- server-side search metadata。

## 8.2 设计原则

- 强事务边界维护 shared truth；
- relation-first core schema；
- JSONB 只承载允许扩展的 metadata；
- semantic object 带 stable identity / version / scope；
- migration 可回滚或提供明确 forward migration；
- 使用 transactional outbox 驱动异步通知/下游 projection，V1 不引入 Kafka。

## 8.3 Shared Payload

源码、全部日志、模型 scratchpad 不默认上传。

需要共享的 Evidence 大 payload 可使用 **S3-compatible object storage abstraction**；Server DB 保存 metadata、hash、classification、location 与 provenance。

对象存储是可选部署组件：团队仅共享 semantic metadata 时可以不启用。

---

# 9. Team Semantic Sync：Revision + Semantic Change + Optimistic Concurrency

## 9.1 选择

**不采用通用 CRDT / OT 作为 Shared Truth 核心。**

原因：HyAgent 的冲突经常不是字符/列表 merge 冲突，而是产品语义和 Authority 冲突。

采用：

```text
Local Current Revision
→ Semantic Change(base_revision, affected_facts, intent, provenance)
→ Server Authority / Conflict Validation
→ Accepted / Rejected / Needs Decision
→ New Shared Revision
→ Desktop receives semantic update
```

## 9.2 Offline

Desktop SQLite 保存：

- last shared revision；
- pending semantic change outbox；
- incoming shared update inbox；
- unresolved semantic conflicts。

重连后按 semantic object / base revision 重新验证，而不是直接同步数据库文件。

---

# 10. Desktop ↔ Team API：Protobuf/gRPC；Web：HTTP/JSON + SSE

## 10.1 Desktop API

Desktop 与 Team Server 使用 TLS gRPC：

- typed semantic sync；
- streaming shared updates；
- review / decision / authority operations；
- capability metadata sync。

## 10.2 Web API

Web 不直接要求 gRPC-Web 作为唯一入口。

V1 使用：

- HTTP/JSON API；
- schema 从同一服务 contract 生成/校验；
- SSE 用于 Human attention / dashboard 更新；
- WebSocket 仅在双向实时交互确有必要的场景启用。

这样 Web 保持普通企业基础设施兼容性，同时 Desktop 保留强类型 streaming contract。

---

# 11. Web Collaboration UI：Vue 3 + TypeScript + Vite

采用：

- Vue 3；
- TypeScript；
- Vite；
- Node.js 24 LTS 作为 build/test runtime；
- pnpm lockfile 管理前端依赖。

Web 仅承担 Collaboration / Governance Plane 的 Human projection：

- team overview；
- shared product truth；
- decision / review / acceptance；
- authority / audit；
- enterprise capability / policy；
- dashboard。

Web 不包含 Coding Agent runtime，也不承担本地源码开发主流程。

---

# 12. Identity / Auth：Local Anonymous + Team OIDC

## Local

单机版默认不需要 HyAgent account / Team Server 登录。

本机主体使用 OS user + HyAgent local identity。

## Team / Enterprise

采用 OIDC / OAuth 2.0：

- Desktop：Authorization Code + PKCE；
- Web：标准 OIDC session；
- Enterprise 可接 Entra ID、Keycloak 等 OIDC IdP；
- Authority 是 HyAgent domain object，不直接等同于 IdP role。

SAML 等兼容通过 Enterprise IdP bridge 解决，不进入 HyAgent 核心 Authority 语义。

---

# 13. Model Provider 技术边界

## 13.1 内部统一 Contract

HyAgent 定义 provider-neutral：

- model capabilities；
- streaming request/response；
- tool calling；
- structured output；
- multimodal input；
- context/token limits；
- data egress classification；
- retry/rate-limit/error taxonomy。

## 13.2 Built-in Adapters

核心 Provider Adapter 优先在 Go local runtime 实现，通过 HTTP/API 调用供应商，不让供应商 SDK 类型渗透 Goal / Product domain。

## 13.3 Custom Adapter

第三方 / 企业自定义模型适配器采用 **out-of-process adapter**，V1 使用 versioned JSON-RPC over stdio contract：

- 易于任何语言实现；
- 无需动态加载未知 ABI；
- crash 与 Desktop core 隔离；
- 支持企业私有模型适配。

后续如果有高吞吐真实需求，可新增 gRPC adapter transport，但不改变上层 model capability contract。

---

# 14. Tool Ecosystem：Native Tool Contract + MCP

HyAgent Tool 分两类：

1. **Native privileged tools**：Git、process、filesystem、device、debugger、build/test 等，由 HyAgent Execution Runtime 直接控制，接受 Authorized Action / Policy / Evidence 约束；
2. **External ecosystem tools**：优先支持 **MCP 2026-07-28** 作为标准外部工具协议。

MCP 用于扩展工具能力，不替代：

- ADS Governance；
- HyAgent Authorization；
- Product/Goal facts；
- Engineering Acceptance。

任何 MCP tool call 仍要先通过 HyAgent 的 action authorization / data-egress / evidence policy。

---

# 15. Git / Source Integration：调用系统 Git，不重写 Git

V1 使用用户机器已有的 **system Git CLI**：

- 尊重现有 `.gitconfig`、credential helper、proxy、LFS、hooks、enterprise CA；
- 直接支持 worktree；
- 命令、cwd、environment、result 全部经 Execution Contract 管理；
- 不把 libgit2 作为主 Git 实现。

Git 是 source/change 工具，不成为 HyAgent Product / Goal truth store。

---

# 16. Mutation Isolation / Execution

## 16.1 Source Mutation

Git Workspace：优先使用 **git worktree** 为可并行 mutation 创建隔离工作目录。

非 Git Workspace：采用 staging/copy workspace 或 capability-specific transaction strategy。

## 16.2 Process Isolation

V1 不强制所有开发都运行在容器里，因为本地 SDK、IDE、USB/CAN/串口/设备调试经常需要 host access。

采用分层策略：

- default：受控 host child process；
- OS process limits / process group / timeout / environment allowlist；
- high-risk action explicit authorization；
- optional：Docker / Podman sandbox capability；
- remote/CI：独立 Execution Node contract。

Container 是能力，不是 HyAgent 本地开发前提。

---

# 17. Development Capability Package

V1 定义可移植包扩展名：`.hycap`。

物理格式：ZIP-compatible bundle，至少包含：

```text
manifest.yaml
schemas/
skills/
recipes/
templates/
policies/
optional adapters/bin/<os-arch>/
SIGNATURE
```

要求：

- semantic version；
- capability id / publisher / source scope；
- supported HyAgent contract version；
- applicability；
- required tools/models；
- validation evidence metadata；
- SHA-256 content manifest；
- Ed25519 signature for trusted distribution；
- code/binary extension 默认 out-of-process。

Team/Enterprise Registry 可以存储 `.hycap`，未来可增加 OCI artifact transport，但 OCI 不作为单机版安装前提。

---

# 18. Search / Retrieval

V1 不引入独立搜索集群和向量数据库。

Local：

- SQLite FTS5；
- structured relationship query；
- metadata filters。

Team：

- PostgreSQL full-text / relational query；
- 必要时使用 trigram 等数据库内能力。

Embedding / vector retrieval 作为可选 capability，不能成为事实解析与 Authority 的基础机制。

---

# 19. Observability / Audit

采用：

- structured logs；
- OpenTelemetry API / OTLP-compatible export；
- trace id / goal id / execution id correlation；
- local log retention policy；
- Team/Enterprise 可接现有 observability backend；
- code / secret / model payload 进入 telemetry 前执行 classification/redaction。

Audit 与 debug log 分离：Audit 是长期治理事实，debug log 是运维数据。

---

# 20. Dependency / Build / Packaging

## Desktop

- CMake + Ninja；
- C++20；
- Qt 6.8 LTS；
- third-party C++ 依赖必须锁版本并支持离线镜像/缓存；
- 不使用平台专用脚本作为唯一正式构建入口。

## Go

- Go 1.27；
- `go.mod` / `go.sum`；
- CI / enterprise offline 场景支持 module proxy 或 vendoring。

## Web

- Node.js 24 LTS；
- pnpm；
- lockfile 必须进入仓库。

## Server Delivery

- OCI container image 是 Team/Enterprise 默认服务端交付格式；
- 不要求 Kubernetes；
- Docker Compose / systemd / enterprise orchestrator 都可以承载 modular monolith。

---

# 21. 明确暂不选择的技术

V1 不把以下技术设为基础依赖：

- Electron；
- Tauri；
- Rust 作为主 Desktop runtime；
- Redis；
- Kafka / Pulsar；
- Kubernetes；
- Elasticsearch / OpenSearch；
- 独立 vector database；
- CRDT / OT；
- Event Sourcing 作为全局存储模式；
- libgit2 作为 Git 主实现；
- Docker 作为本地开发执行硬前提；
- 微服务拆分。

这些不是“永不允许”，而是当前没有足够产品收益来支付复杂度成本。

---

# 22. 当前候选基线

Technology Selection V1 当前推荐基线：

| 层 | 技术 |
|---|---|
| Desktop UI | Qt 6.8 LTS + C++20 + Qt Quick/QML |
| Local Runtime | Go 1.27 `hyagentd` |
| Local IPC | gRPC + Protobuf over loopback |
| Local Facts | SQLite + WAL + FTS5 |
| Local Payload | filesystem content-addressed objects |
| Git | system Git CLI + worktree |
| External Tool Protocol | MCP 2026-07-28 |
| Custom Model Adapter | JSON-RPC over stdio, out-of-process |
| Team Server | Go 1.27 modular monolith |
| Team DB | PostgreSQL 18 stable |
| Shared Payload | optional S3-compatible object storage |
| Desktop/Server API | TLS gRPC + Protobuf |
| Web API | HTTP/JSON + SSE |
| Team Web | Vue 3 + TypeScript + Vite |
| Web Build Runtime | Node.js 24 LTS + pnpm |
| Team Identity | OIDC/OAuth2 |
| Sync | revisioned Semantic Change + optimistic concurrency |
| Capability Package | `.hycap` ZIP + SHA-256 + Ed25519 |
| Observability | structured logging + OpenTelemetry |
| Server Packaging | OCI container, Kubernetes optional |

下一步必须通过 Technology Gate，确认这些技术没有反向破坏已接受的 Product / Architecture / Detailed Design，再进入 Implementation WBS。

---

# 23. 外部事实基准（2026-09-28）

本轮选型参考：

- Qt 6.8 LTS：Qt 官方支持 5 年至 2029-10，2026-09 仍有 LTS patch 发布；
- Go 1.27：2026-08-19 发布，2026-09 已有 1.27.1 maintenance；
- PostgreSQL 18：当前稳定主版本，19 截至 2026-09-24 仍为 Beta；
- Node.js 24：当前 LTS line；
- Vue 3：官方 TypeScript first-class support；
- SQLite：WAL、FTS5、JSON functions 适合本机事务 + search；
- MCP：2026-07-28 specification 已发布，提供 stateless protocol core 与扩展体系；
- gRPC：官方支持 C++ 与 Go，适合跨语言 typed/streaming contract。
