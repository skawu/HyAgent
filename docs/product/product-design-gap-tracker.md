# HyAgent 产品设计 Gap Tracker

> 状态：ACTIVE  
> 用途：只跟踪阻止《HyAgent 产品设计文档 V1》进入 Human Design Gate 的剩余产品设计缺口。普通优化项不进入这里，避免产品设计长期无法收口。

| ID | 优先级 | Gap | 当前处理 | Gate 条件 |
| --- | --- | --- | --- | --- |
| PD-G01 | P0 | 需求理解仍可能停留在负责人脑内 | 已新增《需求与设计工作区》 | 主文档吸收；三案例回放通过 |
| PD-G02 | P0 | Human 最终验收对象不够明确 | 已新增 Delivery 设计 | 主文档吸收；Goal 生命周期一致 |
| PD-G03 | P0 | Owner continuity 跨会话/主体恢复仍偏原则 | 需求与设计工作区已定义必须恢复的事实 | Reference Case 验证不依赖聊天总结 |
| PD-G04 | P0 | 主设计与 supporting 文档存在重复 canonical 定义风险 | 主文档已成为 Human 主入口 | 完成一次冲突/重复清理 |
| PD-G05 | P0 | Human Design Review 是否固定必经仍有歧义 | 已明确按影响升级 Human Decision | Goal 生命周期与需求理解文档统一 |
| PD-G06 | P0 | ADS Heritage 尚未完全映射到产品对象 | 已有吸收矩阵 | 主文档对象/责任与 ADS 语义完成一致性 Review |
| PD-G07 | P0 | 三案例尚未用最新模型二次回放 | 第一轮已发现 P0 Gap | 新能力吸收后完成第二轮回放 |
| PD-G08 | P1 | Human-facing 英文和内部术语仍偏多 | 已有语言规范 | 主文档与 Human 入口中文主称整改完成 |
| PD-G09 | P1 | 产品视觉过去偏执行闭环 | 已新增“从一句需求到可验收产品结果”视觉 | 主文档正式引用并与事实一致 |
| PD-G10 | P1 | supporting 文档数量较多 | 已建立 Human 主入口和主文档 | 重复文档合并/降级为附录或引用 |

## 收口规则

- P0 Gap 全部关闭前，产品设计状态只能是 `REWORK`；
- P1 Gap 不一定全部阻塞 Human Gate，但不能明显影响 Human 理解；
- 不新增与当前 Human 产品验收无关的“大而全”设计主题；
- 新发现问题先判断是否真正阻止产品设计成立，再决定是否进入 Tracker；
- Tracker 关闭依据必须来自 GitHub 中的正式设计或 Review，不以聊天承诺关闭。
