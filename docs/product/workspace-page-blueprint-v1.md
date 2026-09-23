# HyAgent Engineering Workspace 页面蓝图 V1

> 状态：P0 / CANDIDATE  
> 目的：把“用户怎么用”落到实际产品页面层级，作为后续交互原型与内部技术架构的共同输入。  
> 说明：本文不决定视觉风格和前端框架，只定义页面责任、主要信息和关键操作。

---

## 1. 页面总数与层级

V1 产品主路径建议控制在 **7 个核心工作面 + 2 个辅助工作面**。

### 核心工作面

1. Home
2. Project Onboarding
3. Project Workspace
4. Goal Workspace
5. Decision Center
6. Delivery & Acceptance
7. Engineering Drill-down

### 辅助工作面

8. Professional Capability
9. Administration

核心用户不需要在 9 个页面之间反复切换。大多数日常工作发生在：

`Home → Project → Goal → Decision / Delivery`

Engineering Drill-down 仅在需要深入工程事实时打开。

---

## 2. 页面关系

```mermaid
flowchart LR
    HOME[Home]
    ONB[Project Onboarding]
    PROJ[Project Workspace]
    GOAL[Goal Workspace]
    DEC[Decision Center]
    DEL[Delivery & Acceptance]
    ENG[Engineering Drill-down]
    CAP[Professional Capability]
    ADM[Administration]

    HOME --> ONB
    HOME --> PROJ
    PROJ --> GOAL
    GOAL --> DEC
    GOAL --> DEL
    GOAL --> ENG
    PROJ --> CAP
    HOME --> ADM
```

用户主心智是项目和 Goal，不是模块菜单。

---

## 3. Home

### 用户进入 Home 时应该在 5 秒内知道

- 哪些事现在需要我处理；
- 哪些结果可以验收；
- 当前最重要的 Goal 在做什么；
- 有没有风险；
- 我怎样提出新需求。

### 页面结构

**顶部操作区**

- 提出新需求 / 新问题；
- 打开项目；
- 接入项目。

**需要我处理**

- Human Decision；
- Waiting Acceptance。

**正在推进**

Goal 卡片显示：

- Goal 标题；
- Project；
- 当前用户场景；
- 当前阶段；
- 风险；
- 下一个里程碑。

**最近交付**

显示最近 Human Accepted / Rejected 的 Delivery。

### 不默认显示

- 全量 Task backlog；
- Agent 对话历史；
- Worker 在线列表；
- 每次 build 输出。

---

## 4. Project Onboarding

### 页面目标

让用户以最低认知成本把一个真实项目交给 HyAgent 理解。

### 页面结构

**入口方式**

- 打开本地项目；
- 连接代码托管；
- 加入团队项目；
- 从文档/资料创建。

**自动发现进度**

不是技术日志，而是产品化阶段：

- 正在识别产品与文档；
- 正在识别源码和模块；
- 正在识别构建与验证；
- 正在识别执行环境；
- 正在识别安全和项目规则。

**理解预览**

分三列：

- 已确认 / 高可信发现；
- 需要确认；
- 可以以后再补。

**边界设置**

用用户语言表达：

- 源码能否发送到外部模型；
- HyAgent 是否可以修改源码；
- 设备允许哪些动作；
- 哪些高风险动作必须人工确认。

**完成按钮**

不是“保存配置”，而是：

> `进入项目并开始工作`

---

## 5. Project Workspace

### 页面目标

回答：

> “这个项目是什么，以及当前最重要的事情是什么？”

### 顶部 Project Header

- Project Name；
- 产品一句话定位；
- 当前 Slice / Version；
- 当前风险；
- 当前待处理 Decision；
- 项目事实健康状态。

### 主区域

**当前 Goals**

按用户价值而非 Issue 排序。

**Current Slice**

- Target User；
- User Value；
- End-to-end Scenario；
- Non-goals；
- Usage Feedback。

**Project Understanding**

- 主要模块；
- Build/Test；
- Runtime/Device；
- Provider；
- accepted ADR；
- source/security boundary。

**专业能力**

只显示当前项目启用能力摘要。

---

## 6. Goal Workspace

这是 V1 最重要的页面。

### 顶部

- Goal；
- Project；
- Accountable Owner；
- 当前阶段；
- 当前风险；
- Delivery readiness。

### 第一屏：目标理解

采用左右对照：

**左：Human 原始需求**

保留原始表达和关键补充。

**右：HyAgent 当前理解**

- 真正问题；
- Target User；
- Desired State；
- Success Criteria。

Human 可以直接点击：

- “理解有偏差”；
- “补充需求”；
- “查看变化”。

### 第二屏：用户场景与范围

- 主场景；
- 关键异常；
- Scope；
- Non-goals；
- Constraints；
- Human Acceptance。

### 第三屏：Current Design Baseline

展示：

- 当前产品行为；
- 关键设计；
- 重要取舍；
- 影响范围；
- 兼容性；
- Open Unknown / Decision。

不是技术实现文档全文。

### 第四屏：工程推进

按用户场景显示：

- 已完成；
- 验证中；
- REWORK；
- 阻塞；
- 等待 Decision。

下面有“查看工程细节”入口。

### 底部固定区域

- Decision；
- Delivery readiness；
- 最近 Review。

---

## 7. Decision Center

### 页面目标

让 Human 快速做真正需要自己的判断。

### Decision 卡片

固定结构：

**决策问题**

一句话可判断。

**为什么现在要决定**

说明阻塞的用户场景或风险。

**选项**

每个选项展示：

- 对用户的影响；
- 对 Scope 的影响；
- 对架构/兼容的影响；
- 风险；
- 时间/资源级别（如果已知）。

**负责人建议**

明确推荐一个选项，并写出理由。

**操作**

- 选择 A / B / C；
- 要求补充信息；
- 暂缓。

普通错误不会出现在这里。

---

## 8. Delivery & Acceptance

### 页面目标

Human 能不看 Task 也判断“做成没有”。

### 第一屏：真实结果

优先显示：

- Live Demo；
- Screenshot / Video；
- Before / After；
- Device Test Entry；
- 可下载 Artifact；
- Runtime Environment。

### 第二屏：Goal 对照

- 原始目标；
- 最终理解；
- 完成范围；
- 已完成用户场景；
- Non-goals。

### 第三屏：工程可信度

- Engineering Acceptance；
- 关键 Validation；
- Evidence；
- Known Limitation；
- Remaining Risk。

### Human 操作

主按钮：

- `验收通过`
- `不通过并反馈`

次要：

- `提出范围变更`
- `暂不验收`

Reject 后不直接跳到 Task 页面，而回到 Goal，由负责人重新分类。

---

## 9. Engineering Drill-down

### 页面目标

满足技术负责人和工程师的专业追溯需求。

### 结构

左侧层级：

`Work → Action → Execution`

右侧 Tabs：

- Scope / Boundary；
- Change；
- Validation；
- Evidence；
- Observation / Logs；
- Review；
- Provider / Device Readback。

### 设计原则

- 真实工程细节完整；
- 默认不暴露给普通 Human；
- 日志折叠但不丢失；
- 自由文本 summary 不能替代 Evidence。

---

## 10. Professional Capability

主要服务 Domain/Skill 维护者和高级 Owner。

页面展示：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience Candidate。

普通 Human 最多在 Goal 中看到“当前使用了哪些能力”和来源，不需要进入该页面。

---

## 11. Administration

平台管理员使用：

- Project；
- Principal / Authority；
- Provider；
- Tool；
- Executor capability；
- Security / Egress；
- Audit；
- Team / Enterprise settings。

不能把这些后台设置混入普通 Goal 使用路径。

---

## 12. 全局交互模式

### 全局输入框

可以存在一个“告诉 HyAgent 你想做什么”的输入入口。

但提交后要落到：

- 新 Goal；
- 当前 Goal Requirement Evidence；
- Decision clarification；
- 解释请求；

而不是形成一条无法追踪的聊天消息。

### Command Palette

专业用户可以快速：

- 打开 Goal；
- 创建 Work；
- 查看 Project Fact；
- 运行 Validation；
- 打开 Evidence；

但 Command Palette 是效率工具，不是产品主结构。

### Notification

通知只关注：

- Human Decision；
- Waiting Acceptance；
- 重大风险；
- Goal blocked；
- 特别关注 Goal 的重要里程碑。

不发送所有 Task 进度。

---

## 13. Slice 0 页面范围

Slice 0 不需要一次性实现全部 9 个独立页面。

可以收敛成：

### 页面 A：Home / Project

支持：

- 项目；
- Goal 列表；
- Decision；
- Waiting Acceptance。

### 页面 B：Goal Workspace

支持：

- Requirement；
- Current Understanding；
- Scenarios；
- Design Baseline；
- Progress；
- Review / Decision / Delivery entry。

### 页面 C：Engineering Detail

支持：

- Work / Action / Execution；
- Validation / Evidence。

### 页面 D：Delivery

支持：

- 真实结果；
- Engineering Summary；
- Accept / Reject。

Project Onboarding 可以作为 Home 前的引导层。

这样 Slice 0 仍然是一个真正可用产品，而不是后台管理控制台。

---

## 14. 页面蓝图对内部架构的要求

后续架构必须能直接解释：

- Home 的数据从哪里来；
- Goal current understanding 怎样持久化；
- Design Baseline 怎样 current/superseded；
- 场景进度怎样从 Work/Review 聚合；
- Decision 为什么不会泛滥；
- Delivery 怎样引用真实工程结果而不复制第二套事实；
- Engineering Drill-down 怎样拿到可追溯 Evidence；
- Local source 不上传时 Workspace 如何展示必要信息；
- 模型/Owner 切换后页面为什么仍然保持连续。

这就是内部技术架构真正应该服务的对象。
