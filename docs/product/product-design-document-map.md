# HyAgent 产品设计文档主次与事实状态映射

> 状态：ACTIVE / BASELINE RECONCILED  
> 权威入口：GitHub [#149](https://github.com/skawu/HyAgent/issues/149)  
> 目的：明确当前批准基线、历史候选、Supporting 文档与验证证据的效力边界，避免仓库旧文件覆盖正式设计。

## 1. 当前唯一产品设计基线

当前唯一产品设计内容基线为 **《HyAgent 产品设计说明书 V2》**。

- Human 批准的评审原件 SHA-256：`e3cda9ebe1a4d5f8dc6b5370f61861d603d2eaefbcfc27af5b6f84c1a3588bd5`。
- 保全式正式版候选 SHA-256：`c3e342e3b222c5e56f20b032412ad458da6d7e01f6f6f188bdb4113074c5ca7a`。
- 正式版候选的 Windows WPS 实机与 OfficeKit 受控签发尚未完成。
- 原件、批准决定和文档签发状态保存在项目 Library；#149 是当前项目事实与门禁入口。

V2 承担产品定位、目标用户、完整用户旅程、Human / Owner / Executor 责任、需求理解、设计基线、多助手协作、工程交付、验收和长期能力体系的上位产品定义。任何仓库内旧候选或 Supporting 文档均不得覆盖 V2。

## 2. 仓库文档效力

| 文件 | 当前状态 | 用途 |
| --- | --- | --- |
| `product-overview.md` | HUMAN SUMMARY | 面向首次阅读者的产品定位与当前状态摘要 |
| `README.md` | NAVIGATION | 产品设计索引与有效门禁入口 |
| `hyagent-product-design-v1.md` | SUPERSEDED / HISTORICAL CANDIDATE | 保留 V1 历史内容，不再拥有产品定义权 |
| `business-functional-design.md` | SUPERSEDED / HISTORICAL | 早期业务功能设计，不能覆盖产品设计 V2 |
| `technical-architecture.md`（位于 docs/architecture） | HISTORICAL ADS DRAFT | 旧 ADS 技术架构草案，不是当前 HyAgent 总体架构 |

## 3. 已批准的相关技术基线

下列正式文档内容的批准状态及原件 SHA 以 #149 为准：

| 基线 | 版本 | SHA-256 | 责任边界 |
| --- | --- | --- | --- |
| 总体架构设计说明书 | V3 | `61664f5beb3c5e1976b8147da7380b2b7113d5aca1b840c3400801c0a57e6027` | 系统职责、工程对象、接口、不变量和核心控制边界 |
| 开源复用与技术选型报告 | V8 | `a39249328a6f7447b0dfee30eec8e8d0d104c6b871940422aa3073b79f4bdcd8` | Code-OSS / TypeScript 工作台、Rust 优先核心及原生 Agent 接入路线 |
| 完整产品工程实施方案 | V5 | `4ed679ce6a606e9ba6a3443234ff91da34bc4a7de809e0e419a843aa2b7dab96` | 16 接口、16 不变量、12 工作包和 8 条端到端旅程 |

这些批准不等于所有工作包已获实施授权。F01/SRS、F02/V22、F05/G5 及 #155 试用发布门禁仍按 #149/#155 的最新有效决定执行。

## 4. Supporting 产品设计

以下文档仅展开主题，不拥有独立上位产品定义权：

| 文档 | 状态 | 专项职责 |
| --- | --- | --- |
| `requirement-understanding-and-design-synthesis.md` | SUPPORTING | 需求理解与设计综合 |
| `requirement-evidence-and-design-baseline.md` | SUPPORTING | 需求证据、来源分层与设计基线 |
| `requirement-and-design-workspace.md` | SUPPORTING | 需求与设计工作区 |
| `hyagent-owner-capability.md` | SUPPORTING / IMPLEMENTATION INPUT | Owner 责任与连续性；技术落地差距另见 #149 |
| `user-and-responsibility-model.md` | SUPPORTING | Human / Owner / Executor 责任边界 |
| `goal-delivery-lifecycle.md` | SUPPORTING | Goal 生命周期 |
| `delivery-and-human-acceptance.md` | SUPPORTING | Delivery 与 Human 最终验收 |
| `business-rules-and-acceptance.md` | SUPPORTING | 准入、Scope、Review、Evidence 与 Acceptance |
| `business-capability-and-object-model.md` | SUPPORTING | 业务能力与对象边界 |
| `domain-solution-model.md` | SUPPORTING | Domain × Scenario × Project × Task |
| `workspace-information-architecture.md` | SUPPORTING | 工作区信息架构 |
| `product-slices-and-business-metrics.md` | SUPPORTING | 产品切片与业务指标 |
| `ads-heritage-and-hyagent-absorption.md` | SUPPORTING / HERITAGE | ADS 设计遗产与吸收边界 |

## 5. 历史 Review 与 Validation Evidence

以下文件记录 V1 形成过程中的历史审查和验证，不是当前产品定义或工程验收：

- `product-design-validation-round-1.md`
- `product-design-validation-round-2.md`
- `product-design-validation-round-3.md`
- `product-design-gap-tracker.md`
- `product-design-quality-gate-final.md`
- `self-recursive-validation.md`
- `business-design-semantic-review-v1.md`
- `business-design-rework-plan.md`

历史文件中的 PASS / CLOSED 只对当时明确的检查范围有效，不得推定当前技术实现、真实运行、G5 或 Windows 试用验收通过。

## 6. 文档变更规则

1. 产品级事实以 Human 批准的 V2 内容基线为准；涉及正式基线变化时必须经 #149 变更控制。
2. 本仓库摘要和索引只负责导航与状态说明，不得创造第二套产品定义。
3. Supporting 文档发现与 V2 冲突时，按 V2 和最新 Human Decision 纠偏。
4. 技术架构、技术选型和实施范围的变更必须明确影响范围、工作包、授权和验收，不以普通文档提交替代批准。
5. 历史候选保留来源和历史状态，不得继续标注为当前 Canonical。
6. Validation / Review 文件记录事实和证据，不得反向成为产品定义或发布授权。
