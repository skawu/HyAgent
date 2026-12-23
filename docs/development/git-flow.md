# HyAgent Git-Flow 分支与仓库治理规范

> 生效方式：本规范 PR 合并后生效。2026-12-13 已创建远端 `develop`，起点为当时 `main` 精确提交 `f3c7837fb114749b9b2ba0ff90c9c23be18c897e`。本规范只规定版本控制流程，不授予任何产品工作包编码、合并或发布权限。

## 1. 长期分支

| 分支 | 唯一职责 | 生命周期 |
|---|---|---|
| `main` | 已通过正式验收、可发布的稳定基线 | 长期存在 |
| `develop` | 所有已授权开发成果的集成主线 | 长期存在 |

- `main` 不承载日常开发，不直接提交，不作为普通功能 PR 的目标。
- `develop` 是新功能、缺陷修复、工程治理和文档变更的默认集成目标。
- `develop` 的提交不自动等于产品验收；`main` 的合并必须满足对应发布门禁及 Human 授权。
- 不创建多个长期 develop、integration 或 mainline 分支。

## 2. 短期分支命名及来源

| 类型 | 命名 | 起点 | PR 目标 |
|---|---|---|---|
| 功能/普通缺陷/文档/工程治理 | `feature/<issue>-<short-name>` | `develop` | `develop` |
| 发布准备 | `release/<semver>` | `develop` | `main` |
| 紧急生产修复 | `hotfix/<issue>-<short-name>` | `main` | `main`，随后回合 `develop` |
| 维护旧版本（仅确有长期维护需求） | `support/<semver>` | 对应 release tag | 按单独维护策略 |

示例：
- `feature/155-workbench-integration`
- `feature/149-git-flow-governance`
- `release/0.1.0`
- `hotfix/201-startup-crash`

不再创建新的 `impl/`、`governance/`、`integration/`、`docs/`、`planning/`、`audit/` 顶层分支。任务类型写入分支短名和 PR 标题，统一进入 Git-Flow 生命周期。历史分支不因命名旧而批量重命名。

## 3. 标准流程

### Feature / Bugfix / Docs

1. 从最新 `origin/develop` 创建唯一任务分支。
2. 一个任务/工作包对应一个主要分支；开始前检查无重复活动分支、无重叠文件所有权。
3. 按任务合同提交小而完整的中文提交说明，推荐 Conventional Commit 类型前缀，例如 `feat(wk03): 增加工作区身份绑定`、`fix(desktop): 修复启动失败反馈`、`docs(governance): 明确 Git-Flow`。
4. PR 目标必须为 `develop`，描述包含 Issue/WP、基线 SHA、范围、风险、测试命令/退出码、证据位置、未验证事项。
5. 默认先 Draft；达到独立审查条件后再转 Ready。不得以 PR 创建、任务登记或源码存在冒充验收。
6. Owner 审查、必要整改及适用工作包门禁通过后合入 `develop`。
7. 合并后删除远端 feature 分支和本地分支；删除前确认 PR 已 merged、分支 HEAD 已包含于目标分支、无其他开放 PR/标签/工作区引用。

### Release

1. 从通过集成验收的 `develop` 创建 `release/<semver>`。
2. 仅允许版本号、发布说明、最终缺陷修复和交付打包所需变更。
3. Release PR 合入 `main`；完成独立发布授权后，在 `main` 对应提交创建不可移动的 `v<semver>` tag。
4. 将 release 修复回合 `develop`，随后删除 release 分支。
5. 未通过实机安装、真实业务闭环、恢复、安全负例及发布授权，不得发布。
6. Release 与 Hotfix 均须完成 [版本交付规范](release-delivery.md) 的版本事实、用户文档、制品和独立发布准入；发布后核实实际下载、标签与版本信息，再完成回合。示例分支/标签号不构成已批准产品版本。

### Hotfix

1. 从当前生产 tag 对应的 `main` 创建 `hotfix/<issue>-<short-name>`。
2. 仅修复生产紧急问题，完成独立回归。
3. PR 合入 `main`，经授权创建补丁 tag；同一修复必须回合 `develop`，避免版本分叉。

## 4. PR 与提交纪律

- 普通 PR 只合入 `develop`；只有 Release/Hotfix PR 可以目标 `main`。
- 不直接向 `main` 或 `develop` push；不 force-push 共享分支；不 amend 已被他人基于的公共提交。
- 禁止无依赖说明的 stacked PR。确有依赖时，PR 正文写清依赖 PR、合并顺序和最终回到 `develop` 的方式；上游合入后及时将下游 PR 改为目标 `develop`。
- PR 不应跨越多个工作包；避免一个 PR 同时包含产品实现、无关格式化和大规模重命名。
- 不使用私有仓库 GitHub Actions CI。以受控本地/受管环境的真实命令、退出码和证据进行审查；无证据时标为 NOT_RUN/NOT_VERIFIED。
- Git 分支规则不替代 #149 的正式设计、工作包授权和 G5 门禁，也不改变 #155 的 Windows 试用交付门。

## 5. 分支保护

应在 GitHub 仓库设置中为 `main` 和 `develop` 启用保护：
- 禁止直接 push、force push 和删除；
- 变更仅通过 PR；
- 要求 PR 对话线程解决；主线合并由 Owner 审查；
- `main` 的 Release/Hotfix 还必须具备独立 Human 发布授权；
- 不配置 GitHub Actions required checks（私有 CI 已停用），改由 PR 中引用真实本地验证证据。

若当前协作者结构无法满足强制审批人数，不得用虚假机器人审批；保留 PR-only 与禁止 force-push/删除，采用可用的独立 Owner 审查并记录限制。

## 6. 历史仓库清理规则

清理只处理 Git 引用和 PR 生命周期，不批量删除源码、Issue、Tag 或正式设计资产。

### 可删除分支的必要条件（必须全部满足）

1. 对应 PR 已明确 merged，或该分支无 PR 且已完成独立内容审查；
2. 通过 Git ancestry 证明分支 HEAD 已包含在预期长期分支/其有效后继中；仅 PR 显示 merged 不够，尤其旧 PR 曾合入历史架构分支而非当前 `main`；
3. 没有开放 PR 将其作为 head 或 base；
4. 不是 `main`、`develop`、release/support 长期维护分支、tag 唯一来源或当前工作树/worktree 正在使用的分支；
5. 已记录 branch name、exact SHA、PR/Issue、ancestry 结果及删除回执。

任一条件未知，一律保留。关闭但未合并、被 supersede、含独有代码或仅作为旧 PR base 的分支，先归档审查，不删除。

## 7. 2026-12-13 初始迁移状态

- `develop` 已从 `main` 的 `f3c7837fb114749b9b2ba0ff90c9c23be18c897e` 创建；不改变默认分支 `main`。
- 已将 #190、#158、#157、#152、#154 的 PR base 从 `main` 调整为 `develop`。调整前后 base SHA 相同，未改变这些 PR 的差异基线。
- #156 暂时仍以 #154 为 base，是一个有明确依赖的 stacked PR；待 #154 完成审查/合并后，应把 #156 更新到 `develop` 并核对差异。
- #32、#137、#142 三个长期未更新的旧路线 Draft PR 已关闭并保留各自分支，不删除其历史代码。
- 当前活动 PR：#191（本 Git-Flow 规范）、#190、#158、#157、#152、#156、#154。PR #157/#158/#190 为设计/文档候选；PR #152/#154/#156 仍受各自工作包及 #149/#155 门禁约束。
- 远端分支快照为 44 个（含 main/develop）；API 对全部分支均返回 `protected=false`，仓库 rulesets 为空。保护详情读取受到集成权限限制，Local Owner 必须用具备管理员权限的 `gh` 再核验并配置。
- 20 个历史分支的 HEAD 已通过 GitHub compare 证明是其历史目标分支 `docs/hyagent-architecture-design-v1` 的祖先，且对应 PR 已合并。它们可列为**远端删除候选**，但仍须 Local Owner 在本地确认无活动 worktree、无本地独有提交、无开放 PR 引用后执行并回报：
  - #147 `docs/audit-20261022-cloud-local-owner-remediation`
  - #141 `governance/91-workbench-wails2-performance-gate-20261010`
  - #140 `governance/91-v1-standalone-workbench-human-gate-20261010`
  - #139 `governance/91-ui-platform-candidate-evidence-20261009`
  - #138 `governance/92-qt-oss-human-supersession-20261009`
  - #136 `governance/86-p0a-08-current-state-20261009`
  - #135 `impl/p0a-07-mcp-interop-protocol-refresh`
  - #134 `governance/86-p0a-07-current-state-20261009`
  - #133 `impl/p0a-06-provider-router-runtime-binding`
  - #132 `governance/86-wbs-v2-plan-drift-reconciliation-20261008`
  - #131 `governance/86-after-125-scoped-integration`
  - #129 `governance/86-mainline-state-reconciliation-20261008`
  - #128 `governance/126-ads-scratch-design`
  - #127 `governance/workspace-hygiene-evidence-20261008`
  - #125 `impl/p0a-06-native-agent-loop`
  - #124 `impl/p0a-05-responsibility-attribution`
  - #123 `impl/p0a-04-requirement-realization`
  - #122 `impl/p0a-03-goal-guard-slice2`
  - #120 `impl/p0a-02-goal-guard-v1`
  - #118 `integration/p0a-02-semantic-fact-repository-v11-refresh`
- #3 `docs/hyagent-target-baseline` 和 #18 `docs/hyagent-business-design-v1` 虽对应 PR 显示 merged，但 compare 与当前 main 为 diverged，含未证明已进入 main 的历史提交，必须保留。
- #110/#94/#16/#15 等关闭但未合并的分支，以及 #32/#137/#142 对应的旧路线分支，必须保留供历史审查；#137/#142 PR 已关闭但代码分支仍存在。
- `impl/p0a-02-semantic-fact-repository-code/core/exec/work` 四个分支指向相同 SHA `09434f69e393234112ecaa554596415d66099c53`。可保留一个作为唯一历史引用，其余三个仅在确认无工作区和 PR 引用后删除。
- `audit/ads-m0-001-huayan-portability`、`feature/wk03-validation-20261123` 等没有已确认终态的分支，先保留并审查，不凭名称/年龄删除。
