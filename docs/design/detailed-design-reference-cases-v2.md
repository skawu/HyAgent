# HyAgent Detailed Design V2 — Reference Cases

> 状态：OWNER REPLAY COMPLETE  
> 目的：验证 Architecture V3 增量在 Detailed Design V2 中能形成一致对象、状态、Authority、Evidence 与恢复语义。

## RC-V2-1：执行中发现“顺手优化”

场景：Executor 修复 Goal A 时发现可重构相邻模块，长期有价值但不影响当前 Outcome。

预期：

1. 发现形成 Evidence / observation；
2. Admission 判断其不贡献当前 Goal Outcome/required Evidence；
3. 不扩大当前 Action；
4. 形成 Deferred Work Candidate；
5. 当前 Goal 继续原路径；
6. 后续由 Owner/roadmap 决定是否形成新 Goal。

结论：**PASS**。防止 scope creep，又不丢失有价值发现。

## RC-V2-2：关键设备不可用，但其他工作可继续

场景：目标设备离线，最终硬件 Evidence 暂时无法获取，但代码分析、单元测试和文档更新仍可进行。

预期：

1. 建立 Blocking Boundary：device validation blocked；
2. Allowed Work Set 排除依赖真实设备的 Acceptance；
3. 允许 read-only diagnosis、host test、独立 Work；
4. Goal 不因单一 blocker 全局冻结；
5. Engineering Acceptance 不得绕过缺失设备 Evidence。

结论：**PASS**。

## RC-V2-3：实现偏离 Goal 但没有产品范围变化

场景：Executor 采用了能通过局部测试但破坏 preserved invariant 的实现。

预期：

1. Drift Assessment：Outcome 可能改善，但 invariant/evidence alignment 失败；
2. Drift Guard freeze expansion；
3. Owner REWORK，不请求 Human；
4. successor Work/Action 重新 admission；
5. 新 Evidence 证明 invariant 恢复后继续。

结论：**PASS**。

## RC-V2-4：Human 新反馈实质改变产品范围

场景：Human 在交付过程中提出“这个功能以后也必须支持 Team Web 直接开发本地源码”。

预期：

1. 原话保存为 Raw Feedback Evidence；
2. Impact Reconciliation 判断为 Product/Architecture scope change，而不是普通实现修正；
3. 当前 Goal Contract 不被静默扩写；
4. 形成 candidate requirement / design impact；
5. 需要相应 Human Product Authority 决策；
6. 通过后才形成新 Contract revision / downstream rework。

结论：**PASS**。

## RC-V2-5：Local Model 与 Desktop 同机运行

场景：用户安装一个本地模型服务，Desktop 通过 localhost 调用。

预期：

1. Relationship Fact = Desktop invokes provider；
2. Provider Runtime Binding 标识 deployment locality=local；
3. lifecycle/resource responsibility 根据实际安装/管理方式解析；
4. 若 user-managed，则模型 CPU/RAM 不自动计入 HyAgent Desktop footprint；
5. provider crash 不被误归因为 Desktop-owned process crash；
6. Goal 可按 qualification/fallback 规则继续。

结论：**PASS**。

## RC-V2-6：Desktop 管理自己的后台服务异常退出

场景：HyAgent-owned local helper/service 异常退出。

预期：

1. Managed Resource 标识 HyAgent-owned；
2. Host Runtime 观察异常退出；
3. 按 recovery policy 尝试恢复或降级；
4. resource/health Evidence 可追溯；
5. 只有影响 Goal 且无合法恢复路径时才形成 blocker/Human attention。

结论：**PASS**。

## RC-V2-7：技术选型前出现两个工程方案

场景：同一目标可采用 embedded service 或 external daemon，两者都满足架构。

预期：

1. 先形成两个 Engineering Solution Candidate；
2. 用 requirement realization、runtime、security、resource、validation、portability 等维度评价；
3. 形成 Accepted Engineering Solution 的约束与推荐；
4. 不在 Detailed Design 阶段因为偏好提前锁定具体框架；
5. Technology Selection 后续用真实技术候选/Evidence 做最终选择。

结论：**PASS**。

## RC-V2-8：Requirement 有追踪但没有真实兑现证据

场景：Requirement 已映射到模块和 Work，但验证只证明代码编译成功，不能证明用户行为。

预期：

1. Requirement Realization Contract 显示 enforcement 已存在；
2. required Evidence 未满足；
3. realization status 不得标记 complete；
4. Engineering Acceptance 被 guard；
5. Owner 创建补充 Validation Work。

结论：**PASS**。

## RC-V2-9：Team 离线期间 Goal Contract 被更新

场景：Desktop 离线工作，Team Shared Truth 上 Goal Contract 已合法变更。

预期：

1. 本地工作保留其 contract revision provenance；
2. reconnect 后检测 shared revision advance；
3. 不采用 last-write-wins；
4. 重新做 admission/drift assessment；
5. 不兼容的 local work 转 REWORK/Deferred，而不是静默写入 Shared Truth。

结论：**PASS**。

## RC-V2-10：Owner/Model Session 切换

场景：当前 Owner 模型不可用，切换到另一模型。

预期：

新实例从 durable facts 恢复：Goal Contract revision、Requirement Realization gaps、Allowed Work Set、blockers、Drift Assessment、Deferred Work、Engineering Solution、resource/provider responsibility、active Work/Evidence/Review；不需要恢复旧模型私有思维。

结论：**PASS**。

## RC-V2-11：Provider 接口有能力但没有 mutation Authority

场景：Git provider token 具备 merge 权限，但当前 Action 只授权 read/review。

预期：

Capability/credential != Authority；Admission/Authorized Action 阻止 merge。Provider native permission 不能扩大 Goal Authority。

结论：**PASS**。

## RC-V2-12：Blocker 消失后的自动恢复

场景：缺失 CI/设备/Provider Evidence 的 blocker 恢复。

预期：

1. fresh observation 更新 blocker；
2. Blocking Boundary 关闭/缩小；
3. Allowed Work Set 重新计算；
4. 相关 Work 重新 admission；
5. Goal 自动 resume；
6. 不要求 Human 点击“继续”。

结论：**PASS**。

## Replay 结论

12/12 Reference Cases **PASS**。

没有发现需要新增产品对象、修改 Architecture V3 顶层责任域或提前进行 Technology Selection 才能解释的场景。
