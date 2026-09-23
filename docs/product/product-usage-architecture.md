# HyAgent 用户态产品架构 V1

> 状态：**P0 产品设计补充 / HUMAN_DECISION ON PRODUCT FORM FACTOR**  
> 目的：从用户使用方式出发，定义 HyAgent 的产品表面、用户工作区、责任关系和与真实工程环境的连接方式。  
> 产品形态决策：`product-form-factor-and-runtime-topology.md`  
> 注意：本文是**用户态产品架构**，不是内部服务架构；Web / Desktop / Local Runtime / Shared Server 的正式边界必须先由 Human Product Decision 关闭。

![HyAgent 用户使用环境](../assets/marketing/hyagent-user-operating-environment-v1.svg)

---

## 1. 产品架构先从用户视角看

用户不应该面对“ADS Core、Agent Runtime、Model Gateway、Provider Adapter”这一类内部模块。

用户看到的是五个连续产品面：

1. **项目**：我正在做哪个真实软件产品；
2. **Goal**：我想解决什么问题；
3. **理解与设计**：HyAgent 现在怎样理解，以及产品最终应该怎样工作；
4. **工程推进**：系统当前推进到哪里，是否有风险或需要 Decision；
5. **交付与验收**：真实结果是否已经值得我体验和接受。

因此用户态产品架构不是后台模块图，而是一个围绕 Goal 的工程工作空间。

当前产品形态推荐不是纯 SaaS，也不是纯桌面单机应用，而是：

> **Web Workspace + Local Runtime + Team/Enterprise 可选 Shared Server。**

含义是：浏览器承担主要用户工作面；真实源码、Build/Test、设备和本地工具由 Local Runtime 承担；Local 模式不要求中央服务器；Team/Enterprise 再增加共享后台。Desktop Shell 可以后续作为相同 Web Workspace 的增强入口，但不形成第二套产品。

该结论等待 Human 正式确认。

---

## 2. 用户态总体架构

推荐产品形态下：

```mermaid
flowchart LR
    H[Human\n产品负责人 / 技术负责人 / 工程师]

    subgraph UI[主要用户界面]
      B[浏览器\nHyAgent Web Workspace]
      DS[Desktop Shell\n可选增强入口]
    end

    subgraph W[HyAgent Workspace]
      HOME[首页\n需要我决定 / 等待我验收 / 正在推进]
      P[Project Workspace\n项目 / Slice / Project Facts]
      G[Goal Workspace\n原始需求 / 当前理解 / 场景 / Design Baseline]
      D[Decision Center\n问题 / 选项 / 影响 / 建议]
      A[Delivery & Acceptance\n真实结果 / 限制 / Accept / Reject]
      E[Engineering Drill-down\nWork / Action / Execution / Validation / Evidence]
    end

    subgraph LOCAL[工程机器]
      LR[HyAgent Local Runtime]
      SRC[源码 / 文档]
      CI[Build / Test]
      DEV[设备 / Runtime / Deployment]
    end

    S[Shared HyAgent Server\nTeam / Enterprise 可选]

    H <--> B
    H -.可选.-> DS
    B <--> W
    DS <--> W
    W <--> LR
    LR <--> SRC
    LR <--> CI
    LR <--> DEV
    W <-.团队模式.-> S
    S <-.共享语义 / Evidence.-> LR
```

这张图的重点是用户与运行环境边界：

- Human 的主要工作入口是 Web Workspace；
- Local Runtime 负责访问真实工程环境；
- Browser 关闭不应导致已授权工程工作停止；
- Local 用户不需要部署中央 Server；
- Team/Enterprise 才引入 Shared Server；
- Desktop Shell 即使存在，也复用相同 Workspace，不创造第二套 Goal/Decision/Delivery 产品。

---

## 3. Home：用户打开产品后的第一个工作面

Home 不是聊天历史，也不是项目管理 Kanban。

它承担“今天我需要关心什么”。

### Human 默认看到

- 需要我决定；
- 等待我验收；
- 正在推进的 Goal；
- 有明显风险的 Goal；
- 最近完成交付。

### 技术负责人可以下钻

- 需要架构判断的 Decision；
- 等待 Review 的关键结果；
- 项目事实冲突；
- 当前 Design Baseline 重大变化。

### 工程师可以下钻

- 自己当前负责的 Work / Action；
- 当前环境和验证状态；
- Evidence 提交。

同一产品不需要三套完全独立 UI，而是依据责任提供不同默认视图。

---

## 4. Project Workspace：用户对项目的长期认知

Project Workspace 回答：

> “这个项目到底是什么，以及 HyAgent 现在对它理解到什么程度？”

需要长期可见：

- 产品定位；
- 当前版本 / Slice；
- 项目负责人；
- 当前 Goals；
- 主要模块 / Repository / Device / Runtime；
- Build / Test / Validation；
- 关键 ADR / Decision；
- source / security boundary；
- 已启用专业能力；
- Known Risks / Failure Signatures。

这里不是配置中心，而是**项目事实工作面**。

用户发现 HyAgent 对项目理解错误时，可以直接纠正事实来源或形成 Decision，而不是重新写一段 Prompt。

---

## 5. Goal Workspace：产品最核心的页面

Goal Workspace 是 Human 和 HyAgent 负责人共享的中心页面。

建议页面结构：

```text
┌─────────────────────────────────────────────┐
│ Goal：希望解决什么问题             当前阶段 │
├─────────────────────────────────────────────┤
│ 原始需求        │ 当前理解                  │
│ Human 怎么说的  │ HyAgent 现在怎么理解      │
├─────────────────────────────────────────────┤
│ 用户场景 / 范围 / Non-goals / 约束           │
├─────────────────────────────────────────────┤
│ Current Design Baseline                      │
│ 产品最终应该怎样工作                         │
├─────────────────────────────────────────────┤
│ 工程推进                                     │
│ 场景完成情况 / 风险 / 当前里程碑 / Review    │
├─────────────────────────────────────────────┤
│ Decision              │ Delivery Readiness    │
└─────────────────────────────────────────────┘
```

Human 在这里最重要的判断不是“Task 做了 70%”，而是：

- 你理解的是不是我要的；
- 设计是否符合产品定位；
- 关键场景是否完整；
- 当前结果是否值得验收。

---

## 6. Requirement & Design 工作面

当 Human 提出需求后，HyAgent 不应立刻切到 Task 页面。

用户应该先看到一份可读的“当前理解”。

建议分为：

### 需求证据

- 原始表达；
- 文件/截图；
- 现场反馈；
- 相关项目事实；
- 历史 Decision。

### 当前理解

- 真正问题；
- 目标用户；
- Current State；
- Desired State；
- Success Criteria。

### 用户场景

- 主路径；
- 编辑/继续使用；
- 异常路径；
- 兼容；
- 删除/撤销；
- 权限/数据不足；
- Failure Recovery。

并不是每种功能都机械展示所有项，但负责人需要系统检查。

### Design Baseline

- 当前产品行为；
- Scope / Non-goals；
- Business Rules；
- 关键对象；
- 关键取舍；
- Engineering Acceptance；
- Human Acceptance。

---

## 7. Decision Center：只放值得打断 Human 的事

Decision Center 是 HyAgent 用户体验中非常重要的一层。

如果用户每天被几十个“请选择”打断，产品目标就失败。

每个 Decision 必须回答：

- 问题是什么；
- 为什么负责人自己不能合法决定；
- 为什么现在必须决定；
- 有哪些选项；
- 对用户、架构、范围、风险分别有什么影响；
- 负责人建议什么；
- 建议的依据是什么。

Decision 关闭后直接成为项目正式事实，不只留在聊天里。

---

## 8. Engineering Progress：用户怎样看系统正在做什么

默认采用**场景进度**而不是 Task 进度。

例如 Huayan Goal 可以显示：

- 拖入模型组件：已完成；
- 默认实例生成：已完成；
- 默认绑定可见可编辑：验证中；
- Runtime 消费：已完成；
- 旧工程兼容：REWORK；
- 自定义模型缺省行为：等待 Decision。

用户因此知道“完整场景还差什么”。

需要时可以进入 Engineering Drill-down 查看：

`Work → Action → Execution → Change → Validation → Evidence → Review`

---

## 9. Delivery & Acceptance：产品最后必须回到真实结果

Delivery Workspace 是 Human 最终使用 HyAgent 最有价值的页面之一。

它应该按照下面顺序组织：

### 先看真实结果

- 可操作页面；
- Demo；
- 目标设备；
- 运行环境；
- Before / After；
- 视频/截图；
- 性能变化；
- 诊断问题是否消失。

### 再看目标对照

- 原始 Goal；
- 当前 Accepted Design；
- 完成了哪些用户场景；
- 哪些明确没有包含。

### 最后看工程摘要

- 关键 Change；
- Validation；
- Evidence；
- 已知限制；
- 剩余风险；
- Engineering Acceptance。

Human 的操作保持简单：

- Accept；
- Reject；
- Request Scope Change；
- Postpone。

---

## 10. Engineering Drill-down：专业用户仍然能深入

HyAgent 不是“把底层细节全部隐藏”的黑盒。

专业用户可以逐层展开：

```text
Goal
└── Work
    └── Action
        └── Execution
            ├── Change
            ├── Validation
            ├── Observation
            └── Evidence
```

技术负责人可以看到 Review 和架构一致性；一线工程师可以看到执行边界；平台管理员可以看到 Provider 和审计。

原则：

> **复杂度默认折叠，真实性不能被隐藏。**

---

## 11. 专业能力如何出现在用户态

普通 Human 不需要在开始 Goal 前手动选择“Qt Agent + Test Agent + Rockchip Agent”。

更自然的产品体验是：

- Goal 页面显示“本 Goal 当前启用了哪些专业能力”；
- 用户可以点开查看为什么适用；
- Project 可以配置 accepted capability；
- 领域维护者可以维护 Domain / Skill；
- 负责人可以解释某条专业建议来自哪里。

例如：

```text
当前专业能力
- Qt/QML 交互设计 Skill v3
- Huayan Designer Project Rule v2
- Model-driven UI Validation Recipe v1
- Compatibility Pattern: Project Schema Migration
```

这比“固定角色 Agent 列表”更符合 HyAgent 产品定位。

---

## 12. Local、Team、Enterprise 的用户态差异

### Local

用户感觉：

> “我安装 HyAgent 后，本机 Runtime 连接我的源码、Build 和设备；主要工作空间通过浏览器打开；不需要中央 Server。”

浏览器关闭后，已经授权的后台工程工作仍可继续。

### Team

用户感觉：

> “团队通过浏览器共享 Goal / Design / Decision / Review；工程师机器上的 Local Runtime 保留源码和设备环境；共享 Server 聚合必要工程语义和结果。”

不需要源码/设备访问的产品负责人可以只用浏览器。

### Enterprise

用户感觉：

> “仍然是同一套 Web Workspace，但组织策略、身份、隔离、私有模型和远程执行由企业环境统一管理。”

不应该变成三个完全不同的产品。

---

## 13. 桌面端的产品定位

如果后续提供 HyAgent Desktop，它不是另一套用户态产品，而是相同 Web Workspace 的桌面壳。

它可以解决：

- 一键启动 Local Runtime；
- 托盘和系统通知；
- Deep Link；
- 文件/目录选择；
- 自动更新；
- 更自然的桌面窗口体验。

但 Home / Project / Goal / Decision / Delivery 的语义和页面不能因为桌面壳重新设计一套。

---

## 14. 用户态产品架构对内部架构的硬约束

后续内部技术架构必须接受下面的产品约束：

1. Workspace 是中心，不是 Chat；
2. Goal 是 Human 默认工作对象，不是 Task；
3. current understanding 和 Design Baseline 必须随时可见；
4. Human 默认不管理 Executor；
5. Decision 必须稀缺且高价值；
6. 工程进度必须能聚合到用户场景；
7. 完整 Delivery 必须能直接体验；
8. 底层工程事实必须可下钻追溯；
9. Local source 不出网时产品仍可用；
10. Browser/Workspace 关闭后已经授权的工程工作仍能继续；
11. Local 模式不依赖中央 Server；
12. Team Human 可以 Browser-only；
13. Team/Enterprise 不得重新定义 Goal/Acceptance 使用方式；
14. Desktop Shell 不得形成第二套产品语义；
15. 内部组件如果不能支持这些体验，就没有资格成为核心架构组件。

---

## 15. 设计结论与当前 Gate

HyAgent 用户态产品架构可以用一句话概括：

> **以 Web Workspace 承载主要 Human 交互，以 Project 为长期环境，以 Goal 为工作中心，以 Design Baseline 保持理解一致，以 Local Runtime 接入真实工程环境，以 Decision 控制 Human 打断，以 Delivery 完成真实产品验收；Team/Enterprise 再增加可选 Shared Server。**

但这句话当前仍是**负责人推荐方案**，等待 Human 正式决定。

在 Product Form-factor Decision 关闭前：

- User Usage Gate = `HUMAN_DECISION`；
- 视频 V2 不作为最终产品视觉基线；
- 内部 Architecture Gate 继续 HOLD；
- Technology Selection 继续 HOLD。
