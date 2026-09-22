# 06 — Platform、Provider 与 Tool Runtime

## 1. 设计目标

HyAgent 要同时连接代码仓库、Issue/PR、构建系统、设备、容器、制品库、CI、模型、MCP 服务和企业内部系统。它们不能直接进入 Core 领域模型。

统一采用：

`Core Semantic -> Port -> Adapter -> External System`

```mermaid
flowchart LR
    CORE[HyAgent Core Semantic] --> PORT[Ports]
    PORT --> GH[GitHub Adapter]
    PORT --> GL[GitLab Adapter]
    PORT --> GC[GitCode Adapter]
    PORT --> JI[Jira Adapter]
    PORT --> CI[CI Adapter]
    PORT --> MCP[MCP Adapter]
    PORT --> DEV[Device Adapter]
```

## 2. Provider Semantic

Core 只认识：

- Repository；
- WorkItem；
- ChangeRequest；
- Review；
- ValidationRun；
- Artifact；
- Release；
- Identity / Capability。

GitHub Issue、GitLab Issue、GitHub PR、GitLab MR 等通过 Binding 映射。

Binding 必须显式表达能力差异，不能假设所有 Provider 都支持相同操作。

## 3. Capability Contract

每个 Adapter 启动时公布 Capability，例如：

```text
repository.read
repository.write_ref
work_item.read
work_item.mutate
change_request.create
change_request.review
change_request.merge
artifact.read
release.publish
webhook.subscribe
```

Control Plane 先判断 Authority，再判断 Provider/Tool Capability。两者缺一不可。

## 4. Tool Runtime

Tool Runtime 是执行环境的统一能力层。

工具类别：

- File；
- Git；
- Build；
- Test；
- Static Analysis；
- Container；
- Process；
- Device / SSH / Serial；
- Package / Artifact；
- Deploy；
- Browser / Provider；
- MCP Tool。

工具接口至少包含：

```text
tool_id
capabilities
input_schema
output_schema
risk_class
runtime_requirements
timeout
observability
cancellation
idempotency
```

## 5. Mutation 风险分级

```mermaid
flowchart LR
    R0[R0 Read-only] --> R1[R1 Local reversible]
    R1 --> R2[R2 Local durable]
    R2 --> R3[R3 Provider mutation]
    R3 --> R4[R4 Source / ref mutation]
    R4 --> R5[R5 Merge / release / destructive]
```

风险级别影响：Authority、Confirmation、Evidence、Isolation 和 Audit 要求。

## 6. MCP

MCP 作为外部工具、资源和上下文接入协议支持。HyAgent 不把 MCP 设计成内部唯一 RPC，也不让 MCP schema 定义 Core object。

支持策略：

- MCP Client：接入第三方 Tool/Resource；
- MCP Server：向 IDE/外部 Agent 暴露经授权的 HyAgent 能力；
- MCP Apps：未来用于特定交互 UI；
- MCP Tasks：通过 Adapter 映射到 HyAgent Execution/Job，不覆盖 Core 生命周期。

## 7. 本地执行

Local Worker 负责项目机器上的真实工作：

```mermaid
sequenceDiagram
    participant CP as Control Plane
    participant W as Local Worker
    participant G as Guard
    participant T as Tool Driver
    participant R as Repository / Device

    CP->>W: Authorized Execution Contract
    W->>G: preflight
    G-->>W: workspace / identity / baseline OK
    W->>T: bounded action
    T->>R: execute
    R-->>T: result
    T-->>W: observation
    W->>CP: evidence + result
```

Worker 不从 Tool Capability 获得额外 Authority。

## 8. Sandbox

早期提供三档执行环境：

- host process：可信项目、开发机；
- container sandbox：默认隔离构建/脚本任务；
- remote/cluster job：高资源或团队共享任务。

Wasm/WASI 可作为轻量扩展沙箱的后续选项，但不要求第一阶段所有工具 Wasm 化。

## 9. Webhook 与事件

外部 Provider 事件转换成 HyAgent Event Envelope，再进入 Application Service。原始 payload 保留 provenance，但不能直接驱动 Core 状态变更。

```text
Provider Webhook
 -> Verify signature
 -> Normalize event
 -> Idempotency check
 -> Load current facts
 -> Apply domain command
 -> Emit HyAgent event
```
