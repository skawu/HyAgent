# ADS / HyAgent 部署、集成与扩展设计

> Status: **Design Baseline Draft**  
> Parent: ADS #14

## 1. 设计问题

如果只定义领域对象，不定义系统如何被项目消费，ADS 很容易再次退化为“复制一套脚本到每个仓库”。

本设计明确：

- ADS Core 如何交付；
- Consumer Project 如何接入；
- Provider/Domain/Skill 如何扩展；
- 本地/服务化/HyAgent 内嵌如何共用同一语义；
- 如何避免每个项目 fork 一套 Core。

---

# 2. Headless Core 原则

ADS Core 首先是**无 UI、确定性、可嵌入、可测试的 Engineering Control Kernel**。

Core 不依赖：

- GitHub SDK；
- IDE；
- LLM；
- Qt；
- Web framework；
- 某个具体 database；
- Huayan 路径/状态/角色 ID。

Core 只依赖稳定 Contract 和 Ports。

---

# 3. Ports & Adapters

建议逻辑结构：

```text
ads-core
├── domain
├── policy
├── state / transitions
├── authority
├── execution
├── evidence / acceptance
├── compatibility
└── ports

adapters
├── provider-github
├── provider-gitlab
├── repository-git
├── workspace-local
├── evidence-filesystem
├── store-provider-backed
└── future service/store adapters
```

Core 调用 Port，Adapter 实现 Port。

例如：

```text
RepositoryPort
WorkItemPort
ChangeRequestPort
CanonicalFactPort
WorkspacePort
ValidationPort
EvidencePort
ClockPort
IdentityPort
```

---

# 4. Deployment Modes

同一 Core semantics 至少支持三种部署。

## Mode 1 — Repo-local CLI / Library

适合 ADS 早期、自托管、单项目和本地工程。

```text
Consumer Repo
  + Project Profile
  + project rules/skills
        ↓
installed ADS package
        ↓
CLI / library
        ↓
Provider + local workspace adapters
```

特点：

- 无独立 server 前置；
- 可离线执行部分能力；
- 适合 Bootstrap / Standalone early slices；
- 不复制 Core source。

## Mode 2 — ADS Control Service

适合团队、多项目、集中治理。

```text
CLI / IDE / Agent / CI
        ↓
ADS API Service
        ↓
ADS Core
        ↓
Provider / Store / Workspace adapters
```

Service 只是一种 host，不改变 Core semantics。

## Mode 3 — HyAgent Embedded Control Plane

HyAgent Runtime 直接通过稳定 ADS API/Library 使用 Core：

```text
HyAgent Runtime
  -> ADS Control API
  -> Gate
  -> Tool Runtime
```

HyAgent 不重新实现一套 Authority/State/Evidence。

---

# 5. Consumer Project Footprint

Consumer Project 最终只应持有项目自身资产，例如：

```text
.project-engineering/
├── project-profile.*
├── rules/
├── skills/
├── validation/
├── provider-bindings/
└── integration/
```

目录名尚不冻结；冻结的是语义边界。

Consumer 不应长期持有：

- copied ADS Core；
- project-private Generic state machine；
- duplicated Runtime Gate；
- duplicated Result/Acceptance store；
- copied provider-generic implementation。

---

# 6. Project Onboarding

一个项目接入 ADS 的目标流程：

```text
install/version ADS
-> create Project Profile
-> validate repository/provider identity
-> map semantic roles
-> declare repository topology
-> declare build/test/validation
-> declare security policy
-> enable rules/domains/skills
-> run profile conformance
-> begin WorkItem/Task execution
```

Onboarding 不应要求把一大段 prompt 粘贴给 Agent。

---

# 7. Extension Types

## 7.1 Provider Adapter

负责外部工程平台能力。

必须声明：

- provider id/version；
- semantic mappings；
- capabilities；
- read/write boundaries；
- transport；
- failure/ambiguity behavior；
- conformance level。

## 7.2 Workspace / Tool Adapter

负责本地或远程执行资源，例如：

- local git workspace；
- container；
- remote builder；
- device farm；
- embedded board；
- deploy target。

Adapter 提供 Capability，不产生 Authority。

## 7.3 Domain Pack

提供领域知识集合。

## 7.4 Skill Pack

可跨 Domain/Project 分发的 versioned Skill 集合。

## 7.5 Project Extension

只服务某项目的规则、Skill、validation、adapter config。

Project Extension 不得冒充 Generic Core。

---

# 8. Plugin / Extension Safety

任何扩展必须：

- 有 identity/version；
- 声明 compatibility；
- 声明 required capabilities；
- 声明 mutation class；
- 声明 trust zone；
- 经过 Project Profile enable；
- 不得修改 Core invariants；
- 不得自行 grant Authority；
- 不得绕过 Evidence/Gate。

未知/不兼容 extension 默认 fail-closed。

---

# 9. Versioning

至少独立版本：

```text
ADS Core Version
Project Profile Schema Version
Execution Contract Version
Result/Evidence Contract Version
Provider Contract Version
Knowledge Schema Version
Extension API Version
HyAgent Runtime API Version
```

Compatibility Matrix 需要回答：

- 哪个 Core 支持哪个 Profile；
- 哪个 Provider Adapter 支持哪个 Contract；
- 哪个 HyAgent Runtime 可消费哪个 ADS API；
- migration path；
- deprecation window。

---

# 10. Storage Strategy

不在设计阶段锁定唯一数据库。

但冻结以下原则：

1. 每个 canonical semantic domain 有唯一 authoritative source；
2. cache/search/UI projection 不拥有 Authority；
3. Provider-backed store 与 standalone service store 都必须实现同一 CanonicalFact Port；
4. exactly-once/CAS 等语义不能依赖“用户不要同时点两次”；
5. store migration 必须保留 provenance 和 identity。

---

# 11. Local / Remote Boundary

Project Profile 必须能决定：

- 哪些 source/context 只能本地；
- 哪些 tool 必须本地；
- 哪些 operation 可由 remote service 完成；
- 哪些 Evidence 可以上送；
- 哪些模型可以看到哪些内容；
- remote control 与 local mutation 的 handshake。

典型企业模式：

```text
Remote Control / Reasoning
        ↓ exact Contract
Local Execution Runtime
        ↓ Evidence / redacted result
Remote Review / Control
```

这只是 deployment pattern，不能推导 `remote=Owner`、`local=Developer`。

---

# 12. API Stability

先冻结**语义 API**，后冻结语言/transport API。

语义 API 例如：

- read/admit Work；
- resolve Authority/Capability；
- authorize Execution；
- evaluate Policy/Gate；
- publish Result/Evidence；
- submit Review/Acceptance；
- resolve Compatibility。

REST/gRPC/CLI/Python/C++ bindings 可以后定。

这避免因为当前 Huayan Python 实现而过早锁死 Standalone ADS 语言。

---

# 13. Early Packaging Target

ADS Standalone early slice 推荐优先满足：

- one installable/versioned package；
- one repo-local CLI entrypoint；
- Project Profile loader/validator；
- deterministic Contract/Result validation；
- one GitHub reference adapter；
- one local workspace adapter；
- conformance fixtures。

不要求早期就有：

- long-running service；
- database cluster；
- web UI；
- multi-tenant server；
- dynamic plugin marketplace。

这些只有真实需求证明后再进入后续 Slice。

---

# 14. HyAgent Integration Target

HyAgent 不通过 shell 调 ADS CLI 拼接字符串作为最终架构。

长期接口应是稳定 library/service API：

```text
Agent Runtime
-> propose Action
-> ADS evaluate(Action, ExecutionContext)
-> GateDecision
-> Tool Runtime execute
-> Evidence
-> ADS record/verify
```

CLI 继续作为 Human/automation/reference client，而不是唯一内部协议。

---

# 15. Conformance

每种部署/扩展都必须证明：

- same Core invariants；
- same Gate semantics；
- no Authority leakage；
- no second canonical store；
- contract compatibility；
- provider ambiguity fail-closed；
- project differences stay outside Core。

只有这样，“可部署在不同地方”才不会演变成“每个地方一套 ADS”。
