# HyAgent 用户态产品架构 V3

> 状态：**SUPPORTING PRODUCT DETAIL / V3 DOWNSTREAM CANDIDATE**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> Parent：#84  
> Authority：本文展开用户如何真实使用 HyAgent，不拥有独立修改长期 Product Requirement / Product Design 的 Authority。  
> 注意：本文不做 Desktop Framework、数据库、IPC、Server、Agent SDK 技术选型。

---

## 1. 产品入口与主心智

HyAgent 的正式用户入口是 **HyAgent Desktop**。

它不是 Web Workspace 套壳，也不是以 Chat 为中心的桌面聊天应用。

用户打开 HyAgent 后进入的是一个长期软件工程工作台：

> **以 Project 为长期工程环境，以 Goal 为工作中心，以 Current Understanding / Design Baseline 保持理解一致，以 Engineering 连接真实工程现场，以 Decision 保护 Human 注意力，以 Delivery 完成真实产品验收。**

长期主心智：

`Project → Goal → Design → Engineering → Decision → Delivery`

Chat、Task、Execution、CI、Provider、Agent 都服务这条主线，不取代它。

---

## 2. 用户态总体架构

```mermaid
flowchart LR
    H[Human\n产品负责人 / 技术负责人 / 工程师 / Reviewer]

    subgraph D[HyAgent Desktop]
      NAV[Project / Goal Navigation]
      HOME[Home\nHuman Attention Center]
      GOAL[Goal Operating Workspace]
      CTX[Context & Assistant\nChat / Facts / Skills / Evidence]
      ENG[Engineering Workbench\nSource / Terminal / Build / Test / Device / Logs]
      BG[Background / Recovery\nNotifications / Resume]
    end

    subgraph E[Engineering Environments]
      SRC[Source / Docs]
      IDE[IDE / Editor]
      TOOL[Build / Test / CI]
      DEV[Device / Runtime / Deploy]
      PROV[Git / Provider / Model / Tool]
    end

    subgraph S[Optional Shared / Enterprise Capability]
      SH[Shared Project / Goal / Design / Decision / Delivery]
      POL[Identity / Policy / Audit / Remote Execution]
    end

    H <--> D
    D <--> E
    D -.Team / Enterprise.-> S
```

用户心智始终是一个产品：**HyAgent Desktop**。

Local Runtime、Shared Service、Remote Executor、Provider 等属于支撑能力，不形成第二套用户产品。

---

## 3. 主窗口责任布局

长期 Desktop 可以采用类似以下专业工作台布局：

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ HyAgent Desktop | Project / Goal | Search | Command | Background | Identity │
├──────────────┬──────────────────────────────────────┬────────────────────────┤
│ Navigation   │ Main Workspace                       │ Context & Assistant    │
│              │                                      │                        │
│ Home         │ Goal Overview / Requirement & Design │ Current Understanding  │
│ Projects     │ Plan & Progress / Engineering        │ Project Facts          │
│ Goals        │ Decision / Delivery / Compare        │ Chat / Skills          │
│ Decisions    │                                      │ Evidence               │
│ Delivery     │                                      │                        │
│ Capability   │                                      │                        │
├──────────────┴──────────────────────────────────────┴────────────────────────┤
│ Engineering Panel: Terminal | Build | Test | Device | Logs | Diff | Preview │
├──────────────────────────────────────────────────────────────────────────────┤
│ Status: Project | Target | Runtime | Device | Background | Sync/Degraded     │
└──────────────────────────────────────────────────────────────────────────────┘
```

这是责任布局，不冻结最终视觉比例。

稳定原则：

- 左侧：长期业务对象导航；
- 中央：真正的 Goal / Design / Progress / Delivery 工作；
- 右侧：上下文和对话，不抢主工作面；
- 底部：真实工程执行与观察；
- 状态区域：明确当前操作对应哪个真实 Project / Target / Runtime，以及是否 degraded。

---

## 4. Home：Human Attention Center

Home 回答：

- 什么真的需要我决定；
- 什么已经可以验收；
- 哪些异常真的需要我接管；
- 哪些 Goal 正在推进；
- 哪些 Project / Program 风险发生重要变化；
- 哪些后台工作仍在运行；
- 最近有哪些真实 Delivery。

Home 不回答“最近聊了什么”。

普通 Build/Test fail、Agent retry、Runner unavailable、局部 Provider failure，如果 Owner/System 仍有合法处理路径，不进入 Human 首页高优先级。

任何高优先级打断必须解释：

- 为什么系统不能自己继续；
- 需要 Human 的什么 Authority / Knowledge / Risk acceptance；
- 影响哪个 Goal / Delivery；
- 有没有替代路径。

---

## 5. Project Onboarding

Desktop 支持：

- 拖入本地目录；
- 原生文件选择器打开 Project；
- 连接 GitHub / GitLab / enterprise source host；
- 加入共享 Project 并绑定本地工程环境；
- 导入设计资料；
- 连接设备 / Runtime；
- 从 Template / Profile 建立 Project；
- 导入备份 / 迁移 Project。

HyAgent 主动发现：

- repositories / modules；
- product docs / ADR / design；
- build / test / CI；
- toolchain；
- runtime / device / deploy；
- provider binding；
- security / source boundary；
- project rules；
- current Goals / Decisions；
- applicable Domain / Capability。

Human 看到“已发现 / Candidate / Conflict / 需要确认 / 当前不可用 / 以后再补”。

详细规则由 `project-onboarding-user-experience.md` 展开。

---

## 6. Project Workspace

Project Workspace 回答：

> “这个长期工程环境现在真实是什么，我在什么产品/工程边界里工作？”

主要内容：

- Product / Scope；
- important Goals / Programs；
- accepted Design / Decision；
- Repositories / Assets；
- Build / Test / CI；
- Runtime / Device / Deployment；
- Provider bindings；
- Rules / Policy / Security；
- Domain / Capability；
- Known Failure / Risk；
- Project Facts health / freshness；
- current machine/local capability；
- Team Sync（如启用）。

Project 不以“当前 Slice”作为长期定义。Release/Slice 可以作为阶段 realization 信息存在，但不拥有 Project identity 或 Target Product Authority。

---

## 7. Goal Operating Workspace

Goal Workspace 是 HyAgent Desktop 的核心页面。

Human 应能直接回答：

1. 我原来要什么；
2. HyAgent 当前怎样理解；
3. 当前设计/解决路径是什么；
4. 做到什么程度；
5. 下一件有产品意义的事是什么；
6. 是否需要我决定/接管/验收。

长期七个逻辑工作面：

1. **Overview**；
2. **Requirement & Design**；
3. **Plan & Progress**；
4. **Engineering**；
5. **Decision**；
6. **Delivery**；
7. **Timeline & Learning**。

这些是 projection / workspace，不是七套事实库。

### 7.1 Overview

显示 Original Intent、Current Understanding、Target User/Scenario、Scope、Expected Outcome、当前阶段、风险、Owner、是否需要 Human。

### 7.2 Requirement & Design

原始 Evidence 与 Current Understanding 可并排；Design 支持结构化事实、文档、图、Prototype、Diff / History 等同源 representation。

### 7.3 Plan & Progress

默认看场景/结果成熟度：

`Scenario / Outcome → Evidence → Risk / Decision → Delivery readiness`

而不是“完成多少 Task”。

### 7.4 Engineering

专业用户下钻 Work / Task / Execution / Change / Validation / Evidence，并可操作 Terminal / IDE / Build / Test / Device / Logs / Diff / Preview。

### 7.5 Decision

只展示真正需要相应 Authority 的 Decision。

### 7.6 Delivery

先体验真实 Product / Runtime / Device / Preview，再审 Goal/Design/Evidence/Limitations/Risk。

### 7.7 Timeline & Learning

保存 important correction、baseline change、Decision、major REWORK、Acceptance、Delivery、Learning Candidate；不保存所有 Agent chatter。

---

## 8. Goal Type-aware 工作方式

所有 Goal 共用核心 lifecycle，但默认工作 projection 可不同。

### Feature

关注：User Scenario、Interaction、Compatibility、Product Acceptance。

### Diagnosis

关注：Symptom、Evidence、Hypothesis、Experiment、Rule-out、Root Cause、Candidate Fix、Regression / Long-run。

### Refactor

关注：Behavior Preservation、Architecture Boundary、Regression Evidence。

### Migration / Upgrade

关注：Current State、Target State、Compatibility、Migration Path、Rollback、Real Project Replay。

### Release / Deployment

关注：Release Candidate、Environment、Readiness、Rollout、Rollback、Post-deploy Verification。

### Requirements / Product Design

关注：Requirement Evidence、Current Understanding、Target Product、Impact Reconciliation、Design Baseline、Semantic Review。

Goal Type 不复制核心 Goal model，也不是固定 Prompt 模板。

---

## 9. Chat 的正确位置

Chat 默认位于 Assistant Panel 或 Secondary Window。

适合：

- 输入需求；
- 补充背景；
- 追问设计理由；
- 解释 Evidence；
- 临时探索；
- 请求 Owner 说明下一步。

不负责：

- 保存 Goal state；
- 替代 Design Baseline；
- 保存 Decision；
- 承担 Evidence；
- 表达最终 Delivery；
- 形成 Task database。

对话形成正式结论后进入对应产品对象。

---

## 10. Engineering Progress 与专业下钻

普通 Human 默认看到：

- 用户场景是否成立；
- 当前最重要风险；
- 当前 blocker 是否影响 Goal；
- 是否需要 Decision；
- 是否接近 Delivery。

工程人员可以展开：

`Work / Task → Execution → Change → Validation → Evidence → Review`

Role/Responsibility 决定默认深度，但底层始终是同一事实模型。

---

## 11. Engineering Panel

Engineering Panel 是正式专业能力，可包括：

- Source / File；
- Terminal；
- Build；
- Test；
- Device；
- Runtime；
- Logs；
- Diff；
- Preview；
- Problems；
- Background Tasks；
- Evidence Capture。

长期支持：

- 展开 / 折叠；
- Split；
- Detach；
- 第二屏；
- 从日志跳回相关 Work/Evidence；
- Human takeover；
- 外部 IDE handoff 后结果回归 Goal。

---

## 12. Decision Center

Decision 从 Home、Goal 或通知进入。

每个 Decision 显示：

- 问题；
- 为什么当前必须决定；
- 为什么 Owner/System 不能自行决定；
- Authority；
- 选项；
- Owner Recommendation；
- 产品/架构/范围/风险影响；
- Evidence / Preview；
- 不决策的后果。

普通 REWORK、Build failure、Agent retry 不进入 Decision Center。

---

## 13. Delivery & Acceptance

Delivery 是专业验收工作台。

顺序：

### 13.1 先看真实结果

- Product Preview；
- Runtime / Device；
- Before / After；
- Screenshot / Recording；
- Performance / Diagnostic result。

### 13.2 再看目标对照

- Original Goal；
- Accepted Design；
- completed scenarios；
- Non-goals；
- known limitations。

### 13.3 最后看工程 Evidence

- Change；
- Validation；
- Evidence；
- Review；
- Owner Engineering Acceptance；
- Remaining Risk。

Human：Accept / Reject + Feedback / Scope Change / Defer。

Reject 返回正确的 Requirement / Design / Engineering / Decision 层，不机械转发给 Executor。

---

## 14. Background / Recovery / Degraded

用户必须能区分：

- Close Window；
- Minimize / Background；
- Pause；
- Cancel；
- Stop Runtime；
- Disconnect Provider；
- Offline Mode。

重开 Desktop 后恢复：

- Project / Goal；
- Workspace Layout；
- Background Work；
- Current Design / Decision；
- Notifications；
- Engineering context。

局部 Provider / Runner / Device / Network / Executor failure 时显示：

- 什么被阻塞；
- 什么仍可继续；
- 哪些 Fact/Evidence 可能 stale；
- 是否存在 fallback；
- 哪些 Authorization / Validation 恢复后要重做。

`Support Blocker != Goal Blocker`。

---

## 15. 多窗口、多屏与工作区恢复

复杂软件工程需要保留：

- Secondary Window；
- Pop-out Preview；
- Pop-out Engineering Panel；
- multi-monitor；
- Split / Compare；
- Layout Save / Restore；
- Deep Link。

典型双屏：主屏 Goal / Design / Decision；第二屏 Product Preview / Device / Logs / Evidence。

这是长期 Desktop capability，不要求最早 Slice 一次实现全部。

---

## 16. Local / Team / Enterprise 连续体验

**Local：** “HyAgent 就是我开发机上的专业研发工作台。”

**Team：** “我仍然在自己的 Desktop / Project / Goal 中工作，只是正式 Project/Goal/Design/Decision/Review/Delivery 可以共享，本地源码/设备能力仍可以只存在当前工程机。”

**Enterprise：** “还是同一个 Desktop/Goal 心智，只是身份、Policy、Audit、Private Capability、Remote Executor 和组织治理由企业能力支撑。”

三种模式不是三套 UI。

共享环境必须区分 Project Shared / Local Project Fact / Private / External-owned；组织 Policy 在影响当前工作时才以可解释方式进入 Goal。

---

## 17. Capability / Learning 在用户态的位置

普通用户不需要进入一个“AI 自我学习后台”。

默认只在以下位置看到：

- 当前 Goal 使用了哪些 Capability / Experience；
- 为什么适用；
- Goal Review / Timeline 中是否形成 Candidate；
- 某个 Guard 是否阻止了错误行为。

Capability Maintainer 才进入完整：

- Candidate；
- Scope；
- Counterexample；
- Replay；
- Version / Compatibility；
- Promotion / Retirement。

需要更高 Authority 的 Promotion 才进入 Decision Center。

---

## 18. Web / Mobile Companion 边界

未来 Web/Mobile 可以用于：

- notifications；
- read-only status；
- simple Decision / Approval；
- simple Acceptance；
- organization overview。

它不能反向限制 Desktop 的本地文件、Terminal、Build/Test、Device、多窗口、多屏和专业工程能力，也不能建立第二套 Project/Goal facts。

---

## 19. 对后续 Internal Architecture 的用户态约束

未来 Architecture 必须服务以下体验，而不是反向决定体验：

| 用户体验 | 内部必须最终支撑 |
| --- | --- |
| Desktop 关闭后正式 Goal 仍存在 | durable Goal / Owner continuity |
| Project / Goal / Layout 恢复 | persistent facts + workspace state |
| Plan & Progress 可解释 | canonical facts → projection |
| Goal Type-aware view | shared lifecycle + configurable projection |
| 本地源码不出网 | local / restricted-egress boundary |
| Build/Test/Device 进入工作台 | native/local capability integration |
| Chat 不承担事实 | canonical Project/Goal/Design facts |
| Human 不做 Dispatcher | Owner stewardship + coordination |
| Decision 稀缺且可解释 | authority / interruption classification |
| Preview/Evidence 并排验收 | Delivery aggregation + target integration |
| 局部故障不冻结整个 Goal | dependency-aware degradation/recovery |
| Team 仍用 Desktop | shared semantics + distributed local capability |
| Local 不依赖中央 Server | local-first product capability |

具体技术机制在 Human Product Gate 后再推导。

---

## 20. 长期产品 UX 验收原则

HyAgent 的用户态产品长期至少满足：

- Human 不需要理解 ADS 内部状态才能工作；
- Human 不需要频繁复制粘贴 Agent 输出；
- Human 不下钻 Task/PR/Agent 日志也能理解 Goal 当前怎样推进；
- Owner 可以持续维护 Goal 的 Current Understanding / Design / Progress / Decision / Delivery；
- Engineer 可以下钻真实工程环境并人工接管；
- 任何“完成”都可以回到 Evidence；
- 任何 Human interruption 都能解释为什么必须由 Human 处理；
- partial degradation 有明确影响范围和恢复路径；
- 真实结果比过程日志更容易找到；
- 再次打开产品时不依赖旧聊天才能恢复工作；
- Local / Team / Enterprise 保持一个核心产品心智；
- Supporting Tool / Provider / Gate blocker 不夺取 Goal mainline。

---

## 21. 当前关系

长期 Target Product 的 canonical Product Design 仍是：

`hyagent-product-design-v3.md`

本文只负责把“用户每天怎么用”展开到足够可检验的产品细节。

后续高保真 Desktop 原型、页面 Blueprint 和真实 Reference Case 必须从本 V3 + canonical Product Design 推导，不得继续引用 Product Design V1 / Browser-first / Slice 0 作为长期产品 Authority。