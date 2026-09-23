# HyAgent 用户态使用环境与使用方式设计 V1

> 状态：**P0 产品设计补充 / HUMAN_DECISION ON PRODUCT FORM FACTOR**  
> 上游产品定位：`hyagent-product-design-v1.md`  
> 产品形态决策：`product-form-factor-and-runtime-topology.md`  
> 目的：先回答“用户在哪里使用 HyAgent、打开产品以后看到什么、从一句需求开始怎样使用、什么时候需要介入、最后怎样验收”，再继续内部技术架构设计。  
> 原则：本文描述**用户态产品形态**；Web / Desktop / Local Runtime / Shared Server 的正式边界在产品形态决策关闭后冻结。

![HyAgent 用户使用环境](../assets/marketing/hyagent-user-operating-environment-v1.svg)

![HyAgent 用户使用旅程](../assets/marketing/hyagent-user-journey-v1.svg)

---

## 1. 先把产品使用方式说清楚

HyAgent 最终不能要求用户先理解 ADS、Agent Runtime、Execution Contract、Claim、Lease、Provider Binding 等内部概念，才能开始使用。

从用户角度，产品应该非常直接：

> **进入一个真实项目，说清楚自己想解决的问题；查看 HyAgent 对目标和场景的理解；让负责人持续组织工程工作；只在真正需要时做关键决策；最后直接体验交付结果并验收。**

因此用户态主路径不是：

`打开 Chat → 写 Prompt → 看 Agent 输出 → 再写 Prompt`

而是：

`进入项目 → 提出 Goal → 看当前理解/设计 → 系统持续推进 → 必要时做 Decision → 看完整 Delivery → Human Acceptance`

Chat 只是其中一种输入和解释方式，不是整个产品。

---

## 2. 用户到底在什么环境中使用 HyAgent

HyAgent 面向真实软件工程项目，用户通常同时处于三类环境中。

### 2.1 HyAgent Workspace

这是用户面对 HyAgent 的主工作空间。

用户在这里做：

- 进入项目；
- 说需求、问题和目标；
- 查看 HyAgent 当前理解；
- 查看 Goal 当前进展；
- 处理真正的 Human Decision；
- 查看负责人给出的设计和关键理由；
- 查看完整 Delivery；
- 最终验收；
- 必要时下钻 Task、Evidence、Change 和执行细节。

当前产品形态候选明确建议：

> **Workspace 以 Web 为主要用户界面；Local Runtime 负责真实工程访问；Local 模式无需中央服务器，Team / Enterprise 再增加共享 Server；Desktop Shell 仅作为后续增强入口。**

该结论尚待 Human Product Form-factor Decision 正式关闭，因此本文其余用户旅程继续描述稳定产品心智，不提前进入技术选型。

### 2.2 工程工作环境

这是实际工程工作发生的地方，包括：

- 本地源码目录；
- IDE / 编辑器；
- 编译和测试环境；
- Git / GitHub / GitLab；
- CI；
- 测试机；
- 嵌入式设备；
- 运行环境；
- 部署环境；
- 日志和诊断工具。

普通 Human 不需要在这些系统之间来回搬运状态给 HyAgent。

HyAgent 应主动连接或通过本地执行能力获取必要事实，把结果组织回 Goal。

### 2.3 专业能力与项目知识环境

用户不需要手工挑几十个 Prompt。

HyAgent 根据当前项目和 Goal 组合：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience；
- Project Facts；
- Tool Capability。

用户能看到“当前使用了哪些专业能力、为什么适用”，但默认不需要自己进行底层组合。

---

## 3. 三种目标使用环境

产品体验先保持一致，部署规模再演进。

### 3.1 个人 / 本地工程环境

典型用户：高级开发者、个人项目负责人、需要本地源码和设备访问的工程师。

使用方式：

- HyAgent Workspace 面向当前 Project / Goal；
- 工程执行能力运行在本机，可访问源码、构建环境和设备；
- 源码、构建环境、设备凭证可以完全留在本地；
- 可以使用本地模型，也可以按策略调用外部模型；
- 用户仍然通过 Goal / Decision / Delivery 使用产品，而不是通过底层 Worker 控制台；
- 浏览器/前台 Workspace 关闭后，已经授权的后台工程工作不应因此停止；
- Local 模式不应依赖中央 HyAgent Server 才能工作。

这是 Slice 0 最优先支持的环境。

### 3.2 团队协作环境

典型用户：产品负责人、技术负责人、多名工程师组成的软件团队。

使用方式：

- 团队共享 Project、Goal、Design Baseline、Decision、Review 和 Delivery；
- 不同工程师或本地 Executor 可以保留自己的源码和设备环境；
- 一个负责人持续组织完整 Goal；
- Human 可以看到谁在做什么，但不需要充当任务调度员；
- Team Workspace 聚合各本地环境提交的真实 Evidence 和结果；
- 不需要访问源码或设备的产品/技术负责人，应能够只通过 Workspace 处理 Decision 和 Acceptance。

重点不是“把所有源码上传中央”，而是共享必要的工程语义和可验证结果。

### 3.3 企业 / 隔离工程环境

典型用户：有组织权限、网络隔离、安全审计和多项目需求的研发组织。

使用方式仍然与前两种一致，但增加：

- 企业身份；
- 项目隔离；
- 组织策略；
- 私有模型 / 隔离模型访问；
- Remote Executor；
- 企业级审计；
- 多项目治理。

企业能力不能改变 Human 使用产品的核心方式。

---

## 4. 用户第一次打开 HyAgent

HyAgent 首屏不应该是一块空白 Chat。

用户首先进入 **工作首页**，首页回答四个问题：

1. **我现在有哪些项目？**
2. **哪些 Goal 正在推进？**
3. **现在有什么事情真的需要我处理？**
4. **哪些结果已经可以直接体验和验收？**

首页重点区域建议是：

- `继续当前项目`；
- `提出新需求 / 新问题`；
- `需要我决定`；
- `等待我验收`；
- `正在推进的 Goal`；
- `最近完成的交付`；
- `项目风险 / 异常摘要`。

“开始聊天”可以存在，但不能成为产品唯一入口。

---

## 5. 第一次接入一个项目怎么用

Project Onboarding 的目标不是让用户填几十页配置表。

### 5.1 用户提供最少信息

用户至少告诉 HyAgent：

- 这是什么项目；
- 项目源码/文档/设备在哪里；
- 自己希望 HyAgent 参与到什么程度；
- 哪些内容不能离开本地；
- 当前最重要的目标是什么。

### 5.2 HyAgent 主动建立项目理解

HyAgent 应主动发现并形成 Candidate Project Facts：

- 产品定位；
- 仓库和模块；
- 设计文档；
- 构建和测试入口；
- 主要技术栈；
- CI；
- Runtime / Device；
- 已有 ADR / Rules；
- 已有 Domain / Skill；
- 安全边界；
- 当前版本 / Slice。

### 5.3 只让用户确认真正高影响的未知项

例如：

- “这个仓库是不是当前正式开发分支？”
- “源码是否允许发送到外部模型？”
- “这两个互相冲突的设计文档哪个是 current？”

而不是问用户：

- “build 命令是什么？”——如果项目里能可靠发现；
- “有哪些模块？”——如果源码和设计能推导；
- “下一步做什么？”——如果当前 Goal 已明确。

### 5.4 Onboarding 完成后用户看到什么

用户看到的是一个项目概览：

- 这个项目是什么；
- 当前 HyAgent 理解的架构/模块；
- 当前版本 / Slice；
- 已发现的运行和验证方式；
- 关键风险或未知项；
- 已启用的专业能力；
- 当前 Goal。

不是一份长 Prompt。

---

## 6. 用户提出一个新需求时怎么用

这是 HyAgent 最核心的使用方式。

Human 可以直接说：

> “Designer 里拖进模型组件以后，希望实例、绑定和默认动作自动形成，第一次使用不要再配置一堆东西，但不能把模型和界面耦死。”

用户不需要提前形成 PRD，也不需要拆技术任务。

### 6.1 第一步：需求输入

Human 可以通过：

- 自然语言；
- 截图；
- 文件；
- 产品原型；
- 现场问题；
- 旧设计纠正；
- 运行结果；

提出需求。

这些先成为 Requirement Evidence。

### 6.2 第二步：HyAgent 展示“我现在怎么理解”

不是立刻显示“已创建 8 个 Task”。

Goal Workspace 首先展示：

- 你的原始表达；
- 我理解你真正想解决的问题；
- 目标用户是谁；
- 用户现在怎么做；
- 希望以后怎么做；
- 主要用户场景；
- 当前 In Scope；
- 当前明确不做什么；
- 不能违反的约束；
- Human 最终应该怎样验收；
- 仍有哪几个真正会改变设计的未知项。

Human 一眼可以判断：

> “你是不是理解对了。”

### 6.3 第三步：负责人形成 Design Baseline

如果没有必须 Human 决策的歧义，负责人继续完成：

- Silent Dimension Discovery；
- 场景补全；
- 边界和异常；
- 兼容影响；
- 用户行为；
- Non-goals；
- Engineering Acceptance；
- Human Acceptance。

形成 current Design Baseline。

普通 Goal 不要求 Human 每次点击“批准设计”才能继续。

Human 可以随时查看、纠正；只有高影响变化才主动请求 Human Decision。

### 6.4 第四步：系统开始工程推进

Human 看到的是 Goal 级进展：

- 正在完成什么用户场景；
- 当前阶段；
- 当前风险；
- 是否有阻塞；
- 哪些内容已经验证；
- 下一个里程碑是什么。

默认不需要看 Task 池。

---

## 7. 用户日常怎么知道“系统没跑偏”

Human 不应该靠阅读 Agent 每一条思考和日志判断。

Goal Workspace 固定展示四个对照区：

### 7.1 原始需求

Human 当时怎么说。

### 7.2 当前理解

负责人现在认为 Human 真正想要什么。

### 7.3 当前 Design Baseline

产品最终应该怎样工作。

### 7.4 当前交付状态

哪些完整用户场景已经实现和验证。

这四块能让 Human 随时发现：

- 需求理解偏了；
- 设计范围变了；
- 实现只完成了局部 Task；
- 负责人正在做与用户目标无关的工作。

不需要阅读内部技术日志。

---

## 8. 系统什么时候应该打断 Human

HyAgent 的一个重要产品承诺是：

> **只在值得 Human 判断的时候打断 Human。**

Decision Center 中只出现真正的 Decision，例如：

- 产品范围取舍；
- 用户体验方向冲突；
- 长期架构不可兼容选项；
- 高风险不可逆操作；
- 安全策略变化；
- 两个 Acceptance 目标互相冲突；
- 无法从现有事实恢复的关键业务信息。

Decision 卡片必须包含：

- 决策问题；
- 为什么现在必须决定；
- 选项；
- 各选项影响；
- 负责人建议；
- 建议理由；
- 不决定会怎样。

Human 不会因为：

- build failed；
- test failed；
- Agent 需要重试；
- Executor 没找到一个文件；
- ordinary REWORK；

被频繁打断。

---

## 9. 用户如何查看工程进展

产品提供两层视图。

### 9.1 默认：Goal 视图

适合产品负责人、技术负责人和普通 Human。

看：

- 当前目标；
- 用户场景完成情况；
- 当前理解/设计版本；
- 风险；
- Decision；
- Delivery readiness。

### 9.2 下钻：Engineering 视图

适合 Owner、工程师和希望深入检查的 Human。

可以继续查看：

- Work / Task；
- Action；
- Execution；
- Change；
- Validation；
- Evidence；
- Review；
- Provider/CI/Device readback。

原则是：

> **默认隐藏复杂度，但永远允许追溯。**

---

## 10. 一线工程师怎么用 HyAgent

工程师使用 HyAgent 不等于被 Agent 取代。

工程师可以作为：

- Human Owner；
- Executor；
- Reviewer；
- Domain Maintainer；
- 现场诊断者。

当工程师作为 Executor 时，看到的是一个明确的工程工作面：

- 为什么做；
- 要交付什么；
- 当前 Scope；
- Current Baseline；
- 可修改范围；
- 可用工具；
- 验证方式；
- Evidence 要求；
- Stop Conditions；
- 相关项目事实。

工程师不需要先阅读一段超长聊天恢复上下文。

完成后，提交真实结果和 Evidence；负责人完成 Goal 级 Review。

---

## 11. 技术负责人怎么用 HyAgent

技术负责人主要在三个地方工作：

### Goal / Design

查看：

- 需求是否理解正确；
- Design Baseline；
- 系统影响；
- 兼容性；
- Architecture Decision。

### Decision Center

处理真正影响长期架构和边界的 Decision。

### Review

必要时下钻：

- Change；
- Validation；
- Evidence；
- Architecture Conformance。

技术负责人不应该成为所有 Executor 的人工 Dispatcher。

---

## 12. 产品负责人怎么用 HyAgent

产品/项目负责人主要关心：

- Goal 有没有解决真实用户问题；
- 当前理解有没有偏；
- 哪些场景已经可用；
- 哪些问题需要业务取舍；
- 当前版本能否进入真实使用；
- 使用反馈决定下一 Slice 什么。

因此产品负责人主要使用：

- Home；
- Project Workspace；
- Goal Workspace；
- Decision Center；
- Delivery & Acceptance。

不需要长期泡在 Task 页面。

---

## 13. 用户最终怎么验收

Human Acceptance Workspace 不首先给 Human 看：

- 提交了多少 commit；
- 关闭了多少 Task；
- Agent 执行了多少轮；
- 测试总数是多少。

先给 Human 看真实结果。

根据项目类型，可以是：

- 可直接操作的产品；
- 运行中的 Feature；
- 可体验的页面；
- 设备实测；
- Before / After；
- 视频 / 截图；
- 可下载产物；
- 实际性能结果；
- 诊断问题是否消失。

然后再提供工程摘要：

- 本次实现了哪些场景；
- 关键变化；
- 已完成 Validation；
- 已知限制；
- 负责人 Engineering Acceptance；
- Remaining Risk。

Human 操作只有几类：

- Accept；
- Reject + Feedback；
- Request Scope Change；
- 暂不验收。

Reject 后，反馈重新进入 Requirement Evidence，由负责人重新判断发生在需求、设计、实现、Scope 还是 Acceptance 层，而不是把原话直接转发给 Executor。

---

## 14. 一个用户真实的一天

### 09:10

用户打开 HyAgent Workspace。

首页显示：

- Huayan：1 个 Goal 正在推进；
- HyRemoteView：1 个结果等待验收；
- 需要我决定：1；
- 其他 7 个底层 Task 正在自动推进，但首页不打扰我。

### 09:15

用户进入 Huayan Goal，看到负责人对昨天新增需求的理解已更新，当前 Design Baseline 增加了“旧工程兼容”和“自定义模型缺省行为”。

用户没有异议，不需要点“继续”。

### 10:40

系统发来 Decision：

> 旧工程打开后，是否允许自动升级项目 Schema？

给出两个选项、影响和建议。

用户选择建议项。

### 下午

底层发生一次 build failure 和两轮 REWORK，Human 没有被打断。

### 17:20

HyRemoteView Delivery 进入“等待验收”。

用户打开真实目标设备验证，确认原问题消失，点击 Accept。

这一整天 Human 真正需要操作的只有：

- 看一次需求理解；
- 做一次关键 Decision；
- 做一次最终验收。

这才是 HyAgent 希望实现的使用体验。

---

## 15. Chat 在产品中的正确位置

Chat 适合：

- 提需求；
- 补充背景；
- 追问“为什么这样设计”；
- 让负责人解释风险；
- 解释 Evidence；
- 临时探索一个想法。

Chat 不应该成为：

- 项目主页；
- Goal 唯一状态；
- Task 数据库；
- Decision 唯一载体；
- Evidence 仓库；
- Owner Handoff 文档；
- Human Acceptance 记录。

一句话总结：

> **Chat 是入口和交互层，Workspace 才是工程产品。**

---

## 16. 用户态信息架构

用户看到的产品层级建议收敛为：

```text
HyAgent
├── 首页
│   ├── 需要我决定
│   ├── 等待我验收
│   ├── 正在推进
│   └── 最近交付
├── 项目
│   ├── 项目概览
│   ├── 当前 Slice
│   ├── Goals
│   ├── Project Facts
│   └── 专业能力
├── Goal
│   ├── 原始需求
│   ├── 当前理解
│   ├── 用户场景
│   ├── 当前设计
│   ├── 工程进展
│   ├── Decision
│   ├── Review
│   └── Delivery
├── 决策中心
├── 交付与验收
└── 工程下钻
    ├── Work / Task
    ├── Action / Execution
    ├── Change
    ├── Validation
    └── Evidence
```

Domain / Skill / Experience 可以有维护工作区，但不应占据普通 Human 的默认导航中心。

---

## 17. 用户态与内部架构之间的约束关系

内部技术架构必须服务这里定义的体验。

| 用户体验 | 内部架构必须支撑 |
| --- | --- |
| Human 不重复解释项目 | 可恢复 Project Intelligence + Goal facts |
| 不依赖一个聊天 Session | Owner Continuity |
| 需求理解可随时查看 | Design Baseline + Requirement Evidence |
| Human 不做 Dispatcher | Goal Stewardship + Execution Coordination |
| 普通失败不打断 Human | Retry / REWORK / degraded mode |
| Decision 值得打断 Human | Decision classification + Authority |
| 不看 Task 也知道是否做成 | Goal-level Review + Delivery |
| 可以追溯底层证据 | Evidence / Validation / Observation |
| 本地源码不出网也能用 | local execution + context/data boundary |
| 前台关闭后工程仍能继续 | independent background Host / Runtime |
| Team Human 可以只用 Workspace | shared Goal/Design/Decision/Delivery semantics |
| 最后直接体验结果 | Delivery / Human Acceptance |

如果某项内部架构不能解释它服务哪一种用户体验，就不应该因为“架构完整”而存在。

---

## 18. Slice 0 的真实产品使用方式

Slice 0 的成功不是“后端接口都能调用”。

用户必须能够真实完成下面一次使用：

1. 接入一个真实 Project；
2. 在 Home / Project 中提出一个真实 Goal；
3. 看见 HyAgent 对需求的当前理解；
4. 看见完整用户场景和当前 Design Baseline；
5. 不管理底层 Task，让 HyAgent 负责人持续推进；
6. 中间至少经历一次普通 REWORK，不需要 Human 点继续；
7. 如果出现真正 Decision，Human 在 Decision Center 处理；
8. 最终收到完整 Delivery；
9. Human 在真实产品/设备/运行环境中体验；
10. Human Accept 或 Reject；
11. 关闭并重新进入 Workspace 后，Goal 仍可恢复。

---

## 19. 当前 Gate

用户态核心工作方式已经明确，但**产品主入口形态仍属于 P0 Product Decision**。

当前推荐：

> **Web Workspace + Local Runtime + Team/Enterprise 可选 Shared Server；Desktop Shell 后置为增强入口。**

在 Human 明确接受/否决该产品形态前：

- User Usage Gate = `HUMAN_DECISION`；
- 宣传视频 V2 不作为最终产品视觉基线；
- 内部 Architecture Gate 继续 HOLD；
- Technology Selection 继续 HOLD。
