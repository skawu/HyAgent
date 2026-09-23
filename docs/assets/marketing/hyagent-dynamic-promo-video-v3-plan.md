# HyAgent 动态宣传视频 V3 计划

> 状态：**WAITING FOR PRODUCT FORM-FACTOR DECISION**  
> 上游：`docs/product/product-form-factor-and-runtime-topology.md`  
> 目标：在 V2 已经证明“需要真正动态演示”的基础上，进一步让 Human 一眼看清 HyAgent 是怎样的产品、通过什么终端使用、后台如何持续工作，以及它为什么不是普通 Chat/Coding Agent。

---

## 1. V2 暴露的问题

V2 已经从“静态图轮播”升级为动态 UI，但仍有三类关键不足：

1. **产品宿主环境不明确**：Workspace 悬浮在画面中，看不出是浏览器、桌面客户端还是 SaaS；
2. **后台连续性没有被演示**：没有证明浏览器关闭以后 Build/Test/REWORK 仍能继续；
3. **Local / Team 的关系不清楚**：用户看不到本地源码/设备与团队共享 Workspace 怎样同时存在。

这会让视频无法回答最基本的问题：

> “我买/部署 HyAgent 后，到底在哪里打开它，是否需要服务器？”

---

## 2. V3 的产品表达目标

如果 Human 确认推荐形态，V3 必须明确表达：

> **HyAgent 的主要用户界面是 Web Workspace；真实工程执行由 Local Runtime 承担；个人模式不依赖中央服务器；团队/企业模式增加共享 HyAgent Server；Desktop Shell 只是可选增强入口。**

视频不是讲系统架构，而是通过实际使用让用户自然理解这件事。

---

## 3. V3 动态分镜

| 时间 | 用户看到的真实环境 | 动态内容 | 要证明的产品事实 |
| --- | --- | --- | --- |
| 0–8s | Windows/Linux 桌面 | 用户点击 HyAgent 图标；托盘出现 `Local Runtime Ready`；浏览器自动打开 Workspace | HyAgent 本地安装后使用，主工作面是浏览器 |
| 8–18s | Browser / Local Mode | 地址栏/产品状态明确“本地模式”；页面显示 `源码留在本机` | Local 不依赖中央服务器 |
| 18–34s | Project Onboarding | Browser 中扫描 Project；右侧 Local Runtime 动态读取 Repo/Build/Test/Device | 浏览器负责体验，本地 Runtime 负责真实工程访问 |
| 34–52s | Goal Workspace | Human 输入目标；当前理解、用户场景、Design Baseline 动态生成并可修改 | 不从 Prompt 直接跳 Task |
| 52–70s | Browser + Background Runtime | Human 切换/关闭浏览器；后台状态继续 Build FAILED → REWORK → Build PASS；托盘/系统通知更新 | HyAgent 责任不依赖前台 Session |
| 70–82s | Browser Reopen | 用户重新打开 Workspace；Goal 自动恢复，场景进度已更新 | Goal/Owner continuity |
| 82–96s | Team Mode | 画面切换到另一台机器：产品负责人仅用浏览器处理一个 Decision；工程师机器 Local Runtime 在线 | Team 共享语义，但源码可以仍留工程师本地 |
| 96–112s | Delivery & Acceptance | Browser 打开真实产品结果/Demo；Human 验收；Evidence 下钻作为辅助 | 先体验结果，再看工程证据 |
| 112–122s | 三层产品形态 | 动态收束为 Web Workspace / Local Runtime / Optional Team Server | 清晰回答 Web/桌面/服务器关系 |
| 122–130s | HyAgent vs ordinary Agent | 普通 Agent：Session/Prompt/Task；HyAgent：Project/Goal/Design/Decision/Delivery + persistent runtime | 区别来自责任模型和长期工程闭环 |

---

## 4. 画面细节必须升级

V3 不允许使用“抽象卡片滑入”替代真实产品演示。

需要做到：

- 有明确 OS 桌面、窗口边框、浏览器标签页、地址栏和产品导航；
- 鼠标移动和点击符合真实操作路径；
- 页面转场不是 PPT 式淡入淡出，而是产品页面导航、抽屉、弹层、进度更新；
- Project 扫描要表现真实来源：Repo、CMake/Build、Test、Device，而不是泛化“扫描中”；
- Browser 关闭后，必须继续表现后台 Runtime 的真实状态变化；
- Team Mode 必须明确是另一台机器/另一个 Human，而不是同一页面换标签；
- Delivery 必须呈现“真实目标产品结果”，不能只显示一个绿色 PASS；
- Evidence / Task / Action 只作为下钻层，不抢主画面；
- 所有状态和术语与正式产品设计一致。

---

## 5. 旁白结构

旁白不再从“很多 Agent……”直接开始抽象对比，而先让用户理解产品形态：

1. “安装 HyAgent 后，本机会启动本地工程 Runtime，主要工作空间通过浏览器打开。”
2. “在个人模式下，项目事实、源码、构建和设备都可以留在本机，不需要中央服务器。”
3. “Human 在浏览器里围绕 Project 和 Goal 工作，Runtime 在后台持续完成真实工程动作。”
4. “浏览器关闭并不意味着 Goal 停止；负责人和已授权执行可以继续。”
5. “团队模式增加共享 Server，产品负责人可以只用浏览器，工程师机器继续通过 Local Runtime 提供源码和设备能力。”
6. 最后再说明与普通 Agent 的差异。

---

## 6. V3 验收标准

V3 只有同时满足下面条件才允许交付：

- 第一次观看的人在 20 秒内能回答“这是浏览器产品还是桌面产品”；
- 能回答“个人使用是否需要中央服务器”；
- 能回答“为什么还需要 Local Runtime”；
- 能看到浏览器关闭后后台继续工作；
- 能看到 Team 模式中浏览器用户与本地工程 Runtime 的关系；
- 能理解 Human 不需要管理底层 Agent/Task；
- 能理解最终 Delivery 必须回到真实产品结果；
- 没有夸张能力宣传；
- 视频与产品形态正式决策完全一致。

在产品形态 Human Decision 关闭前，不制作最终 V3 成片，避免再次用视频反向冻结错误产品形态。
