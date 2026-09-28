# HyAgent 模型 Provider / Runtime 边界 V1

> 状态：CURRENT TECHNOLOGY BASELINE AMENDMENT
> 来源 Evidence：`HRE-20260928-015`
> 适用：Technology Selection V2 / Model Capability Router / #89 / #91 / MVS-01

## 1. 核心边界

> **HyAgent 接入模型 API，不拥有模型推理 Runtime。**

模型可以部署在：

- 公网模型平台；
- 企业模型网关；
- 企业内网 / 局域网模型服务；
- 用户本机 `localhost` 模型服务。

部署位置不改变边界。即使模型 API 位于用户本机，其模型文件、推理进程、GPU/显存/内存、模型下载、升级与 Runtime 生命周期仍属于模型 Provider / Runtime，而不是 HyAgent Core。

## 2. HyAgent 的责任

HyAgent 负责：

- Provider endpoint / credential 配置；
- 官方 SDK 或 Provider Adapter 接入；
- streaming / structured output / tool calling 等能力映射；
- capability probe 与模型资格评估；
- 数据外发与安全策略；
- 调用限流、重试、取消与 Evidence；
- Goal / Owner / Executor 与模型的可替换绑定。

## 3. HyAgent 默认不负责

除非未来有新的明确产品需求，否则 HyAgent 默认不负责：

- 下载模型权重；
- 安装 Ollama、vLLM、llama.cpp server 等推理 Runtime；
- 启动 / 停止 / 升级模型 Runtime；
- GPU / 显存调度；
- 模型 Runtime 的资源治理；
- 将某个本地模型 Runtime 打包成 HyAgent 安装包的一部分。

## 4. 本地 / 私有模型接入

“本地模型”在 HyAgent 中是 Provider 类型，不是新的 Runtime 架构。

优先支持：

1. OpenAI-compatible endpoint；
2. 具有稳定 API 的本地 / 私有模型服务；
3. 企业内部模型网关；
4. 通过独立 Adapter 接入的其他模型 API。

兼容某个 API 不代表能力完全等同。所有模型仍需通过 capability probe / qualification 确认其真实能力。

## 5. 资源预算

HyAgent Core 最低配置只统计：

- HyAgent Desktop；
- `hyagentd`；
- HyAgent 主动启动并管理的工具进程。

模型 Provider Runtime 的 CPU / RAM / GPU / NPU / 显存需求必须单独统计。如果 Provider 恰好运行在同一台宿主机，也不能反向成为 HyAgent Core 最低配置的一部分。

## 6. 验证要求

#89 Model Provider Capability Router 必须至少验证一个 Local / Private Model API endpoint：

- 成功接入；
- capability probe；
- streaming / tool / structured output 按实际能力识别；
- 断连 / 重连 / 超时；
- 不把 Provider Runtime 生命周期纳入 HyAgent；
- 切换到云端或其他本地 Provider 不改变 Goal identity。

#91 Desktop / Runtime 资源验证必须把 Model Provider Runtime 与 HyAgent Core 分项统计。
