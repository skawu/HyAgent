# HyAgent

![HyAgent 产品总览](docs/assets/marketing/hyagent-product-overview-v1.svg)

HyAgent 是一款面向软件研发的 AI 应用，能够组织和管理多个 AI 助手组成协作团队，帮助用户完成从需求分析、产品设计、软件开发、测试验证到产品交付的全过程，让软件研发变得更加智能、高效和简单。

HyAgent 将 Human 的真实需求转化为可执行、可验证、可审查、可最终验收的软件工程结果。产品覆盖需求分析、产品设计、工程实施、测试验证、交付与持续改进，不以代码生成或任务登记代替真实研发成果。

## 获取与发布状态

**当前状态：NOT_RELEASED（尚无正式发布版本）。** 尚无正式 HyAgent 版本号、可下载的产品安装包或已经资格确认的用户运行环境。研发分支、原型、内部构建及依赖组件版本均不是产品发布。

- [GitHub Releases：正式获取入口](https://github.com/skawu/HyAgent/releases)
- [发布状态与版本索引](docs/releases/README.md)
- [用户获取、安装及使用说明](docs/guide/README.md)

## 产品工作方式

`Human 目标 → HyAgent Owner 理解与设计 → 按能力组织 AI 助手 → 工程执行与验证 → Owner 综合审查和交付 → Human 最终验收`

- Human 负责业务目标、重大决策、不可逆授权和最终产品验收。
- Owner 对完整 Goal 负责，理解需求、维护设计、制定计划、选择执行者、综合结果并组织返工。
- AI 助手和其他 Executor 按任务能力参与分析、设计、开发、测试、审查及交付；不要求每项任务都启动多个 Agent。
- 工程事实、权限、证据和验收由确定性工程核心约束，模型输出不能自行授予权限或宣布验收通过。

## 当前正式设计基线

当前有效批准状态及精确来源以 [HyAgent #149](https://github.com/skawu/HyAgent/issues/149) 为准：

| 基线 | 当前有效内容来源 | 状态 |
| --- | --- | --- |
| 产品设计 V2 | Human 批准原件 SHA-256 `e3cda9ebe1a4d5f8dc6b5370f61861d603d2eaefbcfc27af5b6f84c1a3588bd5` | 内容已批准；正式版候选的 Windows WPS / OfficeKit 签发未完成 |
| 总体架构 V3 | SHA-256 `61664f5beb3c5e1976b8147da7380b2b7113d5aca1b840c3400801c0a57e6027` | 已批准 |
| 开源复用与技术选型 V8 | SHA-256 `a39249328a6f7447b0dfee30eec8e8d0d104c6b871940422aa3073b79f4bdcd8` | 已批准 |
| 完整产品工程实施方案 V5 | SHA-256 `4ed679ce6a606e9ba6a3443234ff91da34bc4a7de809e0e419a843aa2b7dab96` | 内容已批准；文档签发门禁独立管理 |

上述正式文档原件及其版本状态保存在项目 Library；本仓库中的历史 V1 / ADS 草案不替代这些来源。

## 当前研发与交付门禁

- #149 是设计基线、授权和纠偏的权威入口；F01/SRS 仍按 Human 决定暂停，F02/V22 原始来源仍未核实，完整 G5 尚未授权。
- WK-03 只有明确批准的有限实施例外；其源码与真实机器证据仍须按 #151 独立验收。
- C1 桌面工作台与 Rust 核心集成是条件批准，尚未达到实施准入；不得将 Draft PR 或原型模拟称为真实产品集成。
- #155 是首个可安装 Windows 试用交付门；尚未完成真实产品验收，不得宣称已发布或可试用。
- 当前研发不依赖 GitHub Actions CI；按本地 / 受管工程环境执行真实机器验证。

## 项目入口

- [产品概览](docs/product/product-overview.md)
- [产品设计与基线索引](docs/product/README.md)
- [产品设计文档事实状态映射](docs/product/product-design-document-map.md)
- [研发基线与交付门禁 #149](https://github.com/skawu/HyAgent/issues/149)
- [首个 Windows 试用交付门 #155](https://github.com/skawu/HyAgent/issues/155)

## 设计原则

- 技术服务于完整产品价值，不以治理、文档、任务数量或 Agent 数量代替研发成果。
- Owner responsibility 是完整 Goal 的持续责任，不等同于某个固定模型、Agent 或会话。
- Agent、模型、Skills 和工具按任务能力动态组合，保留各自原生能力与边界。
- 工程事实、授权、执行状态、Evidence 和 Acceptance 必须可追溯、可核验。
- 简单任务采用足够轻量的路径；高风险或不可逆动作执行严格门禁。
- 产品以用户目标、工作进展和真实交付结果组织体验，代码编辑器只是完整工作流中的一个工作面。
- Human-facing 内容中文优先；正式设计、Decision、Review 和 Evidence 以权威项目记录为准。
