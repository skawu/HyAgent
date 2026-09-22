# HyAgent 产品设计 V1 第二轮场景验证

> 状态：REWORK INPUT  
> 前置：已新增《需求与设计工作区》《Delivery 与 Human 最终验收》。  
> 目的：验证第一轮识别的 P0 缺口是否被真正关闭，并继续寻找阻止最终产品设计成立的核心问题。

## 1. 结论

第二轮回放确认：

- “需求与设计工作区”能够解释 Human 连续补充需求时如何维护一套当前有效设计；
- Delivery 能够把 Human 最终验收从 Task / PR / Build 状态中解耦出来；
- Huayan Feature 与 HyRemoteView 诊断两种不同 Goal 都可以使用同一责任闭环，但允许不同的设计综合结构；
- Human Design Review 不应成为所有 Goal 的固定审批流，高影响变化才升级 Human Decision。

同时发现一个新的 P0 问题：

> **如果“负责人”只是一个抽象责任角色，而 HyAgent 产品本身没有明确提供负责人能力，那么 Human 仍然可能需要自己承担需求理解、设计综合、任务组织和结果整合。这样 HyAgent 会退化成工程治理平台，而不是端到端智能软件工程平台。**

因此本轮新增《HyAgent 负责人能力设计》，明确理想默认体验是由 HyAgent 提供负责人能力，Human 保留关键 Decision 与最终产品验收权。

---

## 2. HyAgent 自身二次回放

### 输入

Human 持续补充：ADS 要吸收、最终要看到完整产品设计文档、产品需要中文、图文并茂、去 AI 味、先业务后技术。

### 现在的产品模型怎样处理

1. 每条新输入进入需求证据；
2. 负责人判断它影响产品定位、文档结构、语言、视觉、ADS Heritage、Gate 等哪些主题；
3. 更新当前整体理解；
4. 需要修改的旧设计直接 supersede / 重写；
5. 形成新的 Design Baseline；
6. 低风险编辑继续推进；
7. 只有真正改变产品目标或关键边界时才请求 Human；
8. 正式结果进入 GitHub；
9. 最终形成产品设计 Delivery，Human 直接审查完整产品设计。

### 结果

第一轮的“Human 说一点、Owner 改一点”问题在产品模型上已有明确解决路径。

但如果步骤 2～8 全部仍由 Human 自己操作，那么产品价值并没有成立。因此负责人能力必须由 HyAgent 产品提供，而不是只在文档里规定“应该有 Owner”。

---

## 3. Huayan 二次回放

### Goal

Designer 拖入模型组件后自动形成实例、绑定和默认动作，同时保持模型驱动、可编辑性、自定义能力和旧工程兼容。

### 需求与设计工作区

可以维护：

- 原始 Human Intent；
- 当前痛点；
- 首次创建场景；
- 编辑/复制/删除/撤销场景；
- 自定义模型场景；
- 旧工程兼容；
- Designer / Runtime 一致性；
- Scope / Non-goals；
- Human Acceptance。

Human 新增“自定义模型不能强制写代码扩展”等要求时，负责人能够形成影响协调，而不是只追加一句需求。

### Delivery

最终 Human 收到的是：

- 实际 Designer 功能入口；
- 拖入模型组件后的真实体验；
- 自动形成内容是否透明可改；
- 保存 / Runtime 行为；
- 旧工程回归；
- 当前已知限制。

Human 不需要查看所有 Schema / QML / Runtime Task 才能验收。

### 结果

需求与设计工作区 + Delivery 能覆盖该 Feature 的完整产品链路。

剩余关键问题变成：谁来持续维护这些设计事实、组织多个 Executor 并对最终 Goal 负责。这个责任应由 HyAgent 负责人能力承担。

---

## 4. HyRemoteView 二次回放

### Goal

定位并修复远程画面偶发停滞，不能破坏正常设备连接稳定性。

### 需求与设计工作区

这里使用诊断型结构：

- 原始现象；
- 复现条件；
- 影响范围；
- 当前假设；
- 每个假设的 Evidence；
- 已排除方向；
- 当前最可能原因；
- 修复约束；
- 回归与长稳要求。

### 执行与 Review

Executor 证明一个假设错误时，这不是失败，而是缩小问题空间的有效工程结果。

负责人根据 Evidence 重新组织下一步，不需要 Human 决定“再试哪个模块”。

### Delivery

Human 最终看到：

- 原问题；
- 已确认原因；
- 修复结果；
- 目标设备验证；
- 正常连接回归；
- 长稳结果；
- 仍未覆盖的边界。

### 结果

产品模型同样成立，说明 HyAgent 不应只针对 Feature Coding 设计。

---

## 5. 新增 P0：HyAgent 必须提供负责人能力

第二轮最大的新增结论是：

> Owner 不能只是一种治理角色。对 HyAgent 来说，“提供一个能够承担 Owner 责任的持续负责人能力”本身就是核心产品能力。

因此已经新增：`docs/product/hyagent-owner-capability.md`。

该能力至少负责：

- fresh-read current facts；
- 需求理解；
- Design Baseline；
- Domain / Scenario / Skill 组合；
- 工程方案；
- Task Breakdown；
- 执行组织；
- Review / REWORK；
- Delivery；
- Experience Candidate。

具体 Agent / Model / Session 只是实现载体，不能与 Owner responsibility 等同。

---

## 6. 第二轮后仍然存在的 P0

### P0-A：主产品设计文档尚未吸收三个新增能力

需要把：

- 需求与设计工作区；
- HyAgent 负责人能力；
- Delivery / Human Acceptance；

正式合入《HyAgent 产品设计文档 V1》，而不是长期停留在 supporting 文档。

### P0-B：文档 canonical 重复仍需清理

业务功能设计、运行模型、Goal 生命周期、Workspace 和主产品文档之间仍存在重复定义风险。

Human 最终只应该面对一份主产品设计。

### P0-C：ADS Heritage 与主对象模型还需做一次逐项映射

需要验证 Goal / Task / Execution / Change / Validation / Evidence / Review / Acceptance / Authority / Decision 等语义是否与 ADS 已验证边界一致，不因 UI 简化重新混合。

---

## 7. 新增 P1：Project Onboarding 需要正式产品设计

最终产品不能永久假设“项目已经接入”。

长期产品设计需要回答：

- Human 怎样创建 / 接入一个 Project；
- 怎样连接 Repository、文档、CI、设备和其他事实源；
- 怎样建立初始 Project Facts；
- 谁确认项目定位、Scope、安全和主要规则；
- 第一个 Goal 从哪里开始。

但 Slice 0 可以明确以“已接入单项目”为前提，因此 Project Onboarding 当前列为 P1，不阻塞本轮主产品设计 Gate，只需要在最终愿景中明确存在。

---

## 8. Gate 判断

当前仍为：`REWORK`。

第二轮没有出现需要 Human 决策的产品方向冲突。

下一步应：

1. 把三个 P0 能力吸收进主产品设计；
2. 清理重复 canonical 定义；
3. 做 ADS 语义逐项映射；
4. 再进行最终一轮 Product Design Quality Gate；
5. 达到 Review Candidate 后才提交 Human 正式验收。
