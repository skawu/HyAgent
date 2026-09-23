# HyAgent 动态宣传视频 V3 计划

> 状态：**DESKTOP-FIRST REWORK / ACTIVE**  
> 上游：`docs/product/product-form-factor-and-runtime-topology.md`  
> 目标：通过真正的桌面产品演示，让 Human 和用户一眼看清 HyAgent 是一个专业软件工程桌面工作台，而不是 Web Chat、浏览器控制台或静态概念演示。

---

## 1. V3 为什么必须重做

V2 虽然已经有真实运动，但产品宿主环境不明确，仍然像“悬浮 UI”。

Human 已明确否决 Web-first 方案，并确定：

> **HyAgent 的正式用户入口是桌面客户端。Web 适合轻量聊天和查看，不应该定义专业工作体验。**

因此 V3 不再优化旧构图，而是整体重做产品叙事。

---

## 2. V3 要让观众在前 15 秒知道什么

第一次观看的人必须立刻理解：

- 这是一个安装在 Windows/Linux 开发机上的 **HyAgent Desktop**；
- 它不是聊天网页，而是软件工程 Workspace；
- 用户打开本地 Project 后围绕 Goal 工作；
- Local Runtime 在后台连接源码、Build/Test、IDE、设备和工具；
- 个人模式不依赖中央服务器。

---

## 3. 视频核心产品结构

主画面始终来自真实桌面软件心智：

```text
HyAgent Desktop
├── Project / Goal 导航
├── 中央工作区
│   ├── Goal
│   ├── Design
│   ├── Decision
│   ├── Review
│   └── Delivery
├── 右侧 Context / Assistant
│   ├── Chat
│   ├── Project Facts
│   ├── Skills
│   └── Evidence
└── 底部 Engineering Panel
    ├── Terminal
    ├── Build
    ├── Test
    ├── Device
    ├── Logs
    └── Background Tasks
```

Chat 只占一个辅助区域，绝不占据整个屏幕。

---

## 4. V3 动态分镜

| 时间 | 场景 | 真正动态内容 | 要证明的产品事实 |
| --- | --- | --- | --- |
| 0–10s | Windows/Linux 桌面 | 用户点击 HyAgent Desktop 图标；原生窗口启动；最近项目、待决策、待验收卡片加载 | HyAgent 是桌面工作软件，不是网页 Chat |
| 10–24s | Project Onboarding | 用户把本地项目文件夹拖入窗口；Repo / CMake / Test / Device / Runtime 逐项被识别；左侧 Project Tree 建立 | Desktop 直接理解本地工程环境 |
| 24–42s | Goal Workspace | Human 在工作台输入目标；原始表达固定；当前理解、场景、Design Baseline 在中央多面板中形成 | 需求先被系统理解，不直接跳 Task |
| 42–58s | Design + Project Context | Design 页面与 Project Facts、代码/文件引用并排；用户拖入截图/文档；系统更新影响范围 | 桌面工作台能承载真正工程设计，而不是聊天记录 |
| 58–76s | Engineering Progress | 底部 Build 面板出现 FAILED；Owner 自动进入 REWORK；终端/Test 状态继续；随后 PASS；Human 区域保持“无需操作” | 普通工程失败不打断 Human |
| 76–88s | Background Continuity | 用户关闭主窗口；系统托盘显示 Background Task；Build/Test/Agent 继续；桌面通知提示阶段完成 | 前台窗口不是工程责任生命周期 |
| 88–100s | Workspace Restore | 用户重新打开 HyAgent Desktop；原 Project / Goal / Layout / Progress 恢复 | 长期 Project 与 Goal 可恢复 |
| 100–114s | Decision Center | 高影响 Decision 以桌面通知进入；打开后显示问题、选项、影响和 Owner 建议；用户做一次选择 | Human 注意力只用于真正重要的判断 |
| 114–132s | Delivery & Acceptance | 中央区域并排显示目标产品 Preview、Before/After、场景清单、Evidence；Human 操作真实结果后 Accept | 最终验收看产品，不看 Task 数量 |
| 132–146s | Team Mode | 第二台电脑也是 HyAgent Desktop；共享 Goal/Decision 已同步；工程师 A 本地 Device 在线，工程师 B 本地 Build 环境在线 | Team 仍然是 Desktop 产品，共享 Server 只是后台协作能力 |
| 146–158s | 产品力总结 | Desktop Workspace 缩放回全景：Project / Goal / Design / Decision / Delivery + Local Runtime + Optional Shared Service | 清楚说明产品形态和系统边界 |
| 158–170s | 普通 Agent vs HyAgent | 左侧普通 Agent 只有 Chat/Session/Task；右侧 HyAgent 为长期 Workspace + Project/Goal +真实工程环境 | 差异来自完整产品责任，而不是 Agent 数量 |

---

## 5. 必须体现的桌面产品能力

V3 至少真实展示以下 8 类桌面优势中的 6 类：

- 本地项目目录拖入/打开；
- 多面板 / Dock；
- Terminal / Build / Test；
- Project Tree / Files；
- 拖拽 Screenshot / File / Log；
- 系统通知；
- Tray / Background Task；
- Workspace Layout Restore；
- 多窗口或第二屏 Preview；
- Device 状态；
- Keyboard / Command Palette；
- Diff / Evidence 并排 Review。

目的是让用户真正看到：为什么这是桌面工作台，而不是网页换皮。

---

## 6. UI 细节要求

### 6.1 原生桌面感

必须有：

- Windows/Linux 桌面背景；
- 原生窗口边框/标题栏语义；
- Dock / Splitter；
- 左侧 Project Navigation；
- Tab；
- Command Palette；
- 状态栏；
- Tray / Notification。

不要求视觉模仿某个具体 OS，但必须明显不是 Browser chrome。

### 6.2 Workspace 不要像 Dashboard

Home 可以有卡片，但 Goal / Design / Delivery 必须像真正的生产力工作区：

- 信息密度更高；
- 支持并排对照；
- 支持编辑；
- 支持下钻；
- 有工作面板和工具面板；
- 有真实内容，不只用大标题和宣传语。

### 6.3 动画不使用 PPT 式转场

主要运动来自：

- 鼠标点击；
- 拖拽；
- Splitter 调整；
- Tab 切换；
- Dock 展开；
- Build/Test 日志滚动；
- 状态实时变化；
- Notification；
- Workspace restore；
- 实际产品 Preview 操作。

场景之间允许镜头切换，但不能靠整屏淡入淡出冒充“动态产品”。

---

## 7. 视频中的产品示例

继续使用 Huayan Designer Goal 作为真实 Feature 示例：

> 拖入模型组件后自动形成实例、绑定和默认动作，同时保持可编辑、自定义和旧工程兼容。

但 V3 中它应该表现为：

- HyAgent Desktop Goal Workspace 左侧显示原始需求；
- 中央 Design 面板展示用户场景和 Design Baseline；
- 右侧 Context 显示 Huayan Project Facts / Qt-QML Skill；
- 底部 Build/Test 显示真实工程进度；
- Delivery 阶段弹出/并排真实 Designer Preview；
- 用户在 Preview 中拖入组件，实例/绑定/动作真实形成；
- Human 点击 Accept。

这样视频才能把“HyAgent 工作台”和“被开发产品”区分开。

---

## 8. 中文旁白 V3 基线

旁白建议从实际产品使用开始，而不是先讲抽象愿景：

> “这是 HyAgent Desktop。它不是一个聊天窗口，而是长期连接真实软件项目的工程工作台。”
>
> “打开一个本地项目，HyAgent 会识别仓库、构建、测试、运行环境和设备。源码可以留在你的开发机上。”
>
> “当你提出一个 Goal，聊天只负责表达。负责人会把原始需求、当前理解、用户场景和 Design Baseline 放进同一个工作空间，让你随时知道系统有没有理解偏。”
>
> “工程开始后，Build、Test、Agent 和设备验证在后台持续推进。普通失败由负责人和执行者继续处理，不把 Human 变成调度员。”
>
> “即使关闭主窗口，已经授权的后台工作也可以继续。重新打开 HyAgent，Project、Goal、进展和工作布局都会恢复。”
>
> “真正影响产品范围、架构、安全或最终验收的事项，才进入 Decision Center。”
>
> “最终，Human 先体验真实产品结果，再查看设计对照、验证证据和已知限制，然后决定是否接受。”
>
> “这就是 HyAgent 与普通 Agent 的区别：Chat 只是入口，完整的软件工程 Workspace 才是产品。”

---

## 9. Team 模式怎样表达

Team 段不能变成系统架构 PPT。

画面使用两个 Desktop 实例：

- 产品/技术负责人电脑：Decision / Review / Delivery；
- 工程师电脑：Local Project / Build / Device；
- 两端共享同一个 Goal；
- 共享服务通过同步状态和一个小型后台连接图表达即可。

不在视频里展开数据库、RPC、消息队列或 Control Plane。

---

## 10. V3 验收标准

V3 只有同时满足下面条件才允许交付：

- 前 10–15 秒明确看出这是桌面客户端；
- 看得出 Chat 只是一个面板，不是产品全部；
- 看得出本地 Project / Build / Test / Device 与 HyAgent 在同一工作环境；
- 至少展示一次多面板专业工作流；
- 至少展示一次真实拖拽/窗口/Tab/Dock 交互；
- 看得到后台任务在主窗口关闭后继续；
- 重新打开后 Workspace 和 Goal 恢复；
- Decision 只出现一次高价值打断；
- Delivery 显示真实目标产品 Preview，而不是绿色 PASS 卡片；
- Team 模式仍然以 Desktop 为入口；
- 不宣传未实现的效率数字或“全自动开发”；
- 画面和旁白全部与 Desktop-first 正式产品形态一致。

---

## 11. 当前执行顺序

V3 在正式渲染前先完成：

1. Desktop 信息架构；
2. Home 高保真；
3. Project Onboarding 高保真；
4. Goal / Design 高保真；
5. Decision Center 高保真；
6. Engineering Panel 高保真；
7. Delivery / Acceptance 高保真；
8. Desktop motion prototype；
9. 再生成最终宣传视频。

不再先用临时 UI 直接合成视频。
