# HyAgent Product Learning Review V1

> Review 类型：Owner Semantic Review / Self-hosting Learning  
> 当前顶层结论：**PASS FOR CANDIDATE INTEGRATION**  
> Human Acceptance：NOT REQUIRED FOR CURRENT DETAIL  
> Internal Architecture：HOLD

---

## 1. Review 对象

- `RE-HUM-010`；
- `ads-hyagent-learning-loop-v1.md`；
- `hyagent-self-hosting-learning-candidates-v1.md`；
- `requirements/product-learning-requirement-candidates-v1.md`；
- `requirements/ads-human-alignment-guard-v1.md`。

---

## 2. Review 结论

本轮 Human 输入不是要求立刻接受一套具体 Learning Engine 技术设计，而是明确了一个长期产品与治理方向：

> HyAgent/ADS 必须从自身开发、真实用户沟通、REWORK 和失败中逐步进化，并把验证后的经验反哺后续工作。

因此当前正确处理是：

- Human direction 作为 `RE-HUM-010` durable evidence；
- 产品学习能力形成 Candidate Requirement；
- 本次错误形成 Failure Signature / Guard / Pattern / Experience Candidate；
- 不自动 Promotion；
- 通过不同场景 Replay 后再决定 Accepted 范围。

这符合 ADS 的 `一次成功/失败 != Accepted Experience` 原则。

---

## 3. 防止两个极端

### 极端 A：只修当前问题

错误。

会导致同类问题未来再次交给 Human 发现。

### 极端 B：一次纠偏就写成全局硬规则

同样错误。

会导致过拟合、流程膨胀和错误泛化。

当前设计采用：

`Evidence → Candidate → Scope → Replay → Validation → Review → Promotion`

因此兼顾“真的学习”和“不因为一次事件过度设计”。

---

## 4. 对 ADS 的直接改进

当前已形成 Candidate Guard：

- Human input authority classification；
- semantic layer classification；
- time horizon classification；
- impact scope classification；
- Target-vs-Realization Gate checks；
- Correction → Failure Signature / Guard Candidate；
- anti-myopia + anti-over-expansion 双向保护。

这些规则应先在 HyAgent 自身产品设计中 dogfood。

---

## 5. 对 HyAgent 产品的直接改进

当前新增长期能力方向：

- Human Correction 成为一级学习事件；
- Learning Candidate；
- scoped Failure Signature / Pattern / Guard / Experience；
- replay / validation / promotion；
- self-hosting evidence；
- 后续 Goal 自动受益于 Accepted 经验。

这不是“自动修改自己”的无界自学习，而是**受治理的产品学习闭环**。

---

## 6. 下一步

不需要新的 Human Decision。

Owner 后续在 #82 REWORK 中：

1. 将 `PR-LEARN-* / PR-ALIGN-*` 与现有 `PR-CAP-* / PR-REQ-*` 去重后合入 Target Requirement canonical baseline；
2. 用 Huayan / HyRemoteView / 当前版本 Bug 等场景 replay `G-HORIZON-SEPARATION-001`；
3. 将 replay 结果写成 machine/semantic evidence；
4. validator 恢复后加入 learning requirement / traceability checks；
5. 只有完成这些后，才允许下一次长期产品 Human Gate。
