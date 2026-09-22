# HyAgent Business Design V1 整改计划

> 状态：ACTIVE  
> 来源：`business-design-semantic-review-v1.md`  
> 目标：在不进入技术架构和技术选型的前提下，完成 Business Design V1 的语义收敛、中文化、递归自验证和 Human Gate 准备。

## 1. P0 — 主设计收敛

目标：明确《业务功能设计 V1》为唯一主基线，其他文档只展开专项内容。

需要完成：

- 检查所有 supporting 文档是否重复定义产品定位、责任角色和 Goal / Task / Review 语义；
- 重复内容优先改为引用主设计或术语表；
- 发现冲突时以当前 Human 决策和主设计为准进行重构；
- 不保留“两个都差不多正确”的并列定义。

验收：Human 从 `docs/product/README.md` 进入后，可以清楚知道先读什么、哪份是主设计、哪里查专项细节。

## 2. P0 — 需求理解产物化

目标：让 Requirement Understanding 不依赖负责人一次性脑内推理。

需要完成：

- 把需求证据、整体业务理解、用户场景集、假设/未知、设计基线、影响协调纳入主设计；
- 明确哪些是 Human-facing，哪些只用于 Owner continuity；
- 把 evidence source / assumption / Human confirmed 等边界写清楚；
- 用 HyAgent 自身设计过程验证一轮。

验收：新 Human 输入进入后，负责人可以说明它影响了哪些设计主题，而不是只修改一句话。

## 3. P0 — 中文主称 Editorial Rework

目标：存量 Human-facing 文档真正符合中文为主，而不是只新增一份语言规范。

需要完成：

- 中文化文档状态、主要章节、表格字段；
- Owner / Executor / Goal / Task / Execution / Review / Acceptance 等在首次定义后使用稳定中文主称；
- 保留确有价值的英文 canonical term、代码标识、状态码；
- 删除连续英文概念串和无必要中英双语重复；
- PR / Issue / Review 结论继续中文为主。

验收：Human 不需要先把英文工程术语翻译成中文才能理解业务设计。

## 4. P0 — 递归自验证闭环

目标：证明当前 HyAgent 设计过程已经吸收此前真实失败。

需要验证：

- 不再把 Candidate 当 Accepted；
- 不再 migration-first；
- 不再 technology-first；
- 正式成果不只留在 Chat；
- 新 Human 输入先做整体影响协调；
- 文档中文为主；
- Supporting 文档不产生第二套事实。

验收：上述问题无需 Human 再次提醒。

## 5. P1 — 产品视觉补强

目标：让 Human 第一眼既知道 HyAgent 是什么，也知道它怎样把需求做成产品。

当前总览图继续用于产品定位。

建议新增第二张视觉素材：

**《从一句需求到可验收产品结果》**

重点表现：

`Human 需求 → 负责人理解业务与用户场景 → 设计基线 → 任务与执行 → 工程审查 → Human 最终验收`

要求：宣传图风格，不使用生硬流程框图；中文为主；不把尚未实现能力画成当前已具备能力。

## 6. P1 — Human Gate 准备

完成 P0 后，负责人使用 `design-review-summary-template.md` 形成一份简短 Design Review Summary。

只有当前 Design Gate 判断为 `PASS CANDIDATE` 时才提交 Human 做正式 Business Design Gate。

如果负责人自己已经知道有缺口，应继续 REWORK，不要求 Human 帮助补设计。

## 7. 保持 HOLD

在本计划完成前继续保持：

- 技术架构定稿：HOLD；
- 技术选型：HOLD；
- ADS / Huayan 大规模迁移：HOLD；
- Capability/WBS 实现分解：HOLD。
