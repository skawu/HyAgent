# HyAgent 宣传素材

本目录存放用于项目 README、产品设计文档、产品介绍和对外说明的视觉素材。

当前素材：

- [`hyagent-product-overview-v1.svg`](hyagent-product-overview-v1.svg)：HyAgent 产品总览宣传图，重点表达产品定位、Human → Owner → Executor → Owner Review → Human Acceptance 的端到端工程交付方式，以及领域知识、专业 Skills、工程经验、项目上下文和工具能力。
- [`hyagent-demand-to-delivery-v1.svg`](hyagent-demand-to-delivery-v1.svg)：《从一句需求到可验收产品结果》产品场景图，重点表达需求理解、设计综合、专业执行、工程审查、返工和最终验收，避免外部读者把 HyAgent 误解为单纯的多 Agent 工作流平台。

## 使用位置

产品总览图当前用于：

- 仓库根 `README.md`；
- `docs/product/product-overview.md`；
- 相关产品设计入口。

“从一句需求到可验收产品结果”场景图当前用于：

- `docs/product/README.md` 产品设计入口；
- 后续《HyAgent 产品设计文档 V1》正式 Review Candidate。

后续产品设计需要新的视觉表达时，优先在本目录增加独立素材，再在正式设计文档中引用，避免图片只存在于聊天或临时附件中。

## 视觉原则

1. 宣传图首先帮助读者一眼理解“产品是做什么的”，不要使用大量生硬矩形框和箭头替代产品表达；
2. 产品宣传素材可以更直观，但内容必须与 `docs/product/` 下正式产品事实一致；
3. Human、负责人、执行者、Review、Acceptance 等稳定业务语义不得因为视觉表达随意改名；
4. 不把尚未通过产品设计 Gate 的技术方案、Candidate 能力或未来设想画成当前既成能力；
5. 精确状态、对象关系和依赖可以继续使用 Mermaid / 表格，宣传图不承担全部详细设计职责；
6. 产品定位、主闭环或适用领域发生正式变化时，应同步更新宣传素材；
7. 视觉素材中文为主，必要英文只用于品牌、代码标识或业内通用短语；
8. 视觉素材必须服务于产品理解，而不是为了“科技感”堆砌 Agent、机器人、脑图和发光线条。
