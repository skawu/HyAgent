# HRE-20260928-020 — HyAgent 必须有效解决连续 Agent 跑偏这一类产品通病

> 类型：Human Requirement Evidence  
> 日期：2026-09-28  
> 状态：ACTIVE

## Human 原话

> “这是很多产品的通病，HyAgent要能有效解决这个问题”

## Provenance / Context

该要求发生在 HyAgent 自身 dogfooding 暴露连续执行偏航之后。前序事实已经确认：局部合理动作可以在缺少 Goal-level 控制闭环时持续扩张，最终造成范围膨胀、Evidence 不增长、Blocker 未推进且 Human 失去当前状态感知。

本条 Evidence 进一步明确：这不是一次性修复，也不是仅用于 HyAgent 自研过程的治理规则，而应成为 HyAgent 面向用户时的核心产品能力，用来系统性降低长期 Agent 工作中的目标偏航、范围偏航、证据偏航和阻断偏航。

## 不应过度解释为

- 不代表承诺任何 Agent 永不犯错；
- 不代表 Human 必须频繁确认每一步；
- 不代表通过减少自主性来避免风险；
- 不代表只做偏航告警而不自动纠偏。

产品目标应是：让 Agent 可以持续自主工作，同时由 HyAgent Runtime 持续守住 Goal、Scope、Evidence、Authority、Blocker 与 Stop Condition，并在偏航扩大前自动限制、重规划或升级真正需要 Human Authority 的决策。
