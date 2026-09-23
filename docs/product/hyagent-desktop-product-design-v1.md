# HyAgent Desktop 产品设计 V1

> 状态：**P0 / DESKTOP-FIRST / ACTIVE**  
> 上游：`hyagent-product-design-v1.md`、`product-form-factor-and-runtime-topology.md`  
> 目的：把“HyAgent 是桌面工作型产品”真正落到用户看到、操作和长期工作的产品形态，而不是停留在 Web 页面改成桌面壳。  
> 约束：内部技术架构与技术选型继续 HOLD；本文先定义用户态、工作区、窗口、交互和真实工程使用方式。

---

## 1. 产品形态一句话

> **HyAgent Desktop 是面向真实软件工程的智能工作台：Project 是长期环境，Goal 是工作中心，Design 保持目标一致，Engineering Panel 连接真实工程环境，Chat 只是辅助交互，Delivery 回到真实产品验收。**

用户不是“打开一个 Agent”，而是“打开自己的工程项目”。

---

## 2. Desktop 的第一原则

HyAgent Desktop 不能成为：

- ChatGPT / Copilot 的桌面壳；
- 一个巨大的聊天窗口；
- 一个 GitHub Issue Dashboard；
- 一个 Agent 列表 / Worker 控制台；
- 一个只把 Web 页面嵌进桌面窗口的包装层。

Desktop 必须真正利用桌面工作环境：

- 本地文件系统；
- 多窗口 / 多显示器；
- 拖拽；
- 快捷键和 Command Palette；
- Terminal / Build / Test / Device；
- Diff / Preview / Evidence 并排；
- 系统通知；
- Background Tasks；
- 工作区布局恢复；
- Native credential / secret；
- 本地离线和本地模型；
- IDE / Editor / Toolchain / Device 深度连接。

---

## 3. 主窗口信息架构

Desktop 主窗口采用五区结构，但不是固定像素布局。

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ Title / Project / Goal / Command / Sync / Background / Notification / User   │
├──────┬───────────────┬───────────────────────────────────────┬───────────────┤
│ Rail │ Project Tree  │               Main Workbench          │ Context /     │
│      │               │                                       │ Assistant     │
│ Home │ Goals         │ Goal / Design / Decision / Delivery   │               │
│ Proj │ Files         │ Preview / Diff / Review               │ Chat          │
│ Goal │ Facts         │                                       │ Facts         │
│ Dec. │ Devices       │                                       │ Skills        │
│ Del. │               │                                       │ Evidence      │
├──────┴───────────────┴───────────────────────────────────────┴───────────────┤
│ Bottom Panel: Terminal | Build | Test | Device | Logs | Evidence | Tasks    │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 3.1 Activity Rail

负责切换产品责任面，而不是 Agent 角色：

- Home；
- Project；
- Goals；
- Decisions；
- Delivery；
- Engineering；
- Search / Command；
- Settings。

### 3.2 Project Tree

随当前责任面变化，可展示：

- Goals；
- Project Facts；
- Repository / File；
- Runtime / Device；
- Evidence；
- Professional Capability。

它不是永远固定的文件树。

### 3.3 Main Workbench

这是产品中心，显示：

- Goal Overview；
- Requirement / Understanding；
- Design Baseline；
- Scenario Progress；
- Decision；
- Review；
- Delivery；
- Preview / Diff / Device Result。

### 3.4 Context / Assistant

右侧辅助区回答：

- 为什么这样理解；
- 为什么这样设计；
- 当前使用了哪些 Project Facts / Skill；
- 当前 Evidence 支持什么结论；
- 补充需求；
- Chat / Explain。

**Chat 在这里，而不是占据整个产品。**

### 3.5 Bottom Engineering Panel

需要时展开：

- Terminal；
- Build；
- Test；
- Device；
- Logs；
- Background Tasks；
- Evidence；
- Problems。

普通产品负责人默认可以收起；工程师可以长期固定展开。

---

## 4. Home：不是 Dashboard，而是工作入口

用户打开 HyAgent Desktop 后，5 秒内应知道：

1. 有什么真正需要我处理；
2. 什么已经可以验收；
3. 哪些 Goal 正在持续推进；
4. 后台有没有异常；
5. 我怎样开始一个新的 Goal。

Home 主区域：

- **需要我决定**：只展示高价值 Decision；
- **等待我验收**：可直接进入 Delivery；
- **继续工作**：最近 Project / Goal；
- **正在推进**：按用户场景展示，而不是 Task 数量；
- **后台活动**：压缩为少量有意义状态；
- **最近交付**。

顶部 Primary Action：`提出新目标`。

次要入口：`打开本地项目`、`加入团队项目`。

---

## 5. Project Onboarding：桌面端必须比 Web 更自然

### 5.1 第一次打开本地工程

用户可以：

- 从最近项目打开；
- 原生目录选择；
- 把工程目录直接拖入 HyAgent；
- 从 Git Provider Clone；
- 从已有 Team Project 关联本地工作副本。

### 5.2 自动理解过程

HyAgent Desktop 在后台发现：

- Product / docs；
- repository / module；
- build / test；
- toolchain；
- runtime / device；
- accepted decision / rule；
- security boundary；
- local credential / provider capability。

用户看到的是“理解预览”，而不是扫描日志。

### 5.3 Desktop 特有体验

- 发现本地编译器 / SDK / Qt / CMake / Ninja；
- 发现串口 / USB / ADB / SSH / target；
- 发现 IDE/editor；
- 允许拖入设计文档、截图、日志；
- 可以直接打开原文件位置；
- 可以调用系统凭证存储；
- 所有敏感项默认说明是否会离开本机。

### 5.4 完成不是“保存设置”

Primary Action：`进入项目并开始工作`。

---

## 6. Goal / Design Workspace：HyAgent Desktop 的核心竞争力页面

Goal Workspace 默认采用“目标理解 + Design + 场景进展”的工作方式，不先展示 Task。

### 6.1 Header

- Project；
- Goal；
- Accountable Owner；
- 当前阶段；
- 当前风险；
- Delivery Readiness；
- Background status。

### 6.2 Human Intent vs Current Understanding

顶部形成明确双栏：

**Human 原始需求**

- 原始输入；
- 后续补充；
- Screenshot / File / Prototype。

**HyAgent 当前理解**

- 真正问题；
- Target User；
- Current → Desired State；
- Success Criteria；
- Constraints。

操作：

- `理解有偏差`；
- `补充需求`；
- `查看本轮变化`。

### 6.3 Design Baseline

不显示超长 Markdown，而以结构化设计工作面呈现：

- 用户场景；
- Scope / Non-goals；
- 关键行为；
- 关键对象；
- Compatibility；
- Human Acceptance；
- Open Decision / Unknown。

Human 可以切到 `Design Document` 看正式文档；Owner 可以切到 `Impact` 看影响协调。

### 6.4 Scenario Progress

进展按完整用户场景展示：

- 已完成；
- 验证中；
- REWORK；
- Blocked；
- Waiting Decision。

Task 数量只在 Engineering Drill-down 中出现。

---

## 7. Engineering Workspace：不是另一个 IDE，但能真正工作

HyAgent 不需要复制一个完整 IDE，而是要把“工程事实与执行”嵌入 Goal 上下文。

### 7.1 典型布局

- 左：Work / Action / Change 层级；
- 中：Diff / Source Reference / Validation / Preview；
- 右：Action Boundary / Context / Evidence；
- 下：Terminal / Build / Test / Device / Logs。

### 7.2 与外部 IDE 的关系

允许两种方式同时存在：

**内嵌工作**

适合 Review、Diff、小规模编辑、Terminal、日志、测试和设备操作。

**外部 IDE 深度开发**

用户可以 `Open in IDE`，HyAgent 保留当前 Goal / Work / Boundary / Evidence 上下文。

外部 IDE 不是绕过 HyAgent；它是一个专业 Executor 环境。

### 7.3 Engineering Panel 的价值

Human 不需要在 IDE、Terminal、Browser、Chat、Issue、CI 之间人工搬运结果。

HyAgent 负责把这些真实观察重新组织进当前 Goal。

---

## 8. Decision Center：桌面端应突出“稀缺性”

Decision Center 不做成通知列表。

每个 Decision 占据充分空间，必须显示：

- 问题；
- 为什么现在必须决定；
- 受影响场景；
- 选项；
- 用户影响；
- Scope / Compatibility / Risk；
- Owner Recommendation；
- Evidence / Preview（如有）。

Desktop 可以让用户把 Decision 与 Design / Preview 并排打开。

普通 Build/Test/REWORK 不进入这里。

---

## 9. Delivery & Acceptance：必须让 Human 直接体验结果

Delivery 页面第一屏优先显示真实结果，而不是工程统计。

### 9.1 Result Surface

可以是：

- 内嵌 Preview；
- 目标应用窗口；
- Device / Remote Screen；
- Before / After；
- Screenshot / Video；
- Performance trace；
- Diagnostic result。

Desktop 特别适合把 `Goal / Acceptance` 与真实应用窗口并排。

### 9.2 Acceptance Surface

- 原始 Goal；
- Current Accepted Design；
- 完成场景；
- Non-goals；
- Known Limitation；
- Remaining Risk；
- Engineering Acceptance。

Human Primary Actions：

- `验收通过`；
- `不通过并反馈`。

Secondary：

- `提出范围变更`；
- `暂不验收`。

---

## 10. Background Tasks 与前后台关系

关闭主窗口不能自动等于停止工程工作。

### 10.1 用户显式控制

关闭主窗口时，如果存在运行任务：

- `继续后台运行`；
- `完成当前安全步骤后暂停`；
- `停止全部运行任务`。

产品记住用户默认偏好，但高风险设备/部署动作可以要求明确确认。

### 10.2 Tray / Notification

系统 Tray 只提供高价值状态：

- HyAgent Background Runtime 状态；
- Running Goal 数量；
- 真正的 Decision；
- Delivery Ready；
- 高风险 Failure。

普通 test retry 不通知 Human。

### 10.3 重启恢复

再次打开 Desktop：

- 回到上次 Project / Goal；
- 恢复 Workspace Layout；
- 显示后台期间发生的关键变化；
- 不要求 Human 阅读一段聊天总结。

---

## 11. 多窗口与多显示器

Desktop-first 的价值必须真正体现在多窗口。

允许将以下工作面独立弹出：

- Design Document；
- Preview / Target App；
- Diff / Review；
- Terminal / Log；
- Device Screen；
- Decision；
- Delivery / Acceptance。

典型双屏：

- 主屏：Goal / Design / Engineering；
- 副屏：目标应用 / Device / Runtime / Logs。

窗口之间共享同一个 Project / Goal Context，不要求重复选择。

---

## 12. Command Palette 与键盘工作流

HyAgent Desktop 面向高频工程工作，必须提供 Command Palette。

例如：

- `Open Project`；
- `New Goal`；
- `Switch Goal`；
- `Add Requirement Evidence`；
- `Open Decision`；
- `Show Design Changes`；
- `Open Engineering Panel`；
- `Run Validation`；
- `Open in IDE`；
- `Attach File / Screenshot / Log`；
- `Show Background Tasks`；
- `Open Delivery`。

快捷键属于后续交互设计，不在此冻结具体组合键。

---

## 13. 角色差异通过 Workspace Preset 体现

不为每种角色做完全不同产品。

### Product / Project Lead Preset

突出：Goal、Decision、Delivery、Acceptance。

### Technical / Architecture Lead Preset

突出：Design、Decision、Review、Diff、Evidence。

### Engineer Preset

突出：Work、Terminal、Build/Test、Device、Change、Evidence。

用户可以自定义 Layout，责任和 Authority 不由 UI Preset 决定。

---

## 14. Local / Team / Enterprise 在 Desktop 上保持同一心智

### Local

Desktop + Local Background Runtime；无需中央 Server。

### Team

Desktop 连接 Shared Service，同步 Project / Goal / Design / Decision / Review / Delivery；本机继续保留 source / build / device。

### Enterprise

还是同一个 Desktop 产品，但连接私有 Shared Service、企业 Identity / Policy / Audit / Remote Runtime。

**不能出现“Local 是 Desktop，Team 变 Web”的产品分裂。**

---

## 15. Slice 0 Desktop 最小产品面

Slice 0 不需要一次做完整 9 页面。

可以物理收敛成 4 个主工作面：

1. **Home / Project**；
2. **Goal / Design**；
3. **Engineering**；
4. **Delivery / Acceptance**。

Decision 以抽屉/独立工作面方式出现；Assistant 在右侧；Bottom Panel 贯穿。

但下面这些体验不可省：

- Project 长期存在；
- Goal 不是 Chat Session；
- Current Understanding 可见；
- Design Baseline 可见；
- Background Task 独立于窗口；
- 普通 REWORK 不打断 Human；
- Engineering Evidence 可下钻；
- Delivery 先展示真实结果；
- Human Acceptance 独立存在。

---

## 16. 高保真原型 V1 必须证明什么

原型不能只是漂亮静态页面。必须能模拟：

1. 从 OS 桌面启动 HyAgent；
2. 打开本地 Project；
3. 新建 Goal；
4. Human 输入需求；
5. Current Understanding / Design Baseline 形成；
6. 场景进展推进；
7. Bottom Panel 出现 Build FAILED；
8. 系统自行进入 REWORK，不弹 Human；
9. Build / Test 重新 PASS；
10. 真正 Decision 出现在 Decision Center；
11. Human 选择后继续；
12. Delivery 页面打开真实产品 Preview；
13. Human Acceptance；
14. 主窗口关闭，Background Runtime 继续；
15. 重开后恢复 Project / Goal / Layout。

只有原型能把这条路径完整走通，才进入最终宣传视频 V3。

---

## 17. 当前下一步

按以下顺序推进：

1. 建立 Desktop 视觉设计基线；
2. 产出 Home、Goal/Design、Engineering、Delivery 四个 1920×1080 高保真工作面；
3. 补 Onboarding / Decision 关键弹层；
4. 做可操作/可动的 Motion Prototype；
5. 用 Huayan Feature Goal 和 HyRemoteView Bug Goal 各走一次；
6. 通过 Desktop Usage Gate；
7. 再生成宣传视频 V3；
8. 最后才允许内部技术架构继续。
