# HyAgent 产品设计 Human Review Summary

> Review 对象：[`HyAgent 产品设计文档 V1`](hyagent-product-design-v1.md)  
> 当前状态：**READY FOR HUMAN PRODUCT DESIGN REVIEW**  
> 本文只帮助 Human 快速判断产品方向是否正确，不替代完整产品设计正文。

## 1. 我们现在把 HyAgent 定义成什么

HyAgent 不是一个更强的通用 Coding Agent，也不是一个把多个 Agent 串起来的工作流平台。

当前产品定义是：

> **HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。**

它真正要替 Human 减少的是：需求翻译、场景补全、设计整理、Task Breakdown、执行协调、结果验证、普通返工、Evidence 汇总和多 Task 结果整合。

Human 继续掌握产品目标、真正高影响 Decision 和最终产品验收。

## 2. 核心产品工作方式

当前主闭环为：

`Human 提出需求 → HyAgent 负责人系统理解 → Design Baseline → 工程方案 → Task / Execution → Validation / Evidence → 负责人 Review / REWORK → Engineering Acceptance → Delivery → Human Product Acceptance → Experience`

其中最重要的设计不是“多 Agent”，而是 **完整 Goal 始终有一个明确负责人**。

HyAgent 默认提供持续负责人能力。负责人不等于某个固定 Agent、模型或 Session；运行实例可以变化，但 Owner responsibility 和当前 Goal 事实必须连续。

## 3. 负责人怎样避免“Human 说一点理解一点”

聊天不再被当成需求模型。

Human 的每次表达先成为 Requirement Evidence。负责人维护：

- 当前整体业务理解；
- 用户场景；
- Scope / Non-goals；
- 规则和边界；
- Assumption / Unknown / Decision；
- Human Acceptance；
- 当前 Design Baseline。

新 Human 输入到来后先做 Impact Reconciliation：检查它影响哪些当前设计，必要时重写受影响章节并让旧结论 superseded，而不是不断追加“补充说明”。

## 4. HyAgent 怎样产出更像真实产品设计、而不是 AI 文档的内容

设计文档不是聊天总结。

先做 Design Pass：把用户、问题、目标工作方式、场景、对象、规则、异常、兼容、Scope、Non-goals、Decision、Acceptance 设计完整。

再做 Editorial Pass：删除通用口号、重复内容、机械“几大体系”、无依据自评分和换一个产品名仍然成立的“正确废话”。

Human-facing 内容中文为主；必要英文只保留品牌、稳定 canonical term、机器语义和原始 Evidence。

宣传图帮助读者一眼看懂产品，正文负责给出真实设计事实。

## 5. ADS 在 HyAgent 中是什么

ADS 不是废弃旧系统，也不是要整体原样迁移的代码包。

当前关系是：

`HyAgent = Human 产品体验 + HyAgent 负责人能力 + 领域解决方案 + 执行体验 + ADS 工程治理内核`

ADS 继续承担 Authority、Execution Contract、bounded execution、Validation / Evidence provenance、Review / Acceptance authorization、Provider-neutral、Project Profile、Knowledge lifecycle、completion integrity 等确定性治理语义。

HyAgent 在 ADS 上面增加 Requirement Understanding、Design Baseline、Owner Capability、Domain Solution、Project Intelligence、Workspace、Delivery 和 Human Product Acceptance。

## 6. Human 最终看到的产品，不是底层治理系统

Human 默认进入 HyAgent 后主要看到：

- 需要我决定；
- 等待我验收；
- 我关注的 Goal；
- 最近完成；
- 当前版本真实使用反馈。

一个 Goal 的主要工作区为：

`概览 → 需求与设计 → 工程方案 → 任务与执行 → Review / REWORK → Delivery → Human Acceptance → Experience`

Claim、Lease、Provider 字段、执行日志等底层治理信息只在需要时下钻，不成为 Human 的默认工作负担。

## 7. Human 最终验收什么

Human 不验收 Task 数量、PR merged 或 Build PASS。

负责人先完成 Engineering Acceptance，然后形成 Delivery。

Delivery 需要告诉 Human：

- 原来为什么做；
- 现在实际做成了什么；
- 哪些用户场景已经成立；
- 从哪里直接体验；
- 与原始需求怎样对应；
- 做过哪些关键验证；
- 已知限制和剩余风险；
- 最值得 Human 检查什么。

Human Reject 后，负责人先判断是需求理解、设计、实现、Scope、Acceptance 变化还是新需求，再决定返回设计、REWORK 或创建新 Goal。

## 8. 为什么这套产品模型不是只适合 Feature Coding

已经使用三个真实案例完成三轮回放：

- **HyAgent 自身产品设计**：验证持续需求、设计综合、文档落库和递归自验证；
- **Huayan Designer**：验证复杂 Feature、多模块、多 Executor、兼容和真实 UI/Runtime 验收；
- **HyRemoteView**：验证 Bug / 诊断、假设、Evidence、排除路径、设备回归和长稳。

最新一轮没有发现新的 P0 产品模型缺口。

## 9. 当前明确不做什么

当前产品设计没有把以下内容写成首版前提：

- 完全无人值守研发；
- Agent 自主改变产品方向或 Human Acceptance；
- 所有任务默认自动领取；
- 一次成功自动晋升组织经验；
- 把全部知识塞进一个 Prompt；
- 把 Chat 当正式事实库；
- 把 GitHub / GitLab 某个平台字段当成 Core；
- 为了“先进”先确定数据库、消息总线、模型 SDK、前端框架或微服务；
- 首版就完成多组织、多租户、完整 Project Onboarding、分布式 Worker 和完整 Domain Marketplace。

## 10. 首个真实可用版本

Slice 0 不按“先把 Core 写完”推进，而是跑通一次真正的端到端闭环：

`Human Goal → HyAgent Owner → Design Baseline → Task → Executor → Evidence → Review / REWORK → Delivery → Human Acceptance`

至少用真实项目完成：

- 一个 Feature；
- 一个 Bug / 诊断；
- 一次真实 REWORK；
- 一次 Human 最终验收。

然后根据真实使用摩擦决定 Slice 1，而不是机械执行长 Roadmap。

## 11. 当前质量结论

已完成：

- 三轮 Reference Case 回放；
- ADS Heritage Review；
- ADS Core / HyAgent 产品对象映射；
- 文档 canonical 主次收敛；
- Goal 生命周期对齐；
- 需求与设计工作区；
- HyAgent Owner Capability；
- Delivery / Human Acceptance；
- Understanding / Coverage / Coherence / Reality / Editorial / Actionability / Recursive 七类 Gate。

当前质量 Gate：**PASS CANDIDATE**。

这只表示产品设计已经值得 Human 正式判断，不表示技术架构或实现已经通过。

## 12. 本轮 Human 真正需要判断什么

本轮不需要 Human 审查技术栈，也不需要逐页检查 supporting 文档。

需要判断的是：

> **这套产品定位、责任模型和从需求到最终验收的工作方式，是否就是希望构建的 HyAgent？**

如果产品方向通过，下一阶段才开始技术架构设计；如果不通过，负责人根据 Human 指出的根本偏差回到产品设计 REWORK，而不是带着错误产品定义进入技术实现。
