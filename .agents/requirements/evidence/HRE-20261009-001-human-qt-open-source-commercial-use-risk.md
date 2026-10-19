# HRE-20261009-001 — Human Qt Open-Source Commercial-Use Policy Supersession

- Evidence ID: `HRE-20261009-001`
- Date: 2026-10-09
- Type: Human Decision / Requirement Correction Evidence
- Status: ACTIVE / SUPERSEDES `HRE-20260928-026`
- Source: direct Human statement in the HyAgent owner conversation; no external tool may reinterpret this as a choice to buy Commercial Qt
- Scope: HyAgent Desktop, Qt use, #91 P0A-08 TP-02/24 and #92 TP-20

## Raw Human Input (preserved verbatim)

> 不允许使用Qt商业版本，必须使用开源版本并且确保无商业使用风险

## Chronology and supersession

- The earlier `HRE-20260928-026` selected Commercial Qt. This later statement explicitly **reverses** that licensing choice; earlier evidence is retained as historical, not deleted.
- Current Human authority: Qt Commercial is **FORBIDDEN** in HyAgent; use Qt under suitable **open-source** licenses with commercial-proprietary distribution compatibility and verified legal/compliance controls.
- Human has NOT consented to GPL-only Qt modules, proprietary application source release, commercially licensed Qt patches, mixing commercial/OSS builds, or waiving open-source obligations.

## Owner interpretation (distinct from Human quote)

- For a proprietary/distributable HyAgent Desktop, permit only an auditable **LGPLv3-compatible open-source Qt module set**, typically via dynamic Qt DLL/plugin linking; no GPL-only Qt runtime module (notably Qt GRPC) without a new Human decision to GPL-license the product.
- Retain Qt 6.8 family / C++20 / Qt Quick/QML, but use open-source provenanced Qt libraries/kit, not unverified mixed/commercial artifacts.
- Move Desktop IPC from QtGrpc (GPLv3-only in Qt 6.8 OSS) to **standalone upstream gRPC C++ (Apache-2.0) + Protobuf (BSD-3-Clause) + Qt adapter** without altering existing Go gRPC server or proto authority.
- Commercial software distribution is permissible under LGPLv3 **only if all obligations are satisfied**. “No commercial-use risk” is implemented as a **FAIL-CLOSED release compliance gate** (license inventory, source availability, replacement/relink rights, notices, provenance and counsel review), not an impossible guarantee of no legal risk.

## Follow-up

- New current decision: `HYDEC-20261009-001-qt-oss-lgpl-commercial-use-route.md`.
- Old decision `HYDEC-20260928-007` stays readable and becomes historical / SUPERSEDED.
- #91 Runtime R1 correctness review remains in force; #92 TP-20 remains OPEN for open-source compliance proof. No CI/workflow or commercial license purchase authorized.
