# HyAgent Technology Selection

> 当前阶段：**TECHNOLOGY SELECTION V1 — PASS CANDIDATE / READY FOR HUMAN TECHNOLOGY GATE**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> Detailed Design Gate：PASS  
> 上游 Detailed Design：`docs/design/hyagent-detailed-design-v1.md`  
> Implementation WBS：HOLD，等待 Human Technology Gate

本目录回答：

> **用哪些具体技术实现已经稳定的 Product / Architecture / Detailed Design 语义，才能在可靠性、开发效率、跨平台、本地能力、扩展性和长期维护之间取得合适平衡？**

技术选型不得反向修改已经通过 Gate 的产品、架构和详细设计语义。

## 当前 Human Review 入口

| 文档 | 用途 |
|---|---|
| `technology-selection-v1.md` | **Technology Selection V1 主方案** |
| `technology-selection-matrix-v1.md` | 关键候选技术对比与淘汰理由 |
| `technology-validation-plan-v1.md` | Implementation Phase 0 必须验证的 11 个高风险技术假设 |
| `technology-gate-v1.md` | **Human Technology Gate 输入；Owner = PASS CANDIDATE** |

## 当前候选技术基线

- Desktop：Qt 6.8 LTS + C++20 + Qt Quick/QML；
- Local Runtime：Go 1.27 `hyagentd`；
- Local Facts：SQLite + WAL + FTS5 + content-addressed payload；
- Local/Desktop IPC：gRPC + Protobuf；
- Team Server：Go 1.27 modular monolith；
- Team DB：PostgreSQL 18 stable；
- Web：Vue 3 + TypeScript + Vite，Node.js 24 LTS；
- Team Sync：revisioned Semantic Change + optimistic concurrency；
- External Tools：MCP 2026-07-28 + HyAgent Native Tool Contract；
- Capability Package：`.hycap` ZIP + SHA-256 + Ed25519；
- 基础设施 V1：不强制 Redis / Kafka / Kubernetes / ElasticSearch / vector DB。

## 当前主线

`Accepted Detailed Design V1 → Technology Selection V1 → Human Technology Gate → Implementation WBS`
