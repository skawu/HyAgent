# HyAgent 宣传素材

本目录存放用于项目 README、业务设计文档、产品介绍和对外说明的视觉素材。

当前素材：

- [`hyagent-product-overview-v1.svg`](hyagent-product-overview-v1.svg)：HyAgent 产品总览宣传图，重点表达 Human → Owner → Executor → Owner Review → Human Acceptance 的端到端工程交付方式，以及领域知识、专业 Skills、工程经验、项目上下文和工具能力。

## 使用位置

当前宣传图已经用于：

- 仓库根 `README.md`；
- `docs/product/README.md` 业务设计入口；
- `docs/product/product-overview.md` 产品概览文档；
- `docs/product/business-functional-design.md` 业务功能设计总文档。

后续业务设计需要新的视觉表达时，优先在本目录增加独立素材，再在正式设计文档中引用，避免图片只存在于聊天或临时附件中。

## 视觉原则

1. 宣传图首先帮助读者一眼理解“产品是做什么的”，不要使用大量生硬矩形框和箭头替代产品表达；
2. 产品宣传素材可以更直观，但内容必须与 `docs/product/` 下正式业务事实一致；
3. Human、Owner、Executor、Review、Acceptance 等稳定业务语义不得因为视觉表达随意改名；
4. 不把尚未通过 Business Design Gate 的技术方案、Candidate 能力或未来设想画成当前既成能力；
5. 精确状态、对象关系和依赖可以继续使用 Mermaid / 表格，宣传图不承担全部详细设计职责；
6. 产品定位、主闭环或适用领域发生正式变化时，应同步更新宣传素材。
