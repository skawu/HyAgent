# HyAgent 产品概览

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

## 产品定位

HyAgent 是一款面向软件研发的 AI 应用，能够组织和管理多个 AI 助手组成协作团队，帮助用户完成从需求分析、产品设计、软件开发、测试验证到产品交付的全过程，让软件研发变得更加智能、高效和简单。

它解决的不是“怎样让模型多写一些代码”，而是“怎样把 Human 的真实需求稳定地转成可交付、可验证、可审查、可最终验收的软件工程结果”。

Human 可以从业务语言和真实使用问题出发，不需要先把需求翻译成一串技术任务。负责人（Owner）负责系统理解需求、描绘用户场景、形成当前完整设计、制定工程方案、定义验收、分解任务并组织执行；执行者（Executor）负责明确范围内的具体落地和验证；负责人基于真实变更、验证和证据做工程审查；普通返工在负责人和执行者之间完成；只有真正的产品、范围、架构风险和不可逆事项才请求 Human；最后由 Human 从真实产品效果完成最终验收。

## HyAgent 解决的关键不是“写代码”，而是“把需求做成”

复杂软件工程中，真正困难的部分往往发生在编码之前和编码之后。

Human 通常不会一次性给出完整规格，而是逐步表达：

- 一个想实现的功能；
- 一个现场问题；
- 一段对现有产品的不满意；
- 一个使用示例；
- 对某个设计的纠正；
- 一个不能违反的业务原则。

负责人不能采用“Human 说一点，我就补一点文档”的方式。

HyAgent 要形成的工作方式是：

`Human 需求 → 需求发现 → 整体业务理解 → 用户场景综合 → Design Baseline → 工程方案 → 任务与执行 → 工程审查 → Human 最终验收`

聊天只是需求证据，不是最终需求模型，也不是正式设计文档。

## Human 得到的是完整交付结果

理想体验应该接近：

> “我说明要解决的问题和希望看到的效果。HyAgent 的负责人先告诉我它怎样理解用户、场景、边界和最终验收，再形成完整设计和工程方案。之后普通任务拆分、执行、构建、测试、返工和证据收集由系统内部推进。只有出现真正需要我选方向的问题时才来找我。最后我直接看真实功能、界面或设备效果，决定是否验收。”

这也是 HyAgent 与通用 Coding Agent 最核心的产品差别。

## 三个责任主体

| 责任主体 | 负责什么 | 不负责什么 |
| --- | --- | --- |
| Human | 需求、业务约束、关键决策、最终产品验收 | 日常任务拆分、Agent 消息中转、普通返工 |
| 负责人（Owner） | 需求理解、场景综合、Design Baseline、工程方案、任务分解、调度、工程审查、REWORK、工程验收 | 把所有实现细节亲自完成 |
| 执行者（Executor） | 已授权任务的实现、调试、构建、测试、验证和证据 | 修改产品目标、架构方向和验收标准 |

负责人和执行者是业务责任角色，不是固定 Agent 实例。一个项目可以有多个执行者，负责人也可以直接完成简单工作，但完整 Goal 始终需要一个明确负责人。

## 专业能力来自长期工程资产

HyAgent 的专业能力来自五类长期资产：

- **领域知识**：Qt、Rockchip、流媒体、Web、工业边缘等专业工程知识；
- **专业 Skills**：可以复用并验证的工程方法和操作能力；
- **工程经验**：Pattern、Validation Recipe、Failure Signature 和经过验证的 Experience；
- **项目上下文**：项目架构、模块、规则、ADR、环境、设备和当前 Slice；
- **工具能力**：代码、Git、构建、测试、CI、设备、部署和外部 Provider。

这些能力按照 `Domain × Scenario × Project × Task` 围绕当前真实任务组合，而不是维护一组固定“架构师 Agent / 开发 Agent / 测试 Agent”。

## HyAgent 真正减少的成本

HyAgent 重点减少需求到交付之间的中间成本：

- Human 反复解释项目背景；
- Human 手工补全所有业务边界；
- Human 手工拆技术 Task；
- Human 在多个 Agent 之间搬运消息；
- 负责人只理解最新一句话，造成设计不断打补丁；
- 执行者因缺少项目事实和专业经验而反复试错；
- Owner 缺少真实 Evidence 难以判断是否做成；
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

## 当前阶段

当前仓库只推进 **HyAgent Business Functional Design V1**。

业务设计必须先把产品定位、需求理解、用户场景、责任模型、主运行方式、业务对象、Workspace、业务规则、产品切片和验收方式设计清楚。Business Design Gate 通过后，才进入技术架构和技术选型。

当前 Business Design Gate：**REWORK**。

详细设计入口：

- [业务功能设计 V1](business-functional-design.md)
- [需求理解与设计综合模型](requirement-understanding-and-design-synthesis.md)
- [需求证据与设计基线模型](requirement-evidence-and-design-baseline.md)
- [用户与责任模型](user-and-responsibility-model.md)
- [Goal 交付生命周期](goal-delivery-lifecycle.md)
- [领域解决方案模型](domain-solution-model.md)
- [Engineering Workspace 信息架构](workspace-information-architecture.md)
- [HyAgent 递归自验证](self-recursive-validation.md)
