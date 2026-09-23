# HyAgent Desktop 产品宣传 / 演示视频 V3

> 状态：HUMAN REVIEW BUILD  
> 产品基线：`docs/product/desktop-usage-gate-v1.md` — PASS CANDIDATE  
> 正式脚本：`docs/assets/marketing/hyagent-promo-video-v3-desktop-script.md`

本目录记录 HyAgent Desktop V3 产品演示视频的正式制作输入、旁白、字幕和复现约束。

## 1. 视频性质

V3 是**动态产品演示 / 宣传视频**，不是静态图轮播。

画面必须来自已经进入 Desktop Usage Gate 的正式产品原型：

- Home / Desktop Identity；
- Project Onboarding；
- Workbench V2 Goal / Design；
- Engineering / Build FAIL → Owner REWORK → PASS；
- High-value Human Decision；
- Huayan Designer Target Product Delivery；
- Background Continuity；
- HyRemoteView Diagnosis；
- Multi-window / Detached Preview；
- Team 双 Desktop + Local Runtime + Optional Shared Service；
- Ordinary Agent vs HyAgent 产品心智收束。

所有视觉源位于：

`docs/assets/prototype/desktop/`

## 2. 产品红线

必须持续显示或在结尾明确：

> `产品设计概念演示 · 目标产品形态 · 不代表所有能力已实现`

不得宣传：

- 完全无人值守研发；
- 不需要工程师；
- 所有问题自动修复；
- N 倍效率；
- 零错误；
- Agent 可以自主改变产品方向；
- 目标产品原型已经作为正式发布版本实现。

## 3. 用户态事实

V3 必须与以下正式产品决策一致：

> **Desktop-first Engineering Workspace + Local Background Runtime + Team/Enterprise Optional Shared Service。**

不得出现 Web-first 主工作面。

Chat 只作为 Context / Assistant，不能回到整个产品中心。

## 4. 时轴

Review Build 总时长：218 秒。

| 区间 | 主题 |
| --- | --- |
| 00:00–00:12 | Desktop-first / Home |
| 00:12–00:30 | Project Onboarding |
| 00:30–00:56 | Requirement → Workbench V2 Design |
| 00:56–01:22 | Engineering / REWORK |
| 01:22–01:42 | Human Decision |
| 01:42–02:08 | Huayan Target Product Delivery |
| 02:08–02:26 | Background Continuity |
| 02:26–02:44 | HyRemoteView Diagnosis |
| 02:44–03:00 | Multi-window / Preview |
| 03:00–03:18 | Team Desktop Collaboration |
| 03:18–03:38 | HyAgent vs ordinary Agent / closing |

## 5. 音频

正式旁白文本：`narration.zh-CN.txt`

字幕：`subtitles.zh-CN.srt`

产品 Review Build 使用中文讲解。正式发布阶段可以替换更自然的专业中文配音，但不得改变脚本中的产品事实和能力边界。

Runway 已生成过一份专业中文旁白候选：

- Asset title：`HyAgent Desktop 宣传视频 V3 中文旁白`
- Asset ID：`a36cc277-2f84-41ff-ae6e-1e4957eacb38`
- Voice：Leslie
- Model：`eleven_multilingual_v2`
- Language：zh

仓库不记录临时签名下载 URL。

## 6. Review Build 技术参数

- 1920×1080；
- H.264 / AAC；
- 约 218 秒；
- 中文讲解 + 烧录字幕；
- 动态 UI 状态，不使用单纯静态 SVG 顺序拼接作为最终内容。

## 7. GitHub 二进制交付说明

当前 GitHub connector 可以提交文本/原型源文件，但不提供任意二进制 Release Asset 上传动作；历史 GitHub Actions 视频构建还存在 runner 在分配前失败的问题（见 #34）。

因此当前正式事实由本目录、动态原型源、脚本、字幕和产品 Gate 保证；Human Review MP4 作为会话交付文件提供。GitHub Actions / Release Asset 恢复后，应把同一构建输出发布为仓库可下载 artifact，不允许重新制作第二套内容。
