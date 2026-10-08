# ADS AI 开发临时资产治理 — Owner Requirements Analysis V1

> 状态：OWNER ANALYSIS / PROPOSED，非新 Human Authority、非 Product Requirement。
> Issue：#126；原始 Human Evidence：HRE-20261008-001/002/003（已随 PR #127 合并）。
> 权威：仓库根 `AGENTS.md`、`.agents/README.md`；工程执行基线见 `docs/implementation/execution-contract-v1.md` 和 `result-evidence-contract-v1.md`。冲突时上游优先。

## 1. 原始问题与确认边界

- HRE-001：Human 发现本地 Agent 创建的 `fixal*.py`、`fixb*.py` 等文件散落在 VS Code 物理工作区；单纯报告 Git worktree clean 不能证明 AI 过程产物已收口。
- HRE-002：Human 明确纠正：**Git 管理项目代码；ADS 管理 AI 开发**。AI 开发临时文件必须进入工作区指定目录并及时清理；持续需要的可以保留；长期需要的评估是否内置 HyAgent。
- HRE-003：**远程 Owner Agent 也必须执行 ADS 规范**，不是只约束本地 Executor。
- 截图不证明单个文件的创建者、当前是否被使用、实际绝对路径、是否安全删除；这些需本地只读清单查明。

## 2. Owner 责任解释（与 Raw Evidence 分离）

1. **对象而非位置决定归属**：Git 管代码、版本和正式项目资产；ADS 管由其控制的 AI 开发步骤生成的过程性脚本、调试探针、中间数据、执行日志等资产；IDE、第三方、用户及 toolchain 的文件不因位于同一目录而被 ADS 接管。
2. **同一执行既可能修改 Git 代码，也可能产生 ADS Scratch**：两种治理并行，验证分别给出 `GitWorkingTreeStatus` 与 `ADSScratchStatus`。前者不能替代后者。
3. **专用目录为硬约束**：新生成的 ADS-owned 临时文件必须进入受控 scratch namespace；脚本/日志/产物可分目录，但不应在物理 workspace 顶层或项目源码目录乱放。只允许真实 Execution 所绑定的目录，不从工作目录字符串猜测。
4. **按生命周期管理，而非定时全删**：正常结束且取证完成后删除不再需要的 `TEMPORARY`；跨任务持续使用须声明 `RETAINED`、所有者、保留理由及解除条件；反复/长期复用须进入 `REUSABLE_CANDIDATE` 评估。状态不明、文件被使用、存在审计依赖时禁止清理。
5. **长期复用不意味着直接进入 HyAgent Core**：先区分项目特有脚本、通用 ADS 开发工具、值得正式产品化的 HyAgent 能力；分别由项目或相应层维护，要求价值、接口、测试和责任证据。
6. **远程 Agent 同样遵循执行治理**：其可写工作区如果可用于产生临时文件，必须有合规 scratch binding；只通过 GitHub 连接器写 Issue/PR/文档的行为是受控仓库操作，仍须按 Owner authority 范围与结果真实性审计，不能虚报为本地 Agent 已接单或已完成测试。远程无法访问 Windows 主机时不声称已扫描或清理主机。
7. **不增加没有价值的独立子系统**：这是通用 ADS execution governance 的约束，可复用现有执行契约、Result Evidence、conformance；不从其存在推导通用文件管理器、toolchain installer、IDE 管理器或无关产品开发。

## 3. 需求分解与验收语义

| ID | Requirement analysis | 必需负向证据 |
|---|---|---|
| ADS-SCRATCH-001 | 前置阶段登记物理 WorkspaceRoot、Git RepoRoot、ADS ScratchRoot 和执行 ID；分别建模，不互相推断 | Git clean、父 workspace 中仍散落 ADS-owned 文件：不能宣称 ADS clean |
| ADS-SCRATCH-002 | 所有新增 ADS-owned scratch 被约束到 execution 专用目录；对越界写入 fail closed | 文件路径跳出根目录、Windows junction/symlink、相对路径穿越 |
| ADS-SCRATCH-003 | 记录每项 scratch 的所属 Execution、用途、当前状态、是否被引用、清理责任和保留期限/事件 | 无 provenance 或 UNKNOWN_OWNER 不得自动删 |
| ADS-SCRATCH-004 | 结束/中断/重启时安全回收；先保留必要 Evidence；清理前检查仍在运行的句柄/任务与恢复依赖 | 中断后复用旧目录、误删活动文件、删除唯一 Evidence |
| ADS-SCRATCH-005 | 非短期使用需可解释的 RETAINED；长期复用按边界进入 capability assessment，不自动产品化 | 仅因使用多次便自动写入 HyAgent Core |
| ADS-SCRATCH-006 | Postflight 独立给出 ADS status（CLEAN/RETAINED_WITH_REASON/REUSABLE_CANDIDATE/IN_USE/UNKNOWN_OWNER/CLEANUP_FAILED） | 未解释残留仍报告 CLEAN |
| ADS-SCRATCH-007 | 所有 Agent 角色和运行通道受相同规则约束；不同主机根目录由 Provider/Executor binding 指定 | 远程没有本地能力却宣称已清理 Windows；Issue packet 当作本地 dispatch |
| ADS-SCRATCH-008 | ADS 管理的临时资产只经既有 Owner Review / execution contract lifecycle 收口，保留不可变证据 | 删除之后无法解释发生过什么，或使用 PASS 直接替代 Owner Acceptance |

## 4. 接受的兼容性边界

- `AGENTS.md` 仍为 canonical；`docs/implementation/execution-contract-v1.md`、`result-evidence-contract-v1.md` 及机器可读 Schema 是投影，不可另起第二 Authority。
- 旧 v1 artifact 不能被悄悄放宽；若新增强制字段构成 breaking change，应按既有版本规则提出 v2，保留历史 v1 读取与新执行的明确选择边界。
- `.agents/` 是事实治理根，不是临时目录；不因为本需求创建并行 `.agents` Schema。
- `#108` 的 environment prerequisite != HyAgent-owned toolchain subsystem 原则继续生效。
- `#88` 自有 P0 Native Agent Loop 实现/验收独立，不把本治理需求写成其补丁或阻断其已经准入的定向修复。

## 5. Owner 建议的实施顺序

1. 本分析与狭义设计文档完成并 Review（不代表机制已经落地）。
2. 按 #126 scope 在已有 Execution Contract / Result-Evidence validator 层增加受控 scratch binding 与结果状态，连同最小可执行拦截器、清理器及负向 conformance；**本地**验证。
3. 对历史 `fixal*.py` / `fixb*.py` 做只读清单和所有权归类；只清理已确认为 ADS-owned、不会影响活动工作或 Evidence 的文件。
4. Owner 检查源代码 / 测试 / cleanup before-after 证据后再决定 Engineering Acceptance；避免以一轮脚本整理冒充规则已经生效。

## 6. Stop / Human escalation

目录归属、权限、证据无法判断 → 保留文件并报告 `UNKNOWN_OWNER` / `IN_USE`；不自动清理。需要不可逆删除未知 Human 资产或已有 Authority 相互冲突时才升级 Human 决策。例行目录规范、状态分类和确定性测试不构成 Human 继续按钮。
