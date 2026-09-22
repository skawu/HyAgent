# HyAgent 语言与内容规范

> 状态：Project-wide Design Policy  
> 适用范围：HyAgent 后续所有产品设计、业务设计、技术设计、Issue、PR、Review、Decision、代码、注释、Schema、日志、工具接口和用户界面。  
> 原则：**Human 可读内容中文优先；机器和实现内部英文优先；代码注释中文优先；代码实现英文优先。**

## 1. 为什么要区分 Human 语言与实现语言

HyAgent 同时服务两类读者：Human 和机器/开发工具。

Human 需要快速理解产品、需求、方案、风险、决策、验收和结果。对当前项目而言，中文是主要工作语言。如果正式文档、Issue、Review、界面和验收结果大量使用英文，Human 的阅读成本会上升，也容易把本来应该清楚表达的业务判断藏在缩写和技术术语后面。

代码、Schema、API、协议字段、标识符和机器状态则需要稳定、紧凑、跨工具兼容。英文和 ASCII 标识更适合代码生态、自动化、序列化、检索和第三方工具集成。

因此 HyAgent 不采用“所有内容统一一种语言”的做法，而采用按受众分层的语言策略。

## 2. 总体规则

### 2.1 Human 可见内容：中文为主

凡是主要用于 Human 阅读、判断、决策或验收的内容，默认使用中文。

包括但不限于：

- README 和正式设计文档；
- 产品定位、业务功能设计、技术架构说明；
- 用户场景、操作说明、验收说明；
- Issue 标题和正文；
- PR 标题、正文和 Review 结论；
- ADR / Decision；
- Human Decision 请求；
- Owner Review、REWORK、Acceptance；
- Release Note、Migration Guide、Troubleshooting Guide；
- 用户界面文案、提示、错误说明；
- 宣传图、产品介绍图和面向 Human 的图表标签；
- 最终交付总结和 Evidence 摘要。

必要的英文 canonical term 可以保留，例如 `Owner`、`Executor`、`Goal`、`Task`、`Execution`、`Evidence`，但正文应以中文解释为主。

推荐写法：

> 负责人（Owner）对完整 Goal 的工程交付负责。

不推荐长期写成中英文重复句：

> Owner is responsible for the engineering delivery of the Goal. 负责人负责 Goal 的工程交付。

除非确有国际化或协议说明需要，否则不做全篇中英双语复制。

### 2.2 机器和内部实现内容：英文为主

主要用于程序、工具、序列化、自动化和系统内部交换的内容，默认使用英文和稳定 ASCII 标识。

包括但不限于：

- 源代码标识符；
- 类名、函数名、变量名、namespace、package/module 名；
- 文件名和目录名；
- JSON / YAML / Protobuf / Schema 字段；
- API path、RPC method、event type；
- enum value、state code、error code；
- CLI command、flag、environment variable；
- metric name、trace/span attribute；
- machine-readable log field；
- internal prompt key、tool parameter、runtime marker；
- protocol identifier、version identifier、compatibility key。

示例：

```text
owner_id
execution_id
review_status
HUMAN_DECISION
EVIDENCE_MISSING
hyagent.executor.claim
```

不建议为了中文可读性把机器字段改成拼音或中文 Unicode key。

## 3. 代码规则

### 3.1 代码实现：英文为主

代码中的命名遵循主流语言和生态习惯，使用英文表达业务语义。

例如：

```cpp
class GoalReviewService;
bool validateEvidence(const EvidenceSet &evidence);
ExecutionResult executeTask(const TaskContract &contract);
```

不要写：

```cpp
class MubiaoShenChaFuWu;
bool jianChaZhengJu(...);
```

也不使用中文变量名作为常规实现方式。

### 3.2 代码注释：中文为主

代码注释主要服务维护者理解“为什么这样做、边界是什么、哪里容易出错”。HyAgent 项目中的代码注释默认使用中文。

示例：

```cpp
// 这里不能直接把 Execution PASS 等同于 Goal 完成。
// Human 最终验收属于独立业务阶段，必须由上层 Acceptance 流程确认。
if (execution.reviewStatus() == ReviewStatus::Pass) {
    publishEngineeringResult(execution);
}
```

注释中涉及代码符号、协议字段、第三方 API 时保留原英文标识，不做强行翻译。

### 3.3 不为“中文注释”而制造无价值注释

中文优先不等于每一行代码都要加中文解释。

以下注释没有价值：

```cpp
// i 加一
i++;
```

应该优先注释：

- 设计意图；
- 非直观业务规则；
- 安全边界；
- 并发约束；
- 兼容原因；
- 容易误改的历史背景；
- 为什么不能采用看起来更简单的实现。

### 3.4 Docstring / API 注释

如果 Docstring 主要给 HyAgent 项目维护者阅读，中文为主；参数名、返回类型、异常代码保留英文。

如果某段注释必须被外部生成器、标准工具或国际第三方生态消费，可以按工具要求使用英文，但要避免让 Human-facing 产品文档因此转成英文。

## 4. Human 界面与机器状态分离

同一事实可以同时有英文机器值和中文展示值。

例如内部状态：

```text
PASS
REWORK
HUMAN_DECISION
```

Human 界面显示：

```text
通过
需要返工
需要人工决策
```

内部错误码：

```text
EXECUTOR_IDENTITY_MISMATCH
```

Human 看到的错误说明：

> 当前执行者身份与工作区登记信息不一致，已停止写入。请重新初始化执行环境或切换到正确工作区。

原则是：**机器值稳定，Human 表达清楚。**

## 5. 日志、Evidence 与诊断输出

内部日志字段、事件名、错误码和指标名使用英文，便于检索、聚合和工具处理。

Human 直接查看日志时，不要求把所有原始日志翻译成中文。产品应优先提供中文摘要，并允许展开查看英文原始记录。

推荐结构：

```text
中文结论：构建失败，原因是 Qt6::Quick 链接依赖缺失。

原始证据：
CMake Error at ...
Target "designer" links to Qt6::Quick but the target was not found.
```

Evidence 的机器引用、commit SHA、文件路径、命令和原始工具输出保持原样，不为中文展示破坏可复现性。

## 6. Issue、PR、Review 与提交信息

### Issue / PR

Issue 和 PR 是 Human 经常阅读的项目事实，因此标题、正文、Acceptance、Review 结论默认中文为主。代码符号、路径、状态码和 canonical object name 可以使用英文。

### Commit message

Commit message 同时服务 Human 和工具。HyAgent 默认允许使用简洁英文 type/prefix + 中文主体，例如：

```text
docs: 完善需求理解与设计综合模型
fix: 修复 Executor claim 释放条件
feat: 增加 Goal Review 结果投影
```

这样既保留常见 Git 生态约定，也保证 Human 一眼理解提交内容。

### Review

Review 结论、风险、REWORK 原因和 Human Decision 必须中文为主，不允许只留下英文缩写或一句 `LGTM` 作为正式验收事实。

## 7. 文档与图示规则

正式文档标题、正文、表格说明和图中主要标签使用中文。

必要英文术语采用“中文主称 + 英文 canonical term”的方式，在首次定义或容易歧义处标注即可。

例如：

- 负责人（Owner）
- 执行者（Executor）
- 工程目标（Goal）
- 执行实例（Execution）

后续同一篇文档中可直接使用稳定中文主称或 canonical term，不重复双语堆叠。

宣传图、产品概览、Human Workspace 等视觉材料必须以中文可直接理解为目标。

## 8. Skills、Domain 与 Project Facts

Skills、Domain、Scenario、Failure Signature 等同时具有机器身份和 Human 描述。

推荐：

```yaml
id: qt.qml.import-debugging
name: Qt/QML 导入问题诊断
summary: 用于定位 QML import path、module registration 和部署缺失问题。
```

其中：

- `id`、schema key、version、machine state：英文；
- `name`、`summary`、Human-facing instructions：中文；
- code/example identifier：英文；
- 解释为什么使用该 Skill：中文。

## 9. HyAgent 自身对 Human 的输出规则

HyAgent 后续所有直接给 Human 的响应默认中文为主，包括：

- 需求理解；
- 方案说明；
- Human Decision；
- 工作进展；
- Review 结果；
- 风险说明；
- 最终交付和验收摘要。

只有以下情况可以主要使用英文：

- Human 明确要求英文；
- 必须原样展示代码、日志、命令、协议或第三方内容；
- Human 正在审查英文接口/文档本身。

即使引用英文技术内容，也应在需要 Human 判断时提供中文解释。

## 10. 语言策略不是翻译层，而是产品边界

本规范不是要求实现完成后再做一次中文翻译。

Human-facing information architecture、Decision、Review、Acceptance 和错误体验从设计阶段就应该以中文可理解性作为验收条件；机器层则从设计阶段就使用稳定英文标识。

后续 Architecture Design 必须支持“英文内部语义 + 中文 Human presentation”的分层，而不是把某一层的语言选择强迫到整个系统。

## 11. 自审清单

提交任何项目成果前检查：

- Human 要直接阅读的内容是否以中文为主；
- 关键结论是否因为英文缩写过多而难以理解；
- 机器字段和代码标识是否保持英文稳定性；
- 代码注释是否以中文解释真正需要解释的意图和边界；
- 是否为了中文化错误翻译了代码符号、路径、错误码或第三方 API；
- 是否出现无必要的整篇中英双语重复；
- 原始日志和 Evidence 是否保持可复现；
- Human-facing Review / Decision / Acceptance 是否能脱离源码直接读懂。

本规范适用于后续所有 HyAgent 设计与实现。若某个工具链存在强制语言格式，局部按工具要求处理，但不得无理由改变 Human-facing 中文优先原则。