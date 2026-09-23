# HyAgent 产品设计 Human Review Summary（草案）

> 状态：DRAFT / NOT READY FOR HUMAN GATE  
> 用途：在产品设计完成内部 Rework 后，为 Human 提供一份短摘要。当前文件只是提前固定最终 Review 形式，不代表已经达到 Human Design Gate。

## 1. 我们正在设计什么

HyAgent 是基于 ADS 工程治理内核，通过组合领域知识、专业 Skills、工程经验、项目上下文和工具能力，为特定软件工程领域提供端到端解决方案的智能软件工程平台。

目标不是“让 Agent 多写代码”，而是让 Human 用业务语言提出真实需求后，负责人完成需求理解、设计、工程方案、任务组织和结果审查，执行者负责具体落地，最后 Human 直接验收完整产品结果。

## 2. 当前最重要的产品判断

- ADS 继续作为 HyAgent 的工程治理内核，继承已经验证的 Authority、Contract、Evidence、Review、Acceptance、Provider-neutral、Project Profile 和 Experience 治理语义；
- HyAgent 新增的核心价值首先是“正确理解和设计”，而不是“自动取任务”；
- 需求理解必须有独立的需求与设计工作区，不能只存在于聊天或负责人脑内；
- Goal 是 Human 关心的完整结果，Task / Execution 只是工程执行单元；
- 最终提交 Human 的是完整 Delivery，不是 PR、Task 列表或构建日志；
- Human 不作为普通返工和执行步骤的中转；
- 低风险细化由负责人继续推进，高影响变化才升级 Human Decision；
- 产品设计面向最终愿景，实现采用真实可用垂直切片。

## 3. Human 最值得检查的内容

正式 Review 时，建议 Human 重点检查：

1. 产品定位是否准确；
2. “Human → 负责人 → 执行者 → 负责人 → Human”责任边界是否符合预期；
3. 需求与设计工作区是否真的能解决“Human 说一点、负责人理解一点”的问题；
4. ADS 与 HyAgent 的边界是否合理；
5. Engineering Workspace 是否符合真实工作方式；
6. Delivery / Human Acceptance 是否让 Human 从 Task 和日志中退出；
7. Slice 0 是否足以形成一个真实可用版本；
8. 是否仍存在明显 AI 味、模板化设计或为了完整而堆概念。

## 4. 当前为什么还没有提交 Human Gate

目前仍在内部收敛：

- 主产品设计文档尚未正式吸收最新“需求与设计工作区”和 Delivery 设计；
- supporting 文档仍存在部分重复；
- Human-facing 中文主称仍需要继续整改；
- 新增 P0 能力需要再次回放 HyAgent、Huayan、HyRemoteView；
- 七类产品设计质量 Gate 还未全部重新执行。

因此当前产品设计顶层状态仍为 `REWORK`。
