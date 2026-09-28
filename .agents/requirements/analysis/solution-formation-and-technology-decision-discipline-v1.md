# HyAgent Requirements Analysis — 方案形成与技术决策纪律 V1

> 类型：Owner Requirements Analysis  
> Source Evidence：`../evidence/HRE-20260928-009-user-solution-design-must-not-prematurely-fix-technology.md`  
> 状态：ACTIVE ANALYSIS

---

## 1. Human 意图

Human 明确要求：HyAgent 将来服务用户的软件开发工作，不能在需求尚未理解、架构尚未判断、用户意见尚未充分吸收时直接给出或锁定技术选型。

这不是某个技术栈偏好的纠正，而是 HyAgent 软件工程交付方法的上位要求。

---

## 2. 核心分析结论

HyAgent 必须区分：

`需求理解 → 产品/系统影响判断 → 架构责任与约束 → 技术候选与评价标准 → 用户意见与取舍 → 解决方案 → 实现`

不得退化为：

`用户提出需求 → Agent 熟悉某技术 → 直接实现`

技术选型必须能够回答：

1. 解决的需求和质量目标是什么；
2. 哪些产品/架构约束不可破坏；
3. 有哪些现实候选；
4. 行业主流方案和成熟生态是什么；
5. 评价维度和权重是什么；
6. 用户已有技术栈、团队能力、运维环境、许可/成本、组织规范有什么影响；
7. 用户对关键取舍有什么意见；
8. 推荐方案为什么优于其他方案；
9. 哪些假设仍需 PoC/验证；
10. 失败后的 REWORK 路径是什么。

---

## 3. “多听多问”不是无限提问

Human 要求参考用户意见、多听多问，不等于把分析责任重新推给用户。

HyAgent 应：

- 先从已有 Requirement Evidence、Workspace facts、代码、文档、运行环境中自行恢复上下文；
- 主动识别真正会改变方案的未知项；
- 对可合理推导且低风险的问题给出假设并主动展示；
- 只对产品边界、架构取舍、成本/风险、组织偏好、不可逆技术承诺等高价值问题向用户提问；
- 提问时给出上下文、选项、影响和建议，不要求用户自己完成技术方案设计。

因此原则是：

> **充分理解用户，而不是频繁询问用户。**

---

## 4. 方案形成需要按影响分级

不是所有工程变化都需要完整 Requirements → Architecture → Technology Gate。

### L0 — 局部确定性实现

示例：明确 Bug、局部样式修复、已有模式下的小改动。

要求：

- 目标和边界明确；
- 不改变产品语义和架构责任；
- 复用当前 Accepted 技术基线；
- 直接形成 bounded Work，但仍需 Evidence / Review / Acceptance。

### L1 — 方案级变化

示例：新增较完整功能、引入新的外部依赖、改变模块内部设计、增加新的集成。

要求：

- Requirement impact；
- 方案候选；
- 技术依据；
- 与已有架构兼容性；
- 用户关键偏好/约束确认；
- 必要 PoC。

### L2 — 架构级变化

示例：新子系统、数据边界变化、运行平面变化、跨模块责任重分配、长期存储/同步/安全机制改变。

要求：

`Requirement → Architecture Impact → Candidate Architecture → Technology Benchmark → Human Authority → Detailed Design → Implementation`

### L3 — 产品/平台级变化

示例：产品定位、核心对象、关键用户流程、团队/企业模式、重大安全/合规/商业边界变化。

必须回到 Product Requirement / Product Design 层，不允许用技术实现自行吸收。

---

## 5. 技术选型应同时包含四类依据

### A. Product / Requirement Fit

是否真正满足用户目标、场景、验收和非功能要求。

### B. Architecture Fit

是否服从已接受的责任边界、数据/Authority/Execution/Trust 边界。

### C. Ecosystem / Industry Fit

主流方案、开放标准、官方 SDK、成熟框架、社区、长期维护、互操作与退出成本。

### D. User / Organization Fit

用户已有栈、团队技能、部署环境、成本、许可证、合规、供应链、运维习惯、企业规范和长期偏好。

技术决策不能只优化任意一个维度。

---

## 6. 用户意见在技术选型中的 Authority

用户不需要掌握每个实现细节，但用户可能拥有对以下事项的真实 Authority：

- 已有技术资产必须复用/不能使用；
- 团队能力和招聘/维护现实；
- 本地/云/私有化约束；
- 成本预算；
- 商业许可证接受度；
- 供应商风险；
- 长期技术战略；
- 性能/部署/设备环境；
- 数据和安全要求。

HyAgent 应把这些转化为 Selection Constraints，而不是“听完用户意见后照做”或“技术上觉得更先进就忽略”。

---

## 7. 对 HyAgent 产品基线的影响

本 Evidence 建议形成新的正式产品要求：

> **HyAgent 必须根据工程变化影响等级选择适当的方案形成深度；对非局部确定性工作，技术方案必须建立在已理解的 Requirement、必要的 Architecture Analysis、明确的 Selection Criteria、主流生态 Benchmark 与用户/组织约束之上。HyAgent 不得因为模型/Agent 熟悉某技术而提前锁定技术选型。**

该要求是现有 `Requirement-first / Architecture-before-Technology / Human Authority / Capability Trust` 的增强，不推翻已通过 Product/Architecture 主干，但需要在下一次 Product Baseline evolution 中正式纳入并建立 traceability。

---

## 8. 建议的 HyAgent 工作原则

> **先把问题理解对，再把系统边界设计对，最后才讨论用什么实现。**

> **技术选型不是模型的偏好，而是有需求、有依据、有标准、有比较、有用户约束、有验证的工程决策。**
