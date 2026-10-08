package responsibility

import (
	"errors"
	"fmt"
	"testing"
)

// Packet §24: one logical responsibility mutation is one factstore transaction, and a failure at any stage
// rolls the whole thing back. Rollback is proven with deterministic stage injection, never assumed.

func injectFault(reg *Registry, stages ...string) {
	fail := map[string]bool{}
	for _, s := range stages {
		fail[s] = true
	}
	reg.fault = func(stage string) error {
		if fail[stage] {
			return fmt.Errorf("injected persistence failure at stage %q", stage)
		}
		return nil
	}
}

func assertClaimAbsent(t *testing.T, reg *Registry, claimID string) {
	t.Helper()
	if _, err := reg.CurrentClaim(ctx(), claimID); err == nil {
		t.Fatalf("half state: claim %s was committed by a rolled-back mutation", claimID)
	}
}

func TestAtomicityClaimAndAttributionRollBackTogether(t *testing.T) {
	for _, stage := range []string{"responsibility.claim", "attribution.project"} {
		t.Run(stage, func(t *testing.T) {
			reg, _ := newRegistry(t)
			res := mustResource(t, reg, Resource{ResourceID: "atomic-resource", Kind: "service"})
			ev := productAuthority(t, reg, "ev.atomic", "doc#atomic", "an accepted decision")
			injectFault(reg, stage)
			if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.atomic",
				ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyHyAgent,
				EvidenceID: ev.EvidenceID, Basis: ev.Basis}); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			}
			reg.fault = nil
			assertClaimAbsent(t, reg, "claim.atomic")
			assertState(t, reg, res.ResourceID, DimensionLifecycle, StateUnknown)
			// the attribution projection must not have moved for the claim either
			if _, err := reg.store.CurrentFact(ctx(), KindAttribution, res.ResourceID, reg.scope); err == nil {
				t.Fatal("half state: an attribution projection exists without its claim")
			}
			// the same call succeeds once persistence works again
			mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.atomic", ResourceID: res.ResourceID,
				Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: ev.EvidenceID, Basis: ev.Basis})
			assertState(t, reg, res.ResourceID, DimensionLifecycle, StateKnown)
		})
	}
}

func TestAtomicityConflictProjectionRollsBack(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "atomic-contested", Kind: "service", External: true})
	a := productAuthority(t, reg, "ev.atomic.a", "doc#a", "authority A")
	b := productAuthority(t, reg, "ev.atomic.b", "doc#b", "authority B")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.atomic.a", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: a.EvidenceID, Basis: a.Basis})

	injectFault(reg, "conflict.project")
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.atomic.b",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyUser,
		EvidenceID: b.EvidenceID, Basis: b.Basis}); err == nil {
		t.Fatal("injected failure was not surfaced")
	}
	reg.fault = nil
	assertClaimAbsent(t, reg, "claim.atomic.b")
	if conflict, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionLifecycle); err != nil || conflict != nil {
		t.Fatalf("half state: a conflict projection exists without its claim: %+v (%v)", conflict, err)
	}
	// the first claim is untouched and still KNOWN
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateKnown)
	// retry: the conflict is now recorded durably together with the disagreeing claim
	contested, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.atomic.b",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyUser,
		EvidenceID: b.EvidenceID, Basis: b.Basis})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if !contested.Conflicting {
		t.Fatalf("the disagreeing claim must be recorded as contested: %+v", contested)
	}
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateConflict)
}

func TestAtomicityEvidenceAndConstraintRollBack(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "atomic-evidence", Kind: "service", External: true})
	authority := productAuthority(t, reg, "ev.atomic.authority", "doc#authority", "accepted authority")

	injectFault(reg, "evidence.register")
	if _, err := reg.RegisterResponsibilityEvidence(ctx(), ResponsibilityEvidence{EvidenceID: "ev.atomic.new",
		Kind: EvidenceProductAuthority, Locator: "doc#new", Basis: "an accepted decision"}); err == nil {
		t.Fatal("injected failure was not surfaced")
	}
	reg.fault = nil
	if _, err := reg.CurrentResponsibilityEvidence(ctx(), "ev.atomic.new"); err == nil {
		t.Fatal("half state: an evidence fact survived a rolled-back registration")
	}

	injectFault(reg, "constraint.register")
	if _, err := reg.RegisterAuthorityConstraint(ctx(), AuthorityConstraint{ConstraintID: "constraint.atomic",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, ForbiddenParty: PartyHyAgent,
		Basis: "TPR-MODEL-005", SourceEvidenceID: authority.EvidenceID}); err == nil {
		t.Fatal("injected failure was not surfaced")
	}
	reg.fault = nil
	if _, err := reg.CurrentAuthorityConstraint(ctx(), "constraint.atomic"); err == nil {
		t.Fatal("half state: a constraint survived a rolled-back registration")
	}
	// with the constraint rolled back, the claim that would have violated it is accepted
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.atomic.authority", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: authority.EvidenceID,
		Basis: authority.Basis})
	assertState(t, reg, res.ResourceID, DimensionLifecycle, StateKnown)
}

func TestAtomicityResourceAndRelation(t *testing.T) {
	reg, _ := newRegistry(t)
	injectFault(reg, "resource.register")
	if _, err := reg.RegisterResource(ctx(), Resource{ResourceID: "atomic-resource", Kind: "service"}); err == nil {
		t.Fatal("injected failure was not surfaced")
	}
	reg.fault = nil
	if _, err := reg.CurrentResource(ctx(), "atomic-resource"); err == nil {
		t.Fatal("half state: a resource survived a rolled-back registration")
	}
	res := mustResource(t, reg, Resource{ResourceID: "atomic-resource", Kind: "service"})
	injectFault(reg, "relation.record")
	if _, err := reg.RecordRelation(ctx(), Relation{RelationID: "rel.atomic", Kind: RelationCalls,
		From: "hyagent-runtime", ResourceID: res.ResourceID}); err == nil {
		t.Fatal("injected failure was not surfaced")
	}
	reg.fault = nil
	if _, err := reg.CurrentRelation(ctx(), "rel.atomic"); err == nil {
		t.Fatal("half state: a relation survived a rolled-back record")
	}
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(attribution.Relations) != 0 {
		t.Fatalf("a rolled-back relation is visible: %+v", attribution.Relations)
	}
}

// Commit success: every part of one logical mutation becomes visible together, and a restart observes the
// same state (packet §24 / TP-24 Proof D).
func TestAtomicityCommitSuccessAndRestart(t *testing.T) {
	reg, dir := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "committed-resource", Kind: "helper_process"})
	contract := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "contract.committed",
		Kind: EvidenceManagedResourceContract, Locator: "runtime/managed/committed", Basis: "managed launch",
		ManagedResourceID: res.ResourceID,
		CoveredDimensions: []Dimension{DimensionLifecycle, DimensionFailure}})
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.committed", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: contract.EvidenceID,
		Basis: contract.Basis})

	claims, err := reg.CurrentClaims(ctx(), res.ResourceID)
	if err != nil || len(claims) != 1 {
		t.Fatalf("claim not committed: %+v (%v)", claims, err)
	}
	fact, err := reg.store.CurrentFact(ctx(), KindAttribution, res.ResourceID, reg.scope)
	if err != nil {
		t.Fatalf("attribution projection must exist together with the claim: %v", err)
	}
	if len(fact.Payload) == 0 {
		t.Fatal("attribution projection is empty")
	}
	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	entry, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who after reopen: %v", err)
	}
	if entry.State != StateKnown || entry.Party != PartyHyAgent {
		t.Fatalf("committed responsibility changed across restart: %+v", entry)
	}
	attrs, err := reopened.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query after reopen: %v", err)
	}
	if len(attrs.Dimensions) != len(AllDimensions()) {
		t.Fatalf("attribution projection is incomplete after restart: %+v", attrs.Dimensions)
	}
	conflicts, err := reopened.CurrentConflicts(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("conflict query after reopen: %v", err)
	}
	if len(conflicts) != 0 {
		t.Fatalf("no conflict was written, but reopen reports %+v", conflicts)
	}
	if err := errors.Join(); err != nil {
		t.Fatal(err)
	}
}
