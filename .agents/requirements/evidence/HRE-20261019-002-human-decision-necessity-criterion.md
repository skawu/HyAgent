# HRE-20261019-002 — Human 质询「哪些决策必须由 Human 决定」，并认可决定必要性判据

- Evidence ID: `HRE-20261019-002`
- Date: 2026-10-19
- Type: Human Product/Governance Requirement Statement
- Status: ACTIVE / CRITERION APPROVED
- Source: 本地 Owner 接手会话中的直接 Human 提问与回复
- Scope: HyAgent 治理内核（Human Authority / Owner 自主执行边界）、#91 当前待办的升级必要性判定

## Raw Human input (verbatim)

第一次提问：

> 使用HyAgent进行开发，这些需要Human决策的必要性是什么？

Owner 回答后：

> 认可，继续工作

## Context

- Owner 在该轮把「安装 Go、清理 worktree 元数据、发布 #91 记录」等本地可逆执行动作列为 Human 选择题，Human 因此质询这些 Human 决策的必要性。
- Owner 给出判据：只有会改变已接受事实、改变授权边界、形成对外不可逆或法律承诺、占用 Human 独占资源、或属于无技术真值的价值取舍时，才必须升级 Human；其余由 Owner 直接决定并报告。
- Human 回复「认可」，即认可该判据作为后续工作口径（判据文本本体是 Owner 分析，见 `.agents/requirements/analysis/decision-necessity-v1.md`）。

## Authority and boundary

- 本条只确立「决定必要性」的判定口径，不修改任何已接受的 Product / Architecture / Technology 语义，也不削弱既有验收门。
- 「认可判据」不等于授权 Owner 自行改变验收标准、授权边界或对外承诺；那五类判据本身仍要求 Human Authority。
- 具体执行留痕：8 h、4C/8GB、WebView2 缺失分支属于**资源/设备可用性**，不再作为「待 Human 决策」；Owner 获得窗口后可直接排期，并仍以真实证据报告。
