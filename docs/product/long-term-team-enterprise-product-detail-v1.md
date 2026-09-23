# HyAgent Team / Enterprise 长期产品细化 V1

> 状态：**CANDIDATE PRODUCT DETAIL**  
> 上游：`hyagent-product-design-v3.md`  
> 来源：`long-term-product-reference-cases-v1.md` 中 PD-LT-001～003  
> 目的：补齐 Team / Enterprise 长期产品设计，但不进入内部技术架构。

---

## 1. Shared / Local / Private Fact 可见性

Team/Enterprise 场景不能把“共享”理解成把所有项目内容上传中央服务。

HyAgent 长期需要在用户态明确四类可见性：

### Project Shared

团队正式共享的产品/工程事实，例如：

- Goal；
- Accepted Design；
- Decision；
- Review；
- Delivery；
- team-visible Evidence metadata；
- project rules / accepted ADR。

### Local Project Fact

属于同一 Project，但只存在某个工程环境，例如：

- local workspace path；
- local build cache；
- local device connection；
- local-only source state；
- private credential reference。

Local Fact 可以贡献 Observation/Evidence，但不能被其他机器假装成自己本地可用资源。

### Private Fact

只对特定 Principal/Role 可见，例如：

- personal draft；
- private investigation note；
- sensitive credential metadata；
- restricted security observation。

Private Fact 不能静默进入共享 Design/Decision。

### External-owned Fact

由外部系统拥有，例如：

- provider commit/PR；
- CI run；
- deployment state；
- external identity permission。

HyAgent 显示 Binding、freshness 和 provenance，不伪装成自己原生事实。

### 用户体验要求

用户需要能看到：

- 事实当前可见范围；
- 为什么别人看不到；
- 是否允许提升为 Project Shared；
- 提升后影响哪些 Goal/Design；
- 是否受 Project/Organization Policy 限制。

默认界面不显示底层 ACL 表，但必须对高影响 visibility change 给出清楚解释。

---

## 2. Organization / Project 层级

长期产品不预设所有企业组织结构相同。

目标产品只稳定以下责任：

`Organization → Organizational Unit (optional/repeatable) → Project → Program/Goal`

其中 Organizational Unit 可以表示：

- department；
- product line；
- business unit；
- lab；
- team；
- region。

产品不把“部门”写死成唯一层级。

### Organization 层主要拥有

- identity federation；
- default policy；
- provider allowlist；
- model/data policy；
- shared/private capability；
- audit/retention；
- executor pool policy；
- organization templates。

### Project 层主要拥有

- project-specific facts；
- local/remote engineering topology；
- project policy tightening；
- goals/design/decision/delivery；
- enabled capability versions。

### Goal/Work 层

只在合法范围内进一步收紧，不允许静默放宽上层禁止项。

---

## 3. Policy UX

Policy 不应该只在管理员后台出现，也不能把普通用户淹没。

当 Policy 不影响当前工作时，用户无需持续看到。

当 Policy 阻止或改变当前动作时，产品必须解释：

1. 什么动作被限制；
2. 哪条 Organization / Project Policy 生效；
3. 为什么该 Policy 适用于当前 Goal/Target；
4. 是否存在合法替代路径；
5. 是否允许请求更高 Authority；
6. 谁可以做该 Decision/Approval。

例：

> 当前 Project 禁止源码发送至 external model。HyAgent 将改用 Local Model / local tool path；如果没有满足要求的本地能力，则只阻塞依赖源码理解的 Work，而不是整个 Goal。

Policy UX 的目标是**可解释的治理**，不是多一个报错弹窗。

---

## 4. Compliance Extension

Compliance 不进入所有普通 Goal 主路径。

长期产品采用 Extension Boundary：

- Organization 可启用某个 Compliance Profile；
- Compliance Profile 声明适用 Project / Work / Target；
- 当某项 Work 触发要求时，生成额外 Validation / Evidence / Approval obligation；
- Review/Delivery 可以显示 compliance readiness；
- Compliance 不修改 Goal / Evidence / Acceptance 的核心语义。

可能包括：

- safety/security review；
- release approval；
- regulated device operation；
- coding standard；
- traceability/retention；
- certification evidence。

### Human-facing 原则

只有真正触发 requirement 时才显示：

> 当前 Goal 为什么需要额外 Approval / Evidence，以及怎样满足。

不能让所有用户先学习一套 Compliance Workflow 才能使用 HyAgent。

---

## 5. Team Collaboration 日常体验

团队成员进入 Desktop 后仍然围绕 Project / Goal 工作。

新增协作体验：

- 我负责的 Goal / Work；
- waiting for my Review；
- waiting for my Decision；
- shared Design changes；
- handoff；
- project-level risks；
- local facts unavailable on this machine；
- remote executor status；
- shared Delivery readiness。

Human 不需要在“聊天频道”中寻找项目状态。

---

## 6. Product Detail Review

Reference Case 的三项 Detail Gap 已形成 Candidate 产品行为：

- PD-LT-001 Shared/Local/Private Fact：已细化；
- PD-LT-002 Organization hierarchy / Policy UX：已细化；
- PD-LT-003 Compliance Extension UX：已细化。

这些仍是 Candidate，待长期 Product Human Gate 一并确认；当前不需要单独 Human Decision。
