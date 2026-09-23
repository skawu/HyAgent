# HyAgent 专业能力选择与组合契约

> 状态：Architecture Design V1 / CANDIDATE  
> 目的：定义 Domain / Scenario / Skill / Pattern / Validation Recipe / Failure Signature / Experience 怎样进入当前 Goal/Work，而不把专业能力简化成 Prompt 拼接或固定 Agent 列表。

---

## 1. 产品目标

HyAgent 的专业价值来自：

> **把领域知识、专业 Skills、工程经验、项目上下文和工具能力，针对当前工程 Goal/Work 组合成最小充分的专业能力。**

因此架构需要解决：

- 有哪些能力可用；
- 当前为什么适用；
- 哪个版本 current；
- Project-specific 约束怎样覆盖通用建议；
- Candidate Experience 怎样参与但不越权；
- 冲突怎样显式暴露；
- Context 最后加载什么；
- 模型/Executor 怎样知道能力来源。

---

## 2. 专业能力不是固定 Agent 角色

不采用：

- Qt Agent；
- Architecture Agent；
- Test Agent；
- Rockchip Agent；

作为长期产品模型。

同一个 Owner/Executor 可以在不同 Work 中组合不同能力。

稳定的是：

- Domain；
- Scenario；
- Skill；
- Pattern；
- Validation Recipe；
- Failure Signature；
- Experience；
- Tool Capability。

Agent 只是当前能力承载者。

---

## 3. Selection Input

Capability Resolver 的输入至少包括：

- Goal / Work intent；
- current Design Baseline；
- Project identity / Profile；
- technology / architecture facts；
- target type；
- execution environment；
- risk/security boundary；
- available tools/executors；
- known failure context；
- current accepted capability registry。

它不需要默认读取全部项目知识。

---

## 4. Capability Candidate

每个能力候选至少可解析：

- identity；
- type；
- version；
- lifecycle；
- domain；
- scenario；
- applicability；
- prerequisites；
- project scope；
- technology scope；
- required tools；
- validation/evidence expectations；
- provenance；
- known conflicts / supersession；
- trust/sensitivity class（需要时）。

---

## 5. Selection Priority

优先级不是简单“Project Skill 永远覆盖 Global Skill”，而按**约束强度和适用性**解析。

稳定规则：

1. Project accepted policy / architecture constraint 不能被通用 Skill 放宽；
2. current Accepted capability 优先于 Candidate；
3. specificity 更高的能力可以收紧通用能力，但不能静默违反上层 policy；
4. Deprecated 不应进入新 Work，除非明确 compatibility reason；
5. Candidate Experience 可以作为 suggestion/evidence，但不能自动改变 Accepted procedure；
6. 两个 Accepted capability 冲突时必须显式 conflict，不依赖 Prompt 顺序“谁在后谁赢”。

---

## 6. Selection Output

输出不是一个大 Prompt，而是一份可追溯选择结果。

概念上：

```text
CapabilitySelection
- goal/work ref
- selected_capabilities[]
- rejected_candidates[]
- applicability rationale refs
- conflicts[]
- unresolved_unknowns[]
- required_tools[]
- validation_recipes[]
- failure_signatures[]
- context_requirements[]
- selection_version
```

具体字段后续技术选型再定。

---

## 7. Context Integration

Capability Selection 与 Context Selection 分离。

选择 Skill 并不代表把 Skill 全文、所有示例、所有历史经验都塞入 Context。

Context 只加载当前执行需要的部分，例如：

- rule excerpt；
- procedure；
- validation recipe；
- known failure signature；
- relevant project override；
- tool usage contract。

Context Snapshot 记录使用了哪个 capability version。

---

## 8. Project Override

Project-specific 能力可能来自：

- Project Profile；
- accepted project Skill；
- ADR；
- local validation recipe；
- compatibility rule；
- security policy。

它们可以：

- 限制通用 Skill；
- 提供具体 build/test command；
- 改变适用版本；
- 禁止某类工具/模型；
- 添加项目特定 Validation。

但 Project override 不自动晋升为全局 Domain knowledge。

---

## 9. Experience Candidate

真实任务可以产生 Experience Candidate，例如：

- 某类 QML 双击误判的解决路径；
- 某 Rockchip 驱动失败特征；
- 某远程连接停滞的诊断模式。

Candidate 可以：

- 在相似场景中被检索；
- 作为诊断建议；
- 进入 replay/eval；

但不能：

- 覆盖 Accepted Skill；
- 自动改变项目规则；
- 一次成功就全局推广。

---

## 10. Tool Capability 与 Skill 分离

Skill 描述“专业方法”；Tool Capability 描述“实际能执行什么”。

例如：

Skill：Qt/QML 性能诊断。

Tool Capability：

- local profiler access；
- source read；
- build；
- screenshot；
- device trace。

一个 Skill 可以由不同工具完成；一个 Tool 可以服务多个 Skill。

---

## 11. Failure Signature

Failure Signature 不是简单关键词。

至少需要：

- symptoms；
- applicability；
- evidence pattern；
- exclusions；
- likely causes；
- recommended next observations；
- provenance；
- validation history。

它帮助 Owner 缩小诊断空间，但不能绕过 Evidence 直接下结论。

---

## 12. Capability Conflict

冲突类型包括：

- project rule vs generic skill；
- accepted skill A vs accepted skill B；
- current version vs old version；
- security policy vs tool requirement；
- runtime target vs skill assumption；
- Candidate Experience vs accepted procedure。

系统应输出 conflict，交由：

- deterministic policy resolution；
- Owner semantic decision；
- Human Decision（真正高影响时）。

不静默按加载顺序解决。

---

## 13. Slice 0 最小专业能力

Slice 0 不需要 Marketplace 或自动 Skill mining。

只需要：

- 一个小型 versioned registry；
- Project-specific capability refs；
- manual / rule-assisted selection；
- Context Snapshot 记录版本；
- Validation Recipe；
- Failure Signature Candidate；
- Experience Candidate lifecycle。

算法可以非常简单，语义必须正确。

---

## 14. Architecture Gate

Professional Capability 当前结论：**PASS CANDIDATE**。

稳定的是 selection/precedence/provenance/context contract。

以下继续后置：

- 是否单独 Composition Engine；
- ranking algorithm；
- embeddings/vector search；
- marketplace；
- automatic skill generation；
- distributed registry；
- LLM-based capability routing。
