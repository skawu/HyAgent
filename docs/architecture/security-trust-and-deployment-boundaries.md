# HyAgent 安全、信任与部署边界

> 状态：Architecture Design V1 / ACTIVE  
> 目的：在不提前绑定具体安全产品和部署平台的前提下，明确 HyAgent 的 principal、authority、数据边界、源码外发、Worker/Tool/Model/Provider 信任以及 Local → Team → Enterprise 演进原则。

---

## 1. 基本原则

HyAgent 的安全设计首先保护的是：

- Human 的产品决策权；
- Project 的源码、设计、密钥和设备数据；
- Owner / Executor 的 Authority 边界；
- Engineering Facts 的真实性；
- 外部模型、工具、Provider 不能绕过 ADS Governance；
- 某个执行环境失陷不能自动扩展为整个项目的 Authority。

核心原则：

> **Capability 不是 Authority，位置不是 Authority，模型能力不是 Authority，工具安装也不是 Authority。**

---

## 2. Principal 模型

架构至少要能够表达以下 principal：

| Principal | 说明 | 典型 Authority |
| --- | --- | --- |
| Human | 产品/项目真实人员 | Product Decision、Human Acceptance、授权 |
| HyAgent Owner Runtime | 当前 Goal 的负责人运行实体 | 在授权范围内设计、规划、Review、REWORK |
| Human Owner | 人工负责人 | 与项目策略一致的 Owner Authority |
| Executor / Worker | 执行具体 Task 的实体 | bounded mutation / build / test / device action |
| CI / Build principal | 自动构建验证主体 | validation / artifact generation |
| Device principal | 目标设备或设备代理 | device observation / bounded device action |
| Provider principal | GitHub/GitLab 等外部平台身份 | provider-native actions |
| Service principal | HyAgent 内部服务 | internal fact / projection / runtime actions |

一个主体可以承担多个角色，但 Authority 必须显式解析，不能仅根据“这是 Owner Agent”推断。

---

## 3. Authority 层次

Authority 需要至少按以下层次组合：

`Organization Policy → Project Policy → Goal / Slice Authority → Task / Execution Contract → Provider Capability`

### 3.1 高层规则可以收紧

例如组织规定：

- 源码禁止发送到外部模型；
- Production device mutation 必须 Human Decision；
- 某类 repo 不允许 Agent merge。

Project / Task 不得静默放宽这些规则。

### 3.2 Provider permission 不等于 HyAgent Authority

一个 Token 可能有 push 权限，但当前 Task Contract 仍然可以只允许 read-only。

系统必须同时满足：

- external capability exists；
- HyAgent authority allows；
- current contract allows。

---

## 4. 信任区

建议长期架构至少区分以下 trust zone：

```mermaid
flowchart LR
    H[Human Device / Browser]
    C[HyAgent Trusted Core]
    L[Local Source / Build Zone]
    W[Executor / Worker Zone]
    M[External Model Zone]
    P[External Engineering Provider]
    D[Device / Runtime Zone]
    K[External Knowledge / Tool Zone]

    H <--> C
    C <--> L
    C <--> W
    C <--> M
    C <--> P
    W <--> L
    W <--> D
    C <--> K
```

不同部署形态可以合并物理边界，但逻辑 trust boundary 不能消失。

---

## 5. 源码与敏感信息边界

### 5.1 Project Data Class

架构应允许项目给数据分类，例如：

- PUBLIC；
- INTERNAL；
- SOURCE_CONFIDENTIAL；
- SECRET；
- DEVICE_SENSITIVE；
- CUSTOMER_DATA。

具体枚举后续可调整，但必须能驱动 Context 和 Tool policy。

### 5.2 External Model Egress

调用外部模型前必须根据：

- Project policy；
- data class；
- model/provider locality；
- current Task scope；
- required context；

生成允许发送的 Context Snapshot。

源码不允许外发时，可以采用：

- local model；
- local analysis tool；
- derived metadata；
- symbol/interface summary；
- Human/Owner 手工批准的有限片段。

不能以“模型需要上下文”为理由绕过项目边界。

### 5.3 Secret

密钥、Token、密码、私钥等：

- 不进入普通 model context；
- 不记录在 Evidence 文本；
- Tool Runtime 通过受控 credential binding 使用；
- log / telemetry 需要 redaction；
- Executor 不因为拿到 credential 就获得超出 Contract 的 Authority。

---

## 6. Model Trust

外部或本地模型都视为概率性、不完全可信的推理组件。

模型可以：

- 提出设计；
- 提出 Task；
- 生成代码；
- 解释 Evidence；
- 提出 Tool Action。

模型不能直接：

- 产生 Authority；
- 跳过 Execution Contract；
- 把 self-report 变成 Evidence；
- 自动完成 Human Acceptance；
- 自动晋升 Experience Accepted；
- 修改 Project security policy。

模型输出需要通过产品或 ADS Gate 转成正式事实/动作。

---

## 7. Tool / Plugin Trust

Tool Runtime 中每个工具至少需要：

- tool identity；
- capability declaration；
- risk class；
- project allow/deny；
- required credential class；
- local / remote locality；
- output provenance；
- mutation readback capability。

### Tool risk class 示例

仅作为架构语义，不是最终枚举：

- R0：pure read；
- R1：local reversible mutation；
- R2：repository/provider mutation；
- R3：device/runtime mutation；
- R4：production/security/irreversible action。

Risk class 决定：

- 是否需要 explicit Contract；
- 是否需要 readback；
- 是否需要 Owner / Human Decision；
- 是否允许自动 retry。

---

## 8. Worker Trust

Worker 可以在本地、局域网、云端或设备侧运行。

架构不能假设 Worker 天然可信。

Worker 至少需要：

- stable identity；
- capability profile；
- workspace identity；
- current assignment；
- allowed tool set；
- credential scope；
- heartbeat / health；
- result signing/integrity mechanism（具体实现后置）。

### Worker compromise containment

一个 Worker 即使异常，也不应该：

- 扫描其他项目 backlog；
- 获取未分配 repo 的凭据；
- 修改 Goal / Acceptance；
- 提交无 provenance 的 Result；
- 让 stale generation 覆盖 current execution。

---

## 9. Workspace / Source Trust

### 9.1 Workspace identity

所有会产生真实 mutation 的 execution workspace 必须可识别。

需要防止：

- wrong repo；
- wrong worktree；
- wrong branch；
- stale source；
- parallel writer；
- untracked local mutation 污染结果。

### 9.2 One Writer

默认原则：

> 一个 physical mutable workspace 同一时间只有一个 active writer owner。

多 Executor 并行时，应通过：

- separate worktree/workspace；
- provider-side isolated change；
- serialized mutation；

避免同一工作树并发写。

具体隔离实现后续选型。

---

## 10. Provider Trust

Provider 是 external source of truth for provider-native facts，但也可能：

- outage；
- stale API response；
- permission drift；
- webhook delay；
- rate limit；
- partial failure。

因此：

- high-impact mutation 需要 readback；
- provider fact 保存 observed_at；
- provider projection 可标记 stale；
- webhook 只是 signal，不天然等于最终 fact；
- Provider 不可用时根据动作依赖决定 degrade / fail-close。

---

## 11. Device / Runtime Trust

对 Embedded / Industrial / Remote Access 等项目，设备环境是重要事实源。

需要表达：

- device identity；
- hardware / firmware / software version；
- environment profile；
- current connectivity；
- test fixture；
- destructive action permission；
- safety guard；
- observed evidence。

对生产设备：

- 写操作与只读诊断必须分离；
- 自动化必须有 project policy；
- 高风险动作可以强制 Human Decision；
- offline / partial connectivity 需要明确 Result 状态。

---

## 12. Audit Boundary

所有高影响动作至少要能够追溯：

- principal；
- authority source；
- goal/task/execution；
- contract version；
- source baseline；
- tool/provider/device；
- action；
- result；
- evidence；
- readback；
- related decision；
- timestamp。

Audit 是安全和责任事实，不等同普通 debug log。

---

## 13. Local All-in-One 部署

### 目标

尽快形成真实可用 Slice 0，同时满足源码本地化、设备访问和低部署成本。

逻辑上仍保留：

- Workspace；
- Owner Runtime；
- ADS Core；
- Facts；
- Context/Knowledge；
- Tool Runtime；
- Provider Adapter；
- Model Gateway。

物理上可以合并部署。

### 边界

即使同进程，也不能：

- UI 内存直接成为 Authority；
- Model session 直接写 canonical state；
- Tool action 绕过 Contract；
- cache 与 canonical fact 混用。

---

## 14. Team Server 部署

当多个用户/Worker 共享项目时，需要新增：

- central canonical fact service；
- shared identity / policy；
- shared knowledge；
- remote worker registration；
- project isolation；
- centralized audit；
- concurrent Owner/Executor coordination。

Local source workspace 可以继续留在工程师机器，Team Server 不要求所有源码上云。

---

## 15. Enterprise Distributed 部署

只在真实需求出现后引入：

- HA；
- tenant / business unit isolation；
- region boundary；
- enterprise identity federation；
- model gateway isolation；
- large worker fleet；
- policy federation；
- disaster recovery；
- regulated audit retention。

这些不能成为 Slice 0 的基础设施前置。

---

## 16. Local → Team → Enterprise 不变的 Contract

无论部署规模，以下语义必须不变：

- Project / Goal / Task / Execution identity；
- Owner responsibility；
- Design Baseline；
- Execution Contract；
- Result / Evidence；
- Review / Acceptance；
- Provider Binding；
- Authority / Capability；
- Knowledge lifecycle；
- Human Product Acceptance。

如果 Team 版本需要重写这些语义，说明 Local 架构边界设计错误。

---

## 17. Degraded Mode

### 外部模型不可用

可以：

- 切换 allowed model；
- Human Owner 接管；
- 继续 machine validation；
- 继续 read-only Workspace。

不能伪造 Owner output。

### Git Provider 不可用

可以：

- 继续需求/设计；
- 查看 last known provider projection；
- 在 local workspace 继续允许的准备工作（取决于 Contract）。

不能：

- 声称 PR 已创建/已 merge；
- 执行依赖最新 readback 的 destructive mutation。

### Worker 不可用

Owner 可以：

- 重新选择 Executor；
- 等待；
- Human Owner 直接执行（有 capability/authority 时）。

不需要默认升级 Human Decision。

### canonical fact service 不可用

高影响 mutation 默认 fail-closed。

因为无法确认 current Authority / Baseline / Contract。

---

## 18. Threat / Failure Scenarios

Architecture Review 至少验证：

1. Agent 试图扩大 Scope；
2. Worker 拿到过期 Contract；
3. Provider webhook 比 API readback 早/晚；
4. 两个 Executor 同时写同一 workspace；
5. Human 修改 Acceptance 后旧 Execution 仍运行；
6. External model 收到不应外发源码；
7. Tool output 注入错误“已成功”文本；
8. Provider merge succeeded 但 HyAgent readback timeout；
9. Owner session 崩溃后切换模型；
10. Device 断线后部分动作完成；
11. cache 显示 stale Goal state；
12. Candidate Skill 被错误当 Accepted 使用。

每个场景需要明确：detect / prevent / recover / audit。

---

## 19. 架构 Gate 检查

本安全与部署设计在 PASS 前，需要确认：

- Authority 不从 capability 推导；
- secret / source egress 有 Project policy；
- Model / Tool / Worker / Provider 均有独立 trust boundary；
- high-risk mutation 有 readback / audit；
- one-writer 有明确 architecture path；
- stale contract/result 不可覆盖 current state；
- provider outage 与 canonical outage 的处理不同；
- Local 版本可以安全运行而不依赖云端 central control；
- Team 版本可共享事实而不要求源码全部上云；
- Enterprise 扩展不改变 Core semantic。
