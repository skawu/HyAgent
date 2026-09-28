# HyAgent Implementation WBS V1

> 状态：**CURRENT IMPLEMENTATION MAINLINE**  
> 上游：Accepted Product / Architecture V2 / Detailed Design V1 / Technology Selection V2  
> 技术验证：`../technology/technology-validation-plan-v2.md`  
> 原则：**先验证会推翻主路线的高风险假设，再形成最小可用垂直切片，再进入更大范围实现。**

---

# 1. WBS 目标

本 WBS 不是把 TP-01..TP-20 平铺成 20 个互不相关任务，而是按依赖关系和产品价值组织工程推进。

当前主线：

```text
Phase 0A 核心底座验证
        ↓
Phase 0B 产品工作台 / IDE / MCP 闭环
        ↓
Phase 0C 模型资格 / 耐久执行 / 独立验证
        ↓
MVS-01 最小可用垂直切片
        ↓
真实用户试用
        ↓
Evidence 驱动路线复评
        ↓
Phase 0D Team / Enterprise 验证
        ↓
后续产品 Slice
```

其中任何 hard blocker 失败：

`Validation Evidence → Technology REWORK → 更新相关技术基线 → 重做 Proof`

不得在失败技术假设上继续堆业务实现。

---

# 2. Phase 0A — 核心底座验证

目标：证明 HyAgent 单机产品最关键的运行边界成立。

## P0A-01 Desktop ↔ Runtime 契约

对应：TP-02

验证：
- Qt/C++ ↔ Go IPC；
- streaming / cancel / reconnect；
- UI crash 后 runtime 保持；
- runtime restart 后 UI 恢复；
- version mismatch；
- Windows 首验，Linux/macOS 建立后续验证路径；
- 安装/卸载不破坏 Workspace facts。

阻断：失败则 Qt + Go 双进程路线返回技术选型返工。

## P0A-02 Semantic Fact Repository

对应：TP-03

验证：
- SQLite schema / migration；
- Requirement / Product / Goal 最小事实关系；
- current truth materialization；
- provenance；
- transaction / WAL / FTS5；
- crash recovery；
- deterministic export/import；
- content-addressed payload integrity。

阻断：任何 silent fact/provenance loss 都视为 FAIL。

## P0A-03 Model Provider 最小能力路由

对应：TP-04

先完成至少两个 Provider，随后补第三个：
- official SDK；
- streaming；
- tool calling；
- structured output；
- cancellation / retry / usage；
- provider capability profile；
- model switch 不改变 Goal identity。

阻断：若统一层必须牺牲关键 Provider 能力才能工作，则重做 Capability Router。

## P0A-04 MCP 基础互操作

对应：TP-06

验证：
- official MCP SDK；
- local stdio；
- remote Streamable HTTP；
- discovery / tools / resources；
- timeout / cancel / crash recovery；
- 不自研 MCP wire parser。

## P0A-05 Native Agent Loop 边界

对应：TP-11 Native Go executor 部分

验证：
- model turn；
- tool loop；
- cancellation；
- retry budget；
- context refresh；
- execution events；
- Evidence persistence；
- Goal / ADS / Authority 不依赖 Provider session。

## P0A-06 Qt License / LTS / Supply Chain Readiness

对应：TP-20

在继续扩大 Qt 代码基线前明确：
- 实际 license；
- LTS patch / security update 获取方式；
- 动态/静态链接策略；
- notices / SBOM；
- Qt 版本迁移策略。

> P0A 完成条件：P0A-01..06 均有可复现 Evidence；所有 hard blocker PASS。

---

# 3. Phase 0B — 产品工作台 / IDE / MCP 闭环

目标：证明“HyAgent 产品工作台 + 专业 IDE + 受控工具”的产品形态不会在工程上割裂。

## P0B-01 Qt 产品工作台 ↔ IDE Bridge

对应：TP-01

最小行为：
- HyAgent 打开 Product / Goal；
- 一键跳转 IDE workspace / file / line；
- IDE companion 可读当前 Goal / Requirement summary；
- IDE 可回传 current file / selected change / Evidence reference；
- 不复制粘贴上下文。

这里不验证“最终用户一定喜欢”，只验证技术闭环和可用性下限。真实产品路线由 MVS 后用户 Evidence 再判断。

## P0B-02 MCP 治理包裹

对应：TP-07

证明完整链：

`MCP capability → HyAgent Authority / Policy → Authorized Action → MCP call → Evidence`

验证：
- read / mutation 分级；
- data egress deny；
- Human approval；
- credential boundary；
- audit；
- MCP 调用成功 != Engineering Acceptance。

## P0B-03 HyAgent as MCP Server

对应：TP-09

至少向一个 coding client 暴露：
- current Product / Goal / Requirement；
- Evidence metadata；
- 受控 Evidence candidate mutation。

## P0B-04 Git / LSP / DAP / Existing IDE 复用

对应：TP-13

证明：
- system Git / worktree；
- 至少两类语言 LSP；
- 一个 DAP debugger；
- HyAgent 只关联 Goal / Evidence，不重造通用 IDE 能力。

> P0B 完成条件：可以从 HyAgent Goal 无损进入专业 IDE，再把代码/验证上下文带回 HyAgent。

---

# 4. Phase 0C — 模型资格、耐久执行与独立验证

目标：证明 Agent 系统不是“能调用模型就算完成”。

## P0C-01 Model Qualification

对应：TP-05

建立 Owner / Executor 小型真实任务集，输出：
- capability probe；
- quality / reliability；
- latency / cost；
- qualification record；
- fallback recommendation。

## P0C-02 Framework Adapter Boundary

对应：TP-11 Framework Adapter 部分

至少 PoC 一个成熟 Agent Framework worker；证明：
- 可委托 Work Package；
- 可回传 artifact / result / trace；
- Framework session 不是 Goal truth；
- Framework 可替换。

## P0C-03 Local Durability / Temporal Threshold

对应：TP-12

先用 SQLite state machine 走通：
- runtime crash；
- machine reboot；
- long tool wait；
- Human interrupt/resume；
- retry。

然后形成“什么时候才值得引入 Temporal”的明确阈值。

## P0C-04 Playwright Validation / Evidence

对应：TP-14

证明：
- 浏览器验证可产生独立 Evidence；
- screenshot / trace / test result 可归档；
- Agent 生成测试和独立验证可区分；
- mutation 受 Authorized Action 控制。

## P0C-05 Provider-managed vs HyAgent-managed MCP

对应：TP-08

选择一个远程 SaaS MCP 做对比，形成可执行路由规则，而不是全局只允许一种模式。

> P0C 完成条件：至少一个 Owner/Executor 角色组合经过模型资格验证，长任务可恢复，验证 Evidence 可独立于执行结果产生。

---

# 5. MVS-01 — 单机最小可用垂直切片

目标：尽早让真实用户用 HyAgent 完成一个完整的软件工程 Goal，而不是等所有平台功能开发完。

## 用户可见闭环

```text
打开 / 创建 Workspace
→ 查看当前 Product
→ 创建一个真实 Goal
→ HyAgent 理解 Requirement / Scope
→ Owner 拆解 Product Outcome / Work Package
→ Executor 在隔离 Worktree 执行
→ 使用模型 + MCP / Git / IDE 完成工程工作
→ Build / Test / Validation
→ Evidence 汇总
→ Engineering Acceptance
→ Human 查看产品变化并验收
→ Product Baseline 更新
```

## MVS 必须包含

- Product / Goal 最小工作台；
- Requirement Evidence 最小录入与追踪；
- 一个 Owner + 至少一个 Executor；
- 至少两种可切换模型 Provider；
- MCP tool；
- Git/worktree；
- IDE Bridge；
- Build/Test Evidence；
- Engineering Acceptance；
- Human Product Acceptance；
- Product Progress 与 Engineering Progress 分离；
- crash/restart 后 Goal 可恢复。

## MVS 明确不要求

- Team Server；
- Enterprise；
- 完整 IDE；
- A2A 默认启用；
- Capability marketplace；
- Kubernetes / microservices；
- 所有 TP 一次性完成。

## MVS 用户验证重点

- 用户是否理解当前 Product / Goal；
- 用户是否仍被迫当 Owner/Executor 的消息中转；
- HyAgent ↔ IDE 切换是否造成明显割裂；
- 用户是否大量绕过 HyAgent 长时间停留在 IDE；
- Product Progress 是否比 task percentage 更有意义；
- Human Decision 是否只在真正需要时出现；
- Evidence / Acceptance 是否帮助用户判断“真的完成了”。

MVS 的真实用户 Evidence 可以触发 Product / Architecture / Technology 的受控复评。

---

# 6. Phase 0D — Team / Enterprise 技术验证

该阶段不阻断 MVS-01 的单机用户验证。

## P0D-01 A2A External Agent

对应：TP-10。

## P0D-02 Team Semantic Sync / Local-sensitive Evidence

对应：TP-15。

## P0D-03 Team Server Minimal Deployment

对应：TP-16。

## P0D-04 OCI / ORAS Capability Artifact

对应：TP-17。

## P0D-05 Sigstore / Cosign / Offline Enterprise Trust

对应：TP-18。

## P0D-06 `.hycap` Offline UX Wrapper

对应：TP-19。

若没有明显用户价值，允许直接退役 `.hycap` 名称。

---

# 7. 执行优先级与并行关系

## 必须串行在前

1. P0A-02 Facts；
2. P0A-05 Native Agent Loop；
3. P0A-03 Provider Router；
4. P0A-04 MCP；
5. P0A-01 Desktop/Runtime IPC；
6. P0B-02 Governance。

它们共同形成最小可执行主干。

## 可在主干稳定后并行

- P0B-01 IDE Bridge；
- P0B-03 HyAgent MCP Server；
- P0B-04 Git/LSP/DAP；
- P0C-01 Model Qualification；
- P0C-03 Durability；
- P0C-04 Playwright。

## Team / Enterprise 延后

P0D 不应阻塞 MVS-01，除非单机验证暴露出必须提前调整的共享事实架构问题。

---

# 8. 每个 WBS 项的完成定义

每个项至少提供：

1. Requirement / Architecture / Technology mapping；
2. 实现或 PoC；
3. 可复现命令/环境；
4. PASS / FAIL 判据；
5. 测试结果；
6. 原始 Evidence；
7. Owner Review；
8. 若失败：明确返回哪个技术判断，不允许静默改需求。

“代码已提交”不能单独作为完成条件。

---

# 9. 当前执行入口

第一执行批次：**P0A 核心底座验证**。

启动顺序：

`P0A-02 → P0A-05 → P0A-03 → P0A-04 → P0A-01 → P0A-06`

原因：先固定事实与 Agent runtime 主干，再接模型/MCP，最后接 UI/runtime 包装，可以最大限度降低前期返工。

P0A 通过后，不等待所有 Team/Enterprise 技术验证，直接进入 P0B/P0C 并尽快形成 MVS-01。
