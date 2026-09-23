# HyAgent Desktop 高保真原型 Review V1

> 状态：**REWORK / VISUAL BASELINE FOR MOTION PROTOTYPE**  
> 上游：`hyagent-desktop-product-design-v1.md`  
> 目的：检查第一轮 Desktop 高保真工作面是否已经真实体现 HyAgent 的产品愿景，而不是只像一个“高级 IDE + Chat”。

---

## 1. 已形成的视觉工作面

- `docs/assets/prototype/desktop/hyagent-desktop-home-v1.svg`
- `docs/assets/prototype/desktop/hyagent-desktop-goal-design-v1.svg`
- `docs/assets/prototype/desktop/hyagent-desktop-engineering-v1.svg`
- `docs/assets/prototype/desktop/hyagent-desktop-delivery-v1.svg`

这些页面已经统一使用：

- 原生桌面窗口语义；
- Activity Rail；
- Project/Goal Context；
- Main Workbench；
- Context/Assistant；
- Bottom Engineering Panel；
- Local Runtime / Background 状态。

---

## 2. 第一轮已经证明的产品特征

### 2.1 Chat 不再是产品中心

Chat 被收敛在右侧 Context / Assistant，主区域始终属于 Project / Goal / Design / Engineering / Delivery。

### 2.2 Human 首页不是 Agent 监控台

Home 优先显示：Decision、Acceptance、Goal 场景进度、后台异常摘要，不显示 Worker 列表和 Agent 对话流。

### 2.3 Goal 页面可以看出 HyAgent 的核心差异

第一屏同时出现：

- Human 原始需求；
- HyAgent 当前理解；
- Current Design Baseline；
- 用户场景进度；
- Current Decision / Risk。

这比“一个 Prompt → 一个 Task 列表”更接近产品愿景。

### 2.4 Engineering 页面体现 Owner / Executor / Evidence 分层

Build FAIL 不直接打断 Human；页面明确显示：

- 为什么 REWORK；
- 当前 mutation boundary；
- Change / Diff；
- Validation；
- Evidence；
- 为什么负责人可以继续而不请求 Human。

### 2.5 Delivery 回到真实结果

Delivery 第一屏是目标设备/产品 Preview，再展示 Goal 对照和工程可信度；Human 可以直接 Accept / Reject。

---

## 3. 当前仍不允许称为最终高保真基线的原因

### P0-1：Onboarding 还没有独立视觉工作面

桌面产品的第一印象非常重要，必须把：

`打开目录 / 拖入工程 → 本地环境发现 → 理解预览 → 安全边界 → 进入项目`

做成真正的 Desktop onboarding，而不是沿用 Web 表单心智。

### P0-2：Decision Center 还缺完整视觉

需要真实表现：Design/Preview 与 Decision 并排，说明为什么 Desktop 对复杂决策优于轻量通知卡片。

### P0-3：Background Continuity 还没有可视化证明

需要 Motion Prototype 证明：

`关闭主窗口 → Tray/Background Runtime 继续 → Build/Test/REWORK 完成 → 系统通知 → 重开恢复原 Layout/Goal`

### P0-4：多窗口 / 第二显示器能力还没有演示

这是 Desktop-first 的重要产品力，不能只写在文档里。

至少需要演示一次：

- 主屏 Goal / Design；
- 副窗口真实产品 Preview 或 Device Screen；
- 两者共享同一 Goal Context。

### P0-5：Project Tree 和本地工程关系还需要更自然

当前视觉仍带有较强 Dashboard/IDE 结构感。下一轮要减少“所有东西都是导航项”的感觉，强化：

- Project 长期环境；
- Goal 当前工作对象；
- Engineering Panel 是按需展开；
- 文件树只在需要代码/文件上下文时出现。

---

## 4. 下一轮 Motion Prototype 必须展示的连续行为

1. Windows/Linux 桌面点击 HyAgent Desktop；
2. Home 恢复上次 Project / Layout；
3. 拖入或打开本地工程；
4. Onboarding 自动发现本地 Qt/CMake/Build/Test/Device；
5. 新建 Goal；
6. Human 输入自然语言需求；
7. Current Understanding 动态形成；
8. Design Baseline 展开；
9. Engineering Panel 出现真实 Build；
10. Build FAIL → Owner REWORK，不弹 Human；
11. 第二次 Build/Test PASS；
12. Decision 出现，Human 打开并做一次真正业务/产品取舍；
13. Delivery 打开真实目标产品/设备 Preview；
14. Human Accept；
15. 第二个场景演示主窗口关闭、后台继续、通知、重开恢复。

---

## 5. 对宣传视频的约束

宣传视频 V3 不能再单独设计一套“宣传 UI”。

正式顺序：

`Desktop Product Design → High-fidelity Prototype → Motion Prototype → Reference Case Walkthrough → Promo Video V3`

V3 只允许使用已通过用户态原型 Gate 的页面、交互和状态。

---

## 6. 当前结论

**REWORK，但方向稳定。**

Desktop-first 产品形态没有发现需要回退的问题；当前缺口集中在：

- Onboarding；
- Decision；
- Background Continuity；
- Multi-window / Multi-monitor；
- 连续 Motion 验证。

内部技术架构和技术选型继续 HOLD。
