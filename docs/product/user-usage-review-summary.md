# HyAgent 用户态使用设计 — Human Review Summary

> 状态：USER USAGE REVIEW CANDIDATE  
> 目的：让 Human 先判断“这个产品到底是不是这样用”，不要求阅读内部技术架构。

---

## 1. 一句话结论

HyAgent 的默认产品形态不是“超级 Chat”，而是：

> **一个以 Project 为长期环境、以 Goal 为工作中心的智能软件工程 Workspace。**

Human 的默认工作方式是：

> **说目标 → 看理解 → 让系统持续推进 → 做真正关键的 Decision → 体验完整 Delivery → 最终验收。**

---

## 2. 用户打开 HyAgent 先看到什么

不是空白聊天框。

Home 先显示：

- 需要我决定；
- 等待我验收；
- 正在推进的 Goal；
- 最近交付；
- 风险；
- 提出新需求 / 新问题。

Human 不默认看到 Task backlog、Worker 列表、build 日志和 Agent 对话流。

---

## 3. 第一次接入项目怎么用

用户选择：

- 本地项目；
- GitHub/GitLab 项目；
- 团队已有 Project；
- 一组已有设计/资料。

HyAgent 主动发现：

- 产品和文档；
- repo / module；
- build / test；
- runtime / device；
- ADR / rules；
- source/security boundary；
- 可用 Domain/Skill。

用户只确认真正高影响 Unknown。

完成后直接进入 Project Workspace，可以提出第一个 Goal。

---

## 4. 用户提一个需求以后发生什么

Human 可以直接用业务语言描述。

系统不会立刻显示“已经创建 8 个 Task”。

Goal Workspace 先给 Human 看：

- 原始需求；
- HyAgent 当前理解；
- Target User；
- Current / Desired State；
- 用户场景；
- Scope / Non-goals；
- Constraints；
- Human Acceptance；
- 仍未解决的关键 Unknown。

Human 先能判断“你理解对没有”。

然后负责人继续完成 Design Baseline 和工程推进。

---

## 5. Human 日常需要做什么

正常情况下只有四类动作：

1. 提需求 / 补充反馈；
2. 看当前理解和 Design 是否跑偏；
3. 处理少量真正关键的 Decision；
4. 体验最终 Delivery 并验收。

Human 不承担：

- 普通 Task 调度；
- Executor 之间传话；
- build/test failure 点击继续；
- 多个 PR 的人工结果整合；
- 把 Executor 结果复制给负责人。

---

## 6. 用户怎样知道系统没有跑偏

Goal 页面固定保留四个对照：

`原始需求 → 当前理解 → Current Design Baseline → 当前交付状态`

用户不需要读模型推理链，就能看到需求理解和最终结果有没有发生偏移。

---

## 7. 什么事情会打断 Human

只有真正影响：

- 产品范围；
- 用户体验方向；
- 长期架构；
- 安全；
- 高风险不可逆操作；
- Human Acceptance；

的问题进入 Decision Center。

每个 Decision 带：问题、原因、选项、影响、负责人建议。

普通失败和 REWORK 留在内部闭环。

---

## 8. 用户怎样看进度

默认不是：

> 17/23 Task 完成。

而是：

> “拖入模型组件”场景已完成；“默认绑定可编辑”正在验证；“旧工程兼容”正在返工；“自定义模型缺省行为”等待 Decision。

需要时可以下钻：

`Work → Action → Execution → Change → Validation → Evidence → Review`

---

## 9. 最后怎样验收

Human Acceptance 先展示真实结果：

- 可运行功能；
- 可操作页面；
- 目标设备；
- Demo；
- Screenshot / Video；
- Before / After；
- 性能结果。

再展示：

- 原始 Goal；
- 最终 Design；
- 已完成场景；
- 关键 Validation / Evidence；
- 已知限制和风险。

Human 最终操作：

- Accept；
- Reject + Feedback；
- Scope Change；
- Postpone。

---

## 10. 页面结构

核心用户态工作面：

1. Home；
2. Project Onboarding；
3. Project Workspace；
4. Goal Workspace；
5. Decision Center；
6. Delivery & Acceptance；
7. Engineering Drill-down。

辅助：Professional Capability、Administration。

Slice 0 可以物理合并页面，但不能丢掉这些用户责任。

---

## 11. Local / Team / Enterprise

三者不是三套产品。

### Local

HyAgent 在本地理解项目、访问源码/构建/设备，源码可以完全不出网。

### Team

团队共享 Project / Goal / Design / Decision / Review / Delivery，各本地工程环境继续独立。

### Enterprise

加入企业身份、策略、隔离、审计、remote executor，但用户仍然使用同样的 Project / Goal / Decision / Delivery 心智。

---

## 12. 本轮 Human 只需要判断

> **HyAgent 是否应该以这种方式被用户使用：不是围绕 Prompt 和 Agent 管理，而是围绕 Project / Goal / Design / Decision / Delivery 工作；Human 主要负责表达目标、纠正理解、关键决策和最终验收，中间工程组织由 HyAgent 负责人持续承担？**

如果这条使用方式通过，内部技术架构必须从这里反推并接受这些约束。
