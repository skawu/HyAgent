# HYDEC-20261009-001 — HyAgent Qt Open-Source LGPL Commercial-Use Route

- Decision ID: `HYDEC-20261009-001`
- Date: 2026-10-09
- Authority: Human (raw Evidence `HRE-20261009-001`)
- Status: ACCEPTED / CURRENT
- Supersedes: `HYDEC-20260928-007` (Commercial Qt, HISTORICAL ONLY)
- Scope: HyAgent Desktop, #91 P0A-08 TP-02/24, #92 TP-20

## Binding Human authority

> 不允许使用Qt商业版本，必须使用开源版本并且确保无商业使用风险

## Accepted engineering route (Owner interpretation)

1. **Qt Commercial PROHIBITED**. Desktop Qt must use an open-source-provenanced Qt kit/build; retain Qt 6.8 family, C++20, Qt Quick/QML, and the existing Go Runtime + local versioned gRPC/Protobuf contract.
2. **Proprietary commercial distribution remains intended.** Allow only Qt libraries/plugins independently confirmed available under LGPLv3 (or other independently approved license compatible with that distribution model). Dynamically link/ship Qt DLLs/plugins and enable recipient replacement or relinking; no static Qt linkage, proprietary Qt fork, or locked redistribution mechanism without new explicitly accepted legal analysis.
3. **Qt GRPC is GPLv3-only in Qt 6.8 open-source licensing — FORBIDDEN for the closed-source Desktop.** Replace the rejected QtGrpc C++ generated client/link path with standard upstream gRPC C++ (Apache-2.0), upstream Protobuf (BSD-3-Clause) and a Qt-owned async QObject/QML adapter. No `Qt6::Grpc`, `qt_add_grpc` or `import QtGrpc`. Qt Protobuf is LGPLv3-capable but unnecessary for this minimal client; avoid unless separately audited.
4. Ban Qt modules offered **GPL-only in the OSS edition** (Qt Charts, Qt GRPC, Qt Quick 3D, Qt HTTP Server, Qt MQTT, Qt Graphs, Qt Virtual Keyboard, Qt Qml Compiler product etc.) and unverified proprietary/Marketplace plugins; allow build tools only after separately checking applicable licenses/exceptions. **No GPL-only Qt runtime/linked module may enter build/packaging manifest.**
5. Open-source provenance (exact patch, source/binary origin and license files) is a build prerequisite; existing `C:\Qt\6.8.3\msvc2022_64` is currently **NOT VERIFIED AS OSS**, not automatically approved. Community patch/security maintenance is independently planned; no Commercial-only LTS patch intake.
6. TP-20 release gate **FAIL-CLOSED** until SPDX SBOM and transitive module/plugin inventory, LICENSE/NOTICE/attributions, complete corresponding Qt sources and modifications (or valid written offer under counsel-reviewed method), recipient Qt DLL replacement/relink instructions and executable replacement test, installer/uninstaller/updater noninterference, license-compatible EULA and any installation information requirements are verified on real Windows bundle. Maintain proof for gRPC/Protobuf and transitive components. Get company legal/open-source compliance signoff before commercial distribution.
7. No absolute guarantee of legal zero-risk is promised. A commercially usable **LGPL-compliant open-source** Qt configuration with verified delivery evidence is the concrete acceptance test; where evidence is missing, **release NOT READY**, no fallback to paid Qt or GPL-only module.

## Development/validation authorization

- This Human decision resolves **licensing route**; once a clean OSS Qt kit/provenance is verified, build a **non-release technical Desktop PoC** under the declared LGPL obligations without any new Human route choice.
- The independent #91 Go Runtime R1 fixes remain eligible to proceed immediately under the accepted TP-02/24 scope; no fake Go Runtime Engineering Acceptance.
- No CI or cloud build; local commands with resolved / started / exit / assertions. No Scope expansion to full IDE, model-runtime ownership, TP-07/09, #126 or #130.

## Authoritative upstream legal/module references

- Qt 6.8 licensing and GPL-only modules: https://doc.qt.io/qt-6.8/licensing.html
- Qt Quick LGPL: https://doc.qt.io/qt-6.8/qtquick-index.html
- Qt GRPC GPL-only: https://doc.qt.io/qt-6.8/qtgrpc-index.html
- Qt Protobuf LGPL possible: https://doc.qt.io/qt-6.8/qtprotobuf-index.html
- Qt open-source obligations: https://www.qt.io/development/open-source-lgpl-obligations
- Qt open-source licensing FAQ: https://www.qt.io/faq/qt-open-source-licensing
- Upstream gRPC C++ Apache-2.0: https://github.com/grpc/grpc
- Upstream Protobuf BSD-style: https://github.com/protocolbuffers/protobuf/blob/main/LICENSE

This is a binding engineering decision; final contractual/legal approval belongs to company authorized counsel/compliance owner, not Owner/executor self-assertion.
