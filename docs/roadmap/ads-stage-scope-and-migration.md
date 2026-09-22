# ADS 当前阶段收口范围与 Huayan → ADS 迁移方案

> 文档状态：Baseline Draft  
> 当前项目阶段：ADS  
> 长期产品目标：HyAgent  
> 关联基线：Issue #2

## 1. 当前阶段目标

ADS 当前阶段的唯一主目标是：

> **完成 ADS 从 Huayan 内部开发治理体系向独立、通用、Provider-neutral、Executor-independent、Machine-verifiable、Knowledge-aware Engineering Core 的迁移与收口。**

当前项目名称仍为 ADS。后续在 ADS Core 稳定、独立仓库成熟、跨项目 Conformance 达成后，再择机将项目名称演进为 HyAgent。

实际架构设计从现在开始以 HyAgent 为长期目标，但当前实现范围严格限定为 ADS 阶段。

---

## 2. 当前阶段的核心原则

### 2.1 ADS 不再继续“长成一个 Agent”

当前阶段禁止新增：

- LLM；
- Agent Planner；
- Agent Loop；
- Multi-Agent；
- Subagent；
- Model Router；
- MCP Client Runtime；
- Vector Memory；
- 自动 Skill 选择；
- 自动 Experience 提炼；
- Agent UI；
- 角色型 Agent。

这些全部进入后续 HyAgent backlog。

### 2.2 ADS 当前只完善未来 HyAgent 必须依赖的确定性底座

当前允许的核心工作：

- Generic Engineering Model；
- State Machine；
- Authority；
- Task / Claim / Lease；
- Execution Contract；
- Runtime Gate；
- Policy；
- Evidence；
- Review；
- Acceptance；
- Release；
- Exactly-once / idempotency；
- Provider Semantic Contract；
- Project Profile；
- Knowledge / Skill Contract；
- Experience Lifecycle；
- Version / Compatibility；
- Conformance；
- Standalone Packaging；
- Huayan → ADS Migration。

### 2.3 新任务必须通过范围判定

任何新的 ADS Task 必须先回答：

> “这项能力是否是多个不同项目、不同 Provider、不同 Executor 都需要的确定性工程核心？”

判定：

- **YES**：进入 ADS Core；
- **PROJECT-SPECIFIC**：进入 Project Profile / Project Rule / Project Skill；
- **PROVIDER-SPECIFIC**：进入 Provider Binding / Provider Runtime；
- **AGENTIC**：进入 HyAgent backlog；
- **UNKNOWN**：先作为 Candidate，不得直接写入 Generic Core。

---

## 3. ADS 当前必须完成的六大工作包

## A. Generic Core 去 Huayan 化

### 目标

彻底消除 ADS Generic Core 对 Huayan 项目偶然实现的依赖。

### 显式检查

- `skawu/huayan`；
- Huayan 特有目录；
- Huayan 产品名；
- Huayan GitHub Project 字段；
- `huayan_execution` 等命名；
- Huayan build command；
- Huayan docs path；
- Huayan 自定义状态字段。

### 隐式检查

更重要的是消除隐含假设：

- GitHub-only；
- single-repo；
- single-PR；
- Qt-only；
- single-CI；
- Local Agent-only；
- 固定 branch workflow；
- 固定 review model；
- 固定 Issue/Project 数据模型。

### 完成条件

Generic Core 中不存在任何仅为 Huayan 服务的语义；Huayan 差异全部由 Project Profile、Provider Binding、Project Rules/Skills 表达。

---

## B. Provider Semantic Model

### 目标

定义平台无关的软件工程语义，而不是把 GitHub 对象直接当成 ADS Core 对象。

### 最小语义集合

- Repository；
- WorkItem；
- WorkQueue；
- Task；
- ChangeSet；
- ChangeRequest；
- Review；
- ValidationRun；
- Artifact；
- Release；
- Authority；
- Evidence；
- Acceptance。

### 当前阶段完成内容

- Semantic Contract；
- Capability Contract；
- Provider Binding Schema；
- GitHub Reference Binding；
- Heterogeneous Provider Mock / Conformance。

### 明确不做

当前不要求实现完整 GitLab/GitCode API Runtime。

---

## C. Project Profile V1

### 目标

使所有项目差异都能通过 Profile/Rules/Skills 表达，而无需修改 ADS Core。

### V1 至少包含

- schema/version；
- identity；
- providers；
- repositories / topology；
- architecture；
- modules；
- technology stack；
- toolchain；
- build；
- test；
- validation；
- ci；
- security；
- authorities；
- rules；
- enabled domains；
- enabled skills；
- context sources；
- compatibility。

### 完成条件

Huayan、HyRemoteView、异构 Reference Consumer 只修改各自 Profile，不修改 ADS Generic Core。

---

## D. Knowledge Model / Skill Contract

### 目标

解决 ADS 当前缺少系统化 Skills 和跨项目工程经验模型的问题，为未来 HyAgent 提供稳定知识接口。

### 当前阶段必须定义的一级知识对象

- Rule；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- ADR / Decision；
- Task Template。

### 当前阶段至少实现

- Schema；
- Registry contract；
- Version；
- Applicability；
- Provenance；
- Validation metadata；
- Lifecycle；
- Portability metadata；
- Project/Domain reference mechanism。

### 生命周期

`LOCAL → CANDIDATE → ACCEPTED → DEPRECATED`

以及 `REJECTED`。

### 明确不做

- 自动 Skill 选择；
- 自动 Skill 组合；
- LLM 自动生成正式 Skill；
- 自动经验晋升。

这些属于 HyAgent。

---

## E. Conformance Suite

### 目标

用机器证据证明 ADS 已真正脱离 Huayan，而不是靠“看起来通用”。

### Reference Consumers

#### Consumer A：Huayan

- GitHub；
- Qt/C++；
- 现有真实项目约束。

#### Consumer B：HyRemoteView

- GitHub；
- Qt/C++；
- 不同项目结构与任务模型。

#### Consumer C：Heterogeneous Synthetic Consumer

至少满足：

- 非 Huayan；
- 非 Qt；
- 不同 build/test；
- 模拟 GitLab/GitCode 等不同 Provider 语义；
- 最好验证不同 repository topology。

### 必测流程

- Profile Load；
- Preflight；
- Ready；
- Claim；
- Execution Contract；
- Runtime Gate；
- Result；
- Evidence；
- Review；
- Acceptance；
- Release / Successor。

### PASS 条件

三个 Consumer 在 **零修改 ADS Generic Core** 下全部通过。

---

## F. Standalone Packaging / Versioning

### 目标

`skawu/ADS` 成为 ADS 唯一 Source of Truth。

Consumer 项目只能：

- 安装 ADS；
- 配置 ADS；
- 升级 ADS；
- 提供 Project Profile / Project Rules / Project Skills。

不允许长期复制 Generic Core 到项目仓库自行演化。

### 版本契约

至少建立：

- ADS Core Version；
- Project Profile Schema Version；
- Knowledge Schema Version；
- Provider Contract Version；
- Execution Contract Version；
- Compatibility Matrix；
- Migration mechanism。

---

## 4. Huayan → ADS 迁移 Gate

## M0 — Freeze Boundary

从本基线生效后：

### Generic ADS 只允许

- Bug Fix；
- Generic abstraction；
- Migration blocker；
- Conformance blocker；
- Knowledge/Skill contract；
- 已确认属于 ADS Core 的确定性治理能力。

### 禁止

- 新增 Huayan-specific Generic behavior；
- 因 Huayan 临时需求扩大 ADS Core；
- 在 Huayan 内继续创建第二套 ADS Generic 实现。

### Exit Criteria

- 新任务有明确分类；
- Huayan-specific 与 Generic backlog 分离。

---

## M1 — Core Extraction

### 目标

从 Huayan 中抽取已有 ADS Generic 能力到 `skawu/ADS`。

### 原则

> **先行为等价迁移，再重构。**

迁移期禁止把“抽取、架构重写、大规模语义修改”混成一个不可验证任务。

### 抽取对象

- Core logic；
- Schemas；
- CLI/Core API；
- Tests；
- Generic docs；
- Generic validation/checker；
- 通用执行状态模型。

### Exit Criteria

- ADS 独立仓库可以运行核心测试；
- Huayan 不再是 Generic Core 的唯一代码宿主。

---

## M2 — Huayan Consumerization

### 目标

Huayan 从 ADS 宿主转变为 ADS Consumer。

### Huayan 最终应保留的内容类型

```text
.ads/
├── project-profile.*
├── rules/
├── skills/
└── integration/
```

实际目录名以最终 Schema/packaging 决策为准。

### Huayan 不应再保留

- ADS Generic Core 的长期 fork；
- Huayan 私有的 Generic State Machine；
- Huayan 私有的 Generic Gate 实现；
- 与独立 ADS 重复的 checker/runtime。

### Exit Criteria

Huayan 通过依赖 `skawu/ADS` 工作，并通过 Huayan Conformance。

---

## M3 — HyRemoteView Acceptance

### 目标

验证同一 ADS Core + 不同 Project Profile 能服务第二个真实项目。

### 重点验证

- Project Profile 是否足够；
- 是否仍存在 Huayan-specific 隐含假设；
- Task/Gate/Evidence 是否真正通用；
- Build/Test/Validation 是否可配置；
- Skills/Rules 是否可项目化。

### Exit Criteria

HyRemoteView 在不修改 ADS Core 的前提下通过目标 Conformance。

---

## M4 — Heterogeneous Consumer

### 目标

主动暴露 GitHub/Qt/单仓库/单 PR 等隐含耦合。

### 建议

可使用 Synthetic Project，不要求真实产品开发。

### 最低要求

- 非 Qt 技术栈；
- 不同 build/test；
- 模拟非 GitHub Provider；
- 验证不同 Change/Review 语义；
- 最好验证多 repo 或与现有项目不同的 topology。

### Exit Criteria

零修改 ADS Core 通过完整 Conformance。

---

## M5 — Standalone Release

### 前置条件

- Huayan PASS；
- HyRemoteView PASS；
- Heterogeneous Consumer PASS；
- Version/Compatibility 建立；
- Generic docs 完整；
- ADS Core 不再依赖 Huayan 仓库运行。

### 结果

发布 ADS Standalone Baseline。

此后 ADS 拥有自己的：

- Roadmap；
- Issues；
- Releases；
- Versions；
- Compatibility；
- Conformance。

Huayan 不再承担 ADS 的产品管理职责。

---

## 5. ADS 当前优先级

## P0 — 迁移阻断项

- Generic Core 去 Huayan 化；
- Provider Semantic；
- Project Profile V1；
- Core Extraction；
- Huayan Consumerization；
- HyRemoteView Acceptance。

## P1 — ADS Core 完整性

- State；
- Claim；
- Lease；
- Execution Contract；
- Gate；
- Evidence；
- Acceptance；
- Exactly-once；
- Continuous execution governance；
- Release / Successor consistency。

## P2 — 未来 HyAgent 接口

- Skill Contract；
- Knowledge Model；
- Experience Lifecycle；
- Provider Capability Interface；
- Context source contract；
- Security/profile contract。

## P3 — Conformance 与 Release

- Huayan consumer；
- HyRemoteView consumer；
- Heterogeneous reference；
- Compatibility；
- Standalone release。

除以上范围外，默认暂停。

---

## 6. 现有 ADS 任务的重新分类规则

所有从 Huayan 迁移过来的现有任务必须重新分类：

### 保留在 ADS Core

满足以下条件之一：

- 多项目均需要；
- 与 Provider 无关；
- 与具体语言/框架无关；
- 属于确定性执行治理；
- 属于 Evidence / Acceptance / Authority / State 一致性；
- 属于跨项目知识 Contract。

### 迁出 Generic Core

- Huayan GitHub Project 字段；
- Huayan 产品版本；
- Huayan 模块/目录；
- Huayan build command；
- Huayan 特殊状态；
- Huayan 特定技术策略。

这些进入 Project Profile / Rules / Skills。

### 迁入 HyAgent Backlog

- LLM reasoning；
- 自动 planning；
- 自动 Skill selection；
- 自动 context assembly；
- Model Gateway；
- MCP Client；
- Multi-Agent；
- Experience auto-mining。

---

## 7. 当前 ADS 收口红线

### ADS Standalone Baseline 必须包含

- Generic Work Model；
- State Machine；
- Authority；
- Task / Claim / Lease；
- Execution Contract；
- Gate / Policy；
- Evidence；
- Review / Acceptance；
- Provider Semantic Contract；
- Project Profile；
- Knowledge / Skill Contract；
- Experience Lifecycle；
- Version / Compatibility；
- Conformance；
- Standalone packaging。

### 明确不包含

- LLM；
- Agent Runtime；
- Model Gateway；
- MCP Client Runtime；
- Automatic Domain Selection；
- Automatic Skill Selection；
- Automatic Skill Composition；
- Vector Memory；
- Multi-Agent；
- Agent UI；
- Agent Personality；
- 角色型 Agent。

---

## 8. 更名为 HyAgent 的建议触发条件

项目名称不应因为“未来想做 Agent”而提前更名。

建议满足以下条件后再正式评估 ADS → HyAgent 更名：

1. ADS Standalone Baseline 已发布；
2. Huayan、HyRemoteView、Heterogeneous Consumer Conformance 已通过；
3. ADS Core API/Schema 已达到可兼容演进状态；
4. 首个 Agent Runtime POC 已开始；
5. 至少一个真实 Domain Pack（建议 Qt）已准备；
6. Skill Engine / Composition Engine 已进入实际实现；
7. 项目主要新增能力已从“ADS Core 治理”转向“Agent + Domain Engineering”。

在此之前继续使用 ADS 名称，可以保持范围清晰，避免过早进入 Agent UI、模型接入、多 Agent 等非当前重点。

---

## 9. 迁移完成后的关系

迁移完成后：

```text
Huayan ─────┐
            │
HyRemote ───┼──→ ADS Standalone Core
            │
Project C ──┘
```

后续进入 HyAgent：

```text
                     ┌─ Qt Domain Pack
                     ├─ Rockchip Domain Pack
ADS Core ─→ HyAgent ─┼─ Web Domain Pack
                     ├─ Digital Twin Domain Pack
                     └─ ...
```

ADS 不是被丢弃，而是成为 HyAgent 的确定性工程治理内核。

---

## 10. 当前执行结论

从本基线开始，ADS 的开发策略调整为：

> **停止无边界扩张，优先完成独立化、通用化、知识契约化和 Conformance。**

所有新工作首先服务于 `skawu/ADS` 成为独立 Source of Truth；所有 Huayan 内遗留 Generic ADS 能力应按 Gate 逐步迁出。

当前阶段完成后，ADS 应冻结成可稳定复用的工程核心，再进入 HyAgent Agent Runtime 与专业 Domain Engineering 的开发阶段。