# HyAgent 产品概览

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

## 产品定位

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

它解决的不是“怎样让模型多写一些代码”，而是“怎样把 Human 的真实需求稳定地转成可交付的软件工程结果”。

Human 可以从产品和业务语言出发提出需求，不需要先把需求翻译成一串技术任务。负责人负责理解真实目标、形成工程方案、定义验收、分解任务和组织执行；执行者负责有界 Task 的具体落地和验证；负责人基于真实 Change、Validation 和 Evidence 做工程 Review；普通返工在负责人和执行者之间完成；只有真正的产品、范围、架构风险和不可逆事项才请求 Human；最后由 Human 从真实产品效果完成验收。

因此 HyAgent 的产品主链路是：

`Human Intent -> Owner Engineering Translation -> Task Pool -> Executor Delivery -> Owner Review -> Human Product Acceptance -> Experience`

## Human 得到的不是“Agent 输出”，而是完整交付结果

对 Human 来说，理想体验应该接近：

> “我说明要解决的问题和希望看到的效果。HyAgent 的负责人告诉我它怎样理解、准备怎样做。之后普通设计、任务拆分、执行、构建、测试、返工和证据收集由系统内部推进。只有出现真正需要我选方向的问题时才来找我。最后我直接看真实功能或设备效果，决定是否验收。”

这也是 HyAgent 与通用 Coding Agent 最核心的产品差别。

## 三个责任主体

| 角色 | 负责什么 | 不负责什么 |
| --- | --- | --- |
| Human | 需求、业务约束、关键决策、最终产品验收 | 日常任务拆分、Agent 消息中转、普通返工 |
| Owner / 负责人 | 需求理解、工程方案、Task Breakdown、调度、Review、REWORK、工程验收 | 把所有实现细节亲自完成 |
| Executor / 执行者 | 已授权 Task 的实现、调试、构建、测试、验证和 Evidence | 修改产品目标、架构方向和验收标准 |

Owner 和 Executor 是业务责任角色，不是固定 Agent 实例。一个项目可以有多个 Executor，也可以根据任务组合不同专业能力，但完整 Goal 始终需要一个明确负责人。

## 能力底座

HyAgent 的专业能力来自五类长期资产：

- **领域知识**：Qt、Rockchip、流媒体、Web、工业边缘等专业工程知识；
- **专业 Skills**：可以复用并验证的工程方法和操作能力；
- **工程经验**：Pattern、Validation Recipe、Failure Signature 和经过验证的 Experience；
- **项目上下文**：项目架构、模块、规则、ADR、环境、设备和当前 Slice；
- **工具能力**：代码、Git、构建、测试、CI、设备、部署和外部 Provider。

这些能力通过 `Domain × Scenario × Project × Task` 针对当前任务组合，而不是维护一组固定“架构师 Agent / 开发 Agent / 测试 Agent”。

## 产品真正减少的成本

HyAgent 重点减少需求到交付之间的中间成本：

- Human 反复解释项目背景；
- Human 手工拆技术 Task；
- Human 在多个 Agent 之间搬运消息；
- 执行者因缺少项目事实而反复试错；
- Owner 缺少统一 Evidence 难以判断是否做成；
- 相同问题在不同项目中重复诊断；
- “代码完成 / PR 合并”被误认为“产品目标完成”。

## 适用场景

HyAgent 面向需要较强项目上下文、领域知识和验证能力的专业软件工程工作，例如：

- Qt 桌面、嵌入式和跨平台开发；
- Rockchip Linux / OpenWrt 系统开发与调试；
- 多媒体、视频链路和流媒体平台；
- H5 / Vue 工程；
- 数字孪生和工业应用软件；
- ARM64 / Docker / 设备集成 / 离线部署；
- 构建失败、性能退化、运行异常、兼容迁移等复杂诊断任务。

## 当前设计阶段

当前仓库只推进 **HyAgent Business Functional Design V1**。

业务设计必须先把产品定位、责任角色、主运行模型、业务对象、Workspace、业务规则、产品切片和验收方式设计清楚。Business Design Gate 通过后，才进入技术架构和技术选型。

详细设计入口：

- [业务功能设计 V1](business-functional-design.md)
- [Human / Owner / Executor 产品主运行模型](business-operating-model.md)
- [业务规则、Review 与验收设计](business-rules-and-acceptance.md)
- [Engineering Workspace 信息架构](workspace-information-architecture.md)
- [Reference Project Walkthroughs](reference-project-walkthroughs.md)
