# HRE-20260928-018 — 连续执行不能跑飞，也不能让 Human 失去当前状态感知

## 原始 Human Evidence

时间：2026-09-28

Human 原话：

> “你在做什么呢？我怎么不知道了？继续几轮任务跑飞了？”

## Provenance

- 来源：当前 HyAgent dogfooding 对话
- 触发上下文：#87 Semantic Fact Repository 在 GitHub Actions 无真实 runner execution 的情况下，连续多轮“继续”被 Owner 解释为继续扩大静态 Review、Schema migration 和不变量测试范围；Human 未持续获得清晰的阶段状态和范围变化说明。

## Evidence 含义

该 Human 反馈指出的不是单纯“消息更新少”，而是连续执行治理发生失控：

1. “继续”不等于允许 Owner 无限扩大当前任务范围；
2. 当关键验证被 Support Blocker 阻断时，Owner 必须重新判断哪些工作仍属于原任务，哪些已经开始替代真实验证或进入无界扩展；
3. 连续推进必须有明确的当前目标、剩余清单、停止条件和阻断边界；
4. Owner 需要持续向 Human 提供足够的状态可见性，使 Human 知道当前正在做什么、为什么继续、是否仍在原主线；
5. 不能用“无需 Human 点击继续”误解成“Human 不需要知道系统已经偏离原执行计划”；
6. 若任务在缺少真实 Evidence 时只剩无限静态推演，应冻结范围，而不是继续堆设计/Schema/测试。

## 当前事件的直接事实

- #87 当前仍未取得真实 Go 1.27.1 执行 Evidence；
- GitHub Actions 多次 run 均出现 job `steps=[]`；
- PR #94 已膨胀为大量静态实现和测试提交，仍为 Draft / NOT PASSED；
- 当前事实库 schema 已演进到 V10，显著超过最初最小验证范围；
- 该扩展中有部分真实缺陷修复，但继续以此方式推进已经失去合理停止条件。

## 后续分析方向

该 Evidence 应形成 HyAgent 的连续执行 / Owner Stewardship 约束：

> **持续推进必须保持目标、范围、状态和停止条件可见；Support Blocker 下不得以无限静态扩展替代真实验证。**

本 Evidence 只记录 Human 反馈及当前事实，不在此文件中定义最终实现方案。
