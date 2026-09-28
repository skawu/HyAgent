# HyAgent 产品基线补充 — 责任边界纪律 V1

> 状态：CURRENT PRODUCT BASELINE AMENDMENT / ACTIVE
> 来源 Evidence：`HRE-20260928-016`、`HRE-20260928-017`
> Requirements Analysis：`.agents/requirements/analysis/responsibility-boundary-confusion-prevention-v1.md`、`.agents/requirements/analysis/responsibility-boundary-system-invariant-v1.md`
> Design Contract：`docs/design/responsibility-boundary-invariants-v1.md`
> 适用：HyAgent 自身工程设计，以及 HyAgent 后续为用户形成的软件工程解决方案。

## 1. 目的

HyAgent 不得把调用关系、部署位置、能力支持、产品捆绑、生命周期责任和资源归属混为一谈。

稳定原则：

> **先判定责任，再讨论部署；先确定谁拥有，再计算谁的资源。位置不能替代责任，调用不能替代所有权。**

> **任何关系事实都不能自动升级成责任事实。系统必须宁可保留 Unknown，也不能用关系事实臆造 Ownership / Lifecycle / Resource / Packaging / Authority。**

## 2. P0 产品要求

### PBA-BOUNDARY-001 — 方案必须显式建模责任边界

对于会影响架构、安装、运行、资源、安全或运维的组件/能力，HyAgent 必须区分：

- 能力角色；
- 所有权；
- 部署位置；
- 安装责任；
- 生命周期责任；
- 资源归属；
- 故障域；
- 数据边界；
- Authority；
- 是否捆绑/可选/仅集成。

不得使用“本地”“外部”“由 HyAgent 调用”等单一标签代替上述多维事实。

### PBA-BOUNDARY-002 — 禁止隐式边界偷换

HyAgent 必须把以下非等价关系作为稳定规则：

- 被 HyAgent 调用，不等于由 HyAgent 拥有；
- 运行在本机，不等于属于 HyAgent 进程；
- 支持接入，不等于产品必须捆绑；
- 能力存在，不等于默认启用或强制依赖；
- 集成某 Runtime，不等于 HyAgent 管理其生命周期；
- 用户环境总资源，不等于 HyAgent Core 资源。

### PBA-BOUNDARY-003 — 同一边界事实必须跨方案一致

Architecture、Technology Selection、Installation、Runtime Topology、Resource Budget、Security、Validation 对同一组件的责任边界必须来自同一当前事实。

出现 Ownership / Lifecycle / Resource Owner 等冲突时，应进入 REWORK/澄清，不能静默选择一份文档继续。

### PBA-BOUNDARY-004 — 边界未知时先恢复上下文，再精准询问 Human

HyAgent 应优先从当前产品事实、代码、配置、部署环境、官方资料和用户已有约束恢复边界。

只有仍存在会实质改变方案的未知项时，才向 Human 询问，并应说明：已知事实、未知边界、可能选项、影响与建议。

### PBA-BOUNDARY-005 — 责任事实必须有独立证据，禁止由关系事实隐式派生

调用、连接、支持、兼容、发现、集成、部署位置等关系，只能说明组件之间存在联系。

Ownership、Installation Owner、Lifecycle Owner、Resource Owner、Failure Domain、Packaging、Requirement Level、Authority 等责任事实必须具有独立 Evidence / Accepted Decision / 可验证配置或合法派生依据。

当依据不足时，系统必须保持 `UNKNOWN / UNRESOLVED`，而不是让模型依据常识、命名、localhost 或“被我调用”自动补齐。

### PBA-BOUNDARY-006 — 系统必须用不变量与自动测试防止责任升级

该问题不得只依赖 Prompt、Agent 经验或人工 Review 防止。

HyAgent 必须在事实模型、派生规则、方案 Gate、跨文档一致性检查和自动化测试中共同执行责任边界不变量；至少验证：

- remote → localhost 不能自动改变 Ownership/Lifecycle/Resource/Packaging；
- available → true 不能自动变成 required/authorized；
- integrated → true 不能自动改变 installation/lifecycle ownership；
- 责任冲突必须阻断受影响派生结果，而不是 latest-write-wins。

## 3. Human-facing 表达

Human 不需要看到复杂 Schema，但方案中应能清楚回答：

> 这个能力是谁的？HyAgent 只是调用，还是负责安装和运行？资源算到谁？失败是谁的问题？是不是用户必须安装？

必要时可展开“责任边界”详情。

## 4. 实现方向

可执行 HyAgent 后续应具备：

- Responsibility Boundary Card / Component Boundary Fact；
- 关系事实与责任事实分型；
- `UNKNOWN / UNRESOLVED` 一等状态；
- Responsibility Boundary Invariant Validator；
- Boundary Gate；
- 跨文档一致性检查；
- 安装清单、进程树、SBOM、资源测量与设计事实对照；
- metamorphic/reference tests；
- Human Correction 驱动的边界规则学习，但不把单个案例过度泛化。

## 5. 对现有基线的影响

本补充不回滚已通过的 Product / Architecture / Detailed Design / Technology Selection。

它增强方案形成和验证纪律，并要求后续事实模型与实施任务具备承载责任边界和强制系统不变量的能力。
