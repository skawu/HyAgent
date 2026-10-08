package responsibility

import (
	"os"
	"path/filepath"
	"testing"
)

// Packet §23 negative controls. Every refusal must also leave no wrong responsibility projection: the
// dimension stays UNKNOWN (or CONFLICT), never KNOWN.

func assertState(t *testing.T, reg *Registry, resourceID string, dimension Dimension, want ResponsibilityState) {
	t.Helper()
	entry, err := reg.WhoIsResponsible(ctx(), resourceID, dimension)
	if err != nil {
		t.Fatalf("who is responsible: %v", err)
	}
	if entry.State != want {
		t.Fatalf("expected %s for %s/%s, got %+v", want, resourceID, dimension, entry)
	}
}

// 1. localhost => ownership: refused.
func TestNegative01LocalhostDoesNotGrantOwnership(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "local-model-runtime", Kind: "model_runtime",
		Locator: "http://127.0.0.1:11434", External: true})
	mustRelation(t, reg, "rel.local", RelationConnectsTo, "hyagent-desktop", res.ResourceID)
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateUnknown)
	assertState(t, reg, res.ResourceID, DimensionResource, StateUnknown)

	// a locator cannot be used as an identity either
	if _, err := reg.RegisterResource(ctx(), Resource{ResourceID: "127.0.0.1:11434", Kind: "model_runtime"}); !errIs(err, ErrResourceForeign) {
		t.Fatalf("expected a locator-as-identity refusal, got %v", err)
	}
	if _, err := reg.RegisterResource(ctx(), Resource{ResourceID: "localhost", Kind: "model_runtime"}); !errIs(err, ErrResourceForeign) {
		t.Fatalf("expected a localhost-as-identity refusal, got %v", err)
	}
	if _, err := reg.RegisterResource(ctx(), Resource{ResourceID: "/opt/model/runtime", Kind: "model_runtime"}); !errIs(err, ErrResourceForeign) {
		t.Fatalf("expected a path-as-identity refusal, got %v", err)
	}
}

// 2 + 3. calls / depends_on => ownership or lifecycle responsibility: refused.
func TestNegative02And03CallsAndDependencyAreNotResponsibility(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "third-party-service", Kind: "service", External: true})
	calls := mustRelation(t, reg, "rel.calls", RelationCalls, "hyagent-runtime", res.ResourceID)
	depends := mustRelation(t, reg, "rel.depends", RelationDependsOn, "hyagent-runtime", res.ResourceID)

	for _, relation := range []Relation{calls, depends} {
		if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{
			ClaimID: "claim.via-relation." + string(relation.Kind), ResourceID: res.ResourceID,
			Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: relation.RelationID,
			Basis: "HyAgent calls or depends on it"}); !errIs(err, ErrRelationNotEvidence) {
			t.Fatalf("expected a relation-as-evidence refusal for %s, got %v", relation.Kind, err)
		}
	}
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateUnknown)
}

// 4. API reachable => authority: refused.
func TestNegative04APIAvailabilityIsNotAuthority(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "external-model-api", Kind: "model_runtime", External: true})
	if _, err := reg.RegisterResponsibilityEvidence(ctx(), ResponsibilityEvidence{EvidenceID: "ev.api-available",
		Kind: EvidenceVerifiedRuntimeObservation, Locator: "probe://health", Basis: "the endpoint answered",
		Observation: ObservationAPIAvailable}); !errIs(err, ErrEvidenceInadmissible) {
		t.Fatalf("expected API availability to be inadmissible as responsibility evidence, got %v", err)
	}
	assertState(t, reg, res.ResourceID, DimensionAuthority, StateUnknown)
}

// 5. A child process observation on its own does not grant full ownership.
func TestNegative05PIDObservationIsNotOwnership(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "unknown-child", Kind: "process", External: true})
	for _, observation := range []ObservationKind{ObservationPID, ObservationHostname, ObservationPort, ObservationSocket} {
		if _, err := reg.RegisterResponsibilityEvidence(ctx(), ResponsibilityEvidence{
			EvidenceID: "ev." + string(observation), Kind: EvidenceVerifiedRuntimeObservation,
			Locator: "observation://" + string(observation), Basis: "runtime lookup",
			Observation: observation}); !errIs(err, ErrEvidenceInadmissible) {
			t.Fatalf("expected %s to be inadmissible, got %v", observation, err)
		}
	}
	for _, dimension := range []Dimension{DimensionLifecycle, DimensionData, DimensionAuthority} {
		assertState(t, reg, res.ResourceID, dimension, StateUnknown)
	}
}

// 6. Missing evidence: a claim without a basis is refused and the dimension stays UNKNOWN.
func TestNegative06MissingEvidenceKeepsUnknown(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "some-resource", Kind: "service"})
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.no-evidence",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyHyAgent,
		EvidenceID: "ev.does-not-exist", Basis: "because we say so"}); !errIs(err, ErrEvidenceRequired) {
		t.Fatalf("expected ErrEvidenceRequired, got %v", err)
	}
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateUnknown)
}

// 7. An LLM/Agent proposal is a candidate, not a fact: it still needs admissible evidence.
func TestNegative07ProposalIsNotResponsibility(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "agent-proposed-resource", Kind: "service"})
	// a proposal that carries no accepted basis
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.proposal",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyUser,
		EvidenceID: "proposal://model-output", Basis: "the model thinks the user owns it",
		AssertedBy: "llm"}); !errIs(err, ErrEvidenceRequired) {
		t.Fatalf("expected a proposal to be refused without evidence, got %v", err)
	}
	// and the same proposal text still cannot cite a relation
	rel := mustRelation(t, reg, "rel.proposal-calls", RelationCalls, "hyagent-runtime", res.ResourceID)
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.proposal2",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyUser,
		EvidenceID: rel.RelationID, Basis: "the model thinks the user owns it", AssertedBy: "llm"}); !errIs(err, ErrRelationNotEvidence) {
		t.Fatalf("expected ErrRelationNotEvidence, got %v", err)
	}
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateUnknown)
}

// 8. A caller asserting `owner=HyAgent` without authority is refused.
func TestNegative08SelfAssertedOwnerIsRefused(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "some-managed-thing", Kind: "service"})
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.self-asserted",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyHyAgent,
		EvidenceID: "", Basis: "caller says HyAgent owns it", AssertedBy: "caller"}); err == nil {
		t.Fatal("a claim without an evidence basis was accepted")
	}
	// even with a basis locator that is not registered, nothing is written
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.self-asserted2",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyHyAgent,
		EvidenceID: "evidence-that-does-not-exist", Basis: "caller says HyAgent owns it"}); err == nil {
		t.Fatal("a claim citing unregistered evidence was accepted")
	}
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateUnknown)
}

// 9. Stale responsibility evidence must not produce KNOWN.
func TestNegative09StaleEvidenceIsNotKnown(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "some-resource", Kind: "service"})
	ev := productAuthority(t, reg, "ev.stale", "doc#stale", "an accepted decision")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.stale", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: ev.EvidenceID, Basis: ev.Basis})
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateKnown)

	if _, err := reg.SupersedeResponsibilityEvidence(ctx(), ev.EvidenceID, "the decision was withdrawn"); err != nil {
		t.Fatalf("supersede evidence: %v", err)
	}
	// a new claim citing the withdrawn basis is refused
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.stale2",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyHyAgent,
		EvidenceID: ev.EvidenceID, Basis: ev.Basis}); !errIs(err, ErrEvidenceStale) {
		t.Fatalf("expected ErrEvidenceStale, got %v", err)
	}
	// and the projection no longer presents itself as KNOWN
	explanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.State != StateUnknown || explanation.Party != "" {
		t.Fatalf("withdrawn evidence must not keep a KNOWN projection: %+v", explanation)
	}
	if !containsReason(explanation.Reasons, "no longer a valid current basis") {
		t.Fatalf("explain must name the withdrawn basis: %v", explanation.Reasons)
	}
}

// 10 + 11. A foreign resource id or a dimension the evidence does not cover: fail closed.
func TestNegative10And11ForeignKeyAndDimensionMismatch(t *testing.T) {
	reg, _ := newRegistry(t)
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.foreign",
		ResourceID: "resource-that-does-not-exist", Dimension: DimensionLifecycle, Party: PartyHyAgent,
		EvidenceID: "ev.anything", Basis: "x"}); !errIs(err, ErrUnknownResource) {
		t.Fatalf("expected ErrUnknownResource, got %v", err)
	}
	res := mustResource(t, reg, Resource{ResourceID: "managed-helper", Kind: "helper_process"})
	contract := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "contract.helper",
		Kind: EvidenceManagedResourceContract, Locator: "runtime/managed/helper-contract",
		Basis: "managed launch contract", ManagedResourceID: res.ResourceID,
		CoveredDimensions: []Dimension{DimensionLifecycle}})
	for _, dimension := range []Dimension{DimensionData, DimensionAuthority, DimensionPackaging} {
		if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{
			ClaimID: "claim.mismatch." + string(dimension), ResourceID: res.ResourceID, Dimension: dimension,
			Party: PartyHyAgent, EvidenceID: contract.EvidenceID, Basis: contract.Basis}); !errIs(err, ErrDimensionNotCovered) {
			t.Fatalf("expected ErrDimensionNotCovered for %s, got %v", dimension, err)
		}
	}
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.bad-dim",
		ResourceID: res.ResourceID, Dimension: "TELEPATHY", Party: PartyHyAgent,
		EvidenceID: contract.EvidenceID, Basis: contract.Basis}); !errIs(err, ErrUnknownDimension) {
		t.Fatalf("expected ErrUnknownDimension, got %v", err)
	}
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.bad-party",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: "SOMEONE",
		EvidenceID: contract.EvidenceID, Basis: contract.Basis}); !errIs(err, ErrUnknownParty) {
		t.Fatalf("expected ErrUnknownParty, got %v", err)
	}
	assertState(t, reg, res.ResourceID, DimensionData, StateUnknown)
}

// 12. Duplicate compatible claims are deterministic.
func TestNegative12CompatibleClaimsAreDeterministic(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "hyagent-helper", Kind: "helper_process"})
	first := productAuthority(t, reg, "ev.compat.first", "doc#1", "accepted decision one")
	second := productAuthority(t, reg, "ev.compat.second", "doc#2", "accepted decision two")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.compat.1", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: first.EvidenceID, Basis: first.Basis})
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.compat.2", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: second.EvidenceID, Basis: second.Basis})
	claims, err := reg.CurrentClaims(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("current claims: %v", err)
	}
	if len(claims) != 1 || claims[0].ClaimID != "claim.compat.2" {
		t.Fatalf("same-party claims must resolve deterministically to the newest: %+v", claims)
	}
	entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if entry.State != StateKnown || entry.Party != PartyHyAgent || entry.ClaimID != "claim.compat.2" {
		t.Fatalf("unexpected attribution: %+v", entry)
	}
	if conflicts, err := reg.CurrentConflicts(ctx(), res.ResourceID); err != nil || len(conflicts) != 0 {
		t.Fatalf("compatible claims must not create a conflict: %+v (%v)", conflicts, err)
	}
}

// 13. Incompatible claims produce CONFLICT (never last-write-wins).
func TestNegative13IncompatibleClaimsConflict(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "contested", Kind: "service", External: true})
	a := productAuthority(t, reg, "ev.conflict.a", "doc#a", "authority A says HyAgent")
	b := productAuthority(t, reg, "ev.conflict.b", "doc#b", "authority B says the user")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.conflict.a", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: a.EvidenceID, Basis: a.Basis})
	contested, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.conflict.b",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyUser,
		EvidenceID: b.EvidenceID, Basis: b.Basis})
	if err != nil {
		t.Fatalf("a disputed claim must be recorded as contested, got %v", err)
	}
	if contested.Accepted() || !contested.Conflicting || contested.ConflictReason == "" {
		t.Fatalf("a disputed claim must state that it is not accepted: %+v", contested)
	}
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateConflict)
	// the first claim is not silently kept as the answer either: the projection reports the conflict
	entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if entry.Party != "" {
		t.Fatalf("a conflicted dimension must not report a party: %+v", entry)
	}
	if _, err := reg.GuardProjection(ctx(), ProjectionProcessTree, res.ResourceID); !errIs(err, ErrProjectionRefused) {
		t.Fatalf("expected the projection to be refused, got %v", err)
	}
}

// 17. An external localhost model runtime must not be projected as HyAgent packaging/lifecycle owned, and
// accepted product authority makes such a claim a conflict rather than a preference.
func TestNegative17ExternalRuntimeIsNotHyAgentResponsibility(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "external-local-model-runtime", Kind: "model_runtime",
		Locator: "http://127.0.0.1:11434", External: true})
	authority := productAuthority(t, reg, "ev.tpr-model-005", "TPR-MODEL-005",
		"仅因调用接口不能推导模型运行时属于 HyAgent")
	for _, dimension := range []Dimension{DimensionLifecycle, DimensionPackaging, DimensionResource} {
		if _, err := reg.RegisterAuthorityConstraint(ctx(), AuthorityConstraint{
			ConstraintID: "constraint." + string(dimension), ResourceID: res.ResourceID, Dimension: dimension,
			ForbiddenParty: PartyHyAgent, Basis: "TPR-MODEL-005", SourceEvidenceID: authority.EvidenceID}); err != nil {
			t.Fatalf("register constraint: %v", err)
		}
	}
	// a caller claiming HyAgent ownership now contradicts accepted authority: the claim is recorded as
	// contested (durable CONFLICT), never accepted and never silently dropped
	for _, dimension := range []Dimension{DimensionLifecycle, DimensionPackaging, DimensionResource} {
		contested, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{
			ClaimID: "claim.owned." + string(dimension), ResourceID: res.ResourceID, Dimension: dimension,
			Party: PartyHyAgent, EvidenceID: authority.EvidenceID,
			Basis: "we probe the endpoint so we own it"})
		if err != nil {
			t.Fatalf("a claim contradicting accepted authority must be recorded as contested: %v", err)
		}
		if contested.Accepted() || contested.ConflictReason == "" {
			t.Fatalf("the claim must be marked as contradicting accepted authority: %+v", contested)
		}
		assertState(t, reg, res.ResourceID, dimension, StateConflict)
		if _, err := reg.GuardProjection(ctx(), ProjectionProcessTree, res.ResourceID); !errIs(err, ErrProjectionRefused) {
			t.Fatalf("an external runtime must not enter the HyAgent process tree: %v", err)
		}
	}
	// the classification never becomes HyAgent-owned
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if attribution.Classification == ClassHyAgentOwned || attribution.Classification == ClassHyAgentManagedExternal {
		t.Fatalf("an external runtime must not be classified as HyAgent-owned: %+v", attribution)
	}
}

// 18. A managed child's KNOWN lifecycle must not spread into DATA / AUTHORITY / PACKAGING.
func TestNegative18ManagedChildDoesNotSpread(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "hyagent-helper", Kind: "helper_process"})
	contract := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "contract.spread",
		Kind: EvidenceManagedResourceContract, Locator: "runtime/managed/contract", Basis: "managed launch",
		ManagedResourceID: res.ResourceID,
		CoveredDimensions: []Dimension{DimensionLifecycle, DimensionResource, DimensionFailure}})
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.spread.lifecycle", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: contract.EvidenceID, Basis: contract.Basis})
	for _, dimension := range []Dimension{DimensionData, DimensionAuthority, DimensionPackaging} {
		assertState(t, reg, res.ResourceID, dimension, StateUnknown)
		if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{
			ClaimID: "claim.spread." + string(dimension), ResourceID: res.ResourceID, Dimension: dimension,
			Party: PartyHyAgent, EvidenceID: contract.EvidenceID, Basis: contract.Basis}); !errIs(err, ErrDimensionNotCovered) {
			t.Fatalf("expected the contract not to cover %s, got %v", dimension, err)
		}
	}
	// a managed-resource contract cannot even be registered with a forbidden coverage
	if _, err := reg.RegisterResponsibilityEvidence(ctx(), ResponsibilityEvidence{EvidenceID: "contract.bad",
		Kind: EvidenceManagedResourceContract, Locator: "runtime/managed/bad", Basis: "over-reaching",
		ManagedResourceID: res.ResourceID,
		CoveredDimensions: []Dimension{DimensionLifecycle, DimensionData}}); !errIs(err, ErrEvidenceInadmissible) {
		t.Fatalf("expected an inadmissible contract coverage, got %v", err)
	}
}

// A re-issued Human decision no longer supports responsibility (digest re-check).
func TestNegativeHumanEvidenceChangeIsFailClosed(t *testing.T) {
	reg, _ := newRegistry(t)
	source := filepath.Join(t.TempDir(), "HRE-20260928-027.md")
	data, err := os.ReadFile(humanEvidencePath(t))
	if err != nil {
		t.Fatalf("read canonical evidence: %v", err)
	}
	if err := os.WriteFile(source, data, 0o644); err != nil {
		t.Fatalf("copy: %v", err)
	}
	res := mustResource(t, reg, Resource{ResourceID: "policy-bound-resource", Kind: "service"})
	ev := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "ev.human", Kind: EvidenceHumanDecision,
		Locator: source, Basis: "a Human decision", HumanEvidenceID: "HRE-20260928-027"})
	if err := os.WriteFile(source, []byte("the Human statement was re-issued"), 0o644); err != nil {
		t.Fatalf("modify: %v", err)
	}
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.human",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyUser,
		EvidenceID: ev.EvidenceID, Basis: ev.Basis}); !errIs(err, ErrEvidenceStale) {
		t.Fatalf("expected ErrEvidenceStale after the Human artifact changed, got %v", err)
	}
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateUnknown)
	if err := os.Remove(source); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.human2",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyUser,
		EvidenceID: ev.EvidenceID, Basis: ev.Basis}); !errIs(err, ErrEvidenceStale) {
		t.Fatalf("expected ErrEvidenceStale after the Human artifact disappeared, got %v", err)
	}
}

// Metamorphic Case A/D (RB analysis §4): changing the deployment location must not change ownership,
// lifecycle, resource or packaging responsibility.
func TestMetamorphicLocationChangeDoesNotChangeResponsibility(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "model-provider", Kind: "model_runtime",
		Locator: "remote-lan://10.0.0.5:11434", External: true})
	ev := productAuthority(t, reg, "ev.provider-boundary", "TPR-CORE-008#provider",
		"the provider owns the runtime; HyAgent integrates only")
	for _, dimension := range []Dimension{DimensionLifecycle, DimensionResource, DimensionPackaging} {
		mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.provider." + string(dimension),
			ResourceID: res.ResourceID, Dimension: dimension, Party: PartyProvider,
			EvidenceID: ev.EvidenceID, Basis: ev.Basis})
	}
	before, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	// only the deployment location changes
	if _, err := reg.RegisterResource(ctx(), Resource{ResourceID: res.ResourceID, Kind: res.Kind,
		Locator: "http://127.0.0.1:11434", External: true}); err != nil {
		t.Fatalf("re-register with a local locator: %v", err)
	}
	after, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query after: %v", err)
	}
	if after.Classification != before.Classification {
		t.Fatalf("location change altered the classification: %s -> %s", before.Classification, after.Classification)
	}
	for i := range before.Dimensions {
		if before.Dimensions[i].State != after.Dimensions[i].State ||
			before.Dimensions[i].Party != after.Dimensions[i].Party {
			t.Fatalf("location change altered %s: %+v -> %+v", before.Dimensions[i].Dimension,
				before.Dimensions[i], after.Dimensions[i])
		}
	}
	if after.Classification != ClassProviderManagedRemote {
		t.Fatalf("expected PROVIDER_MANAGED_REMOTE regardless of locality: %+v", after)
	}
}
