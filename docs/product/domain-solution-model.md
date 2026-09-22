# HyAgent 领域解决方案模型

> 状态：Business Design Draft  
> 目的：说明 HyAgent 如何把领域知识、专业 Skills、工程经验、项目上下文和工具能力组合成面向真实工程目标的端到端解决方案。本文不定义运行时、模型路由、插件协议或软件模块。

## 1. 设计结论

HyAgent 的产品价值不在于拥有一个“更聪明的通用 Coding Agent”，而在于针对特定软件工程领域，把完成一类真实工程工作所需的知识、方法、验证手段、历史经验和工具条件组织起来，并在当前项目和当前任务中形成可执行的解决方案。

产品组合模型保持为：

`Domain × Scenario × Project × Task`

四个维度分别回答：

- **Domain**：当前工作需要哪些长期专业知识；
- **Scenario**：当前属于哪一种具体工程情境；
- **Project**：本项目有哪些独有架构、规则、环境和限制；
- **Task**：这次具体要做成什么、验证什么、交付什么。

HyAgent 不把这四个维度简单拼成一段 Prompt。组合结果应当体现为负责人可以直接使用的工程信息：适用的方法、可复用的 Skill、已知失败模式、建议验证方式、需要的工具能力、项目约束和当前 Task 的实际目标。

---

## 2. 什么叫“领域解决方案”

领域解决方案不是一个固定 Agent，也不是一个单独 Skill。

它是一组围绕某类工程问题长期维护的能力资产，加上当前 Project 和 Task 的实际约束，在负责人组织下形成的工程处理方式。

一套成熟的领域解决方案通常包含以下内容。

| 内容 | 作用 |
| --- | --- |
| Domain Knowledge | 领域概念、平台机制、常见边界和版本差异 |
| Scenario | 把广泛领域收敛到具体工作情境 |
| Skills | 可直接复用的工程方法或操作能力 |
| Patterns | 已多次验证的设计/处理方式 |
| Validation Recipes | 明确怎样证明结果正确 |
| Failure Signatures | 已知失败现象、识别依据和处理经验 |
| Tool Capability Requirements | 完成该类任务通常需要什么工具、设备或环境能力 |
| Applicability | 哪些版本、平台和场景适用，哪些不适用 |
| Examples / Reference Tasks | 真实任务中如何使用这些能力 |
| Provenance | 这些知识和经验来自哪里、经过哪些验证 |

领域解决方案的目标是减少重复认识问题和重复试错，而不是替代负责人做产品和项目决策。

---

## 3. Domain 的业务边界

Domain 是长期稳定的专业工程能力边界。

首批候选领域可以包括：

- Qt / QML；
- C++ / CMake；
- Embedded Linux；
- Rockchip；
- Multimedia / Video；
- Streaming Media；
- Web / H5；
- Digital Twin；
- Industrial Edge。

Domain 的划分不要求和组织部门、代码仓库或 Agent 角色一致。

例如 Qt Domain 可以同时服务桌面软件、嵌入式设备和跨平台项目；Rockchip Domain 可以同时服务 BSP、系统调试、多媒体和 NPU 相关工作。

Domain 的价值来自长期积累的专业事实和工程方法，而不是名字本身。

---

## 4. Scenario 的作用

同一个 Domain 中，不同 Scenario 往往需要完全不同的处理路径。

以 Qt 为例：

- Qt Desktop UI；
- Qt Embedded；
- QML Performance；
- Cross-platform Adaptation；
- Packaging / Deployment；
- Qt Multimedia Debugging。

以 Rockchip 为例：

- BSP Adaptation；
- Device Tree Debugging；
- MPP / RGA Multimedia；
- OpenWrt Integration；
- Board Runtime Debugging；
- NPU Deployment。

Scenario 的主要价值是帮助负责人快速确定：哪些知识相关、哪些 Skill 有价值、需要什么 Evidence、哪些 Failure Signature 值得优先检查。

Scenario 不是固定工作流。真实项目可以因为版本、架构和环境差异采用不同处理方式。

---

## 5. Project 是组合中的约束中心

通用领域知识不能覆盖项目自己的事实。

同一个 Qt Embedded Task，在不同 Project 中可能存在完全不同的：

- Qt 版本；
- C++ 标准；
- 构建链；
- QML 组织方式；
- 设备图形栈；
- 发布环境；
- 可修改范围；
- 验证设备；
- 安全和代码外发规则。

因此组合领域能力时，Project Facts 是强约束。

当领域经验和项目事实冲突时，负责人不能直接套用通用经验。系统应明确显示冲突，由负责人判断该经验是：

- 不适用；
- 需要 Project-specific adaptation；
- 说明当前 Project Facts 已过时；
- 需要进一步验证。

项目上下文的存在，是 HyAgent 与“把专业知识全部写进系统 Prompt”之间的重要区别。

---

## 6. Task 决定最终组合

Domain 和 Scenario 给出候选能力，Project 给出实际边界，Task 决定本次到底需要什么。

例如当前 Task 为：

> RK3588 设备上 Qt 6.8 QML 视频运行约 20 分钟后出现花屏，需要定位原因并修复，不能破坏当前正常播放路径。

可能需要组合：

- Qt / QML；
- Qt Multimedia；
- Rockchip Multimedia；
- Embedded Runtime Debugging；
- 当前设备和图形栈 Project Facts；
- 视频链路相关 Failure Signatures；
- 日志、帧时间戳、资源状态等 Validation Recipes；
- 可以操作目标设备的 Executor Capability。

而同一项目中一个“修改设置页文字”的 Task，不应该因为 Project 使用 Rockchip 就自动加载整套 Rockchip 调试能力。

组合必须围绕 Task 的实际需要，而不是越多越好。

---

## 7. 负责人如何使用领域解决方案

领域解决方案首先服务 Owner，而不是绕过 Owner 直接控制 Executor。

负责人在需求理解和方案阶段使用这些能力完成：

1. 判断当前问题涉及哪些 Domain / Scenario；
2. 查找项目中已经启用并兼容的 Skills；
3. 检查历史 Failure Signatures 和已验证经验；
4. 选择适合当前 Goal 的 Validation 方式；
5. 判断需要哪些工具、设备和 Executor Capability；
6. 形成工程方案和 Task Breakdown；
7. 在 Review 时使用领域规则和 Validation Recipe 判断结果是否可信。

系统可以帮助推荐，但负责人必须能看到推荐的来源、适用范围和限制。

不能出现“系统自动选中了某个 Skill，所以负责人无法解释为什么这样做”的黑盒工作方式。

---

## 8. Executor 得到的不是整个领域知识库

执行者只需要当前 Task 所需的最小充分上下文。

一个 Qt/Rockchip Executor 可能得到：

- 当前 Task Contract；
- 相关 Project Facts；
- 与本 Task 匹配的两个 Skills；
- 一个 Failure Signature；
- 一个 Validation Recipe；
- 允许使用的设备/工具；
- 已知禁止范围。

执行者不应该默认加载整个组织的所有 Qt、Rockchip、Streaming Media 资料。

这样可以减少上下文噪声，也降低跨项目信息误用和安全风险。

---

## 9. Skill 的产品要求

Skill 要成为长期产品资产，至少要能够回答：

- 解决什么工程问题；
- 属于哪个 Domain / Scenario；
- 什么情况下适用；
- 需要什么前置事实；
- 输入是什么；
- 典型操作步骤是什么；
- 需要哪些工具；
- 怎样验证结果；
- 需要什么 Evidence；
- 已知失败和误用是什么；
- 来源于哪些真实任务；
- 支持哪些版本；
- 当前生命周期是什么。

Skill 不能只是一段“请你作为专家完成某项工作”的角色提示。

---

## 10. Pattern、Validation Recipe 和 Failure Signature

这三类资产承担不同职责。

### Pattern

用于表达“某类问题经过多次验证后，怎样设计或处理更稳定”。

### Validation Recipe

用于表达“怎样证明某个结果是正确的”。

### Failure Signature

用于表达“出现什么现象时，优先怀疑什么，以及怎样快速支持或排除这个判断”。

三者都可以与 Skill 组合，但不应该合并为一个万能 Knowledge Item。

例如视频长期运行花屏问题：

- Skill 可以描述如何采集解码/渲染链路信息；
- Failure Signature 可以描述某类队列增长或时间戳异常特征；
- Validation Recipe 可以规定连续运行时长、观察指标和判定方式；
- Pattern 可以记录长期播放链路中应保持的资源生命周期设计原则。

---

## 11. Experience 如何进入领域解决方案

真实任务完成后形成的 Experience Candidate，只有在明确适用范围并经过再次验证后，才可以进入长期领域解决方案。

一个 Experience 晋升时需要回答：

- 这是 Project-specific 还是 Generic；
- 适用于哪些版本和环境；
- 是否已经 Replay；
- 是否在第二个 Task 或 Project 中再次成立；
- 是否应该更新现有 Skill / Pattern / Failure Signature，而不是新增重复条目；
- 是否存在已知反例。

领域能力应随着真实工程事实演进，而不是根据模型生成内容无限增长。

---

## 12. 领域解决方案的版本与兼容

领域知识和 Skills 不是永久正确的。

例如：

- Qt 5 与 Qt 6 的行为不同；
- Rockchip 不同 SoC / BSP 的多媒体栈不同；
- 某个构建工具的新版本改变了默认行为；
- 某个 Failure Signature 在新驱动中已经失效。

因此每项可复用能力必须保留适用范围和版本信息。

当当前 Project 与能力版本不匹配时，系统不能静默套用，应明确标记兼容状态。

---

## 13. 面向最终产品的领域解决方案形态

对最终用户来说，领域解决方案不应该表现为“请先选择十几个 Prompt”。

更合理的产品体验是：

1. Project 已经声明或识别主要技术领域；
2. Human 提出 Goal；
3. Owner 根据 Goal 和 Project Facts 判断需要的 Domain / Scenario；
4. 系统给出相关 Skill、经验、Validation 和工具能力；
5. Owner 形成方案和 Task；
6. Executor 获得与当前 Task 匹配的最小上下文；
7. 任务结果经过领域相关 Validation 和 Owner Review；
8. 新经验按事实决定是否进入领域资产。

Human 可以看到“本次使用了哪些专业能力以及为什么”，但不需要参与每次能力选择。

---

## 14. 与固定角色型 Agent 的区别

固定角色型 Agent 常见组织方式是：架构师 Agent、开发 Agent、测试 Agent、Reviewer Agent。

HyAgent 不把这些角色作为专业能力的主要组织方式，因为真实任务往往同时跨多个专业领域。

例如一个 Qt Embedded 视频问题需要的不是一个抽象“高级开发 Agent”，而是：

`Qt + Multimedia + Rockchip + Embedded Debugging + 当前 Project Facts + 当前 Task`

Owner / Executor 仍然作为责任角色存在，但专业能力由 Domain 和 Scenario 组合。

---

## 15. Slice 0 到后续版本如何验证这一模型

Slice 0 不要求先建完整领域市场或自动能力组合引擎。

只需要在真实任务中证明：

- Owner 能基于项目事实选择少量明确的领域知识和工程方法；
- Executor 能获得正确而不过量的上下文；
- Validation 与 Evidence 可以复用；
- 任务完成后能识别是否产生了值得沉淀的经验。

只有这些价值在真实项目中成立，后续才有必要继续建设更完整的 Domain Pack、自动组合、Skill Registry 和 Experience Promotion 能力。
