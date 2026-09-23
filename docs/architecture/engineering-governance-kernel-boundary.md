# HyAgent Engineering Governance Kernel 边界

> 状态：Architecture Design V1 / P0 CANDIDATE  
> 说明：本文定义 ADS 在 HyAgent 目标架构中应该保留的稳定治理语义，不绑定 ADS 现有代码、Schema、Python 工具、GitHub 字段或 Worker 机制。

---

## 1. Kernel 为什么存在

HyAgent 中存在大量概率性能力：需求理解、设计、方案选择、调试、代码生成、诊断和 Review。

这些能力可以由不同模型、Human、Agent 或 Tool 承担，但系统仍需要一组不依赖“模型是否聪明”的确定性边界，回答：

- 当前是谁；
- 有什么 Authority；
- 这个动作是否允许；
- 作用范围是什么；
- 依赖哪些 current facts；
- 需要怎样验证；
- 需要怎样 Evidence；
- 什么结果可以进入 Review；
- 谁有权 Acceptance；
- completion 是否完整。

这就是 Engineering Governance Kernel。

---

## 2. Kernel 是“规则执行与完整性边界”，不是“大脑”

Kernel 不负责解决开放式工程问题。

它不会：

- 理解 Human 真正想要什么；
- 决定产品方案；
- 判断“这个 UI 更好看”；
- 选择最优技术栈；
- 自主创造 Goal；
- 自主定义 Human Acceptance；
- 代替 Domain Expert 进行复杂专业推理；
- 把模型 Confidence 当 Authority。

Kernel 负责的是：

> **当上层提出一个 Intent 时，系统能确定地判断当前谁能在什么边界内做什么，以及之后哪些 Observation / Evidence 足以支撑下一步状态变化。**

---

## 3. Kernel 的稳定能力

### 3.1 Principal / Responsibility Identity

能够解析：

- 发起者 identity；
- 当前 responsibility；
- Goal / Work assignment；
- external provider identity binding。

### 3.2 Authority Resolution

根据当前正式事实解析：

- 谁可以创建/修改 Design Candidate；
- 谁可以授权 mutation；
- 谁可以 Engineering Review；
- 谁可以 Human Product Acceptance；
- 谁可以执行 destructive device/deploy action。

### 3.3 Policy Resolution

至少能够组合：

`Organization → Project → Goal/Slice → Work/Action`

并保证：

- 下层不能静默放宽高层禁止项；
- 冲突可以被检测；
- current policy 可追溯。

### 3.4 Action Authorization

对 Action Intent 判断：

- ALLOW；
- DENY；
- REQUIRE_FACT_REFRESH；
- REQUIRE_HUMAN_DECISION；
- REQUIRE_ADDITIONAL_VALIDATION；
- REQUIRE_STRONGER_ISOLATION。

### 3.5 Lifecycle Integrity

保证对象不能发生非法转换。

例如：

- Candidate 不直接覆盖 Accepted；
- stale execution result 不覆盖 current result；
- Human Acceptance 不能由 Executor 写入；
- Delivery 不能引用未通过 Review 的结果作为“已完成”。

### 3.6 Evidence Requirement / Provenance Rule

Kernel 定义：

- 什么类型动作需要什么 Evidence；
- 哪些来源可作为 machine observation；
- 哪些 payload 可以外置；
- 哪些 Evidence 必须有 integrity/readback；
- agent self-report 的可信度边界。

Kernel 不负责解释所有 Evidence 的专业含义。

### 3.7 Acceptance Authorization

Kernel 确保：

- Review / Acceptance 的 actor 有 Authority；
- 输入引用 current Goal / Baseline；
- 必要 Validation/Evidence 已存在；
- Acceptance 类型正确；
- Acceptance 不越过 Human 保留决策。

### 3.8 Completion Integrity

Goal 完成前检查：

- current Design Baseline；
- Engineering Acceptance；
- Human Acceptance（适用时）；
- unresolved blocking Decisions；
- required Delivery；
- mandatory Evidence；
- required external readback。

“PR merged”或“Task 都完成”不能绕过 completion integrity。

### 3.9 Compatibility / Conformance

支持：

- contract version；
- provider binding version；
- Project Profile compatibility；
- Skill / Knowledge version compatibility；
- future schema/runtime conformance tests。

---

## 4. Kernel 不拥有全部 Canonical Facts

这是目标架构的重要边界。

Kernel 不需要成为一个“所有业务对象的数据库”。

不同事实可以由不同责任域拥有语义：

| Fact | 主要语义 owner | Kernel 的角色 |
| --- | --- | --- |
| Goal | HyAgent Product / Goal Stewardship | 校验 lifecycle / authority / completion |
| Requirement Evidence | Requirement & Design | 校验来源/敏感度/引用完整性（需要时） |
| Design Baseline | Requirement & Design | 校验 Accept/Supersede authority 与版本完整性 |
| Decision | Product / Goal Stewardship | 校验 Authority、scope、currentness |
| Work / Task | Goal Stewardship | 校验 admission、identity、authorization |
| Action / Execution | Engineering Execution | 校验 boundary、principal、result conformance |
| Evidence | Evidence & Delivery | 校验 provenance / mandatory requirements |
| Review | Goal Stewardship | 校验 reviewer authority 与 required inputs |
| Delivery | Evidence & Delivery | 校验引用 accepted facts，不负责内容编排质量 |
| Human Acceptance | Human Experience / Product | 校验 Human Authority 和 current Goal |
| Skill / Experience lifecycle | Professional Capability | 校验 promotion / deprecation governance |

因此 Kernel 更像**跨对象治理规则与授权边界**，而不是所有对象的 owner。

---

## 5. Kernel 与 Goal Stewardship 的关系

Goal Stewardship 负责“下一步应该做什么”；Kernel 负责“这一步是否合法并满足治理约束”。

例如：

Goal Stewardship：

> “根据新 Evidence，需要修改 Runtime 并执行回归测试。”

Kernel 检查：

- 当前 Design/Work 是否允许；
- 谁可以修改；
- Target 是否明确；
- source baseline 是否需要刷新；
- mutation isolation 是否足够；
- required validation/evidence 是什么。

Kernel 不替 Owner 判断“应该先改 Runtime 还是先改协议”。

---

## 6. Kernel 与 Requirement & Design 的关系

Requirement & Design 可以自由形成 Candidate Design。

但当 Candidate 要成为 current Accepted Baseline 时，Kernel 负责：

- 检查谁有 acceptance authority；
- 检查影响级别是否要求 Human Decision；
- 检查 supersession 完整性；
- 检查当前是否存在冲突 Accepted Baseline；
- 标记受影响 Work/Action 需要重新评估。

Kernel 不评价设计“好不好”，只确保正式化过程可信。

---

## 7. Kernel 与 Engineering Execution 的关系

Engineering Execution 负责真实动作。

Kernel 提供或校验 Action Boundary：

- responsible principal；
- target；
- allowed/forbidden actions；
- current facts；
- mutation isolation requirement；
- validation/evidence；
- stop/escalation。

Execution 产生 Observation / Result 后，Kernel 检查 boundary conformance 和必要 readback。

专业 Review 仍由 Goal Stewardship / Domain capability 完成。

---

## 8. Kernel 与 Provider 的关系

Provider 是外部能力和事实源。

Kernel 不直接依赖：

- GitHub label；
- GitLab state；
- Jira workflow；
- CI job name。

Provider Binding 将原生能力映射到 HyAgent semantic，并带回：

- identity；
- capability；
- native permission；
- observed state；
- freshness；
- readback。

Kernel 根据这些事实做授权/完整性判断。

---

## 9. Deterministic 与 Semantic Review 分离

Kernel 擅长：

- identity match；
- version/currentness；
- required fields；
- authority；
- policy；
- path/target scope；
- required validation exists；
- Evidence provenance；
- transition legality。

Owner/Domain Review 擅长：

- 方案是否满足用户意图；
- 实现是否真正解决根因；
- UI/UX 是否符合产品定位；
- 兼容策略是否可接受；
- Evidence 的专业意义；
- 是否值得交给 Human 验收。

不能因为“希望自动化”就强迫 Kernel 做概率性语义判断。

---

## 10. Fail-closed 的边界

Kernel 应只在高影响治理不确定时阻止 mutation，例如：

- Authority ambiguous；
- current Accepted Baseline unknown；
- target identity unknown；
- policy conflict；
- required isolation unavailable；
- destructive action precondition unknown；
- mandatory Evidence/readback unavailable。

普通业务/工程失败应该返回上层进行 retry/replan/REWORK，而不是把 Kernel 设计成“凡异常都停 Human”。

---

## 11. Slice 0 最小 Kernel

Slice 0 不需要完整企业治理平台。

只需要支持：

- identity；
- Project/Goal Authority；
- current Design Baseline guard；
- bounded Action authorization；
- Action Result conformance；
- Evidence requirement；
- Review / Human Acceptance authority；
- completion integrity；
- basic audit/provenance。

可以暂不实现：

- 复杂 organization policy federation；
- distributed lease；
- advanced conformance lab；
- enterprise tenancy；
- full provider capability matrix。

---

## 12. ADS 复用判断

后续不能问：

> “ADS Core 哪些文件整体搬过来？”

而要逐能力问：

| Governance Capability | ADS 是否已有成熟语义 | 当前实现是否符合目标边界 | 决策 |
| --- | --- | --- | --- |
| Authority | 待 exact provenance review | 待评估 | REUSE/ADAPT/REWRITE |
| Execution boundary | 已有经验 | 历史 Packet 偏具体 | 重点 ADAPT/REWRITE |
| Evidence provenance | 已有经验 | 待评估 | 待定 |
| Acceptance integrity | 已有经验 | 待评估 | 待定 |
| Knowledge lifecycle | 已有稳定方向 | 待评估 | 待定 |
| Provider-neutral semantic | 已有稳定方向 | 待评估 | 待定 |

只有 Capability Mapping 阶段才做代码级决定。

---

## 13. Architecture Gate

Engineering Governance Kernel 边界当前结论：**PASS CANDIDATE**。

后续必须用 Round 2 Reference Case 验证：

- low-risk read-only action 是否不被过度治理；
- destructive Device Action 是否得到足够强约束；
- Human Owner / AI Owner Authority 不混淆；
- Provider outage 不让 Kernel 误阻塞无关工作；
- Team remote executor 不需要改变治理语义；
- Design Candidate / Accepted / Superseded 在真实变更中正确工作。
