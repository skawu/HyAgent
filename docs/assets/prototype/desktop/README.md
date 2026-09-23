# HyAgent Desktop 原型资产索引

> 状态：**PASS CANDIDATE / DESKTOP USAGE REVIEW BASELINE**  
> 产品形态：DESKTOP-FIRST  
> 上游：`docs/product/hyagent-desktop-product-design-v1.md`、`docs/product/hyagent-desktop-workbench-v2.md`

本目录只存放与 HyAgent Desktop 正式目标产品形态一致的用户态视觉与交互原型。

宣传视频、Human Review 和后续实现必须以本索引的 Current Candidate 为准，不得任意消费旧版原型形成第二套产品 UI。

---

## 1. Current Candidate

### 核心工作面

- `hyagent-desktop-home-v1.svg`：Desktop Home / Project / Goal 工作入口；
- `hyagent-desktop-onboarding-v1.svg`：本地 Project Onboarding；
- `hyagent-desktop-goal-design-v2.svg`：当前 Goal / Design Workbench V2；
- `hyagent-desktop-engineering-v1.svg`：Engineering / REWORK / Evidence；
- `hyagent-desktop-decision-v1.svg`：高价值 Human Decision；
- `hyagent-desktop-delivery-v1.svg`：Delivery / Human Acceptance；
- `hyagent-desktop-background-continuity-v1.svg`：Background / Tray / Restore；
- `hyagent-desktop-multiwindow-v1.svg`：Detach / Secondary Window / Multi-monitor；
- `hyagent-desktop-diagnosis-v1.svg`：HyRemoteView Diagnosis Workbench。

### 目标产品 Preview

- Huayan Designer Target Preview：当前 Delivery / Decision / Preview 使用的目标产品结果原型。

### 当前 Motion

- `hyagent-desktop-workbench-v2-motion.html`：Goal Design → Engineering REWORK → Decision → Preview Detach；
- `hyagent-desktop-diagnosis-motion-v1.html`：HyRemoteView Diagnosis → Evidence → Long-run → Delivery Ready；
- `hyagent-desktop-motion-v1.html`：第一轮完整路径，只保留为演进参考，不作为宣传视频视觉唯一基线。

---

## 2. Superseded / Reference Only

以下资产保留设计演进 provenance，但不再作为当前主视觉依据：

- `hyagent-desktop-goal-design-v1.svg`：已由 V2 Workbench 语义取代；
- V1 中固定 Project Tree / 固定大宽度 Assistant / 大 Card Feed 的布局：已被 Workbench V2 的 Context Navigator / Work Surface / Inspector / Dock 模型取代。

旧资产可以用于对比和追溯，不允许直接进入 Promo V3 或后续实现 WBS。

---

## 3. 当前视觉 / 交互原则

- 明确是 Desktop 应用，不伪装成浏览器；
- Project 是长期环境，Goal 是当前工作中心；
- Chat / Assistant 只作为辅助，不占产品中心；
- Workbench 优先使用 Tab / Split / Dock / Inspector / Document / Preview；
- Context Navigator 按当前工作对象变化，不永久等同文件树；
- Bottom Engineering Panel 可按需展开，不长期遮挡 Main Work Surface；
- Preview / Device / Evidence 可以 Detach 到独立窗口；
- 多窗口共享同一 Project / Goal Context；
- Human 默认看 Goal / Scenario / Decision / Delivery，不默认看 Agent / Worker / Task 数；
- 状态语义必须区分 Validation、Review、Engineering Acceptance、Delivery Ready、Human Acceptance；
- 真实产品 / Device / Runtime Result 优先于 PASS 卡片；
- 不使用“AI 智能度”“自动完成率”“效率提升 X 倍”等不可证明指标。

---

## 4. Motion 必须证明的连续行为

当前正式路径：

`OS Desktop → HyAgent Desktop → Project → Goal / Understanding → Design Baseline → Engineering REWORK → Decision → Delivery / Acceptance → Background Continue → Restore → Multi-window / Team`

动画必须来自实际交互：

- Cursor；
- Tab；
- Split；
- Dock；
- Build/Test 状态；
- Decision；
- Product Preview；
- Detach；
- Tray / Notification；
- Workspace Restore。

不允许再用静态图轮播代替产品 Motion。

---

## 5. Promo Video 使用规则

Promo V3 只能消费：

- Current Candidate 用户态；
- Huayan Feature Reference Case；
- HyRemoteView Diagnosis Reference Case；
- Desktop Usage Gate 已验证行为。

视频可以优化节奏、字幕、旁白和镜头裁切，但不能：

- 发明新的产品页面；
- 改写产品行为；
- 夸张尚未实现的能力；
- 把目标产品设计演示伪装成已全部发布的软件版本。

正式视频定义：`docs/product/hyagent-desktop-promo-video-v3.md`。