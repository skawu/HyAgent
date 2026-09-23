# HyAgent Requirement Evidence Ledger V1

> 状态：ACTIVE / ADS REWORK
> 关联：#82
> 目的：为 Product Requirements 提供稳定、可追溯的 L0 Evidence Identity。Evidence 只证明来源事实，不自动等于 Requirement Acceptance。

## 1. 规则

- `RE-*` 是 Evidence Identity，不是 Product Requirement；
- Human 原始表达、Accepted Decision、Accepted Artifact、ADS Validated Semantics、Owner Synthesis 必须区分；
- `OWNER_SYNTHESIS` 默认只支持 Candidate Requirement，不能冒充 Human Accepted；
- 新 Evidence 若推翻旧 Evidence，必须通过 supersession 明确记录；
- Product Requirement 必须通过 machine-readable registry 引用这些 `RE-*`。

## 2. Evidence Ledger

| ID | Type | State | Source | Locator | Summary |
| --- | --- | --- | --- | --- | --- |
| RE-HUM-001 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-001 | 目标优先；历史实现可全部重来，但目标和产品愿景不能变。 |
| RE-HUM-002 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-002 | 先明确用户怎么用，再讨论内部技术架构。 |
| RE-HUM-003 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-003 | 正式用户入口采用 Desktop-first；Web 更适合聊天，不适合作为专业工作入口。 |
| RE-HUM-004 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-004 | 回到系统性详细产品设计。 |
| RE-HUM-005 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-005 | 补齐产品需求文档，并形成需求→产品→技术架构→设计的事实对照。 |
| RE-HUM-006 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-006 | 按照 ADS 规范复盘已完成工作并审查下一步。 |
| RE-HUM-007 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-007 | 授权按复盘后的 ADS REWORK 连续推进。 |
| RE-HUM-008 | HUMAN_EXPLICIT | CAPTURED | https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760 | RE-HUM-008 | 宣传视频服务产品表达，不应反向定义产品事实。 |
| RE-DEC-001 | HUMAN_ACCEPTED_DECISION | ACCEPTED | https://github.com/skawu/HyAgent/issues/30 | Final state / Accepted product loop | Human 选择 C：Product Design V1 PASS + P1 continuation；Accepted product loop 固定。 |
| RE-DES-001 | ACCEPTED_ARTIFACT | ACCEPTED | https://github.com/skawu/HyAgent/blob/1a89a4b49c73e98e7984920c9ae3a957af757e83/docs/product/hyagent-product-design-v1.md | blob 860ccf97546cabc70f86af57a2466b5637fcdb6e | Human Gate 后合并的 Product Design V1 artifact；Authority 来自 RE-DEC-001。 |
| RE-ADS-001 | ADS_VALIDATED_SEMANTICS | ACCEPTED | https://github.com/skawu/HyAgent/blob/docs/hyagent-architecture-design-v1/docs/product/ads-heritage-and-hyagent-absorption.md | blob 94866a40bd3b268c5b8181222cab2f92507a0bc1; accepted heritage scope via RE-DEC-001 | Authority/Capability、Task/Execution、Result/Acceptance、Evidence、Provider-neutral、Knowledge lifecycle 等 ADS 已验证治理语义。 |
| RE-OWN-001 | OWNER_SYNTHESIS | CANDIDATE | https://github.com/skawu/HyAgent/blob/docs/hyagent-architecture-design-v1/docs/product/hyagent-product-design-v2.md | blob ceabf54f5d3f9ea8e89b1939fc286bb34d348ba5; target users / user journeys / desktop workspace | Owner 根据 accepted V1 + Human Desktop 决策综合出的目标用户、JTBD 与 Desktop 用户工作方式；待 Human 联合 Gate。 |
| RE-OWN-002 | OWNER_SYNTHESIS | CANDIDATE | https://github.com/skawu/HyAgent/blob/docs/hyagent-architecture-design-v1/docs/product/product-form-factor-and-runtime-topology.md | blob f697b9c4b1225662b9101852804d3c6e71bc2cae; Local runtime/background/security implications | 从 Desktop-first 推导出的 Local Background Runtime、Local no-central-server、native integration、安全边界等 Candidate 产品要求。 |
| RE-OWN-003 | OWNER_SYNTHESIS | CANDIDATE | https://github.com/skawu/HyAgent/issues/33 | Team/Enterprise optional shared service section | Team/Enterprise 产品形态及语义连续性 Candidate；未单独获得 Human Acceptance。 |
| RE-OWN-004 | OWNER_SYNTHESIS | CANDIDATE | https://github.com/skawu/HyAgent/blob/docs/hyagent-architecture-design-v1/docs/product/hyagent-product-design-v2.md | blob ceabf54f5d3f9ea8e89b1939fc286bb34d348ba5; professional capability sections | Domain/Scenario/Skill/Failure Signature 等专业能力细节 Candidate；核心治理边界受 ADS accepted semantics 约束。 |

## 3. Human 原始输入的 Durable Capture

`RE-HUM-001 ~ RE-HUM-008` 的逐字摘录已经固化在：

- https://github.com/skawu/HyAgent/issues/82#issuecomment-5792464760

该评论是当前对话 Evidence 的 GitHub durable capture。它不自动扩大 Human Authority；Owner 从这些输入推导的产品要求仍需以 `CANDIDATE` 标记，直到 Human Gate 明确接受。

## 4. Accepted Product Baseline Evidence

`RE-DEC-001` 记录 Human 对 Product Design V1 的正式 PASS：

- Issue #30：`PASS WITH P1 CONTINUATION / PRODUCT BASELINE FROZEN`

它可以作为 V1 已明确包含的 Goal-first、Owner responsibility、Requirement/Design、Review/REWORK、Delivery/Human Acceptance 等产品原则的 Accepted provenance。

Desktop-first 使用独立 Human Evidence `RE-HUM-003`，不通过 V1 反向推导。

## 5. Owner Synthesis

`RE-OWN-*` 是 Owner 综合证据，只支持 Candidate Requirement：

- `RE-OWN-001`：目标用户 / JTBD / Desktop 用户工作方式；
- `RE-OWN-002`：Local Background Runtime、Local no-central-server、Desktop-native integration、安全边界；
- `RE-OWN-003`：Team/Enterprise Shared Service 与语义连续性；
- `RE-OWN-004`：Professional Capability 的细节扩展。

这些内容可以进入 Human Requirements/Product 联合 Review，但在 Human PASS 前不得标记为 `ACCEPTED`。
