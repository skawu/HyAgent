# HyAgent Desktop 高保真原型 V1

> 状态：ACTIVE / P0  
> 产品形态：DESKTOP-FIRST  
> 上游：`docs/product/hyagent-desktop-product-design-v1.md`

本目录只存放与最终 HyAgent Desktop 产品形态一致的用户态视觉与交互原型。

## V1 工作面

1. `hyagent-desktop-home-v1.svg`：桌面首页 / 项目 / Goal 总览；
2. `hyagent-desktop-goal-design-v1.svg`：Goal + Current Understanding + Design Baseline；
3. `hyagent-desktop-engineering-v1.svg`：工程下钻 / Build / Test / Evidence / Assistant；
4. `hyagent-desktop-delivery-v1.svg`：真实结果预览 + Human Acceptance。

## 视觉原则

- 1920×1080；
- 明确是桌面应用，不伪装成浏览器；
- 现代专业软件工程工作台风格；
- Project / Goal 是中心，Chat 是辅助；
- 顶部保留桌面窗口语义、Project / Goal Context、Background 状态；
- 左侧 Activity Rail + Project Tree；
- 中间 Main Workbench；
- 右侧 Context / Assistant；
- 底部 Engineering Panel；
- 信息密度允许高于普通 Web SaaS，但必须有层级；
- 不把 Task / Agent / Worker 放在 Human 首页中心；
- 不使用“AI 智能度”“自动完成率”等虚假指标；
- 原型中的 Feature/Build/Decision/Delivery 内容全部来自 HyAgent 已定义产品场景。

## Motion Prototype 要求

后续动画只能基于这些正式工作面演进，不再临时为宣传视频另画一套 UI。

必须演示：

`OS Desktop → HyAgent Desktop → Project → Goal/Design → Engineering REWORK → Decision → Delivery → Acceptance → Close Window / Background Continue → Reopen Restore`
