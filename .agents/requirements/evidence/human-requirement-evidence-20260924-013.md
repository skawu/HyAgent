# HRE-20260924-013 — 重复记录占位（非独立 Human Evidence）

> 状态：DUPLICATE / NOT A DISTINCT HUMAN EVENT
>
> 规范说明：本文件保留用于记录一次 dogfooding 中暴露出的事实去重问题，不应作为独立 Human Evidence 参与需求次数统计或需求推导。

## 重复来源

本文件原先记录的 Human 原始表达为：

> “我同意这个方式”

该表达与 `HRE-20260924-012` 来源于同一次 Human 确认，并非 Human 第二次重复表达。

## Canonical Evidence

以 `HRE-20260924-012` 为本次 Human 确认的唯一正式 Evidence。

## Dogfooding 发现

当前手工/工具驱动的 `.agents` 事实写入存在重复创建 Evidence 的风险。HyAgent 后续需求分析应考虑事实写入的幂等、去重、唯一事件标识和重试安全，避免工具重试或存储拆分制造伪需求事实。
