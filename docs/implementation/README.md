# HyAgent Implementation

> 当前阶段：**Human Stage Gate A 已授权 Product Runtime implementation；#90 P0A-07 TP-06 已集成；#91 P0A-08 由 Human `HRE-20261019-001` 裁定性能预算维持硬指标（<=512 MB、Core CPU <1 %），实测 583.6 MB / 2.19 % 单核，判 `PERF FAIL` 并转 `REWORK / 重新技术选型`，不进入 Engineering Acceptance**（历史阶段见下文）

## 当前基线

- Product：Requirements V4 / Product Design V5 — PASS
- Architecture V3：PASS
- Detailed Design V2：PASS
- Technology Selection V3：PASS / CURRENT ACCEPTED
- Validation Policy：`HRE-20260928-027` — **LOCAL BUILD/TEST DEFAULT; WORKFLOW OPT-IN ONLY**
- WBS：`implementation-wbs-v2.md`
- Delta：`implementation-wbs-v2-delta-impact-analysis.md`
- Technology Proof：`../technology/technology-validation-plan-v3.md` — TP-01..TP-26
- Execution / Result-Evidence contract：`execution-contract-v1.md`、`result-evidence-contract-v1.md`（机器可读 `execution-artifacts-schema-v1.json`；fail-closed validator `tools/requirements/validate_execution_artifacts.py`）— Issue #8

`implementation-wbs-v1.md` 保留 historical provenance，不再作为 current execution plan。

## 当前执行主线（2026-10-09）

Human Stage Gate A 已由 #86 明确授权 **HyAgent Product Runtime implementation**；旧 ADS 自校验阶段及 HOLD 说明不再是当前执行 Authority。已接受 Product V4/V5、Architecture V3、Detailed Design V2、Technology V3 与 WBS V2 不变。

| WBS | Issue / 组件 | 当前事实 |
|---|---|---|
| P0A-01 | #87 Semantic Fact Repository V11 | ENGINEERING ACCEPTED / INTEGRATED — PR #118 |
| P0A-02 | #100 Goal Guard | ENGINEERING ACCEPTED / INTEGRATED — PR #120/#122 |
| P0A-03 | #101 Requirement Realization | ENGINEERING ACCEPTED / INTEGRATED — PR #123 |
| P0A-04 | #93 Responsibility / Resource Attribution | ENGINEERING ACCEPTED / INTEGRATED — PR #124 |
| P0A-05 | #88 Native Agent Loop | **WBS BASELINE ENGINEERING ACCEPTED / INTEGRATED / CLOSED** — PR #125 merged `6e09f9c3`; TP-11/TP-12 guarded, fail-closed proof; positive Work No-op/reconciliation remain unsupported |
| P0A-05 enhancement | #130 Work No-op / UNCERTAIN reconciliation | **DEFERRED_WORK_CANDIDATE / NON-GATING**; fail-closed until accepted authority |
| P0A-06 | #89 Provider Capability Router + Runtime Binding | **ENGINEERING ACCEPTED / INTEGRATED / CLOSED** — PR #133 merge `9eae4a21`, TP-04/25; bounded cloud/gateway/local routing and responsibility/egress proofs; broader vendor SDKs not claimed |
| P0A-07 | #90 MCP Interop + Protocol Refresh | **ENGINEERING ACCEPTED / INTEGRATED / CLOSED** — PR #135 merge `ed8a9829`, official Go SDK v1.8.0 stdio/Streamable HTTP 2026-07-28 + legacy, scoped Guard/Args proof TP-06 |
| P0A-08 | #91 Independent Workbench ↔ Runtime + Resource Governor | **PERF FAIL / REWORK REQUIRED — NOT ENGINEERING ACCEPTED**（`HYDEC-20261019-001`）；V1 Vue 3 + Wails v2 Workbench (PR #142, DRAFT) over Go `hyagentd` (PR #137, OPEN)；2026-10-19 复核：`#137 4bea7d1` 与 `#142 c62d518` 的 build/vet/test/race/LF-gofmt 全部 PASS，双窗口 OS viewer lease 与用户级离线安装已验证；但连接态实测 583.6 MB / 2.19 % 单核，未达 <=512 MB / <1 %，Human 裁定维持硬指标；开放门仍有 #92 许可、8 h soak、4C/8GB 机型、WebView2 缺失安装 |
| P0C-06 | #102 | BLOCKED |
| P0A-09 | #92 Qt OSS LGPLv3 commercial-use compliance | OPEN — source/module/installer/relink legal Evidence; Qt Commercial forbidden |

## 并行 ADS 自治理改进

- #126：AI 开发过程的 ADS-owned 临时资产目录、保留、清理与复用评价。HRE-20261008-001/002/003 已随 PR #127 合并；分析/设计 D0 已随 PR #128 合并。**D1 已于 2026-10-20 实现并本地验证**（`internal/adsscratch` + 执行合同 v2 的 scratch 绑定/报告 + validator 语义规则 + `hyagentctl` 的 `draft --scratch`/`run --scratch`/`scratch` 接入，含 `run` 主执行路径集成测试），但未做 Engineering Acceptance；**D2 历史资产安全清理已于 2026-10-20 经 Human `HRE-20261020-001` 执行**，工作空间内 scratch 资产零残留，不得据此宣称整洁（仅 scratch 维度 clean，#126 整体仍待收口）。

## 前端 / 桌面 Workbench（Wails + Vue）

- 按 `HYDEC-20261010-002`（V1 客户端栈：Vue 3 + TS + Vite + Element Plus + Wails v2 + 独立 `hyagentd` over 本地 gRPC）已在 `runtime/workbench/` 落地**首个受界垂直切片**：连 `hyagentd` 的 `Runtime` 投影契约，渲染 Goal/Work/Human-Attention 投影与资源预算、请求优雅停止、实时 watch。**2026-10-20 已验证 `go build` / `npm run build` / `wails build` 全链路编译链接通过**；但仅编译链接通过，**未 Engineering Accept**：WebView2 runtime 未在构建机安装（窗口未实际启动），#91 性能门仍 PERF_HOLD/REWORK、#92 分发/许可门 NOT_RUN。详见 `docs/implementation/workbench-v1.md` 与 `runtime/workbench/README.md`。
- 该 Workbench 是**只读投影 + 控制控制台**（契约明确不暴露 plan 执行 / accept）；plan 执行与验收仍在 `hyagentctl` / 守护进程自身循环。
- 新增 `runtime/hyagentd/pkg/runtimeclient`：**公开客户端 SDK**，封装 `internal/desktopipc` 并暴露投影视图模型，供桌面端（独立 Go 模块）在不触碰 `internal` 包的前提下使用契约。
- Git 管项目正式代码与资产；ADS 管 Agent 生成的开发临时资产。Owner（包括远程）和 Executor（包括本地）均受 ADS 约束。Git worktree clean 不等于 ADS scratch clean。
- #88/#89/#90 的 WBS V2 计划最小基线已完成；#130 的正向恢复与 No-op 授权仍未实现且明确延后，不阻断 #91。#126 Scratch 治理独立，D1/D2 未完成；Issue packet 不是本地执行，不得并发修改活动工作树。

## 当前验证与权威边界

- **Local build/test DEFAULT; CI/workflow OPT-IN by Human only**（HRE-20260928-027）。宿主 Go/Qt 等 toolchain 前置条件不自动升级为 HyAgent-owned 产品子系统（#108）。
- 按根 `AGENTS.md` 的 `resolved → started → accepted exit → semantic assertion` 记录机器命令结果，保持 `TOOL_NOT_FOUND`、`COMMAND_FAILED`、`ASSERTION_FAILED`、`PASS` 独立；`empty output != PASS`。
- `technical blocker cleared != work admitted != execution authorized`；已通过的依赖不自动构成下一 Issue 的执行许可。
- 机器 `PASS` / PR mergeable 不构成 `Engineering Acceptance`。Reviewer 需复核 authority、scope、负向反例、Evidence 与风险。
- PR #125/#133/#135 已分别覆盖 **#88 P0A-05、#89 P0A-06 与 #90 P0A-07 的 WBS 最小 Engineering Acceptance**，**不表示 #130 两项正向能力可用**。#91 已于 2026-10-19 复核：`#137 4bea7d1` 与 `#142 c62d518` 的 build/vet/test/race/LF-gofmt 全部 PASS；但性能门由 Human `HRE-20261019-001` 裁定**维持硬指标**，实测 583.6 MB / 2.19 % 单核未达 <=512 MB / <1 %，故判 `PERF FAIL`（`HYDEC-20261019-001`），#91 不进入 Engineering Acceptance，转 REWORK / 重新技术选型。#92 许可、8 h、4C/8GB 与 WebView2 缺失分支仍未通过。执行前必须 fresh-read #86/#90/#91/#92/#126 与根 AGENTS.md。
- **格式门口径**：本机 `core.autocrlf=true`，工作树为 CRLF，直接 `gofmt -l` 会把上百个文件误判为脏。权威检查必须先用 `git -c core.autocrlf=false archive` 导出 LF 索引内容再执行 `gofmt -l`；本轮 #137/#142 的格式返工即基于该口径。

## 历史投影（截至 2026-09-28 / 阶段授权前，仅作审计）

下列旧 `Current Mainline`/`Current Validation Boundary` 文本保留其历史演进，不可覆盖前述当前状态：

### Historical Current Mainline

- #86 — WBS V2 总治理：ACTIVE
- #95 — historical Actions Runner blocker：**RETIRED / CLOSED / NOT PLANNED**
- #87 / PR #118 — Semantic Fact Repository：REUSE + EXTEND + REVALIDATE；**ENGINEERING ACCEPTED / INTEGRATED**（技术阻塞已清除；集成载体 PR #94 → PR #110 → PR #118；前两者均已 superseded 关闭，PR #118 已合并到当前治理分支，merge `8e630c5`）
- #100 — Goal Guard / Admission / Drift / Blocking：**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #101 — Requirement Realization：**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #93 — Responsibility / Resource Attribution：REUSE + EXTEND；**HOLD — PRODUCT IMPLEMENTATION NOT STARTED**
- #88 — Native Agent Loop：REUSE + EXTEND；BLOCKED
- #89 — Provider Router + Runtime Binding：REUSE + EXTEND；BLOCKED
- #90 — MCP 2026-07-28 interop：REUSE + EXTEND；BLOCKED
- #91 — Desktop ↔ Runtime + Resource Governor：REUSE + EXTEND；BLOCKED
- #92 — Qt OSS LGPLv3 / Supply Chain：Human 2026-10-09 禁止 Qt Commercial；Qt GRPC GPL-only 禁用，OSS compliance/relink/source/packaging Evidence 与 #91 并行。
- #96 — Continuous Execution Dogfood：ACTIVE，产品化到 Goal Guard / Allowed Work Set / validation transport boundary

### Historical Validation Boundary

默认 Machine Validation 必须以**本地构建 + 本地测试**完成。GitHub Actions / GitLab CI / runner / workflow 不是默认依赖，也不得因其不可用冻结主线。

只有 Human 明确提出使用 workflow 流水线时，才先沟通并设计 pipeline jobs、环境、Evidence 与 Gate，再把 workflow 绑定为授权验证路径。

当前因此：

- #87 的真实本地 Go 1.27.x 验证已完成并取得 Engineering Acceptance，且已集成（`ENGINEERING ACCEPTED / INTEGRATED`，PR #118 / merge `8e630c5`）；
- 集成 PR #118 已合并到当前治理分支；集成完成与 #100 / #93 / #101 的 HOLD 相互独立，不构成对它们的准入或执行授权；
- 禁止把静态 Review 冒充真实 Execution Evidence；
- 禁止继续无界扩展 #87 schema；
- workflow 状态不参与当前 Engineering Acceptance。

阶段语义区分（Issue #107，必须保持）：

`technical blocker cleared != work admitted != execution authorized`

#87 通过不自动准入或授权 #100 / #93 / #101；解除 HOLD 需要独立的阶段授权。

## 完成规则

- 代码提交 != 完成；
- Result != Engineering Acceptance；
- Local machine PASS != Engineering Acceptance；
- 每个技术验证必须有可复现命令、测试结果、原始 Evidence 和 Owner Review；
- hard blocker FAIL 必须返回 Technology REWORK；
- 不允许修改 Product / Architecture 语义掩盖技术失败；
- blocker 必须收缩 Allowed Work Set，而不是默认全停或被绕过；
- Evidence Requirement 与 Execution Transport Binding 必须分离。

## 产品化节奏

单机主链稳定后尽快形成 MVS-01：

`Workspace → Product → Goal Contract → Allowed Work → Owner/Executor → 模型/工具/IDE → Build/Test → Evidence → Engineering Acceptance → Human Product Acceptance`

MVS 必须让 Human 看见当前 Goal、blocker、Allowed Work、drift/replan 和真正需要 Human Authority 的事项，而不是让 Human 充当负责人/执行者之间的继续按钮。
