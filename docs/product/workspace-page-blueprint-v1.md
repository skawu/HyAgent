# HyAgent Desktop Workspace 页面蓝图 V2

> 状态：**SUPPORTING UX BLUEPRINT / V3 DOWNSTREAM CANDIDATE**  
> 上游：`hyagent-product-design-v3.md`、`product-usage-architecture.md`、`workspace-information-architecture.md`  
> Parent：#84  
> Authority：本文把产品责任落到 Desktop Workbench / Panel / Window，不拥有修改 Target Product 的 Authority，也不冻结最终视觉。

---

## 1. Desktop 不是“若干 Web 页面”

HyAgent Desktop 是可持续、可恢复的 Engineering Workbench。

稳定组成：

- Navigation / Activity Rail；
- Project / Context Tree；
- Main Workbench；
- Context / Assistant；
- Bottom Engineering Panel；
- Secondary Windows；
- Background / Notification。

主要产品责任面：

- Home；
- Project Onboarding；
- Project；
- Goal Operating Workspace；
- Decision；
- Delivery / Acceptance；
- Capability；
- Administration（按角色）；
- Engineering Drill-down。

这些可以是 Tab、Dock、Drawer、Panel 或独立窗口，不机械等价为一组 Web 页面。

---

## 2. 主窗口责任布局

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ HyAgent Desktop | Project / Goal | Search | Command | Background | Identity │
├──────┬───────────────┬───────────────────────────────────────┬───────────────┤
│ Rail │ Context Tree  │ Main Workbench                        │ Context /     │
│      │               │                                       │ Assistant     │
│ Home │ Goals         │ Overview / Requirement & Design       │ Chat          │
│ Proj │ Facts         │ Plan & Progress / Engineering         │ Facts         │
│ Goal │ Files         │ Decision / Delivery / Compare         │ Skills        │
│ Dec. │ Devices       │                                       │ Evidence      │
│ Del. │               │                                       │               │
├──────┴───────────────┴───────────────────────────────────────┴───────────────┤
│ Terminal | Build | Test | Device | Logs | Diff | Evidence | Background     │
└──────────────────────────────────────────────────────────────────────────────┘
```

布局可以被用户调整和保存，但责任边界不因布局改变。

---

## 3. Home Workbench

打开 Desktop 后，用户应快速知道：

- 哪些事情真正需要自己决定；
- 哪些结果可以验收；
- 哪些异常需要自己接管；
- 哪些 Goal 正在推进；
- 哪些重要风险发生变化；
- 后台有哪些有意义的工作；
- 如何新建 Goal 或打开 Project。

默认不展示：

- 全量 Task backlog；
- Worker/Agent 在线大盘；
- 每次 Build 输出；
- Chat history feed。

Primary Actions：

- `提出新目标`；
- `打开 / 接入项目`；
- `继续上次工作`。

Home 的任何高优先级 interruption 都应能解释“为什么必须由当前 Human 处理”。

---

## 4. Project Onboarding Workbench

### 4.1 入口

- 打开 / 拖入本地目录；
- Connect Provider；
- 加入团队已有 Project；
- 从文档/设计资料开始；
- 从 Template / Profile 创建；
- Import / Restore Project。

### 4.2 自动发现

- Product / docs / accepted design；
- Repository / module；
- Build / Test / CI；
- Toolchain；
- Runtime / Device / Deployment；
- provider capability；
- rules / decisions；
- security / source egress；
- applicable capability。

### 4.3 用户看到的是 Understanding 收敛

分组：

- 已建立且有 Evidence；
- Candidate；
- Conflict；
- 需要 Human；
- 当前 unavailable 但不阻塞；
- 可以以后再补。

Primary Action：`进入项目并开始 Goal`。

---

## 5. Project Workspace

Project 是长期工程环境，不是 Repository 列表，也不以 current Slice 定义自身。

主工作面显示：

- Product / Scope；
- important Goals / Programs；
- Project Facts health；
- Architecture / Modules；
- Repository / Assets；
- Build / Test / Runtime / Device；
- accepted Decisions / ADR；
- security / policy；
- Professional Capabilities；
- known failures / risks；
- current machine / shared capability；
- Team Sync（如启用）。

Release / Slice 可以作为 realization context 显示，但不成为长期 Project identity。

---

## 6. Goal Operating Workbench

这是 HyAgent Desktop 最重要的产品面。

第一屏必须让 Human 形成：

1. Original Intent；
2. Current Understanding；
3. Current Design / solution path；
4. Scenario / Outcome Progress；
5. Main Risk / Blocker；
6. Next meaningful product event；
7. Decision / Delivery readiness。

Goal 内七个逻辑区域：

- Overview；
- Requirement & Design；
- Plan & Progress；
- Engineering；
- Decision；
- Delivery；
- Timeline & Learning。

### 6.1 Overview

固定展示：

- Target User / Scenario；
- Scope / Non-goals；
- Expected Outcome；
- Owner；
- current phase；
- attention state；
- risk；
- delivery readiness。

### 6.2 Requirement & Design

并排/可切换：

- Human Evidence；
- Current Understanding；
- Current / Desired State；
- Scenario / Rule / Boundary；
- Design Baseline；
- Prototype / Diagram / Document；
- Design Diff / History；
- Unknown / Decision。

### 6.3 Plan & Progress

场景级状态可以使用：

- Not Started；
- In Progress；
- Validating；
- REWORK；
- Blocked；
- Waiting Decision；
- Ready for Delivery。

重点不是枚举名字，而是每个状态都指向真实 Scenario / Outcome / Evidence / Risk。

不以 `17 / 23 Tasks` 作为 Human 主进度。

### 6.4 Engineering

可下钻 Work / Task / Execution / Change / Validation / Evidence。

### 6.5 Decision / Delivery / Timeline

保持与主 Product Design 同源，不复制事实。

---

## 7. Goal Type-aware Preset

### Feature Preset

突出：User Scenario / Interaction / Compatibility / Preview / Acceptance。

### Diagnosis Preset

突出：Symptom / Evidence / Hypothesis / Experiment / Root Cause / Candidate Fix / Long-run。

### Migration Preset

突出：Current/Target State / Migration / Compatibility / Rollback / Replay。

### Product Design Preset

突出：Requirement Evidence / Understanding / Target Product / Design Baseline / Impact Reconciliation / Semantic Review / Human Gate readiness。

Preset 只改变默认工作区和 projection，不改变 Goal model。

---

## 8. Engineering Workbench

典型结构：

- 左：My Work / Work / Execution；
- 中：Source / Diff / Validation / Preview；
- 右：Boundary / Context / Evidence；
- 下：Terminal / Build / Test / Device / Logs / Background。

关键行为：

- Build/Test failure 先进入 Owner Review / REWORK；
- Human 默认不被普通失败打断；
- 可以 Open in IDE；
- 外部 IDE 结果重新进入当前 Goal / Evidence；
- Action Boundary 显示 allowed/forbidden；
- Human takeover 是正式工程路径。

---

## 9. Decision Workbench

每个 Decision 同屏显示：

- Decision question；
- why now；
- why Human/current Authority；
- affected scenario / Goal；
- options；
- product / compatibility / risk impact；
- Owner Recommendation；
- Design / Preview / Evidence；
- defer consequence。

普通 failure/retry/REWORK 不进入 Decision Workbench。

---

## 10. Delivery / Acceptance Workbench

Human 先看真实结果：

- Product Preview；
- target application；
- Device / Runtime；
- Before / After；
- Screenshot / Video；
- Performance / Diagnostic result；
- Migration / Release result。

再看：

- Original Goal；
- Accepted Design；
- completed scenarios；
- known limitations；
- remaining risks；
- Evidence；
- Engineering Acceptance。

Primary Actions：

- `验收通过`；
- `不通过并反馈`；
- `范围变化`；
- `暂缓`。

Reject 先回 Owner 做分类，不原样转成 Executor Task。

---

## 11. Context / Assistant

Chat 位于辅助工作面。

适合：

- 描述新 Goal；
- 补充 Evidence；
- 解释 Current Understanding / Design；
- 追问 Decision；
- 解释 Review/Evidence；
- 快速探索。

不承担：Goal state、Design Baseline、Decision、Evidence、Acceptance、Handoff 的唯一事实职责。

---

## 12. Bottom Engineering Panel

按需展开：

- Terminal；
- Build；
- Test；
- Device；
- Runtime；
- Logs；
- Diff；
- Evidence；
- Problems；
- Background Tasks。

产品负责人默认可收起；工程责任上下文可以自动突出相关面板。

Panel 的目标是把真实工程观察和当前 Goal 绑定，不是复制完整 IDE。

---

## 13. Secondary Window / Multi-monitor

可以独立弹出：

- Design Document / Prototype；
- Product Preview；
- Diff / Review；
- Device Screen；
- Terminal / Logs；
- Decision；
- Delivery。

窗口之间共享同一 Project / Goal Context。

典型双屏：

- 主屏：Goal / Design / Plan & Progress；
- 副屏：真实 Product / Device / Runtime / Evidence。

---

## 14. Background / Tray / Notification

主窗口关闭且存在运行工作时，用户明确选择：

- 继续后台；
- 在安全边界暂停；
- 停止。

高价值通知：

- Decision required；
- Delivery Ready；
- Goal truly blocked；
- high-risk / authority boundary；
- meaningful recovery/change after absence。

普通 retry 不通知 Human。

再次打开 Desktop：

- 恢复 Project / Goal / Layout；
- 展示 Human 离开期间的 meaningful change summary；
- 显示新 Decision / Delivery；
- 显示 blocked/recovered capability；
- 不要求阅读 Chat summary。

---

## 15. Degraded / Recovery Surface

当 Provider / Runner / Device / Network / Executor 局部不可用时，用户看到：

- affected capability；
- affected Goal/Work/Validation；
- what can continue；
- stale Fact/Evidence；
- fallback；
- recovery obligation；
- whether Human is actually required。

状态至少能区分 Goal Blocked 与 Work/Validation/Provider Degraded。

---

## 16. Command Palette

高频动作：

- Open / Switch Project；
- New / Switch Goal；
- Add Requirement Evidence；
- Show Current Understanding；
- Show Design Changes；
- Open Decision；
- Open Engineering；
- Run Validation；
- Open in IDE；
- Attach File / Screenshot / Log；
- Show Background；
- Open Delivery；
- Resume last meaningful context。

Command Palette 不改变 Authority。

---

## 17. Responsibility-aware Workspace Preset

### Product / Project Lead

Goal / Progress / Decision / Delivery / Acceptance。

### Technical / Architecture Lead

Design / Decision / Review / Diff / Evidence / Compatibility。

### Engineer

My Work / Terminal / Build/Test / Device / Change / Evidence。

### Reviewer / Approver

Review / Decision / Evidence / Policy context。

### Capability Maintainer

Capability / Candidate / Replay / Compatibility / Promotion。

Preset 根据当前 Responsibility / Authority 调整，不把账号永久锁定为一种 Persona。

---

## 18. Realization 说明

早期 Slice 可以只实现少量物理工作面，但不能用页面数量定义长期产品。

例如一个早期可用 Desktop 可以把多个逻辑区域收敛在同一窗口，只要真实覆盖：

- Project；
- Goal Operating View；
- Requirement / Design；
- Engineering；
- Decision；
- Delivery / Acceptance；
- Background / Recovery。

Realization 细节以 `product-realization-roadmap-v1.md` 为准。

---

## 19. Prototype Authority

`docs/assets/prototype/desktop/` 中的 Home / Onboarding / Goal / Engineering / Decision / Delivery / Background / Multi-window 等视觉资产属于 Product Design 的验证/表达资产。

它们不得因为“已经画出来”就获得 Target Product Authority。

后续 Prototype 必须从当前 V3 / Workspace IA V2 推导；与旧产品语义冲突的资产应重做或明确 supersede。

---

## 20. Blueprint Gate

当前蓝图对以下长期产品行为已经对齐：

- Desktop-first；
- Project / Goal-first；
- Goal Operating View；
- Scenario-first Progress；
- Goal Type-aware Projection；
- Human interruption explainability；
- Engineering drill-down；
- Delivery real-result-first；
- Background continuity；
- meaningful resume；
- partial degradation；
- responsibility-aware projection；
- Prototype 不拥有 Product Authority。

`BLUEPRINT COHERENCE = PASS CANDIDATE`

`ARCHITECTURE / TECHNOLOGY = HOLD`。