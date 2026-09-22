# 07 — Security、Reliability 与 Observability

## 1. 安全目标

HyAgent 可以修改源码、调用外部 Provider、执行构建、访问设备和调用远程模型，因此安全设计必须围绕“谁、在什么上下文、被允许执行什么动作”展开，而不是只做登录鉴权。

## 2. 信任边界

```mermaid
flowchart TB
    H[Human / Organization] -->|identity & role| CP[Control Plane]
    AG[Agent Runtime] -->|untrusted proposal| CP
    CP -->|bounded authorization| WR[Worker / Tool Runtime]
    WR --> WS[Local Workspace]
    WR --> PV[External Provider]
    WR --> DV[Device / Edge]
    AG --> MG[Model Gateway]
    MG --> RM[Remote Model]

    subgraph Trusted[Higher Trust]
      CP
    end

    subgraph Controlled[Controlled Execution]
      WR
      WS
    end

    subgraph External[External / Variable Trust]
      PV
      DV
      RM
    end
```

Agent 输出、仓库内容、Issue 文本、网页内容和第三方 Tool 返回都视为可影响推理但不自动可信的数据。

## 3. Identity

用户身份：优先 OIDC/OAuth2 集成企业 IdP。

服务/Worker 身份：单机模式使用本地机器凭据；团队/企业分布式部署预留 mTLS 与 SPIFFE/SPIRE 适配能力。SPIFFE 不是初始强依赖，只有跨节点 workload identity 成为实际需求时启用。

## 4. Secret 管理

禁止把 Token、SSH key、模型 API key 写入 Project Profile 或 Task Contract 明文。

Secret Resolver Port 支持：

- OS Keychain / Credential Manager；
- environment / mounted secret；
- Kubernetes Secret；
- Vault / enterprise secret manager。

Contract 只引用 secret handle。

## 5. 数据边界

Project Profile 声明：

```text
source_code_export_policy
remote_model_policy
allowed_context_classes
secret_redaction_policy
artifact_retention
audit_retention
external_provider_policy
```

远程模型调用必须在 Context Engine 之后执行过滤和最小化，不能把完整仓库默认发送出去。

## 6. Prompt Injection / Tool Injection 防护

仓库文档、Issue、网页和 Tool output 都只能作为 data/context，不得自动提升为 Policy 或 Authority。

防护链：

```mermaid
flowchart LR
    I[External / Repo Input] --> C[Classify & Tag Provenance]
    C --> X[Context Engine]
    X --> A[Agent Proposal]
    A --> P[Control Plane Policy]
    P --> T[Tool Runtime]
```

控制平面只读取版本化 Contract/Policy/Profile，不从模型生成文本动态获得 Authority。

## 7. 可靠性模型

关键原则：

- fail-closed for ambiguous authority / identity / baseline；
- external mutation 采用 idempotency key；
- ambiguous outcome 先 reconcile，再决定 retry；
- long-running execution 可恢复，但恢复不改变 Execution identity；
- stale generation 不得写入；
- Result/Evidence append 后必须 readback 验证；
- webhook/event 消费必须幂等。

## 8. Durable Workflow

Core 领域状态由 HyAgent 自己维护。Temporal 等 durable workflow engine 可以用于长流程编排、timer、retry、human wait，但不能成为业务真相的唯一来源。

```text
Domain State = HyAgent Truth
Workflow Engine = orchestration mechanism
```

因此本地版可以完全不依赖 Temporal；分布式版需要大量长流程时再启用 Adapter。

## 9. Observability

统一采用 OpenTelemetry 语义输出 traces、metrics、logs。

关键 trace 维度：

- project_id；
- task_id；
- execution_id；
- tool_call_id；
- provider_request_id；
- model_call_id；
- policy_decision_id；
- validation_run_id。

重要指标：

- task completion；
- first-pass acceptance；
- rework rounds；
- human decision rate；
- unnecessary escalation；
- scope drift；
- evidence completeness；
- tool failure；
- model/provider latency；
- worker queue wait；
- context assembly latency；
- policy deny/human counts。

## 10. Audit

Audit Event 与普通 log 分开。涉及 Authority、Policy Decision、Mutation、Review、Acceptance、Release 的事件进入不可随意覆盖的 Audit Stream。

Audit 记录保存“谁基于什么事实做了什么决定”，不保存模型私有思维链。
