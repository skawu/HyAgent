# HyAgent 角色化用户 Journey V1

> 状态：P0 / CANDIDATE  
> 目的：从不同真实用户角色出发，验证同一个 HyAgent Workspace 是否自然、是否仍把内部工程复杂度转嫁给 Human。

---

## 1. 产品负责人 Journey

产品负责人最关心的是：

- 我们现在解决什么用户问题；
- HyAgent 有没有理解偏；
- 哪些产品取舍需要我决定；
- 当前结果是不是已经可以真实使用；
- 下一 Slice 应该做什么。

### 典型一天

**进入 Home**

看到：

- 2 个 Goal 正在推进；
- 1 个需要我决定；
- 1 个等待验收；
- 其他工程 Task 不直接打扰。

**进入 Goal**

查看：

- 原始需求；
- 当前理解；
- 用户场景；
- Current Design Baseline；
- 当前场景完成情况。

**处理 Decision**

系统说明：

- 为什么这个问题必须产品负责人决定；
- 两个选项分别怎样影响首次使用和旧项目兼容；
- 负责人建议什么。

产品负责人做出选择。

**最终验收**

打开可运行页面或 Demo，体验真实用户场景。

确认后 Accept。

产品负责人不需要：

- 分配 Coding Agent；
- 跟 build failure；
- 手工汇总多个 PR；
- 把 Executor 结果复制给 Owner。

---

## 2. 技术 / 架构负责人 Journey

技术负责人需要比产品负责人看得更深，但仍然不应成为所有 Task 的人工调度中心。

### 主要入口

- Goal Workspace；
- Design Baseline；
- Architecture Decision；
- Review；
- Project Facts；
- Engineering Drill-down。

### 典型工作

Human 提出一个跨 Designer / Runtime 的功能。

技术负责人进入 Goal 后首先看到：

- 当前产品场景；
- Owner 形成的系统影响；
- 当前 Design Baseline；
- 兼容性；
- 需要 Architecture Decision 的事项。

如果没有根本架构取舍，技术负责人不需要逐 Task 指挥。

在关键 Review 时可以下钻：

- Change；
- Validation；
- Evidence；
- Architecture Conformance。

技术负责人最终判断的是：

> 当前实现是否符合已接受的架构边界，并且是否值得进入 Human 产品验收。

---

## 3. 一线开发工程师 Journey

工程师可能作为 Human Engineer Executor，也可能作为某个 Goal 的 Owner。

### 当工程师是 Executor

进入“我的工作”，看到一个明确 Work / Action：

- 为什么做；
- 期望工程结果；
- 当前 Scope；
- Current Baseline；
- Allowed / Forbidden；
- 相关源码 / 文档；
- 验证方式；
- Evidence 要求；
- Stop Conditions。

工程师不需要读完整历史聊天。

完成后：

- 提交实际 Change；
- 运行 Validation；
- 返回 Evidence；
- 写必要的技术说明。

Owner 完成 Goal 级 Review。

### 当工程师发现需求/设计有问题

不是直接扩大 Scope。

工程师提交：

- Deviation / finding；
- Evidence；
- 影响；
- 建议。

Owner 决定修改 Work、Design 还是升级 Decision。

---

## 4. 调试 / 现场工程师 Journey

此类用户往往面对的是问题而不是 Feature。

Human 说：

> “这个设备偶发画面卡住，重连恢复。”

HyAgent 先形成诊断 Goal，而不是直接创建“修改重连逻辑”的编码 Task。

现场工程师看到：

- 需要收集哪些 Evidence；
- 当前诊断假设；
- 需要哪些日志/设备状态；
- 哪些动作只读；
- 哪些动作可能影响设备。

随着 Evidence 增加，Owner 更新诊断方向。

现场工程师不需要判断完整产品方案。

最终 Human 看的是：

- 原问题是否消失；
- 正常连接有没有回归；
- 是否形成可复用 Failure Signature。

---

## 5. Domain / Skill 维护者 Journey

专业能力维护者不是普通 Human 的默认工作路径。

他们进入 Professional Capability Workspace，维护：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience Candidate。

一个真实任务产生新经验后，维护者可以看到：

- 来源项目；
- 原问题；
- 使用方法；
- Evidence；
- 适用范围；
- 是否与当前 Accepted Skill 冲突；
- Replay 结果。

通过 Review 后再 Promotion。

不允许“Agent 觉得这个方法不错”就自动全局升级 Skill。

---

## 6. 平台管理员 Journey

管理员关注平台边界，不介入普通 Goal 产品判断。

主要工作：

- Project 接入；
- Provider / Tool / Executor 能力；
- Identity / Authority；
- Security / Egress；
- Audit；
- 企业策略；
- Team/Enterprise Runtime 状态。

管理员看的是：

> “系统能否安全可靠工作。”

而不是：

> “这个用户功能设计是不是好。”

---

## 7. Human Owner Journey

有些 Goal 需要 Human 自己承担 Owner responsibility，例如：

- 极高风险系统；
- 当前 HyAgent 领域能力不足；
- 组织要求人工负责人；
- 极小任务不值得启动完整 AI Owner。

这时 Human Owner 仍然使用同一产品模型：

- Requirement Evidence；
- Design Baseline；
- Work；
- Executor；
- Review；
- Delivery。

区别只是负责人 Principal 是 Human。

以后可以再把责任交回 HyAgent Owner Capability，不需要重新搭一套流程。

---

## 8. 同一个人可以切换责任

例如一个技术负责人：

- 在 Goal A 中是 Human + Owner；
- 在 Goal B 中只是 Human Decision maker；
- 在某个 Task 中可能亲自作为 Executor；
- 同时还是 Qt Domain Maintainer。

因此 UI 不应该用固定“角色账号”把用户锁死。

应该根据当前 Project / Goal / Work 的 Responsibility 和 Authority 决定默认视图。

---

## 9. 用户 Journey 的共同产品规律

无论哪类用户，HyAgent 都应该保持：

- Project 提供长期上下文；
- Goal 是完整价值对象；
- current understanding / Design 可见；
- Human Decision 稀缺；
- 真实工程执行可追溯；
- Engineering Detail 可以下钻；
- 最终回到真实 Delivery；
- 不把 Chat 当唯一事实载体。

这说明 HyAgent 可以服务不同角色，但不需要为每个 Persona 建一套互不相干的产品。
