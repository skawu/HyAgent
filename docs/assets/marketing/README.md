# HyAgent 宣传素材

本目录存放用于项目 README、产品设计文档、产品介绍和对外说明的视觉与视频素材。

## 当前视觉素材

- [`hyagent-product-overview-v1.svg`](hyagent-product-overview-v1.svg)：HyAgent 产品总览宣传图，重点表达产品定位、Human → Owner → Executor → Owner Review → Human Acceptance 的端到端工程交付方式，以及领域知识、专业 Skills、工程经验、项目上下文和工具能力。
- [`hyagent-demand-to-delivery-v1.svg`](hyagent-demand-to-delivery-v1.svg)：《从一句需求到可验收产品结果》产品场景图，重点表达需求理解、设计综合、专业执行、工程审查、返工和最终验收。
- [`hyagent-user-operating-environment-v1.svg`](hyagent-user-operating-environment-v1.svg)：用户使用环境，说明 Human、HyAgent Engineering Workspace 与真实工程环境之间的关系。
- [`hyagent-user-journey-v1.svg`](hyagent-user-journey-v1.svg)：Human 使用旅程，说明“说目标 → 看理解 → 让系统推进 → 做关键决定 → 体验并验收”。
- [`hyagent-agent-difference-v1.svg`](hyagent-agent-difference-v1.svg)：谨慎说明 HyAgent 与聊天式 / 任务式 Agent 的产品工作方式差异，不对具体竞品做夸张对比。
- [`hyagent-decision-center-v1.svg`](hyagent-decision-center-v1.svg)：Decision Center 概念界面，说明什么问题才值得主动打断 Human。

## 产品宣传视频 V1

视频源资产位于：

[`video/hyagent-promo-video-v1/`](video/hyagent-promo-video-v1/)

其中包含：

- 中文旁白原稿；
- 字幕；
- 确定性 FFmpeg 渲染脚本；
- 视频内容与验收说明。

GitHub Actions 构建入口：

`.github/workflows/build-hyagent-promo-video.yml`

正式目标是：

`GitHub 产品设计事实 → 可审查宣传素材 → 确定性渲染 → MP4 artifact`

当前 GitHub Actions Runner 未实际启动的问题由 #34 单独跟踪。在该基础设施问题关闭前，不把本地渲染成功误写成 GitHub CI PASS。

## 使用位置

产品总览图当前用于：

- 仓库根 `README.md`；
- `docs/product/product-overview.md`；
- 相关产品设计入口。

“从一句需求到可验收产品结果”场景图当前用于：

- `docs/product/README.md` 产品设计入口；
- 《HyAgent 产品设计文档 V1》Review Candidate。

用户态环境、Journey、Agent 差异与 Decision Center 素材用于：

- 用户态产品设计；
- 宣传视频；
- 后续高保真 Workspace 原型。

后续产品设计需要新的视觉表达时，优先在本目录增加独立素材，再在正式设计文档中引用，避免图片或视频只存在于聊天或临时附件中。

## 视觉与视频原则

1. 宣传素材首先帮助读者一眼理解“产品是做什么的”，不要使用大量生硬矩形框和箭头替代产品表达；
2. 产品宣传素材可以更直观，但内容必须与 `docs/product/` 下正式产品事实一致；
3. Human、负责人、执行者、Review、Acceptance 等稳定业务语义不得因为视觉表达随意改名；
4. 不把尚未实现或尚未通过设计 Gate 的能力包装成当前既成能力；目标产品形态演示必须明确标识；
5. 不使用无法验证的效率倍数、自动化比例或“全自动开发”等夸张表述；
6. 与其他 Agent 的差异只从产品工作方式、责任模型和工程闭环解释，不贬低具体竞品；
7. 精确状态、对象关系和依赖可以继续使用 Mermaid / 表格，宣传素材不承担全部详细设计职责；
8. 产品定位、主闭环或适用领域发生正式变化时，应同步更新宣传素材；
9. Human-facing 视觉与旁白中文为主，必要英文只用于品牌、代码标识或业内通用短语；
10. 视觉素材必须服务于产品理解，而不是为了“科技感”堆砌 Agent、机器人、脑图和发光线条。
