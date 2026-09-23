# HyAgent 业务设计质量 Gate

> 目的：把“设计得详细、系统、去 AI 味、让 Human 满意”转成可以检查的业务 Gate。Gate 不使用虚假的百分制评分。

## 1. Understanding Gate — 理解正确

负责人必须能够证明：

- 当前设计反映 Human 的真实目标，而不是只复述原话；
- Human 已明确纠正过的内容没有在其他文档中残留；
- 重要产品原则已经影响场景、规则、Workspace、Acceptance 等结构，而不是只写成一句口号；
- 负责人推断与 Human 已确认事实可以区分；
- 真正会改变方向的未知项已经显式记录。

失败示例：Human 明确要求“先业务后技术”，但文档仍然用技术栈组织产品能力。

## 2. Coverage Gate — 覆盖完整

负责人至少检查：

- 主用户；
- 主成功场景；
- 关键异常 / 返工场景；
- 编辑、继续使用、删除/撤销、失败恢复等与当前场景相关的静默维度；
- Scope / Non-goals；
- 兼容和生命周期；
- Owner 工程验收；
- Human 最终验收。

不是所有维度都要纳入当前版本，但必须做过纳入 / 排除 / 后续判断。

## 3. Coherence Gate — 前后一致

检查：

- 同一术语只有一个主要含义；
- Human、负责人、执行者责任前后一致；
- 场景、业务对象、业务规则和 Workspace 相互支持；
- Supporting 文档没有形成第二套产品定义；
- 新 Human 输入进入后，旧结论已经正确 supersede；
- Product Slice 和当前 Scope 一致。

失败示例：一份文档说 Human 不参与普通返工，另一份页面设计却要求 Human 每次点击继续。

## 4. Reality Gate — 真实可用

检查：

- 每项主要能力能找到真实项目场景支撑；
- 设计没有把 Candidate 能力写成当前事实；
- 使用真实项目术语而不是通用模板案例；
- Slice 0 能让真实用户完成完整 Goal；
- Validation / Acceptance 能回到真实运行、界面、设备或交付结果。

失败示例：模块和对象设计很完整，但没有任何真实用户从入口到结果的场景。

## 5. Editorial Gate — 去 AI 味和降低阅读成本

检查：

- Human-facing 内容中文为主；
- 是否存在换一个产品名仍然成立的通用句子；
- 是否机械凑“几大能力 / 几层体系”；
- 是否大段重复同一原则；
- 是否用形容词代替可判断事实；
- 是否英文术语密度过高；
- 图是否真的增加信息；
- 是否可以删除明显重复内容而不损失设计信息。

失败示例：“平台通过智能化能力全面提升研发协同效率，构建端到端闭环。”

## 6. Actionability Gate — 可继续设计和开发

检查：

- UX 是否能够从场景和责任继续设计页面；
- 技术架构是否能明确得到需要解决的业务约束；
- 后续 WBS 是否可以从 Design Baseline 分解；
- Owner 是否知道下一步该做什么；
- Human 是否清楚最终验收什么；
- 文档是否明确当前不做什么。

如果下一阶段仍需要重新从聊天里理解需求，则本 Gate 失败。

## 7. Recursive Gate — HyAgent 自身通过自己的规则

HyAgent Business Design V1 还必须额外检查：

- 是否已经解决此前 candidate / accepted 混淆；
- 是否已经解决 migration-first；
- 是否已经解决 technology-first；
- 是否已经解决 chat-only artifact；
- 是否已经解决“Human 说一点、负责人补一点”；
- 是否已经解决 Human-facing 英文过重；
- 是否已经控制文档重复和主次不清。

这是 HyAgent 自身必须通过的递归 Gate。

## 8. Gate 结果

设计质量 Gate 只使用三种结论：

- **PASS CANDIDATE**：负责人认为已达到 Human 正式 Gate 条件；
- **REWORK**：负责人已经知道具体缺口，继续自行修正；
- **HUMAN_DECISION**：存在现有事实无法解决的真实产品方向问题。

不要用“90% 完成度”“95 分”等模型自评数字替代上述判断。
