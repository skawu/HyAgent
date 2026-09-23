# HyAgent Target Requirements Traceability V2

> 状态：**REWORK / CURRENT TRACEABILITY MODEL**  
> 上游：`hyagent-product-requirements-v2.md`  
> Product Design：`hyagent-product-design-v3.md`  
> Realization：`product-realization-roadmap-v1.md`  
> Architecture：HOLD

---

## 1. 事实链

正式链路调整为：

`Requirement Evidence → Target Product Requirement → Target Product Design → Product Realization Profile → Architecture Obligation → Detailed Design → Implementation → Validation/Evidence → Acceptance`

关键变化：

- `Target Product Requirement` 描述长期真值；
- `Product Realization Profile` 描述阶段性兑现；
- Roadmap 不拥有修改 Requirement 的 Authority；
- Architecture 必须满足长期 Accepted Requirement，即使当前实现只兑现其中 Minimum。

---

## 2. Traceability 单元

每条 `PR-*` 通过 stable family prefix 映射 Product Design V3 的长期责任面。

Machine mapping：`target-requirements-product-design-map-v2.json`。

| Requirement Family | Product Design V3 | 长期目标 |
| --- | --- | --- |
| PR-G | 最终产品定义 / 长期产品心智 | 产品使命与整体责任 |
| PR-U | 用户与角色 | 长期角色与组织使用 |
| PR-FORM | Desktop / Local / Team / Enterprise | 产品入口与环境 |
| PR-PROJ | Project / Portfolio | 长期项目与多项目 |
| PR-GOAL | Goal / Program | 长期工作与组合交付 |
| PR-REQ | Requirement & Design Workspace | Evidence → Understanding |
| PR-DES | Requirement & Design Workspace | Current Design Baseline |
| PR-DEC | Decision Center | Human 高价值决策 |
| PR-ROLE | Owner / Handoff | 持续责任 |
| PR-COLLAB | Team / Enterprise | 多人共享事实与责任 |
| PR-ENG | Engineering Workbench | 本地/远程真实工程执行 |
| PR-VER | Validation / Evidence / Review | 可信验证和语义 Review |
| PR-DEL | Delivery & Acceptance | 真实结果与两层验收 |
| PR-PI | Project / Context | 长期项目事实与最小充分上下文 |
| PR-CAP | Professional Capability | 领域解决方案与经验增长 |
| PR-LTE | Local / Team / Enterprise | 部署规模演进但语义不变 |
| PR-SEC | Security / Trust | Authority / privacy / policy / audit |
| PR-ECO | Provider / Tool / Model Ecosystem | 可替换与扩展 |
| PR-NFR | Reliability / Offline | 连续性与降级 |
| PR-OPS | Operations / Upgrade | 运维、恢复、兼容 |
| PR-UX | Desktop / Home | 专业用户工作方式 |
| PR-PORT | Ownership / Portability | 数据归属、迁移、无锁定 |

---

## 3. Realization 不是 Requirement Priority

Roadmap 使用成熟度：

`NONE → MINIMUM → USABLE → REPEATABLE → SCALE-READY → COMPLETE`

例子：

- `PR-CAP-*` 属于长期战略产品要求；Slice 0 可以只有 MINIMUM，Slice 2 才达到 USABLE；
- `PR-LTE-*` 中 Enterprise 能力长期成立，但 Slice 0 可以 NONE；
- `PR-G-* / PR-ROLE-* / PR-REQ-* / PR-DES-* / PR-DEL-*` 中多项核心责任 Slice 0 必须 USABLE；
- `PR-ECO-*` 的 API/SDK/Marketplace 可以后置，但 Provider-neutral / Tool Authority boundary 从早期就必须保护。

因此：

> **Roadmap 可以延迟实现，但不能删除、改写或降格 Target Requirement。**

---

## 4. 下一阶段 Architecture Traceability 规则

Internal Architecture 解锁后，每一个核心 Architecture Boundary 必须声明：

```text
Architecture Decision / Boundary
- satisfies: [PR-...]
- target_product_design_ref: ...
- realization_profile: Slice N / maturity
- tradeoffs: ...
- future_constraints_preserved: ...
```

以下情况 Architecture Review 必须 REWORK：

- 找不到上游 `PR-*`；
- 只为当前 Slice 优化但阻断已 Accepted 长期目标；
- 从 Framework/Database/Agent SDK 反推产品；
- 把 Candidate Requirement 当 Accepted；
- 把 future requirement 当作“当前不做所以不需要考虑”。

---

## 5. 当前阻塞

Traceability 模型已重新建立，但新的 deterministic validator 尚未获得 GitHub Actions Runner 执行，见 #34。

因此当前顶层仍是 `REWORK`，不是 Human Review Ready。
