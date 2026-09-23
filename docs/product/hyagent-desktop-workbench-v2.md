# HyAgent Desktop Workbench 交互模型 V2

> 状态：P0 / REWORK RESPONSE  
> 来源：第一轮高保真与 Motion Prototype Review  
> 目标：减少 Web SaaS 卡片堆叠感，把 HyAgent Desktop 进一步设计成成熟的专业工程 Workbench。

---

## 1. V1 暴露的问题

V1 已经证明 Desktop-first、Chat 辅助化、Background Continuity、Decision 稀缺性和 Delivery 回到真实结果都成立。

但主工作区仍有明显 Web 页面惯性：

- 大量内容以 card 作为唯一层级；
- 页面之间经常整屏替换；
- Project Tree 永久占位；
- Goal / Design / Engineering 看起来更像不同 Dashboard；
- Desktop 的 Tab、Split、Dock、Inspector、Document、Preview 关系利用不足。

V2 的目标不是换配色，而是改变工作方式。

---

## 2. Workbench 稳定框架

V2 主框架：

```text
Native Title Bar
Command / Project / Goal Context Bar
Activity Rail
Workbench Tab Strip
┌──────────────────────┬───────────────────────────────┬────────────────────┐
│ Context Navigator    │ Main Document / Work Surface  │ Inspector / Context │
│ optional/collapsible │                               │ optional/collapsible│
│                      │ split / diff / preview        │                    │
└──────────────────────┴───────────────────────────────┴────────────────────┘
Bottom Panel: Terminal / Build / Test / Device / Evidence / Problems
Status Bar
```

与 V1 相比：

- Project Tree 变成 **Context Navigator**，按当前工作面变化并可折叠；
- Main Workbench 更接近 document/work surface，而不是 card feed；
- Assistant 与 Facts 进入 **Inspector**，可以收起；
- Goal / Design / Engineering / Preview 使用同一 Tab Strip 切换；
- Decision 可以作为临时 Workbench Tab 打开，不必全屏跳转；
- Preview 可以 Split / Detach；
- Bottom Panel 贯穿整个 Goal，不是 Engineering 页面专属。

---

## 3. Goal Workspace V2

### Tab Strip

- Goal Overview
- Design
- Engineering
- Preview
- Review
- Delivery

这些 Tab 属于同一个 Goal Context。

### Goal Overview

中心不是 6 张卡，而是：

**左侧主列**

- Goal statement；
- Current Understanding；
- Scenario Progress；
- Delivery Readiness。

**右侧 Inspector**

- Human original intent；
- Current Design version；
- open Decision；
- current Risk；
- selected Skills / Project Facts。

### Design

更像结构化 Product Design Document：

左侧 Outline：

- Problem / User
- Scenarios
- Product Behavior
- Scope / Non-goals
- Compatibility
- Acceptance
- Decision / Unknown

中心显示选中章节完整内容；右侧 Inspector 显示：

- Requirement Evidence；
- source / provenance；
- 本轮 Change；
- 受影响对象；
- Assistant explain。

Human 不需要在几十张卡片中上下滚动。

---

## 4. Engineering V2

Engineering 继续采用三层关系：

`Work Navigator → Main Diff/Validation Surface → Boundary/Evidence Inspector`

Bottom Panel 用于：

- Terminal；
- Build；
- Test；
- Device；
- Logs；
- Problems。

Engineering 与 Design 不整屏切换：

用户可以：

- `Ctrl/Command + Click` Design constraint 打开 Split；
- 在 Diff 旁固定 Acceptance；
- Preview 与 Test Evidence 并排；
- 把 Preview detach 到第二屏。

---

## 5. Decision V2

Decision 不再默认看起来像一张独立网页。

打开 Decision 时：

- Workbench 新增 `Decision D-11` Tab；
- 中央显示 Option Comparison；
- 左侧 Context Navigator 自动切换为受影响 Scenario / Design；
- 右侧 Inspector 显示 Preview / Evidence / Owner Recommendation；
- 用户可以 pin Design 或 Preview 到 Split View。

Decision 关闭后 Tab 消失，结论成为正式事实，用户返回原 Goal 工作位置。

---

## 6. Delivery V2

Delivery 应该像“验收工作台”，不是报告页面。

默认 Split：

**左 / 大区域：真实结果**

- app / device / runtime Preview；
- interactive target；
- Before / After。

**右 / Acceptance Inspector**

- Original Goal；
- completed scenarios；
- known limitation；
- Engineering Acceptance；
- Accept / Reject。

Bottom Panel 可以切换到 Evidence / Performance / Log，但默认收起。

---

## 7. Home V2

Home 可以保留少量卡片，但更接近“工作队列 + 最近环境”。

布局建议：

- 左：Recent Projects；
- 中：Needs Attention / Active Goals 的列表；
- 右：Waiting Acceptance / Background Summary；
- 顶部 `New Goal` / `Open Project`。

减少大面积空白 Dashboard 卡片。

---

## 8. Onboarding V2

Onboarding 保持 Desktop-first，但使用 Stepper + live inspection：

左：步骤

`Source → Project Discovery → Local Environment → Security Boundary → Review`

中：当前 discovery 结果；

右：本地 runtime / toolchain / device / source egress Inspector。

拖入目录是入口，不是一个 Web Upload 区域。

---

## 9. 状态表达

统一状态不依赖大面积彩色背景。

建议：

- PASS / Completed：低饱和 green dot + label；
- Running / Validating：blue progress；
- REWORK：orange/red border + explicit reason；
- Human Decision：amber diamond；
- Delivery Ready：green outlined action；
- stale / unknown：gray warning；
- blocked：red with blocking reason。

状态必须和语义绑定，不做 decorative badge。

---

## 10. Desktop Usage Gate 的新增检查

V2 必须证明：

- 同一 Goal 的 Design / Engineering / Preview 不需要整屏导航；
- Context Navigator 可以按工作对象变化并折叠；
- Inspector 是事实/解释辅助，不抢主工作面；
- Decision 是临时工作面，关闭后回到原上下文；
- Delivery 可以直接操作真实结果；
- 多窗口不是复制一个页面，而是拆出独立工作面；
- Layout 可以保存/恢复。

---

## 11. 对 Motion / Promo 的影响

下一轮 Motion 不再使用大量“页面突然替换”。

必须更多表现：

- Tab 切换；
- Split 打开；
- Dock 展开；
- Inspector 内容联动；
- Preview Detach；
- Decision Tab 打开/关闭；
- Bottom Panel 的 Build/Test 状态连续更新。

宣传视频 V3 继续后置到 V2 Workbench 通过 Usage Gate 之后。
