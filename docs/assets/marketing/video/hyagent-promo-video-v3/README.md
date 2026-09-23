# HyAgent Desktop 产品宣传 / 演示视频 V3.1

> 状态：**HUMAN REVIEW BUILD / RENDERED / QC PASSED**  
> 产品基线：`docs/product/desktop-usage-gate-v1.md` — PASS CANDIDATE  
> 正式脚本：`narration.zh-CN.txt`  
> 正式字幕：`subtitles.zh-CN.srt`

V3.1 是用于 Human Desktop Usage Review 的正式动态产品演示视频基线。

它不是静态图片轮播，也不是为了宣传临时发明的一套 UI。视频只复用已经进入 Desktop Usage Gate 的 HyAgent Desktop 用户态原型和已确认工作方式。

## 1. 视频表达目标

让第一次接触 HyAgent 的 Human / 用户在约 140 秒内看清四件事：

1. HyAgent 的正式入口是 **Desktop 工作台**，不是 Web Chat；
2. 用户围绕 `Project / Goal / Design / Engineering / Decision / Delivery` 工作；
3. 普通工程失败由负责人继续组织 REWORK，Human 不是“继续”按钮；
4. 最终回到真实产品 / 设备 / Runtime 结果，由 Human 完成最终验收。

## 2. 用户态产品事实

视频必须持续与以下产品决策一致：

> **Desktop-first Engineering Workspace + Local Background Runtime + Team/Enterprise Optional Shared Service。**

产品体验约束：

- Chat 只作为输入、解释和上下文辅助，不占据产品中心；
- Local 模式不要求中央 HyAgent Server；
- 本地源码、构建、设备和凭证可以留在本机；
- 主窗口关闭后，已授权后台工作可以继续；
- Team/Enterprise 增加 Shared Service 时，正式用户入口仍然是 Desktop；
- Delivery 优先展示真实产品 / 设备 / Runtime 结果，而不是 Task 数量；
- 不宣传无人研发、全部自动修复或无法证明的效率倍数。

## 3. V3.1 正式时轴

总时长：**140 秒**。

| 区间 | 画面 / 产品事实 |
| --- | --- |
| 00:00–00:07.36 | HyAgent Desktop / Home：工作台而不是 Chat |
| 00:07.36–00:22.72 | Project Onboarding：本地 Project、Toolchain、Build/Test/Device、安全边界 |
| 00:22.72–00:41.28 | Goal / Requirement → Current Understanding → Design Baseline |
| 00:41.28–00:56.16 | Engineering：Build/Test/Evidence、普通 FAIL → Owner REWORK → PASS |
| 00:56.16–01:05.76 | Decision Center：只有产品/兼容/架构/风险边界才请求 Human |
| 01:05.76–01:21.12 | Delivery：先看真实 Huayan Designer 结果，再做最终验收 |
| 01:21.12–01:38.40 | Background Continuity：关闭窗口后继续，重新打开恢复 Goal / Design / Evidence |
| 01:38.40–01:48.48 | Multi-window / Team Desktop：Desktop 仍是正式入口，本地 Runtime 保留工程能力 |
| 01:48.48–01:59.20 | Ordinary Agent vs HyAgent：Session / Prompt / Task 与长期 Project / Goal 的区别 |
| 01:59.20–02:12.64 | HyAgent 产品力收束：持续负责人、真实 Engineering、Decision、Delivery |
| 02:12.64–02:20.00 | Human 角色收束：目标、取舍、最终验收 |

## 4. Review Build 技术参数

当前 Human Review 交付文件：

- 1920×1080；
- H.264 / AAC；
- 140 秒；
- 中文旁白；
- 中文硬字幕版用于直接 Review；
- 另有软字幕 MP4 交付版；
- 主体画面为真实动态 Desktop 原型录制和状态变化；
- 结尾对比与收束使用 Motion Graphic，不冒充产品可操作界面。

本轮本地交付文件校验：

- `HyAgent_Desktop_产品演示宣传视频_V3.1_硬字幕版.mp4`
- 大小：8,332,418 bytes
- SHA-256：`9722a85e0cf000761d5914d339b85c71130d90bbd2c30b3718219ffa73e693f3`

软字幕交付版：

- `HyAgent_Desktop_产品演示宣传视频_V3.1_交付版.mp4`
- SHA-256：`c4dd7ba5a8ed6b9407d20a709af430006f3d6a2460fdfcdfa556ace58a8af421`

## 5. 本轮 QC

抽帧复审覆盖以下时间点：

`00:05 / 00:15 / 00:30 / 00:45 / 01:00 / 01:10 / 01:25 / 01:42 / 01:53 / 02:05 / 02:15`

检查结论：

- 没有 Browser-first / Web-first 主工作面；
- Home、Onboarding、Goal、Engineering、Decision、Delivery、Background、Multi-window/Team 均按旁白时段出现；
- Engineering 普通失败没有错误升级 Human；
- Decision 明确属于真正产品取舍；
- Delivery 显示真实 Target Product Preview；
- Background Continuity 可见；
- 视频末尾明确说明 HyAgent 与 Session/Prompt/Task 型 Agent 的产品心智差异；
- 没有出现“完全自动研发”“无人开发”“N 倍效率”等夸张承诺。

## 6. 产品红线

必须保持：

> `目标产品形态 · 动态演示`

不得宣传：

- 完全无人值守研发；
- 不需要工程师 / Human；
- 所有失败都能自动修复；
- Agent 可以自主改变产品方向；
- 当前目标产品原型已经全部作为正式版本发布；
- 不受安全、权限、项目事实和设备边界限制。

## 7. GitHub 二进制交付说明

GitHub 中保存视频的产品基线、动态原型源、旁白、字幕、时间轴、QC 与复现约束。

当前 connector 不提供任意二进制 Release Asset 上传；历史 Actions 视频构建仍存在 runner 分配前失败问题（#34）。因此 Human Review MP4 通过会话交付，仓库记录其 SHA-256 以绑定到同一设计事实。

GitHub Actions / Release Asset 恢复后，应发布同一构建输出，不允许为了“上传方便”重新制作第二套产品 UI 或第二套产品叙事。
