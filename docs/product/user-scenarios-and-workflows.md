# 用户场景与端到端业务流程

> 状态：Business Design Draft  
> 本文从真实使用过程描述 HyAgent 应怎样工作，不决定页面组件、后端服务或运行时实现。

## 1. 用户使用的不是一个模型，而是一套工程交付工作方式

HyAgent 的入口是 Project 和 Goal。用户关心的是：需求被怎样理解、当前方案是什么、哪些 Task 正在执行、哪里需要决策、结果有没有证据、最终产品是否真的满足需求。

在理想情况下，Human 不需要持续管理 Agent。Human 只在三个位置出现：提出需求、处理真正的 Decision、最终验收。

Owner 承担中间的大部分工程认知与组织责任；Executor 负责具体 Task 的落地。

---

## 2. 场景一：从一句自然语言需求到真实功能交付

### 2.1 Human 提需求

Human 可以直接说：

> “我希望用户拖入一个模型组件以后，默认实例和绑定能自动形成，不要让第一次使用的人再配置一大堆关系。”

系统首先创建 Goal，并保留原始 Intent。

### 2.2 Owner 理解

Owner 不立即开始编码，而是结合 Project Facts 回答：

- 这个需求解决什么用户问题；
- 哪些行为应该自动，哪些仍需用户确认；
- 对现有模型、界面、运行时、兼容有什么影响；
- 当前 Slice 是否应该完成全部范围；
- Engineering Acceptance 和 Human Acceptance 分别是什么。

如果没有真正影响方向的歧义，Owner 不需要停下来问 Human 大量技术问题。

### 2.3 Owner 给出方案和 Task Breakdown

Human 可以看到 Owner 的理解和方案摘要，但不需要逐项批准每个 Task。

Owner 将完整 Goal 拆成边界清楚的 Task，定义依赖和 Validation，并将可执行任务放入 Task Pool。

### 2.4 Executor 落地

Executor 领取已准入 Task，按照 Scope 连续执行。执行过程中普通失败自行处理；一旦发现需要改变 Goal、Scope 或架构边界，就返回 Owner。

### 2.5 Owner Review

Executor 返回 Change、Validation 和 Evidence。Owner 检查：

- 结果是否满足 Task；
- 是否越界；
- 验证是否足够；
- 是否产生回归；
- 多个 Task 合起来是否形成完整用户场景。

不满足时直接 REWORK，不让 Human 中转。

### 2.6 Human 最终验收

Owner 确认工程上可交付后，Human 在真实环境中查看结果。Human 如果认为“能用但不是我要的体验”，Goal 重新进入 Owner 理解和规划阶段。

这个流程的重点是：Human 始终面对完整功能目标，而不是一串分散 Task。

---

## 3. 场景二：Bug 修复

Human 往往只描述现象，例如：

> “设备远程连接一段时间后偶尔停住，重连又恢复，希望定位并修掉。”

### 3.1 Owner 先建立问题定义

Owner 确认：

- 哪些设备受影响；
- 是否可复现；
- 正常场景是什么；
- 修复不能破坏哪些行为；
- 有哪些历史相似问题；
- 哪些 Evidence 最有价值。

### 3.2 诊断先于修改

Owner 将“定位原因”和“实施修复”分开组织，避免 Executor 在证据不足时大面积修改代码。

可能先安排：

- 收集连接/帧/线程/错误状态；
- 比较正常与异常运行；
- 使用已知 Failure Signature；
- 通过最小实验排除假设。

### 3.3 修复与回归

只有原因达到足够可信度后，Owner 才准入修复 Task。修复后必须覆盖原复现条件和正常场景回归。

### 3.4 经验候选

如果本次形成了稳定的识别特征和诊断路径，系统可以产生 Failure Signature / Validation Recipe Candidate，但不自动晋升为组织标准。

---

## 4. 场景三：复杂问题诊断

适用于性能退化、视频花屏、嵌入式设备异常、依赖冲突、内存增长等无法通过一次修改解决的问题。

### 4.1 负责人控制诊断收敛

复杂诊断最大的风险不是“没有想法”，而是无限发散。Owner 负责维护：

- 当前已知事实；
- 当前主要假设；
- 每个假设的验证方法；
- 已排除结论；
- 下一步最小验证；
- Stop Condition。

Executor 不需要把所有可能原因都试一遍。

### 4.2 每个假设必须可验证

例如：

| 假设 | 最小验证 | 结果 |
| --- | --- | --- |
| 网络阻塞 | 记录接收/解码时间与 socket 状态 | 支持 / 排除 |
| 解码缓冲堆积 | 观察队列长度与帧时间戳 | 支持 / 排除 |
| UI 渲染阻塞 | 对比后台帧输入与界面刷新 | 支持 / 排除 |

被排除的假设仍然是有价值的执行事实，后续同类问题无需重复验证。

### 4.3 Human 不参与普通诊断分支选择

只要 Owner 能依据 Evidence 决定下一步，就继续推进。Human 只在诊断结果意味着要改变产品范围、架构方向或接受风险时介入。

---

## 5. 场景四：跨平台 / 多环境适配

一个跨平台目标可能包含 Windows、Linux、ARM64、特定板卡等多个环境。

### 5.1 Owner 定义共同目标和允许差异

不能简单把“每个平台都能编译”当成完成。Owner 需要定义：

- 哪些行为必须一致；
- 哪些实现允许平台差异；
- 哪些 API / 抽象应该保持统一；
- 哪些平台特有能力可以独立存在；
- 如何验证新增平台没有破坏既有平台。

### 5.2 Executor 按环境执行

不同 Executor 可以分别处理不同目标环境，但所有结果回到同一 Goal。

### 5.3 Owner 做组合 Review

如果每个平台都通过自己的测试，但代码已经形成不可维护分叉，Owner 仍然可以 REWORK。

---

## 6. 场景五：多 Task、多 Executor 完成一个 Feature

这是 Slice 1 重点场景。

假设一个 Feature 同时涉及：

- Designer UI；
- C++ backend；
- Runtime；
- Compatibility test。

Owner 先形成 Task Breakdown 和依赖关系。Task 可以并行，但共享对象的写入范围必须明确。

Executor A、B、C 完成各自任务后，Owner 不只是检查每个 Result，而要验证完整用户路径。

这类场景用来证明：HyAgent 的多 Executor 不是“多个 Agent 同时写代码”，而是一个 Owner 组织多个有界执行单元完成同一 Goal。

---

## 7. 场景六：Human Decision

Human Decision 应该是低频、高价值事件。

### 示例

当前 Feature 有两种方案：

- A：立即切换新数据格式，当前实现简单，但旧项目不兼容；
- B：保持两个版本兼容一段时间，开发和测试成本更高，但用户迁移平滑。

如果项目既有原则没有规定兼容策略，且这个选择会影响产品范围和长期维护成本，Owner 应向 Human 发起 Decision。

Human 看到的不是几十条技术讨论，而是：

- 决策问题；
- 背景；
- 两个选项；
- 影响；
- Owner 建议；
- 不决策的后果。

Human 选定后，Owner 把结果转为新的项目事实，并继续规划 Task。

---

## 8. 场景七：Owner Review 与 REWORK

REWORK 是 HyAgent 中非常重要的正常流程。

Executor 返回结果后，Owner 可能发现：

- 测试不完整；
- 实现违反了项目架构；
- Scope 漂移；
- 实际结果与 Goal 不一致；
- Evidence 不足；
- 多个 Task 组合后失败。

Owner 直接形成 REWORK，明确：

- 哪个条件不满足；
- 为什么；
- 下一轮需要改什么；
- 需要补什么验证；
- 是否继续原 Task 还是重新拆分。

Human 不参与这个循环，除非返工暴露了新的业务或架构 Decision。

---

## 9. 场景八：Human Final Acceptance

Human Final Acceptance 是整个 Goal 的最后一层判断。

Human 应看到：

- 原始需求；
- Owner 最终理解；
- 实际结果；
- Demo / Screenshot / 设备结果等真实效果；
- 关键已知限制；
- Owner Engineering Acceptance 结论。

Human 不需要先读完整 diff 才能验收。

### Human 通过

Goal Completed，进入交付记录和 Experience Candidate 阶段。

### Human 不通过

Human 说明真实使用中哪里不符合预期。Owner 重新理解反馈，决定是：

- 当前 Scope 内 REWORK；
- Goal 需要调整；
- 新增 Feature；
- 变更 Acceptance；
- 暂停当前工作。

Human 反馈不会被原样直接转成 Executor 指令。

---

## 10. 场景九：经验复用

任务完成后，Owner 或系统发现某个处理方式可能值得复用。

例如：

- 一类 Qt QML import 问题有稳定检查步骤；
- Rockchip 某类视频花屏具有固定日志特征；
- 某种 CMake 链接问题有可靠诊断顺序；
- 某个跨平台兼容规则在多个项目成立。

系统创建 Experience Candidate，并保留来源和 Evidence。

下一次相似任务出现时，Owner 优先选择相关 Candidate/Skill。如果再次验证有效，再考虑晋升。

用户应该能够看到：这个经验来自哪里、在哪些版本验证过、适用什么场景，而不是只看到一句“系统记住了”。

---

## 11. 场景十：项目 Owner 管理当前 Slice

项目 Owner 关心的不是“本周关闭多少 Issue”，而是当前版本是否真的让用户完成目标场景。

Slice 页面至少回答：

- 当前服务谁；
- 用户现在能完成什么；
- 哪个端到端场景还不通；
- 哪些 Task 是 slice-critical；
- 当前最主要阻塞是什么；
- 有哪些真实用户反馈；
- 下一阶段应该解决什么。

当所有内部模块都完成，但用户仍无法完成完整场景时，Slice 不能 PASS。

---

## 12. 项目接入流程

HyAgent 第一次接入项目时，不应该要求用户手工编写一个巨大的系统 Prompt。

业务上需要形成：

1. Project Identity；
2. 产品定位与当前 Slice；
3. Repository / Asset 范围；
4. 架构与模块；
5. Build / Test / Package；
6. 运行环境与设备；
7. Rules / ADR / Decision；
8. Domain / Scenario；
9. 已有 Skill / Failure Signature；
10. 已知限制和风险。

系统可以自动发现部分事实，但最终项目事实必须允许 Owner 确认和修正。

接入完成的判断不是“扫描结束”，而是：Owner 能否用这些事实开始第一个真实 Goal。

---

## 13. 用户体验目标

HyAgent 最终希望形成以下使用体验：

Human 说清楚“我要什么”；Owner 负责把它变成工程上可落地的工作；Executor 在明确边界内持续执行；Owner 持续检查有没有真的做成；Human 最后只看完整产品结果。

如果一个场景仍然要求 Human 反复复制 Prompt、传递结果、决定每个机械步骤或自己判断所有底层 Validation，那么这个场景还没有达到 HyAgent 的产品目标。
