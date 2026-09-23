# HyAgent 技术架构设计

> 当前状态：ACTIVE / Architecture Design V1  
> 产品基线：`docs/product/hyagent-product-design-v1.md`  
> Product Design Gate：PASS WITH P1 CONTINUATION  
> 技术选型：HOLD

本目录承载 HyAgent 技术架构设计。架构设计只回答“怎样承载已经通过的产品能力”，不使用具体技术栈反向定义产品。

## Human 主入口

| 文档 | 用途 |
| --- | --- |
| [HyAgent 技术架构设计 V1](hyagent-technical-architecture-v1.md) | 当前技术架构主文档，定义系统边界、逻辑分层、事实架构、运行时、集成、安全、部署与演进 |
| [架构需求追溯矩阵](architecture-requirements-traceability.md) | 把产品设计中的稳定要求逐项映射到架构责任，防止技术设计脱离业务 |
| [Canonical Facts 与状态模型](canonical-facts-and-state-model.md) | 定义 canonical fact、provider readback、projection、cache、telemetry、provenance 和多生命周期边界 |
| [运行时与执行架构](runtime-and-execution-architecture.md) | 定义 HyAgent Owner Runtime、ADS Core、Executor/Worker、Execution Contract、Result/Evidence、REWORK 等运行链路 |
| [安全、信任与部署边界](security-trust-and-deployment-boundaries.md) | 定义 principal、authority、source/model/tool/provider/device 信任边界和 Local/Team/Enterprise 演进 |

## 架构设计原则

1. 产品事实先于技术方案；
2. ADS 是 Engineering Governance Core，不是整个 HyAgent；
3. Owner responsibility 与具体 Agent/Model/Session 解耦；
4. canonical facts 与 provider state、projection、cache、telemetry 分离；
5. Goal / Task / Execution / Change / Validation / Evidence / Review / Delivery / Acceptance 保持独立对象与生命周期；
6. Authority 与 Capability 分离；
7. Provider-neutral semantic 与具体 Provider Binding 分离；
8. Chat / Prompt 不作为唯一事实库、Authority 或执行契约载体；
9. 关键 mutation / stale state / identity / evidence 边界 fail-closed；
10. 系统面向最终目标完整设计，实现按真实可用垂直切片演进。

## 当前明确不决定

Architecture Design V1 在 Gate 前不锁定：

- 编程语言和框架；
- 数据库；
- HTTP / RPC / Event 技术；
- 消息总线与 workflow engine；
- Model / Agent SDK；
- Kubernetes；
- 具体 policy / observability / identity 产品；
- vector database。

这些只有在架构需求、边界和运行模型稳定后才进入 Technology Selection。

## 历史架构文档

`technical-architecture.md` 是 ADS 阶段的历史目标架构草案，保留作为 research input。其 Composition / Context / Control Plane / Provider / Evidence / Experience 等长期方向仍有参考价值，但其中 ADS-stage 状态机、模块命名和部分执行假设不能直接作为当前 canonical architecture。
