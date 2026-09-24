# HyAgent Self-hosting Learning Candidates V1

> 状态：CANDIDATE  
> 来源：`RE-HUM-009`、`RE-HUM-010` 及本轮 Requirements/Product Design REWORK  
> 目的：把本次真实开发中的沟通与设计失败拆成可 replay、可验证、可 promotion 的 Candidate 资产。

---

## FS-HORIZON-COLLAPSE-001 — Target / Realization Horizon Collapse

### Signature

以下现象同时或部分出现时命中：

- 讨论对象是 Product Requirements / Product Vision；
- 文档以 Slice/Release/当前实现难度决定 Requirement 是否存在或是否重要；
- 长期能力仅因为“当前不做”而从 Target Product 中消失；
- Human 后续出现“不要只局限眼前 / 这是长期规划 / 以后也要考虑”等纠正；
- Roadmap/Slice 获得了修改 Target Requirement Truth 的隐性 Authority。

### Root Cause Candidate

语义层级未显式分离：

`Target Product Truth`、`Realization Order`、`Current Task Scope`、`Implementation Constraint` 被 Owner 合并理解。

### Failure Attribution

- Owner / Design Failure；
- System / Governance Failure。

### Counterexample

如果 Human 明确说“只定义本季度 MVP，不讨论长期产品”，则不应强制把所有长期能力塞进当前 MVP Acceptance；但仍不能把 MVP 误标成最终产品。

---

## G-HORIZON-SEPARATION-001 — Horizon Separation Guard

### Trigger

进入以下 Artifact 的 Owner Gate / Human Gate 前：

- Product Vision；
- Product Requirements；
- Product Design；
- System Architecture；
- Product Roadmap。

### Checks

1. Target Product 与 Realization 是否分离？
2. Requirement importance 是否被 current slice 替代？
3. 是否存在“当前不实现，所以长期不存在”的推导？
4. 如果删除当前实现限制，目标产品定义是否会改变？
5. 是否覆盖个人→团队→企业、单项目→多项目、当前 Provider→替代 Provider 等合理长期变化轴？
6. Roadmap 是否只描述兑现顺序，而没有修改 Requirement Authority？

任一关键检查失败：Gate=`REWORK`。

---

## P-TARGET-FIRST-REALIZATION-SECOND-001 — Target-first / Realization-second Pattern

### Applicability

适用于产品、需求、平台、长期系统能力设计。

### Pattern

先回答：

> 最终产品为了兑现愿景必须是什么？

再回答：

> 如何从简单到复杂实现？

稳定事实链：

`Evidence → Target Requirements → Target Product Design → Realization Profile → Architecture → Detailed Design → Implementation`

### Anti-pattern

`当前技术/资源/Slice → 功能清单 → 反推产品终态`

---

## EXP-HYAGENT-SELF-001 — 垂直 Slice 必须由完整 Target Model 约束

### Evidence

HyAgent 自身产品设计先强调 real-use-driven vertical slice，在缺少独立 Target Product Model 时，Owner 将多项长期能力按 Slice 0 是否需要来判断，最终触发 Human `REWORK`。

### Candidate Learning

“从简单到复杂实现”和“面向最终目标设计”不是二选一：

- Target Model 保证长期方向不被近期实现污染；
- Vertical Slice 保证产品不是一次性大而全建设；
- Roadmap 负责连接二者。

### Promotion Rule

当前只保持 `CANDIDATE`。

至少需要在以下不同场景 replay 后再考虑 Accepted：

- 一个面向长期平台产品的 Feature 规划；
- 一个明确仅限当前版本的 Bug/修复需求；
- 一个企业级能力后置但需要预留边界的需求；
- 一个技术架构设计场景；
- 一个非 HyAgent 项目（例如 Huayan / HyRemoteView）验证是否仍成立。

---

## 当前 Replay 计划

### Replay A — HyAgent Product Requirements

期望：能够同时保留完整 Target Product 与 Slice 0 Roadmap，不互相污染。

### Replay B — Huayan 平台能力

期望：长期 Designer/Runtime/模型驱动能力与当前版本 WBS 分离。

### Replay C — HyRemoteView

期望：长期 Remote Diagnostics 产品边界与当前 G3 PoC 技术范围分离。

### Replay D — Current-version Bug

期望：Human 明确限定当前版本时，Guard 不应强制把任务扩展成长期产品重构。

---

## Promotion Gate

Candidate 只有满足以下条件才可进入 Accepted Experience/Pattern：

- 真实 Evidence 可追溯；
- Root Cause 在多个案例中成立；
- 至少存在一个反例测试；
- Guard 能在提交 Human 前发现同类问题；
- 不造成明显过度设计；
- Scope 明确；
- Owner Semantic Review PASS；
- 涉及产品/组织级治理规则时，按 Authority 进入 Human/Organization Acceptance。
