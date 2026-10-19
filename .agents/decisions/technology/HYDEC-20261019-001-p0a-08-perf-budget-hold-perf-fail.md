# HYDEC-20261019-001 — P0A-08 性能预算维持硬指标，判定 PERF FAIL 并转 REWORK

- Decision ID: `HYDEC-20261019-001`
- Date: 2026-10-19
- Authority: Human `HRE-20261019-001`
- Status: ACCEPTED / BINDING
- Builds on: `HYDEC-20261010-002`（V1 Workbench 客户端技术与性能门），`HRE-20261010-002`
- Scope: #91 P0A-08 / TP-02 / TP-24；PR #137（Go Runtime）；PR #142（Vue 3 + Wails v2 Workbench）

## Decision

1. **性能预算不拆分、不上调**：保持 `combined memory <=512 MB` 与 `HyAgent Core CPU <1 % mean over 5 minutes`（4C/8GB 参考机，WebView2 子进程计入）。
2. **P0A-08 判 `PERF FAIL`**：当前实现实测 **583.6 MB / 2.19 % 单核**（5 分钟均值），两项均未达标。
3. **#91 不进入 Engineering Acceptance**；`PERF FAIL` 结论按 WBS/验收语义转为 **REWORK / 重新技术选型候选**。
4. **PR #137 / #142 不得以「已验收」名义合并**；其功能与安全证据仍然有效，可作为返工或重选型的输入，但不能覆盖性能门。

## Required follow-up

- 返工路径必须先给出可复现的性能剖析证据（进程树、WebView2 子进程、共享内存口径、CPU 采样窗口），再决定是真实降低占用，还是提交技术选型变更。
- 任何技术栈替换（例如移出嵌入式浏览器壳）都是**新的 Human Technology Decision**，必须附外部生态、许可、迁移成本与可行性证据；本地 Owner 不得自行宣布。
- `#92` 许可、8 小时内存稳定性、4C/8GB 机型、WebView2 缺失安装分支仍为独立开放门；`PERF FAIL` 不豁免它们。

## Consequences for current-state documents

- `docs/implementation/README.md`、`docs/implementation/p0a-08-desktop-runtime-resource-governor-contract-v1.md`、`.agents/README.md` 必须把 P0A-08 表述为 `PERF FAIL / REWORK REQUIRED`，不得继续表述为「R3 机器验证通过、待验收」。
- 历史测量与既有工程修复记录保持原样，作为返工基线，不回写为通过。
