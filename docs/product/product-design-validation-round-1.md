# HyAgent 产品设计 V1 第一轮场景验证

> 状态：REWORK INPUT  
> 目的：不再从概念列表检查产品，而是用 HyAgent 自身、Huayan、HyRemoteView 三个真实场景回放《HyAgent 产品设计文档 V1》，找出产品模型中仍然缺失或过于抽象的部分。

## 1. 本轮验证结论

当前产品设计的主方向成立，但还不能提交 Human 做正式产品设计验收。

三个真实案例都能够使用 `Human → 负责人 → 执行者 → 负责人审查 → Human 验收` 解释，但回放后暴露出一个此前没有被充分提升到一级产品能力的问题：

> **HyAgent 不能只有“Goal Workspace + Task Workspace”，还必须有一个真正承载需求证据、整体理解、场景综合、设计基线和影响协调的“需求与设计工作区”。**

如果这部分只是负责人脑内能力或一篇 Markdown 文档，产品仍然会退化成“Human 聊天 → Owner 临时理解 → 直接拆 Task”。这正是当前开发 HyAgent 已经实际遇到的问题。

本轮新增 P0 产品结论：

1. 需求与设计工作区必须成为 Goal Workspace 的一级组成，而不是附属聊天页；
2. 设计基线必须可版本化、可比较、可追溯，Human 新输入进入后能够看到哪些设计主题发生变化；
3. Human 不应被强制审批每一版设计，是否需要 Design Decision 由影响和 Authority 决定；
4. 最终提交 Human 验收的对象应是完整 Delivery，而不是一组 Task 状态；
5. 负责人跨会话/跨模型/跨人员接管时，必须能从项目事实恢复当前完整理解；
6. Feature、Bug/诊断、迁移/兼容等 Goal 类型共享主责任闭环，但设计综合与验证方式不同，产品不能只为 Feature 编码优化。

---

## 2. Reference Case A：HyAgent 自身产品设计

### 2.1 Human 输入的真实形态

当前 HyAgent 产品设计不是由一份完整 PRD 开始，而是 Human 持续提出和纠正：

- 产品从 ADS 升级为 HyAgent；
- ADS 不是废弃物，而是可复用工程治理内核；
- 先业务功能设计，再做技术架构和技术选型；
- Human / 负责人 / 执行者形成完整闭环；
- 负责人不能“Human 说一点理解一点”；
- 文档要详细、系统、去 AI 味；
- 产品宣传图要一眼说明用途；
- 正式产物必须落 GitHub；
- Human-facing 中文为主，内部机器语义和代码英文为主；
- 最终要形成一份真正可以验收的 HyAgent 产品设计文档。

这些输入跨产品定位、设计流程、责任模型、文档系统、语言、视觉、工程治理和交付方式。

### 2.2 如果没有需求与设计工作区会发生什么

仅靠聊天和普通 Goal 页面，负责人很容易：

- 把最新一句话直接变成修改任务；
- 忘记它对其他设计章节的影响；
- 旧结论继续留在文档中；
- 无法区分 Human 明确要求与负责人推断；
- 新会话接管时只看到总结，看不到形成当前设计的证据；
- 文档越来越长，但无法判断当前哪一版理解才有效。

这些问题当前已经真实发生，因此不是理论风险。

### 2.3 产品必须支持的行为

HyAgent 自身案例要求需求与设计工作区至少支持：

- 查看 Human 原始需求和纠正；
- 按产品定位、用户、场景、规则、边界、验收等主题归并证据；
- 明确标记 Human confirmed / project fact / accepted design / owner inference / assumption / unknown；
- 展示当前整体理解，而不是聊天摘要；
- 形成多个核心用户场景；
- 维护当前 Design Baseline；
- 新输入到达后显示影响分析：哪些主题需要重写、哪些旧结论被 supersede；
- 只有高影响未知项才形成 Human Decision；
- 能生成 Human 可阅读的产品设计文档，但文档是当前设计基线的呈现，不是唯一事实载体。

### 2.4 本案例对产品设计的结论

Requirement Understanding 不能只作为 Owner 的推理能力存在，必须有产品化工作面和 durable facts。

---

## 3. Reference Case B：Huayan Designer 模型组件自动配置

### 3.1 Human 需求

Human 希望 Designer 中拖入模型组件后，实例、数据绑定和默认动作能够自然形成，首次使用不要进行大量手工配置，同时不能破坏模型驱动、可编辑性和既有工程兼容。

### 3.2 负责人不能直接创建“实现自动绑定”的 Task

负责人至少需要完成：

- 用户当前为什么觉得复杂；
- 内置模型与自定义模型是否同样处理；
- 默认关系从模板、Project Facts 还是运行时推断获得；
- 自动形成内容是否可见、可编辑、可撤销；
- 复制、删除、模型变化时怎样处理；
- Designer 保存结果与 Runtime 读取结果是否一致；
- 老工程如何兼容；
- Human 最后怎样体验和验收。

### 3.3 对需求与设计工作区的要求

该 Goal 的工作区应能呈现：

- 原始需求；
- 当前用户痛点解释；
- 首次创建、继续编辑、自定义模型、旧工程等场景；
- 已确认规则与待验证假设；
- 受影响对象：模型、组件、实例、绑定、动作、工程文档、Runtime；
- Scope / Non-goals；
- 设计决定以及为什么做这个决定；
- Human Product Acceptance。

如果后来 Human 补充“自定义模型不能强制写代码扩展”，系统必须显示这个新约束影响了哪些原有设计，而不是只在文档最后增加一句说明。

### 3.4 对交付模型的要求

Task 可以拆给不同 Executor，但 Human 最后验收的是：

> “我拖入一个真实模型组件后，默认配置是否自然形成、是否透明可改、保存运行是否正确、旧项目是否还能工作。”

因此最终 Delivery 必须组织为用户场景结果，而不是 T1～T5 的完成列表。

---

## 4. Reference Case C：HyRemoteView 远程画面停滞诊断

### 4.1 Human 需求

Human 描述某些工业设备远程连接后偶发画面停滞，重连恢复，希望定位并修复，同时不能影响正常设备稳定性。

### 4.2 需求理解模式与 Feature 不同

这里负责人首先需要维护的是诊断假设，而不是功能设计：

- 协议状态；
- 网络异常恢复；
- 客户端渲染；
- 本地缓冲；
- 多线程生命周期；
- 特定设备兼容。

每个假设都需要 Evidence 支持或排除。

### 4.3 产品必须表达“假设被证伪也是有效结果”

如果 Executor 证明“RFB 重连逻辑不是原因”，这不能被记成一次失败的 Execution。

它应该成为：

- 被排除假设；
- 对应 Evidence；
- 对下一步诊断范围的收缩；
- 可复用 Failure Signature / Validation Recipe Candidate。

这意味着需求与设计工作区不能只支持 Feature PRD，还需要支持诊断型 Goal 的 Problem Understanding / Hypothesis / Evidence / Conclusion。

### 4.4 Human 最终验收

Human 不需要判断线程锁或协议细节，只需要确认：

- 原现场问题是否消失或显著降低；
- 正常设备是否没有回归；
- 使用方式是否没有增加新的负担；
- 是否可以继续进入真实使用。

---

## 5. 三个案例共同验证出的稳定产品结构

三个案例业务内容差异很大，但共同需要以下结构：

### Human 层

- 用自然语言、文件、截图、反馈表达需求；
- 只处理真正的 Decision；
- 最终验收真实产品结果。

### 负责人层

- 需求证据；
- 整体理解；
- 场景/诊断综合；
- Design Baseline；
- 工程方案；
- Task Breakdown；
- Review / REWORK；
- Delivery 综合。

### ADS 工程治理层

- Authority；
- Contract；
- Assignment；
- Validation；
- Evidence provenance；
- Review / Acceptance authorization；
- accepted / candidate / superseded；
- completion integrity。

### 执行层

- 按当前授权 Task 获取最小充分上下文；
- 执行真实修改、诊断、测试或设备操作；
- 返回可验证结果和 Evidence。

---

## 6. 第一轮发现的 P0 产品缺口

### P0-1：缺少一级“需求与设计工作区”

当前 Goal Workspace 已经包含 Human Intent、Owner Understanding 和 Solution，但仍不足以承载持续需求综合。

需要新增专项产品设计，并在最终主文档中将其提升为一级产品工作区。

### P0-2：Design Baseline 需要可比较和可 supersede

Human 新输入可能让旧设计失效。产品需要表达：

- 当前基线；
- 上一基线；
- 本次输入改变了什么；
- 哪些旧结论失效；
- 哪些仍有效；
- 哪些成为 Human Decision。

这里继承 ADS 对 canonical facts / provenance / supersession 的经验，但不在产品设计阶段决定底层存储方式。

### P0-3：Human Design Review 不应成为固定必经审批

HyAgent 的目标是减少 Human 中断。

因此：

- 普通、低风险且目标明确的设计，负责人可以继续推进；
- 当产品价值、Scope、架构方向、高风险行为或最终验收发生实质变化时，才形成 Human Design Decision；
- Human 可以主动要求查看当前 Design Baseline，但系统不把所有 Goal 变成审批流。

这需要修正“Design Baseline → Human Review → Engineering Solution”被误解为每次强制审批的风险。

### P0-4：缺少明确的 Delivery 对象

Task、Execution、Review 都不是 Human 最终应该验收的对象。

产品需要形成面向 Human 的 Delivery，至少包含：

- 这次做成了什么；
- 实际可体验入口；
- 与原始需求的对应关系；
- 关键设计决定；
- 已完成验证；
- 已知限制；
- 仍存在的风险；
- Human 验收建议；
- 若不接受，反馈从哪里重新进入需求理解。

Delivery 是 Goal 进入 Human Product Acceptance 的交付视图，不等同于压缩包或构建 Artifact。

### P0-5：Owner continuity 需要成为可见产品能力

负责人更换会话、模型或主体以后，必须能恢复：

- 当前整体理解；
- 当前 Design Baseline；
- 关键 Decision；
- Task / Execution / Review 状态；
- 当前风险；
- Human Acceptance 期望。

不能依赖上一任负责人写一段自由文本总结。

---

## 7. 第一轮发现的 P1 产品改进

- Human-facing 中文主称仍需要继续统一，例如把长串 `Requirement / Goal / Scope / Acceptance` 改为正文中文、内部标识英文；
- 产品视觉需要同时表达“理解与设计”和“执行与验收”，不能只突出多 Agent 流程；
- Workspace 导航可以在早期 Slice 合并，但业务对象不能因此混为一个“聊天任务”；
- 失败归因需要进入 Review / Experience，而不是只在后台统计；
- Domain/Skill 推荐必须能解释来源和适用范围，不能变成黑盒自动选择。

---

## 8. 下一轮验证

下一轮不继续增加抽象概念，直接做以下三件事：

1. 建立《需求与设计工作区》详细产品设计；
2. 将 Delivery 与 Human Acceptance 详细设计补入主产品文档；
3. 用这两个新增能力重新回放 HyAgent 自身、Huayan、HyRemoteView，确认 Human 是否还需要承担中间协调。

如果三个案例仍需要 Human 手工补场景、传信息或解释当前设计版本，则继续 REWORK，不进入技术架构阶段。
