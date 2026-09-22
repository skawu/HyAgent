# 11 — Engineering Workspace 与用户工作流

## 1. 产品入口

HyAgent 的主要产品形态是 Engineering Workspace，而不是聊天窗口。用户围绕 Project、Task、Execution、Change、Evidence 和 Knowledge 工作；对话是任务中的一种交互方式。

```mermaid
flowchart TB
    HOME[Home / Project List] --> PROJ[Project Workspace]
    PROJ --> TASK[Task Workbench]
    TASK --> PLAN[Plan & Context]
    TASK --> RUN[Execution]
    TASK --> CHANGE[Changes]
    TASK --> EVID[Validation & Evidence]
    TASK --> DEC[Decisions]
    PROJ --> KNOW[Project Knowledge]
    PROJ --> OPS[Workers / Providers / Runtime]
    PROJ --> SET[Project Settings]
```

## 2. 顶层信息架构

### Home

- 最近项目；
- 当前任务；
- Human Decision Inbox；
- 运行中的 Execution；
- 失败/阻塞；
- 最近验收与发布。

### Project Workspace

- Overview；
- Work / Task；
- Changes；
- Executions；
- Evidence；
- Knowledge；
- Architecture / ADR；
- Runtime / Workers；
- Settings / Profile。

### Task Workbench

Task Workbench 是核心工作面：

```text
Goal / Acceptance
Context / Architecture
Plan
Execution timeline
Changes
Validation
Evidence
Review / Decision
Conversation
```

Conversation 不拥有独立事实；聊天中形成的决定必须落到 Decision/ADR/Contract/Task 对象。

## 3. Task Workbench 布局建议

```mermaid
flowchart LR
    subgraph Left[导航]
      A[Task Overview]
      B[Context]
      C[Changes]
      D[Evidence]
      E[History]
    end

    subgraph Center[主工作区]
      F[Plan / Diff / Logs / Report]
    end

    subgraph Right[协作与控制]
      G[Conversation]
      H[Runtime State]
      I[Policy / Gate]
      J[Human Decision]
    end

    Left --> Center
    Right --> Center
```

Workspace 需要允许用户在“代码变化、执行状态、验证结果、Agent 解释”之间快速切换，不要求用户从长对话中寻找事实。

## 4. Human Decision Inbox

只有真正需要人做产品、架构、风险、权限或不可逆操作决策时进入 Inbox。

Decision Card 至少显示：

- 问题；
- 为什么需要 Human；
- 现有事实 / Evidence；
- 选项；
- 影响；
- 系统建议；
- 决策后会继续哪些 Execution。

普通构建失败、可恢复工具错误、REWORK 不进入 Inbox。

## 5. Execution Timeline

```mermaid
sequenceDiagram
    participant U as User
    participant A as Agent Runtime
    participant C as Control Plane
    participant W as Worker

    U->>A: Start task
    A->>C: Plan / action proposal
    C->>W: Authorized execution
    W-->>C: progress / evidence
    C-->>U: live execution state
    W-->>C: result
    C-->>U: review-ready
    U->>C: accept / decision when required
```

Timeline 显示的是可审计事件，不显示模型私有思维链。

## 6. Knowledge Workspace

用户可以浏览：

- Domain Packs；
- Skills；
- Patterns；
- Failure Signatures；
- Validation Recipes；
- ADR；
- Experience Candidates。

每个对象显示版本、适用范围、来源、验证状态和使用历史。

## 7. Project Onboarding

首次接入项目不要求用户填写大量表单。

流程：

```text
Select repository/workspace
-> detect repository facts
-> propose Project Profile
-> user confirms security / build / provider / authority boundaries
-> run read-only conformance
-> create first usable task
```

自动检测结果是 Candidate；用户确认或项目配置才成为 Project Truth。

## 8. Runtime / Worker 管理

Workspace 提供：

- registered workers；
- workspace identity；
- capabilities；
- health / version；
- active execution；
- tool inventory；
- model/provider availability。

用户不需要手工复制长初始化 Prompt 来 provision Worker。

## 9. CLI / IDE

Web Workspace 是完整入口，但 CLI 与 IDE 是一等客户端：

- CLI 适合初始化、验证、headless automation；
- IDE 适合当前文件、diff、诊断和 task context；
- Web 适合项目全局、运行态、Evidence、Knowledge 和治理。

三者共享 API 和 Core semantics，不分别实现业务逻辑。

## 10. 设计验收

Workspace 设计成功的判断不是“页面多”，而是用户能够：

1. 进入项目后快速知道当前应关注什么；
2. 从 Task 看到目标、执行、变更、验证和验收的完整链路；
3. 不依赖聊天历史恢复关键事实；
4. Human Decision 少而清晰；
5. 工程经验能从任务自然进入 Knowledge；
6. 同一信息在 Web/CLI/IDE 中保持一致语义。
