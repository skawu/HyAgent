# HyAgent P1 能力增长与治理 V1

> 类型：Requirements Analysis / P1 Capability Growth & Governance
>
> 状态：CURRENT ANALYSIS BASELINE
>
> 范围：收敛开发能力可信等级、学习/经验、企业能力沉淀、模型资格与降级四个二级能力域；不定义插件协议、能力包文件格式、模型评分算法或企业服务端实现。

---

## 1. 统一问题

HyAgent 需要长期变得更强，但“变强”不能依赖以下错误方式：

- 宣称所有软件类型都支持；
- 把一次成功变成全局最佳实践；
- 把某个强模型的临时能力当成 HyAgent 永久能力；
- 把一个企业的规则污染到其他企业；
- 为了扩展而绕开 Requirement / Authority / Review / Validation / Acceptance 主干。

因此四个 P1 域统一遵守：

**能力增长必须有来源、有范围、有证据、有可信等级、有生命周期。**

---

## 2. P1-1 开发能力与可信等级

### 2.1 开发能力不是“支持某语言”

HyAgent 的开发能力应表达：

- 这种软件是什么；
- 如何识别和理解项目；
- 典型需求与产品行为如何映射；
- 使用哪些工具 / SDK / 环境；
- 如何构建、运行、部署；
- 如何验证；
- 如何判断工程完成与产品完成；
- 有哪些已知约束与经验。

因此“C++ 支持”不足以描述 Qt Desktop、RK3588 嵌入式控制、ROS2、IEC 61499 等不同工程范式。

### 2.2 用户必须知道当前能力可信边界

建议 Human-facing 至少区分：

1. **HyAgent 已验证** — 官方在明确能力边界内完成过系统验证，可承担对应完整交付责任；
2. **企业 / 用户已验证** — 非官方内置，但已在该组织 / 用户范围内验证，可在其适用范围内承担交付；
3. **实验 / 适配中** — HyAgent 可以尝试工作，但尚无足够证据形成稳定交付承诺；
4. **当前无法可靠支持** — 缺失关键工具、环境、验证能力、权限或受安全/合规限制。

稳定原则：

**可运行 != 已支持。**

### 2.3 未知软件类型的默认行为

HyAgent 不应因“未内置”立即拒绝，也不能假装无所不能。

默认过程应是：

```text
识别未知 / 未验证开发类型
→ 识别缺失能力与验证条件
→ 判断是否可以安全尝试形成能力
→ Human / 企业补充必要工具与规则
→ 真实项目实践
→ Validation
→ 形成局部可信能力
→ 后续逐步提升范围
```

只有确实无法形成可靠闭环时才明确拒绝承担交付。

### 2.4 能力必须挂接主干

自定义开发能力可以改变“怎么开发”，不能改变：

- Requirement Evidence；
- Product / Goal；
- Authority；
- ADS Review / REWORK；
- Evidence-based Validation；
- Engineering Acceptance / Human Acceptance；
- Traceability；
- 经验治理。

核心原则：

**主干定义机制，枝杈定义内容。**

---

## 3. P1-2 学习 / Experience

### 3.1 学习来源

HyAgent 可以从真实工程事件提炼经验：

- 成功；
- 失败；
- REWORK；
- Review；
- Validation；
- Human Correction；
- 重复发生的问题；
- 某种方法在多个相似 Goal 中持续有效。

### 3.2 Experience 不等于 Fact / Requirement / Policy

例如：

- “Human 要求个人模式离线”是产品 Requirement；
- “禁止源码上传公网”可能是企业 Policy；
- “ARM64 迁移先验证依赖可用性可减少返工”是 Experience。

Experience 可以影响“怎么做”，不能未经 Authority 改变“要做什么”。

### 3.3 Experience 的适用范围

Experience 不能默认全局化，至少应能够约束到：

- 当前 Workspace；
- 特定 Product；
- Team；
- 特定技术 / 场景 / Domain；
- Enterprise；
- 经充分验证后才可能成为更通用经验。

### 3.4 Experience 生命周期

产品语义上应支持：

```text
Observation / Failure / Success
→ Candidate Experience
→ Reuse + More Evidence
→ Accepted Experience
→ Promote / Keep Scoped
→ Deprecate / Reject / Supersede
```

反例必须能够降低经验可信度，旧经验不能永久正确。

### 3.5 Human-facing 经验透明性

当 Experience 实质影响某个重要工程选择时，Human / Owner 应能知道：

- 使用了什么经验；
- 为什么认为适用于当前场景；
- 来源于哪些已验证实践；
- 当前可信范围；
- 如果 Human 认为不适用，能够纠正。

不要求把每次内部经验调用都通知 Human。

稳定原则：

**HyAgent 要越做越有经验，而不是越做越自以为是。**

---

## 4. P1-3 企业能力沉淀

### 4.1 企业版的核心价值

企业版不是“更多账号 + 更多权限”。

企业使用 HyAgent 的长期价值应表现为：

**跨产品、跨团队的成功实践逐渐沉淀成该企业独有、可复用、可执行、可演进的软件工程能力。**

### 4.2 企业能力的候选类型

当前不固化最终 Schema，但产品语义上至少存在差异：

- Policy / 制度 — 必须遵守；
- Standard / 规范 — 企业标准做法；
- Method / 方法 — 推荐方法论；
- Experience / 经验 — 实践证明有效但有适用条件；
- Skill / Capability — HyAgent / Agent 可直接调用的执行能力；
- Domain Knowledge — 企业领域知识；
- Development Mode — 企业特定软件开发范式；
- Validation Recipe — 经验证的测试 / 验收方法。

这些资产 Authority 不同，不能都当成“知识条目”。

### 4.3 企业能力晋级

稳定路径：

```text
Workspace 实践
→ Team Candidate
→ Team 验证
→ Enterprise Candidate
→ 跨产品 / 跨团队验证
→ 相应 Authority 认可
→ Enterprise Capability
→ 在后续产品中复用
→ 持续获得正反 Evidence
```

单项目偶然成功不能自动晋级企业规则。

### 4.4 企业能力必须真正进入交付

企业资产如果只存在 Wiki 中没有意义。

HyAgent 在新 Product / Goal 中，应能够：

- 识别哪些企业能力适用；
- 自动应用必须遵守的 Policy / Standard；
- 优先推荐已验证 Experience / Method；
- 提供已认证 Skill / Development Capability；
- 在发生冲突时明确说明企业规则与产品需求的关系。

稳定原则：

**沉淀不是终点，再使用才产生价值。**

### 4.5 企业隔离

企业独有能力属于该企业范围，不能因为 HyAgent 学到了某家企业的做法就泄漏、泛化或应用到其他企业。

---

## 5. P1-4 模型资格与降级体验

### 5.1 模型是资源，不是产品本体

HyAgent 的核心能力由：

- Workspace Facts；
- ADS / 责任规则；
- 开发能力；
- Tool；
- Validation；
- Experience；
- Human Authority；
- 模型智能

共同构成。

模型可以替换，HyAgent 不应随着模型会话更换而失忆。

### 5.2 模型资格按角色和能力判断

不同角色对模型要求不同。

例如：

- Requirements / Owner 需要更强的综合推理、冲突识别和长期一致性；
- 局部 Executor 可能只需稳定执行狭窄任务；
- Review 需要独立检查能力；
- 某些工具型任务可以由较低成本模型完成。

因此模型支持不应只是一张厂商名单，而应形成角色能力资格。

### 5.3 Human-facing 模型支持等级

用户至少需要知道：

- 当前模型 / 组合是否满足 HyAgent 推荐能力；
- 某些能力是否处于降级模式；
- 哪些 Goal 因模型能力不足需要额外 Review / 更细拆分；
- 是否有某项产品能力当前无法可靠承担。

### 5.4 降级不应表现为静默质量下降

若模型能力不足，HyAgent 应优先：

- 缩小单次任务范围；
- 增强 Review；
- 增加 Validation；
- 更换更适合角色的模型；
- 降低承担的 Capability 可信等级；
- 必要时明确告诉 Human 当前无法可靠完成。

不能继续显示“一切正常”，但实际输出质量已经显著下降。

### 5.5 Goal 中途换模

切换模型不得丢失：

- 当前 Product Baseline；
- Requirement；
- Goal；
- Decision；
- Work / Review Context；
- Validation；
- Experience；
- Authority。

稳定原则：

**模型可替换，责任与事实不可丢失。**

---

## 6. 四类“可信度”不能混为一谈

HyAgent 未来需要避免一个重要认知错误：

“模型很强”不代表“开发能力已验证”；
“开发能力已验证”不代表“某条经验全局有效”；
“企业经验有效”不代表“它拥有 Policy Authority”。

至少要概念上区分：

1. **Model Capability Confidence** — 模型是否适合某角色；
2. **Development Capability Confidence** — 某开发模式是否被验证；
3. **Experience Confidence** — 某工程经验在什么条件下可信；
4. **Authority Level** — 某规则 / Decision 是否有权约束当前工作。

这四种维度共同决定 HyAgent 应该“怎么做”和“敢承诺到什么程度”。

---

## 7. 能力增长的统一路径

可以将 HyAgent 长期成长抽象为：

```text
真实 Product / Goal
       ↓
工程执行与 Validation
       ↓
产生 Evidence
       ↓
发现新的 Method / Experience / Capability
       ↓
限定适用范围
       ↓
再次复用与验证
       ↓
可信度提升
       ↓
Team / Enterprise 沉淀
       ↓
反向增强后续 Product / Goal
```

该循环不能越过 Human Requirement 与 Authority。

---

## 8. Human-facing 产品原则

用户不需要管理所有内部“学习对象”，但必须能够在关键时刻知道：

- HyAgent 当前为什么认为自己能完成这类开发；
- 哪些能力是官方验证、企业验证还是实验性的；
- 是否在使用某个企业制度 / 规范；
- 某条重要经验为何适用；
- 当前模型是否导致能力降级；
- 如果能力边界不足，HyAgent 是否会诚实说明而不是假装完成。

稳定原则：

**可信边界必须比“万能感”更重要。**

---

## 9. 当前开放项

后续 Product Design / 三级需求需要继续明确：

1. Development Capability 在 Human-facing UI 中怎样表达；
2. 用户如何自定义一个新的开发能力而不需要理解 HyAgent 内部架构；
3. 能力从 Experimental → Verified 的产品流程；
4. Experience 何时值得呈现给 Human；
5. Enterprise Capability 的分类、搜索、继承与冲突体验；
6. Policy / Standard / Experience / Skill 发生冲突时的优先级表达；
7. 模型资格在单机 / 团队 / 企业模式中的配置边界；
8. 模型升级 / 版本变化如何触发重新资格评估；
9. 官方 Capability 与企业定制 Capability 的兼容 / 覆盖体验。

以上均不需要现在进入技术架构。

---

## 10. P1 结论

HyAgent 能力增长体系可以收敛为：

**内置经过验证的开发能力作为可信起点；允许 Workspace / Team / Enterprise 持续形成新的开发能力和 Experience；能力、经验、企业资产和模型资格均具有明确来源、适用范围、证据和生命周期；扩展只能生长枝杈，不能破坏主干交付规则；当可信条件不足时必须降级或拒绝承担，而不能假装无所不能。**

P1 当前判断：**READY FOR DERIVATION INTO TARGET PRODUCT REQUIREMENTS / PRODUCT DESIGN INPUT。**
