# HyAgent Capability Artifact / Distribution / Signing 外部基准 V1

> 状态：ACTIVE TECHNOLOGY ANALYSIS
> 目的：重新评估原 `.hycap ZIP + SHA-256 + Ed25519` 自定义方案，优先复用 OCI / ORAS / Sigstore 软件供应链生态。

## 1. 问题

HyAgent Development Capability / Skill / Tool / Experience 未来需要：

- versioned manifest；
- multiple files / payloads；
- platform/architecture variants；
- content digest；
- local/offline export；
- team/enterprise registry；
- signatures / trust / provenance；
- promotion / deprecation；
- dependency / attachment / SBOM / attestation；
- air-gapped enterprise support。

这些并不是 HyAgent 独有的 artifact distribution 问题。

## 2. 原 V1 自定义 `.hycap`

原方案：ZIP + SHA-256 + Ed25519。

优点：
- 简单；
- 单文件离线分发容易；
- 完全受 HyAgent 控制。

问题：
- 自己定义 manifest、registry、multi-arch、attachment、signature metadata、key distribution、revocation、attestation；
- 企业很可能已经有 OCI registry / Harbor / GitLab registry / Artifactory 等基础设施；
- 后续还要自己解决 provenance / SBOM / supply-chain policy；
- 与已有 software artifact tooling 互操作弱。

结论：**RETIRE 作为自定义 canonical distribution/security protocol。**

`.hycap` 名称未来仍可保留为 Human-facing 离线文件封装，但内部不再重新发明一整套 artifact/signature 标准。

## 3. OCI Artifact + ORAS

OCI Artifact 可以：
- 使用 `artifactType` 声明自定义 artifact 类型；
- manifest + layers 表达 metadata + files；
- 通过 digest 获得 content-addressed immutable identity；
- 存储在 OCI Registry 或本地 OCI Layout；
- 使用 Image Index 表达多平台 artifact；
- 使用 subject/referrers 关联签名、SBOM、attestation 等附属 artifact。

ORAS 提供通用 OCI Artifact push/pull/copy/attach 工具链，不要求 capability 本身是 container image。

决策：**REUSE / ADAPT，成为 Team/Enterprise Capability Distribution 的首选标准底座。**

### HyAgent 只定义自己的 media type / manifest semantic

示例方向：

```text
artifactType: application/vnd.huayan.hyagent.capability.v1

config:
  application/vnd.huayan.hyagent.capability.config.v1+json

layers:
  skill definitions
  tool adapter
  validation recipes
  templates/assets
  optional platform executables
```

HyAgent 自己定义的是 Capability 业务语义，不重新定义 transport/storage/hash graph。

## 4. Sigstore / Cosign

Sigstore/Cosign 已提供：
- OCI artifact / container signing；
- arbitrary blob signing；
- keyless signing with OIDC identity；
- transparency log；
- self-managed keys / KMS / hardware token；
- attestations；
- OCI 1.1 referrer based signature association。

决策：**REUSE。**

### Enterprise / Air-gapped 边界

HyAgent不能假定所有企业允许 public Fulcio/Rekor/OIDC。

企业模式需要支持：
- self-managed key；
- enterprise KMS/HSM；
- private Sigstore/custom trust root when available；
- offline verification bundle；
- enterprise registry / local OCI layout。

因此“Sigstore-first”不等于“必须访问公网 Sigstore service”。

## 5. 推荐 Capability 分发模型

### Local-only Workspace Capability

不要求 registry。

```text
Workspace
└─ local capability source
   + manifest
   + local validation evidence
```

被 promote 到 Team/Enterprise 前再生成正式 immutable artifact。

### Team / Enterprise Capability

```text
HyAgent Capability Semantics
        ↓
OCI Artifact Manifest/Layers
        ↓
content digest
        ↓
Cosign / enterprise signing
        ↓
OCI Registry
        ↓
HyAgent Team/Enterprise Capability Registry
   stores semantic metadata + artifact reference + trust state
```

Team DB 不复制 artifact registry 的职责；只维护 HyAgent semantic governance，例如 source/scope/validation/promotion/deprecation/allowed products。

### Offline Export

可提供 `.hycap` 作为用户友好文件，但推荐定义为：

> **signed portable OCI layout/bundle 的封装或导出格式**

而不是自定义 registry/signature protocol。

## 6. BUILD / REUSE 边界

### REUSE
- OCI Image/Distribution artifact model；
- ORAS push/pull/copy；
- registry；
- digest；
- multiarch index；
- referrers；
- Cosign/Sigstore cryptographic signing/verification；
- KMS / OIDC integrations where applicable。

### BUILD
- HyAgent Capability Manifest semantic；
- applicability/scope/trust/validation metadata；
- promotion / deprecation / quarantine；
- compatibility contract；
- Capability ↔ Tool/MCP/Skill/Experience relationships；
- Human-facing install/review/governance flow。

## 7. 需要 PoC

1. 一个纯 Skill capability 打成 OCI artifact；
2. 一个带 Win/Linux executable 的 multi-platform capability；
3. ORAS local OCI layout ↔ registry；
4. Cosign keyless signing + verification；
5. self-managed key / offline verification；
6. capability + SBOM/attestation referrer；
7. `.hycap` 单文件离线 bundle 是否只作为 OCI layout 的 UX wrapper；
8. 不同 registry（至少一个开源私有 registry）兼容性。

## 8. 结论

原 `.hycap ZIP + SHA-256 + Ed25519` **不再作为首选底层标准**。

推荐：

> **HyAgent Capability Semantic + OCI Artifact / ORAS + Sigstore/Cosign**

这让 HyAgent 只维护自己的 Capability 语义与治理，不重复承担通用制品仓库和软件供应链密码学基础设施。

## 9. 外部参考

- OCI Artifact / ORAS: https://oras.land/docs/concepts/artifact/
- OCI Referrers: https://oras.land/docs/concepts/reftypes/
- ORAS Multi-architecture: https://oras.land/docs/how_to_guides/multiarch/
- Sigstore / Cosign: https://docs.sigstore.dev/
- Cosign signing blobs: https://docs.sigstore.dev/cosign/signing/signing_with_blobs/
- Cosign OCI signing: https://docs.sigstore.dev/cosign/signing/signing_with_containers/
