# HyAgent Technology Validation Plan V1

> 状态：Technology Selection Supporting Validation Plan
> 目的：定义进入大规模 Implementation 前必须用真实代码/环境验证的高风险技术假设。

Technology Selection 可以基于成熟技术与架构契约做 Gate，但以下项目必须成为 Implementation WBS 最前置的技术验证任务；任何失败都应回到 Technology REWORK，而不能通过业务代码绕开。

---

## TV-01 Qt Desktop ↔ Go Runtime IPC

验证：

- Windows / Linux / macOS；
- Qt C++ gRPC client ↔ Go gRPC server；
- unary / server streaming / cancellation；
- runtime 随机 loopback port + local token；
- UI kill/restart 后重新连接；
- protocol version mismatch 可解释失败。

通过标准：UI crash/restart 不导致 runtime Goal state 丢失，IPC 不监听非 loopback interface。

---

## TV-02 Go Runtime + SQLite Workspace Repository

验证：

- schema migration；
- WAL；
- FTS5；
- transaction across Requirement / relation / current materialization；
- crash recovery；
- outbox/inbox；
- deterministic export/import；
- content-addressed payload corruption/hash detection。

通过标准：强制终止进程后可恢复到一致状态；当前事实与 Evidence provenance 不发生静默丢失。

---

## TV-03 Qt + Go Desktop Packaging

验证：

- Desktop 安装包同时部署 `hyagentd`；
- runtime version 与 UI version compatibility；
- upgrade/rollback；
- process discovery / start / stop；
- uninstall 不误删 Workspace `.agents` data。

---

## TV-04 System Git / Worktree Mutation Isolation

验证：

- branch/worktree create/cleanup；
- dirty workspace；
- Git LFS；
- enterprise credential helper；
- concurrent non-conflicting Work Package；
- failed execution cleanup；
- Windows path/locking edge cases。

通过标准：并行 execution 不修改错误工作树，失败不丢用户已有未提交修改。

---

## TV-05 Model Adapter Contract

验证：

- built-in Go provider adapter；
- JSON-RPC stdio custom adapter；
- streaming；
- tool call；
- structured output；
- cancellation；
- rate limit / retry taxonomy；
- adapter crash/restart；
- secret 不写入普通 log。

---

## TV-06 MCP External Tool Boundary

验证 MCP 2026-07-28：

- tool discovery；
- tool call；
- authorization before call；
- data-egress policy；
- timeout/cancel；
- evidence capture；
- malicious/invalid server response isolation。

MCP 成功不等于 HyAgent Engineering Acceptance。

---

## TV-07 Team Semantic Sync

构造两个 Desktop + 一个 Team Server：

1. shared baseline revision N；
2. Desktop A offline change；
3. Desktop B accepted shared change；
4. A reconnect；
5. server 检测同一 semantic object impact；
6. 无 Authority 的 change 不进入 shared truth；
7. conflict 显示受影响产品事实，而不是数据库冲突。

通过标准：不使用 source file merge/last-write-wins 也能闭合。

---

## TV-08 Local-sensitive Evidence

验证：

- Team Server 只收到 metadata/hash/ref；
- local payload 保持本机；
- teammate 能理解 Evidence 存在但无权/无数据访问；
- product progress 不因 payload local-only 被伪造成无证据。

---

## TV-09 Team Server Minimal Deployment

验证：

- Go server + PostgreSQL 18；
- no Redis/Kafka；
- transactional outbox；
- OIDC test IdP；
- TLS；
- Web Vue UI；
- Desktop gRPC sync；
- backup/restore。

目标是证明 modular monolith 足够，而不是提前证明微服务可行。

---

## TV-10 Capability Package

验证 `.hycap`：

- manifest schema；
- SHA-256 manifest；
- Ed25519 sign/verify；
- compatible contract version；
- declarative-only package；
- package with out-of-process adapter；
- untrusted package rejected/quarantined；
- Workspace → Team promotion retains origin/scope/evidence。

---

## TV-11 Qt License / Maintenance Readiness

实施前必须明确：

- 实际采用的 Qt license；
- 6.8 LTS patch 获取策略；
- 安全更新责任；
- 第三方 notice / SBOM；
- 安装包动态/静态链接策略与相应合规要求。

这是正式发布与长期维护前置条件，不能以“技术上能编译”替代。

---

## Gate 关系

Technology Gate 可以确认**技术方向**；上述 TV-01..TV-11 必须进入 Implementation WBS 的 Phase 0 / Technical Proof，并在业务功能大规模实现前完成。

若 PoC 证明某项核心选择不可行：

`Evidence → Technology REWORK → 更新选型 → 重新验证`

不得通过修改 Product/Architecture 语义掩盖技术失败。
