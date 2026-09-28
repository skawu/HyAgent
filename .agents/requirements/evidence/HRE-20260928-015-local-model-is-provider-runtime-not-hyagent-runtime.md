# HRE-20260928-015 — 本地大模型属于模型运行时/API问题，HyAgent只负责接入

> 状态：ACTIVE
> 类型：Human Requirement Evidence / Correction
> 日期：2026-09-28

## Human 原话

> “本地大模型”是模型API的问题，和HyAgent没有关系，HyAgent只需要支持接入本地大模型即可

## 上下文

该纠正针对此前把“本地大模型”作为 HyAgent Desktop 宿主机资源预算与可选重能力的一部分进行描述。

Human 明确区分：

- 本地大模型的部署、推理进程、GPU/显存/内存消耗属于外部模型提供方或本地模型运行时自身的问题；
- HyAgent 不应把本地模型 Runtime 视作自身默认安装、运行或资源预算的一部分；
- HyAgent 的责任是能够通过模型 API / Provider Adapter 接入本地大模型，并识别、验证、使用其实际能力。

## 约束

后续分析不得把 Ollama、vLLM、llama.cpp 等本地模型 Runtime 的资源消耗计入 HyAgent Core 最低配置，除非未来另有明确产品要求将某个模型 Runtime 打包进 HyAgent 产品本体。
