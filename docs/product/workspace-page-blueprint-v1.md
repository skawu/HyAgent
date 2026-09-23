# HyAgent Desktop Workspace 页面蓝图 V1

> 状态：P0 / DESKTOP-FIRST / ACTIVE  
> 上游：`product-form-factor-and-runtime-topology.md`、`hyagent-desktop-product-design-v1.md`  
> 目的：把 HyAgent Desktop 的产品责任落到真实工作面、Dock、Panel、Window 和 Background Interaction。  
> 注意：这不是 Web 页面清单，也不是内部服务模块图。

---

## 1. 桌面产品不是“9 个页面”

Desktop-first 后，HyAgent 不再按传统 Web 导航理解为一组彼此独立页面。

用户面对的是一个可持续、可恢复的 **Engineering Workbench**。

核心组成：

- Activity Rail；
- Project / Context Tree；
- Main Workbench；
- Context / Assistant；
- Bottom Engineering Panel；
- Secondary Windows；
- Background Runtime / Tray / Notification。

产品责任面仍然包括：

- Home；
- Project Onboarding；
- Project；
- Goal / Design；
- Decision；
- Delivery / Acceptance；
- Engineering；
- Professional Capability；
- Administration。

但这些责任面可以作为 Tab、Dock、Drawer、Panel 或独立窗口存在，不应机械变成 9 个 Web 页面。

---

## 2. 主窗口布局

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ Native Title Bar / Project / Goal / Command / Background / Notification     │
├──────┬───────────────┬───────────────────────────────────────┬───────────────┤
│ Rail │ Project Tree  │               Main Workbench          │ Context /     │
│      │               │                                       │ Assistant     │
│ Home │ Goals         │ Goal / Design / Decision / Delivery   │ Chat          │
│ Proj │ Facts         │ Preview / Diff / Review               │ Facts         │
│ Goal │ Files         │                                       │ Skills        │
│ Dec. │ Devices       │                                       │ Evidence      │
│ Del. │               │                                       │               │
├──────┴───────────────┴───────────────────────────────────────┴───────────────┤
│ Terminal | Build | Test | Device | Logs | Evidence | Background Tasks       │
└──────────────────────────────────────────────────────────────────────────────┘
```

布局可以被用户调整和保存，但责任边界不因布局改变。

---

## 3. Home Workbench

用户打开 HyAgent Desktop 后，5 秒内应知道：

- 哪些事情真正需要自己决定；
- 哪些结果已经可以验收；
- 哪些 Goal 正在推进；
- 后台是否存在重要异常；
- 如何提出新 Goal 或打开项目。

默认不展示：

- 全量 Task backlog；
- Worker/Agent 在线列表；
- 每次 Build 输出；
- Chat 历史流。

Primary Action：`提出新目标`。

Desktop-specific：

- 最近本地项目；
- Local Runtime 状态；
- Toolchain / Device 摘要；
- Background Tasks；
- 系统通知入口。

视觉基线：`docs/assets/prototype/desktop/hyagent-desktop-home-v1.svg`

---

## 4. Project Onboarding Workbench

### 4.1 入口

- 打开本地目录；
- 拖入工程目录；
- Clone from Provider；
- 加入团队 Project 并关联本地工作副本。

### 4.2 自动发现

Desktop 后台发现：

- Product / docs；
- Repositories / modules；
- Build / Test；
- local toolchain；
- IDE / editor；
- Runtime / Device；
- credential/provider capability；
- accepted rules / decisions；
- security / source egress boundary。

### 4.3 Human 只确认高影响 Unknown

例如：

- 哪个分支代表 current development truth；
- 源码是否允许外发；
- 设备是否允许写操作；
- 两份冲突设计哪个是 current。

不会让 Human 手工填写可以从本地工程可靠发现的字段。

Primary Action：`进入项目并开始工作`。

视觉基线：`hyagent-desktop-onboarding-v1.svg`

---

## 5. Project Workspace

Project 是长期工程环境，不是 Repository 列表。

主工作面展示：

- 产品定位；
- current Slice / Version；
- active Goals；
- Project Facts health；
- Architecture / Modules；
- Build / Test / Runtime / Device；
- accepted Decisions / ADR；
- security/source boundary；
- Professional Capabilities；
- known failures / risks。

Project Tree 可以切换到 Files / Devices / Facts，但不强制用户始终看文件树。

---

## 6. Goal / Design Workbench

这是 HyAgent Desktop 最重要的产品面。

第一屏固定建立四类对照：

1. Human 原始需求；
2. HyAgent 当前理解；
3. Current Design Baseline；
4. 当前真实交付/场景状态。

### 6.1 Human 原始需求

保留原始表达、Screenshot、File、Prototype 和后续修正。

### 6.2 Current Understanding

展示：

- 真正问题；
- Target User；
- Current / Desired State；
- Success Criteria；
- Constraints。

### 6.3 Design Baseline

结构化展示：

- 用户场景；
- Scope / Non-goals；
- 关键行为；
- 关键对象；
- compatibility；
- Acceptance；
- Open Decision / Unknown。

### 6.4 场景级 Progress

采用：

- Completed；
- Validating；
- REWORK；
- Blocked；
- Waiting Decision。

不以 `17 / 23 Tasks` 作为 Human 主进度。

视觉基线：`hyagent-desktop-goal-design-v1.svg`

---

## 7. Engineering Workbench

Engineering 是 Goal 的下钻工作面，不是另一个独立 IDE 产品。

典型结构：

- 左：Work / Action / Execution；
- 中：Diff / Source Reference / Validation / Preview；
- 右：Boundary / Context / Evidence；
- 下：Terminal / Build / Test / Device / Logs / Background。

关键行为：

- Build/Test failure 先走 Owner Review / REWORK；
- Human 默认不被普通失败打断；
- 可以 `Open in IDE`；
- 外部 IDE 的真实结果重新回到当前 Work / Goal；
- Evidence 可以下钻到 tool/provider/device observation；
- Action Boundary 明确允许/禁止修改范围。

视觉基线：`hyagent-desktop-engineering-v1.svg`

---

## 8. Decision Workbench

Decision Center 只承载真正需要 Human 的判断。

每个 Decision 必须同时显示：

- 决策问题；
- 为什么现在必须决定；
- 受影响场景；
- 选项；
- 用户影响；
- Scope / compatibility / risk；
- Owner Recommendation；
- 相关 Design / Preview / Evidence。

Desktop 优势：Decision 可以与 Design / Preview 并排，不需要在 Chat 中靠文字想象差异。

普通 Build/Test/Retry/REWORK 不进入 Decision Center。

视觉基线：`hyagent-desktop-decision-v1.svg`

---

## 9. Delivery / Acceptance Workbench

Human 首先看真实结果。

Result Surface 可以是：

- 本地应用 Preview；
- 目标应用窗口；
- Device / Remote Screen；
- Screenshot / Video；
- Before / After；
- Performance / Diagnostic result。

然后再看：

- Original Goal；
- Current Accepted Design；
- completed scenarios；
- Non-goals；
- known limitations；
- remaining risk；
- Engineering Acceptance；
- Evidence summary。

Primary Actions：

- `验收通过`；
- `不通过并反馈`。

视觉基线：`hyagent-desktop-delivery-v1.svg`

---

## 10. Context / Assistant

Chat 的正式位置在这里。

它用于：

- 补充需求；
- 解释为什么这样理解/设计；
- 解释 Evidence；
- 询问当前 Goal；
- 临时探索方案。

它不能成为：

- 项目唯一状态；
- Task 数据库；
- Decision 唯一载体；
- Evidence 仓库；
- Handoff 文档；
- Acceptance 记录。

Context 区还可以展示：

- selected Project Facts；
- Skills / Patterns；
- Evidence refs；
- Design changes。

---

## 11. Bottom Engineering Panel

按需展开：

- Terminal；
- Build；
- Test；
- Device；
- Logs；
- Evidence；
- Problems；
- Background Tasks。

产品负责人 Preset 默认收起；工程师 Preset 可以固定展开。

Panel 的重点不是“把 IDE 复制过来”，而是把真实工程观察和当前 Goal 绑定。

---

## 12. Secondary Window / Multi-monitor

可以独立弹出：

- Design Document；
- Preview / Target App；
- Diff / Review；
- Device Screen；
- Terminal / Logs；
- Decision；
- Delivery。

窗口之间共享同一 Project / Goal Context。

典型双屏：

- 主屏：Goal / Design / Engineering；
- 副屏：真实产品 / Device / Runtime Preview。

视觉基线：`hyagent-desktop-multiwindow-v1.svg`

---

## 13. Background Runtime / Tray / Notification

主窗口关闭时，如果仍有运行任务，用户明确选择：

- 继续后台运行；
- 完成当前安全步骤后暂停；
- 停止全部。

Tray 只显示高价值状态：

- Local Runtime health；
- running Goals；
- Human Decision；
- Delivery Ready；
- high-risk failure。

普通 retry 不通知 Human。

再次打开 Desktop：

- 恢复上次 Project / Goal；
- 恢复 Workspace Layout；
- 显示后台期间关键变化；
- 不要求 Human 读 Chat summary。

视觉基线：`hyagent-desktop-background-continuity-v1.svg`

---

## 14. Command Palette

专业高频操作可以通过 Command Palette 完成：

- Open Project；
- New Goal；
- Switch Goal；
- Add Requirement Evidence；
- Show Design Changes；
- Open Decision；
- Open Engineering Panel；
- Run Validation；
- Open in IDE；
- Attach File / Screenshot / Log；
- Show Background Tasks；
- Open Delivery。

Command Palette 是效率工具，不改变产品对象和 Authority。

---

## 15. Workspace Preset

### Product / Project Lead

突出 Goal、Decision、Delivery、Acceptance。

### Technical / Architecture Lead

突出 Design、Decision、Review、Diff、Evidence。

### Engineer

突出 Work、Terminal、Build/Test、Device、Change、Evidence。

Preset 只改变默认布局，不改变责任和 Authority。

---

## 16. Slice 0 最小 Desktop 工作面

物理上可以收敛为四个主面：

1. Home / Project；
2. Goal / Design；
3. Engineering；
4. Delivery / Acceptance。

Decision 可以作为独立 Workbench / Drawer；Assistant 与 Bottom Panel 贯穿。

不可省：

- Project 长期存在；
- Goal != Chat Session；
- Current Understanding；
- Current Design Baseline；
- Background Continuity；
- ordinary REWORK 不打断 Human；
- Evidence 可追溯；
- real Delivery；
- Human Product Acceptance。

---

## 17. 当前 Prototype

正式高保真工作面目录：

`docs/assets/prototype/desktop/`

当前包含：

- Home；
- Onboarding；
- Goal / Design；
- Engineering；
- Decision；
- Delivery；
- Background Continuity；
- Multi-window；
- Interactive Motion Prototype source。

Motion 设计：`hyagent-desktop-motion-prototype-v1.md`。

Desktop Usage Gate：`desktop-usage-gate-v1.md`。

在该 Gate PASS 前，内部技术架构继续 HOLD。
