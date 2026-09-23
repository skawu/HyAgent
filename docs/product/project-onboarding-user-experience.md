# HyAgent Project Onboarding 用户体验

> 状态：**P0 产品设计补充 / PRODUCT FORM-FACTOR DECISION PENDING**  
> 上游：`user-operating-environment-and-usage-model.md`  
> 产品形态：`product-form-factor-and-runtime-topology.md`  
> 目的：定义用户第一次把一个真实软件工程项目交给 HyAgent 时，怎样从“我有一个项目”进入“HyAgent 已形成足够可靠的 Project Understanding，可以开始真实 Goal”。

---

## 1. Onboarding 不是配置向导

Project Onboarding 的目标不是让 Human 手工填写仓库、模块、构建命令、测试命令、技术栈、设备地址和几十项策略。

目标是：

> **Human 只提供 HyAgent 无法可靠发现或必须由 Human 授权的事实；其余由系统主动发现、形成 Candidate Project Facts，再让 Human 处理真正高影响的 Unknown / Conflict。**

---

## 2. 产品入口

当前推荐产品形态下，Local 用户的第一次使用应是：

1. 安装并启动 HyAgent；
2. 本机 Local Runtime 启动；
3. 浏览器自动打开 HyAgent Workspace；
4. 用户选择“接入项目”；
5. Workspace 请求 Local Runtime 发现本地工程事实；
6. 用户只处理真正需要确认的高影响项。

Team/Enterprise 用户可以直接从浏览器进入已有 Project；只有需要访问本地源码/设备的人才需要连接自己的 Local Runtime。

该形态仍等待 Human Product Form-factor Decision 正式确认。

---

## 3. 用户可以怎样开始

### 打开本地项目

典型工程师路径。

选择本地目录/工作区后，由 Local Runtime 读取允许范围内的源码、配置和工具信息。

### 连接 GitHub / GitLab 项目

适合远程仓库作为重要事实源的项目。

连接 Provider 不代表源码必须复制到 Shared Server；源码是否需要本地 checkout 由后续工程工作决定。

### 加入团队已有 Project

产品/技术负责人可以 Browser-only 进入已有 Project；工程师需要本地工程能力时再关联 Local Runtime。

### 从设计资料开始

没有完整代码的早期项目也可以从文档、PRD、原型、架构资料形成 Project Understanding。

---

## 4. Human 最少提供什么

系统优先让 Human 回答无法可靠推导的事情：

- 这是什么产品/项目；
- 当前希望 HyAgent 帮什么；
- 哪些数据不能离开本地；
- 哪个仓库/目录是当前目标；
- 哪些设备或环境允许访问；
- 哪些高风险操作必须再次确认。

能从项目事实可靠发现的内容，不要求 Human 重复填写。

---

## 5. HyAgent 主动发现什么

Candidate Project Facts 至少覆盖：

- repository / module topology；
- product/docs/ADR；
- technology stack；
- build entry；
- test/validation entry；
- CI；
- runtime/deployment；
- device；
- branch/version information；
- accepted project rules；
- security/source boundary；
- known failures；
- available professional capabilities。

发现来源要可追溯，不能只给 Human 一个“AI 认为”。

---

## 6. Onboarding 页面怎样表现

页面主结构建议：

```text
接入 HyAgent Project

[来源]
✓ 本地目录：F:/workspace/huayan
✓ Git Provider：skawu/huayan

[正在理解]
✓ 仓库结构
✓ 主要技术栈
✓ Build 入口
✓ Test 入口
✓ 设计文档
✓ Runtime / Device
○ CI 读取中

[需要你确认]
! 当前正式开发事实：main 还是 develop？
! 源码是否允许外部模型访问？

[以后可以再补]
○ 测试设备 B 当前离线
○ 企业发布环境未连接
```

重要的是让 Human 看见：

- 系统正在理解什么；
- 哪些已经有可靠 Evidence；
- 哪些只是 Candidate；
- 哪些真的需要 Human。

---

## 7. 高影响 Unknown 的判断

只有影响以下事项的 Unknown 才应该主动打断 Human：

- current source truth；
- data/source egress；
- destructive device/deploy action；
- accepted product/design baseline；
- authority；
- acceptance boundary；
- 无法恢复的关键业务事实。

普通信息缺失可以：

- 后续发现；
- degraded continue；
- 在相关 Goal 真正需要时再刷新。

---

## 8. Onboarding 完成后的 Project Workspace

用户不看到一份长 Prompt，而是看到项目事实摘要：

- 项目是什么；
- 当前 Slice / Version；
- 主要模块/仓库/设备；
- Build/Test 入口；
- 当前 Source / Security Boundary；
- 已启用 Domain / Skill；
- 关键 Unknown / Risk；
- 当前 Goal；
- Local Runtime / Provider 连接状态。

这样下一次进入项目时不需要重新解释背景。

---

## 9. Local 与 Team 的差异

### Local

Project Facts、Goal、Design、运行状态可以全部保存在本机后台；Workspace 通过浏览器访问本机 Host；无需中央服务器。

### Team

共享 Server 保存团队需要共享的 Project/Goal/Design/Decision/Review/Delivery 语义；工程机器的 Local Runtime 提供源码、Build、Device 等本地能力。

因此 Onboarding 不应该把“上传全部代码到 Server”当成默认动作。

---

## 10. Onboarding 的成功条件

完成后必须能够回答：

- 这个 Project 是什么；
- 代码/文档/设备在哪里；
- 当前 source truth 是什么；
- 怎样 Build / Test；
- 哪些内容允许外发；
- 负责人能否从这些事实开始理解真实 Goal；
- 哪些重要 Unknown 仍存在；
- Human 是否知道自己还需要决定什么。

如果系统只能生成一段项目摘要，但无法让后续 Goal 真正执行 Build/Test/Device 工作，就不算 Onboarding 成功。
