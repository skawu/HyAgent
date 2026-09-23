# HyAgent Desktop 产品宣传 / 演示视频 V3

> 状态：HUMAN REVIEW CANDIDATE  
> 目的：用真实 Desktop 用户态和动态产品操作，让第一次看到 HyAgent 的 Human / 用户理解它与普通 Agent 的区别和产品力。  
> 约束：不夸张宣传，不为宣传视频发明第二套 UI，不把目标产品形态伪装成已经全部工程实现。

---

## 1. 视频定位

V3 不是“概念广告片”，也不是静态截图轮播。

它是：

> **基于当前已通过 Desktop Usage Gate 的目标产品原型制作的动态产品演示宣传视频。**

视频必须让观众在前 20 秒内理解：

- HyAgent 是正式桌面产品；
- Project 是长期工程环境；
- Local 模式不依赖中央 Server；
- 本地源码 / Build / Test / Device 可以留在工程师机器上；
- Chat 不是产品中心。

---

## 2. 核心差异

视频只宣传已经进入产品设计基线的差异：

### 普通 Agent 常见心智

`Session → Prompt → Task → Response`

Human 经常继续承担：

- 解释项目上下文；
- 拆技术任务；
- 告诉 Agent 下一步；
- 在多个工具之间搬运结果；
- 判断“Task 都完成了为什么产品还不对”。

### HyAgent 心智

`Project → Goal → Design → Engineering → Decision → Delivery → Acceptance`

HyAgent 负责人持续承担：

- 需求理解；
- Design Baseline；
- 工程方案；
- Executor 组织；
- 普通 REWORK；
- Evidence Review；
- Delivery 综合。

Human 主要承担：

- 提出真实目标；
- 纠正理解；
- 关键取舍；
- 最终产品验收。

---

## 3. 目标时长

约 2 分 20 秒。

视频节奏不追求“快剪炫技”，优先保证用户能看清真实工作方式。

---

## 4. 正式分镜

### S1 · Desktop Home

目标：第一眼建立 Desktop-first 产品身份。

画面：

- 原生 HyAgent Desktop 窗口；
- Project 列表；
- Decision；
- Waiting Acceptance；
- Active Goals；
- Local Runtime Ready。

旁白重点：

> HyAgent 不是把聊天窗口做得更复杂，而是把软件工程工作本身变成一个持续的桌面工作空间。

### S2 · Local Project / Onboarding

目标：解释为什么 Desktop 而不是纯 Web。

画面：

- 打开 / 拖入本地工程；
- 自动发现 Repo / Qt / CMake / Ninja / Build / Test / Device / IDE；
- 安全边界；
- Source stays local；
- Local Runtime。

旁白重点：

> 本地模式不要求中央服务器，源码也可以始终留在本机。

### S3 · Goal / Understanding / Design Baseline

目标：体现 HyAgent 不是 Prompt → Task。

画面：

- Human 原始需求；
- Current Understanding；
- Design Baseline；
- Scenario / Compatibility / Acceptance。

旁白重点：

> HyAgent 不会立刻生成一串任务，而是先形成可追溯的当前理解和 Design Baseline。

### S4 · Engineering / REWORK

目标：体现负责人持续工作，Human 不做 continue button。

画面：

- Engineering Workbench；
- Build/Test；
- FAIL；
- Owner REWORK；
- Diff；
- Evidence；
- 再验证 PASS。

旁白重点：

> 普通工程失败由负责人继续组织 REWORK，不需要 Human 一次次点击继续。

### S5 · Human Decision

目标：体现 Human 打断是稀缺资源。

画面：

- Schema compatibility Decision；
- A / B options；
- Design impact；
- Evidence；
- Owner recommendation。

旁白重点：

> 只有真正改变产品范围、兼容策略、长期架构或风险边界的问题才进入 Decision Center。

### S6 · Real Delivery / Acceptance

目标：证明 HyAgent 交付的是产品结果，不是 Task summary。

画面：

- Huayan Designer Target Preview；
- 实例；
- Binding；
- Action；
- 可编辑；
- Goal 对照；
- Human Acceptance。

旁白重点：

> Human 先体验真实产品结果，然后再看 Engineering Acceptance 和 Evidence。

### S7 · Background Continuity

目标：体现责任不依赖窗口 Session。

画面：

- 关闭主窗口；
- Background Task 继续；
- transient failure 自动处理；
- Delivery Ready 通知；
- 重开恢复 Goal / Design / Evidence / Layout。

旁白重点：

> 恢复的是 Project、Goal、Design、Evidence 和工作区，而不是一段需要重新解释的聊天记录。

### S8 · Multi-window / Team

目标：解释 Desktop-native 能力和 Team 形态。

画面：

- Preview Detach；
- 第二显示器；
- 主窗口继续 Design / Evidence；
- Team 两个 Desktop；
- Engineer Local Runtime；
- Optional Shared Service。

旁白重点：

> Team 仍以 Desktop 为正式入口；共享服务提供协作，但源码、Build 和设备仍可留在本地。

### S9 · Closing Differentiation

最终表达：

> 普通 Agent 往往围绕一次 Session、Prompt 和 Task 工作；HyAgent 围绕长期 Project、完整 Goal、当前 Design、真实 Engineering、关键 Decision 和最终 Delivery 持续负责。

结尾不得宣传“完全自动研发”或“替代工程师”。

---

## 5. 视觉硬约束

- 画面明确是 Desktop，不出现浏览器地址栏；
- 正式页面来自当前 Desktop Prototype / Workbench V2；
- Chat / Assistant 不占主视觉；
- 状态语义与产品文档一致；
- Product Preview 必须来自目标产品高保真原型；
- Motion 来自真实 Tab / Dock / Split / Cursor / Build / Decision / Background / Window 行为；
- 不允许 PPT 式静态截图依次淡入；
- 不使用无法证明的自动化率、性能数字或效率倍数；
- 画面需要标识“目标产品形态 / 产品设计演示”，避免被误解为当前全部能力已实现。

---

## 6. 中文旁白正式稿

> HyAgent，不是把聊天窗口做得更复杂，而是把软件工程工作本身变成一个持续的桌面工作空间。
>
> 用户从 HyAgent Desktop 进入自己的项目。Project 是长期工程环境，源码、构建、测试、设备和本地工具都在这里被理解和连接；本地模式不要求中央服务器，源码也可以始终留在本机。
>
> 当 Human 提出一个目标，HyAgent 不会立刻生成一串任务。它先保留原始需求，形成当前理解，再沉淀成可追溯的 Design Baseline。Human 可以随时看到：我最初说了什么，系统现在怎么理解，产品最终准备怎么做。
>
> 进入工程阶段后，Build、Test、Agent、设备和 Evidence 都围绕同一个 Goal 工作。普通失败由负责人继续组织 REWORK，不需要 Human 一次次点击“继续”。只有真正改变产品范围、兼容策略、长期架构或风险边界的问题，才进入 Decision Center，请 Human 决定。
>
> 工程结果通过负责人 Review 以后，HyAgent 不是先展示完成了多少任务，而是把真实产品、真实设备或真实运行结果放到 Delivery 前面，让 Human 直接体验，然后完成最终验收。
>
> HyAgent Desktop 还支持后台连续工作。主窗口关闭后，已经授权的长任务可以继续；重新打开时，恢复的是 Project、Goal、Design、Evidence 和工作区，而不是一段需要重新解释的聊天记录。
>
> 在多窗口和团队场景里，正式入口仍然是 Desktop。共享服务可以提供协作，但每个工程师的源码、构建和设备仍可以留在自己的本地 Runtime。
>
> 这就是 HyAgent 与普通 Agent 的核心区别：普通 Agent 往往围绕一次 Session、一次 Prompt、一个 Task 工作；HyAgent 围绕长期 Project、完整 Goal、当前 Design、真实 Engineering、关键 Decision 和最终 Delivery 持续负责。它不是替 Human 做所有决定，而是让 Human 把精力放回真正重要的目标、取舍和验收。

---

## 7. Gate

V3 只有在满足以下条件时才可以提交 Human Review：

- 动态而非静态图片视频；
- Desktop-first 清晰；
- Requirement → Design 清晰；
- 普通 REWORK 不打断 Human；
- Decision 原因清晰；
- Delivery 是真实目标结果；
- Background / Multi-window / Team 有动态证明；
- 中文讲解与画面语义一致；
- 没有夸张宣传；
- 没有宣传 UI 与产品 UI 分裂。

当前：**HUMAN REVIEW CANDIDATE**。