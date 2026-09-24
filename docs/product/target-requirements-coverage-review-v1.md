# HyAgent Target Product Requirements Coverage Review V1

> 状态：**SUPPORTING REQUIREMENTS REVIEW / REWORK INPUT**  
> Canonical Requirement：`hyagent-product-requirements-v2.md`  
> Canonical Product Design：`hyagent-product-design-v3.md`  
> Current Registry Count：130  
> Authority：**NONE — 稳定结论必须回收 canonical PRD / Product Design**  
> Internal Architecture：HOLD

---

# 1. Review 目的

Role Journey Review 已验证“不同角色每天怎样使用 HyAgent”。本 Review 再向上一层检查：

> **当前 130 条长期 Target Requirement 是否覆盖了 HyAgent 从安装/首次打开，到多 Goal、多 Project、Team/Enterprise、异常恢复、Delivery/Acceptance、Capability/Learning 的完整长期用户责任；是否仍有重要用户 Job 只存在 Product Design 文字中、没有 Requirement Authority；是否存在重复或实现驱动语义。**

Review 不检查当前 Slice 能否实现，也不依赖 Runner / validator。

---

# 2. Coverage Dimensions

| Coverage Dimension | Current Coverage | Result |
|---|---|---|
| 产品使命 / Goal responsibility | PR-G-* | PASS |
| 用户 / 责任角色 | PR-U-* + PR-ROLE-* | PASS |
| Desktop-first / Chat 边界 | PR-FORM-* + PR-UX-* | PASS WITH GAP |
| Project / First-use / Onboarding | PR-PROJ-* + PR-PI-* | PASS WITH GAP |
| Goal lifecycle / Goal Type | PR-GOAL-* | PASS WITH GAP |
| Requirement / Design / Decision | PR-REQ-* / PR-DES-* / PR-DEC-* | PASS WITH DETAIL GAP |
| Human / Owner / Executor | PR-ROLE-* / PR-ENG-* | PASS |
| Engineering / Human Takeover | PR-ENG-* | PASS |
| Validation / Evidence / Review | PR-VER-* | PASS |
| Delivery / Acceptance | PR-DEL-* | PASS |
| Context / Project Intelligence | PR-PI-* | PASS |
| Capability / Experience / Learning | PR-CAP-* / PR-LEARN-* | PASS WITH DETAIL GAP |
| Local / Team / Enterprise | PR-LTE-* / PR-PORT-* | PASS WITH DETAIL GAP |
| Security / Policy / Fact Ownership | PR-SEC-* | PASS |
| Provider / Model / Tool ecosystem | PR-ECO-* | PASS |
| Reliability / Offline / Recovery | PR-NFR-* / PR-OPS-* | PASS |
| Portfolio / Multi-project / Program | PR-PROJ-004 / PR-GOAL-005/006 | PASS WITH GAP |
| Product ownership / migration / upgrade | PR-PORT-* / PR-OPS-002/003 | PASS |
| Product Learning / Human alignment | PR-LEARN-* / PR-ALIGN-* | PASS |

Review 结果不是要求每个维度增加 Requirement，而是区分：

- **GAP-NEW**：当前没有稳定 Requirement Authority；
- **GAP-DEEPEN**：已有 Requirement ID，但 Target Acceptance 过弱；
- **COVERED**：不新增、不扩张。

---

# 3. GAP-NEW-001 — Desktop First-run / Environment Readiness

## 3.1 发现

用户交接要求 Journey 从：

`安装 / 首次打开 → Project Onboarding → ...`

开始。

当前长期 Requirement 已覆盖：

- Desktop-first；
- Local 是完整产品；
- Project Onboarding；
- Project Fact auto-discovery；
- Provider / Model optional；
- Security / Egress；
- Background / Recovery。

但缺少一个明确长期 Requirement 回答：

> **用户第一次安装并打开 HyAgent Desktop 时，怎样以最低负担进入一个可工作的本地工程环境，并理解哪些能力已经 ready、哪些 optional、哪些需要授权/连接？**

Project Onboarding 从“开始建/导入 Project”起步，但 First-run 发生在此之前。

## 3.2 为什么不能只靠实现细节

如果没有长期 Requirement，未来实现很容易演变成：

- 强制先登录中央服务；
- 强制先配置所有 Provider / Model；
- 大型 setup wizard；
- Local 只有“离线降级模式”；
- 用户不知道 Background Runtime / local permissions / data boundary 是否 ready。

这会直接破坏 `Desktop-first` 和 `Local is complete product`。

## 3.3 Requirement Candidate

`PR-FORM-006 — Desktop First-run / Environment Readiness`

建议：`CANDIDATE / CORE / FOUNDATIONAL / RE-HUM-003 + RE-HUM-009 + RE-HUM-011`

Target Acceptance：

- 安装后可直接进入 Local product path，不要求中央 HyAgent Server；
- 第一次打开只处理真正必要的 OS permission / local runtime / security boundary；
- Provider / Model / Team sign-in 可按 Goal 需要后置连接；
- 用户可看到 Local engineering readiness：source access、terminal/toolchain hints、background capability、credential/data boundary；
- 缺 optional capability 不阻止用户创建/导入一个本地 Project；
- 首次使用完成标准是“可以开始真实 Project/Goal”，不是“所有 integration 已配置”。

**Verdict：NEW REQUIREMENT REQUIRED**

---

# 4. GAP-NEW-002 — Goal Priority / Commitment / Focus

## 4.1 发现

当前 Goal Requirement 已覆盖：

- Goal identity / continuity；
- Goal Type；
- Program composition；
- Dependency；
- Human-legible operating view；
- Goal Type-aware projection。

但产品/项目负责人和 Owner 在多个 Goal 并存时仍缺少长期 Requirement：

> **哪些 Goal 当前最重要、哪些已承诺、哪些暂停/延期、Owner 应如何根据 Human 产品优先级组织 Work，而不要求 Human 变 Task dispatcher？**

`Program / Dependency` 解决结构，不解决优先级和 commitment。

## 4.2 用户价值

没有该能力：

- Home 只能告诉用户“哪些 Goal 有状态”，不能回答“当前真正应该推进什么”；
- Owner 在资源/Executor 冲突时缺少合法排序依据；
- Human 容易回到手工任务优先级调度；
- 任务 priority 可能反过来污染 Goal product priority。

## 4.3 Requirement Candidate

`PR-GOAL-009 — Human-visible Goal Priority / Commitment / Focus`

建议：`CANDIDATE / CORE / PLATFORM / RE-OWN-001 + RE-HUM-011`

Target Acceptance：

- Human 可表达 Goal/Program 相对优先级、commitment、target milestone/time window、pause/defer/focus；
- Owner 用 Goal-level product priority 组织 Work / Executor / Background effort，而不是要求 Human 排 Task；
- Goal priority change 不自动改变 Goal Scope / Design / Acceptance；
- Work/Task priority 默认由 Goal priority、dependency、risk、validation obligation 推导，并可解释；
- 多 Goal 竞争同一 constrained resource 时，Owner 可以说明 sequencing rationale；
- Human 只在产品 priority 本身存在冲突时做 Authority decision。

**Verdict：NEW REQUIREMENT REQUIRED**

---

# 5. GAP-DEEPEN-001 — Decision Lifecycle / Validity / Supersession

当前 `PR-DEC-002` 已要求 Decision 可追溯并传播影响；Product Design 还写有 expiration / revisit / supersession。

Coverage Gap：长期 Requirement 没有把后者明确写入 Target Acceptance。

建议**不新增 ID**，扩展 `PR-DEC-002`：

- Decision 有 status / effective scope / validity；
- Preconditions 改变时可 revisit；
- 新 Decision 可 supersede 旧 Decision；
- superseded Decision 不继续驱动新 Work；
- 历史 Evidence / Authority / rationale 保留；
- downstream Design/Acceptance 重新 reconciliation。

**Verdict：DEEPEN EXISTING REQUIREMENT**

---

# 6. GAP-DEEPEN-002 — Shared Fact Sync / Conflict Reconciliation

当前：

- `PR-COLLAB-001`：多人共享正式 facts；
- `PR-NFR-005`：Offline / intermittent network 后 controlled sync；
- `PR-SEC-007`：Fact visibility / ownership；
- `PR-LTE-003`：Team shared facts。

但没有明确：

> 两个合法环境离线/并发修改同一 Goal/Design/Decision fact 时，不能 silent last-write-wins。

建议**不新增 ID**，深化 `PR-COLLAB-001` 与 `PR-NFR-005`：

- shared fact 同步保留 provenance / version / authority；
- 可自动合并的非冲突变化可合并；
- semantic conflict 必须显式 reconciliation；
- 不允许静默覆盖 Accepted Design / Decision / Acceptance；
- conflict 只在缺 Authority/semantic knowledge 时升级 Human；
- Local-only/private fact 不因 sync 被隐式提升 visibility。

**Verdict：DEEPEN EXISTING REQUIREMENTS**

---

# 7. GAP-DEEPEN-003 — Capability 必须进入真实 Goal

当前 `PR-CAP-001 Domain × Scenario × Project × Work` 定义正确方向，但 Target Acceptance 过弱。

用户此前明确要求 Capability 不能成为独立商城/知识库；它必须进入日常 Goal。

建议深化 `PR-CAP-001`：

- Owner 根据 Domain / Scenario / Project / Work 自动或半自动选择适用 Capability；
- 普通 Goal 用户能理解“当前应用了什么、为什么适用、版本/来源是什么”；
- Capability 不适用/冲突时不阻塞所有 Goal；
- Capability Maintainer 管理版本/Promotion，普通用户不承担治理；
- Capability update 不能静默改变一个正在执行 Goal 的 Accepted Design/Validation contract。

**Verdict：DEEPEN EXISTING REQUIREMENT**

---

# 8. GAP-DEEPEN-004 — Responsibility-aware Projection

当前 `PR-UX-006` 写“产品负责人、架构负责人、工程师、管理员看到不同默认信息深度”。Role Journey Review 已证明静态账号 Persona 不足。

建议深化 `PR-UX-006`：

- projection 由 `Project × Goal × Responsibility × Authority × current context` 决定；
- 同一 Human 在不同 Goal/Work 可以是不同角色；
- role switch 不复制 Goal / Design / Evidence；
- Product Owner / Architect / Engineer / Reviewer / Maintainer / Admin 只是常见 responsibility bundle；
- Human 可以按需 drill-down，但默认注意力仍受 Authority / Responsibility 保护。

**Verdict：DEEPEN EXISTING REQUIREMENT**

---

# 9. Covered — 不新增 Requirement 的领域

## 9.1 Search / Command / Deep Link

`PR-FORM-003 + PR-UX-007` 足以覆盖长期专业导航/命令能力。当前没有证据需要单独 Requirement ID。

## 9.2 Multi-window / Multi-monitor

`PR-FORM-003 + PR-UX-004/005/006` 已覆盖；Product Design 已把它落实到角色 Working Set。

## 9.3 Background / Recovery

`PR-FORM-004 + PR-NFR-001..006 + PR-UX-010` 已区分：

- UI workspace recovery；
- runtime/work continuity；
- partial degradation；
- Human cognitive resume。

不新增。

## 9.4 Review / Approval / Audit

`PR-U-006 + PR-VER-006 + PR-SEC-005 + PR-DEC-*` 已覆盖 Authority-aware package 和 audit provenance。

## 9.5 Delivery / Release / Human Acceptance

`PR-DEL-* + Goal Type-aware projection` 已覆盖 Delivery / deploy / acceptance 分离及 Human Reject 返回正确层级。

## 9.6 Backup / Restore / Migration / Compatibility

`PR-PROJ-006 + PR-OPS-002/003 + PR-PORT-*` 已覆盖。

## 9.7 External API / Plugin / Tool ecosystem

`PR-ECO-004..006` 已保护长期扩展边界，当前不需要扩大到具体 SDK 技术设计。

---

# 10. Role Coverage Replay

## 产品 / 项目负责人

新增 `Goal Priority / Commitment / Focus` 后，日常路径才能完整回答：

- 什么需要我；
- 什么最重要；
- 哪个 Goal 应继续/暂停；
- 当前产品结果做到哪里；
- 是否需要我的 Decision / Acceptance。

## 技术 / 架构负责人

Decision lifecycle deepen 后，可以判断当前 Design 依赖的 Decision 是否仍有效，而不是只看历史结论。

## 一线工程师

First-run readiness + Takeover Work Package 让“首次使用”和“接管真实工程现场”都不要求先学习 HyAgent 内部模型。

## Capability Maintainer

Capability-in-Goal deepen 保证其维护的能力最终回到真实 Goal 使用，而不是独立资产库自循环。

## Reviewer / Approver

Decision validity / supersession 与 Authority-aware Review Package 可以保持历史审计和当前有效结论分离。

## Team / Admin

Shared Fact conflict reconciliation + visibility/ownership 使 Offline/Hybrid/Team 不依赖 silent centralized last-write-wins。

---

# 11. Local / Team / Enterprise Replay

## Local

First-run 必须允许无中央 Server 进入完整 Local 产品；Provider/Team sign-in optional。

## Team

Goal Priority 可用于共享项目/Program，但不能把 Human 变 Task scheduler；shared fact conflict 需要可解释 reconciliation。

## Enterprise

Organization policy / authority 可以影响 Goal priority、sync、review，但不改变 core Goal/Design/Evidence/Acceptance semantics。

---

# 12. Myopia / Over-expansion Check

本轮 2 个 new candidate 都来自长期用户 Journey：

- First-run 是 Desktop 产品入口责任；
- Goal Priority 是多 Goal Owner responsibility。

它们不由当前代码/Runner/Provider 推导。

4 个 deepen 项均复用已有 Requirement ID，不因为 Coverage Review 重复造对象。

没有要求当前 Slice 一次实现 Team sync / Enterprise policy / complete capability governance。

**Result：PASS**

---

# 13. Coverage Review Result

`TARGET REQUIREMENTS COVERAGE REVIEW = REWORK`

原因不是当前 130 条长期模型错误，而是发现：

### 2 个缺失的稳定长期 Requirement

1. `PR-FORM-006` — Desktop First-run / Environment Readiness；
2. `PR-GOAL-009` — Human-visible Goal Priority / Commitment / Focus。

### 4 个已有 Requirement 需要加深 Target Acceptance

1. `PR-DEC-002` — Decision validity / revisit / supersession；
2. `PR-COLLAB-001 + PR-NFR-005` — shared fact sync/conflict reconciliation；
3. `PR-CAP-001` — capability applied in real Goal；
4. `PR-UX-006` — responsibility-aware / authority-aware projection。

当前没有 Human Product Decision。

Owner 下一责任：

`Coverage Gap → canonical PRD update → Product Design reconciliation → Registry 130→132 → Traceability → Semantic Review`

Internal Architecture 继续 HOLD。