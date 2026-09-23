# HyAgent Project Onboarding 用户体验设计 V1

> 状态：P0 / CANDIDATE  
> 目的：定义一个真实项目第一次进入 HyAgent 时，用户最少要做什么、HyAgent 应主动发现什么、什么时候需要确认，以及接入完成后用户得到什么。

---

## 1. Onboarding 的产品目标

Project Onboarding 不是“配置一个复杂平台”，而是让 HyAgent 获得足够事实开始承担负责人责任。

用户的理想感受应该是：

> **把项目交给 HyAgent 看一遍，确认几个真正重要的事实，然后就可以直接开始说需求。**

而不是：

> “请先填 30 个字段、选 12 个 Agent、配置一堆 Prompt 和工作流。”

---

## 2. 四种进入方式

### 2.1 打开本地项目

适合个人开发者、本地源码敏感项目、设备开发项目。

用户选择：

- 本地目录；
- 可选项目名称；
- 是否允许外部模型看到源码。

HyAgent 主动分析源码、文档、构建、测试和项目结构。

### 2.2 连接代码托管项目

适合 GitHub / GitLab 等项目。

用户选择：

- Provider；
- Repository / Project；
- 当前希望参与的分支或版本范围。

HyAgent 主动发现 repo topology、CI、Issue/PR、docs、branch/release 信息。

### 2.3 加入团队已有 Project

用户不是创建项目，而是加入已存在的 HyAgent Project。

用户默认继承：

- Project identity；
- current Design / ADR；
- accepted Rules；
- Goal / Slice；
- shared Domain/Skill；
- organization policy。

只需要补充自己的本地能力，例如：

- local checkout；
- device access；
- local build environment；
- local-only secrets。

### 2.4 从已有项目资料创建

如果还没有完整代码仓库，用户可以先提供：

- 产品文档；
- 原型；
- 需求文档；
- 架构说明；
- 示例代码；
- 设备资料。

HyAgent 先建立 Product / Project Intelligence，再逐步补齐代码和执行环境。

---

## 3. Onboarding 不做传统向导式“填表”

建议采用**渐进式项目理解**。

界面分成三个区域：

### 左侧：HyAgent 已发现

例如：

- Qt 6.8 / C++17；
- CMake；
- Designer / Runtime 两个主要模块；
- GitHub Repository；
- 3 个主要 build preset；
- Linux / Windows；
- docs/architecture 中存在 ADR；
- 当前默认 branch；
- 项目包含设备端目录。

### 中间：需要确认

只出现高影响且无法可靠推导的项目事实。

例如：

- 当前正式开发分支到底是 `main` 还是 `develop`；
- 某旧架构文档是否已失效；
- 本地源码是否允许发送到外部模型；
- 设备操作是否允许自动执行；
- 哪个 build target 才是正式产品构建。

### 右侧：以后再补

低优先级 Unknown 不阻塞用户开始使用。

例如：

- 某个历史模块负责人；
- 非当前 Slice 的旧构建环境；
- 暂时不用的设备类型。

---

## 4. 第一步：项目身份

用户至少需要明确：

- 项目名称；
- 这是已有项目还是新项目；
- 项目主要入口在哪里；
- 当前希望 HyAgent 服务的范围。

例如：

> “这是 Huayan，先服务 Designer/Runtime 的产品设计和开发，不处理公司其他仓库。”

HyAgent 将这句话理解成 Project Scope，而不是自由文本备注。

---

## 5. 第二步：自动发现

HyAgent 自动扫描/读取可访问资料，形成 Candidate Facts。

重点不是“扫得越多越好”，而是优先发现后续负责人工作真正需要的事实。

### 产品与设计

- README；
- docs/product；
- docs/architecture；
- ADR；
- release notes；
- screenshots / prototypes。

### 源码与模块

- repo topology；
- module boundary；
- language / framework；
- dependency；
- generated code；
- third_party。

### 构建与测试

- build system；
- build commands；
- presets；
- test commands；
- CI；
- validation scripts。

### Runtime / Device

- deployment targets；
- device configs；
- runtime entry；
- firmware / platform；
- diagnostic tools。

### Governance

- AGENTS / rules；
- repository contribution rules；
- branch / PR conventions；
- source egress；
- secrets policy；
- project-specific Skills。

---

## 6. 第三步：Project Understanding Preview

自动发现之后，HyAgent 生成一页“我对这个项目的当前理解”。

Human 首先看到的是：

### 这个项目是什么

用一段真实产品语言描述，而不是 repo metadata。

### 当前主要用户

HyAgent 当前推断出的用户和使用场景。

### 主要模块

用模块卡片表达：

- 模块作用；
- 主要依赖；
- 当前重要程度；
- 是否属于当前 Slice。

### 当前开发/运行方式

例如：

- Windows 本地开发；
- Qt 6.8；
- CMake/Ninja；
- Runtime 在 Linux；
- 某设备需要本地 USB/网络访问。

### 当前已发现的验证方式

- build；
- unit test；
- integration test；
- device validation；
- UI manual acceptance。

### 关键未知项

只列真正影响后续工作的 Unknown。

Human 可以直接说：

- “这部分理解对”；
- “Runtime 不是这个定位”；
- “这个文档已经废弃”；
- “源码不允许出网”。

这些反馈进入 Project Facts / Decision，而不是只修改 onboarding 页面文字。

---

## 7. 第四步：安全和执行边界

用户不应该面对复杂 IAM 表单，而应该回答产品化问题。

例如：

### 源码

- 允许外部模型查看：是 / 否 / 仅摘要；
- 允许上传 Evidence：全部 / 摘要 / 只保存引用。

### 本地修改

- 允许 HyAgent 自动修改源码：否 / 当前 Goal 内 / 指定目录；
- 允许自动 commit：按项目规则；
- 允许自动 push：按项目规则。

### 设备

- 只读诊断；
- 允许重启；
- 允许刷写测试设备；
- 生产设备必须 Human Decision。

### 外部系统

- GitHub / GitLab；
- CI；
- issue tracker；
- artifact store。

用户配置的是**风险和边界**，不是底层 tool permission 细节。

---

## 8. 第五步：专业能力建议

HyAgent 根据项目事实给出建议，而不是让用户从一个 Skill 商店手工拼装。

例如：

> 根据当前项目，我建议启用：
>
> - Qt / QML Domain；
> - Model-driven UI Scenario；
> - CMake/Ninja Build Skill；
> - Qt UI Validation Recipe；
> - Huayan Project Rules。

每项显示：

- 为什么适用；
- 来源；
- 当前版本；
- 是否项目专用；
- 是否可能访问敏感信息。

用户可以接受、禁用或替换。

普通用户不需要理解“Agent persona”。

---

## 9. 第六步：完成接入

Onboarding 完成后，不进入“恭喜，配置成功”空页面。

直接进入 Project Workspace。

顶部显示：

- Project Name；
- 当前理解状态；
- Current Slice；
- 主要模块；
- 可执行环境；
- 专业能力；
- 关键 Unknown；
- source/security boundary。

主操作只有两类：

- **提出新 Goal**；
- **继续已有 Goal**。

---

## 10. 新项目和已有项目区别

### 已有成熟项目

Onboarding 更重视：

- 当前事实；
- 冲突文档；
- build/test；
- architecture；
- compatibility；
- existing issues；
- device/runtime。

### 全新项目

没有大量事实可扫描，HyAgent 更重视：

- 产品目标；
- 用户；
- 场景；
- Constraints；
- initial Design Baseline；
- development environment；
- repository/bootstrap strategy。

但仍然先从产品设计开始，不因为“新项目”就先问技术栈。

---

## 11. 项目事实冲突怎么呈现

例如发现：

- README：Qt 6.5；
- CMake：Qt 6.8；
- docs：Qt 6.7；

产品界面不应该偷偷选一个。

显示：

> **项目事实冲突：Qt 版本**
>
> 当前构建配置：6.8  
> README：6.5  
> 设计文档：6.7  
>
> 建议：以当前构建事实 6.8 作为 Candidate Current Fact，并把旧文档标记为待整改。

如果这个事实会影响当前 Goal，要求负责人/Human确认；否则可以先继续其他工作。

---

## 12. Onboarding 失败不能阻塞所有工作

如果：

- GitHub 暂时不可访问；
- CI 权限不足；
- 某设备不在线；
- 某目录暂时无法读取；

Project 可以处于“部分接入”。

用户仍可进行：

- 需求讨论；
- 产品设计；
- 文档工作；
- 本地可用部分的分析。

只有依赖缺失事实的动作被阻塞。

---

## 13. Onboarding 的完成标准

不是“所有字段都填满”。

而是：

> **HyAgent 已经拥有足够 Project Facts，可以在不让 Human 重复介绍项目的情况下承担第一个真实 Goal。**

最低需要：

- Project identity；
- Product / Scope；
- source/docs entry；
- current relevant architecture；
- build/test entry（如果当前 Goal 需要）；
- source/security boundary；
- 当前可用 Executor / environment；
- current high-impact Unknown；
- basic professional capability。

---

## 14. Slice 0 Onboarding

Slice 0 不追求全自动扫描。

推荐最小路径：

1. 选择本地目录或 Git repository；
2. HyAgent 读取 README / docs / build files / test entry；
3. 生成 Project Understanding Preview；
4. Human 只确认 3～5 个高影响事实；
5. 设置源码外发边界；
6. 选择/确认一个本地执行能力；
7. 进入 Project Workspace；
8. 创建第一个 Goal。

如果这条路径需要用户先手工写长 Prompt、配置 Agent 角色、配置 Workflow 或理解 ADS 内部状态，Onboarding 就失败。

---

## 15. 当前结论

Project Onboarding 的产品原则明确为：

> **自动发现优先，Human 只确认高影响未知项；渐进理解优先，不要求一次性把项目配置完整；接入完成后直接回到真实 Goal。**

这使 HyAgent 的产品体验能够从“第一次打开”一直连续到“最终验收”，而不是只设计 Goal 中间阶段。
