# 05 — Domain、Skill 与 Experience

## 1. 目标

HyAgent 的专业能力来自可治理的工程资产，而不是长期累积的聊天 Prompt。

```mermaid
flowchart TB
    D[Domain Pack] --> S[Scenario Profile]
    S --> K[Skills]
    D --> P[Patterns]
    D --> V[Validation Recipes]
    D --> F[Failure Signatures]
    K --> E[Execution]
    P --> E
    V --> E
    F --> E
    E --> C[Experience Candidate]
    C --> R[Review / Replay / Cross-project Evidence]
    R --> A[Accepted Experience]
```

## 2. Domain Pack

Domain Pack 表达稳定专业领域，例如：

- `qt`；
- `rockchip`；
- `multimedia`；
- `streaming-media`；
- `industrial-edge`；
- `web-vue`；
- `digital-twin`。

Domain Pack 不是 Agent 实例。它包含领域词汇、架构约束、工具、Skills、Failure Signatures、Recipes 和 Context rules。

建议包结构：

```text
domain-pack/
  manifest.yaml
  vocabulary/
  scenarios/
  skills/
  patterns/
  validation-recipes/
  failure-signatures/
  references/
  evals/
```

## 3. Scenario Profile

Scenario 把领域能力收敛到具体工程环境，例如：

- Qt Desktop；
- Qt Embedded；
- Cross-platform Build；
- Rockchip Multimedia Debugging；
- Offline Deployment；
- Video Pipeline Diagnosis。

Scenario 可以组合多个 Domain Pack，但自身不复制领域资产。

## 4. Skill

Skill 是可复用工程过程，不是 Prompt 文本。

最小 Skill Contract：

```text
id
version
domain
scenario
summary
applicability
preconditions
inputs
procedure
required_capabilities
required_tools
validation
required_evidence
known_failures
security_class
provenance
compatibility
lifecycle
```

Skill 可以包含自然语言步骤、模板、脚本或 Tool 调用描述，但执行部分必须经过 Tool Runtime 和 Control Plane。

## 5. Pattern / Recipe / Failure Signature

### Pattern
描述已验证的工程结构与取舍，例如 `non-qt-backend-isolation`。

### Validation Recipe
描述如何证明某项工程结果，例如 ARM64 离线包完整性验证。

### Failure Signature
描述可识别故障模式：symptom、detector、likely causes、disambiguation、known fixes、required evidence。

三个对象都要有版本、适用范围和 provenance。

## 6. Experience 生命周期

```mermaid
stateDiagram-v2
    [*] --> Local
    Local --> Candidate
    Candidate --> Accepted
    Candidate --> Rejected
    Accepted --> Deprecated
    Deprecated --> [*]
```

一次任务成功只能产生 Local/Candidate。晋升 Accepted 至少需要：

- provenance 完整；
- 可重复验证；
- applicability 清楚；
- 与已有知识去重；
- 必要时跨项目或 replay 证据；
- Knowledge Promotion Authority。

## 7. Experience Engine

Experience Engine 负责发现候选，不负责自动批准：

- capture execution trajectory；
- identify repeated patterns；
- cluster failures；
- propose Skill/Pattern/Recipe updates；
- run replay/eval；
- produce promotion proposal。

最终 promotion 仍走 Control Plane。

## 8. 分发与版本

Domain Pack、Skill Pack 建议采用内容寻址 + 语义版本。团队/企业形态可使用 OCI Registry 分发包和签名，便于复用现有制品仓库、镜像仓库和供应链安全基础设施。

Package manifest 必须声明：

- compatible HyAgent API；
- required capabilities；
- dependencies；
- provenance；
- integrity digest；
- signature（需要时）；
- license / source origin。

## 9. 首批领域路线

HyAgent 0.x 优先选择组织已有真实能力、验证成本可控的领域：

1. Qt/C++ Cross-platform；
2. Qt Embedded；
3. Rockchip Linux / Multimedia Debugging；
4. Industrial Edge Deployment。

领域扩展依据真实任务复用率和失败数据，而不是为了目录完整一次性铺开。
