# HyAgent Project Intelligence 与事实新鲜度

> 状态：Architecture Design V1 / P0 CANDIDATE  
> 目的：定义“当前项目真实是什么”由哪些事实构成、谁负责更新、怎样判断 stale，以及 Local / Team / Offline 场景下如何保持可用。

---

## 1. 为什么 Project Intelligence 必须独立设计

HyAgent 如果每次都从仓库、聊天和几个文档重新猜项目状态，会导致：

- Owner 反复理解同一个项目；
- 旧架构或旧命令被继续使用；
- 新 Agent 不知道真实 build/test/device 情况；
- Project-specific 事实被错误提升成全局 Skill；
- stale Provider 状态影响高风险 mutation；
- 本地源码和团队共享控制面之间没有边界。

Project Intelligence 解决的是：

> **当前这个项目到底是什么、现在处于什么状态、哪些事实可信、哪些已经过期。**

它不是“长期 Memory”的别名，也不是把整个仓库索引一遍。

---

## 2. Project Intelligence 的事实域

至少包括：

### 2.1 Identity / Scope

- project identity；
- product/release/slice；
- repositories / assets / devices / environments；
- ownership / organization boundary。

### 2.2 Architecture Facts

- module map；
- dependency boundary；
- accepted ADR；
- public/internal interfaces；
- runtime topology。

### 2.3 Technology Facts

- language/framework versions；
- compiler/toolchain；
- platform / OS / architecture；
- third-party dependencies；
- compatibility constraints。

### 2.4 Build / Test / Validation

- build entry；
- test commands；
- validation recipes；
- CI mapping；
- environment requirements。

### 2.5 Runtime / Device

- runtime environments；
- device identities/types；
- firmware/software versions；
- deployment path；
- diagnostic access。

### 2.6 Governance / Security

- Project policy；
- authority rules；
- source egress boundary；
- secret handling；
- provider bindings；
- permitted tools/executors。

### 2.7 Domain / Knowledge

- enabled Domain / Scenario；
- accepted project Skills；
- known Failure Signatures；
- project-specific Validation Recipes；
- compatibility exceptions。

---

## 3. Project Fact 的 owner 不是统一的

不同 Project Facts 有不同 source of truth。

例如：

| Fact | Primary source/owner | HyAgent 角色 |
| --- | --- | --- |
| Project identity | HyAgent/Product admin | canonical semantic |
| repository topology | Project config + Provider | semantic + readback |
| accepted architecture decision | Project ADR / HyAgent accepted fact | index + provenance |
| compiler version | repository/toolchain files / build env | observed + version-bound |
| branch head | VCS Provider | runtime-fresh external fact |
| build command | accepted project config/docs | version-bound fact |
| CI result | CI Provider | external observed fact |
| device firmware version | Device | runtime-fresh observed fact |
| source egress policy | Project policy | canonical governance fact |
| known failure signature | Project/Knowledge lifecycle | versioned professional fact |

HyAgent 不应该把这些全部变成“自己随便改的一张 Project Profile 表”。

---

## 4. Project Profile 与 Project Intelligence

### Project Profile

表示相对稳定的项目定义和治理配置。

例如：

- identity；
- provider bindings；
- repository topology；
- source boundary；
- build/test policy；
- domains/skills；
- compatibility class。

### Project Intelligence

范围更广，包含：

- Project Profile；
- observed current facts；
- accepted ADR / design；
- current Slice；
- runtime/device state；
- known failures；
- freshness / provenance。

因此：

`Project Profile ⊂ Project Intelligence`

不能把 Project Profile 设计成一个无限膨胀的万能配置对象。

---

## 5. Freshness 模型

Project Facts 不使用统一 TTL。

### Stable

变化极少，例如：

- project identity；
-长期产品定位；
- accepted governance principle。

### Version-bound

只对某个版本/commit/release 有效，例如：

- module map；
- dependency；
- build command；
- compiler version；
- architecture doc；
- test suite mapping。

### Runtime-fresh

需要接近实时 readback，例如：

- current branch/head；
- active deployment；
- CI state；
- device connection；
- firmware version；
- provider permission。

### Ephemeral

仅用于短期运行：

- progress；
- temporary stdout；
- transient diagnostics；
- worker heartbeat。

---

## 6. Freshness Requirement 由动作决定

同一条 Fact 是否需要 refresh，取决于当前动作风险。

例如：

### 阅读设计

不需要刷新 remote branch head。

### 生成代码建议

可能只需要 version-bound source snapshot。

### push / merge

必须刷新 current remote state / permission / target precondition。

### device flash

必须刷新 device identity / firmware / availability。

因此不是“Owner 每次启动把所有 Provider 全部刷新一遍”。

目标是：

> **按 Action Dependency 做最小必要 Fresh-read。**

这样也减少资源消耗和外部 API 压力。

---

## 7. Fact Update Model

Project Fact 可以通过不同方式更新：

- Human confirmed；
- repository change observed；
- Provider readback；
- CI/build observation；
- device observation；
- accepted ADR / design；
- maintained project scanner；
- explicit import/onboarding；
- Owner inference proposal + acceptance。

关键要求：

- source 类型清楚；
- observed_at/version 清楚；
- inference 不自动等于 accepted；
- stale/superseded 可识别；
- 高影响 fact 的 update 有 Authority。

---

## 8. Context Snapshot 与 Project Intelligence

Context Snapshot 不是 Project Intelligence 的复制。

一次 Owner/Executor 工作只引用当前需要的：

- facts；
- source ranges；
- docs；
- Skill/Pattern；
- Evidence；
- external snapshots。

Snapshot 应能记录：

- selected refs；
- selected versions；
- freshness；
- omitted sensitive data；
- model/provider constraint；
- reason / applicability（可选）。

这样以后可以解释“当时为什么做出这个判断”，而不要求存模型私有思维链。

---

## 9. Local-only Facts

某些项目事实不能离开本机，例如：

- private source tree；
- secret path；
- local device credential；
- proprietary build artifact；
- restricted logs。

目标架构允许：

- Team/Cloud Control Plane 只保存 metadata/reference；
- Local Runtime 保持 sensitive payload；
- Owner 通过经过 policy 过滤的 Context 使用这些事实；
- Review 只上传必要 Evidence 摘要/哈希/结果。

Canonical semantic 不要求 payload 统一上传。

---

## 10. Shared vs Local Facts

Team 模式下可以分为：

### Shared Semantic Facts

例如：

- Project identity；
- Goal；
- Design Baseline；
- accepted ADR；
- Work；
- Review；
- Delivery；
- policy；
- Domain/Skill metadata。

### Local Observed / Sensitive Facts

例如：

- local checkout state；
- local build cache；
- secret；
- device private access；
- restricted source；
- local diagnostics payload。

### Sync / Reference

共享层可以保存：

- identity；
- version/hash；
- availability；
- owner/local node；
- evidence summary；
- freshness marker。

不要求复制敏感 payload。

---

## 11. Offline / Intermittent Executor

Local Executor / Device Worker 可能暂时离线。

架构要求：

- 已授权 Action Boundary 可以明确有效期/前置条件；
- 离线期间产生的 Observation 保留本地 provenance；
- reconnect 后不能直接覆盖 current facts；
- 需要重新检查 relevant baseline / Authority / target state；
- stale execution result 只能作为历史 Evidence，除非仍满足 current boundary。

具体离线队列和同步协议后置。

---

## 12. Project Onboarding 的目标边界

最终理想状态下，HyAgent 接入新项目时应该尽量自动建立 Project Intelligence：

- 识别 repo / module / build / test；
- 发现 architecture/docs/ADR；
- 识别 provider/CI；
- 识别 local/device constraints；
- 形成 Candidate Project Facts；
- 对高影响未知项请求 Human/Owner 确认；
- 逐步稳定 Project Profile。

但 Slice 0 不要求完整自动 onboarding。

Slice 0 可以从受控的初始 Project Profile + 手工确认关键 facts 开始。

---

## 13. Conflict Resolution

如果不同来源给出冲突 Project Facts：

例如：

- README 写 Qt 6.5，但 build config 是 Qt 6.8；
- Project Profile 写 branch `main`，Provider 已切 `develop`；
- device inventory 写 firmware A，真实设备是 B。

系统应：

1. 标记 conflict；
2. 根据 fact type / source authority 判断优先级；
3. 对高影响动作 fail-closed；
4. 允许 Owner 形成 corrected candidate；
5. 保留旧 provenance。

不能悄悄选“看起来最新的一条”。

---

## 14. Slice 0 最小 Project Intelligence

Slice 0 只需要保证：

- Project identity；
- source/repo identity；
- basic architecture/module facts；
- build/test/validation；
- source/security boundary；
- current relevant provider facts；
- one real execution target；
- accepted project decisions；
- freshness rules for high-impact actions。

不需要：

- 全仓向量索引；
- 全自动 architecture inference；
- enterprise CMDB；
- 全量 device inventory；
- continuous everything scanner。

---

## 15. Architecture Gate

Project Intelligence 当前结论：**PASS CANDIDATE**。

Round 2 继续验证：

- repository version changes after Design Baseline；
- local source never leaves machine；
- Provider unavailable；
- stale device firmware fact；
- Team Control Plane + local-only executor；
- conflicting build/version facts；
- Owner handoff with stale project snapshot。

具体 index、database、scanner、sync protocol、vector search 和 filesystem watcher 后置到 Technology Selection。
