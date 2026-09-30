# HyAgent Product Baseline

> 当前状态：**HUMAN PRODUCT GATE — PASS（Requirements V4 / Product Design V5）**
> Target Product Requirements：**V4 ACCEPTED BASELINE**
> Target Product Design：**V5 ACCEPTED BASELINE**
> Internal Architecture：**V3 ACCEPTED / HUMAN ARCHITECTURE GATE PASS**
> Detailed Design：**V2 ACCEPTED / HUMAN DETAILED DESIGN GATE PASS**
> Technology Selection：**V3 ACCEPTED / HUMAN TECHNOLOGY GATE PASS**
> Implementation WBS：**delta replan ACTIVE / HyAgent 产品实现 HOLD**

---

## 当前正式主线

`Requirement Evidence → Requirements Analysis → Accepted Target Product Requirements V4 → Accepted Target Product Design V5 → Accepted Internal Architecture V3 → Accepted Detailed Design V2 → Accepted Technology Selection V3 → Implementation WBS`

Human Product Gate Decision（当前）：

- `.agents/requirements/evidence/HRE-20260928-022-human-product-gate-pass-v4-v5.md`
- `.agents/decisions/product/HYDEC-20260928-002-human-product-gate-pass-v4-v5.md`

上一轮 Human Product Gate（V3 / V4，已被 V4 / V5 取代，保留追溯）：

- `.agents/requirements/evidence/HRE-20260928-005-human-product-gate-pass-v3-v4.md`
- `.agents/decisions/product/HYDEC-20260928-001-human-product-gate-pass-v3-v4.md`

---

## 当前 canonical 产品基线

按以下顺序阅读：

1. **Human Requirement Evidence**  
   `.agents/requirements/evidence/INDEX.md`
2. **Requirements Analysis**  
   `.agents/requirements/analysis/INDEX.md`
3. **Target Product Requirements V4**
   `docs/product/hyagent-product-requirements-v4.md`
4. **Target Product Design V5**
   `docs/product/hyagent-product-design-v5.md`
5. **Requirement Registry V4**
   `docs/product/requirements/target-product-requirements-registry-v4.json`
6. **Requirements → Product Design Mapping V4**
   `docs/product/requirements/target-requirements-product-design-map-v4.json`

当前 Target Product Requirements 共 **94 条**，V4 → V5 产品级映射 **94/94**。

V3 Requirements、V4 及更早的 Product Design 和旧 Registry/Mapping 继续保留为历史输入，不再作为当前 Product Authority。

---

## 当前产品定义

> **HyAgent 是持续对完整软件工程目标负责的 Desktop-first 智能工程工作台。**

核心对象：

`Workspace → Product → Goal → Engineering Work / Tasks`

稳定语义：

> **工作空间承载事实，产品承载长期意图，目标承载阶段变化，工程任务承载实现。**

Human-facing 中心是 Product，而不是 Chat、Repository、Task 或 Agent。

---

## 当前核心产品原则

1. Human 语义优先；工程复杂度默认下沉。
2. Conversation is Evidence, not the Model。
3. Human 原始 Requirement Evidence 先记录，再分析、形成当前有效需求和产品设计。
4. 历史不可篡改，当前意图持续演进。
5. Authority != Capability。
6. Result != Acceptance；Engineering Acceptance != Human Product Acceptance。
7. Product Progress != Task Completion Percentage。
8. HyAgent 面向 Human；内部按 ADS 动态组织一个或多个 Owner / Executor。
9. Agent / Model 可替换，Product Facts、Goal responsibility 与 Delivery continuity 不可丢失。
10. **HyAgent 要越做越有经验，而不是越做越自以为是。**
11. **核心主干不变，扩展的只是枝杈。**
12. 可信边界明确，扩展能力开放；可运行不等于已支持。

---

## 单机 / 团队 / 企业

### 单机版

完整 HyAgent Desktop，本地即为第一等产品；不以中心服务器存在为前提。

### 团队版

多个完整 HyAgent Desktop + Team Collaboration / Shared Truth。

> **协作集中，开发分布。**

Desktop 是实际开发与 Agent 交付中心；Team Server / Web 承载 Shared Truth、Authority、Review、Decision、协作、看板与审计，当前不直接调度 Agent 完成成员产品开发。

### 企业版

在团队协作之上，把跨产品、跨组织反复验证的规范、制度、方法、经验、Skill、领域知识与 Development Capability 沉淀为企业核心工程能力，并重新进入后续 Goal Delivery。

> **沉淀不是终点，再使用才产生价值。**

---

## 当前 Architecture 主线

产品 Gate 已通过；Internal Architecture V3 已由 Human 接受（`HYDEC-20260928-004` / `HRE-20260928-023`）。Architecture V2 保留历史已接受来源地位，不再作为当前架构基线。

当前 Architecture 入口：

- `docs/architecture/hyagent-internal-architecture-v3.md`
- `docs/architecture/architecture-v3-requirements-traceability.json`
- `docs/architecture/architecture-v3-delta-reference-cases.md`
- `docs/architecture/architecture-v3-delta-impact-analysis.md`
- `docs/architecture/architecture-gate-v3.md`

Owner Architecture Gate：**PASS**
Human Architecture Gate：**PASS**

下游 Detailed Design V2（`HYDEC-20260928-005`）与 Technology Selection V3（`HYDEC-20260928-006`）已各自通过其 Human Gate。当前阶段与实现授权以 `docs/implementation/README.md` 为准：HyAgent 产品实现保持 **HOLD**，不因上游 Gate PASS 自动解锁。
