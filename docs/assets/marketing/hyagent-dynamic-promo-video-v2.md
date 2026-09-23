# HyAgent 动态宣传视频 V2

> 状态：产品用户态视觉基线 / 动态视频设计  
> 目的：用真实的动态 UI 演示和工程闭环动画说明 HyAgent 的最终产品形态，以及它与普通聊天式 Agent / Task Agent 的核心区别。  
> 约束：不使用静态宣传图轮播替代动态产品演示；不夸张宣传尚未实现的能力；画面必须与当前产品设计一致。

## 1. 为什么重做

V1 的画面主要由静态宣传图和旁白组成，虽然内容语义正确，但不能让 Human 看到 HyAgent 实际会怎样被使用，也无法体现它与普通 Agent 在产品交互和责任模型上的区别。

V2 改为真正的动态产品演示：

- UI 元素实时进入、移动、更新；
- Project Onboarding 扫描过程动态推进；
- Goal Workspace 中 Human 需求逐字输入，随后形成当前理解、用户场景和 Design Baseline；
- 执行阶段动态展示 Build FAILED → Owner REWORK → Build PASS / Test PASS，且 Human 保持“当前无需操作”；
- Decision Center 只出现一个真正高影响决策，并展示选项、影响和负责人建议；
- Delivery 页面动态演示模型组件拖入后形成实例、绑定和动作，再进入 Human 产品验收；
- 结尾用动态对照说明普通 Agent 与 HyAgent 的产品差异。

## 2. 视频不是当前实现能力宣称

视频顶部固定显示：

> **目标产品形态 · 动态演示**

它表达已经通过产品设计的最终用户态，不表示当前代码已经实现全部页面和能力。

视频禁止出现以下未经证明的宣传：

- “效率提升 10 倍”；
- “完全无人开发”；
- “全自动完成任何软件项目”；
- “100% 正确”；
- 任何没有真实 Evidence 的性能或质量数字。

## 3. 动态分镜

| 时间 | 场景 | 动态内容 | 需要表达的产品事实 |
| --- | --- | --- | --- |
| 0–11s | 普通 Agent vs HyAgent | Chat 消息持续滚动；HyAgent Workspace 中 Project / Goal / Decision / Delivery 卡片依次进入 | 区别不是 Agent 数量，而是谁持续负责完整 Goal |
| 11–28s | Project Onboarding | 发现仓库、构建、测试、运行环境、设备；进度条推进；只有两个高影响 Unknown 标记需确认 | 系统先理解项目，不让 Human 填几十项配置 |
| 28–46s | Goal Workspace | Human 需求逐字输入；原始需求、当前理解、用户场景、Design Baseline 依次形成 | 一句需求不会直接变成 Task，先形成可校正设计 |
| 46–66s | 执行与 Review | Build FAILED、Owner REWORK、Build PASS、Test PASS 等工程事件动态更新；Human lane 保持“无需操作” | 普通失败和返工在负责人—执行者闭环内处理，Human 不做 Dispatcher |
| 66–83s | Decision Center | 高影响 Decision 滑入；A/B/C 方案、影响和负责人建议出现；光标采用建议方案 | Human 注意力只用于真正关键的决策 |
| 83–99s | Delivery & Acceptance | 产品界面中模型组件从左侧拖入画布，实例/绑定/动作自动形成；光标执行产品验收 | 先看真实产品结果，再看 Evidence，最后由 Human 验收 |
| 99–108s | 差异总结 | 两侧产品心智动态对照 | 普通 Agent 以 Chat/Session/Task 为中心；HyAgent 以 Project/Goal/Design/Decision/Delivery 为中心 |

## 4. 中文旁白基线

旁白只讲产品事实和目标使用方式，核心表述：

> 很多 Agent 从一次对话开始，也常常停在一次任务结束。HyAgent 的目标不同：它以 Project 作为长期工程环境，以 Goal 作为工作的中心。
>
> 第一次接入项目时，HyAgent 先理解现有仓库、文档、构建、测试、运行环境和设备，只把真正高影响、无法可靠判断的问题交给 Human 确认。
>
> 当 Human 提出一个功能或问题，系统不会立刻把需求拆成一串任务。负责人先保留原始表达，形成当前理解、用户场景、范围、约束和 Design Baseline，让 Human 能尽早发现理解偏差。
>
> 进入执行后，Human 默认看到的是完整用户场景的推进情况，而不是几十个 Task 和 Agent 日志。普通构建失败、测试失败和局部返工，由负责人和执行者在工程闭环中继续处理。
>
> 只有真正影响产品范围、用户体验、长期架构、安全或最终验收的事项，才进入 Decision Center。系统给出问题、选项、影响和负责人建议，把 Human 的判断留给真正重要的时刻。
>
> 当工程结果达到交付条件，HyAgent 先把真实产品、页面、设备、Demo 或运行结果交给 Human 体验，再提供 Design 对照、验证证据、已知限制和工程审查结论。
>
> 这就是 HyAgent 与普通聊天式 Agent 的核心区别：不是把更多工程步骤交给 Human 指挥，而是把需求理解、设计、执行组织、审查返工和交付整合成一个长期、可恢复、可验收的软件工程工作空间。

## 5. 视觉要求

- 16:9；
- 中文为主；
- 使用实际目标 Workspace 结构，不使用抽象机器人、脑图、发光网络线作为主要视觉；
- 交互必须是真正运动：输入、拖拽、状态变化、进度变化、光标操作、面板转场；
- 画面要能独立说明产品，不依赖旁白才看得懂；
- Human 默认看到 Project / Goal / Decision / Delivery；Task / Action / Execution / Evidence 作为工程下钻层存在；
- 所有 Claim / Lease / Worker 等内部实现机制不作为宣传视频主视觉。

## 6. 当前交付说明

V2 已按上述分镜生成本地 MP4 交付件。GitHub 当前的 Actions runner 分配问题仍由 #34 跟踪，因此 GitHub-hosted MP4 artifact 在 runner 恢复前不作为当前完成条件；本文件和后续 renderer 负责保证视频可以重建并与产品设计同步演进。
