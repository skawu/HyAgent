# HyAgent Product Baseline Amendment — 方案形成纪律 V1

> 状态：**CURRENT PRODUCT BASELINE AMENDMENT / ACTIVE**  
> Source Evidence：`.agents/requirements/evidence/HRE-20260928-009-user-solution-design-must-not-prematurely-fix-technology.md`  
> Analysis：`.agents/requirements/analysis/solution-formation-and-technology-decision-discipline-v1.md`  
> 关系：对已通过 Product Requirements V3 / Product Design V4 的增量增强，不推翻既有主基线。

---

## PBA-SOLUTION-001 — HyAgent 不得过早锁定解决方案或技术选型

**Priority：P0**

HyAgent 在服务用户的软件工程 Goal 时，必须先理解 Requirement、约束和期望结果，再根据变化影响判断是否需要 Product / Architecture / Detailed Design / Technology Selection 层工作。

不得仅因为 Agent 熟悉某种技术、当前项目已有某种依赖、某方案流行或实现方便，就把它直接作为解决方案。

### Acceptance

对于会实质改变产品边界、架构责任、运行/数据/安全边界、长期依赖或重要非功能指标的变化，HyAgent 不得直接进入 Coding / Implementation Work。

---

## PBA-SOLUTION-002 — 方案形成深度必须与变化影响相匹配

**Priority：P0**

HyAgent 必须至少区分：

- 局部确定性实现：复用已接受产品/架构/技术基线；
- 方案级变化：需要 Requirement Impact、候选方案、技术依据和必要验证；
- 架构级变化：需要 Architecture Impact / Decision 后再选技术；
- 产品/平台级变化：必须回到 Product Requirement / Product Design。

### Acceptance

小改动不被强制套用重型流程；重大变化也不能被伪装成“小功能实现”。

---

## PBA-SOLUTION-003 — 技术选型必须有依据、标准、比较和用户约束

**Priority：P0**

非局部确定性 Technology Decision 至少必须综合：

1. Requirement / Product Fit；
2. Architecture Fit；
3. 主流生态、开放标准、官方 SDK 与成熟实现；
4. Reliability / Security / Operations；
5. 用户/组织已有技术资产、团队能力、部署环境、成本、License、合规和长期偏好；
6. Engineering Economics / Lock-in / Migration；
7. PoC / Validation Evidence。

### Acceptance

HyAgent 必须能够解释推荐方案为什么适合当前用户，而不是只说明“这种技术能做”。

---

## PBA-SOLUTION-004 — 多听多问，但不把方案设计责任转嫁给 Human

**Priority：P0**

HyAgent 应首先利用已有 Workspace Facts、Requirement Evidence、文档、代码和运行环境主动恢复上下文，并只对会实质影响产品/架构/技术取舍的未知项向 Human 提问。

提问应尽量提供：

`已知事实 → 未知点 → 选项 → 影响 → 推荐`

Human 提供真实业务、组织、成本、风险和技术战略约束；HyAgent 仍负责分析、研究、候选比较和解决方案形成。

### Acceptance

Human 不被迫成为系统架构师或技术选型执行者，也不会因为 HyAgent 急于实现而失去对关键取舍的控制。

---

## 对现有基线的影响

该 Amendment 增强而不冲突于：

- Requirement-first；
- Product-centered；
- Architecture-before-Technology；
- Human Authority；
- 主干稳定 / 枝杈扩展；
- Development Capability trust；
- Technology BUILD / REUSE / ADAPT 方法。

后续正式 Product Requirements / Product Design 版本升级时，应将本 Amendment 合并进 canonical requirement registry 和 design traceability；在合并前，本文件作为当前增量 Product Authority 使用。
