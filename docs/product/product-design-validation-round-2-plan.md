# HyAgent 产品设计 V1 第二轮场景验证计划

> 状态：READY  
> 前置：第一轮已识别并新增《需求与设计工作区》《Delivery 与 Human 最终验收》。  
> 目标：验证新增 P0 能力是否真正关闭“Human 说一点、负责人理解一点”和“Human 最后仍要自己整合结果”两个核心问题。

## 1. HyAgent 自身

输入：Human 再提出一个会影响多个设计主题的新要求。

负责人必须证明：

- 新输入先进入需求证据；
- 能明确指出影响产品定位、场景、Workspace、Gate、文档或语言中的哪些主题；
- 旧结论需要失效时直接 supersede，而不是增加补丁段落；
- 不需要 Human 再提醒“还要修改哪里”；
- 正式结果全部落 GitHub；
- 最终产品设计主文档仍保持一套当前有效解释。

## 2. Huayan

使用“模型组件拖入后自动形成实例、绑定和默认动作”场景。

验证：

- 需求与设计工作区能表达首次使用、编辑、自定义、兼容和 Runtime 一致性；
- Human 新增约束后能够显示影响协调；
- Task 能追溯到当前 Design Baseline；
- 最终 Delivery 面向真实 Designer 用户体验，而不是 Task 列表。

## 3. HyRemoteView

使用“远程画面偶发停滞”诊断场景。

验证：

- 工作区支持 Hypothesis / Evidence / Excluded conclusion，而不只支持 Feature PRD；
- 被证伪假设不会错误归为 Executor Failure；
- Owner 能根据 Evidence 重新组织诊断；
- 最终 Delivery 能让 Human 直接判断现场问题、稳定性和回归情况。

## 4. PASS 条件

第二轮场景验证只有同时满足以下条件才允许进入 Human Design Review Candidate：

- 三个案例都不需要 Human 充当中间消息搬运者；
- 新输入不会形成补丁式设计；
- 新 Owner 可以从项目事实恢复当前理解；
- 负责人能够解释为什么当前设计是这一版；
- Task / Execution / Review 不会替代 Goal / Delivery；
- Human 只面对真正 Decision 与最终产品结果；
- ADS 治理语义与 HyAgent 上层产品能力没有重复或冲突；
- 产品文档中文主称、视觉和阅读入口已经达到正式 Review 条件。
