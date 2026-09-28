# HyAgent Architecture V2 — Reference Case Walkthroughs

> 状态：CURRENT ARCHITECTURE VALIDATION INPUT  
> Architecture：`hyagent-internal-architecture-v2.md`  
> Product Baseline：Target Product Requirements V3 + Product Design V4  
> Technology Selection：HOLD

本文件不验证某个框架能不能实现，而验证 Architecture V2 的责任、事实、Authority 与运行边界是否能闭合真实产品场景。

---

# RC-01：0→1，从模糊想法形成产品并开始交付

## 场景

Human 只有一个模糊想法，没有仓库、技术栈或正式 Project。

## Walkthrough

1. Desktop 创建 Workspace，并初始化 `AGENTS.md + .agents`。
2. Human 表达想法；Product Experience 将表达送入 Semantic Fact Core 作为 Raw Requirement Evidence。
3. Requirements Analysis 产生当前 Product Intent，但保留原始 Evidence。
4. Product Model 形成可供 Human 判断的 Product Prototype。
5. Human 查看/纠正；形成 Current Product Baseline。
6. Human 提出阶段目标；Goal Stewardship 建立 Goal + Product Outcomes。
7. Development Capability 判断当前产品所需开发能力；未知部分可以先进入能力形成，而不是伪装已支持。
8. HyAgent 组织 Owner / Executor；Execution 发生在 Desktop/明确执行节点。
9. Evidence 与 Product Outcomes 绑定；Owner Review / REWORK。
10. Engineering Acceptance 后形成 Delivery；Human Product Acceptance 后更新 Product Baseline。

## 架构判断

PASS。全过程不要求 Git 仓库先存在，也不要求 Team Server，符合 `Workspace → Product → Goal`。

---

# RC-02：已有工业软件出现设备相关 Bug，本地代码和设备不能上传服务器

## 场景

已有 C++/Qt + 嵌入式设备项目。Human 报告现场问题；源码、设备日志和真实设备访问必须留在开发机内网。

## Walkthrough

1. Desktop 恢复 Workspace facts，并读取本地源码、测试、日志、设备信息。
2. Semantic Fact Core 区分已有 Human-confirmed requirement、代码行为、推断事实和 Unknown。
3. Goal 定义为“恢复某用户场景的稳定产品行为”，而不是“修改某几个文件”。
4. Development Capability 选择本地 C++/嵌入式调试能力。
5. Execution Runtime 本地调用 build/test/device/tool；敏感 payload 不进入 Team Server。
6. 如果团队协作开启，仅同步 Goal、Product Impact、selected Evidence metadata/reference、Decision/Review 等共享语义。
7. Evidence 验证实际设备行为；测试 PASS 不能单独代表产品修复完成。
8. Engineering Acceptance 后由 Human 验收真实产品行为。

## 架构判断

PASS。Desktop 是 Execution Plane；Shared Truth 与 Local-sensitive payload 可分离。

---

# RC-03：团队成员提出互相冲突的产品变化，但 Git 文件没有冲突

## 场景

Human A 维护“单机模式不依赖服务器”；Human B 提议“所有用户启动前必须中央登录”。两人修改不同文件，Git 不产生文本冲突。

## Walkthrough

1. 两条表达均以 Evidence/semantic change 进入各自 Workspace/Team Shared Truth。
2. Semantic Fact Core 发现两条变化作用于同一 Product Constraint / User Journey。
3. Collaboration & Enterprise Governance 标记 semantic conflict。
4. Trust / Authority 判断谁拥有该产品边界 Authority；不能按“最后提交者”或“多数开发者”自动决定。
5. Human-facing projection 解释冲突影响：单机产品边界是否被改变，而不是展示两个文件 diff。
6. 有 Authority 的 Human 做 Decision，旧事实保留历史关系，新 Current Product Truth 生效。
7. 其他 Desktop 获得新的 shared semantic truth。

## 架构判断

PASS。团队协作不是 Git merge 的替代，而是语义事实与 Authority 的协作层。

---

# RC-04：HyAgent 遇到未正式支持的 IEC 61499 / 特殊工业开发方式

## 场景

官方 Development Capability 尚未覆盖企业的 IEC 61499 + FORTE + 特殊板卡开发流程。

## Walkthrough

1. Capability Runtime 识别“已有能力不足”，状态不是官方已支持。
2. Human/团队可补充工具、构建、部署、验证、设备与安全约束。
3. 新能力首先建立为 Workspace / Team scope 的 experimental capability。
4. Goal Delivery 仍必须遵守主干：Evidence、Owner/Executor、Review、Validation、Acceptance 不可关闭。
5. 在真实项目中积累验证 Evidence；Capability 的可信等级随证据变化。
6. 多项目/团队验证后，可由相应 Authority 晋级为 Team / Enterprise Capability。
7. 企业能力不自动变成 HyAgent 官方能力。

## 架构判断

PASS。扩展的是开发枝杈，不重写主干。

---

# RC-05：企业把跨多个产品反复验证的工程方法沉淀为核心能力

## 场景

某构建/验证方法在多个产品和团队中持续有效，希望以后新的相关产品自动采用。

## Walkthrough

1. 局部 Observation 先形成 Candidate Experience；一次成功不能成为企业规则。
2. Evidence / Learning 保存适用范围、正反证据和来源。
3. Team 多次验证后可成为 Team Accepted Experience/Capability。
4. Enterprise Governance 根据跨产品证据和 Authority 将其晋级为 Enterprise Capability / Method / Standard（依据性质）。
5. 新 Goal 到来时，Capability Runtime 根据 applicability 自动匹配企业能力。
6. 若后续出现反例，能力可 revalidate / narrow scope / deprecate，不删除历史。

## 架构判断

PASS。企业版实现“沉淀 → 再利用 → 再验证”的闭环，而不是只建知识库。

---

# RC-06：负责人模型不可用或更换模型

## 场景

某 Owner Agent 使用的模型不可用、能力下降或因数据政策不能访问当前源码。

## Walkthrough

1. Goal identity、Product Outcomes、current facts 与 Responsibility Scope 保存在 HyAgent facts，不依赖模型 Session。
2. Model/Context Gateway 发现当前模型不满足 role capability/data policy。
3. Goal Stewardship 可以换模型、重建 Owner instance 或重新分配 Responsibility Scope。
4. 新 Owner fresh-read canonical facts、Decision、Evidence 和 pending work；不从旧聊天“接着猜”。
5. 若没有合格模型，Goal 状态明确降级/阻塞并解释原因，不伪装为正常推进。
6. Human 只在需要新的 Authority/资源选择时被打扰。

## 架构判断

PASS。Agent/Model 可替换，Goal responsibility 与事实连续性不丢失。

---

# RC-07：团队服务器离线，但成员仍需开发

## 场景

Team Server 暂时不可用，开发者已有本地 Workspace 和当前共享事实快照。

## Walkthrough

1. Desktop 保持本地 Product/Goal/Execution 能力；不因协作服务离线而失去开发能力。
2. 可在已授权范围继续本地 Work；无法获得的新 Team Authority/Decision 不应被假定。
3. 本地产生的 Evidence / semantic changes 保留 provenance 和待同步状态。
4. 重连后进入 Shared Truth reconciliation；冲突不采用最后写入赢。
5. 需要 Authority 的冲突进入 Review/Decision。

## 架构判断

PASS。团队版建立在完整 Desktop 上，符合“协作集中、开发分布”。

---

# RC-08：未来引入无人值守 CI Agent / 集中 Runner

## 场景

未来需要夜间测试或专用硬件池执行，但当前 Team Server 不应成为开发主机。

## Walkthrough

1. Runner 建模为明确的 Execution Node / Capability，而不是 Collaboration Server 内部隐式 Agent。
2. Goal Stewardship 发出 Authorized Work / Action；Runner 在限定 scope 执行。
3. Runner 有独立 identity、credential、tool/data authority 和 audit。
4. Result/Evidence 回到 Evidence domain；Runner 自报不等于 Engineering Acceptance。
5. Collaboration Server 只承载共享状态/事实/治理，不承担 Runner 的本地开发责任。

## 架构判断

PASS。为未来远程执行保留扩展性，同时不破坏当前 Desktop-first 产品边界。

---

# 总结

8 个 Reference Case 未发现必须修改已通过产品基线的架构冲突。

Architecture V2 能同时满足：

- Product-centered Human experience；
- Desktop-only 完整闭环；
- Local-sensitive engineering；
- Team semantic collaboration；
- Authority-aware conflict resolution；
- Development Capability growth；
- Enterprise capability accumulation；
- Model/Agent replacement continuity；
- future Runner extensibility without server becoming the development center。

下一步：Architecture Gate V2。
