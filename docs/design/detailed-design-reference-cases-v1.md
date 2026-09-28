# Detailed Design V1 Reference Cases

> 状态：PRE-DETAILED-DESIGN-GATE VALIDATION
> 上游：Accepted Architecture V2

---

## RC-D1 — 0→1 产品从想法到 Product Baseline

**输入：** Human 只有模糊想法。

链路：

`Human Expression → Raw Requirement Evidence → Requirements Analysis → Product Prototype → Current Requirement / Capability → Human view/correction → Current Product Baseline → Goal`

验证：

- 原始 Human 表达保留；
- Analysis 与 Raw Evidence 分离；
- Product Baseline 可形成但不要求需求全部结束；
- Product Capability 成为 Human-facing 语义中枢；
- 无 Git repo 也能成立 Workspace / Product。

结论：PASS。

---

## RC-D2 — 已有产品 Bug：实现现状与 Human 意图不一致

**场景：** 现有摄像头管理产品运行 1–2 天后设备离线，当前代码表现与用户期望“长期稳定在线”不一致。

链路：

`Observed runtime evidence + existing code inference → Existing Product Reconstruction → Current Requirement → Bug Goal → Outcome → Work / Execution → runtime evidence → Engineering Acceptance → Delivery → Human Acceptance`

验证：

- code behavior 只作为 Evidence，不自动成为 Requirement；
- Bug Goal 表达“恢复预期产品行为”，不是“修改某文件”；
- Outcome 可要求长时间稳定性 Evidence；
- 2 小时测试不会自动升级为 Goal 完成；
- Human 看到产品结果和限制，而不是仅看 PR。

结论：PASS。

---

## RC-D3 — 重构不得改变产品行为

**场景：** Human 要求内部重构但产品行为保持不变。

链路：

`Goal Product Delta = no product behavior change → preserved invariants → Work → execution → validation of engineering target + regression evidence → Engineering Acceptance → Delivery`

验证：

- Product Constraint / Invariant 可显式绑定；
- 工程改善和产品行为保持是两个独立验证维度；
- Task 完成不能覆盖 regression failure。

结论：PASS。

---

## RC-D4 — Team 语义冲突但 Git 无文本冲突

**场景：** A 提议“所有项目离线可打开”，B 的工程方案要求“启动必须中心登录”；两人修改不同文件。

链路：

`Local facts → Semantic Change A/B → Product Capability impact → semantic conflict detection → Authority Resolution → Human Decision if required → Accepted Shared Truth`

验证：

- conflict 不依赖 Git 文本冲突；
- implementation plan 无法静默覆盖 Product Requirement；
- 谁最后同步不决定 Shared Truth；
- Conflict 可指出 affected Capability / scope / required Authority。

结论：PASS。

---

## RC-D5 — Team 离线协作后 Reconnect

**场景：** Desktop 离线一天，本地继续 Goal；期间 Team Shared Truth 已变化。

链路：

`last-known shared revision → local candidate semantic changes → reconnect → shared revision comparison → semantic reconciliation → accepted / conflict / rework`

验证：

- 本地工作不因 Team Server 离线停止；
- reconnect 不采用最后上传覆盖；
- local-only payload 可不上传；
- Shared semantic metadata 可重新对齐。

结论：PASS。

---

## RC-D6 — 未知开发范式形成 Capability

**场景：** HyAgent 官方尚未支持一种特殊工业控制软件开发流程。

链路：

`Capability gap → Experimental Capability → tool/environment discovery → real Goal execution → Evidence / Review → capability correction → scope acceptance → later reuse`

验证：

- 未知能力不是立即永久拒绝；
- Experimental 不伪装为 official supported；
- source / scope / validation status 分离；
- Capability 扩展不能绕过 Goal / ADS / Evidence / Acceptance。

结论：PASS。

---

## RC-D7 — Owner 模型失效后自动换模

**场景：** 当前 Owner model provider outage。

链路：

`model failure evidence → current Goal facts remain → Role Requirement + Model Qualification → fallback model → Context rebuild from canonical facts → Owner continues`

验证：

- Goal identity / Outcome / Work 不依赖旧模型 Context；
- supplier name 不等于 Owner role；
- 若无 qualified model，暴露真实 Capability Blocker；
- Human 不因为普通 provider retry 成为“继续”按钮。

结论：PASS。

---

## RC-D8 — 本地敏感源码 + 外部模型

**场景：** 企业规定源码不得发送公网，但允许外部模型处理脱敏需求文本。

链路：

`Policy → data classification → Context selection → allowed semantic context → local Tool / Executor handles source → Evidence metadata shared as allowed`

验证：

- Capability / Model / Tool 可以组合不同数据边界；
- 外部模型没有源码访问不等于 Goal 无法执行；
- Policy 不被 Experience 覆盖；
- local payload 与 shared semantic metadata 分离。

结论：PASS。

---

## RC-D9 — 未来 Remote Runner

**场景：** 企业后续增加无人值守硬件测试节点。

链路：

`Work Package → Authorized Action → Execution Node principal / capability → remote execution → Evidence → Owner Review → Goal`

验证：

- Runner 作为 Execution Node 接入，不改变 Team Server 职责；
- Runner 不拥有 Goal / Product Authority；
- credentials / side effects / Evidence 可受控；
- Desktop-first 产品心智不被破坏。

结论：PASS。

---

## RC-D10 — Human Reject 已 Engineering PASS 的结果

**场景：** 自动测试和 Owner Review 均通过，但 Human 认为最终产品行为不是自己想要的。

链路：

`Engineering Acceptance PASS → Delivery Ready → Human Reject → rejection evidence → requirement correction / affected outcome → Goal IN_DELIVERY → REWORK → new delivery`

验证：

- Machine / Engineering PASS 不覆盖 Human Product Acceptance；
- Reject 不删除旧 Evidence / Delivery；
- Human correction 先成为当前产品事实，不自动变成全局 Experience；
- Goal 不错误保持 COMPLETED。

结论：PASS。

---

## 总结

Detailed Design V1 的 10 个 Reference Case 全部能够用当前对象、状态和契约闭合，未发现需要反向修改 Accepted Product Baseline 或 Architecture V2 的冲突。
