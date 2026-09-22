# HyAgent 产品概览

![HyAgent 产品总览宣传图](../assets/marketing/hyagent-product-overview-v1.svg)

## 产品定位

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

它不是把软件开发简化成“Human 写 Prompt，Agent 改代码”，而是把需求理解、工程方案、任务分解、执行落地、验证审查、最终验收和经验沉淀组织成完整产品闭环。

## 理想产品闭环

HyAgent 的目标运行方式是：

> Human 讲述需求、功能和验收期望；负责人理解真实目标并转化为工程方案，分解和组织任务；执行者完成具体落地和验证；负责人审查实际结果并组织返工；Human 对最终产品效果做验收；成功经验进入后续工程能力。

产品主链路：

`Human Intent -> Owner Understanding -> Engineering Solution -> Task Breakdown -> Executor Delivery -> Owner Review -> Human Acceptance -> Experience`

这里的 Owner / Executor 是稳定业务角色，不等于某一个固定模型或固定 Agent 实例。

## 三类核心责任主体

### Human

Human 对业务意图和最终价值负责：

- 描述“要什么、为什么、什么效果算好”；
- 提供必要的业务约束；
- 处理真正需要人工判断的产品、范围、架构风险或不可逆决策；
- 对最终真实产品效果进行验收。

Human 不应成为负责人和执行者之间的消息中转，也不应成为普通流程的“继续”按钮。

### 负责人 Owner

负责人对一个 Goal / Feature / WorkItem 的端到端工程交付负责：

- 理解需求与真实目标；
- 形成工程方案；
- 明确范围、约束、依赖、风险和验收条件；
- 分解任务并组织执行；
- 选择或调度执行者；
- 审查执行结果和证据；
- 决定 PASS / REWORK / HUMAN_DECISION；
- 汇总完整交付结果供 Human 最终验收。

### 执行者 Executor

执行者对被授权 Task 的具体落地负责：

- 实现、修改、构建、测试、调试和部署；
- 执行要求的 Validation；
- 返回结果、失败、证据和偏差；
- 在授权范围内处理可恢复问题。

执行者不能自行改变产品目标、架构边界和最终验收标准。

## HyAgent 的能力来源

HyAgent 不依赖某一个模型形成长期竞争力。真正可沉淀和复用的工程资产包括：

- 领域知识；
- 专业 Skills；
- 工程经验；
- 项目上下文；
- 工具能力；
- Validation / Evidence；
- Pattern；
- Failure Signature；
- ADR / Decision；
- Project Profile。

这些能力围绕 `Domain × Scenario × Project × Task` 进行组合，使同一个平台能够深入不同专业软件工程领域，而不是维护大量固定人格化角色 Agent。

## 适用领域示例

当前业务设计优先覆盖真实工程场景，例如：

- Qt 桌面软件开发；
- Qt 嵌入式软件开发；
- Qt 跨平台软件开发；
- Rockchip 系统开发；
- Rockchip 系统调试；
- 数字孪生软件开发；
- H5 / Web 前端软件开发；
- 流媒体与工业边缘软件工程。

这些是 Domain / Scenario 的来源，不代表为每个领域创建一套独立产品。

## 产品价值

HyAgent 要减少的不是单纯“写代码的时间”，而是需求到交付之间大量重复的认知、拆解、协调、跟踪、验证和机械确认成本：

1. **让需求到交付形成完整闭环**；
2. **减少 Human 在 Owner 与 Executor 之间的人工中转**；
3. **让执行过程可控、可审查、可验证、可验收**；
4. **让专业工程经验从个人经验变成可复用资产**；
5. **让真实使用结果决定下一阶段产品演进，而不是按模块完成率推进。**

## 与后续设计文档的关系

本文件是业务设计的视觉入口和产品总览，不替代详细业务设计。

进一步设计见：

- [业务功能设计 V1](business-functional-design.md)
- [Human / Owner / Executor 产品主闭环](business-operating-model.md)
- [用户场景与端到端流程](user-scenarios-and-workflows.md)
- [业务能力与对象模型](business-capability-and-object-model.md)
- [Engineering Workspace 信息架构](workspace-information-architecture.md)
- [产品切片与业务指标](product-slices-and-business-metrics.md)
