# P0A-07 MCP Interoperability Contract v1

Status: implementation projection for WBS V2 P0A-07 / Technology Validation V3 TP-06 (Issue #90).
Authority: Product Requirements V4, Architecture V3, Detailed Design V2, Technology Selection V3 §12,
WBS V2 P0A-07, and the accepted runtimes this module consumes (`#87` Factstore V11, `#88` Native Agent
Loop, `#89` Provider Router boundary, `#93` Responsibility, `#100` Goal Guard, `#101` Requirement
Realization). This document is a projection: the accepted artifacts win on conflict.

Scope: `runtime/hyagentd/internal/mcpinterop/**`, the official MCP Go SDK pin, and this paragraph.
Out of scope by Owner order: Qt Desktop (`#91`), the full MCP Governance Wrapper (TP-07), a HyAgent MCP
Server product (TP-09), model adapters, `#126` scratch engine, `#130` positive recovery.

## 1. Official SDK and supported protocol

- Pinned dependency: `github.com/modelcontextprotocol/go-sdk v1.8.0` (2016-09-14 release; its tagged `go.mod`
  requires `go 1.25.0`; the local toolchain is Go 1.27.1). Resolved transitive modules are recorded in
  `runtime/hyagentd/go.sum`.
- Protocol revisions the pinned SDK supports: `2026-07-28`, `2025-11-25`, `2025-06-18`, `2025-03-26`,
  `2024-11-05`. The client uses `server/discover` first and falls back to the legacy `initialize`
  handshake for a peer that does not support discovery.
- For `2026-07-28` over Streamable HTTP the server must set `StreamableHTTPOptions.Stateless = true`;
  otherwise a new-revision request is rejected and old version negotiation applies. In the stateless model
  there is no handshake and each request carries `_meta` (`io.modelcontextprotocol/protocolVersion`).
- `mcp.NewServer` validates `ServerOptions.SupportedProtocolVersions` and **panics** on an unknown version
  string, so a fixture cannot advertise an invented revision.
- The negotiated revision is never assumed: it is read from the SDK's negotiation result and reported as
  observed, together with the model actually used (`STATELESS_2026_07_28` or `LEGACY_STATEFUL`) and, when the
  operator declared an expectation, an explicit mismatch flag.

## 2. Truthful identity

- `ServerBinding.ServerID` is the local identity; the remote self-reported name/version is recorded as
  *observed*, and a mismatch with the operator's declaration is reported (`IdentityMismatch`) rather than
  overwritten.
- Ownership must be stated for SERVICE, RUNTIME, LIFECYCLE and RESOURCE. `UNKNOWN` is a legal statement,
  silence is refused. A `KNOWN` claim that names HyAgent is refused with `ErrOwnershipClaim` (R1-P0-1), and the
  gate is enforced at three points, not as an opt-in diagnostic: `ServerBinding.Validate()` refuses the
  declaration, `Connect()` re-checks it **before any transport exists** (so no stdio child is started and no
  socket is opened), and `Client.discover()` refuses an ownership claim that arrives over the wire. Endpoint,
  working directory, child pid or a declaration string is explicitly not grounding: #90 integrates external MCP
  servers, so an ungrounded HyAgent-owned lifecycle path does not exist and cannot be claimed. An external MCP
  server stays EXTERNAL/UNKNOWN until accepted `#93` responsibility evidence says otherwise.
- `Discovery.SessionID` (the remote session identity, `Mcp-Session-Id` in the stateful model) is recorded for
  diagnostics only. It is never Goal, Work, Execution, Result or Evidence identity; `TestTP0608` asserts the
  durable Result does not carry it, and `TestTP0605` asserts the same against the durable event store.

## 3. Capability comes from the local admission record

- `ToolAdmission` is the only source of a tool's capability. It maps a local `ToolID` to an explicit remote
  `MCPToolName` and declares `READ_ONLY` or `MUTATION` (with a mutation kind), exactly as the accepted
  `agentloop.ToolRegistry` requires.
- MCP `annotations` (`readOnlyHint`, `destructiveHint`, `idempotentHint`) are recorded as a *claim by the
  remote server*. They never become a `ToolSpec` permission.
- Disagreements are surfaced by `AdmissionConflicts`, and the stricter reading wins: a server-declared
  destructive tool behind a local `READ_ONLY` admission is refused at registration
  (`refuseDestructiveReadOnly`), while a server-declared read-only tool declared locally as `MUTATION` keeps
  the local (stricter) declaration.
- An unknown, discovered-only or unadmitted tool produces **zero** remote `tools/call` requests: admission is
  checked before the session is used, so the refusal cannot be silently converted into a network attempt.

## 4. Egress, TLS and credential boundary

The MCP Streamable HTTP client is built fresh and known-safe, mirroring the accepted provider transport rules
(`#89` R1/R2/R3) with the accepted zone vocabulary (`provider.EgressBoundary`, `provider.Zone`,
`provider.AddressZone`, `provider.LocalZoneAllowed`, `provider.ParseAddressLiteral`) and the accepted
credential boundary (`provider.CredentialRef`, `provider.Secret`, `provider.NewSecret`,
`provider.CredentialResolver`, `provider.Redact`):

- `Proxy`, `Dial`, `DialTLS`, `DialTLSContext`, `TLSNextProto` and the proxy callbacks are explicitly nil, so
  HTTP and HTTPS both use the single guarded `DialContext`; no base transport is accepted, so no inherited
  dispatch path can be smuggled in.
- TLS server identity verification stays on: a declaration with `InsecureSkipVerify` is refused, and the
  accepted test root is supplied explicitly instead.
- The request host and scheme are checked against the declaration before the credential is attached or a body
  is written; a redirect is refused rather than followed; the credential is attached only after the checks
  pass, by reference, and is never logged, stored or serialised (`provider.Secret` masking, `Redact`).
- **Plain HTTP is loopback-only under every Egress class (R1-P0-3, extended by R2-P0-2): PRIVATE != LOOPBACK.**
  A private-RFC1918/ULA address is inside the local zone but is *not* loopback, so `AllowPlainHTTP` accepts only
  a genuine loopback literal (`netip.Addr.IsLoopback`, IPv4 and IPv6) at registration, and a
  `localhost`/`*.localhost` endpoint must resolve **exclusively** to loopback at the eager pre-flight and at
  every dial: a private, public or mixed resolution is refused with zero credential, zero body, zero dial and
  zero request. This rule is keyed on the **scheme**, not on the declared egress: it holds for `LOCAL_ONLY`,
  `ENTERPRISE_NETWORK` and `PUBLIC_INTERNET` alike, because the declared boundary does not make an unencrypted
  credential safe. `LOCAL_ONLY` additionally keeps its accepted HTTPS private-zone requirement; the two checks
  are independent and are never substitutes for each other. HTTPS to a private or public host keeps whichever
  guarantee its declared egress provides, with TLS identity verification on.
- `LOCAL_ONLY` decides the zone **before** any client is handed out (eager resolution pre-flight) and again at
  every dial: a name-shaped non-local host, a public resolution, or a rebinding is refused with
  `ErrEgressDenied`, and no connection, request or credential leaves. Domain-level boundary refusals are
  recorded so the refusal stays classifiable even when the SDK reports it as its own transport error.
- `DialPolicy` (resolver/dialer injection) is privileged local configuration / a test seam, exactly like the
  accepted `#89` `DialPolicy`; it is not an untrusted provider-config field, and this contract does not claim
  that arbitrary Go callbacks in the same process can be proven safe by this guard.

## 5. Lifecycle, bounds and failure truth

- stdio: `argv[0]` is resolved **before** a process starts (an unresolvable executable is `NOT_FOUND`, never a
  launched-and-guessed PASS); the child is terminated with a bounded grace period and reaped on close, and the
  child pid is reported.
- Bounds: `MaxEventBytes` bounds a transport frame (`StreamableClientTransport.MaxEventSize`), and
  `MaxResponseBytes` bounds the decoded result. A bound violation is an error, never a truncated PASS.
- `CallTimeout` bounds one operation; a request-scoped context also cancels.
- Classification: a refusal decided locally before dispatch is `Sent=false` / `NOT_STARTED`; a call that was
  really written but whose response cannot be classified is `Started=true` + `Inconclusive` + side effect
  `UNKNOWN` for a mutation (and `NOT_STARTED` for a read-only tool); a remote tool error is a failed assertion
  with a non-zero exit status. In no case is a transport status, a remote success or an MCP capability a PASS
  by itself.

## 5a. Mutating dispatch requires a live accepted-loop admission (R1-P0-2)

Accepted WBS V2 §7 requires every mutation path to pass Goal Guard admission. The exported surface therefore
has no mutating form:

- the raw SDK session is **not exported** (`session()` is internal): handing out `*mcp.ClientSession` would be
  a general `CallTool` capability for any listed remote tool, broader than the locally admitted tool
  specifications;
- the public direct call is `Client.CallReadOnly`, which refuses a `MUTATION` admission with
  `ErrMutationRequiresLoop` and makes zero remote calls. There is no caller-supplied authority string, token,
  flag or IAM anywhere in this module;
- `NewTool` / `RegisterAdmitted` require a `MutationAuthorization` for a mutating admission, so a mutating tool
  value cannot even be constructed (let alone registered) without the seam;
- the reference seam, `FactstoreMutationAuthorization`, mints nothing: it answers from the accepted loop's own
  durable state — the current `agentloop.ToolInvocation` fact (`KindToolInvocation`, `agentloop.DefaultAgentScope`)
  must exist for the exact invocation identity, be **currently `STARTED`** (a finished, denied or replayed
  identity is refused), declare `MUTATION`, and carry the Goal Guard's own `AdmissionOutcome == ALLOW` plus a
  non-empty `AdmissionFactID`. It consumes the accepted loop and Goal Guard records; it never re-admits, and it
  changes no `#88` semantics;
- **the exact arguments are proven by an unambiguous fingerprint (R3-P0-1).** The accepted #88 action identity
  concatenates unescaped `key=value;` pairs, so it is **not injective** over argument maps: with the same
  action/tool/target, `{"text":"authorized;u=1"}` and `{"text":"authorized","u":"1"}` produce the *identical*
  pre-hash bytes (`…|text=authorized;u=1;`) and therefore the identical `ActionIdentity` — measured on this
  branch as `c1f2da15…8041fd` for both maps. That legacy algorithm is deliberately **unchanged**, because
  altering it would silently change durable dedupe and the UNCERTAIN non-replay semantics of accepted #88.
  Instead the accepted loop now persists an additive, optional `ToolInvocation.AuthorizedArgsDigest`
  (`agentloop.CanonicalActionArgsDigest`: domain-separated SHA-256 over `encoding/json.Marshal` of the
  normalised argument map, whose sorted-key encoding is unambiguous, with nil normalised to an empty map). It
  stores a digest only, never raw argument values, and it changes no identity, dedupe or recovery semantics. A
  consumer that must prove the exact payload — this module before any MCP `CallTool` — requires **both** the
  legacy identity/target checks **and** `recorded AuthorizedArgsDigest == CanonicalActionArgsDigest(args)`;
  a record without a digest (written before this field existed) is refused, never inferred. Because a Factstore
  payload is opaque JSON and the field is additive and optional, this needs **no schema change or migration**
  (schema stays 11) and historical rows keep their previous payloads;
- **the whole admitted action is bound, not just its identity (R2-P0-1).** The proof additionally requires the
  persisted `TargetResource` to equal the dispatched `TargetResourceID` **and** the persisted
  `ActionIdentity` to equal `agentloop.WorkActionIdentity(ActionID, ToolID, TargetResourceID, args)` over the
  **complete** argument set. That exported function is a read-only projection of the accepted #88 identity
  function (`workActionIdentity`), not a re-implementation: a parity test pins the projection to the accepted
  algorithm, so a legitimate record can never be reused for a different payload or a different target — an
  admission-scope substitution is refused before any `CallTool`, with zero remote calls. Identity comparison is
  all-or-nothing: a mismatch of any field refuses the dispatch;
- `Tool.Invoke` re-verifies that seam for every mutating invocation before dispatching, so a forged
  `ToolRequest` (no durable invocation), a Work the Goal Guard does not admit, or an unregistered Work produces
  zero remote calls and no side-effect claim.

**Trust boundary (honest):** `MutationAuthorization` is an exported Go interface accepted by exported
`NewTool`/`RegisterAdmitted`, and it is **privileged in-process composition, not a cryptographically enforced
boundary against arbitrary same-process code**: a privileged caller could supply a permissive implementation.
This is consistent only with the current premise that local in-process DI is trusted (not an untrusted Agent or
plugin API); an untrusted in-process extension would require separate accepted architecture. What this contract
establishes is that the *unprivileged public surfaces* (no raw session, no public mutating call, no constructible
mutating tool) cannot perform a remote mutation, and that the production wiring and every action-scope proof use
the real `FactstoreMutationAuthorization` over accepted durable state rather than a caller string, token or
always-allow callback.

## 5b. Refusal classification (R1-P1-4)

A pre-dispatch refusal carries a `RefusalKind`, so a policy decision is never misreported as an unresolved
identity: `RefusalToolIdentity` (the local tool id is unknown to this runtime, or an admitted remote tool is
absent from the server's listing) maps to `agentloop.ResolutionNotFound`; `RefusalPolicy` (cancelled, closed
session, discovered-but-unadmitted, egress denied, mutating dispatch without a verified loop admission) maps to
`agentloop.ResolutionResolved` with a categorical error and `SideEffect=NOT_STARTED`. A genuinely unresolvable
stdio command fails at `Connect` with `ErrExecutableNotFound` and starts no child. In every refusal case
`AssertionSatisfied` stays false: a refusal is never a PASS. `TOOL_NOT_FOUND` therefore keeps its root
meaning — the executable or remote tool identity could not be resolved.

## 6. What MCP success does not grant

- A tool listing, a negotiated revision or a successful remote `tools/call` grants no workspace mutation, no
  execution permission, no Work completion and no Acceptance.
- Only an admitted tool invoked through the accepted Native Agent Loop path may reach a mutating MCP tool;
  admission, the UNCERTAIN non-replay fence, the durable Result/Evidence path and Work completion remain owned
  by `#88`, which this module consumes without change.
- An MCP tool result is a **Result**, not workspace Evidence. A Work that declares `AdvancesEvidence` for a
  goal obligation is therefore not closed by an MCP call alone; such a Work requires the accepted
  evidence-producing path. Requirement Acceptance is never written from an MCP response
  (`TestTP0605` asserts `RequirementAccepted` stays false).
- `#130` positive No-op and positive uncertain-release remain unsupported; this module neither implements nor
  implies them.

## 7. TP-06 proof matrix

| TP | Proof | Test |
|---|---|---|
| TP06-01 | real stdio child process: discovery, one read-only call, observed pid/journal, child reaped on close | `TestTP0601StdioRealChildProcess` |
| TP06-02 | real stateless Streamable HTTP: `server/discover`, negotiated `2026-07-28`, per-request `_meta`, no stateful session dependency | `TestTP0602StreamableHTTPStatelessNegotiation` |
| TP06-03 | legacy peer downgrades through `initialize`; a peer with no mutual version fails honestly with zero `tools/call` | `TestTP0603LegacyNegotiationAndIncompatiblePeer` |
| TP06-04 | capability from the local admission; zero remote calls for unknown/discovered-only/unadmitted tools; annotation contradictions handled strictly | `TestTP0604NoRemoteCallWithoutLocalAdmission`, `TestTP0604CapabilityIsLocalAndContradictionIsRefused` |
| TP06-05 | admitted agentloop tool → one real SDK `CallTool` → durable Result under a stable Goal/Work, no Acceptance | `TestTP0605AdmittedMCPToolProducesDurableResult`, `TestTP0605UnadmittedMutationNeverReachesTheServer` |
| TP06-06 | cancel / timeout / HTTP disconnect / stdio EOF classification; UNCERTAIN is not replayed across restart | `TestTP0606FailureClassification`, `TestTP0606UncertainMutationIsNotReplayedAcrossRestart` |
| TP06-07 | absent/wrong credential, forbidden egress and hosts: fail closed with zero forbidden requests; secret never in an error, a result or durable state | `TestTP0607CredentialAndEgressBoundaries`, `TestTP0607SecretNeverReachesDurableState` |
| TP06-08 | deprecated roots/sampling/logging are not dependencies; session identity is not Goal/Work identity; schema stays 11 | `TestTP0608DeprecatedFeaturesAbsentAndIdentityIndependent` |
| TP06-09 | frame/response bounds, timeouts, cleanup and repeated runs | `TestTP0609BoundsTimeoutsAndCleanup` |
| R1-P0-1 | ungrounded HyAgent ownership refused at validation and at Connect: HTTP sends nothing, stdio starts no child, `UNKNOWN` stays usable | `TestR1P01UngroundedHyAgentOwnershipIsRefused` |
| R1-P0-2 | no raw-SDK escape and no public mutating call; forged invocation identity, no Work and a guard-refused Work all produce zero remote mutations, while the admitted loop performs exactly one | `TestR1P02DirectMutationBypassIsClosed` |
| R1-P0-3 | plain HTTP is loopback-only: private/ULA literals refused at registration, a localhost name resolving into the private zone or to a public address refused at the dial, loopback and HTTPS-private positives preserved | `TestR1P03PlainHTTPIsLoopbackOnly` |
| R1-P1-4 | refusal classification: genuine unresolved identity is `NOT_FOUND`, policy refusals stay `RESOLVED` with `NOT_STARTED` and no PASS, unresolvable stdio command starts no child | `TestR1P14RefusalIsNotMisclassifiedAsNotFound` |
| R2-P0-1 | the admitted action is bound exactly: a real current STARTED/ALLOW invocation reused with altered args, an altered target, both, or an extra argument is refused with zero remote calls and no remote effect, while the identical action executes exactly once; a completed invocation authorizes nothing afterwards and a restart does not repeat it | `TestR2P01ActionPayloadAndTargetAreBoundToTheAdmission` |
| R2-P0-1 helper | the exported read-only identity projection equals the accepted internal identity for every pinned case, and any target/argument/action change changes it | `agentloop.TestWorkActionIdentityParity` |
| R2-P0-2 | plain HTTP is loopback-only under `LOCAL_ONLY`, `ENTERPRISE_NETWORK` and `PUBLIC_INTERNET`: literals refused at registration, private/public/mixed resolutions refused before any socket, body or token, loopback positives serve with the credential, and HTTPS is not loopback-restricted | `TestR2P02PlainHTTPIsLoopbackOnlyForEveryEgressClass` |
| R3-P0-1 | colliding argument maps: with a real current STARTED/ALLOW invocation, the payload whose legacy identity is identical is refused (`ErrMutationNotAuthorized`, `RESOLVED`, `NOT_STARTED`, zero remote `tools/call`, no file effect) while the approved payload executes exactly once with the exact approved text, and completed/restart cannot repeat it | `TestR3P01CollidingArgumentSetsCannotReuseAnAdmittedInvocation` |
| R3-P0-1 legacy | a record rewritten into the pre-R3 shape (same identity and ALLOW, no digest) fails closed with no remote call, including for the identical action and for an empty-argument request | `TestR3P01LegacyRecordWithoutDigestFailsClosed` |
| R3-P0-1 digest | the digest is deterministic across key order, distinguishes every collision pair the legacy identity conflates, normalises nil/empty to one representation, stays injective across Unicode/separator/escape edge cases, and is domain separated from a bare JSON hash | `agentloop.TestCanonicalActionArgsDigestIsUnambiguous` |

## 8. Residual limits (honest)

1. Only the official SDK's stdio and Streamable HTTP client transports are wired; legacy SSE is not.
2. STATELESS mode is required for `2026-07-28` over Streamable HTTP; a non-stateless server is treated as an
   older-compatible peer and negotiated down (reported, never hidden).
3. MCP tool results are Results, not Evidence (see §6); producing goal evidence from an MCP exchange is not
   implemented and is not claimed.
4. Tool arguments are carried as strings, matching the accepted `agentloop.ToolRequest.Args` boundary; a
   remote schema expecting other JSON types rejects the call and that rejection is reported, not coerced.
5. `DialPolicy` injection and `MutationAuthorization` are privileged local/in-process seams and cannot be
   proven safe against arbitrary in-process code that can replace them (see §4 and §5a). What is proven is that
   the unprivileged public surfaces cannot dispatch a mutation and that the reference implementation is grounded
   in the accepted loop's durable state.
5b. R2-P0-1 added exactly one cross-package read-only helper to accepted #88 (`agentloop.WorkActionIdentity`, a
   pure projection of the private `workActionIdentity`) plus a focused parity test in `agentloop/identity_test.go`.
   No #88 algorithm, admission, recovery or persistence behaviour changed, no other #88 file was edited, and the
   Factstore schema stays 11.
5c. The legacy #88 `ActionIdentity` remains non-injective over argument maps for **#88's own** dedupe and
   UNCERTAIN non-replay logic: two colliding maps can still produce a conservative *false positive* there (an
   action may be treated as already attempted although the arguments differ). The additive `AuthorizedArgsDigest`
   fixes that only for consumers that explicitly verify it, such as this module's mutation gate; it does not
   change, and must not be described as having fixed, that general baseline limitation. Changing the legacy
   identity would need broader migration authority and is out of scope for #90.
5d. An invocation record written before R3 has no digest, so this module refuses to authorize any MCP mutation
   from it (fail closed, no inference). Such a record remains fully valid for #88's own dedupe/fence semantics.
5a. The Goal Guard freeze path is internal to the accepted runtimes and is not reachable from this package's
   public API, so the "no recognized ALLOW" negatives are proven with an unregistered Work and with a Work whose
   action class the guard does not admit (both produce zero remote calls); a frozen-goal scenario would be an
   accepted-runtime test, not an MCP-layer one.
6. Bounded frames mean a single very large event is refused (`ErrBounds`/transport error) rather than
   streamed; pagination of `tools/list` beyond the SDK's default page handling is not exercised.
7. External MCP servers are never attributed to HyAgent; a real `#93` grounded ownership statement is required
   before any managed claim could be made.
