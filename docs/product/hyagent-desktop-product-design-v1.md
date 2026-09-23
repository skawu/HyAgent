# HyAgent Desktop 产品设计 V1

> 状态：**PASS CANDIDATE / READY FOR HUMAN DESKTOP USAGE REVIEW**  
> 上游：`hyagent-product-design-v1.md`、`product-form-factor-and-runtime-topology.md`  
> 目的：把“HyAgent 是桌面工作型产品”落到用户看到、操作和长期工作的产品形态，而不是 Web 页面改成桌面壳。  
> 约束：内部技术架构与技术选型继续 HOLD；本文先定义用户态、工作区、窗口、交互和真实工程使用方式。

---

## 1. 产品形态一句话

> **HyAgent Desktop 是面向真实软件工程的智能工作台：Project 是长期环境，Goal 是工作中心，Design 保持目标一致，Engineering Panel 连接真实工程环境，Chat 只是辅助交互，Delivery 回到真实产品验收。**

用户不是“打开一个 Agent”，而是“打开自己的工程项目”。

---

## 2. Desktop 的第一原则

HyAgent Desktop 不能成为 ChatGPT / Copilot 的桌面壳、巨大聊天窗口、GitHub Issue Dashboard、Agent/Worker 控制台或把 Web 页面嵌进桌面窗口的包装层。

Desktop 必须真正利用桌面工作环境：本地文件系统、多窗口/多显示器、拖拽、快捷键/Command Palette、Terminal/Build/Test/Device、Diff/Preview/Evidence 并排、系统通知、Background Tasks、工作区布局恢复、Native credential/secret、本地离线/本地模型、IDE/Editor/Toolchain/Device 深度连接。

---

## 3. 主窗口稳定结构

当前 Workbench V2 稳定为：

```text
Native Title Bar
Command / Project / Goal Context Bar
Activity Rail + Workbench Tab Strip
┌──────────────────────┬───────────────────────────────┬────────────────────┐
│ Context Navigator    │ Main Document / Work Surface  │ Inspector / Context │
│ optional/collapsible │ split / diff / preview        │ optional/collapsible│
└──────────────────────┴───────────────────────────────┴────────────────────┘
Bottom Panel: Terminal / Build / Test / Device / Evidence / Problems
Status Bar
```

关键原则：

- Project Tree 不永久等同文件树；
- Main Workbench 属于 Goal / Design / Engineering / Delivery；
- Assistant / Facts 进入可折叠 Inspector；
- Goal 内 Design / Engineering / Preview / Review / Delivery 保持同一 Context；
- Decision 可以作为临时工作 Tab；
- Preview 可 Split / Detach；
- Bottom Panel 贯穿 Goal，不是独立“工程页面”。

---

## 4. Home

用户打开 HyAgent Desktop 后 5 秒内应知道：

1. 有什么真正需要我处理；
2. 什么已经可以验收；
3. 哪些 Goal 正在持续推进；
4. 后台有没有异常；
5. 怎样开始新 Goal。

Home 不做 Agent/Worker/KPI Dashboard。

---

## 5. Project Onboarding

用户可从最近项目、原生目录选择、拖拽工程目录、Git Provider Clone 或 Team Project 关联本地工作副本进入。

HyAgent 负责自动发现 Product/docs、repo/module、build/test、toolchain、runtime/device、accepted decision/rule、security boundary、credential/provider capability。

Human 看到“理解预览”，而不是扫描日志；只对真正会改变工程事实/安全/Authority 的 Unknown 请求确认。

---

## 6. Goal / Design Workspace

Goal Workspace 是 HyAgent 产品核心竞争力页面。

默认同时保留：

- Human 原始需求；
- Current Understanding；
- Current Design Baseline；
- Scenario Progress；
- Scope / Non-goals；
- Compatibility；
- Acceptance；
- Open Decision / Risk。

新 Goal 不直接变 Task。

Design 默认以结构化 Workbench 呈现，可切到正式 Design Document；两者来自同一 current design facts，不能形成两套漂移的真相。

---

## 7. Engineering Workspace

HyAgent 不复制完整 IDE，但把真实工程事实与执行嵌入 Goal Context。

典型关系：

`Work / Action → Change / Diff / Validation / Preview → Boundary / Evidence`

Bottom Panel：Terminal / Build / Test / Device / Logs / Evidence / Problems。

可以 `Open in IDE` 做深度开发，但外部 IDE 是专业 Executor 环境，实际结果重新组织回当前 Goal。

普通 Build/Test/实现失败由 Owner Review / REWORK 闭环，不进入 Human Decision。

---

## 8. Decision

Decision 是稀缺工作面，只承载真正改变产品行为、Scope、Compatibility、长期架构、高风险边界或 Acceptance 的问题。

每个 Decision 必须展示：为什么现在必须决定、受影响场景、选项、用户影响、Scope/Compatibility/Risk、Owner Recommendation、Evidence/Preview。

Decision 关闭后回到原 Goal Context。

---

## 9. Delivery / Acceptance

Delivery 是验收工作台，不是报告页面。

第一优先级是：

- Target Product；
- Device；
- Runtime；
- interactive Preview；
- Before / After；
- 可执行验收步骤。

随后才展示 Goal 对照、Engineering Acceptance、Evidence、Known Limitation、Remaining Risk。

Human 最终 `Accept / Reject / Scope Change`。

---

## 10. Background Continuity

HyAgent Desktop 主窗口关闭不等于 Owner/Goal responsibility 消失。

已授权的长任务可以在 Background Runtime 继续。产品必须明确关闭窗口、继续后台、安全暂停、退出 HyAgent、停止 Runtime 的不同语义。

重开后恢复 Project / Goal / Design / Evidence / Layout，而不是恢复一段 Chat summary。

---

## 11. Multi-window / Multi-monitor

Preview、Device、Evidence 可以 Detach 成独立窗口，并继承同一 Goal Context。

典型专业使用：

- 主屏：Goal / Design / Engineering；
- 第二屏：Target Product / Device Preview；
- Bottom Panel：Build/Test/Logs；
- 必要时 Detached Evidence / Diff。

多窗口用于拆分不同专业工作面，不是复制 Dashboard。

---

## 12. Local / Team / Enterprise

### Local

正式入口：HyAgent Desktop。Local Background Runtime 连接本地 Source / Build / Test / Device / Toolchain。**不依赖中央 Server。**

### Team / Enterprise

正式入口仍是 HyAgent Desktop。Optional Shared Service 增加共享 Project / Goal / Design / Decision / Review / Delivery / Evidence metadata、身份、策略、审计和远程执行能力；source/build/device 可以继续留 Local Runtime。

用户不需要学习另一套 Web 产品。

---

## 13. Reference Case 结果

### Huayan Feature

`Goal → Understanding → Design → Engineering REWORK → Compatibility Decision → Designer Preview → Human Acceptance`

PASS CANDIDATE。

### HyRemoteView Diagnosis

`Symptom → Evidence → Hypothesis → Experiment → Rule-out/Fix → Long-run → Device Result → Human Acceptance`

PASS CANDIDATE。

---

## 14. Desktop Usage Gate

G1–G10 当前均达到 PASS CANDIDATE。

正式证据：

- `desktop-usage-gate-v1.md`
- `hyagent-desktop-prototype-review-v1.md`
- `hyagent-desktop-motion-prototype-v1.md`
- `reference-case-huayan-desktop-walkthrough-v1.md`
- `reference-case-hyremoteview-desktop-walkthrough-v1.md`
- `hyagent-desktop-promo-video-v3.md`

当前唯一 P0：Human Desktop Usage Review。

在 Human 正式 PASS 前，Internal Architecture / Technology Selection / Implementation WBS 继续 HOLD。