# HyAgent Technology Validation Plan V2

> 状态：**CURRENT TECHNOLOGY PROOF PLAN**  
> 上游：`technology-selection-v2.md`  
> 目的：在进入业务功能大规模实现前，用真实代码/环境验证 V2 的关键技术假设与“复用而不失去 HyAgent 语义”的边界。

任何核心项失败：

`Evidence → Technology REWORK → 更新选型 → 重做相关 Proof`

不得通过修改 Product/Architecture/Detailed Design 语义掩盖技术失败。

---

## TP-01 Qt Product Workbench ↔ IDE Bridge

验证：
- Qt Desktop 打开 Product / Goal；
- 跳转 VS Code/Cursor 到指定 workspace/file/line；
- IDE companion 能读取当前 Goal / Requirement summary；
- IDE 内可回传 selected file/change/evidence reference；
- HyAgent MCP Server 能被至少一个主流 coding client 消费；
- 不要求 HyAgent 自己实现完整 source editor/debugger。

PASS：Product Workbench 与现有 IDE 间往返不会产生明显上下文断裂；用户不需要复制粘贴 Goal/路径/证据。

---

## TP-02 Qt Desktop ↔ Go Runtime IPC / Packaging

验证：
- Windows / Linux / macOS；
- C++ gRPC ↔ Go；
- streaming/cancel/reconnect；
- random loopback endpoint + local auth；
- UI crash/restart 后 reconnect；
- installer 同时部署 UI/runtime；
- upgrade/rollback/version mismatch；
- uninstall 不误删 Workspace facts。

---

## TP-03 SQLite Semantic Fact Repository

验证：
- schema migration；
- WAL/FTS5；
- Requirement relations / materialized current truth transaction；
- crash recovery；
- outbox/inbox；
- deterministic export/import；
- content-addressed payload integrity。

PASS：强制 crash 后无 silent fact/provenance loss。

---

## TP-04 Provider Official SDK + Capability Router

至少 OpenAI / Anthropic / Gemini：
- official Go SDK；
- streaming；
- tool calling；
- structured output；
- provider-specific advanced capability；
- cancellation/retry/rate-limit mapping；
- usage/cost/latency events；
- secret/redaction；
- model switch without Goal identity change。

PASS：统一 Router 不把三家能力抹平成 `prompt→text`，也不让 provider session 成为 canonical fact。

---

## TP-05 Model Qualification / Evaluation

构造 Owner 与 Executor 任务集：
- requirements synthesis；
- architecture review；
- code edit；
- tool use；
- structured output；
- long context；
- failure recovery。

产出：
- capability probe；
- quality/reliability score；
- latency/cost；
- model qualification record；
- fallback recommendation。

PASS：角色资格来自 Evidence，不按厂商品牌写死。

---

## TP-06 MCP Official Go SDK — Local / Remote

验证最新支持 spec：
- stdio local MCP；
- remote Streamable HTTP；
- version negotiation；
- auth/OAuth；
- discovery/tools/resources；
- timeout/cancel/progress；
- malformed/malicious response；
- server crash/reconnect。

明确不写自有 MCP wire parser。

---

## TP-07 MCP Governance Wrapper

证明：

`MCP available tool → HyAgent policy/authority → Authorized Action → MCP call → Evidence`

验证：
- data egress deny；
- Human approval-required tool；
- credential boundary；
- read-only vs mutation；
- audit/evidence；
- MCP tool success 不自动 Engineering PASS。

---

## TP-08 Provider-managed MCP vs HyAgent-managed MCP

选一个 remote SaaS MCP，对比：
- latency；
- token/data path；
- auth；
- approval；
- audit/evidence；
- provider lock-in；
- failure behavior。

形成决策规则，不要求所有 MCP 强制走同一路径。

---

## TP-09 HyAgent as MCP Server

至少让 VS Code/Cursor 类客户端调用：
- read current Product/Goal/Requirement；
- query Evidence metadata；
- create Evidence candidate（受控 mutation）。

PASS：外部 coding tool 能消费 HyAgent 语义，但不能绕过 Authority。

---

## TP-10 A2A v1 External Agent Interop

验证：
- Agent Card discovery；
- task/message；
- artifact；
- streaming/resubscribe；
- external agent failure；
- capability mismatch；
- HyAgent Goal ↔ A2A task mapping。

PASS：A2A 只作为 external execution/interoperability，A2A task state 不覆盖 HyAgent Goal truth。

如果 Go SDK maturity 仍不足，可把 V1 产品能力标为 experimental，但不得自造替代通用协议。

---

## TP-11 Native Agent Loop / Framework Adapter Boundary

### Native Go executor

验证：
- provider turn；
- tool loop；
- cancellation；
- retry budget；
- context refresh；
- execution event/evidence persistence。

### Framework Adapter

至少完成一个 OpenAI Agents SDK 或 Google ADK worker PoC：
- delegate Work Package；
- receive result/artifact；
- trace/reference；
- framework session 不成为 Goal fact source。

PASS：可替换 backend，ADS/Goal 不绑定 Framework。

---

## TP-12 Local Durability / Temporal Threshold

构造：
- runtime crash；
- machine reboot；
- 30min+ tool wait；
- Human interrupt/resume；
- multi-step retry。

先用 SQLite state machine 完成。

再用同一场景评估 Temporal：
- 增加了哪些保证；
- 运维成本；
- Desktop 是否值得；
- Remote Runner/Enterprise 何时达到引入阈值。

PASS：得到明确的“什么时候引入 Temporal”标准，而不是凭偏好。

---

## TP-13 Git / LSP / DAP / Existing IDE Reuse

验证：
- system Git / worktree dirty-state isolation；
- Git LFS / credential helper；
- LSP server 接入最少两类语言；
- DAP 接入一个 debugger；
- HyAgent 只关联 Goal/Evidence，不实现 language server/debugger 本身。

---

## TP-14 Playwright Validation / Evidence

验证：
- CLI/Test/MCP 至少一种主路径；
- Chromium + Firefox + WebKit 最小用例；
- screenshot/trace/test result 转 Evidence；
- browser tool mutation 受 Authorized Action；
- agent-generated test 与 independent validation 区分。

---

## TP-15 Team Semantic Sync / Local-sensitive Evidence

两个 Desktop + Team Server：
- offline edits；
- shared revision change；
- semantic conflict；
- Authority rejection；
- metadata/hash/ref sync；
- local payload 不上传；
- reconnect/rebase；
- progress/alignment 不被 last-write-wins 污染。

---

## TP-16 Team Server Minimal Deployment

- Go modular monolith；
- PostgreSQL；
- no Redis/Kafka baseline；
- transactional outbox；
- OIDC test IdP；
- TLS；
- Vue Web；
- Desktop semantic sync；
- backup/restore；
- OpenTelemetry。

目标：证明当前规模不需要微服务/K8s mandatory。

---

## TP-17 OCI Capability Artifact / ORAS

验证：
- pure Skill capability；
- capability manifest custom media type；
- files/layers；
- local OCI Layout；
- private registry push/pull；
- multi-platform binary capability；
- subject/referrer attachment；
- Team registry semantic metadata ↔ OCI digest link。

---

## TP-18 Sigstore / Cosign / Enterprise Offline Trust

验证：
- sign/verify OCI artifact；
- sign/verify blob；
- keyless OIDC；
- self-managed key/KMS-like path；
- offline verification bundle；
- private/air-gapped policy；
- revoked/untrusted capability quarantine；
- attestation/SBOM reference。

PASS：HyAgent 不自研密码学签名协议。

---

## TP-19 `.hycap` Offline UX Wrapper

验证是否有必要保留 `.hycap` 文件名：
- export signed portable OCI layout → single file；
- offline import；
- verify before install；
- round-trip digest stable；
- 不引入第二套 manifest/signature semantics。

如果无明显 UX 价值，直接 RETIRE `.hycap` 名称。

---

## TP-20 Qt License / LTS / Supply Chain

确认：
- 实际 Qt license；
- 6.8 LTS patch 获取与安全更新；
- 动态/静态链接策略；
- notices / SBOM；
- Qt framework / third-party dependency supply-chain；
- 后续迁移到新的 LTS line 的策略。

---

# Proof 分层

## Gate 前 Design Proof

当前文档/外部资料必须证明：
- 候选存在；
- 复用边界合理；
- 没有明显标准遗漏；
- 有 fallback。

## Gate 后 Phase 0 Runtime Proof

TP-01..TP-20 不要求全部在 Human Technology Gate 前写完生产代码，但必须纳入 Implementation WBS Phase 0，并在依赖它的业务 Slice 大规模实现前 PASS。

其中以下为 **hard blocker**：

- TP-01/02 Desktop path；
- TP-03 facts；
- TP-04 Provider SDK；
- TP-06/07 MCP；
- TP-11 Agent runtime boundary；
- TP-15 semantic sync（Team Slice 前）；
- TP-17/18 capability distribution（Team/Enterprise capability promotion 前）；
- TP-20 license/readiness（正式发布前）。
