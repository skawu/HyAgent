# HyAgent Project Onboarding 用户体验

> 状态：**SUPPORTING PRODUCT DETAIL / V3 DOWNSTREAM CANDIDATE**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Authority：本文不拥有独立修改 Target Product Requirement / Product Design 的 Authority；与主基线冲突时以主基线为准。  
> 目的：定义用户第一次把一个真实软件工程项目交给 HyAgent 时，怎样从“我有一个项目”进入“HyAgent 已形成足够可靠的 Project Understanding，可以开始真实 Goal”。

---

## 1. Onboarding 不是配置向导

Project Onboarding 的目标不是让 Human 手工填写仓库、模块、构建命令、测试命令、技术栈、设备地址和几十项策略。

目标是：

> **Human 只提供 HyAgent 无法可靠发现、无法从已有事实判断，或必须由 Human 授权的内容；其余由系统主动发现、形成 Candidate Project Facts，再让 Human 处理真正高影响的 Unknown / Conflict。**

Onboarding 是 Project Intelligence 的第一次建立，不是一次性表单。项目进入长期使用后，Facts 仍然会被发现、刷新、修正、失效和版本化。

---

## 2. Desktop-first 产品入口

长期正式入口是 **HyAgent Desktop**。

### 新建 / 接入 Project

用户可以从 Home 或 Projects 进入：

- 打开本地目录 / Workspace；
- 连接 GitHub / GitLab / enterprise source host；
- 加入团队已有 Project；
- 从已有文档/设计资料创建 Project；
- 从 Project Template / Profile 创建；
- 导入备份或迁移后的 Project Facts。

Desktop 可利用本地文件选择器、拖拽、凭证、Git、本地 Build/Test/Device 能力完成发现，不要求先进入 Web Portal。

Team / Enterprise 用户仍在 Desktop 中进入共享 Project；需要访问本地源码、设备、Toolchain 时，绑定当前机器的工程能力即可。

Web/Mobile Companion 若未来存在，只做轻量查看、通知、Decision/Approval 等，不成为 Project Onboarding 的能力上限。

---

## 3. 用户最少需要提供什么

系统优先让 Human 回答无法可靠推导的高影响问题：

- 这是什么产品/项目；
- 当前希望 HyAgent 帮助完成什么 Goal；
- 哪些数据不能离开本地；
- 哪个仓库/目录/版本是正式 source truth；
- 哪些设备或环境允许访问；
- 哪些高风险操作必须再次确认；
- 哪些已有设计/Decision 是正式 Accepted baseline。

能从项目事实可靠发现的内容，不要求 Human 重复填写。

如果某个 Unknown 暂时不影响当前 Goal，应允许以后再补，而不是阻断整个 Onboarding。

---

## 4. HyAgent 主动发现什么

Candidate Project Facts 长期至少覆盖：

- repository / module topology；
- product docs / PRD / ADR / design；
- technology stack；
- build entry；
- test / validation entry；
- CI；
- runtime / deployment；
- device；
- branch / version information；
- accepted project rules；
- security / source boundary；
- known failures / risks；
- provider bindings；
- available professional capabilities；
- existing Goals / Decisions / Deliveries（若是已有 HyAgent Project）。

每项发现都要保留来源、freshness 和可信状态，不能只给 Human 一个“AI 认为”。

---

## 5. Onboarding 的 Human-facing Operating View

用户看到的不是几十项配置，而是一个不断收敛的 Project Understanding：

```text
接入 Project：Huayan

来源
✓ 本地工作区：F:/workspace/huayan
✓ Git Provider：skawu/huayan
✓ 设计资料：docs/

已建立的 Project Facts
✓ 产品定位 / 当前正式文档
✓ Repository / Module
✓ 主要技术栈
✓ Build / Test 入口
✓ Runtime / Device 能力

需要你确认
! 哪个分支/版本是当前正式 source truth？
! 源码是否允许 external model 访问？

当前不可用，但不阻塞开始
○ 设备 B 离线
○ 企业发布环境未连接

可以以后再发现
○ 组织级 Release Policy
```

Human 要能看见：

- 系统正在理解什么；
- 哪些 Fact 已有可靠 Evidence；
- 哪些仍是 Candidate；
- 哪些发生 Conflict；
- 哪些真的需要 Human；
- 哪些只是当前不可用但不阻塞核心 Goal。

---

## 6. High-impact Unknown / Conflict

只有影响以下事项的 Unknown / Conflict 才默认主动打断 Human：

- current source truth；
- product / accepted design truth；
- data/source egress；
- destructive device/deploy action；
- authority；
- acceptance boundary；
- 无法恢复的关键业务事实；
- 多个可信事实源相互冲突且不同选择会改变产品/工程结果。

打断时必须符合 `PR-UX-008`：解释为什么 Owner/System 不能自行决定、需要什么 Authority/Knowledge、影响什么以及是否存在替代路径。

普通信息缺失可以：

- 后续发现；
- degraded continue；
- 在相关 Goal 真正需要时刷新；
- 将依赖该 Fact 的 Work 单独 blocked，而不是阻塞整个 Project。

---

## 7. Shared / Local / Private / External Fact

Team / Enterprise Onboarding 不能默认把所有内容上传中央服务。

发现 Fact 时同步标识其 visibility / ownership：

- **Project Shared**：团队正式共享的 Goal / Design / Decision / Rule 等；
- **Local Project Fact**：本机 Workspace、Device connection、Build cache 等；
- **Private Fact**：只对特定 Principal/Role 可见；
- **External-owned Fact**：Git Provider、CI、Deployment 等外部系统拥有，HyAgent 保存 binding/provenance/freshness。

用户不需要看 ACL 表，但在高影响 visibility change 时必须知道：

- 当前谁可见；
- 为什么；
- 是否允许提升为 Shared；
- 哪条 Policy 限制了变化。

---

## 8. Onboarding 完成不是“所有 Fact 都齐了”

Project 可以在存在非关键 Unknown 时进入可用状态。

Onboarding 达到可开始真实 Goal 的最低条件是：

- Project identity / product context 足够明确；
- 至少一个真实 Goal 可以被理解；
- 当前 source/design truth 足以支持该 Goal；
- 所需工程环境有可用路径，或不可用部分被明确标记；
- Security / Egress / Authority 边界足以约束当前工作；
- Build/Test/Device 等当前 Goal 需要的能力已发现或已明确 blocked；
- Human 知道还有哪些高影响 Unknown。

这是一种 **Goal-ready** 状态，不等于 Project Intelligence “完成”。

---

## 9. Onboarding 后的 Project Workspace

用户进入的不是一份长 Prompt，而是 Project 的长期工作面：

- 项目是什么；
- 主要产品/设计事实；
- 重要 Goals / Programs；
- Repositories / Assets；
- Build / Test / Runtime / Device；
- Provider bindings；
- Security / Policy；
- enabled Domain / Capability；
- important Decisions；
- known risks / failures；
- unresolved high-impact Unknown；
- 当前机器能够提供哪些 Local Engineering Capability。

下一次打开 Project 时，系统恢复这些正式 facts，而不是要求 Human 重新解释背景。

---

## 10. Local、Team、Enterprise 连续体验

### Local

用户感觉：

> “我把工程交给本机 HyAgent Desktop，它理解项目并直接连接本机源码、工具和设备。”

不要求中央 Server 才能形成完整 Project。

### Team

用户感觉：

> “我加入已有共享 Project，HyAgent 复用共享产品事实，再发现我这台机器自己的源码、Toolchain、Device 能力。”

共享事实和本地能力联合形成当前工作环境。

### Enterprise

用户感觉：

> “Project Onboarding 自动继承组织 Policy / Identity / Provider / Capability 边界，我只处理项目自身的高影响差异。”

组织治理增强 Onboarding，但不把它变成管理员配置 Portal。

---

## 11. Partial Degradation / Recovery

如果 Onboarding 中某个 Provider、Device、CI、Remote Executor 暂时不可用：

- 只标记依赖项 blocked；
- 继续发现本地/其他来源事实；
- 明确哪些 Fact 可能 stale；
- 明确哪些 Goal 可以开始；
- 恢复后重新 fresh-read 受影响来源；
- 必要时重新 Validation / Authorization。

例如 Git Provider 暂时不可用，但本地 Working Tree、Docs、Build/Test 可用时，Project 不应被错误判定为“无法接入”。

---

## 12. Onboarding 成功条件

完成后用户至少能回答：

- 这个 Project 是什么；
- 我现在可以从哪个真实 Goal 开始；
- 代码/文档/设备在哪里；
- 当前 source/design truth 是什么；
- 怎样 Build / Test / Validate；
- 哪些内容允许外发；
- 当前机器/团队有哪些可用工程能力；
- 哪些重要 Unknown / Conflict 仍存在；
- 哪些能力只是暂不可用；
- 哪些事情真的需要我确认。

如果系统只能生成一段项目摘要，但无法让后续 Goal 真正进入 Design / Engineering / Evidence / Delivery，就不算 Onboarding 成功。

---

## 13. 与长期主基线的关系

本文是 `hyagent-product-design-v3.md` 的 Project Onboarding Supporting Detail。

稳定行为需要回收主基线；页面结构、文案和具体交互可以继续在 UX/Prototype 阶段演进。

本文不得重新引入：

- Browser-first 产品入口；
- Central Server 才能使用；
- Current Slice 作为长期 Project 定义；
- Human 手工填写机器可发现事实；
- Provider failure = Project failure；
- Chat history = Project Intelligence。