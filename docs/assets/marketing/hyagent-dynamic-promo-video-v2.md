# HyAgent 动态宣传视频 V2

> 状态：**DIRECTION VALIDATED / SUPERSEDED BY V3 PRODUCT-FORM-FACTOR REVIEW**  
> 目的：记录从静态图轮播升级到动态产品演示的第一次验证结果。  
> 结论：动态演示方向成立，但 V2 未明确 Web / Desktop / Local Runtime / Shared Server 产品形态，因此不能作为最终视觉基线。  
> 后续：`hyagent-dynamic-promo-video-v3-plan.md`

---

## 1. V2 已经验证的内容

V1 的画面主要由静态宣传图和旁白组成，不能让 Human 看到 HyAgent 实际会怎样被使用。

V2 证明下面的表达方向是正确的：

- UI 元素需要真实运动，而不是静态图轮播；
- Project Onboarding 应动态推进；
- Goal Workspace 中 Human 需求需要进入“当前理解 / 用户场景 / Design Baseline”；
- 执行阶段应该真实展示 Build FAILED → Owner REWORK → Build PASS / Test PASS；
- Human lane 应保持“当前无需操作”；
- Decision Center 只出现真正高影响事项；
- Delivery 页面需要回到真实产品结果和 Human 验收；
- 结尾应解释 HyAgent 与普通 Chat/Task Agent 的工作方式差异。

---

## 2. V2 暴露的 P0 缺口

Human Review 指出：

> 视频虽然开始像“真正的软件产品演示”，但看不出 HyAgent 到底是 Web 产品还是桌面产品，也不知道个人使用是否需要后台服务器。

这是正确的问题。

V2 中的 Workspace 画面缺乏真实宿主环境，导致用户无法判断：

- 在哪里打开 HyAgent；
- 是否必须安装桌面客户端；
- Browser 是否只是演示壳；
- 本地源码和设备如何接入；
- Browser 关闭后工作是否继续；
- Team 用户是否也必须安装本地客户端；
- 是否必须部署中央服务器。

因此 V2 不再作为用户态最终视觉基线。

---

## 3. 产品形态决策

正式分析转移到：

`docs/product/product-form-factor-and-runtime-topology.md`

当前负责人建议：

> **Web Workspace + Local Runtime + Team/Enterprise 可选 Shared Server；Desktop Shell 作为增强入口。**

该建议等待 Human 决策关闭。

---

## 4. V2 动态分镜（历史记录）

| 时间 | 场景 | 动态内容 | 产品事实 |
| --- | --- | --- | --- |
| 0–11s | 普通 Agent vs HyAgent | Chat 消息滚动；Workspace 卡片进入 | 区别不是 Agent 数量，而是谁持续负责完整 Goal |
| 11–28s | Project Onboarding | Repo / Build / Test / Runtime / Device 扫描 | 系统先理解项目 |
| 28–46s | Goal Workspace | Human 需求输入；当前理解、用户场景、Design Baseline 形成 | 一句需求不会直接变 Task |
| 46–66s | 执行与 Review | Build FAILED → REWORK → PASS | 普通失败不打断 Human |
| 66–83s | Decision Center | 高影响 Decision + 推荐 | Human 只做真正关键决策 |
| 83–99s | Delivery & Acceptance | 产品结果 + Human 验收 | 先体验真实结果 |
| 99–108s | 差异总结 | 两侧产品心智对照 | Project/Goal/Design/Decision/Delivery |

这套逻辑会继续被 V3 继承，但必须放进真实浏览器 / 本地 Runtime / Team Server 产品环境中。

---

## 5. 视频宣传约束继续有效

- 必须标识“目标产品形态 · 动态演示”；
- 不宣传“效率提升 10 倍”“完全无人开发”“100% 正确”等无 Evidence 指标；
- 不把 Candidate 技术实现包装成当前能力；
- 不贬低具体竞品；
- Human-facing 中文为主；
- 产品状态、对象和术语必须与正式设计一致；
- 不再使用静态宣传图轮播代替真实动态产品操作。

---

## 6. V3

V3 的关键增量不是“动画更炫”，而是**让产品形态变得不可误解**。

V3 计划见：

`hyagent-dynamic-promo-video-v3-plan.md`

在 Human Product Form-factor Decision 关闭前，不制作最终 V3 成片，避免视频反向冻结错误产品设计。
