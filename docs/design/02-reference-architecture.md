# 02 — 参考架构

## 1. 架构目标

HyAgent 的目标架构需要同时满足三种使用形态：单机开发者、本地/内网团队、企业级多项目平台。三种形态共用同一领域模型和契约，只改变部署拓扑。

## 2. 逻辑架构

```mermaid
flowchart TB
    subgraph UX[Experience Layer]
        WEB[Engineering Workspace]
        CLI[CLI]
        IDE[IDE / Desktop Integration]
        API[Public API]
    end

    subgraph INTEL[Intelligence Layer]
        COMP[Composition Engine]
        CTX[Context Engine]
        AGENT[Agent Runtime]
        MODEL[Model Gateway]
    end

    subgraph CTRL[Engineering Control Plane]
        WORK[Work & Lifecycle]
        AUTH[Authority & Policy]
        EXEC[Execution Control]
        GATE[Gate & Decision]
        EVID[Evidence & Acceptance]
        REL[Release & Compatibility]
    end

    subgraph KNOW[Engineering Knowledge]
        DOMAIN[Domain Packs]
        SCEN[Scenario Profiles]
        SKILL[Skills / Patterns]
        EXP[Experience Registry]
        ADR[ADR / Decisions]
    end

    subgraph RUNTIME[Execution & Integration]
        TOOL[Tool Runtime]
        WORKER[Worker / Executor Runtime]
        PROVIDER[Provider Runtime]
        EVENT[Event Runtime]
    end

    subgraph INFRA[Infrastructure]
        DB[(PostgreSQL / SQLite)]
        OBJ[(Artifact Store)]
        BUS[Event Bus]
        OTEL[OpenTelemetry]
        IDP[OIDC / Workload Identity]
    end

    UX --> COMP
    UX --> CTRL
    COMP --> CTX
    CTX --> AGENT
    AGENT --> MODEL
    AGENT --> CTRL
    KNOW --> COMP
    KNOW --> CTX
    CTRL --> TOOL
    TOOL --> WORKER
    TOOL --> PROVIDER
    CTRL --> EVENT
    CTRL --> DB
    KNOW --> DB
    EVID --> OBJ
    EVENT --> BUS
    CTRL --> OTEL
    RUNTIME --> OTEL
    UX --> IDP
    RUNTIME --> IDP
```

## 3. 依赖方向

核心依赖只能由外向内：

```text
UI / API / CLI
    -> Application Services
        -> Domain Core
            <- Ports
Adapters -> Ports
```

领域层不依赖 GitHub SDK、模型 SDK、数据库驱动、MCP SDK 或具体消息系统。

推荐采用 Clean Architecture / Hexagonal Architecture 的工程边界，但不追求教条式层数。判断标准是：替换 Provider、Storage、Model 或 Worker Runtime 时，不修改核心业务规则。

## 4. 模块职责

### Engineering Workspace

统一展示 Project、WorkItem、Task、Execution、Change、Evidence、Decision、Knowledge。负责用户操作，不承载核心决策规则。

### Composition Engine

根据 `Domain × Scenario × Project × Task` 形成当前任务的能力组合，输出需要装配的 Domain Pack、Skill、Recipe、Provider、Tool 和 Context requirements。

### Context Engine

从项目事实、代码、ADR、历史 Evidence、Skill 和 Failure Signature 中形成最小充分上下文。负责 freshness、provenance、token/security budget，不负责工程 Authority。

### Agent Runtime

负责目标理解、分析、规划、重试、重规划和 Tool Proposal。它永远通过 Control Plane 申请受控 mutation。

### Engineering Control Plane

保存确定性工程真相：Work、Authority、Execution Contract、Policy Decision、Gate、Evidence、Acceptance、Release、Compatibility。

### Tool Runtime

把抽象 Tool Action 映射到 file/git/build/test/container/device/deploy 等实际能力，执行前接受 Control Plane 的授权结果。

### Provider Runtime

连接 GitHub、GitLab、GitCode、Jira、Jenkins、制品库等外部平台。Provider 对象只通过 Binding 映射到 Core semantic。

### Knowledge Plane

管理 Domain Pack、Scenario、Skill、Pattern、Recipe、Failure Signature、ADR、Task Template 和 Experience 生命周期。

## 5. 同步与异步边界

同步调用用于短时确定性决策：

- Contract validation；
- Policy evaluation；
- Gate evaluation；
- Provider read；
- 工具授权。

异步流程用于：

- 长时间 build/test；
- Agent execution；
- device operation；
- provider webhook；
- artifact processing；
- experience extraction；
- distributed worker coordination。

```mermaid
sequenceDiagram
    participant U as User
    participant W as Workspace
    participant A as Agent Runtime
    participant C as Control Plane
    participant T as Tool Runtime
    participant X as Environment

    U->>W: Start Task
    W->>A: Goal + Project Context
    A->>C: Propose Action
    C->>C: Authority / Policy / Contract Gate
    alt allowed
        C-->>A: ALLOW + bounded capability
        A->>T: Execute action
        T->>X: file/git/build/test/device
        X-->>T: observation
        T-->>C: evidence
        C-->>A: updated execution state
    else human decision
        C-->>W: HUMAN_DECISION
    else denied
        C-->>A: DENY + reason
    end
```

## 6. 架构演进原则

- A0/A1 阶段采用模块化单体 + 本地 Worker；
- 分布式 Worker、NATS、Temporal、Kubernetes 只在场景需要时启用；
- Core Domain 不依赖分布式基础设施；
- Event schema、API、Package format 从第一天版本化，使后续拆服务不改变业务语义；
- 所有可替换基础设施通过 Port 接入。
