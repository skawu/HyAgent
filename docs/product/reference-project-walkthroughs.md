# Reference Project Walkthroughs

> 状态：Business Design Draft  
> 目的：用真实项目检验 HyAgent 的业务模型是否成立。本文不是项目实施计划，也不替代各项目自身设计文档。

## 1. 为什么需要真实项目 Walkthrough

HyAgent 的业务模型如果只能在抽象示例中成立，就不足以进入技术架构阶段。Business Design V1 至少需要用两个性质不同的项目检查：Human → Owner → Executor → Owner Review → Human Acceptance 是否能够解释真实工作，以及 Domain、Scenario、Project、Task 的组合是否自然。

当前选择：

- **Huayan**：模型驱动的工业应用平台，包含 Designer、Runtime、模型、数据、绑定、动作、告警、趋势、发布等复杂产品能力；
- **HyRemoteView**：工业/嵌入式远程访问与诊断工作台，包含 Qt 客户端、协议、远程控制、诊断和设备环境等工程问题。

两个项目都属于专业软件工程，但业务形态和工程重点不同，可以帮助发现 HyAgent 是否过度绑定某一种项目。

---

## 2. Huayan Walkthrough：模型组件拖入后的自动配置

### 2.1 Human 需求

Human 可能这样表达：

> “Designer 中拖入一个模型组件后，希望实例创建、数据绑定和默认动作能够自动形成。第一次使用时不要让用户再手工配置大量关系，但也不能把模型和界面耦死。”

这是一条产品需求，不是一条可直接执行的编码任务。

### 2.2 Owner 理解

负责人需要先识别真实目标：

- 用户希望降低 Designer 首次使用成本；
- 自动化不能破坏模型驱动的设计原则；
- 内置模型、自定义模型和自定义组件可能需要不同处理；
- 默认配置应该可被用户继续编辑，而不是形成隐藏魔法；
- 需要同时考虑 Designer 保存结果与 Runtime 解释结果的一致性；
- 兼容既有项目是潜在约束。

负责人将 Human 的一句话转换成 Engineering Goal：

> 在不破坏模型与界面解耦、项目可编辑性和既有兼容性的前提下，使用户把一个已具备模型语义的组件放入画面后，可以获得可运行的默认实例、绑定和动作配置，并且这些配置能够被明确展示和继续编辑。

### 2.3 Owner 方案

负责人检查 Huayan 当前项目事实后，需要形成业务和工程方案。例如：

- 先定义哪些配置可以由模板提供默认值；
- 明确哪些值必须来自当前 Project / Model Context；
- 区分“自动生成默认配置”和“运行时隐式推断”；
- 保证 Designer 中生成的关系可见、可保存、可修改；
- Runtime 只消费已经形成的明确项目事实；
- 自定义模型缺少必要元数据时，应该给出可理解的配置引导，而不是静默失败。

这些结论属于 Owner 责任，不应该直接交给 Executor 自己决定。

### 2.4 Task Breakdown

负责人可能形成如下 Task：

| Task | 结果 | Validation |
| --- | --- | --- |
| T1 | 定义模型组件默认实例/绑定/动作的业务规则与项目表示 | Schema / design consistency review |
| T2 | Designer 在拖入组件时根据项目事实生成默认配置 | Designer interaction scenario |
| T3 | 属性/绑定界面能看到并修改自动生成结果 | UI behavior verification |
| T4 | Runtime 正确消费保存后的结果 | Runtime integration test |
| T5 | 既有工程不受破坏 | Compatibility validation |

如果 T1 没有通过，T2/T3 不应自行创造新的配置语义。

### 2.5 Executor

不同 Task 可以由不同 Executor 负责。例如：

- C++/Schema Executor；
- Qt/QML Designer Executor；
- Runtime Executor；
- Test / Validation Executor。

每个执行者只修改自己被授权范围，并返回真实变更和验证结果。

### 2.6 Owner Review

负责人不能因为五个 Task 都“完成”就直接交给 Human。需要验证完整用户路径：

1. 创建/打开工程；
2. 选择具有模型语义的组件；
3. 拖入画面；
4. 默认实例和关系形成；
5. 用户可以看见、修改；
6. 保存工程；
7. Runtime 加载；
8. 数据和动作行为符合预期；
9. 旧工程仍可工作。

如果某个环节不成立，负责人组织 REWORK。

### 2.7 Human Acceptance

最终 Human 不需要看所有 Task 日志，只需要在真实 Designer 中体验：

- 是否显著减少首次配置；
- 默认行为是否符合直觉；
- 自动生成内容是否透明可改；
- 是否仍然符合模型驱动产品定位；
- 旧项目和自定义能力是否可接受。

Human 如果认为“技术上能用，但交互仍然太复杂”，Goal 没有完成，需要 Owner 重新理解并调整方案。

### 2.8 对 HyAgent 业务模型的验证

这个案例验证了：

- Human 可以从产品体验出发提需求，不必先拆技术任务；
- Owner 必须理解产品定位和跨 Designer/Runtime 的完整影响；
- Task Pool 可以覆盖多个模块和执行者；
- Owner Review 必须做端到端场景，而不是只看代码；
- Human 最终验收和 Owner 工程验收是不同层级。

---

## 3. HyRemoteView Walkthrough：远程连接异常诊断与修复

### 3.1 Human 需求

Human 可能描述：

> “某些工业设备远程连接后偶发画面停滞，重连又恢复。希望定位并修掉，不能因为修复影响正常设备的连接稳定性。”

这里 Human 给出的是现象、期望和风险边界。

### 3.2 Owner 理解

负责人需要先区分问题可能来自：

- 协议状态；
- 网络异常恢复；
- 客户端渲染；
- 本地缓冲；
- 设备端行为；
- 多线程或生命周期；
- 特定设备兼容。

负责人不能一开始就把问题定义成“修改 RFB 重连逻辑”。

Engineering Goal 可以描述为：

> 在可重复复现或取得足够运行证据的基础上定位远程画面停滞的主要原因，实施最小必要修复，并证明正常连接、异常恢复和至少一个目标设备场景没有明显回归。

### 3.3 诊断方案

负责人优先组织诊断，而不是直接安排大规模重构。

可能的任务顺序：

| Task | 目的 |
| --- | --- |
| T1 | 建立复现条件并收集连接、帧、线程和异常恢复 Evidence |
| T2 | 根据证据缩小到协议/网络/渲染中的主要方向 |
| T3 | 对确认原因实施最小修复 |
| T4 | 回归正常连接、断线恢复和目标设备 |
| T5 | 将稳定诊断特征提炼成 Failure Signature Candidate |

T2 的方向必须由 Evidence 决定。Executor 不应因为熟悉某个模块而直接改那个模块。

### 3.4 Executor

诊断 Executor 可以运行日志、抓取状态、做本地复现；修复 Executor 可以修改相应模块；设备验证 Executor 可以在目标环境运行验证。

如果执行过程中发现“原假设不成立”，这是正常结果。Result 应保留被排除假设和对应 Evidence，Owner 据此重新组织下一 Task。

### 3.5 Owner Review

负责人重点检查：

- 修复是否针对已确认原因；
- 是否只是增加重试掩盖问题；
- 正常设备连接是否回归；
- 异常恢复是否稳定；
- 新增日志或诊断能力是否造成副作用；
- Failure Signature 是否有足够事实支持。

### 3.6 Human Acceptance

Human 最终关心的是：

- 原始现场/目标设备问题是否消失；
- 使用稳定性是否改善；
- 是否引入新的操作负担；
- 是否可以进入下一轮真实使用。

### 3.7 对 HyAgent 业务模型的验证

这个案例验证了：

- HyAgent 必须支持“问题诊断”而不只支持 Feature 编码；
- Owner 控制假设与验证方向，避免 Executor 无限试错；
- Evidence 是 Review 的核心输入；
- Domain/Scenario 可以组合为 Remote Access + Protocol + Qt/Embedded Debugging；
- 有价值的诊断经验可以进入 Failure Signature / Validation Recipe，而不是埋在聊天中。

---

## 4. 两个项目共同说明的问题

Huayan 和 HyRemoteView 的具体工程对象不同，但主业务模型可以保持一致：

`Human Intent -> Owner Engineering Translation -> Task Pool -> Executor -> Evidence -> Owner Review -> Human Acceptance`

共同要求包括：

- 项目事实必须长期存在；
- Owner 的责任不能被 Executor 替代；
- Task 是执行单元，Goal 才是 Human 真正验收的对象；
- Evidence 和 Review 不能只依赖自然语言汇报；
- 专业能力要围绕 Domain / Scenario 复用；
- Human 应从中间协调退出，只保留真正的决策与最终验收。

这说明 HyAgent 的业务模型可以跨不同专业软件工程项目成立，同时仍允许每个项目保留自己的架构、规则、工具和验收方式。

---

## 5. Business Design Gate 结论要求

在进入 Architecture Design 前，至少还需要对这两个 Walkthrough 回答：

- Workspace 是否能自然展示上述信息，而不要求用户切换多套任务系统；
- Owner 如何看到 Goal 与多个 Task 的组合效果；
- Executor 如何只得到当前需要的上下文，而不是整个项目全部信息；
- Human 如何只看到真正需要自己处理的 Decision；
- 最终 Acceptance 如何回到真实运行或界面效果；
- 经验候选如何保留来源和适用范围。

这些问题属于 Business Design 的剩余 Review 项，不应提前用某个技术实现代替答案。
