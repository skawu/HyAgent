# HyAgent Business Design V1 语义审查

> 状态：REWORK  
> 审查范围：当前 `docs/hyagent-business-design-v1` 分支上的业务设计文档、语言规范、宣传素材和 PR/Issue 事实。  
> 目的：从 Human 已明确提出的全部要求出发，检查当前设计是否真正形成一致、可用、可继续推导技术架构的业务基线。

## 1. 审查结论

当前 Business Design 已经从最初的“ADS 迁移 / 技术先行”明显转向正确方向，以下上位结论已经稳定：

- HyAgent 是唯一产品名；
- ADS 是 HyAgent 内部工程治理内核；
- 业务设计先于技术架构和技术选型；
- 产品主责任链是 Human → 负责人 → 执行者 → 负责人审查 → Human 最终验收；
- Human 不作为消息中转和普通“继续”按钮；
- 负责人对完整 Goal 的工程交付负责；
- 正式成果必须进入 GitHub / 项目事实；
- 需求理解必须维护整体业务模型，不能按聊天轮次补丁式增长；
- Human-facing 内容中文为主，内部机器语义和代码实现英文为主；
- 系统设计面向最终愿景，实现采用真实可用垂直切片。

但是当前 Business Design **还不应 PASS**。主要原因不是“内容不够多”，而是还存在文档主次不够清楚、Human-facing 中文化未完成、递归自验证未闭环、需求理解模型还缺少实际落地的业务产物约束，以及部分概念重复定义的问题。

当前 Gate：**REWORK**。

---

## 2. P0：当前唯一主设计还不够明确

### 现状

当前已经有产品概览、业务功能设计、需求理解、责任模型、运行模型、业务规则、对象模型、生命周期、领域模型、Workspace、切片、Walkthrough、术语、写作规范等多篇文档。

这些文档单篇内容大多合理，但 Human 进入项目后仍然可能不知道：

> “哪一份是当前完整设计？如果两份文档表达不同，我应该相信哪一份？”

### 风险

如果多个 supporting 文档都在重新定义同一核心概念，会产生三个问题：

1. Human 阅读成本变高；
2. 新输入进入时容易只修改其中一部分，形成漂移；
3. 后续技术架构不知道应该以哪一份作为正式输入。

### 修正要求

Business Design V1 需要明确三级文档关系：

**一级：Human 主入口**

- 产品概览；
- 一份完整的《HyAgent 业务功能设计 V1》。

**二级：专项设计**

- 需求理解与设计综合；
- 用户与责任；
- 交付生命周期；
- Workspace；
- 领域解决方案；
- 产品切片。

**三级：规范和附录**

- 术语表；
- 写作规范；
- 语言规范；
- 递归自验证；
- Reference Walkthrough。

一级文档必须能独立解释产品，二级文档只能展开细节，不能形成第二套产品定义。

---

## 3. P0：需求理解模型已经正确，但还需要“业务产物化”

### 已有进展

当前已经定义：

- Conversation is Evidence, not the Model；
- Business Understanding Model；
- Silent Dimension Discovery；
- Impact Reconciliation；
- Design Baseline；
- Design Quality Gates。

方向正确。

### 仍存在的问题

如果这些概念只是 Owner 的思考原则，未来仍然可能退化成：

> “模型在脑子里理解了一遍，然后直接写文档。”

这样无法检查负责人到底有没有遗漏，也无法支持 Owner 交接。

### 修正要求

业务上必须明确至少存在以下可追溯产物：

- 需求证据；
- 当前整体业务理解；
- 核心用户场景集；
- 假设 / 未知 / Decision；
- 当前 Design Baseline；
- 新输入影响协调记录。

这些不一定都直接展示给 Human，但必须成为 Owner Responsibility Continuity 的基础。

当前新增的 `requirement-evidence-and-design-baseline.md` 已开始解决这一问题，下一步需要让主业务设计引用并约束它。

---

## 4. P0：Human-facing 中文化还没有真正完成

### 现状

项目已经建立语言规范，但现有设计中仍大量出现：

- Business Design Draft；
- Human Intent；
- Owner Understanding；
- Engineering Goal；
- Task Breakdown；
- Scope / Constraints / Acceptance；
- Review / REWORK / Experience 等连续英文术语串。

单个 canonical term 可以保留，但当前密度已经超过“中文为主、英文为机器语义或必要术语”的目标。

### 修正要求

Human-facing 文档后续应采用：

- `负责人（Owner）` 首次定义后，以“负责人”为主；
- `工程目标（Goal）` 首次定义后，以“工程目标”或 `Goal` 中一种稳定主称为主；
- `任务（Task）`、`执行记录（Execution）`、`证据（Evidence）` 同理；
- 状态码和机器枚举可以保留英文，但正文先用中文解释；
- 文档状态、章节标题和表格字段应中文化。

这不是翻译工作，而是降低 Human 理解成本。

Business Design Gate 前需要进行一次存量文档 Editorial Rework。

---

## 5. P0：HyAgent 的“负责人”仍需进一步定义为设计责任主体

### 当前定义

负责人已经负责需求理解、方案、Task Breakdown、执行组织、Review 和 Engineering Acceptance。

### 还缺的一层

前一阶段的真实问题说明，负责人不仅是“交付负责人”，还必须承担 **设计完整性责任**。

也就是说，当 Human 只说某一部分时，负责人必须主动检查：

- 这个需求是否改变产品定位；
- 是否影响其他场景；
- 是否出现对象和规则冲突；
- 是否需要重构已有设计；
- 是否存在 Human 没说但产品必须考虑的边界。

### 修正要求

负责人职责需要增加：

> **对当前 Design Baseline 的完整性、一致性、可追溯性负责。**

不能把“设计文档”理解成一个独立写作任务，而应视为 Owner 对 Goal / Product Understanding 的正式表达。

---

## 6. P0：递归自验证必须成为 Business Design Gate 的真实验收案例

### 现状

已经建立 `self-recursive-validation.md`，列出当前设计过程真实出现的问题。

### 需要进一步落实

不能只把这些问题写成复盘文档。Business Design Gate 前需要逐项证明：

- 当前设计已经不会再把 Candidate 当 Accepted；
- 不会再从 Migration 反推产品；
- 不会再技术先行；
- 不会再只在 Chat 中形成最终成果；
- 新 Human 输入不会再变成局部补丁；
- Human-facing 输出符合中文规则；
- 主设计和 supporting 文档不会互相漂移。

如果这些问题仍然需要 Human 再次提醒，则递归验收没有通过。

---

## 7. P1：产品概览还没有完全体现“需求理解”这一核心差异

### 现状

当前宣传图和产品概览重点表达：

`Human → Owner → Executor → Owner Review → Human Acceptance`

这条链正确，但当前设计已经进一步明确 Owner 内部最关键的前半段：

`需求发现 → 整体业务理解 → 用户场景综合 → 设计基线`

### 风险

如果宣传层只强调执行闭环，外部读者仍可能把 HyAgent 理解成“多 Agent 工程工作流平台”。

### 修正建议

不需要把现有总览图塞得更复杂。更合理的是后续增加第二张产品场景图：

**《从一句需求到可验收产品结果》**

用视觉化方式表达：

- Human 用业务语言提出需求；
- 负责人形成完整理解和场景；
- 设计基线；
- 任务和执行；
- 审查与最终验收。

第一张图负责“HyAgent 是什么”，第二张图负责“HyAgent 怎样把需求做成”。

---

## 8. P1：Silent Dimension Discovery 需要避免变成新的万能模板

### 风险

一旦列出“首次使用、编辑、删除、兼容、权限、恢复……”这样的通用清单，很容易再次产生 AI 模板味。

### 已采取的修正方向

需求证据文档已经把静默维度按场景类型拆分：

- 新功能；
- Bug / 复杂诊断；
- 迁移 / 兼容；
- 多平台 / 多设备；
- 系统级产品设计。

### 后续要求

Domain / Scenario 后续还应允许定义自己的设计检查维度。

例如 Qt Designer 类产品设计要关注编辑、撤销、保存、工程兼容；设备诊断要关注复现、长稳、现场环境和回归。

这样“系统化分析”才是真正领域化，而不是统一问卷。

---

## 9. P1：Human 满意不能用虚假量化代替真实验收

### 问题

Human 要求“产出让 Human 满意的文档”。这很容易被错误实现为一个模型自评 90 分或“完整度 95%”。

这种数字没有可靠含义。

### 正确判断方式

Human Satisfaction 应落在可观察事实上：

- Human 是否需要反复纠正产品定位；
- Human 是否需要主动指出大量遗漏场景；
- Human 是否需要反复解释同一原则；
- Human Review 是否集中在真正的产品取舍，而不是替 Owner 补设计；
- 文档是否能直接进入 UX / Architecture，而不需要重新理解需求；
- Human 最终是否接受 Design Baseline。

因此后续不引入伪精确的“AI 自评 90%”，而使用 Design Quality Gate + Human Design Acceptance。

---

## 10. P1：Business Design 需要形成“架构输入”，但不能偷跑技术答案

当前业务文档已经列出后续 Architecture Design 要回答的问题，这是正确的。

后续 Business Design Gate 前，应把这些输入收敛为业务约束，例如：

- 责任连续；
- 项目事实可追溯；
- Goal / Task / Execution 生命周期分离；
- 多 Executor 不获得产品优先级 Authority；
- Evidence 可验证；
- 本地源码和设备可安全使用；
- Domain / Skill / Experience 有版本和适用范围；
- Human presentation 与 machine semantics 分层；
- 单机可用版本能够演进到团队使用。

不要在这一阶段回答“用什么数据库、消息总线和工作流引擎”。

---

## 11. 当前建议的文档收敛结构

在不立即删除现有内容的前提下，后续 Editorial Rework 建议收敛为：

```text
docs/
  product/
    README.md                         # Human 入口
    product-overview.md               # 一眼看懂产品
    business-functional-design.md     # 唯一业务设计主基线

    requirement-understanding-and-design-synthesis.md
    requirement-evidence-and-design-baseline.md
    user-and-responsibility-model.md
    goal-delivery-lifecycle.md
    domain-solution-model.md
    workspace-information-architecture.md
    product-slices-and-business-metrics.md

    reference-project-walkthroughs.md
    self-recursive-validation.md
    business-glossary.md
    design-writing-standard.md

  language-and-content-policy.md
  assets/marketing/
```

`business-operating-model.md`、`business-rules-and-acceptance.md`、`business-capability-and-object-model.md`、`user-scenarios-and-workflows.md` 中与上面文档重复的内容，需要在下一轮 Review 判断是合并、缩减还是保留为专项附录。

目标不是减少文件数量本身，而是消除重复的 canonical 定义。

---

## 12. 下一轮 Rework 顺序

当前没有需要 Human 决策的问题。负责人应连续完成以下 Rework：

1. 把需求证据与 Design Baseline 模型正式纳入主业务设计；
2. 把递归自验证设为 Business Design Gate 的 Reference Case；
3. 做一次文档重叠分析，收敛主设计与 supporting 文档职责；
4. 对全部 Human-facing 文档做中文主称 Editorial Rework；
5. 更新产品概览，使“需求理解与设计综合”成为清楚的核心差异；
6. 检查宣传图是否需要第二张“需求到交付”场景宣传素材；
7. 重新跑 Understanding / Coverage / Coherence / Reality / Editorial / Actionability Gates；
8. 只有上述问题收敛后，才准备 Human Business Design Gate Review Summary。

在完成这些工作前，继续保持：

**技术架构 HOLD / 技术选型 HOLD / Migration HOLD。**
