# ADS / HyAgent Design Authority Index

> Status: **Design Baseline Draft**  
> Decision source: ADS #14  
> Branch: `docs/ads-hyagent-system-design-baseline`

## Purpose

本目录承载 ADS 与后续 HyAgent 的**目标系统设计事实**。

从本基线开始，开发顺序固定为：

`系统设计 -> 设计 Gate -> Capability Map -> Usable Slice -> Technical Wave -> WBS/Atomic Task -> Implementation -> Conformance`

而不是：

`Huayan 现有代码 -> 批量迁移 -> 再解释目标架构`。

## Authority model

设计与实现事实按以下层级解释：

1. Human Owner 明确产品/架构裁决；
2. Accepted Design Baseline / ADR；
3. Versioned Contract / Schema / Compatibility Matrix；
4. Accepted implementation / release；
5. Project Profile / Provider Binding / Project-owned Rules & Skills；
6. WorkItem / Task / Execution Contract / Review / Acceptance facts；
7. Runtime observations / telemetry / evidence；
8. Candidate design / active PR / experiment；
9. Historical evidence。

低层事实不得反向改写高层设计；Candidate 不得冒充 Accepted。

## Truth levels

所有设计、迁移、实现工作必须显式区分：

- **Release Truth**：已进入正式发布/冻结事实；
- **Development Truth**：已接受进入当前开发基线，但尚未形成正式 Release；
- **Candidate**：设计/PR/实验仍在 Review/Acceptance 中；
- **Historical Evidence**：仅用于 provenance、复盘和兼容性判断。

## Canonical design document

- `ads-hyagent-system-design-baseline.md`：D0-D9 系统级设计基线。

现有以下文件在新 Design Baseline Accepted 前均属于 **Design Input / Baseline Draft**：

- `../product/business-functional-design.md`
- `../architecture/technical-architecture.md`
- `../roadmap/ads-stage-scope-and-migration.md`

它们包含大量有效输入，但不再单独拥有“迁移优先于设计”的 Authority。

## Migration hold

在 ADS #14 Design Gate PASS 前：

- M0 audit 可以继续作为 source/provenance evidence；
- 可以做只读事实核对、ADR、Schema 草案、Conformance 场景设计；
- **禁止 M1 Core Extraction / 批量源码迁移**；
- 禁止把 Huayan active Candidate 直接复制成 Standalone ADS Core；
- 禁止以“现有代码已经这样实现”为 Generic Core 设计依据。

迁移必须服从：

`Target Capability -> Target Contract -> Source Provenance -> Reuse | Adapt | Rewrite | Project-specific | Provider-specific | Retire`
