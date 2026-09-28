# Capability / Model / Execution Detailed Design V1

> 状态：ACTIVE / PRE-DETAILED-DESIGN-GATE  
> 上游：Architecture V2 — Development Capability / Model & Context / Execution & Integration

---

## 1. 设计目标

把“主干稳定、枝杈开放”落成可实现的扩展契约：

- HyAgent 可以内置经过验证的开发模式；
- 用户 / 团队 / 企业可以扩展新的软件开发能力；
- 未验证能力不能伪装正式支持；
- 模型供应商可替换；
- Tool / Execution 可扩展但必须受授权和 Evidence 约束；
- Capability / Model / Tool 都不能绕过 ADS 主干。

---

## 2. Development Capability 不是“插件”同义词

Development Capability 表达：

> **某类软件在某种约束下如何被可靠理解、开发、验证和交付。**

它可以由多个 Skill / Tool / Validation Recipe / Domain Knowledge 组合，也可以由代码扩展承载，但产品语义不能退化为“安装一个插件”。

---

## 3. Capability Descriptor

一个 Development Capability 至少逻辑描述：

- stable identity / version；
- source / maintainer；
- scope；
- supported software / scenario；
- applicability conditions；
- prerequisites；
- project / workspace detection；
- build / run / debug workflow；
- test / validation workflow；
- deployment / device workflow；
- tool requirements；
- model capability requirements；
- data / security constraints；
- compatible versions / environments；
- supported Owner / Executor responsibility；
- known limitations；
- evidence / validation status；
- lifecycle；
- trust / acceptance authority。

---

## 4. Source、Scope、Validation 分离

不要把“官方 / 企业 / 团队 / 用户”与“可信程度”混成一个枚举。

至少分开：

### Source

- HyAgent Official；
- Enterprise；
- Team；
- Workspace / User；
- Third-party（未来可选）。

### Scope

- Workspace；
- Product；
- Team；
- Enterprise；
- HyAgent global / official。

### Validation status

建议逻辑状态：

- `UNVERIFIED`；
- `EXPERIMENTAL`；
- `VALIDATED`；
- `ACCEPTED_FOR_SCOPE`；
- `DEPRECATED`；
- `REJECTED`。

这样“企业自定义但经过充分验证”的能力可以在企业 Scope 内很可信，而不会被错误标记成“官方能力”。

---

## 5. Capability Applicability

选择能力时至少判断：

- 当前 Product / Goal 类型；
- 技术栈 / runtime / platform；
- workspace characteristics；
- required toolchain；
- validation expectations；
- security / egress policy；
- device / deployment constraints；
- capability trust requirement；
- compatibility。

输出不应只有“选中 / 未选中”，还应能解释：

- 为什么适用；
- 哪些前提满足；
- 哪些未知；
- 哪些限制降低交付可信度。

---

## 6. Capability Composition

一个 Goal 可以需要多个 Capability，例如：

```text
Qt Desktop Capability
+ CMake Cross-platform Build Capability
+ Windows Packaging Capability
+ Hardware Device Validation Capability
```

组合时必须检查：

- prerequisite conflict；
- tool conflict；
- validation conflict；
- policy conflict；
- version conflict；
- overlapping responsibility。

冲突不能靠 Agent 临时 Prompt 忽略。

---

## 7. Unknown Development Mode / Capability Formation

当 HyAgent 遇到不支持的软件开发类型：

1. 识别缺失能力；
2. 判断是否可以建立实验能力；
3. 收集 Human / workspace / toolchain 所需信息；
4. 形成 `EXPERIMENTAL` Capability；
5. 在真实 Goal 中使用并收集 Evidence；
6. 根据结果 / Review / Human correction 修正；
7. 达到条件后在正确 Scope 晋级；
8. 不自动晋级到 Team / Enterprise / Official。

只有缺失关键工具 / 环境 / 权限 / Validation 能力或存在安全合规禁止时，才明确拒绝可靠交付。

---

## 8. Skill 与 Capability

Skill 表达“怎样完成一类局部工作”。

Capability 表达“怎样可靠完成一类软件工程交付”。

因此 Capability 可组合多个 Skill，但 Skill 本身不拥有：

- Product Scope Authority；
- Goal completion Authority；
- Human Acceptance Authority。

---

## 9. Model Capability Profile

模型接入必须使用能力画像，而不是供应商品牌映射角色。

至少描述：

- reasoning capability；
- coding / code understanding；
- structured output reliability；
- tool use；
- long-context / retrieval behavior；
- multimodal（如适用）；
- latency / cost class（后续产品策略可用）；
- data handling / deployment boundary；
- context limits；
- known failure modes；
- qualification evidence。

---

## 10. Role Requirement Profile

Owner / Executor / Reviewer 等责任需要定义模型能力需求，而不是写死模型名称。

例如 Owner Requirement 可能要求：

- strong synthesis；
- conflict reasoning；
- long-horizon consistency；
- structured review；
- tool/context discipline。

某 Executor 可能更强调：

- code editing；
- terminal/tool use；
- domain-specific structured output。

---

## 11. Model Qualification

模型是否可承担某责任应由：

- capability profile；
- responsibility requirement；
- qualification evidence；
- current policy；
- data boundary；
- observed reliability；

共同判断。

逻辑结果可以是：

- `QUALIFIED`；
- `QUALIFIED_WITH_LIMITS`；
- `EXPERIMENTAL`；
- `NOT_QUALIFIED`。

HyAgent 不承诺不同模型最终质量完全一致，但必须保证能力不足可见且可处理。

---

## 12. Model Fallback / Switching

模型失败 / 不足时：

1. 当前 Goal / Work facts 保持不变；
2. 记录 failure evidence；
3. 判断重试 / task refinement / model switch；
4. 新模型重新从 canonical facts + selected context 开始；
5. 不依赖旧模型隐藏 scratchpad；
6. 若没有合格模型，提升真实 Capability Blocker，而不是伪装继续。

---

## 13. Context Contract

Agent Context 是 Projection，不是事实库。

Context selection 输入：

- current Product / Goal；
- Work Package；
- applicable Requirements / Constraints；
- relevant decisions；
- selected code/docs；
- Capability instructions；
- Policy / Authority；
- previous results / evidence needed for current responsibility。

Context 必须：

- purpose-bounded；
- provenance-aware；
- refreshable；
- size-aware；
- sensitive-data-aware；
- model-capability-aware。

---

## 14. Tool Descriptor

Tool / Integration 至少声明：

- identity / version；
- operations；
- target types；
- required credentials；
- read / mutation classification；
- data egress behavior；
- side-effect level；
- retry / idempotency properties；
- evidence produced；
- availability / health；
- trust boundary。

---

## 15. Execution Contract

一次受控执行至少关联：

- Work Package；
- Authorized Action；
- Executor Principal；
- Model（如有）；
- Capability；
- Tool / target；
- input refs；
- credential / policy context；
- start/end；
- status；
- Result；
- Evidence refs；
- side effects；
- retry lineage。

---

## 16. Side-effect Class

Detailed Design 建议把 Action 至少分类为：

- read-only / observe；
- local reversible mutation；
- shared reversible mutation；
- external side effect；
- high-risk / irreversible mutation。

不同类型映射不同 Authority / approval / audit / rollback 要求。

具体等级名称和实现机制后置。

---

## 17. Mutation Isolation

不采用全局 one-writer 作为产品前提。

需要保证：

- 不冲突 Work 可并行；
- 同一资源的冲突 mutation 可检测；
- Action scope 可界定；
- shared truth mutation 与 local source mutation 分开；
- Review 可知道 Result 来自哪个 mutation lineage。

具体使用 lock / branch / transaction / sandbox / worktree 等在 Technology Selection 决定。

---

## 18. Execution Node

Desktop 本身是默认 Execution Node。

未来 Remote Runner / CI / Device Farm 也可成为 Execution Node，但必须满足同一 contract：

- principal identity；
- capability declaration；
- trust boundary；
- authorized action；
- credential boundary；
- evidence capture；
- result return；
- audit。

它不能绕过 Goal / ADS / Acceptance 主干。

---

## 19. Capability Promotion

Capability 晋级依据：

- repeated successful Evidence；
- failure / counter-evidence；
- validation coverage；
- compatibility breadth；
- scope owner review；
- Human / Enterprise Authority（按 scope）；
- documented limitations。

晋级改变“可在哪个 Scope 以什么可信级别使用”，不改变历史来源。

---

## 20. Technology Selection 输入

后续技术方案必须支持：

- Capability package 可版本化和组合；
- Model provider 可插拔但 qualification 独立；
- Context 可动态构造；
- Tool side effect 可声明和审计；
- Execution 可恢复 / 关联 Evidence；
- local device / toolchain 高效访问；
- remote Execution Node 可后续添加而不重构 Team Server；
- capability source/scope/trust 独立建模。
