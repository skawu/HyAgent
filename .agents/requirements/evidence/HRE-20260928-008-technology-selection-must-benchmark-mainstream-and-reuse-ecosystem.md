# HRE-20260928-008 — 技术选型必须对照主流方案并优先复用成熟生态

> 类型：Human Requirement Evidence
> 状态：ACTIVE
> 日期：2026-09-28
> 来源：当前 HyAgent dogfooding 对话

## Human 原始表达

> “技术方案的选型依据是什么？只是在HyAgent的小世界里打转？主流的技术方案是如何选型的？是否能保证不全部重新造轮子？如何与大模型对接？如何使用MCP？这些需要不需要考虑？”

## 直接事实

Human 对当前 Technology Selection 方法提出方向性纠正：

1. 技术选型不能只从 HyAgent 内部产品/架构约束向下推导，还必须系统对照主流软件工程 Agent / AI IDE / Agent Runtime / Model API / Tool Protocol 等外部成熟方案；
2. 必须明确哪些能力应自研，哪些应复用成熟开源/标准/SDK，避免不必要的重复造轮子；
3. 大模型接入方式属于 Technology Selection 的核心问题，必须覆盖多模型 Provider、tool calling、streaming、structured output、context、认证、退化与能力差异；
4. MCP 的定位、接入方式、安全边界、与 HyAgent 自身治理主干的关系必须被明确设计；
5. 在这些问题完成外部基准和复用评估之前，不应把当前候选技术栈视为已充分论证的 Technology Gate 输入。

## 边界

本 Evidence 不直接指定具体技术答案，也不表示否定 Qt / Go / SQLite / PostgreSQL / gRPC 等任何单项候选；它要求修正技术选型的方法与证据基础。
