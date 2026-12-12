# HyAgent 负责人能力设计

> 状态：SUPPORTING DESIGN INPUT / NON-CANONICAL  
> 目的：明确“负责人（Owner）”既是稳定责任角色，也是 HyAgent 必须提供的核心产品能力，避免产品最后退化成一个只能靠 Human 自己承担 Owner 工作的治理平台。
>
> 当前产品责任与用户行为以 Human 批准的产品设计 V2 为准。本文件只展开 Owner Capability，不构成技术实现合同；Owner 智能运行层的技术承载仍是 #149 中 TR-01 / DIRECTION-02 的待纠偏事项。

## 1. 关键结论

HyAgent 的核心产品承诺不是“提供几个执行 Agent”，而是：

> **Human 说明要解决的问题和希望得到的结果，HyAgent 能提供一个对完整 Goal 负责的负责人能力，持续维护需求理解、设计基线、工程方案、任务组织、结果审查和交付综合。**

因此必须区分：

- **Owner responsibility**：稳定业务责任，表示谁对当前 Goal 的工程交付负责；
- **HyAgent Owner capability**：HyAgent 产品提供的负责人能力，可以承担上述责任；
- **具体 Agent / Model / Session**：实现负责人能力的某个运行实例，不天然拥有 Owner Authority。

这三者不能混为一谈。

---

## 2. 默认产品体验

在 HyAgent 的理想状态下，一个普通软件工程 Goal 默认由 **HyAgent 负责人** 承担 Owner 责任，Human 保留产品价值、关键 Decision 和最终验收 Authority。

典型体验：

1. Human 选择项目并描述需求；
2. HyAgent 建立 Goal；
3. HyAgent 负责人吸收需求证据和项目事实；
4. 维护整体理解、场景和 Design Baseline；
5. 需要 Human 的高影响问题才进入 Decision；
6. 形成工程方案和 Task；
7. 组织 Executor 执行；
8. 基于 Evidence Review / REWORK；
9. 形成 Delivery；
10. Human 最终验收。

Human 不需要自己承担 Owner 的日常协调工作。

---

## 3. Human 什么时候可以自己做 Owner

HyAgent 不强制所有 Goal 都由自动化负责人承担。

以下情况可以由 Human / 工程师作为 Owner：

- 组织明确要求某类 Goal 必须人工负责；
- 高风险项目处于试运行阶段；
- 当前 HyAgent 领域能力不足；
- Goal 极小，Human 自己负责反而更简单；
- 技术负责人希望保持直接设计控制；
- 作为 HyAgent 能力验证或对照实验。

即使 Human 是 Owner，HyAgent 仍应提供需求整理、Project Facts、Task Contract、Evidence、Review 和 Delivery 支持，而不是退化成普通 Issue 工具。

---

## 4. 负责人能力包含什么

### 4.1 事实刷新

高影响判断前读取当前有效的 Project Facts、Accepted Design、Decision 和治理规则，不能只依赖聊天记忆。

### 4.2 需求理解

维护：

- 需求证据；
- 整体理解；
- 目标用户；
- 当前 / 目标工作方式；
- 场景；
- 规则；
- Scope；
- 验收；
- 假设 / 未知。

### 4.3 设计综合

把持续输入综合为当前 Design Baseline，并对其完整性、一致性和可追溯性负责。

### 4.4 领域能力组合

根据 Domain × Scenario × Project × Task 选择真正相关的：

- 领域知识；
- Skills；
- Patterns；
- Validation Recipes；
- Failure Signatures；
- 工具与执行能力。

负责人必须能解释为什么使用这些能力及其适用边界。

### 4.5 工程方案

明确：

- 如何实现当前设计；
- 复用什么；
- 新增什么；
- 风险在哪里；
- 怎样验证；
- 怎样保护兼容和现有场景。

### 4.6 Task Breakdown

把 Goal 拆成可执行、可验证、有边界的工程结果。

Task 不按文件数量机械拆，也不允许 Executor 自己从产品 Backlog 决定优先级。

### 4.7 执行组织

负责人根据当前任务需要选择执行者，并持续处理：

- 依赖；
- 阻塞；
- Scope Drift；
- 普通失败；
- REWORK；
- Executor 能力不足；
- 任务组合。

### 4.8 Review

独立检查真实 Change、Validation、Evidence、兼容和完整用户场景。

Machine PASS 不能替代负责人 Review。

### 4.9 Delivery 综合

把多个工程结果整理成 Human 能够直接体验和验收的 Delivery。

### 4.10 Experience 提议

识别本次工作是否产生可复用的 Skill / Pattern / Validation Recipe / Failure Signature / Experience Candidate，但无权因为一次成功自动晋升为 Accepted。

---

## 5. 负责人必须避免什么

### 5.1 不得把不确定都丢给 Human

负责人先利用项目事实、领域知识、既有规则和验证解决普通不确定。

### 5.2 不得把 Human 原话直接转发给 Executor

先完成理解、设计和 Task Contract。

### 5.3 不得用聊天记忆代替 current facts

尤其是 Authority、Accepted/Candidate、Project 状态和已有 Decision。

### 5.4 不得因为模型擅长某个技术就改变产品方向

技术服务于业务设计。

### 5.5 不得把 Executor 自报当完成

必须有 Evidence 和独立 Review。

### 5.6 不得保护旧设计

Human 新输入或真实 Evidence 证明旧设计错误时，负责人应 supersede / 重写，而不是为了“保持连续”继续补丁。

---

## 6. 负责人连续性

HyAgent 负责人不是某一次模型会话。

即使具体 Agent、模型、Session 或人员发生变化，Owner responsibility 仍要连续。

接管负责人必须能恢复：

- 原始 Human Intent；
- 当前整体理解；
- 当前 Design Baseline；
- 关键 Decision；
- 当前工程方案；
- Task / Execution / Review；
- 风险与未知；
- 当前 Delivery 状态；
- Human Acceptance 期望。

这意味着“负责人能力”是一种项目级持续能力，而不是某个聊天窗口的人格。

---

## 7. Authority 与 Capability

HyAgent 负责人能力强，不等于天然拥有所有 Authority。

例如：

- 可以形成产品方案，但某类架构变更需要 Human Decision；
- 可以组织源码修改，但生产部署需要额外授权；
- 可以形成 REWORK，但不能替 Human 做最终产品验收；
- 可以推荐 Experience Promotion，但正式晋升受治理规则约束。

Authority 来自当前项目和 Goal 的授权事实，不来自 Agent 名称、模型强弱或运行位置。

---

## 8. 负责人状态对 Human 的呈现

Human 不需要看到负责人所有内部执行细节，但应能随时知道：

- HyAgent 当前怎样理解我的需求；
- 当前设计基线是什么；
- 正在做哪些关键工作；
- 有没有偏离原目标；
- 现在是否真的需要我决定；
- 什么时候可以看结果；
- 为什么负责人认为结果已经可以交给我验收。

这比展示“Agent 正在思考 / 调用工具 / token 使用量”更有产品价值。

---

## 9. 负责人能力失效时的处理

如果当前 HyAgent 负责人出现以下情况：

- 无法理解关键领域；
- 多轮 REWORK 仍无法收敛；
- Project Facts 明显不足；
- 需要当前不存在的能力；
- 高影响判断存在真正歧义；

系统应明确：

- 缺失的能力或事实是什么；
- 哪些工作仍然可以继续；
- 是否需要切换/升级负责人；
- 是否需要 Human Decision；
- 是否需要专业 Human Owner 接管。

不能简单用“模型置信度低”作为 Human 中断理由。

---

## 10. 产品验收标准

HyAgent 负责人能力至少要通过以下真实验证：

1. Human 只描述一个 Feature 目标，负责人能形成系统化设计而非直接拆代码 Task；
2. Human 连续补充需求，负责人能维护一套当前有效 Design Baseline；
3. 普通 Executor 失败和 REWORK 不打断 Human；
4. 负责人切换会话/模型后可以从项目事实继续；
5. 一个多 Task Goal 最后由负责人组合审查，不把整合工作交回 Human；
6. Human Reject 后，负责人能判断是需求、设计、实现、Scope 还是新需求，再决定后续动作；
7. HyAgent 自身、Huayan、HyRemoteView 三个案例都能由这一负责人能力解释。
