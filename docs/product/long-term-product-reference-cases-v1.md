# HyAgent 长期产品 Reference Case Validation V1

> 状态：**REWORK VALIDATION**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`  
> 目标：验证长期产品模型是否只适合眼前 Local/Slice 0，还是能够自然覆盖未来个人、团队、企业、专业能力复用和分布式工程场景。

---

## Case 1：个人开发者 / Local / 长期复杂 Goal

### 场景

一名高级工程师在本机使用 HyAgent Desktop 开发一个长期维护的 C++/Qt 工业软件。源码不能默认上传云端，项目包含多个 Repository、本地 Build/Test、设备联调和外部 Git Provider。

Human 提出一个复杂 Feature。执行过程中发生：

- Desktop 关闭；
- Agent Model 切换；
- Build fail；
- Device 暂时离线；
- Human 两天后补充新的兼容要求。

### 产品行为

- Project 长期保留，不等于一次 Chat；
- Goal 持续存在；
- Human correction 进入 Requirement Evidence；
- Current Design 做 Impact Reconciliation；
- 普通 Build fail 进入 Owner REWORK；
- Device 离线只阻塞依赖 Device 的 Validation；
- 源码仍可留在本机；
- Desktop 重开恢复 Project / Goal / Design / Background work；
- 最终 Delivery 回到真实可运行产品。

### 验证结论

**PASS**。

Target Product Model 没有要求中央服务才能成立；Local 仍是长期正式产品形态。

---

## Case 2：专业研发团队 / 多人 / 多 Goal

### 场景

一个 12 人研发团队维护同一工业产品：产品负责人、架构负责人、Qt 工程师、嵌入式工程师、测试工程师分别使用自己的 HyAgent Desktop。

一个 Program 同时包含：

- Desktop Feature；
- embedded firmware change；
- protocol compatibility；
- release preparation。

不同工程师源码和设备在各自本地环境，团队需要共享 Design、Decision、Review、Delivery。

### 产品行为

- Program 聚合多个 Goal，但不替代各 Goal responsibility；
- Team 共享 Project/Goal/Design/Decision/Review/Delivery facts；
- 工程资产不要求全部上传共享 Server；
- Owner 可以把 bounded Work 分配给不同 Human/Agent/CI/Device Executor；
- 共享 Decision 更新受影响 Goal；
- Human 不需要在不同 Agent/工程师之间复制结果；
- 最终 Program 可查看整体 release readiness，同时每个 Goal 保持独立 Evidence/Acceptance。

### 验证结论

**PASS WITH PRODUCT DETAIL GAP**。

发现一个长期产品细节需要进入后续设计：

> Team Collaboration 需要明确 `Shared Fact / Local Fact / Private Fact` 的用户态可见性模型，而不能只写“Team 共享事实”。

该问题属于 Product Detail Candidate，不阻塞 Target Product Model。

---

## Case 3：Enterprise / 多项目 / 权限与审计

### 场景

大型企业有多个研发部门和几十个 Project。一些项目允许外部大模型，一些项目源码禁止外发；生产部署需要审批；组织希望复用统一的 C++/Qt、Embedded Linux、安全和发布能力。

### 产品行为

- Organization / Portfolio 能管理 Project 和共享 Capability；
- Organization Policy 可以对 Project 收紧数据/执行边界；
- Project 保持自己的 local facts 和 security profile；
- private model / external model 可按项目策略选择；
- production deployment 需要对应 Authority / Approval；
- audit 可以解释关键 mutation / review / acceptance；
- Enterprise shared service 增加 identity/policy/audit/remote execution，但 Desktop/Project/Goal 心智不变；
- Organization Capability Package 可以版本化并由 Project 选择兼容版本。

### 验证结论

**PASS WITH PRODUCT DETAIL GAP**。

需要后续细化：

- Organization / Department / Project 层级是否固定还是可配置；
- Policy conflict 的 Human-facing 解释；
- compliance extension 的产品入口。

这些不改变长期产品方向。

---

## Case 4：Professional Capability 跨项目增长

### 场景

组织在 Huayan 中解决了一个 QML 性能问题，在 HyRemoteView 中又遇到相似问题。第一次经验包含失败尝试、最终修复、验证方式和适用 Qt 版本。

### 产品行为

- 第一次 Goal 完成后形成 Candidate Failure Signature / Validation Recipe / Experience；
- Candidate 不自动进入所有项目；
- 经过第二次 replay/validation 后可以 Promotion；
- Capability 记录 Domain/Scenario、version、applicability、source/evidence；
- Project Intelligence 判断当前 Qt version / architecture 是否匹配；
- Executor 只获得本次 Work 的最小充分能力包；
- 组织可以维护 private capability；
- 后续允许 package/distribution，但不影响 Governance Core semantic。

### 验证结论

**PASS**。

说明 `Professional Capability` 不应只是未来 P1 附加项，而是 HyAgent 长期产品平台化的战略组成。

---

## Case 5：Remote / Distributed Engineering

### 场景

用户在 Windows Desktop 上设计 Goal，但真实 Build 只能在 Linux ARM64 Builder 上完成，设备测试在实验室网络中的 RK3588/MCU 上执行，Production Deployment 在另一个受控环境。

### 产品行为

- 用户仍在 Desktop 中围绕同一个 Goal 工作；
- Engineering Work 可以选择 Local/Remote Executor；
- Build/Device/Deploy 是不同 Execution Target；
- 每个 Target 有自己的 Authority / Policy / Evidence；
- Remote executor 断线不会让 Goal identity 消失；
- build result、device observation、deploy readback 回到同一 Review；
- destructive operation 可以要求更高 Authority；
- Human 不负责在三个环境之间手动搬日志和状态。

### 验证结论

**PASS**。

说明 Target Product 必须从一开始容纳 distributed execution，即使 Slice 0 只实现 local execution。

---

## Case 6：Provider / Model 替换

### 场景

项目最初使用 GitHub + Model A，后续切换到 GitLab + Model B；部分企业环境要求完全本地模型。

### 产品行为

- Goal / Design / Decision / Evidence metadata identity 不因 Provider 变化重建；
- Provider object 通过 Binding 关联；
- Model 不拥有 Owner Authority；
- local-only project 可以不调用 external model；
- Provider outage 只阻塞依赖 fresh provider fact 的工作；
- Project migration 保留核心产品事实。

### 验证结论

**PASS**。

---

## Case 7：HyAgent 自身长期演进

### 场景

HyAgent 自己从单机版演进到 Team/Enterprise。开发过程中出现多轮 Requirement Correction、新架构、旧 Skill 失效、Product Design supersede。

### 产品行为

- Requirement Evidence → Target Requirement → Product Design → Roadmap 明确分层；
- 当前 Release Scope 不能反向删除长期 Requirement；
-旧 Design / Requirement 显式 superseded；
- long-term Capability/Experience 自身也受 lifecycle；
- HyAgent dogfooding 能证明其产品治理不是只服务外部项目。

### 验证结论

**PASS**。

当前这次 `RE-HUM-009` 就是该 Case 的真实 Evidence：Human Correction 已推翻旧 Gate，并触发整体 Impact Reconciliation，而不是在 V1 末尾加一句说明。

---

# 8. 综合结果

本轮 Reference Case 没有发现需要推翻以下长期产品方向的 P0 问题：

- Desktop-first；
- Project / Goal；
- Owner-led；
- Design before execution；
- Evidence-based Review；
- Human Decision 稀缺；
- Delivery / Acceptance；
- Local 正式产品形态；
- Team/Enterprise 语义连续；
- Professional Capability 平台化；
- Remote/distributed execution 可演进；
- Provider/Model-neutral；
- Product facts 可迁移与恢复。

发现的 Product Detail Gaps：

1. Team `Shared / Local / Private Fact` 可见性；
2. Organization hierarchy / policy explanation；
3. Compliance extension 产品入口。

三项均属于后续 Product Detail Candidate，不构成当前 Target Product Model 的 HUMAN_DECISION。

顶层仍保持 `REWORK`，因为 machine registry/traceability/deterministic validation 仍需按新 V2/V3 重建。
