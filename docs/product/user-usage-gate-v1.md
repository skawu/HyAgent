# HyAgent 用户态 Usage Gate V1

> 状态：ACTIVE / P0  
> 目的：在内部技术架构进入 Human Gate 前，先验证 HyAgent 作为产品是否已经回答清楚“用户怎么用”。

## 1. Gate 原则

本 Gate 不检查内部服务、数据库或 Agent Runtime。

只检查：

- 用户打开产品后是否知道从哪里开始；
- 用户是否能用业务语言创建 Goal；
- 用户是否能看到 HyAgent 当前理解和 Design Baseline；
- 用户是否能不管理底层 Task 而持续知道 Goal 进展；
- Decision 是否只在真正必要时打断 Human；
- Human 是否最终面对完整 Delivery 而不是 Task 集合；
- 工程师是否仍能下钻真实 Work / Execution / Evidence；
- Local / Team / Enterprise 是否保持同一用户心智；
- Chat 是否只是入口，而不是事实数据库。

当前：**REWORK / USER-STATE DESIGN ACTIVE**。

---

## 2. Entry Gate

### 目标

用户第一次打开 HyAgent，不面对一块空白聊天窗。

### 当前设计

Home 优先展示：

- 需要我决定；
- 等待我验收；
- 正在推进的 Goal；
- 最近交付；
- 项目风险。

并提供“提出新需求 / 新问题”入口。

### 状态

PASS CANDIDATE。

---

## 3. Project Onboarding Gate

### 目标

接入项目时，用户只提供不能可靠自动发现的高价值信息。

HyAgent 主动发现 Project Facts，并把高影响 Unknown 提给 Human。

### 当前状态

REWORK。

仍需后续细化：

- 第一次接入的页面状态；
- Candidate Project Facts 怎样让用户快速确认；
- source/security boundary 怎样用用户可理解方式设置；
- 项目接入完成后的摘要页。

这些属于 P0 使用体验，但不影响已经通过的产品定位。

---

## 4. Goal Creation Gate

### 目标

Human 可以直接表达真实需求，而不先写 PRD 或技术 Task。

### 当前设计

Goal Workspace 首先显示：

- 原始表达；
- 当前理解；
- Target User；
- Current / Desired State；
- 用户场景；
- Scope / Non-goals；
- Constraints；
- Human Acceptance；
- 高影响 Unknown。

### 状态

PASS CANDIDATE。

---

## 5. Design Visibility Gate

### 目标

Human 可以随时知道负责人现在“把我的需求理解成了什么”。

### 当前设计

固定对照：

`原始需求 / 当前理解 / Current Design Baseline / 当前交付状态`

### 状态

PASS CANDIDATE。

---

## 6. Human Intervention Gate

### 目标

Human 不成为 continue button。

### 当前设计

只有真正的产品范围、架构、安全、高风险不可逆、Acceptance 冲突等进入 Decision Center。

普通 retry、build failure、test failure、局部 REWORK 不打断 Human。

### 状态

PASS CANDIDATE。

---

## 7. Progress Gate

### 目标

Human 不看 Task 也能知道是否接近做成。

### 当前设计

默认按完整用户场景展示进展；Task / Execution 仅作为下钻。

### 状态

PASS CANDIDATE。

---

## 8. Engineering Drill-down Gate

### 目标

产品不是黑盒。

### 当前设计

专业用户可以：

`Goal → Work → Action → Execution → Change / Validation / Observation / Evidence → Review`

### 状态

PASS CANDIDATE。

---

## 9. Delivery & Acceptance Gate

### 目标

Human 最后看真实产品结果，而不是工程状态集合。

### 当前设计

Delivery 顺序：

1. 真实可体验结果；
2. Goal / Design 对照；
3. 完成用户场景；
4. 工程摘要；
5. 已知限制 / 风险；
6. Accept / Reject / Scope Change / Postpone。

### 状态

PASS CANDIDATE。

---

## 10. Environment Consistency Gate

### 目标

Local、Team、Enterprise 不是三套产品。

### 当前设计

三者保持相同用户对象：

- Project；
- Goal；
- Design；
- Decision；
- Delivery；
- Acceptance。

差异只在共享、执行、权限、安全和规模。

### 状态

PASS CANDIDATE。

---

## 11. Chat Boundary Gate

### 目标

Chat 易用，但不吞掉正式工程结构。

### 当前设计

Chat 用于：

- 需求输入；
- 背景补充；
- 解释方案；
- 追问 Decision / Evidence。

正式 Goal / Design / Decision / Evidence / Acceptance 进入 Workspace 和项目事实。

### 状态

PASS CANDIDATE。

---

## 12. Slice 0 Usage Gate

Slice 0 必须真实证明一次：

`进入项目 → 提 Goal → 看理解 → 看 Design → 系统持续推进 → 普通 REWORK 不打断 Human → Human Decision（若有）→ Delivery → 真实验收`

并至少覆盖：

- 一个 Feature；
- 一个 Bug/诊断；
- 一个 Local execution environment；
- 一次 Owner/Model/Session 切换；
- 一次 Reject 或 REWORK。

### 当前状态

CANDIDATE，待后续交互原型/实现验证。

---

## 13. 当前综合结论

当前用户态总体模型已经形成，但 **Project Onboarding 仍是 P0 产品使用缺口**。

因此：

- 产品定位：PASS；
- 用户态产品架构：PASS CANDIDATE；
- Project Onboarding：REWORK；
- 内部 Architecture Gate：暂缓；
- 技术选型：HOLD。

下一步先完成 Project Onboarding 的用户态设计和典型用户 Journey，再重新判断 Usage Gate。
