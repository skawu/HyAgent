# HyAgent

HyAgent 是面向专业软件工程场景的工程智能体平台。它把项目规则、领域知识、工具链、模型能力和执行过程组织成可审计、可验证、可复用的工程系统，而不是把工程活动压缩成一次聊天或一次代码生成。

当前仓库从原 ADS 项目升级而来。**HyAgent 是产品名称；原 ADS 能力保留为 HyAgent 内部的 Engineering Control Plane（工程控制平面）**，负责权限、执行合同、策略、证据、评审、验收和发布等确定性治理。

## 产品目标

HyAgent 面向真实工程任务工作：缺陷修复、功能实现、跨平台适配、系统调试、构建与发布、设备侧诊断、性能分析和工程迁移。

它采用以下组合模型：

`Domain × Scenario × Project × Task`

同一个 HyAgent Runtime 可以按任务组合 Qt、Rockchip、Multimedia、Web、Industrial Edge 等领域能力，而不是维护大量固定“角色 Agent”。

## 系统结构

```mermaid
flowchart TB
    U[Engineer / Tech Lead / Project Owner] --> W[Engineering Workspace]
    W --> C[Composition & Context]
    C --> R[Agent Runtime]
    R --> P[Engineering Control Plane]
    P --> T[Tool Runtime]
    T --> X[Local Workspace / CI / Device / Provider]
    X --> E[Evidence & Result]
    E --> P
    E --> K[Experience System]
    K --> C
```

核心边界：

- Agent Runtime 负责分析、规划、推理和行动建议；
- Engineering Control Plane 决定某个行动是否被授权、需要什么验证、结果是否可以被接受；
- Tool Runtime 负责文件、Git、构建、测试、设备、部署及外部系统操作；
- Domain / Skill / Experience 是可版本化工程资产，不以聊天记录代替。

## 设计原则

1. **系统完整设计，产品垂直切片交付。** 先明确最终目标、核心对象和边界，再按真实可用场景逐步实现。
2. **Authority 与 Capability 分离。** 能调用某个工具不代表有权执行该动作。
3. **Provider-neutral。** GitHub、GitLab、GitCode、Jira、Jenkins、MCP 等通过 Adapter/Binding 接入，不进入核心业务语义。
4. **Local-first，允许受控远程能力。** 项目可声明源码、凭据和模型调用的数据边界。
5. **Evidence-driven。** 关键结论必须能回到工具、Provider、Runtime 或 Human 的可追溯事实。
6. **模块化单体优先，分布式按需演进。** 早期避免为“微服务完整”付出不必要复杂度，同时保持 Port/Adapter 边界。
7. **协议和契约先于实现。** Schema、API、Event、Policy 和 Package 都要版本化。

## 设计文档

系统设计入口：[`docs/design/README.md`](docs/design/README.md)

当前设计基线覆盖：

- 产品愿景与边界；
- 总体架构与运行链路；
- Engineering Control Plane；
- Agent Runtime / Context / Model Gateway；
- Domain / Skill / Experience；
- Provider / Tool / Integration；
- Security / Reliability / Observability；
- 数据、协议和技术路线；
- 部署、扩展和兼容性；
- 可用版本与演进路线。

## 当前阶段

当前优先级是**完成 HyAgent System Design Baseline V1**。在设计 Gate 通过前，不进行大规模 Huayan ADS Core 搬运；Huayan 的现有实现作为 provenance、实验结果和可复用候选，而不是目标架构的默认答案。
