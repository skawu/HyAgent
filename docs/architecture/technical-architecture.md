# 历史架构草案：ADS 阶段目标技术架构

> 状态：**LEGACY / RESEARCH INPUT**  
> 当前 canonical architecture：[`HyAgent 技术架构设计 V1`](hyagent-technical-architecture-v1.md)  
> 说明：本文件原为 ADS 阶段的《HyAgent 目标技术架构方案》。产品设计 V1 已于 Human Product Design Gate 通过后重新进入架构设计，因此旧文件不再作为当前架构 Authority。

## 保留价值

历史设计中以下方向继续作为当前架构研究输入：

- 确定性 Engineering Governance 与概率性 Agent 推理解耦；
- ADS Control Plane / Engineering Governance Core；
- Provider-neutral semantic；
- Project Profile；
- Composition / Context；
- Tool Runtime；
- Model Gateway；
- Evidence / Experience；
- Local / external model 混合部署思路。

## 已被当前产品设计修正的部分

不能直接继续使用的旧假设包括：

- “当前项目阶段仍是 ADS”；
- 以单一 Task State Machine 承载完整工程生命周期；
- Owner 只是 Planner/Agent Runtime 的隐式能力；
- Requirement Understanding、Design Baseline、Delivery 不是一级产品事实；
- Worker Acquisition 可以代表唯一执行模型；
- GitHub / Issue / PR 可以承担过多 canonical state；
- Chat / long prompt 可长期充当 Contract / Authority transport；
- 从已有 ADS 模块直接反推 HyAgent 目标架构。

## 当前架构设计入口

请以以下文件为准：

1. [`README.md`](README.md)
2. [`hyagent-technical-architecture-v1.md`](hyagent-technical-architecture-v1.md)
3. [`architecture-requirements-traceability.md`](architecture-requirements-traceability.md)
4. [`canonical-facts-and-state-model.md`](canonical-facts-and-state-model.md)
5. [`runtime-and-execution-architecture.md`](runtime-and-execution-architecture.md)
6. [`security-trust-and-deployment-boundaries.md`](security-trust-and-deployment-boundaries.md)

旧完整内容仍可通过 Git 历史读取，不在当前文档树中与新架构并列维护，以避免形成两套架构事实。
