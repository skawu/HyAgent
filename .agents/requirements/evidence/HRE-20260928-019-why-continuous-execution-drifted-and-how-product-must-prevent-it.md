# HRE-20260928-019 — 为什么连续执行会跑偏，以及产品必须系统避免

- 日期：2026-09-28
- 来源：Human 当前对话
- 类型：Product / Governance Requirement Evidence
- 状态：ACTIVE

## Human 原话

> “不是接下来的问题，是为什么跑偏？HyAgent后续如何避免？作为产品如何在用户使用中不出现这种问题”

## 直接语义

Human 关注的不是本次 #87 下一步如何收尾，而是：

1. 为什么 Owner / Agent 会在连续执行中逐步偏离原 Goal 与原任务边界；
2. HyAgent 后续自身开发如何系统避免这种偏航；
3. 作为面向用户的软件工程产品，HyAgent 必须通过产品机制阻止用户的 Goal 被 Agent 在长时间自主执行中悄然扩张、替换或失焦；
4. 不能把防偏航依赖于“模型更聪明”“Prompt 提醒”“Human 经常盯着”或 Human 反复回复“继续”。

## Evidence 边界

本文件只保存 Human 要求，不预设具体实现方案。后续分析应独立形成。