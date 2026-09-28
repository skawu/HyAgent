# HyAgent Technology Gate V1

> 状态：**PASS CANDIDATE / READY FOR HUMAN TECHNOLOGY GATE**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> Detailed Design Gate：PASS  
> Technology：`technology-selection-v1.md`  
> Matrix：`technology-selection-matrix-v1.md`  
> Validation Plan：`technology-validation-plan-v1.md`  
> Implementation WBS：HOLD

---

## 1. Gate 目标

Technology Gate 判断：

> **候选技术栈是否能够承载已接受的 Product / Architecture / Detailed Design，同时保持 Desktop-first、local-first、Shared Truth、Authority、扩展可信边界和长期维护能力，并且没有用不必要的基础设施复杂度换取表面先进性。**

---

## 2. Gate 检查

| # | 条件 | 结论 | 说明 |
|---|---|---|---|
| T1 | Desktop 是第一等完整产品 | PASS | Qt Desktop + local `hyagentd`，不依赖 Team Server |
| T2 | UI 生命周期与长期 Goal Runtime 解耦 | PASS | Qt UI + Go background runtime |
| T3 | Windows/Linux/macOS 与 x64/ARM64 路径成立 | PASS CANDIDATE | Qt/Go/gRPC/SQLite 均跨平台；需 TV-01/03 实机验证 |
| T4 | `.agents` 可承载事务、关系、搜索、outbox/inbox | PASS | SQLite + WAL + FTS5 + payload store |
| T5 | Human-readable/portable 与 structured truth 可同时满足 | PASS | SQLite canonical + deterministic export + payload files |
| T6 | Team Shared Truth 不要求上传完整源码 | PASS | PostgreSQL semantic metadata + optional object storage/ref |
| T7 | Team sync 不退化为 last-write-wins/文本 merge | PASS | revisioned Semantic Change + Authority/conflict validation |
| T8 | Team Server 不成为 Coding Agent Farm | PASS | Go collaboration server 不包含成员 workspace agent runtime |
| T9 | Future Runner 不破坏 Desktop-first | PASS | 独立 Execution Node contract，非 Team Server responsibility |
| T10 | Model provider 可替换 | PASS | provider-neutral contract + built-in/out-of-process adapters |
| T11 | 外部工具生态可扩展且仍受 HyAgent Governance | PASS | Native Tool Contract + MCP |
| T12 | 未知 Development Capability 可打包/签名/晋级 | PASS CANDIDATE | `.hycap` contract；需 TV-10 PoC |
| T13 | Local source mutation 有现实隔离路径 | PASS CANDIDATE | system Git worktree + optional sandbox；需 TV-04 |
| T14 | Team/Enterprise 能私有化且不强制 K8s | PASS | Go modular monolith + PostgreSQL + optional object store |
| T15 | 基础设施复杂度受控 | PASS | no Redis/Kafka/Elastic/K8s/vector DB baseline |
| T16 | 技术版本处于当前稳定/长期支持范围 | PASS | Qt 6.8 LTS、Go 1.27、PostgreSQL 18、Node 24 LTS |
| T17 | 关键技术假设有明确失败/REWORK 路径 | PASS | TV-01..TV-11 validation plan |
| T18 | 技术选择没有反向修改 Product/Architecture semantics | PASS | 所有选择映射既有 contract，不新增产品 Authority |

---

## 3. 关键选择

### Desktop

**Qt 6.8 LTS + C++20 + Qt Quick/QML**。

理由：专业原生 Desktop、本地文件/设备/多窗口/跨平台、长期支持与本产品匹配。

### Local Runtime

**Go 1.27 `hyagentd`**。

UI 与长期 Goal / model / tool / sync / background runtime 分离，但都属于本机 HyAgent Desktop 产品。

### Local Facts

**SQLite + WAL + FTS5 + content-addressed payload**。

不采用 file-only canonical，也不把本机 DB 放网络共享目录。

### Team

**Go 1.27 modular monolith + PostgreSQL 18**；object storage optional。

### Web

**Vue 3 + TypeScript + Vite + Node 24 LTS**。

### Protocol

- Qt/C++ ↔ local runtime：gRPC + Protobuf；
- Desktop ↔ Team：TLS gRPC + Protobuf；
- Web：HTTP/JSON + SSE；
- External tools：MCP 2026-07-28；
- Custom model adapters：versioned JSON-RPC over stdio。

### Sync

**Revisioned Semantic Change + optimistic concurrency + explicit semantic conflicts**，不采用 generic CRDT 作为 Shared Truth 核心。

---

## 4. 已知风险与处理

### R1 — Qt LTS License / Maintenance

Qt 6.8 的长期 patch/安全维护策略必须与公司实际 license 匹配。Technology Direction 可先通过，但正式产品发布前 **TV-11 必须 PASS**。

如果无法获得满足要求的 6.8 LTS maintenance：

- Qt framework 选择不自动失效；
- 需要重新评估 Qt minor/version policy；
- 不允许静默停留在无安全维护版本。

### R2 — C++ UI + Go Runtime 双语言复杂度

代价：构建、IPC、调试和 packaging 多一层。

收益：UI/runtime lifecycle 解耦、后台任务稳定、provider/network 开发效率、Team Server 语言复用。

通过 TV-01/03 验证其真实成本；若 packaging/IPC 成本超出收益，Technology REWORK，而不是把所有语义塞回 QML/UI。

### R3 — gRPC Local Loopback

需要验证本机认证、端口发现、firewall、stream cancel 与 upgrade compatibility。TV-01 是 Phase 0 blocker。

### R4 — MCP 快速演进

HyAgent 必须 pin/negotiation 支持的 MCP spec version，不跟随协议最新版本无条件升级。MCP 是外部 tool adapter，不是核心事实/治理协议。

### R5 — `.hycap` 自定义格式

它是 HyAgent-specific capability distribution contract，需要通过 TV-10 验证 signing、compatibility、quarantine、promotion；后续可映射 OCI，不把 OCI 设为本地前提。

---

## 5. Implementation WBS 的强制 Phase 0

Technology Gate PASS 后，Implementation WBS 必须首先建立 **Phase 0 — Technology Proof**，至少覆盖：

- TV-01 Qt ↔ Go gRPC；
- TV-02 SQLite fact repository；
- TV-03 Desktop packaging；
- TV-04 Git worktree isolation；
- TV-05 Model adapter；
- TV-06 MCP boundary；
- TV-07 Semantic Sync；
- TV-08 local-sensitive Evidence；
- TV-09 minimal Team deployment；
- TV-10 `.hycap`；
- TV-11 Qt license / maintenance readiness。

Phase 0 不是“先随便做个 Demo”；它负责验证 Technology Selection 的高风险假设。任何核心项失败必须触发 Technology REWORK。

---

## 6. Owner Gate 结论

Owner 结论：**PASS CANDIDATE**。

理由：

1. 选择直接服务当前 Product / Architecture / Detailed Design；
2. Desktop / Team / Enterprise 物理技术边界与产品边界一致；
3. local-first 与 sensitive-code boundary 成立；
4. 扩展性没有绕过 HyAgent Governance；
5. 当前基础设施复杂度受到主动控制；
6. 所有高风险技术假设都已经被显式列入 Phase 0 proof，而不是被当成“以后再说”；
7. 未发现需要反向修改 Product / Architecture / Detailed Design 的技术冲突。

因此提交 Human Technology Gate。

Human Gate：

- **PASS**：Technology Selection V1 成为当前技术基线，解锁 Implementation WBS；
- **REWORK**：指出技术方向问题，Implementation WBS 继续 HOLD。
