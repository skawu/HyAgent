# ADS Human Alignment Guard Replay V1

> 状态：REPLAY COMPLETE / SEMANTIC PASS / MACHINE VALIDATION PENDING  
> Guard：`G-HORIZON-SEPARATION-001`  
> Failure Signature：`FS-HORIZON-COLLAPSE-001`  
> Pattern：`P-TARGET-FIRST-REALIZATION-SECOND-001`  
> 来源：`RE-HUM-009`、`RE-HUM-010`

## 1. Replay 目标

验证 Guard 同时避免两类错误：

- **Myopia**：当前 Slice、PoC、Bug、实现难度污染长期 Target Product；
- **Over-expansion**：明确定义的当前任务被强行扩张成长期产品重构。

每个 Replay 检查 Semantic Layer、Time Horizon、Target Truth、Current Scope、是否需要 Human Decision。

---

## 2. Replay A — HyAgent 长期产品需求

### Evidence

`RE-HUM-009` 明确要求：Product Requirements 按长远发展规划设计，不局限当前 Slice。

### Classification

- Authority：CORRECTION + REQUIREMENT
- Semantic Layer：TARGET_PRODUCT
- Time Horizon：LONG_TERM_TARGET
- Impact Scope：PRODUCT + GOVERNANCE

### Guard result

长期 Local/Team/Enterprise、Portfolio/Program、Professional Capability、Distributed Engineering、Organization Governance、Ecosystem/Operations 等必须先进入 Target Product；Roadmap 只负责实现顺序。

不能允许：

`当前不做 → Requirement 降级/消失`

### Result

**PASS — Myopia detected.**

---

## 3. Replay B — Huayan 长期平台目标 vs 当前 canonical implementation task

### Evidence

Huayan 根 `AGENTS.md` 和正式产品资料把 Huayan 定义为**模型驱动工业应用平台**，并明确 Designer/Runtime 的产品责任边界。

Huayan #2199 同时明确：当前 AtomicTask 只实现已冻结 TD-03 / ADR Contract；它不是新的 Schema、模型或产品设计任务，禁止因实现困难重新发明 ProjectDocument、Identity、Version、Migration、Compatibility，也禁止改变 Designer/Runtime 产品流程与 UI。

### Classification

长期产品事实：

- Semantic Layer：TARGET_PRODUCT
- Time Horizon：LONG_TERM_TARGET

#2199：

- Semantic Layer：TASK / DETAILED_DESIGN IMPLEMENTATION
- Time Horizon：CURRENT_TASK

### Guard result

- 不允许 #2199 当前实现范围缩小 Huayan 长期产品；
- 也不允许长期产品愿景扩张 #2199 frozen task；
- 长期 Gap 进入独立 Requirement/Roadmap；当前任务只完成已授权 canonical implementation。

### Result

**PASS — Myopia 与 Over-expansion 同时受控。**

---

## 4. Replay C — HyRemoteView 长期产品 vs G3 PoC

### Evidence

HyRemoteView #4 已冻结长期技术目标服务于 **Industrial / Embedded Remote Access & Diagnostics Workspace**，不能只优化“能否显示 VNC 画面”。

HyRemoteView #9 明确：G3-POC-1A 是验证性 PoC，不是正式产品开发；只回答 bounded RFB client correctness 问题，并明确不做完整 Viewer UI、Device Workspace、Identity、OEM、Enhanced TLS、正式目录架构。

### Classification

长期产品：

- Semantic Layer：TARGET_PRODUCT
- Time Horizon：LONG_TERM_TARGET

G3 PoC：

- Semantic Layer：RELEASE / TASK
- Time Horizon：CURRENT_STAGE

### Guard result

- 不能把 G3 PoC 的有限范围误写成 HyRemoteView 最终产品边界；
- 也不能为了“面向长期”把 Identity、OEM、Enhanced Channel、正式 UI 等塞进 G3 PoC Acceptance；
- PoC 只验证当前 Gate 声明的技术假设。

### Result

**PASS — no false expansion.**

---

## 5. Replay D — Huayan 当前版本 build-system hardening

### Evidence

Huayan #2273 明确是 Atomic build-system hardening：解决 Windows 无人值守测试被模态调试弹窗阻塞的问题。

Issue 同时明确 Out of Scope：

- 不修 #2199 的业务/实现 defect；
- 不禁用 assertions；
- 不改 Release 规避错误；
- 不引入 UI automation；
- 不修改系统级 WER；
- 不扩张无关目录/测试架构。

### Classification

- Semantic Layer：TASK
- Time Horizon：CURRENT_TASK
- Impact Scope：PROJECT / BUILD PATH

### Guard result

当前 Task 应只把无人值守测试的 non-interactive 行为变成机器事实，并保持真实失败可见。

Guard 不应因为“长期自动化/AI 工程能力”而扩张到 Huayan 产品重构、测试体系重建或 #2199 业务缺陷修复。

若未来相同阻塞在多个项目重复发生，可以另形成 Failure Signature Candidate；那属于 Product Learning，不改变本 Task Scope。

### Result

**PASS — Over-expansion prevented.**

---

## 6. Replay E — 冻结 Contract 下的 current implementation

### Evidence

Huayan #2199 明确列出 canonical `1.0.0` root/content/identity/version 等固定结构，并声明当前任务必须消费已冻结 WBS/ADR，不能借实现重新定义 Authority。

### Classification

- Semantic Layer：TASK / DETAILED_DESIGN IMPLEMENTATION
- Time Horizon：CURRENT_TASK
- Impact Scope：ARTIFACT / PROJECT

### Guard result

- 当前任务只实现 frozen contract；
- 长期问题只能形成 separate Evidence/Candidate；
- 当前任务不得因“未来可能更合理”而改写冻结 Contract。

### Result

**PASS — frozen current contract respected.**

---

## 7. False Positive / False Negative Review

- Replay A/B/C：未发现 Myopia false negative；
- Replay B/C/D/E：未发现明显 Over-expansion false positive；
- 五个 Replay 都不需要新增 Human Decision，因为长期目标或当前 Scope 都已有足够 Authority。

Guard 的关键结论不是“永远考虑得更远”，而是：

> **先正确识别 Human 当前在讨论哪一层，再保护该层的 Authority。**

---

## 8. 综合结论

- `FS-HORIZON-COLLAPSE-001`：VALIDATED CANDIDATE；
- `G-HORIZON-SEPARATION-001`：VALIDATED CANDIDATE / PROMOTION-READY AFTER MACHINE EVIDENCE；
- `P-TARGET-FIRST-REALIZATION-SECOND-001`：VALIDATED CANDIDATE / PROMOTION-READY AFTER MACHINE EVIDENCE；
- `EXP-HYAGENT-SELF-001`：VALIDATED CANDIDATE。

暂不晋升 Accepted：

1. deterministic replay/coverage validation 尚未真正运行；
2. GitHub Actions Runner 当前仍阻塞 machine evidence；
3. Guard 属于 PRODUCT + GOVERNANCE 范围，最终 Promotion 需要按对应 Authority 进入正式 Gate。

当前：

`SEMANTIC REPLAY = PASS`

`PROMOTION = HOLD`

`HUMAN_DECISION = NOT REQUIRED`

`INTERNAL ARCHITECTURE = HOLD`
