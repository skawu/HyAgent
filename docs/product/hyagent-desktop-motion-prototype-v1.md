# HyAgent Desktop Motion Prototype V1

> 状态：**PASS CANDIDATE / MOTION VALIDATED**  
> 上游：`hyagent-desktop-product-design-v1.md`、`hyagent-desktop-workbench-v2.md`、`hyagent-desktop-prototype-review-v1.md`  
> 目标：把正式 Desktop 工作面串成连续真实使用过程，验证 HyAgent Desktop 是一套工作型产品，而不是宣传片特效、静态图轮播或桌面版 Chat。

---

## 1. Prototype 与 Promo Video 的关系

Motion Prototype 先验证“产品是否真的应该这样用”，宣传视频再基于它表达产品价值。

本轮已经完成这一顺序：

`Desktop Product Design → Workbench V2 → Motion Prototype → Reference Case → Desktop Usage Gate → Promo Video V3 Candidate`

宣传视频不得另画一套 UI。

---

## 2. Huayan Feature 主路径

Motion 已覆盖：

`OS Desktop → HyAgent Home → Local Project / Onboarding → Goal → Current Understanding → Design Baseline → Engineering FAIL → Owner REWORK → Build/Test PASS → Human Decision → Target Product Preview → Human Acceptance`

关键验证：

- 第一眼明确是 Desktop；
- Human 从 Goal 开始，而不是 Task；
- Current Understanding 与 Design Baseline 可见；
- Build/Test 进入同一 Goal Engineering Context；
- 普通 REWORK 不请求 Human；
- 只有兼容产品策略进入 Human Decision；
- Delivery 先展示 Huayan Designer 目标产品结果；
- Human 最终面对产品行为做 Acceptance。

正式业务 walkthrough：`reference-case-huayan-desktop-walkthrough-v1.md`。

---

## 3. HyRemoteView Diagnosis 路径

Motion / Diagnosis Workbench 已覆盖：

`Symptom → Reproduction → Hypothesis → Evidence → Ruled Out → Candidate Fix → Long-run Validation → Delivery Ready`

关键验证：

- 诊断不是聊天猜模块；
- 假设被证伪仍是有效 Evidence；
- Device / Runtime / Log / Evidence 可以自然进入 Desktop；
- 负责人持续组织下一实验；
- Long-run 可以转入 Background；
- Human 不成为诊断调度器。

正式业务 walkthrough：`reference-case-hyremoteview-desktop-walkthrough-v1.md`。

---

## 4. Background Continuity

Motion 已验证：

- 主窗口关闭；
- 已授权 Background Action 继续；
- transient failure 在原授权边界内 retry；
- Delivery Ready 通过系统通知出现；
- 重开 Desktop；
- 恢复 Project / Goal / Design / Evidence / Layout；
- 不依赖 Chat summary 恢复工作。

该能力表达的是用户态产品要求，不预设后台进程/daemon/service 的技术实现。

---

## 5. Multi-window / Multi-monitor

Motion 已验证：

- Preview 从主 Workbench Detach；
- Preview 进入 Secondary Window / 第二显示器；
- 主窗口继续查看 Design / Engineering / Evidence；
- 两个窗口共享同一个 Project / Goal Context；
- 多窗口不是复制同一页面，而是拆分不同工作面。

这证明 Desktop-first 不只是壳层选择，而带来真实工程工作价值。

---

## 6. Team Desktop Reference

Motion / reference 已验证：

- 产品/技术负责人仍使用 HyAgent Desktop；
- 工程师仍使用 HyAgent Desktop + Local Runtime；
- Shared Service 是可选协作能力；
- Goal / Design / Decision / Review / Delivery 可以共享；
- source / build / device 可以继续留在工程师本机；
- Team 不要求回退 Web-first。

---

## 7. Workbench V2 对 Motion 的改进

相对第一轮 Motion，V2 已把“整页 PPT 式跳转”收敛为：

- Goal-level Tab Strip；
- Context Navigator；
- Main Work Surface；
- Inspector；
- Bottom Panel；
- Split；
- Dock；
- Preview Detach；
- Temporary Decision Tab；
- Secondary Window。

因此视觉与交互开始体现长期桌面工作台，而不是卡片 Dashboard。

---

## 8. Motion Gate 结果

| 检查 | 结论 |
| --- | --- |
| Desktop 产品身份清楚 | PASS CANDIDATE |
| Chat 非主工作面 | PASS CANDIDATE |
| Project → Goal → Design → Engineering → Delivery 可理解 | PASS CANDIDATE |
| 普通 Build/Test failure 不错误打断 Human | PASS CANDIDATE |
| Human Decision 出现理由清楚 | PASS CANDIDATE |
| Delivery 回到真实 Target Product / Device | PASS CANDIDATE |
| Background Continuity | PASS CANDIDATE |
| Multi-window / Multi-monitor | PASS CANDIDATE |
| Team 保持 Desktop-first | PASS CANDIDATE |
| 无夸张或未定义能力作为产品事实 | PASS CANDIDATE |

综合：**PASS CANDIDATE**。

---

## 9. 当前下一步

Motion Prototype 本身不再是 P0 阻塞项。

Human Desktop Usage Review 的正式输入为：

1. `hyagent-desktop-usage-review-summary-v1.md`；
2. `hyagent-desktop-promo-video-v3.md` 定义的动态中文产品演示候选片。

在 Human 正式 PASS 之前，Internal Architecture / Technology Selection / Implementation WBS 继续 HOLD。