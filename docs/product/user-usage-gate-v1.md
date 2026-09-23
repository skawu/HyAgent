# HyAgent 用户态 Usage Gate V1

> 状态：**PASS CANDIDATE / READY FOR HUMAN USAGE REVIEW**  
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

当前综合结论：**PASS CANDIDATE**。

---

## 2. Entry Gate — PASS CANDIDATE

用户第一次打开 HyAgent，不面对一块空白聊天窗。

Home 优先展示：

- 需要我决定；
- 等待我验收；
- 正在推进的 Goal；
- 最近交付；
- 项目风险；
- “提出新需求 / 新问题”入口。

默认不展示全量 Task、Worker、日志和聊天历史。

---

## 3. Project Onboarding Gate — PASS CANDIDATE

Project Onboarding 已补充完整用户路径：

- 打开本地项目；
- 连接代码托管；
- 加入团队已有 Project；
- 从已有文档/资料创建。

产品原则：

> **自动发现优先，Human 只确认高影响未知项；渐进理解优先，不要求一次把项目配置完整。**

已明确：

- 自动发现哪些 Product / Repo / Build / Test / Device / Governance facts；
- 如何展示“已发现 / 需要确认 / 以后再补”；
- source/security boundary 怎样用用户语言设置；
- 专业能力怎样自动建议；
- 接入完成后直接进入 Project Workspace；
- Provider/Device 部分不可用时允许部分接入。

专项设计：`project-onboarding-user-experience.md`。

---

## 4. Goal Creation Gate — PASS CANDIDATE

Human 可以直接表达真实需求，而不先写 PRD 或技术 Task。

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

系统先形成 Requirement Evidence 和 Design Baseline，再进入工程执行。

---

## 5. Design Visibility Gate — PASS CANDIDATE

Human 可以随时知道负责人现在“把我的需求理解成了什么”。

固定对照：

`原始需求 / 当前理解 / Current Design Baseline / 当前交付状态`

Human 发现偏差时可以直接补充或纠正，不需要等到最终交付才发现方向错误。

---

## 6. Human Intervention Gate — PASS CANDIDATE

Human 不成为 continue button。

只有真正的：

- 产品范围；
- 架构取舍；
- 安全；
- 高风险不可逆动作；
- Acceptance 冲突；
- 无法恢复的关键业务事实；

进入 Decision Center。

普通 retry、build failure、test failure、局部 REWORK 不打断 Human。

---

## 7. Progress Gate — PASS CANDIDATE

Human 不看 Task 也能知道是否接近做成。

默认按完整用户场景展示进展，例如：

- 已完成；
- 验证中；
- REWORK；
- 阻塞；
- 等待 Decision。

Task / Execution 作为工程下钻，不作为默认产品进度语言。

---

## 8. Engineering Drill-down Gate — PASS CANDIDATE

产品不是黑盒。

专业用户可以：

`Goal → Work → Action → Execution → Change / Validation / Observation / Evidence → Review`

满足技术负责人、一线工程师、诊断人员和平台管理员的追溯要求。

原则：

> **复杂度默认折叠，真实性不能隐藏。**

---

## 9. Delivery & Acceptance Gate — PASS CANDIDATE

Human 最后先看真实产品结果，而不是工程状态集合。

Delivery 顺序：

1. 真实可体验结果；
2. Goal / Design 对照；
3. 完成用户场景；
4. 工程摘要；
5. 已知限制 / 风险；
6. Accept / Reject / Scope Change / Postpone。

Reject 后由负责人重新判断需求、设计、实现、Scope 或 Acceptance 问题，不把 Human 原话直接转给 Executor。

---

## 10. Environment Consistency Gate — PASS CANDIDATE

Local、Team、Enterprise 不是三套产品。

三者保持相同用户对象：

- Project；
- Goal；
- Design；
- Decision；
- Delivery；
- Acceptance。

差异只在共享方式、执行位置、权限、安全和规模。

---

## 11. Role Journey Gate — PASS CANDIDATE

已经分别回放：

- 产品/项目负责人；
- 技术/架构负责人；
- 一线开发工程师；
- 调试/现场工程师；
- Domain/Skill 维护者；
- 平台管理员；
- Human Owner。

同一个产品模型可以覆盖不同 Persona，不需要为每个角色复制一套系统。

专项设计：`role-based-user-journeys.md`。

---

## 12. Workspace Page Gate — PASS CANDIDATE

V1 用户态已经具体到页面蓝图。

核心工作面：

1. Home；
2. Project Onboarding；
3. Project Workspace；
4. Goal Workspace；
5. Decision Center；
6. Delivery & Acceptance；
7. Engineering Drill-down。

辅助：Professional Capability、Administration。

Slice 0 可以进一步合并为 4 个主要页面，但用户心智保持稳定。

专项设计：`workspace-page-blueprint-v1.md`。

---

## 13. Chat Boundary Gate — PASS CANDIDATE

Chat 用于：

- 需求输入；
- 背景补充；
- 解释方案；
- 追问 Decision / Evidence；
- 临时探索。

正式 Goal / Design / Decision / Evidence / Acceptance 进入 Workspace 和项目事实。

核心结论：

> **Chat 是入口和交互层，Workspace 才是工程产品。**

---

## 14. Slice 0 Usage Gate — PASS CANDIDATE / IMPLEMENTATION PROOF REQUIRED

Slice 0 产品必须真实跑通：

`进入项目 → 提 Goal → 看理解 → 看 Design → 系统持续推进 → 普通 REWORK 不打断 Human → Human Decision（若有）→ Delivery → 真实验收`

至少覆盖：

- 一个 Feature；
- 一个 Bug/诊断；
- 一个 Local execution environment；
- 一次 Owner/Model/Session 切换；
- 一次 Reject 或 REWORK。

当前设计层已经具备完整路径，真正 Usable 仍需要后续交互原型和实现证明。

---

## 15. 当前综合结论

用户态产品形态已经从抽象原则收敛为：

> **HyAgent 是一个以 Project 为长期环境、以 Goal 为工作中心的智能软件工程 Workspace。Human 默认说目标、看理解、做关键决定、验收完整结果；负责人和执行者的复杂工程过程在背后持续运转，并且所有关键事实都可按需下钻。**

当前状态：

- 产品定位：PASS；
- 用户态使用环境：PASS CANDIDATE；
- Project Onboarding：PASS CANDIDATE；
- 用户态产品架构：PASS CANDIDATE；
- 角色 Journey：PASS CANDIDATE；
- 页面蓝图：PASS CANDIDATE；
- Slice 0 真实可用性：后续实现证明；
- 内部 Architecture Gate：**可以恢复，但必须先让 Human 审查当前用户态方向**；
- 技术选型：HOLD。

本 Gate 的 Human Review 只需要判断：

> **这是不是你希望 HyAgent 用户真正看到和使用的产品？**
