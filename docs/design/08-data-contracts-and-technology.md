# 08 — Data、Contracts 与技术路线

## 1. 技术路线原则

技术选型以可维护、可替换、生态成熟和工程可验证为优先级。HyAgent 不通过“自研一切”体现先进性，也不把云原生组件堆叠当作先进性。

基线策略：

- 核心服务优先 Go；
- Web 使用 TypeScript + Vue；
- 内部强类型 API 使用 Protobuf/gRPC；
- 外部管理 API 提供 HTTP/JSON + OpenAPI；
- 配置/Contract 使用 YAML authoring + JSON Schema validation；
- 领域持久化优先 PostgreSQL；
- 单机开发允许 SQLite；
- Event 使用 CloudEvents 风格 envelope；
- Observability 使用 OpenTelemetry；
- 分布式消息按需采用 NATS JetStream；
- 长流程按需接入 Temporal；
- Policy Engine 通过 Port 支持 OPA/Rego；
- Agent/tool 生态通过 MCP Adapter 接入。

## 2. 推荐语言与框架

### Backend / Control Plane / Worker

**Go current stable N/N-1**。当前参考 Go 1.27 系列。

理由：

- 单二进制部署适合 Local Worker 与服务端；
- 并发、网络、CLI、gRPC/HTTP 生态成熟；
- Windows/Linux/macOS/ARM64 支持良好；
- 适合团队后续拆分模块或服务；
- 与 Kubernetes、OpenTelemetry、NATS、Temporal、OPA 等生态直接兼容。

Core 不依赖 cgo，设备或特殊本地能力通过 Tool Adapter 隔离。

### Web Workspace

Vue 3 + TypeScript + Vite。UI 层只消费 API/Event，不持有业务真相。

### 专业本地扩展

需要复用 C/C++/Qt/Rockchip 原生库时，优先进程外 Adapter/CLI/RPC，而不是把 C++ 依赖直接引入 Control Plane。

## 3. 数据存储

```mermaid
flowchart TB
    APP[HyAgent Application] --> SQL[(PostgreSQL)]
    APP --> OBJ[(S3-compatible Artifact Store)]
    APP --> IDX[Search / Vector Adapter]
    APP --> CACHE[Cache Adapter]

    SQL --> W[Work / Execution / Policy / Metadata]
    OBJ --> A[Logs / Reports / Build Artifacts / Evidence Blobs]
    IDX --> K[Knowledge / Source Retrieval]
```

### PostgreSQL

作为团队/服务部署的主事务库。当前参考 PostgreSQL 18；升级遵循支持策略，不把 major version 写进领域 Contract。

适合保存：

- project/work/task/execution；
- policy and decision metadata；
- evidence metadata；
- package registry metadata；
- audit indexes；
- configuration/version records。

### SQLite

用于 local all-in-one、开发测试、单用户轻量部署。它是 Storage Adapter，不改变领域语义。

### Artifact Store

大型日志、patch、报告、构建产物、trace export、附件保存到文件系统或 S3-compatible object store，数据库只存元数据和 digest。

## 4. API 与协议

```mermaid
flowchart LR
    UI[Web / CLI / IDE] -->|HTTP JSON / SSE| GW[API Gateway / App API]
    SRV[Internal Services] -->|gRPC + Protobuf| SRV2[Internal Service]
    W[Worker] -->|gRPC streaming / HTTPS| CP[Control Plane]
    EXT[External Agent / Tool] -->|MCP Adapter| INT[Integration Runtime]
    PV[Provider] -->|REST/Webhook| INT
```

### gRPC / Protobuf

用于内部 service/worker contract。接口和消息使用 Protobuf versioning 规则，禁止复用 field number、随意改语义。

### HTTP/JSON/OpenAPI

面向 UI、CLI、企业集成和调试。外部 API 优先稳定资源语义，避免暴露内部数据库结构。

### SSE / WebSocket

实时状态优先 SSE；双向低延迟交互或 terminal/streaming tool 场景再使用 WebSocket/gRPC streaming。

### JSON Schema 2020-12

用于 Project Profile、Execution Contract、Knowledge manifest 等文档契约。YAML 只是 authoring format，进入系统后转换为 canonical structured form。

## 5. Event

内部 event envelope 参考 CloudEvents 1.0 语义：

```text
id
type
source
subject
time
datacontenttype
schema_version
trace_context
data
```

第一阶段事件可以进程内 dispatch + transactional outbox。进入多实例后再启用 NATS JetStream Adapter。

Kafka 不作为默认依赖；只有真实吞吐、生态或流处理场景证明需要时再评估。

## 6. Durable workflow

Temporal 作为 optional orchestration adapter，而不是 Core 必需组件。

适用：

- 多小时/多天任务；
- human wait；
- timer/retry；
- 分布式 worker orchestration；
- 外部系统最终一致性流程。

不适用：

- 领域状态真相；
- 简单同步请求；
- 本地最小版本。

## 7. Policy

两层 Policy：

1. **Core Invariants**：用 Go 类型和领域代码实现，不能被配置关闭；
2. **Organization / Project Policy**：通过 Policy Port，可使用内置表达式或 OPA/Rego Adapter。

这样既保持确定性核心，又避免把复杂组织规则写死在代码中。

## 8. Search / Retrieval / Vector

不把向量数据库作为第一阶段核心依赖。

统一定义 Retrieval Port：

- lexical/code search；
- symbol/AST index；
- metadata filter；
- semantic/vector retrieval。

单机版本可以先使用 Git/code search + SQLite/Postgres FTS；规模和真实收益成立后再引入 pgvector 或独立向量服务。

## 9. 技术标准基线

当前设计参考的主流标准和项目：

- Go stable toolchain：<https://go.dev/doc/devel/release>
- gRPC / Protobuf：<https://grpc.io/docs/>
- JSON Schema 2020-12：<https://json-schema.org/specification>
- CloudEvents：<https://cloudevents.io/>
- OpenTelemetry：<https://opentelemetry.io/docs/>
- PostgreSQL：<https://www.postgresql.org/>
- NATS / JetStream：<https://docs.nats.io/>
- Temporal：<https://docs.temporal.io/>
- Open Policy Agent：<https://www.openpolicyagent.org/docs>
- SPIFFE：<https://spiffe.io/docs/latest/>
- Model Context Protocol：<https://modelcontextprotocol.io/>

标准是 Adapter 和互操作依据，不是把系统架构交给第三方项目定义。
