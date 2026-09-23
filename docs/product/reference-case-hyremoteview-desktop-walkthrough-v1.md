# HyRemoteView Diagnosis Goal · HyAgent Desktop 连续使用 Walkthrough V1

> 状态：PASS CANDIDATE  
> 目的：用工业设备远程画面偶发停滞问题验证 HyAgent Desktop 不只是 Coding/Feature 产品，而能持续组织诊断、Evidence、实验、修复、长稳和最终验收。

---

## 1. Reference Goal

Human 目标：

> 定位并修复工业设备远程画面偶发停滞，不能破坏正常设备稳定性。

现场事实具有典型复杂性：

- 问题并非每次必现；
- 网络、解码、渲染、设备、客户端状态都可能相关；
- 一次失败实验并不等于无价值；
- 需要长时间目标设备验证；
- Human 不应每一步选择“下一模块查什么”。

---

## 2. 用户连续使用路径

### 2.1 进入已有 Project / Goal

Human 打开 HyAgent Desktop，进入 `HyRemoteView / Goal G-17`。

恢复的不是聊天历史，而是：

- Goal；
- 现场现象；
- current hypotheses；
- reproduction；
- Evidence；
- 已排除方向；
- candidate fix；
- target device；
- long-run validation。

### 2.2 Evidence-first Diagnosis

Desktop Diagnosis Workbench 把：

- Device screen；
- stream telemetry；
- input RTT；
- logs；
- reproduction records；
- hypotheses；

放在同一个 Goal Context 中。

例如 H1“网络丢包导致假死”被 packet trace 与 stall 时间关系证伪。

负责人把 H1 标记为 ruled out，并自动提高其他假设优先级；该结果本身形成有效 Evidence，不请求 Human 点击“继续”。

### 2.3 Experiment 与 Candidate Fix

负责人组织新的 bounded experiment，只改变需要验证的观察点和候选修复。

Human 默认看到：

- 当前最强假设；
- 当前实验；
- 为什么这样验证；
- 是否改变用户行为或风险边界。

只有实验需要高风险设备动作、改变产品范围或 Acceptance 时才进入 Human Decision。

### 2.4 Long-run Validation

修复候选进入真实目标设备长稳。

Desktop 可以关闭主窗口，Background Runtime 继续：

- 目标设备在线；
- telemetry / heartbeat；
- transient network retry；
- long-run timer；
- Evidence capture。

普通网络瞬时失败自动按已授权策略处理，不因为 UI 关闭而失去执行边界。

Delivery Ready 后通过系统通知提醒 Human。

### 2.5 恢复与 Delivery

Human 重新打开 HyAgent Desktop 后直接恢复当前 Project / Goal / Diagnosis / Layout。

最终 Delivery 先展示：

- 真实 Device Preview / Runtime Result；
- 原停滞是否还会发生；
- 输入响应是否退化；
- reconnect 是否正常；
- 长稳是否通过。

随后才展示：

- candidate fix；
- Evidence；
- ruled-out hypotheses；
- Validation；
- Engineering Acceptance；
- Known Risk。

Human 面对原始现场问题完成最终 Product Acceptance。

---

## 3. Desktop-first 价值验证

该场景体现了桌面产品相对 Chat/Web-first 的现实价值：

- Device / Runtime / Log / Terminal 可以直接进入 Workbench；
- 多窗口可以把 Device Screen 独立到第二显示器；
- 主窗口继续查看 Hypothesis / Evidence；
- Background Runtime 支持数小时验证；
- 系统通知只在 Delivery Ready、Goal Blocked 或重大风险时打断 Human；
- 重开恢复的是工程状态而不是聊天上下文。

---

## 4. 与普通 Agent 的区别

普通 Agent 容易形成：

`Human 描述现象 → Agent 猜一个模块 → Human 决定继续查哪里 → 下一轮聊天`

HyAgent Desktop 的目标行为是：

`现象 → Evidence → Hypothesis → Experiment → Rule-out / Candidate Fix → Long-run → Delivery → Human Acceptance`

负责人持续维护诊断状态和下一责任，Human 不成为诊断调度器。

---

## 5. 结论

**PASS CANDIDATE。**

该场景证明 HyAgent Desktop 的 Project / Goal / Evidence / Background / Delivery 工作方式可以覆盖真实诊断类工程工作，而不依赖 Chat-first 或单次 Session。