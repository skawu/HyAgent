# HyAgent 产品设计 Gap Tracker

> 状态：ACTIVE  
> 用途：只跟踪阻止《HyAgent 产品设计文档 V1》进入 Human Design Gate 的剩余产品设计缺口。普通优化项不进入这里，避免产品设计长期无法收口。

| ID | 优先级 | Gap | 当前处理 | Gate 条件 |
| --- | --- | --- | --- | --- |
| PD-G01 | P0 | 需求理解仍可能停留在负责人脑内 | 已新增《需求与设计工作区》，两轮场景回放均成立 | 主文档正式吸收 |
| PD-G02 | P0 | Human 最终验收对象不够明确 | 已新增 Delivery 设计，两轮场景回放均成立 | 主文档正式吸收；Goal 生命周期一致 |
| PD-G03 | P0 | Owner continuity 跨会话/主体恢复仍偏原则 | 需求与设计工作区 + HyAgent 负责人能力已定义恢复事实 | 主文档吸收；最终 Review 无 chat-summary 依赖 |
| PD-G04 | P0 | 主设计与 supporting 文档存在重复 canonical 定义风险 | 主文档已成为 Human 主入口 | 完成一次冲突/重复清理 |
| PD-G05 | P0 | Human Design Review 是否固定必经仍有歧义 | 已明确按影响升级 Human Decision，两轮回放无冲突 | Goal 生命周期与主文档统一该规则 |
| PD-G06 | P0 | ADS Heritage 尚未完全映射到产品对象 | 已有吸收矩阵 | Goal/Task/Execution/Change/Validation/Evidence/Review/Acceptance/Authority/Decision 完成逐项一致性 Review |
| PD-G07 | P0 | 三案例尚未用最新模型二次回放 | 第二轮已完成，新增负责人能力 P0 | 负责人能力进入主文档后做最终快速回放 |
| PD-G11 | P0 | Owner 仍可能只是抽象责任角色，HyAgent 自身未明确提供负责人能力 | 已新增《HyAgent 负责人能力设计》 | 主文档正式定义默认 HyAgent Owner 产品体验 |
| PD-G08 | P1 | Human-facing 英文和内部术语仍偏多 | 已有语言规范 | 主文档与 Human 入口中文主称整改完成 |
| PD-G09 | P1 | 产品视觉过去偏执行闭环 | 已新增“从一句需求到可验收产品结果”视觉 | 主文档正式引用并与事实一致 |
| PD-G10 | P1 | supporting 文档数量较多 | 已建立 Human 主入口和主文档 | 重复文档合并/降级为附录或引用 |
| PD-G12 | P1 | 最终产品不能永久假设 Project 已经接入 | 第二轮识别，Slice 0 可先以前置已接入项目验证 | 最终产品设计说明 Project Onboarding 目标体验与后续 Slice 边界 |

## 收口规则

- P0 Gap 全部关闭前，产品设计状态只能是 `REWORK`；
- P1 Gap 不一定全部阻塞 Human Gate，但不能明显影响 Human 理解；
- 不新增与当前 Human 产品验收无关的“大而全”设计主题；
- 新发现问题先判断是否真正阻止产品设计成立，再决定是否进入 Tracker；
- Tracker 关闭依据必须来自 GitHub 中的正式设计或 Review，不以聊天承诺关闭。
