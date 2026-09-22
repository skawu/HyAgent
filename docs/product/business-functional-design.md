# HyAgent 业务功能设计方案

> 文档状态：Baseline Draft  
> 当前项目阶段：ADS  
> 长期产品目标：HyAgent  
> 关联基线：Issue #2

## 1. 文档目的

本文定义 ADS 后续演进为 HyAgent 的长期业务目标、产品边界、核心用户价值、业务能力模型和阶段性功能边界。

当前仓库名称仍为 **ADS**，当前开发范围仍限定为 ADS Core；但所有新增设计必须能够自然演进到 HyAgent，不允许形成只能服务 Huayan 单项目、GitHub 单平台或某一种 Agent 产品的临时架构。

---

## 2. 产品定位

HyAgent 不是 Codex、CodeBuddy、OpenCode、Qoder 一类“尽可能适用于所有软件项目”的通用 Coding Agent，也不是“高级软件工程师 Agent”“架构师 Agent”“测试工程师 Agent”等按职责角色划分的通用角色型 Agent。

HyAgent 定位为：

> **基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的专业工程智能体平台。**

HyAgent 的核心竞争力不应建立在某个固定大模型或某个通用 Agent Loop 上，而应建立在以下长期资产之上：

- ADS Core：确定性工程治理；
- Domain Packs：专业领域知识包；
- Scenario Profiles：具体工程场景配置；
- Skills：可复用工程能力；
- Patterns：已验证设计模式；
- Validation Recipes：验证方法；
- Failure Signatures：失败模式与排障经验；
- ADR / Decisions：关键工程决策及依据；
- Project Profiles：项目差异与约束；
- Experience Registry：跨项目工程经验；
- Eval / Conformance Cases：防回归和可移植性验证资产。

---

## 3. 核心设计思想

### 3.1 从“通用角色”转向“领域解决方案”

HyAgent 不预设大量人格化角色，而围绕具体技术领域和工程问题组织能力。

示例领域：

- Qt 桌面软件开发；
- Qt 嵌入式软件开发；
- Qt 跨平台软件开发；
- Qt/QML UI 工程；
- Rockchip 系统开发；
- Rockchip 系统调试；
- Rockchip 多媒体开发；
- Rockchip NPU/AI 部署；
- H5/Vue 前端软件开发；
- 数字孪生软件开发；
- 流媒体平台开发；
- 工业边缘软件开发。

这些不是固定 Agent 实例，而是 Domain Pack 与 Scenario Profile 的组合来源。

### 3.2 Agent 以任务为单位动态组合

HyAgent 的核心组合模型为：

`Domain × Scenario × Project × Task`

例如：

> “修复 RK3588 Linux 下 Qt 6.8 QML 视频窗口运行一段时间后花屏。”

系统应组合：

- Qt Domain Pack；
- Rockchip Domain Pack；
- Multimedia Domain Pack；
- Qt Embedded Scenario；
- Rockchip Debugging Scenario；
- 当前 Project Profile；
- 当前 Task / Issue；
- 与问题匹配的 Skills、Failure Signatures 和 Validation Recipes。

最终形成当前任务专用的专业工程 Agent，而不是调用一个固定“高级工程师 Agent”。

### 3.3 确定性治理与概率性推理解耦

HyAgent 必须坚持：

- **ADS Core 决定什么允许发生、任务处于什么状态、什么证据有效、什么时候算完成；**
- **Agent Runtime 决定如何理解问题、如何分析、如何设计、如何实现和如何调试。**

任何 LLM/Agent 都无权自行宣告任务完成。完成必须由 ADS Gate + Evidence + Acceptance 判定。

---

## 4. 目标用户与典型使用方式

### 4.1 目标用户

- 软件研发工程师；
- 嵌入式工程师；
- Qt/C++ 工程师；
- Rockchip/Linux 工程师；
- 前端工程师；
- 技术负责人；
- 项目 Owner；
- 需要复用组织工程经验的研发团队。

### 4.2 典型使用方式

用户不需要先选择“架构师/开发/测试”角色，而是进入某个项目并提交真实工程任务：

- 修复 Bug；
- 实现 Feature；
- 完成跨平台适配；
- 调试板端系统；
- 诊断性能问题；
- 修改构建系统；
- 完成代码重构；
- 做兼容性迁移；
- 分析 CI/Build 失败；
- 生成并验证工程变更。

HyAgent 根据任务自动判断需要哪些领域能力和 Skills，并受 ADS Core 持续约束。

---

## 5. 七大业务能力域

## 5.1 Engineering Workspace

作为项目和任务的统一工作空间，提供：

- 项目接入与 Project Profile；
- 项目技术栈和模块识别；
- Work Item / Task 管理；
- Change Request 状态；
- 执行阶段和 Gate 状态；
- Evidence 展示；
- Human Decision 请求；
- 历史任务与执行轨迹；
- Skill / Domain 使用情况；
- Experience 产出情况。

Workspace 不是“聊天窗口的包装”。聊天只是其中一种交互方式，核心对象必须是 Project、Task、Execution、Evidence 和 Experience。

## 5.2 Domain Engineering

负责组织专业工程知识。首批建议领域：

### Qt

- Desktop；
- Embedded；
- Cross-platform；
- QML；
- Qt/C++ Architecture；
- Packaging / Deployment。

### Rockchip

- BSP；
- Linux；
- OpenWrt；
- System Development；
- System Debugging；
- Multimedia；
- NPU；
- Deployment。

### Web

- H5；
- Vue；
- Frontend Architecture；
- Packaging / Deployment。

### Digital Twin

- Scene / Model；
- Runtime；
- Data Binding；
- Visualization；
- Industrial Interaction。

### Streaming Media

- RTSP；
- GB28181；
- ZLMediaKit；
- SRS；
- Video Storage；
- Edge Video。

### Industrial Edge

- ARM64；
- Docker；
- Device Integration；
- Edge Deployment；
- Offline Deployment。

## 5.3 Skill System

Skill 是 HyAgent 的一级工程资产，不是简单 Prompt。

每个 Skill 至少包含：

- Identity；
- Version；
- Domain；
- Scenario；
- Applicability；
- Prerequisites；
- Inputs；
- Procedure；
- Required Tools；
- Validation；
- Evidence；
- Known Failures；
- Provenance；
- Confidence；
- Lifecycle。

示例：

- `qt.qml.import-debugging`；
- `qt.cmake.cross-platform`；
- `qt.non-qt-backend-isolation`；
- `rockchip.dts-debugging`；
- `rockchip.mpp-decoding-debug`；
- `rockchip.rga-debugging`；
- `cmake.link-dependency-analysis`；
- `linux.runtime-dependency-check`。

## 5.4 Project Intelligence

通过 Project Profile 表达项目差异，而不是将项目细节硬编码进 ADS Core。

Project Profile 至少描述：

- Project Identity；
- Repository Topology；
- Provider Bindings；
- Architecture；
- Modules；
- Technology Stack；
- Toolchain；
- Build / Test；
- CI；
- Security Policy；
- Development Policy；
- Validation Policy；
- Enabled Domain Packs；
- Enabled Skills；
- Local Rules；
- Context Sources；
- Compatibility。

## 5.5 Engineering Execution

未来 HyAgent Runtime 负责：

1. Goal Understanding；
2. Context Assembly；
3. Domain Selection；
4. Skill Discovery / Selection；
5. Planning；
6. Action Proposal；
7. Tool Execution；
8. Observation；
9. Validation；
10. Retry / Replan；
11. Evidence Production。

所有实际修改动作必须经过 ADS Control Plane 的 Runtime Gate。

## 5.6 ADS Engineering Governance

ADS Core 负责所有项目和 Agent 共享的确定性治理：

- Task Model；
- State Machine；
- Authority；
- Claim / Lease；
- Change Identity；
- Execution Contract；
- Gate；
- Policy；
- Evidence；
- Review；
- Acceptance；
- Release；
- Exactly-once / idempotency 等执行一致性要求。

原则：

> Agent 决定“怎么做”；ADS 决定“是否允许这样做”和“是否真的完成”。

## 5.7 Experience System

任务结束后，系统应从执行轨迹中形成可治理的经验候选，而不是简单保存聊天记录。

知识对象包括：

- Rule；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- ADR / Decision；
- Task Template。

经验生命周期至少包括：

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

以及 `REJECTED`。

一次成功不等于组织经验。只有经过验证、Replay 或跨项目复用后，才可以晋升为 ACCEPTED。

---

## 6. Provider 与平台差异的业务边界

GitHub、GitLab、GitCode 等平台差异不能只视为 MCP 问题。

HyAgent/ADS 需要统一的软件工程语义：

- Repository；
- WorkItem；
- WorkQueue；
- ChangeSet；
- ChangeRequest；
- Review；
- ValidationRun；
- Artifact；
- Release。

GitHub PR、GitLab MR、GitCode PR 都只是 `ChangeRequest` 的 Provider Binding。

MCP、REST API、CLI、SDK 只是 Provider Runtime 使用的 Transport，不应决定 ADS 的核心业务模型。

---

## 7. 与通用 Coding Agent 的差异

| 维度 | 通用 Coding Agent | HyAgent 目标 |
|---|---|---|
| 目标 | 广泛适配软件开发 | 深入具体工程领域 |
| 组织方式 | 通用 Agent / 角色 | Domain × Scenario × Project × Task |
| 项目经验 | 主要靠上下文/记忆 | 结构化 Experience Registry |
| Skills | 通用或临时 | 有 Schema、版本、验证、生命周期 |
| 完成判定 | Agent/用户判断 | ADS Gate + Evidence + Acceptance |
| 平台接入 | 工具集成 | Provider-neutral semantic + Runtime |
| 模型 | 常与产品绑定 | Model Gateway，可替换 |
| 核心资产 | Agent Harness | ADS + Domain Packs + Skills + Experience |

---

## 8. 产品演进阶段

### 阶段 A：ADS 独立化

只完成确定性工程治理、跨项目语义、Project Profile、Knowledge/Skill Contract、Conformance 和迁移。

### 阶段 B：ADS Standalone Baseline

Huayan、HyRemoteView、异构 Reference Consumer 均在不修改 ADS Core 的情况下通过 Conformance。

### 阶段 C：HyAgent 0.1

首个专业领域建议选择 Qt Cross-platform Engineering，验证：

- ADS Core；
- Qt Domain Pack；
- Qt Skills；
- Project Profile；
- Agent Runtime；
- Model Gateway；
- Tool Runtime。

### 阶段 D：HyAgent 0.2

引入 Rockchip System Development / Debugging，验证多 Domain 组合，例如 `Qt Embedded + Rockchip Debugging`。

### 阶段 E：HyAgent 0.3

引入 Experience Promotion、Cross-project Skill Reuse、Failure Signature Reuse 和自动 Skill Selection。

---

## 9. 当前阶段非目标

ADS 当前阶段不实现：

- LLM；
- Agent Planner；
- Agent Loop；
- Multi-Agent；
- Subagent；
- Model Router；
- MCP Client Runtime；
- Vector Memory；
- 自动 Skill 选择；
- 自动 Experience 提炼；
- Agent UI；
- “高级工程师/架构师”等角色型 Agent。

这些能力属于后续 HyAgent Runtime，不应拖慢 ADS 当前独立化和收口。

---

## 10. 成功标准

长期成功不以“Agent 能写代码”作为判断，而应至少体现：

- First-pass Acceptance Rate 提升；
- Scope Drift Rate 降低；
- Human Intervention 降低；
- Policy Violation 降低；
- Invalid Completion 接近 0；
- Evidence Completeness 提升；
- Cross-project Transfer 成功率提升；
- 已验证 Skill / Pattern / Failure Signature 持续积累；
- 模型替换不会导致组织工程知识丢失。

最终目标是把特定工程领域优秀工程师长期积累的方法、工具、知识和经验，转化成可复用、可验证、可持续演进的软件工程能力。