# HyAgent Qt License Policy Decision Gate V1 — Human Supersession 2026-10-09

> Source：`../technology/qt-6.8-license-lts-supply-chain-precheck-v1.md`  
> Scope：#92 / TP-20  
> Current Human Decision：**OPEN-SOURCE Qt, NO Qt Commercial — ACCEPTED 2026-10-09**  
> Current Fact：`.agents/decisions/technology/HYDEC-20261009-001-qt-oss-lgpl-commercial-use-route.md`  
> Raw Human Evidence：`.agents/requirements/evidence/HRE-20261009-001-human-qt-open-source-commercial-use-risk.md`  
> Historical (superseded)：Commercial Qt `HYDEC-20260928-007` / `HRE-20260928-026`

## Accepted Decision

选择 **Qt 开源许可中允许闭源商业使用且满足 LGPLv3 合规义务的组件组合**，并 **禁止 Qt Commercial**。不得使用 GPLv3-only Qt GRPC、Qt Charts/Qt Quick 3D 等 GPL-only Qt Runtime/链接模块；未核对许可的模块/插件一律不准入。

结果：

- Qt 6.8 开源发行、明确来源和 LGPLv3 模块白名单；社区发布和安全补丁维护，不使用 Commercial-only LTS patch。
- 保留 Qt Quick/QML+C++20 和独立 Go `hyagentd` 的版本化 `.proto`；Desktop 改用 upstream gRPC C++ / Protobuf + Qt async adapter，**禁用 `Qt6::Grpc`、`qt_add_grpc`、`import QtGrpc`**。
- 使用 Qt 动态库和动态 QML/平台插件，提供 LGPL 所要求的用户替换/relink 机会；默认不允许静态链接 Qt。
- #92 需收集实际安装包的 Qt/GPL 风险扫描、SPDX SBOM、notices、Qt 对应完整源代码/修改及合法交付方式、重链接与更换 DLL 的可执行验证、EULA 兼容、第三方许可证审计、OSS patch intake 和公司法务/合规签核。
- **没有合规证据就不发布**；Owner 不保证法律意义的绝对零风险，也不通过变更授权来降低标准。

Human Evidence：`HRE-20261009-001` supersedes historical `HRE-20260928-026` (historical content retained unchanged).

## Superseded Historical Route

2026-09-28 选择 Commercial Qt 的旧决策已经被 2026-10-09 Human 明确否决。已保留原始 Evidence / Decision，仅供审计。**当前方案并非 GPLv3 开源 HyAgent 应用：HyAgent 源码不因采用 LGPLv3 Qt 就自动公开。** 但若采用任何 GPLv3-only Qt 库用于闭源商业发行，则 TP-20 必须 FAIL。

## Remaining TP-20 Gate

许可路线已由新 Human Evidence 重新确认为开源 LGPLv3-compatible。TP-20 最终 PASS 必须结合 #91 真实 Qt OSS 工具链与 Windows packaging/runtime manifest，完成 OSS provenance、模块/插件/传递依赖许可证清单、SBOM、notices/source/relink、用户更换 Qt 动态库的可执行验证与公司合规审核。QtGrpс/QtGrpc GPL-only 禁止；商业 Qt entitlement 不再是 #91 阻断条件。
