# HyAgent Desktop Motion Prototype V1

> 状态：ACTIVE / P0  
> 上游：`hyagent-desktop-product-design-v1.md`、`hyagent-desktop-prototype-review-v1.md`  
> 目标：把已形成的 Desktop 高保真工作面串成连续真实使用过程，验证 HyAgent Desktop 的工作型产品体验，而不是做宣传片特效。

---

## 1. Prototype 不是 Promo Video

Motion Prototype 的目标是验证产品是否真的应该这样用。

它必须：

- 使用正式 Desktop 页面；
- 保留真实窗口、Project、Goal、Engineering Panel；
- 使用真实 Huayan / HyRemoteView 场景；
- 动画来自实际交互，不来自抽象卡片飞入；
- 允许暴露不顺的交互并继续返工；
- 在通过 Usage Gate 前不追求宣传片节奏。

---

## 2. 主路径：Huayan Feature Goal

总时长建议 80–100 秒。

### S1 · OS Desktop → HyAgent Home

- 用户从 Windows/Linux 桌面启动 HyAgent；
- 原生窗口出现；
- 上次 Project / Layout 恢复；
- 状态栏显示 `Local Runtime ● 正常`；
- Home 中只有 Decision / Acceptance / Active Goals 等高价值信息。

验证：这是桌面工作产品，不是浏览器 Chat。

### S2 · Open Local Project / Onboarding

- 用户把 Huayan 工程目录拖入窗口；
- Onboarding 显示本地 Qt/CMake/Ninja/Repo/Device discovery；
- 源码外发状态清晰显示“留在本机”；
- 只对 `main / develop 哪个是 current` 这类高影响 Unknown 请求 Human。

验证：Desktop 对本地工程环境的天然连接。

### S3 · New Goal

Human 输入：

> “Designer 里拖进模型组件以后，希望实例、绑定和默认动作自动形成，第一次使用不要再配置一堆东西，但不能把模型和界面耦死。”

动作：

- 原始需求进入 Requirement Evidence；
- Current Understanding 在右侧形成；
- 不是立刻跳 Task list。

### S4 · Design Baseline

- Goal 页面切到 Design；
- 用户场景、Scope / Non-goals、Compatibility、Acceptance 出现；
- Assistant 可解释“为什么这样设计”；
- Human 无需点继续。

### S5 · Engineering Work

- Bottom Panel 展开；
- Build #1847 FAIL；
- 页面进入 REWORK；
- Human 不收到 Decision 弹窗；
- Owner Review 显示旧工程 Undo 写回新 Schema 的 Evidence；
- Build #1848 重新运行并 PASS。

验证：普通 REWORK 由负责人和 Executor 闭环。

### S6 · Real Decision

- Decision Center 打开；
- 问题：旧工程首次打开是否自动升级 Schema；
- Design / Preview Context 并排；
- Human 选择 `保持旧 Schema + 兼容层`；
- Decision 关闭并成为正式事实。

验证：只有真正产品/兼容取舍打断 Human。

### S7 · Delivery

- Delivery 打开真实 Designer Preview；
- 展示拖入模型组件后默认实例、绑定、动作已经形成；
- Human 可以直接在 Preview 中验证；
- 再下钻 Engineering Acceptance / Evidence；
- Human `验收通过`。

---

## 3. 第二路径：Background Continuity

总时长建议 25–35 秒。

### B1

HyRemoteView Goal 正在做 4h long-run validation。

### B2

Human 关闭 HyAgent 主窗口。

弹出三项：

- 继续后台运行；
- 安全暂停；
- 停止全部。

选择 `继续后台运行`。

### B3

主窗口消失，系统托盘显示：

`HyAgent · 2 Goals running`

期间：

- long-run validation 继续；
- 一次 transient error 自动 retry；
- 不打扰 Human。

### B4

系统通知：

`HyRemoteView · Delivery 已可验收`

### B5

Human 点击通知；HyAgent Desktop 重开：

- 回到 HyRemoteView Goal；
- Layout 恢复；
- Delivery 页面已准备；
- 显示后台期间关键变化摘要，而不是 Chat history。

验证：Owner / Goal continuity 不依赖窗口 Session。

---

## 4. 多窗口 / 双屏 Prototype

至少做一个 12–15 秒片段：

- 主窗口：Goal / Design；
- 用户将 Preview 拖出为独立窗口；
- Preview 移到第二显示器；
- 主窗口切到 Engineering Evidence；
- Preview 仍共享当前 Goal Context；
- Human 在 Preview 操作后，Evidence / Observation 自动更新。

验证 Desktop-first 带来的工作型能力，而不是桌面壳。

---

## 5. 交互节奏

- 鼠标移动速度接近真实桌面操作；
- 不使用 PPT 式全屏淡入；
- 页面切换使用真实导航、Tab、Dock、Drawer、Panel Resize；
- Build/Test 进度允许快进，但必须看出真实开始/失败/重试/PASS；
- Decision 不自动替 Human 选；
- Delivery 不以绿色 PASS 结束，必须回到真实产品 Preview；
- Assistant 不连续输出长段文字，只在解释上下文时出现。

---

## 6. Motion Prototype Gate

进入宣传视频 V3 前必须满足：

- 第一眼能判断这是 Desktop 产品；
- Chat 不是主工作面；
- 可以看懂 Project → Goal → Design → Engineering → Delivery；
- Build failure 没有错误打断 Human；
- Decision 的出现理由清楚；
- Delivery 是真实结果，不是 Task summary；
- 主窗口关闭后后台继续；
- 重开后恢复事实和 Layout；
- 多窗口能力对专业工程有实际意义；
- 没有依赖尚未通过产品设计的内部技术实现。

当前不进入最终宣传片渲染。
