# HRE-20260928-011 — Human-facing 术语应中文优先，英文只在必要时保留

## Human 原始表达

> “REUSE”类似这种的表述不能是中文？为什么是英文？必要性呢？

## 来源

- 日期：2026-09-28
- 来源：Human 与 HyAgent 当前产品/技术选型讨论
- 类型：Human Correction / Language & Product Usability Requirement

## 原始意图

Human 质疑 Technology Selection V2 中大量使用 `REUSE / ADAPT / BUILD / RETIRE` 等英文分类词的必要性。

该表达要求 HyAgent 区分：

1. Human-facing 产品、需求、架构、技术选型、Review、Decision 和验收内容；
2. 机器内部 enum、协议字段、代码标识、第三方正式名称。

对第一类，若中文可以准确表达，则应中文优先；不能因为内部机器语义或工程习惯而让 Human 承担额外英文术语认知成本。

## 约束

- 本 Evidence 仅记录 Human 原始要求，不替代后续 Owner Analysis。
- 是否保留英文 canonical value，应由语言与内容规范定义；不能把机器标识直接投射为 Human 主展示词。
