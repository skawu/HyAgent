# ADS

> 当前阶段：**ADS Core 独立化与收口**  
> 长期目标：演进为 **HyAgent** —— 面向具体软件工程领域的专业工程解决方案平台。

ADS 从 Huayan 项目中孵化。当前仓库用于完成 ADS 从 Huayan 内部开发治理体系向独立工程核心的迁移，并为后续 HyAgent 建设提供确定性治理、跨项目工程语义、项目画像与结构化工程知识底座。

## 1. 当前阶段定位

当前项目名称仍为 **ADS**。本阶段不实现通用 Coding Agent，也不实现“高级软件工程师/架构师”等角色型 Agent；所有架构设计以未来 **HyAgent** 为目标，但开发范围严格限定在 ADS Core 所需的确定性能力。

ADS 当前目标：

> **成为独立于项目、独立于 Provider、独立于 Executor，并可机器验证的软件工程治理与知识核心。**

后续待 ADS Core 成熟、跨项目 Conformance 通过并进入 Agent Runtime/Domain Engineering 实施阶段后，再择机将项目名称从 ADS 演进为 HyAgent。

## 2. HyAgent 长期目标

HyAgent 不复制 Codex、CodeBuddy、OpenCode、Qoder 等通用 Coding Agent。

HyAgent 采用：

`Domain × Scenario × Project × Task`

动态组合专业工程能力，面向：

- Qt 桌面软件开发；
- Qt 嵌入式软件开发；
- Qt 跨平台软件开发；
- Rockchip 系统开发；
- Rockchip 系统调试；
- 数字孪生软件开发；
- H5/Vue 前端开发；
- 流媒体平台开发；
- 工业边缘软件开发；
- 后续其他专业工程领域。

HyAgent 的长期核心资产不是某一个模型，而是：

- ADS Core；
- Domain Packs；
- Scenario Profiles；
- Skills；
- Patterns；
- Validation Recipes；
- Failure Signatures；
- ADR / Decisions；
- Project Profiles；
- Experience Registry；
- Eval / Conformance Cases。

## 3. ADS 与 HyAgent 的边界

### ADS 当前负责

- Generic Work Model；
- State Machine；
- Authority；
- Task / Claim / Lease；
- Execution Contract；
- Runtime Gate / Policy；
- Evidence；
- Review / Acceptance；
- Provider-neutral Semantic Contract；
- Project Profile；
- Knowledge / Skill Contract；
- Experience Lifecycle；
- Version / Compatibility；
- Conformance；
- Standalone Packaging；
- Huayan → ADS Migration。

### 后续 HyAgent 负责

- Agent Runtime；
- Model Gateway；
- Composition Engine；
- Context Engine；
- Skill Engine；
- Experience Engine；
- Provider Runtime；
- Tool Runtime；
- MCP Client；
- Domain Pack Runtime；
- 自动 Domain/Skill 选择与组合。

核心原则：

> **Agent 决定“怎么做”；ADS 决定“是否允许这样做”和“是否真的完成”。**

## 4. 核心文档

- [HyAgent 业务功能设计方案](docs/product/business-functional-design.md)
- [HyAgent 目标技术架构方案](docs/architecture/technical-architecture.md)
- [ADS 当前阶段收口范围与 Huayan → ADS 迁移方案](docs/roadmap/ads-stage-scope-and-migration.md)

当前首个正式基线任务：Issue #2。

## 5. 当前开发原则

在 ADS Standalone Baseline 完成前，所有新增工作必须先分类：

- 多项目、多 Provider、多 Executor 都需要的确定性工程能力 → **ADS Core**；
- 项目特有能力 → **Project Profile / Project Rules / Project Skills**；
- GitHub/GitLab/GitCode 等平台实现差异 → **Provider Binding / Provider Runtime**；
- LLM、Agent planning、自动 Skill 选择、Model Gateway 等智能执行能力 → **HyAgent Backlog**。

默认禁止因为 Huayan 的局部需求继续扩大 ADS Generic Core。

## 6. 当前迁移目标

迁移顺序：

1. M0 — Freeze Boundary；
2. M1 — Core Extraction；
3. M2 — Huayan Consumerization；
4. M3 — HyRemoteView Acceptance；
5. M4 — Heterogeneous Consumer；
6. M5 — ADS Standalone Release。

ADS Standalone Baseline 只有在 Huayan、HyRemoteView 和异构 Reference Consumer 都能在 **零修改 ADS Generic Core** 的前提下通过 Conformance 后才算完成。
