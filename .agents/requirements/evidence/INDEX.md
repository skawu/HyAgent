# HyAgent Human Requirement Evidence Index — 2026-09-24

> 用途：为当前 dogfooding 阶段提供 Human Requirement Evidence 的规范枚举与恢复入口。
>
> 注意：这是当前阶段的导航索引，不代表 HyAgent 最终存储 Schema 已定型。

| Evidence | 主题 | Canonical Source | 状态 |
|---|---|---|---|
| HRE-20260924-001 | 两类一级使用场景 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-002 | 0→1 先讨论想法再形成 Project | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-003 | 原始需求必须事实记录 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-004 | Workspace 初始化 `AGENTS.md + .agents` | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-005 | `.agents` 与 Git `.git` / 工作树类比 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-006 | 团队协作需求 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-007 | Human 语义需求可视化与验收 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-008 | 确认产品目的透明、工程复杂度下沉原则 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-009 | 产品功能为主视图，原始需求按需追溯；中文用户态 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-010 | HyAgent 自动维护产品功能模型，Human 最终纠正 | `human-requirement-evidence-20260924.md` | ACTIVE |
| HRE-20260924-011 | 合理扩展需求，查看后无异议可认可 | `hre-20260924-011.md` | ACTIVE |
| HRE-20260924-012 | 真实展示视为已查看，普通推导无异议纳入事实 | `human-requirement-evidence-20260924-012.md` | ACTIVE |
| HRE-20260924-013 | 工具写入造成的重复 Evidence | `human-requirement-evidence-20260924-013.md` | DUPLICATE → 012 |
| HRE-20260924-014 | 进度必须反映真实进展与需求对齐 | `HRE-20260924-014-progress-model-and-requirement-alignment.md` | ACTIVE |
| HRE-20260924-015 | 当前需求沟通同时验证 HyAgent 事实落盘能力 | `HRE-20260924-015-dogfooding-requirement-fact-persistence.md` | ACTIVE |

## 当前 dogfooding 发现

1. Evidence 必须具备稳定唯一身份，工具重试不得制造新的 Human 事实。
2. Evidence 即使物理拆分，也必须可枚举、排序、恢复和追溯。
3. 文件命名差异不能改变事实身份；最终 HyAgent 不应依赖文件名本身承担唯一事实身份。
4. 原始 Evidence 与后续分析、正式需求、产品功能和设计必须保持分层。
