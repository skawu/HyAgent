# ADR-0001 — Design First, Migration Second

- Status: Accepted for System Design Baseline
- Date: 2026-09-22
- Decision source: Human Owner / HyAgent #14

## Context

HyAgent 的 Engineering Control Plane 起源于 Huayan 内部 ADS 实现。Huayan 已经存在较完整的规则、Schema、测试和执行机制，但这些实现同时包含项目特定约束、历史兼容逻辑和仍在演进的候选能力。

如果先做代码搬运，再讨论 HyAgent 的目标架构，现有实现会反向定义产品边界；迁移速度会替代系统设计成为主要驱动力。

此前在规划中曾短暂混淆“当前已接受的 Owner-centric bounded execution”和“仍在开发的 Worker Assignment Loop”，说明这一风险已经真实发生。

## Decision

HyAgent 采用固定顺序：

```text
System Design
-> Design Review / Design Gate
-> Capability Map
-> Usable Slice + Technical Wave
-> Migration Mapping
-> WBS / Atomic Tasks
-> Implementation
-> Conformance / Acceptance
```

Huayan source implementation 只具有以下角色：

- provenance source；
- implementation evidence；
- reference consumer；
- candidate reuse source。

它不是 HyAgent 的 Architecture Authority。

在 HyAgent #14 System Design Baseline V1 通过 Design Gate 前，大规模 Core extraction 保持 HOLD。

## Migration disposition

每个来源对象必须对照目标 Capability 分类：

- `REUSE_EXACT`
- `ADAPT_TO_TARGET`
- `REWRITE_FROM_CONTRACT`
- `PROJECT_SPECIFIC`
- `PROVIDER_SPECIFIC`
- `REFERENCE_ONLY`
- `RETIRE_REJECT`

“代码已经存在”不是迁移理由。

## Consequences

收益：

- 避免把 Huayan 偶然约束固化进 HyAgent；
- 明确 accepted / candidate / historical 的事实层级；
- 允许在设计要求不匹配时重写，而不是迁就旧实现；
- 迁移结果可以按目标 Capability 和 Conformance 验证。

代价：

- 代码迁移启动时间后移；
- M0 manifest 需要在 Capability Map 完成后重新分类；
- 旧 ADS 文档和 Issue 需要逐步 supersede。

## Supersession

旧的 migration-first roadmap 继续作为历史输入，不再独立授权开发顺序。HyAgent 的开发顺序由 System Design、Usable Slice 和真实使用结果共同决定。
