# 09 — Deployment、Extension 与 Evolution

## 1. 部署目标

HyAgent 从第一天支持三种部署形态，但不要求三种都在首个版本实现完毕。

```mermaid
flowchart TB
    subgraph L[Local All-in-One]
        LUI[CLI / Local Web]
        LCP[Control Plane]
        LAR[Agent Runtime]
        LW[Local Worker]
        LDB[(SQLite / Local FS)]
    end

    subgraph T[Team Server]
        TUI[Web Workspace]
        TCP[Control Plane Service]
        TAR[Agent Runtime Service]
        TW[Registered Workers]
        TDB[(PostgreSQL)]
        TOBJ[(Artifact Store)]
    end

    subgraph E[Enterprise / Distributed]
        EUI[Workspace / API]
        ECP[HA Control Plane]
        EAR[Agent Runtime Pool]
        EW[Worker Pools]
        BUS[NATS / Event Backbone]
        WF[Workflow Adapter]
        EDB[(PostgreSQL HA)]
        OBJ[(Object Store)]
        IDP[OIDC / Workload Identity]
    end
```

## 2. Local All-in-One

首个可用产品优先这种形态：

- 单个 HyAgent 服务进程；
- 本地 Worker；
- SQLite 或 PostgreSQL（二选一配置）；
- 本地文件 Artifact Store；
- 浏览器 Workspace 或 CLI；
- 直接访问本地 Git、构建工具和设备；
- 远程模型通过 Model Gateway，可完全关闭。

目标是低门槛、可离线、容易调试，而不是模拟微服务集群。

## 3. Team Server

适用于小团队/企业内网：

- Control Plane 与 Agent Runtime 作为服务；
- PostgreSQL；
- S3-compatible Artifact Store；
- 多个注册 Local Worker；
- OIDC；
- Provider Webhook；
- OTel Collector；
- 可选 NATS。

Worker 与服务器之间只传 Contract、Context fragment、Tool observation、Evidence，不默认上传整个 workspace。

## 4. Enterprise / Distributed

当出现真实 HA、隔离、跨区域和大规模并发需求时，引入：

- Kubernetes 部署；
- 多实例 Control Plane；
- NATS JetStream event backbone；
- Temporal adapter；
- workload identity；
- centralized policy bundle；
- object storage；
- worker pool / queue partitions；
- tenant isolation。

Kubernetes 是企业部署目标，不是 HyAgent Core 的运行前提。

## 5. Packaging

推荐发布单元：

```text
hyagent
hyagent-worker
hyagent-web
hyagentctl
```

开发早期可以由同一 Go module / monorepo 构建多个 binary，避免仓库过早拆分。

容器镜像和二进制同时发布。Local Worker 必须支持 Windows/Linux/macOS；Server 优先 Linux amd64/arm64。

## 6. Consumer Project 接入

项目仓库只需要保存项目自己的事实：

```text
.hyagent/
  project.yaml
  rules/
  skills/
  validation/
  integrations/
```

目录名可在 Contract 设计阶段调整，但原则不变：**Consumer 不复制 HyAgent Core。**

## 7. Extension Model

扩展优先级：

1. declarative package（Profile/Skill/Rule/Recipe）；
2. Provider/Tool Adapter；
3. process-isolated plugin；
4. MCP Server/Client integration；
5. future Wasm component for sandboxed lightweight extensions。

不采用在主进程任意加载未经治理动态库作为默认扩展机制。

## 8. Compatibility

必须独立版本化：

```text
HyAgent Core API
Project Profile Schema
Execution Contract
Result / Evidence Contract
Provider Contract
Tool Contract
Knowledge Package
Event Schema
Worker Protocol
```

Compatibility Matrix 至少描述：

- backward compatible；
- migration required；
- unsupported；
- deprecation window。

## 9. Upgrade

```mermaid
flowchart LR
    O[Old Version] --> C[Compatibility Check]
    C --> M[Schema/Data Migration]
    M --> D[Dry-run Validation]
    D --> S[Switch Version]
    S --> V[Post-upgrade Verification]
    V -->|fail| R[Rollback / Recovery]
```

升级不能静默改变 Authority、Policy 或 Execution semantic。

## 10. Supply Chain

企业版本逐步支持：

- SBOM；
- signed release artifact；
- signed Domain/Skill packages；
- dependency provenance；
- image digest pinning；
- reproducible build evidence（适用时）。

这些能力通过发布和 Package 层实现，不污染业务 Core。
