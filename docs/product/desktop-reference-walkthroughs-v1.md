# HyAgent Desktop Reference Walkthroughs V1

> 状态：P0 / ACTIVE  
> 目的：用真实工程类型验证 Desktop-first 用户态，而不是只验证 UI 页面是否齐全。  
> Reference：Huayan Feature、HyRemoteView Bug/Diagnosis、Team Collaboration。

---

## 1. Walkthrough A：Huayan Designer Feature

### Human Goal

> Designer 中拖入模型组件后，希望实例、绑定和默认动作自动形成，第一次使用不要配置一堆东西，但不能把模型和界面耦死。

### A1 · Project Entry

Human 打开 HyAgent Desktop，进入已经接入的 Huayan Project。

Desktop 能直接看到：

- 当前 Goal；
- Local Runtime；
- Qt 6.8 / CMake / Ninja；
- Project Facts；
- 当前 Design version；
- Background work。

Human 不需要打开浏览器，也不需要把本地工程路径贴进 Chat。

### A2 · Requirement

Human 在 Goal 中补充自然语言要求。

系统保留 Human 原始表达，同时 Current Understanding 更新为：

- 首次建模成本过高；
- 默认行为不可见；
- 目标是拖入即可工作；
- 自动结果必须可见、可编辑；
- 不能破坏模型驱动与 Designer/Runtime 边界。

验证：Requirement != Task。

### A3 · Design

Human 切到同一 Goal 的 `Design` Tab。

Workbench 显示：

- Design Outline；
- Product Behavior；
- Compatibility；
- Acceptance；
- Requirement Evidence / Fact / Change Inspector。

不用离开 Goal，也不用打开一篇长 Markdown 才知道 current design。

### A4 · Engineering

负责人形成 Work，Executor 在本地工程环境执行。

Bottom Panel 显示：

- Build；
- Test；
- logs；
- Evidence。

第一次 Build/Test 发现：旧工程 Undo 会写回新 Schema。

负责人 Review 后进入普通 REWORK。

Human 没有收到“是否继续修复”的问题。

### A5 · Decision

只有在“旧工程打开是否自动升级 Schema”上出现 Human Decision。

Desktop 打开 Decision Tab，同时可以：

- pin Current Design；
- 看旧工程 Preview；
- 看两个选项影响；
- 看 Owner Recommendation。

Human 选择“保持旧 Schema + 兼容层”。

Decision 关闭，回到原来的 Goal/Engineering 上下文。

### A6 · Delivery

Delivery Workbench 打开真实 Designer Preview。

Human 实际拖入模型组件并验证：

- 默认实例形成；
- 默认绑定形成；
- 默认动作形成；
- 自动结果可编辑；
- Undo 有效；
- 旧工程没有静默升级。

Human 再看 Engineering Acceptance / Evidence，最后验收。

### Huayan 结论

Desktop 不是 UI 外壳，而真实减少了 Human 在：

`Chat ↔ IDE ↔ Terminal ↔ Design Doc ↔ CI ↔ Preview`

之间搬运工程状态的成本。

该场景支持 Desktop-first。

---

## 2. Walkthrough B：HyRemoteView Bug / Diagnosis

### Human Goal

> 工业设备远程画面偶发停滞，需要找到原因并修复，不能破坏正常设备稳定性。

这类任务用于验证 HyAgent 不只是 Feature 生成工具。

### B1 · Goal Workspace

Human 输入现象：

- 偶发停滞；
- 不是持续复现；
- 发生在目标设备；
- 不允许为“修好一个问题”破坏正常稳定性。

Current Understanding 自动形成：

- symptom；
- impact；
- reproduction uncertainty；
- acceptance；
- current unknowns。

### B2 · Diagnosis Workbench

Goal 的 Engineering Tab 进入诊断模式。

Context Navigator 从 Work List 切换为：

- Symptom；
- Reproduction；
- Hypotheses；
- Evidence；
- Ruled Out；
- Candidate Fix；
- Long-run Validation。

Main Surface 可以并排：

- target device screen；
- runtime logs；
- network/session telemetry；
- hypothesis evidence。

这比把全部诊断过程塞进 Chat 更适合长期排障。

### B3 · 假设被证伪

假设 H2：“服务端断流导致画面停滞”。

Evidence 显示：

- server stream still alive；
- client render stalled；
- input path partly responsive。

H2 被标记 `RULED OUT`。

这是有效工程结果，不需要 Human 决定“下一步再查哪”。

负责人自动重新排序 Hypotheses。

### B4 · Candidate Fix

定位到客户端 frame/render 生命周期问题后，形成 bounded fix。

Engineering Workbench 显示：

- affected module；
- Change / Diff；
- build / test；
- target device deploy；
- runtime observation；
- rollback / stop condition。

### B5 · Background Long-run

4h 长稳验证开始。

Human 可以关闭主窗口。

Background Runtime：

- 继续采集目标设备状态；
- transient network error 自动 retry；
- 不发送低价值通知；
- 发现真正 regression 才触发 Owner Review；
- validation 完成后产生 Delivery Ready 通知。

### B6 · Delivery

Human 从通知重新打开 Desktop。

Workspace 直接恢复到 HyRemoteView Delivery：

- Target Device Preview；
- 原问题是否再现；
- long-run result；
- input responsiveness；
- reconnect；
- known limitation；
- Engineering Acceptance。

Human 直接在目标设备上体验后 Accept / Reject。

### HyRemoteView 结论

Desktop-first 在 Diagnosis、Device、Logs、Background Validation、Preview 上的价值比 Web/Chat 更明显。

该场景没有暴露需要 Web-first 的 P0 需求。

---

## 3. Walkthrough C：Team Collaboration

### 场景

产品/技术负责人和工程师 A 在同一个 Huayan Goal 中协作。

### C1 · 正式入口

两人都使用 HyAgent Desktop。

负责人 Desktop 主要看到：

- Goal；
- Design；
- Decision；
- Review；
- Delivery。

工程师 Desktop 主要看到：

- Work；
- Local Runtime；
- source/build/device；
- Boundary；
- Evidence。

### C2 · 本地工程保持本地

工程师 A 的：

- source tree；
- Qt toolchain；
- local credential；
- device connection；

继续存在自己的工程机。

Team Shared Service 不要求复制全部源码。

### C3 · 共享事实

团队需要共享：

- Project；
- Goal；
- Design；
- Decision；
- Review；
- Delivery；
- Authority；
- Evidence metadata / permitted evidence payload。

工程师完成 Validation 后，负责人 Desktop 获得 `Review Ready` 状态，不需要工程师在聊天里复制日志。

### C4 · Human Decision

负责人处理 Decision 后，工程师 Desktop 获得 current accepted Decision / Design，继续执行。

Authority 和产品事实通过项目状态传播，不通过 Human 作为消息中转。

### Team 结论

Team 模式需要共享服务，但没有证据表明正式用户入口应该切成 Web。

Desktop-first 与 Team Shared Service 可以共存。

---

## 4. Cross-case 检查

| 产品原则 | Huayan Feature | HyRemoteView Diagnosis | Team |
| --- | --- | --- | --- |
| Project 长期环境 | PASS | PASS | PASS |
| Goal 不是 Chat Session | PASS | PASS | PASS |
| Requirement → Design | PASS | PASS | PASS |
| Human 不做 Dispatcher | PASS | PASS | PASS |
| 普通 REWORK 不打断 Human | PASS | PASS | PASS |
| Device / Local Environment | 有价值 | 强价值 | 工程师本地 |
| Background Continuity | 有价值 | 强价值 | 支持 |
| Decision 稀缺 | PASS | PASS | PASS |
| Delivery 真实结果 | Designer | Target Device | Shared Delivery |
| Desktop multi-window | Design/Preview | Device/Logs | role-specific workspace |
| Web-first 必要性 | 未发现 | 未发现 | 未发现 |

---

## 5. 本轮发现

没有发现需要推翻 Desktop-first 的 P0 问题。

仍然需要改善的是 Desktop 产品成熟度：

- Workbench V2 的 Tab / Split / Dock；
- 更真实的 Huayan Designer Preview；
- Multi-window 连续 Motion；
- Team 连续 Motion；
- 视觉品牌与信息密度。

这些是 REWORK，不是产品形态重新决策。
