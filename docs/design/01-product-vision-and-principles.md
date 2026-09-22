# 01 — 产品愿景与设计原则

## 1. 产品定义

HyAgent 是面向专业软件工程场景的工程智能体平台。它的目标不是替代 IDE，也不是把“写代码”包装成聊天，而是把一个真实工程任务从需求理解、上下文装配、领域能力选择、受控执行、验证、证据、评审到经验沉淀形成完整闭环。

面向的典型工作包括：

- Qt/C++ 桌面与嵌入式开发；
- Rockchip Linux / OpenWrt / 多媒体 / NPU 工程；
- Web/Vue 工程；
- 流媒体平台；
- 工业边缘部署；
- 构建、发布、跨平台适配、性能诊断和系统调试。

HyAgent 的核心组合模型：

`Domain × Scenario × Project × Task`

Domain 提供专业知识，Scenario 约束工程情境，Project 提供真实项目边界，Task 决定本次工作的目标和上下文。

## 2. 目标用户

主要用户不是“提示词工程师”，而是：

- 软件与嵌入式工程师；
- 技术负责人、架构负责人；
- 项目 Owner；
- 平台研发与 DevOps/SRE；
- 需要沉淀和复用组织工程经验的研发团队。

用户看到的应该是 Project、Task、Change、Validation、Evidence 和 Decision，而不是模型内部的思维过程。

## 3. 用户价值

```mermaid
flowchart LR
    I[真实工程问题] --> P[项目与领域上下文]
    P --> X[受控执行]
    X --> V[验证与证据]
    V --> A[评审与验收]
    A --> K[可复用经验]
    K -.提升下一次任务质量.-> P
```

价值由四件事构成：

1. **更快进入有效工作状态**：自动收集项目、领域、历史决策和相关代码上下文；
2. **减少无效试错**：复用已验证 Skill、Failure Signature、Validation Recipe；
3. **降低自动化风险**：所有高风险 mutation 都受 Authority、Policy、Contract 和 Gate 约束；
4. **让经验可积累**：任务结果不是一段聊天，而是可检索、可验证、可复用的工程资产。

## 4. 产品边界

HyAgent 不把以下能力当作核心差异点：

- 单一模型的推理能力；
- 单一 Provider 的 API 包装；
- 固定“架构师/开发/测试”角色列表；
- 依赖超长 Prompt 维持状态；
- 用聊天记录代替项目事实。

这些能力可以使用，但必须处于可替换层。

## 5. 设计原则

### 5.1 系统完整设计，垂直切片交付

最终架构先设计完整，实施不按“先做完所有 Core 再做 UI”的水平方式推进。每个阶段必须交付真实用户可完成任务的版本。

### 5.2 确定性控制与概率性推理解耦

Agent 可以分析和提出行动；是否允许行动、证据是否有效、工作是否完成，由 Engineering Control Plane 决定。

### 5.3 本地优先

源码、凭据、构建环境和设备通常在本地或企业网络。HyAgent 默认把源码留在项目定义的信任边界内；远程模型只能获得 Policy 允许的最小上下文。

### 5.4 Provider 和模型可替换

GitHub、GitLab、GitCode、Jira、Jenkins、MCP、模型 Provider 都是 Adapter。产品语义不得绑定它们。

### 5.5 可观察、可回放、可审计

关键动作必须留下结构化事件、Evidence 和 Decision provenance。失败能够重放，结果能够解释来源。

### 5.6 模块化单体优先

初期 Control Plane 采用模块化单体，避免过早微服务化；边界按 Ports & Adapters 设计，规模、隔离或独立扩容成为真实需求后再拆服务。

### 5.7 兼容性是一等设计对象

Project Profile、Execution Contract、Provider Contract、Knowledge Object 和 Runtime API 全部版本化。升级必须有 Compatibility Matrix 和 Migration Rule。

## 6. 最终产品形态

```mermaid
flowchart TB
    subgraph Client[用户入口]
        UI[Web Workspace]
        CLI[CLI]
        IDE[IDE Integration]
    end

    subgraph Platform[HyAgent Platform]
        WS[Workspace Service]
        CP[Engineering Control Plane]
        AR[Agent Runtime]
        CX[Context & Composition]
        KG[Domain / Skill / Experience]
        MG[Model Gateway]
        TR[Tool Runtime]
        PR[Provider Runtime]
    end

    subgraph World[工程环境]
        SRC[Source Repositories]
        CI[CI / Build]
        DEV[Devices / Edge]
        EXT[GitHub / GitLab / Jira / Jenkins]
    end

    Client --> WS
    WS --> CP
    WS --> AR
    AR --> CX
    CX --> KG
    AR --> MG
    AR --> CP
    CP --> TR
    TR --> SRC
    TR --> CI
    TR --> DEV
    TR --> PR
    PR --> EXT
```

最终用户感知到的是一个“工程工作空间”：项目事实、任务、执行、证据、变更、评审、知识和自动化在同一语义体系中工作。
