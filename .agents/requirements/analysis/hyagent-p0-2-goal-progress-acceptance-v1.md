# HyAgent P0-2 Goal / Progress / Acceptance V1

> 类型：Requirements Analysis / P0-2 Goal、产品进度与验收
>
> 状态：CURRENT ANALYSIS BASELINE
>
> 前置：一级产品模型、二级需求分解、P0-1 Human-facing 产品工作区
>
> 范围：定义 Human-facing Goal 生命周期、产品兑现进度、需求对齐、可交付与验收语义；不定义内部任务状态机、调度算法、CI 实现或数据库 Schema。

---

## 1. 核心问题

HyAgent 必须避免三类假进度：

1. Agent 做了很多工作，但产品结果没有前进；
2. 工程实现已经完成，但尚未充分验证；
3. 测试 PASS，但实现实际上偏离 Human 当前需求。

因此 Goal、Progress、Acceptance 必须围绕“期望产品状态是否真正兑现”建立，而不是围绕 task / commit / PR / token / Agent 运行时长建立。

核心原则：

**Goal 描述产品要发生的阶段变化；Progress 描述距离期望产品状态还有多远；Acceptance 判断这个产品变化是否真的成立。**

---

## 2. Goal 的产品语义

Goal 不是任务集合，而是一个明确的产品状态变化。

建议统一表达为：

```text
当前产品状态 A
      ↓
Goal：希望发生的产品变化
      ↓
期望产品状态 B
```

例如：

- Feature：用户原来不能做 X → 可以稳定完成 X；
- Bug Fix：场景 Y 原来失败 → 在约定条件下不再失败；
- Refactor：用户可感知行为保持不变 → 工程内部达到预定改善；
- Migration：既有能力在新环境恢复并满足兼容边界；
- Release：目标能力形成可部署、可使用、可验证的正式交付物；
- Requirement / Product Design：模糊需求 → Human 可理解、可判断、可继续开发的产品基线。

因此每个 Goal 至少应拥有：

- 为什么做；
- 希望产品从什么状态变成什么状态；
- 受影响产品能力；
- 必须保持不变的关键能力 / 边界；
- 重要约束；
- 产品完成判断；
- 是否存在必须 Human 显式验收的条件。

---

## 3. Human-facing Goal 生命周期

Human 不需要看到几十个内部工作状态，但必须理解 Goal 目前处于哪一种“产品责任状态”。

建议高层语义分为：

### 3.1 结果正在形成

Goal 已提出，但期望产品结果尚有实质性歧义，需要 HyAgent继续分析、研究或少量 Human 澄清。

注意：普通可推导细节不应阻塞，只有会改变产品目标、范围、关键行为或验收结果的歧义才需要 Human。

### 3.2 持续交付中

期望结果已经足够清楚，HyAgent 正在内部组织负责人 / 执行者持续交付。

这是大多数时间应呈现的状态。Human 不需要因 Agent 完成、Review、重试、重新拆解而手动推进。

### 3.3 需要 Human

仅当发生真正的 Human Authority 事项时进入，例如：

- 产品范围取舍；
- 相互冲突的有效需求；
- 高风险 / 不可逆选择；
- 安全 / 合规；
- 会改变验收结果的关键歧义；
- 必须 Human 产品验收。

“需要 Human”必须说明：问题是什么、影响什么、选项是什么、HyAgent 推荐什么以及为什么。

### 3.4 已达到可交付

工程实现和工程验收已经满足当前 Goal 的交付条件，HyAgent 可以向 Human 呈现产品结果。

这不自动等于 Goal 完成。

### 3.5 REWORK

当工程 Review、Validation 或 Human 产品判断发现结果不成立时，Goal 回到交付链继续推进。

REWORK 不是失败终态，而是正常的交付闭环状态。

### 3.6 Goal 完成

只有当该 Goal 的产品结果已经满足相应 Acceptance 规则后，才进入完成。

Goal 完成后，其产品变化应进入新的当前产品基线，而不是只把 Issue / Task 标记 closed。

### 3.7 真实 Blocked

若缺失外部依赖、权限、设备、必须的 Human Decision 或其他当前无法由 HyAgent解决的条件，可标记真实 Blocked。

内部 Agent 失败、模型超时、普通工具错误不应轻易升级为 Goal Blocked；HyAgent 应先通过重试、换 Agent、换模型、重新拆解等方式自我消化。

---

## 4. Progress 必须是多维的，不用一个假百分比掩盖差异

HyAgent 至少维护三个对 Human 有意义的进度维度。

### 4.1 产品兑现进度

回答：**用户想要的产品结果已经兑现了多少？**

它应围绕 Goal 的产品结果 / 产品能力表达，例如：

- 尚未兑现；
- 部分兑现；
- 已实现待验证；
- 已验证；
- 可交付待 Human 验收；
- 已接受。

不要求必须计算一个 0–100 的数字。

如果显示总百分比，也必须能够解释它由哪些产品结果构成，不能直接来自 task 完成率。

### 4.2 工程实现进度

回答：**为了兑现这些产品结果，工程工作目前进行到哪里？**

可包含设计、实现、测试、构建、部署等工程阶段，但属于第二层信息。

工程进度很高而产品兑现进度低，应被视为需要解释的异常，而不是“95% 完成”。

### 4.3 需求对齐状态

回答：**当前正在做的东西还是 Human 想要的吗？**

至少需要区分语义：

- 当前对齐；
- 存在需要关注的偏差风险；
- 已检测到明确冲突；
- 有关键需求尚待确认。

对齐状态必须可解释，指出影响的产品能力、需求来源与当前工程变化。

---

## 5. 产品兑现进度应以“结果项”而不是任务项计算

一个 Goal 可以拆成若干 Human 可理解的产品结果项。

示例：

Goal：解决“摄像头运行 1–2 天后离线”问题。

产品结果项可能是：

1. 长时间运行期间摄像头保持在线；
2. 短时网络异常后能够恢复；
3. StreamUI 状态与真实流状态保持一致；
4. 修复不破坏原有实时播放能力；
5. 达到约定持续运行验证时间。

工程 task 可以很多，但 Product Progress 应围绕这五个结果项判断。

因此：

**Product Progress Unit = Product Outcome / Capability Change，而不是 Engineering Task。**

---

## 6. Scope 变化必须与 Progress 分开

AI 开发过程中 Human 可能持续补充新需求。如果把 Scope 增加直接计入同一个百分比，会出现：

- 昨天 80%；
- 今天增加合理新需求后变成 55%；
- Human 感觉项目“倒退”。

HyAgent 应分开表达：

```text
原 Goal 兑现情况
+
新增 / 修改 Scope
+
新增 Scope 对完成条件的影响
```

Human 应能明确知道：

“原本承诺的能力完成到哪里”和“后来我们又决定增加什么”。

Scope 变化本身也属于产品变化，应有来源和 Authority。

---

## 7. Progress 必须能够识别几类异常

### 7.1 Task 假进度

大量 Task Closed，但关键产品结果仍未兑现。

### 7.2 Code 假进度

实现代码已经存在，但没有证据证明用户场景成立。

### 7.3 Validation 假进度

测试全部 PASS，但测试并没有覆盖 Human 真正关心的结果。

### 7.4 Scope Drift

工程团队为了实现方便，逐渐改变了已确认产品行为。

### 7.5 Completion Illusion

Agent / Owner 宣称完成，但仍存在：

- 未满足产品结果；
- 未解决关键约束；
- 未完成必要 Validation；
- 仍有未处理的需求冲突；
- 需要 Human 显式验收但尚未验收。

HyAgent 应主动暴露这些异常，而不是用绿色进度条掩盖。

---

## 8. Engineering Acceptance 的责任

Engineering Acceptance 应由 HyAgent / Owner Delivery 体系承担，Human 不负责替 Agent 做专业工程 Review。

工程验收至少回答：

- 实现是否完成；
- 关键工程风险是否得到处理；
- Validation 是否覆盖当前 Goal 的产品结果；
- Evidence 是否足够；
- 是否存在未解释失败；
- 是否与当前有效需求 / 产品基线一致；
- 是否已经满足可交付条件。

工程验收通过后，Goal 进入“可交付”，而不是直接“完成”。

---

## 9. Delivery 面向 Human 的结果包

Human 接收到的 Delivery 不应主要是一份工程变更清单。

应至少回答：

1. 这个 Goal 原来要解决什么；
2. 产品原来是什么状态；
3. 现在产品变成什么状态；
4. 哪些产品能力发生变化；
5. 哪些要求明确保持不变；
6. 为什么 HyAgent认为结果已成立；
7. 关键 Evidence 是什么；
8. 有哪些已知限制 / 风险；
9. Human 应怎样实际体验 / 判断；
10. 当前需要显式验收还是可按无异议规则接受。

工程实现细节可从 Delivery 下钻查看。

---

## 10. Human Product Acceptance 的分级

不是每个小 Goal 都强制 Human 点击“验收通过”。

### 10.1 可按展示后无异议接受

适用于：

- 低风险；
- 不改变核心产品边界；
- 符合既有产品基线；
- 产品结果容易理解；
- 不涉及高风险 / 不可逆 / 安全 / 合规；
- 已真实展示给具有相应 Authority 的 Human。

Human 查看后继续且无异议，可作为当前产品事实继续演进。

### 10.2 必须显式 Human Acceptance / Decision

至少包括：

- 核心产品范围改变；
- 重要用户行为改变；
- 重大版本 / 正式发布；
- 高风险或不可逆变化；
- 安全 / 合规；
- 关键业务取舍；
- 相互冲突需求的最终选择；
- 事先约定必须显式验收的 Goal。

### 10.3 Human Reject / Correction

Human 若认为结果不是自己想要的，应进入 REWORK，并保留本次 Delivery 与 Human 反馈作为新的 Evidence。

不能因为 Engineering Acceptance 已 PASS 就阻止产品 REWORK。

---

## 11. 不同 Goal 类型的 Acceptance 核心不同

### Feature

核心：新增用户能力是否真实可用，关键场景是否成立。

### Bug Fix

核心：原问题是否可靠消失、相关场景是否稳定、原有能力是否保持。

### Refactor

核心：产品行为是否保持，预定工程改善是否真正实现。

### Migration / Upgrade

核心：既有能力在新环境是否恢复，兼容边界是否满足。

### Release / Deployment

核心：目标版本是否形成可使用交付物，并达到发布条件。

### Requirement / Product Design

核心：Human 是否已经能理解、判断和纠正当前产品模型，并足以进入下一产品阶段。

因此不能用统一的“代码提交 + 测试 PASS”模板判断所有 Goal。

---

## 12. Product Workspace 中 Goal / Progress / Acceptance 的组合

Human 在一个 Goal 上默认应看到：

```text
Goal：我们想把产品变成什么
│
├─ Product Outcomes：哪些结果必须成立
│
├─ Product Progress：哪些已兑现 / 待验证 / 待验收
│
├─ Alignment：当前有没有偏离需求
│
├─ Human Attention：什么真正需要我
│
├─ Delivery：已经形成什么产品结果
│
└─ Engineering Detail：按需展开内部实现和 Evidence
```

而不是默认看到：

```text
Task 31 / 48
Agent A running
Agent B done
PR #123
Test 427 / 430
```

这些可以作为 Engineering Detail 存在，但不能取代产品语义。

---

## 13. “完成”的严格语义

Goal 可以认定为完成，至少满足：

1. Goal 的当前产品结果定义明确；
2. 必须兑现的 Product Outcomes 均达到相应完成条件；
3. Engineering Acceptance 已通过；
4. 无未解决的产品语义冲突阻断完成；
5. 必要的 Validation Evidence 已存在；
6. 必须显式 Human Acceptance 的事项已经通过；或符合无异议规则的事项已真实展示并满足接受条件；
7. 已知限制 / 剩余风险已经明确，不存在被隐藏的 Goal Blocker；
8. Goal 的产品变化已经能够更新当前产品基线。

稳定原则：

**完成不是 Agent 停止工作，而是产品达到 Human 想要的状态。**

---

## 14. P0-2 当前开放项

以下属于后续 Product Design / 更细二级需求：

1. Human-facing Goal 状态最终命名和视觉表达；
2. Product Outcomes 如何自动生成、如何允许 Human 修正；
3. 产品兑现进度是否需要百分比，以及不同 Goal 类型如何汇总；
4. Alignment 的分级和解释方式；
5. Goal Scope Change 在 UI 中如何呈现；
6. Delivery Package 的交互方式；
7. 无异议 Acceptance 的“真实展示”在 Desktop / Team Web 下如何一致判断；
8. 多 Goal 并行时 Product Workspace 如何避免进度相互污染。

这些问题不阻塞当前产品方向。

---

## 15. P0-2 结论

Goal / Progress / Acceptance 可以收敛为：

**Goal 以产品状态变化为中心；Progress 以 Product Outcomes 为单位；Engineering Progress 与 Product Progress 分离；Alignment 持续校验是否仍走在正确方向；Engineering Acceptance 负责专业工程正确性；Human Product Acceptance 负责产品结果；完成只有在产品结果真正成立后才发生。**

P0-2 当前判断：**READY FOR DERIVATION INTO TARGET PRODUCT REQUIREMENTS / PRODUCT DESIGN INPUT。**
