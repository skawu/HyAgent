# ADR-0002 — HyAgent 作为唯一产品名称，ADS 收敛为 Engineering Control Plane

- Status: Proposed
- Date: 2026-09-22
- Decision source: Human Owner

## Context

项目仓库已从 `skawu/ADS` 升级并重命名为 `skawu/HyAgent`。此前文档把 ADS 作为当前产品阶段、HyAgent 作为未来产品名称，这会继续制造两套产品边界、两套 roadmap 和迁移优先级。

同时，ADS 中真正稳定、值得长期保留的是确定性工程控制语义：Work、Authority、Execution Contract、Policy、Gate、Evidence、Review、Acceptance、Release、Compatibility。

## Decision

1. **HyAgent 是唯一产品和仓库名称。** 后续系统、产品、版本、Roadmap、Issue/WBS 以 HyAgent 为主语。
2. **ADS 不再表示一个“当前产品阶段”。** 其有效语义收敛为 HyAgent 内部 `Engineering Control Plane` 的历史/兼容名称。
3. 旧 ADS 文档、Huayan ADS runtime 和 M0 manifest 都是设计输入、provenance 或候选实现，不自动拥有新系统 Architecture Authority。
4. 设计和迁移顺序固定为：
   `System Design -> Design Gate -> Capability Map -> Usable Slice -> Migration Mapping -> Implementation -> Conformance`。
5. 现有代码是否迁移，由目标 Capability 和 semantic fit 决定。

## Consequences

正向影响：

- 消除 ADS/HyAgent 双产品叙事；
- 可以从最终产品反推 Control Plane、Agent Runtime、Knowledge 和 Integration 边界；
- 避免迁移工作决定产品架构；
- Roadmap 可以直接围绕用户可用版本组织。

代价：

- 旧 Issue、文档和 branch 中仍会保留 ADS 名称，需要逐步 supersede；
- Huayan source implementation 的迁移清单需要按新 Capability Map 重分类；
- 一段时间内需要保留 ADS 作为历史 provenance 术语。

## Rejected alternatives

### 保持“先 ADS、后 HyAgent”双阶段产品模型

拒绝。会继续让迁移和 Core 收口优先于最终产品设计，并造成架构重复。

### 立即删除所有 ADS 术语

拒绝。历史 Issue、commit、schema 和 Huayan provenance 仍依赖该名称；直接删除会破坏可追溯性。采用“产品名废止、历史语义保留”的渐进方式。
