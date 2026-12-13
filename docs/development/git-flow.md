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
- 既有 PR 的 base/head 暂不批量重写，以免改变差异、堆叠依赖或授权边界；由 Local Owner 按本规范逐项提出迁移方案。
- 现存旧前缀分支全部视为历史引用；先盘点、证明可删再删除。
- GitHub API 当前返回 42 个分支（含 main），全部显示 `protected=false`；仓库 rulesets 返回空列表。分支保护详情读取受到集成权限限制，必须由具备管理员权限的本地 `gh` 再核验和配置。
- 当前 PR #32/#137/#142 是旧路线开放 Draft；PR #152/#154/#156/#157/#158/#190 属于当前候选或受控工作。不得只按日期删除；需结合最新 #149/#155 权威决定处置。
