# HyAgent Technology Selection Matrix V1

> 状态：Technology Selection Supporting Analysis
> 主方案：`technology-selection-v1.md`

评分：5 = 明显适合，1 = 明显不适合。评分只用于解释选择，不代替具体风险验证。

---

## 1. Desktop UI Framework

| 维度 | Qt 6.8 LTS | Tauri | Electron |
|---|---:|---:|---:|
| 本地工具 / 设备 / OS 深度集成 | 5 | 4 | 3 |
| 多窗口专业 Desktop | 5 | 4 | 4 |
| Windows/Linux/macOS + ARM64 | 5 | 4 | 5 |
| 长期稳定支持策略 | 5 | 3 | 2 |
| 运行时资源占用 | 4 | 5 | 2 |
| C/C++ SDK / 工业设备接入 | 5 | 4 | 3 |
| Web 前端生态复用 | 2 | 5 | 5 |
| 避免 WebView 平台差异 | 5 | 2 | 4 |
| 产品所需原生工作台匹配度 | **5** | 4 | 3 |

**选择：Qt 6.8 LTS + C++20 + Qt Quick/QML。**

Tauri 是未来可能的轻量 Companion candidate，不作为当前 Desktop 主框架。Electron 的生态成熟，但 Chromium runtime、升级节奏和 native bridge 成本与 HyAgent 长期本地工程工作台定位不匹配。

---

## 2. Local Runtime Language

| 维度 | Go | C++ | Rust | TypeScript/Node |
|---|---:|---:|---:|---:|
| 长任务 / 网络 / streaming | 5 | 3 | 5 | 5 |
| 跨平台单二进制 | 5 | 4 | 5 | 2 |
| Provider/API 集成效率 | 5 | 2 | 4 | 5 |
| 子进程 / 工具编排 | 5 | 4 | 5 | 4 |
| 与 Team Server 复用 | 5 | 2 | 3 | 3 |
| 内存/运行时可控 | 4 | 5 | 5 | 2 |
| 开发复杂度 | 5 | 3 | 2 | 4 |
| 动态 ABI 风险 | 5 | 2 | 4 | 4 |

**选择：Go 1.27 local runtime。**

C++ 保留在 Desktop UI/native integration；Rust 可作为未来高隔离/系统级 adapter 技术，但当前引入第三套核心语言收益不足。

---

## 3. Local Semantic Store

| 维度 | SQLite | File-only Markdown/JSON | RocksDB | PostgreSQL Local |
|---|---:|---:|---:|---:|
| 零运维本地嵌入 | 5 | 5 | 5 | 1 |
| ACID 跨对象事务 | 5 | 2 | 4 | 5 |
| 关系/Authority 查询 | 5 | 2 | 2 | 5 |
| Full-text search | 5 | 2 | 2 | 5 |
| Portable single-user | 5 | 5 | 4 | 2 |
| Offline outbox/inbox | 5 | 3 | 5 | 5 |
| Human diff 可读 | 1 | 5 | 1 | 1 |
| 总复杂度 | **5** | 3 | 3 | 2 |

**选择：SQLite canonical structured store + human-readable export + content-addressed payload。**

Human 可读性通过 Product UI / deterministic export 解决，不要求数据库本体适合 Git diff。

---

## 4. Team Server Runtime

| 维度 | Go Modular Monolith | Java/Kotlin | Rust | Node/TypeScript |
|---|---:|---:|---:|---:|
| 并发 API / streaming | 5 | 5 | 5 | 5 |
| 单二进制私有化部署 | 5 | 2 | 5 | 2 |
| local runtime 代码/契约复用 | 5 | 1 | 2 | 1 |
| 企业运维成熟度 | 5 | 5 | 3 | 4 |
| 开发复杂度 | 5 | 3 | 2 | 4 |
| 性能/资源 | 5 | 3 | 5 | 3 |

**选择：Go 1.27 modular monolith。**

不提前微服务化。

---

## 5. Team Database

| 维度 | PostgreSQL 18 | MySQL 8.x | Document DB | Distributed SQL |
|---|---:|---:|---:|---:|
| 强事务 Shared Truth | 5 | 5 | 3 | 5 |
| relational + JSON extension | 5 | 4 | 4 | 4 |
| Authority / audit query | 5 | 5 | 3 | 5 |
| Full-text / advanced query | 5 | 4 | 4 | 4 |
| 自建企业部署成熟度 | 5 | 5 | 3 | 3 |
| 当前需要的复杂度 | **5** | 4 | 3 | 2 |

**选择：PostgreSQL 18。**

截至 2026-09，PostgreSQL 19 仍为 Beta，不作为生产基线。

---

## 6. Semantic Sync

| 方案 | 适合文本 merge | 适合 Authority 语义 | Offline | 可解释冲突 | 复杂度 |
|---|---:|---:|---:|---:|---:|
| Generic CRDT | 5 | 2 | 5 | 2 | 2 |
| OT | 5 | 1 | 3 | 2 | 2 |
| Git file merge | 4 | 1 | 5 | 2 | 4 |
| Revisioned Semantic Change | 3 | **5** | 5 | **5** | 4 |

**选择：Revisioned Semantic Change + optimistic concurrency + explicit semantic conflict。**

原因：HyAgent 的核心冲突是“这个产品事实谁有权改、改了什么语义”，不是“两个字符怎么合并”。

---

## 7. Desktop ↔ Runtime / Server Contract

| 方案 | Typed | Streaming | C++/Go | Browser | 兼容治理 |
|---|---:|---:|---:|---:|---:|
| gRPC/Protobuf | 5 | 5 | 5 | 3 | 5 |
| REST/OpenAPI | 4 | 2 | 5 | 5 | 4 |
| WebSocket JSON | 2 | 5 | 5 | 5 | 2 |
| custom binary | 5 | 5 | 2 | 1 | 1 |

**选择：Desktop 强类型路径使用 gRPC/Protobuf；Web 使用 HTTP/JSON + SSE。**

不要求所有客户端共用同一种 transport，但共享 semantic contract 与对象身份。

---

## 8. External Tool / Plugin

| 方案 | 跨语言 | 生态 | 隔离 | HyAgent Governance 可包裹 | 选择 |
|---|---:|---:|---:|---:|---|
| MCP | 5 | 5 | 4 | 5 | External tools 首选 |
| In-process C ABI plugin | 4 | 2 | 1 | 3 | 不作为默认 |
| Dynamic Qt plugin | 2 | 2 | 1 | 3 | UI-specific only |
| Shell scripts only | 5 | 5 | 3 | 2 | capability 内辅助 |

**选择：MCP + HyAgent Native Tool Contract。** MCP 不替代 Authorization / Evidence / ADS。

---

## 9. Model Adapter

| 方案 | SDK 变化隔离 | 跨语言扩展 | Streaming | Crash isolation | 结论 |
|---|---:|---:|---:|---:|---|
| Provider SDK 直接进入 domain | 1 | 2 | 5 | 1 | 拒绝 |
| Built-in Go adapter behind contract | 4 | 3 | 5 | 3 | 官方 provider |
| JSON-RPC stdio process adapter | 5 | 5 | 4 | 5 | 用户/企业扩展 |
| Dynamic shared library | 2 | 2 | 5 | 1 | 不作为默认 |

**选择：built-in Go adapters + out-of-process JSON-RPC custom adapters。**

---

## 10. Source Mutation Isolation

| 方案 | Git 工程 | 设备/SDK access | 启动成本 | 隔离强度 | 默认适用 |
|---|---:|---:|---:|---:|---:|
| Git worktree + host process | 5 | 5 | 5 | 3 | **默认** |
| Docker/Podman | 4 | 2 | 3 | 5 | 可选 capability |
| VM | 4 | 3 | 1 | 5 | 特殊高风险 |
| 直接原工作树修改 | 5 | 5 | 5 | 1 | 单写/明确授权才允许 |

**选择：worktree/staging 为 mutation isolation 主手段，容器是可选能力而非前提。**

---

## 11. V1 复杂度预算

为了防止技术架构膨胀，V1 明确限制：

- 1 个 Qt Desktop app；
- 1 个 local Go runtime；
- 0..N 个短生命周期 execution/adapter child process；
- Team Server 先 1 个 modular monolith；
- 1 个 PostgreSQL；
- object storage optional；
- no Redis / Kafka / Kubernetes / ElasticSearch baseline。

只有真实性能、隔离、可用性或组织边界证据出现后，才能提升基础设施复杂度。
