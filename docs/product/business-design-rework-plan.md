# HyAgent Business Design V1 整改计划

> 状态：ACTIVE  
> 来源：`business-design-semantic-review-v1.md`、#22 ADS Heritage Review  
> 目标：在不进入技术架构和技术选型的前提下，完成 Business Design V1 的 ADS 设计吸收、语义收敛、中文化、递归自验证和 Human Gate 准备。

## 1. P0 — ADS 设计遗产吸收

目标：把 ADS 已经通过 Huayan / Self-Hosting 验证的治理语义系统吸收到 HyAgent，而不是把 ADS 仅当作旧实现或迁移源。

需要完成：

- 以 `ads-heritage-and-hyagent-absorption.md` 为统一复盘入口；
- 区分 `直接继承 / 语义继承但承载重设计 / 不继承 / HyAgent 新增能力`；
- 明确 ADS 工程治理内核与 HyAgent 上层负责人、领域解决方案、Workspace 的长期边界；
- 把 ADS 的真实运行失败转成 Business / Architecture Inputs，而不是简单记录历史问题；
- Goal / Task / Execution / Review / Acceptance 等对象与 ADS 已验证语义做一致性审查；
- Product Slice 阶段 Gate 直接吸收 `Usable / Repeatable / Observable / Verifiable / Bounded / Learned`；
- 后续 ADS/Huayan source 复用采用 `Target Capability → Required Semantics → ADS Heritage → Exact Provenance → Reuse Decision`，不再 migration-first。

验收：当前 HyAgent 主设计可以清楚回答“ADS 哪些能力继续作为内核、哪些技术方式必须重做、哪些旧假设已经失效、HyAgent 新增什么”。

## 2. P0 — 主设计收敛

目标：明确《业务功能设计 V1》为唯一主基线，其他文档只展开专项内容。

需要完成：

- 检查所有 supporting 文档是否重复定义产品定位、责任角色和 Goal / Task / Review 语义；
- 重复内容优先改为引用主设计或术语表；
- 发现冲突时以当前 Human 决策和主设计为准进行重构；
- 不保留“两个都差不多正确”的并列定义；
- ADS Heritage 专项文档只负责历史事实、吸收矩阵和复用边界，不形成第二套产品定义。

验收：Human 从 `docs/product/README.md` 进入后，可以清楚知道先读什么、哪份是主设计、哪里查专项细节。

## 3. P0 — 需求理解产物化

目标：让 Requirement Understanding 不依赖负责人一次性脑内推理，并吸收 ADS 对 durable facts / provenance / fresh-read 的经验。

需要完成：

- 把需求证据、整体业务理解、用户场景集、假设/未知、设计基线、影响协调纳入主设计；
- 明确哪些是 Human-facing，哪些只用于 Owner continuity；
- 把 evidence source / assumption / Human confirmed 等边界写清楚；
- 明确 Accepted / Candidate / Superseded / stale fact 的处理方式；
- 用 HyAgent 自身设计过程验证一轮。

验收：新 Human 输入进入后，负责人可以说明它影响了哪些设计主题、哪些旧结论被 supersede，而不是只修改一句话。

## 4. P0 — 中文主称 Editorial Rework

目标：存量 Human-facing 文档真正符合中文为主，而不是只新增一份语言规范。

需要完成：

- 中文化文档状态、主要章节、表格字段；
- Owner / Executor / Goal / Task / Execution / Review / Acceptance 等在首次定义后使用稳定中文主称；
- 保留确有价值的英文 canonical term、代码标识、状态码；
- 删除连续英文概念串和无必要中英双语重复；
- PR / Issue / Review 结论继续中文为主。

验收：Human 不需要先把英文工程术语翻译成中文才能理解业务设计。

## 5. P0 — 递归自验证闭环

目标：证明当前 HyAgent 设计过程已经吸收此前真实失败，包括 ADS Self-Hosting 暴露的问题。

需要验证：

- 不再把 Candidate 当 Accepted；
- 不再 migration-first；
- 不再 technology-first；
- 不再把 chat 当 Authority / Contract / canonical storage；
- 新 Human 输入先做整体影响协调；
- high-impact action 依赖 fresh-read current facts，而不是旧 memory；
- 文档中文为主；
- Supporting 文档不产生第二套事实；
- Machine PASS 不替代负责人 Semantic Review；
- 普通 REWORK 不升级 Human；
- 失败能正确归因到 Requirement/Contract、Owner/Design、Executor、System/Governance、Context、Tool/Environment、Provider 等层次。

验收：上述问题无需 Human 再次提醒。

## 6. P1 — 产品视觉补强

目标：让 Human 第一眼既知道 HyAgent 是什么，也知道它怎样把需求做成产品。

当前总览图继续用于产品定位。

建议新增第二张视觉素材：

**《从一句需求到可验收产品结果》**

重点表现：

`Human 需求 → 负责人理解业务与用户场景 → 设计基线 → ADS 治理下的任务与执行 → 工程审查 → Human 最终验收`

要求：宣传图风格，不使用生硬流程框图；中文为主；不把尚未实现能力画成当前既成能力；不向 Human 暴露 Claim / Lease / Packet 等内部治理细节。

## 7. P1 — Human Gate 准备

完成 P0 后，负责人使用 `design-review-summary-template.md` 形成一份简短 Design Review Summary。

只有当前 Design Gate 判断为 `PASS CANDIDATE` 时才提交 Human 做正式 Business Design Gate。

如果负责人自己已经知道有缺口，应继续 REWORK，不要求 Human 帮助补设计。

## 8. 保持 HOLD

在本计划完成前继续保持：

- 技术架构定稿：HOLD；
- 技术选型：HOLD；
- ADS / Huayan 大规模迁移：HOLD；
- Capability/WBS 实现分解：HOLD。

注意：HOLD 的是“技术定稿和迁移实施”，不是 ADS 设计复盘。ADS 已有设计和运行事实当前必须作为 Business Design 输入被系统吸收。
