# HyAgent Project Onboarding / Resume 产品设计 V1

> 状态：**PRODUCT MAINLINE DETAIL / CANDIDATE INPUT**  
> 上游：`hyagent-product-requirements-v2.md`、`hyagent-product-design-v3.md`、`role-journey-review-v1.md`  
> 对应 Gap：`RJ-G01`、`RJ-G02`、`RJ-G07`、`RJ-G08`  
> Internal Architecture：HOLD

---

# 1. 设计目标

Project Onboarding 不是“新建项目向导”，Resume 也不是“恢复上次打开的 Tab”。

它们共同解决：

> **用户怎样让 HyAgent 真正理解一个工程环境，并且以后每次回来都能快速恢复对 Project / Goal 的正确认知。**

成功标准不是表单提交或 Repository 已连接，而是：

- 用户知道 HyAgent 当前理解的 Project 是什么；
- Project 的主要事实来源、能力边界和风险可理解；
- 高影响 Unknown/Conflict 被暴露；
- Security / Egress / Authority 边界成立；
- 可以直接开始或恢复真实 Goal；
- 用户离开几小时、几天甚至几周后，不需要重新阅读聊天和日志才能继续。

---

# 2. 三种进入方式

长期至少支持：

## 2.1 Create New Project

适合新产品、新仓库或尚未有完整工程事实的工作。

Human 只输入不能可靠自动发现的高层信息，例如：

- 产品/项目叫什么；
- 主要目标或产品定位；
- 初始工程位置；
- 特殊安全边界。

不要求 Human 手填可机器发现的工具链细节。

## 2.2 Import Existing Project

用户选择：

- 本地目录 / Repository；
- 已连接 VCS Project；
- 已有 Project Package / Backup；
- 组织提供的 Project Template/Profile。

HyAgent 先发现事实，再请求高影响确认。

## 2.3 Open Existing HyAgent Project

用户不是回到“上次聊天”，而是恢复：

- Project 当前事实；
- 活跃 Goal / Program；
- 自上次查看后的重要变化；
- 待 Human 处理的 Decision / Acceptance；
- Background Work 状态；
- stale / degraded / unavailable sources。

---

# 3. Onboarding 主流程

```text
Create / Import
    ↓
Select / Connect Sources
    ↓
Automatic Discovery
    ↓
Proposed Project Profile
    ↓
High-impact Unknown / Conflict Review
    ↓
Security / Egress / Authority Boundary
    ↓
Usable Project Baseline
    ↓
Start First Goal / Resume Existing Goal
```

这是一条用户旅程，不规定内部服务划分或数据库结构。

---

# 4. Select / Connect Sources

用户看到的是“这个 Project 的工程事实从哪里来”，而不是 Provider 配置表。

来源可以包括：

- Local Folder / Repository；
- GitHub / GitLab / enterprise VCS；
- docs / ADR / design repository；
- issue / project management；
- CI / build system；
- artifact；
- Runtime / Device；
- deployment；
- observability / logs；
- domain knowledge source；
- organization Project Template / Policy。

每个 source 至少显示：

- 用于什么；
- 当前可用性；
- 数据边界；
- 是否有 mutation capability；
- 最近 freshness；
- 谁拥有/控制该 source。

“已连接”不等于“拥有写权限”，Capability 也不等于 Authority。

---

# 5. Automatic Discovery

HyAgent 应优先自动发现：

- repository/module structure；
- build system；
- test entry；
- runtime / deployment clues；
- docs / ADR；
- dependency/toolchain；
- CI；
- coding conventions / AGENTS / rules；
- device/environment references；
- existing release/version metadata；
- security-sensitive locations；
- known project commands；
- existing Goal/Issue candidates（仅作为 Evidence，不自动变 Goal）。

Discovery 结果不能简单写进 Prompt。

每个重要 Project Fact 至少需要具备：

- value；
- source / provenance；
- freshness；
- confidence；
- sensitivity / visibility；
- status：current / stale / conflicted / unavailable / superseded。

Human 不需要查看全部元数据，但系统必须能够解释“为什么这样认为”。

---

# 6. Proposed Project Profile

Discovery 之后，用户看到一份面向人的 Project Profile，而不是扫描日志。

默认回答：

## 6.1 这是什么 Project

- 产品/项目名称；
- 当前产品定位；
- 主要用户/场景；
- 当前版本/阶段（如果可得）；
- Project scope。

## 6.2 工程组成

- Repositories / modules；
- docs/design sources；
- build/test；
- runtime/device/deployment；
- Provider bindings；
- active environments。

## 6.3 当前工程规则

- repo/project instructions；
- quality gates；
- branch/review/deployment rules；
- security/data egress；
- enabled domains / capabilities。

## 6.4 当前不确定性

只突出：

- 高影响 Unknown；
- Conflict；
- Stale Fact；
- Unavailable critical source。

用户不需要处理低影响发现噪音。

---

# 7. High-impact Unknown / Conflict Review

Human 只在机器无法可靠解决且会改变产品/工程结果时介入。

典型需要确认：

- 两份设计文档对产品定位冲突；
- build/test 有多个候选入口且影响验证；
- production / test environment 无法可靠区分；
- source 中存在明显过期架构文档；
- Project 是否允许代码/数据出网；
- 某个设备或部署动作是否可由 HyAgent 操作。

不应该询问：

- 已经可以从 CMake/README/CI 明确发现的 build command；
- repository 根目录；
- 当前 branch；
- 可自动读取的工具版本。

原则：

> **Unknown review 的数量不是越多越安全；真正高影响的 Unknown 才值得 Human 注意力。**

---

# 8. Security / Egress / Authority Boundary

Onboarding 阶段必须建立最小可信边界。

至少让用户理解：

- 哪些 source/file/data 可以进入外部 Model；
- 哪些必须 local-only；
- secret 如何处理；
- Provider mutation 是否允许；
- Device / Deployment 哪些属于高风险动作；
- Evidence payload 是否允许共享；
- Team/Organization 场景哪些事实是 shared / local / private / organization-controlled / external-owned。

重要原则：

`Visibility != Authority`

`Connection != Mutation Permission`

`Tool Capability != Action Authority`

---

# 9. Usable Project Baseline

Project 不需要“所有事实都知道”才可开始使用。

当以下条件成立即可达到 **Usable Baseline**：

1. Project identity / scope 基本明确；
2. 至少一个真实 source/workspace 可用；
3. 主要工程入口和验证路径有最小充分理解；
4. Security / Authority boundary 已建立；
5. 高影响 Unknown 已确认、标记或显式 deferred；
6. 用户可以提出真实 Goal；
7. HyAgent 知道哪些事实仍需在 Goal 过程中 fresh-read。

因此：

`Project Usable != Project Fully Discovered`

Onboarding 是持续 Project Intelligence 的起点，不是一次性扫描。

---

# 10. Start First Goal

Onboarding 完成后，主动作不是“配置更多 Provider”，而是：

> **开始第一个真实 Goal。**

用户可以直接：

- 输入自然语言需求；
- 拖入截图/文档；
- 选择一个已有 Issue/现象作为 Evidence；
- 指向 Runtime/Device problem；
- 从 Project 里选择现有目标继续。

HyAgent 先形成：

- Original Intent；
- Current Understanding；
- Target User / Scenario；
- Current / Desired State；
- Scope / Non-goals；
- Acceptance expectation；
- high-impact Unknown。

然后才进入 Design / Engineering。

不能因为 Project 已连接 Repository 就直接创建 Task 并启动 Agent。

---

# 11. Resume：再次进入 Project

Resume 的核心不是窗口恢复，而是**认知恢复**。

Project Home 默认给出：

## 11.1 Since Last Visit

只展示有产品意义的变化：

- Goal / Design Baseline change；
- Human Correction；
- important Decision；
- key Validation/Evidence；
- major REWORK；
- new/resolved Risk；
- Delivery readiness change；
- new capability / policy impact。

不显示全量 commit、Agent message 或 CI log。

## 11.2 Need My Attention

- 真正需要 Human Decision；
- 等待 Product Acceptance；
- 无合法 fallback 的异常；
- high-impact stale/conflicted fact。

普通 support issue 不抢占这里。

## 11.3 Continue Working

每个活跃 Goal 显示：

- Current Understanding；
- Current Design / Solution Path；
- Scenario-level Progress；
- current owner/background work；
- main risk/blocker；
- next meaningful product event。

用户点击 Goal 后继续原有 Goal Workspace，而不是重新开 Chat。

---

# 12. Resume：再次进入 Goal

Goal Resume 最低应回答：

1. 我最初要什么；
2. 自我上次查看后发生了什么；
3. 当前理解是否发生变化；
4. 当前设计为什么是这样；
5. 哪些结果已经被 Evidence 支持；
6. 哪些仍在 REWORK / blocked；
7. 下一件有产品意义的事情；
8. 是否需要我做任何事。

一个“继续”按钮本身没有产品价值；HyAgent 应该已经在 Authority 允许范围内连续推进。

---

# 13. Stale / Conflict / Degraded 场景

## 13.1 Source 暂不可用

例如 Git Provider、CI、Device 暂时不可用：

- 标记影响哪些 facts/work/validation；
- 不影响的 Goal 工作继续；
- 恢复后 fresh-read；
- 必要时重新验证。

## 13.2 Fact stale

用户看到：

- stale 的是什么；
- 最后确认时间/来源；
- 哪个 Goal/Decision 依赖它；
- 是否必须在继续前 fresh-read。

## 13.3 Fact conflict

系统展示冲突来源及影响，不直接选择“更新的那份就一定正确”。

需要 Human 时，问题必须聚焦实际业务/产品/Authority 冲突，而不是让 Human 做文件 diff。

---

# 14. Team / Enterprise 的 Onboarding / Resume

规模扩大后继续保持相同主流程，但增加：

- organization Project Template；
- identity / membership；
- inherited policy；
- shared vs local/private fact；
- organization capability；
- remote executor；
- audit / retention；
- enterprise provider bindings。

普通用户仍从 Project → Goal 工作。

Organization Admin 负责配置平台边界，不替用户创建每个 Goal 的工程上下文。

---

# 15. 产品要求候选

本设计建议后续回收主 PRD 的 Candidate Requirement：

- **Project Onboarding 必须形成 Usable Baseline，而不是仅完成连接/配置；**
- **Goal Intake 必须 synthesis-first，不直接 prompt-to-task；**
- **Resume 必须提供 meaningful change digest / cognitive recovery；**
- **Fact 必须具有来源、freshness、confidence、visibility/sensitivity 可解释性；**
- **Policy/Authority 限制必须对用户可解释；**
- **Partial source failure 只阻塞实际依赖范围。**

这些仍为 Owner-derived Candidate，需继续 replay，不自动升为 Human Accepted Requirement。

---

# 16. 下一步

本设计已把角色 Journey Review 的最高优先级 `Project Onboarding / Resume` 展开为完整用户旅程。

Product Mainline 下一段进入：

`Goal Intake → Current Understanding → Design Impact → Human Correction / Impact Reconciliation`

然后再进入 Engineering / Human Takeover。

Internal Architecture 继续 HOLD。