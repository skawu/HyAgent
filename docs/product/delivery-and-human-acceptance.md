# HyAgent Delivery 与 Human 最终验收设计

> 状态：产品设计 P0 / REWORK INPUT  
> 目的：定义一个 Goal 在工程执行完成以后，怎样被整理成 Human 能够直接理解、体验和验收的完整交付结果。本文不定义制品格式、存储技术或前端实现。

## 1. 为什么需要 Delivery

Task 完成、Execution PASS、PR merge、Build PASS 都不是 Human 最终要验收的东西。

Human 关心的是：

- 我最初想解决的问题是否真的解决了；
- 实际使用方式是否合理；
- 功能、交互和效果是否符合预期；
- 是否引入新的问题；
- 哪些地方仍有限制；
- 我是否愿意接受这个结果进入下一阶段。

因此 HyAgent 需要一个面向 Human 的 **Delivery** 概念，把多个 Task、Execution、Validation、Review 和 Evidence 汇总成完整产品结果。

Delivery 不是代码包，也不是构建 Artifact 的别名。它是一个 Goal 进入 Human Product Acceptance 时的交付视图。

---

## 2. Delivery 至少包含什么

### 2.1 这次做成了什么

用 Human 能理解的语言说明：

- 原始目标；
- 当前交付结果；
- 哪些用户场景已经成立；
- 哪些内容仍未进入当前 Scope。

不能只写“完成 T1/T2/T3”。

### 2.2 实际体验入口

根据项目类型，可以是：

- 某个页面 / 功能入口；
- 可运行应用；
- 测试环境；
- 目标设备；
- 安装包；
- Demo；
- 复现和验证步骤；
- 诊断结论和现场验证结果。

Human 最终验收必须尽量面对真实结果，而不是只能阅读 Review 总结。

### 2.3 与原始需求的对应关系

清楚说明：

- Human 原始需求中的哪些点已经满足；
- 哪些点发生了合法设计调整；
- 哪些明确进入后续 Slice；
- 哪些由于 Human Decision 被排除。

这样 Human 不需要自己对照十几个 Task 判断是否漏需求。

### 2.4 关键设计决定

只保留影响 Human 判断的主要决定，例如：

- 为什么采用这种交互；
- 为什么某项能力不进入当前 Slice；
- 为什么保留某个兼容行为；
- 哪些约束导致方案取舍。

不展示所有内部实现细节。

### 2.5 验证摘要

给出可以支持最终验收的主要事实：

- 关键场景验证；
- 回归验证；
- 目标设备 / 环境结果；
- 性能 / 稳定性结果（若本 Goal 需要）；
- 重要 Evidence 链接。

Human 可以展开原始 Evidence，但默认先看摘要。

### 2.6 已知限制与风险

Owner 必须主动说明：

- 当前已知不支持什么；
- 哪些风险仍存在；
- 哪些测试覆盖不到；
- 哪些环境尚未验证；
- 哪些问题不会阻塞本次验收，但可能成为下一 Slice 输入。

不能为了让 Human 通过而隐藏限制。

### 2.7 验收建议

负责人需要说明：

- 建议 Human 重点体验什么；
- 哪些行为最能验证目标是否实现；
- 哪些场景如果不符合预期，应直接拒绝 Delivery。

这不是替 Human 做决定，而是帮助 Human 高效验收。

---

## 3. Human Acceptance Workspace

Human 进入验收页面后，默认顺序应接近真实使用判断，而不是工程流水线：

1. **原始目标**：当初为什么做；
2. **交付结果**：现在实际变成什么；
3. **直接体验**：进入页面、应用、设备或 Demo；
4. **主要验证事实**：为什么 Owner 认为可以交付；
5. **已知限制**：当前哪些能力没有覆盖；
6. **我需要判断什么**：当前 Human Acceptance 的具体问题；
7. **接受 / 拒绝 / 提出新需求**。

Human 可以继续查看：

- 设计基线；
- Task；
- Review；
- Evidence；
- 代码变更。

但这些是下钻信息，不是默认验收界面主体。

---

## 4. Human 拒绝时怎么处理

Human Reject 不等于“Executor 再改一下”。

负责人首先分类原因。

### 4.1 需求理解错误

Human 发现最终结果从根上不是自己要的。

处理：回到需求与设计工作区，修正整体理解和 Design Baseline，再重新形成工程方案。

### 4.2 设计问题

目标理解正确，但交互、流程、规则或产品方案不满意。

处理：重构相关设计，重新评估受影响 Task。

### 4.3 实现缺陷

设计正确，但实际实现和设计不一致。

处理：Owner 直接形成 REWORK，不要求 Human 重新解释产品需求。

### 4.4 Scope 变化

Human 在看到真实结果后决定扩大或缩小范围。

处理：记录为新的 Human Decision 或后续 Goal，不静默修改当前 Scope。

### 4.5 Acceptance 变化

原来约定的验收标准不再合适。

处理：明确为什么改变，并评估是否影响已完成工作的合法性。

### 4.6 新需求

当前 Goal 可以验收，但使用过程中产生新想法。

处理：当前 Goal 正常完成，新需求作为新的 Requirement Evidence / Goal 候选，不把当前交付永久保持“未完成”。

---

## 5. Owner Engineering Acceptance 与 Human Acceptance

两层验收必须分开。

### Owner Engineering Acceptance

负责人判断：

- 工程实现符合当前 Design Baseline；
- Required Work 已完成；
- Evidence 可信；
- Validation 充分；
- 没有不可接受回归；
- 端到端用户场景达到可交付条件；
- 已知限制已经明确。

通过后才形成 Delivery。

### Human Product Acceptance

Human 判断：

- 这是不是自己真正想要的结果；
- 真实使用是否符合预期；
- 产品价值是否成立；
- 当前限制是否可以接受；
- 是否接受进入下一阶段。

两者都不能由 Executor 自报替代。

---

## 6. Delivery 与 ADS 工程治理内核

ADS 负责保证：

- 哪些 Result / Evidence 属于当前 Goal；
- Review / Acceptance Authority 是否正确；
- 当前 Design Baseline 和 Execution Contract 的关系可追溯；
- 关键 Validation / Evidence 来源可信；
- 当前 Goal 是否满足确定性 completion 条件。

HyAgent 负责人负责把这些工程事实综合成 Human 可理解的 Delivery。

因此：

> ADS 保证“工程结果可信”，HyAgent Delivery 负责让 Human 判断“这个可信结果是不是自己真正要的产品结果”。

---

## 7. 不同 Goal 类型的 Delivery

### Feature

重点：真实功能入口、用户场景、交互、兼容、已知限制。

### Bug / 诊断

重点：原问题、确认原因、修复结果、现场/目标环境回归、未覆盖边界。

### 性能优化

重点：优化前后可验证数据、用户体验变化、资源代价和回归。

### 迁移 / 兼容

重点：迁移对象、差异、兼容结果、旧数据 / 旧项目验证、回滚边界。

### 设计 / 研究类 Goal

如果当前 Goal 的交付物本身是设计，而不是软件实现，Human Acceptance 面对的是正式 Design Baseline、关键取舍、风险、验证结论和下一阶段输入。

---

## 8. Slice 0 最小 Delivery

首个真实可用版本不需要复杂报告生成器。

最低需要：

- Goal 原始目标；
- Owner 当前理解；
- 做成的实际结果；
- 可体验入口或验证步骤；
- 关键 Evidence 摘要；
- 已知限制；
- Human 验收问题；
- Accept / Reject / New Requirement 三类入口。

这已经足以验证“Human 是否真的可以从底层 Task/日志中退出”。

---

## 9. 验收标准

Delivery / Human Acceptance 设计只有在以下情况下算成立：

1. Human 不查看底层 Task 也能理解这次到底做成了什么；
2. Human 能直接进入真实功能、环境或设备完成关键体验；
3. Owner 已经提前暴露已知限制，不把问题留给 Human 自己发现；
4. Human Reject 后系统能区分需求、设计、实现、Scope、Acceptance 和新需求；
5. Reject 不会被原样转发给 Executor，而是先经过 Owner 重新分析；
6. 新需求可以从已完成 Delivery 中自然进入下一 Goal；
7. Feature、Bug / 诊断和设计类 Goal 都能形成适合自己的 Delivery。
