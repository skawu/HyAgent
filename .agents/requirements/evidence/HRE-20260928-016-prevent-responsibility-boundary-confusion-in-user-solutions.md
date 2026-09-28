# HRE-20260928-016 — 防止 HyAgent 在用户方案中混淆责任边界

> Evidence Type：Human Requirement / Product Correction
> 状态：ACTIVE
> 日期：2026-09-28

## Human 原始表达

> “像这类的问题，你为什么会弄混？HyAgent用户使用时如何避免这种问题”

## Context

前序讨论中，HyAgent 在 Desktop 资源预算分析时曾把“本地大模型”错误地并入 HyAgent 自身运行负担。Human 随后明确纠正：本地大模型属于模型 API / Provider Runtime 问题，HyAgent 只需支持接入本地大模型，不应承担模型 Runtime 的部署和资源边界。

本条进一步要求：不能只修正当前案例，还必须解释造成混淆的机制性原因，并形成 HyAgent 面向未来用户时可执行的防错机制，避免把外部 Provider、Tool、Runtime、部署位置、资源归属和产品责任混为一谈。

## Requirement Signal

HyAgent 在形成软件工程方案时，应显式识别并校验系统边界、责任边界、部署边界、生命周期边界和资源归属，不能仅凭“运行在本机”“由 HyAgent 调用”“属于某个用户场景”就推导为“属于 HyAgent 自身组件或资源负担”。

后续分析必须提出可执行的防混淆规则，而不是仅依赖 Agent 自觉或提示词提醒。
