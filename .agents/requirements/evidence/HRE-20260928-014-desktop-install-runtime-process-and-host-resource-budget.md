# HRE-20260928-014 — Desktop 安装、运行进程与宿主机资源预算

> Evidence Type：Human Requirement / Product-Technology Concern
> 日期：2026-09-28
> 状态：ACTIVE
> 来源：当前对话 Human 原始陈述

## Human 原始表述

> “我再考虑一个问题，桌面应用设计成这样，怎么安装、怎么运行？运行起来是不是一堆的子进程，是不是特别卡？会不会对用户的宿主机要求太高？”

## Provenance / Context

此前 Human 已通过 Technology Selection V2，当前 Implementation WBS / Phase 0A 已启动。当前候选 Desktop 形态为 Qt 产品工作台 + Go 本地运行时 `hyagentd`，并通过 MCP、IDE Bridge、模型 Provider、工具执行等扩展能力完成工程交付。

本 Evidence 要求在正式扩展实现前明确并验证：

- Desktop 如何安装、升级、卸载；
- 核心运行时的进程拓扑与生命周期；
- MCP / Agent / Tool / IDE Bridge 是否会造成无控制的子进程膨胀；
- 空闲与执行态 CPU / 内存 / 磁盘 / 启动时间预算；
- 用户宿主机最低与推荐配置；
- 本地模型、Docker、Team Server 等重能力不得被无意变成单机版默认依赖；
- 产品必须能通过资源限制、按需启动、空闲回收和并发控制避免“Agent 越多机器越卡”。

## Relation

- 直接影响：Technology Selection V2 的 Desktop / Runtime 运行模型；
- 直接影响：TP-02 / #91 Desktop ↔ Runtime IPC / Packaging；
- 影响后续：MCP Server 生命周期、Agent Executor 生命周期、并发策略、MVS 用户最低硬件要求；
- 不自动推翻：Qt + Go 双进程候选，但要求通过真实资源 Evidence 证明该选择可接受。
