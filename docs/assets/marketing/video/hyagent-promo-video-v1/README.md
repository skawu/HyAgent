# HyAgent 产品宣传视频 V1

> 状态：产品设计宣传素材 / 目标形态演示  
> 目的：让 Human、潜在用户和工程团队在不阅读全部设计文档的情况下，理解 HyAgent 的使用方式、与聊天式/任务式 Agent 的差异，以及从需求到最终验收的产品闭环。

## 内容原则

视频只表达已经进入 HyAgent 产品设计基线的目标产品形态，不把 Candidate 技术方案、未来设想或尚未设计的能力包装成当前既成事实。

画面全程标记“产品设计概念演示 · 目标产品形态”，避免把概念 UI 误解为当前已发布版本。

## 视频重点

1. HyAgent 不是超级 Chat，也不是让 Human 管理更多 Agent；
2. Project 是长期工程环境，Goal 是 Human 的工作中心；
3. 先保留原始需求并形成当前理解、用户场景和 Design Baseline，再进入工程执行；
4. Human 默认看完整用户场景的推进，普通失败和 REWORK 由负责人持续闭环；
5. Decision Center 只承载真正影响产品、架构、安全或最终验收的决策；
6. 最后先展示真实产品/设备/Demo/运行结果，再展示工程 Evidence 和限制，由 Human 最终验收。

## 素材来源

画面直接使用项目中的正式产品视觉：

- `../../hyagent-agent-difference-v1.svg`
- `../../hyagent-user-operating-environment-v1.svg`
- `../../hyagent-user-journey-v1.svg`
- `../../hyagent-demand-to-delivery-v1.svg`
- `../../hyagent-decision-center-v1.svg`
- `../../hyagent-product-overview-v1.svg`

旁白与字幕：

- `narration.zh-CN.txt`
- `subtitles.srt`

构建入口：

- `render.sh`
- `.github/workflows/build-hyagent-promo-video.yml`

## 交付方式

GitHub Actions 会生成 `HyAgent-product-promo-v1.mp4` 并作为 workflow artifact 保存。视频文件不直接提交到 Git 历史，避免仓库被大二进制文件长期膨胀；正式视频仍由 GitHub 构建、保存和下载。

## 验收标准

视频通过前至少满足：

- 产品定位、用户态工作方式与当前产品设计一致；
- 不声称当前版本已经实现全部目标 UI；
- 不通过夸张数字或无法验证的效率提升宣传产品；
- 不贬低具体竞争产品，只解释产品工作方式差异；
- Human 看完后能够说明 Project / Goal / Design / Decision / Delivery 的核心心智；
- 中文旁白清晰，Human-facing 文案中文为主；
- 所有画面和旁白源文件在 GitHub 可追溯、可重建。
