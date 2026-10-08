package responsibility

import (
	"strings"
	"testing"
)

// #124 P1 rework: the conflict projection is one durable current state per (resource, dimension). The
// dimensions are orthogonal, so several conflicts may coexist on one resource, each resolved on its own.

// conflictFixture builds one resource with a conflicted LIFECYCLE and PACKAGING and a KNOWN RESOURCE.
func conflictFixture(t *testing.T, reg *Registry) (Resource, map[string]ResponsibilityClaim) {
	t.Helper()
	res := mustResource(t, reg, Resource{ResourceID: "multi-conflict-service", Kind: "service", External: true})
	lifecycleA := productAuthority(t, reg, "ev.mc.lifecycle.a", "doc#lifecycle-a", "authority says HyAgent")
	lifecycleB := productAuthority(t, reg, "ev.mc.lifecycle.b", "doc#lifecycle-b", "authority says the provider")
	packagingC := productAuthority(t, reg, "ev.mc.packaging.c", "doc#packaging-c", "authority says HyAgent")
	packagingD := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "ev.mc.packaging.d",
		Kind: EvidenceHumanDecision, Locator: humanEvidencePath(t), Basis: "a Human decision says the user",
		HumanEvidenceID: "HRE-20260928-027"})
	resourceE := productAuthority(t, reg, "ev.mc.resource.e", "doc#resource-e", "authority says HyAgent owns the budget")

	claims := map[string]ResponsibilityClaim{}
	claims["lifecycle.a"] = mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.mc.lifecycle.a",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyHyAgent,
		EvidenceID: lifecycleA.EvidenceID, Basis: lifecycleA.Basis})
	claims["lifecycle.b"] = mustContested(t, reg, WriteClaimInput{ClaimID: "claim.mc.lifecycle.b",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyProvider,
		EvidenceID: lifecycleB.EvidenceID, Basis: lifecycleB.Basis})
	claims["packaging.c"] = mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.mc.packaging.c",
		ResourceID: res.ResourceID, Dimension: DimensionPackaging, Party: PartyHyAgent,
		EvidenceID: packagingC.EvidenceID, Basis: packagingC.Basis})
	claims["packaging.d"] = mustContested(t, reg, WriteClaimInput{ClaimID: "claim.mc.packaging.d",
		ResourceID: res.ResourceID, Dimension: DimensionPackaging, Party: PartyUser,
		EvidenceID: packagingD.EvidenceID, Basis: packagingD.Basis})
	claims["resource.e"] = mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.mc.resource.e",
		ResourceID: res.ResourceID, Dimension: DimensionResource, Party: PartyHyAgent,
		EvidenceID: resourceE.EvidenceID, Basis: resourceE.Basis})
	return res, claims
}

// mustContested records a claim that disagrees with a current claim: it must be recorded durably as
// contested instead of being accepted or discarded.
func mustContested(t *testing.T, reg *Registry, in WriteClaimInput) ResponsibilityClaim {
	t.Helper()
	claim, err := reg.WriteResponsibilityClaim(ctx(), in)
	if err != nil {
		t.Fatalf("write contested claim %s: %v", in.ClaimID, err)
	}
	if claim.Accepted() || !claim.Conflicting || claim.ConflictReason == "" {
		t.Fatalf("claim %s must be recorded as contested: %+v", in.ClaimID, claim)
	}
	return claim
}

// 10.A / 10.B — simultaneous conflicts plus an unaffected dimension.
func TestMultiDimensionalConflictsCoexist(t *testing.T) {
	reg, _ := newRegistry(t)
	res, _ := conflictFixture(t, reg)

	for _, dimension := range []Dimension{DimensionLifecycle, DimensionPackaging} {
		entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, dimension)
		if err != nil {
			t.Fatalf("who: %v", err)
		}
		if entry.State != StateConflict || entry.Party != "" {
			t.Fatalf("%s must be CONFLICT: %+v", dimension, entry)
		}
		if len(entry.ConflictIDs) != 1 || entry.ConflictIDs[0] != conflictID(res.ResourceID, dimension) {
			t.Fatalf("%s must report its own conflict identity: %+v", dimension, entry)
		}
	}
	lifecycle, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil || lifecycle == nil {
		t.Fatalf("lifecycle conflict: %+v (%v)", lifecycle, err)
	}
	packaging, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionPackaging)
	if err != nil || packaging == nil {
		t.Fatalf("packaging conflict: %+v (%v)", packaging, err)
	}
	if lifecycle.ConflictID == packaging.ConflictID {
		t.Fatalf("two dimensions cannot share one conflict identity: %s", lifecycle.ConflictID)
	}
	// the first conflict was not displaced by the second
	if len(lifecycle.ClaimIDs) != 2 || !contains(lifecycle.ClaimIDs, "claim.mc.lifecycle.a") ||
		!contains(lifecycle.ClaimIDs, "claim.mc.lifecycle.b") {
		t.Fatalf("the lifecycle conflict lost its claims: %+v", lifecycle)
	}
	if contains(lifecycle.ClaimIDs, "claim.mc.packaging.c") || contains(lifecycle.Parties, string(PartyUser)) {
		t.Fatalf("the lifecycle conflict absorbed the packaging conflict: %+v", lifecycle)
	}
	if len(packaging.ClaimIDs) != 2 || !contains(packaging.ClaimIDs, "claim.mc.packaging.d") {
		t.Fatalf("the packaging conflict lost its claims: %+v", packaging)
	}
	conflicts, err := reg.CurrentConflicts(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("current conflicts: %v", err)
	}
	if len(conflicts) != 2 {
		t.Fatalf("QueryResource must report every conflicted dimension: %+v", conflicts)
	}

	// the third dimension is untouched by both conflicts
	entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionResource)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if entry.State != StateKnown || entry.Party != PartyHyAgent || entry.ClaimID != "claim.mc.resource.e" {
		t.Fatalf("RESOURCE must stay KNOWN while other dimensions conflict: %+v", entry)
	}
	for _, dimension := range []Dimension{DimensionFailure, DimensionData, DimensionAuthority} {
		if entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, dimension); err != nil ||
			entry.State != StateUnknown {
			t.Fatalf("%s has no basis and must stay UNKNOWN: %+v (%v)", dimension, entry, err)
		}
	}

	// QueryResource reports all six dimensions with their independent states
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	states := map[Dimension]ResponsibilityState{}
	for _, dim := range attribution.Dimensions {
		states[dim.Dimension] = dim.State
	}
	want := map[Dimension]ResponsibilityState{
		DimensionLifecycle: StateConflict, DimensionPackaging: StateConflict,
		DimensionResource: StateKnown, DimensionFailure: StateUnknown,
		DimensionData: StateUnknown, DimensionAuthority: StateUnknown,
	}
	for dimension, wantState := range want {
		if states[dimension] != wantState {
			t.Fatalf("%s = %s, want %s (all: %+v)", dimension, states[dimension], wantState, states)
		}
	}
}

// 10.C / 11.2 / 11.3 — independent resolution.
func TestMultiDimensionalConflictsResolveIndependently(t *testing.T) {
	reg, dir := newRegistry(t)
	res, _ := conflictFixture(t, reg)

	// resolve only LIFECYCLE
	if _, err := reg.SupersedeResponsibilityClaim(ctx(), "claim.mc.lifecycle.b",
		"superseded by accepted authority"); err != nil {
		t.Fatalf("supersede lifecycle: %v", err)
	}
	lifecycle, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if lifecycle.State != StateKnown || lifecycle.Party != PartyHyAgent || lifecycle.ClaimID != "claim.mc.lifecycle.a" {
		t.Fatalf("LIFECYCLE must resolve to the surviving claim: %+v", lifecycle)
	}
	if conflict, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionLifecycle); err != nil || conflict != nil {
		t.Fatalf("the lifecycle conflict must be resolved: %+v (%v)", conflict, err)
	}
	packaging, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionPackaging)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if packaging.State != StateConflict {
		t.Fatalf("resolving LIFECYCLE must not resolve PACKAGING: %+v", packaging)
	}
	if conflict, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionPackaging); err != nil || conflict == nil {
		t.Fatalf("the packaging conflict must still exist: %+v (%v)", conflict, err)
	}
	resource, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionResource)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if resource.State != StateKnown || resource.Party != PartyHyAgent {
		t.Fatalf("resolving a conflict must not disturb an unrelated dimension: %+v", resource)
	}

	// restart with one dimension resolved and one still conflicted
	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	if entry, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle); err != nil ||
		entry.State != StateKnown {
		t.Fatalf("the resolved dimension must survive a restart: %+v (%v)", entry, err)
	}
	if entry, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionPackaging); err != nil ||
		entry.State != StateConflict {
		t.Fatalf("the unresolved dimension must survive a restart as CONFLICT: %+v (%v)", entry, err)
	}

	// resolve PACKAGING as well: LIFECYCLE keeps its resolved state
	if _, err := reopened.SupersedeResponsibilityClaim(ctx(), "claim.mc.packaging.d",
		"superseded by accepted authority"); err != nil {
		t.Fatalf("supersede packaging: %v", err)
	}
	if entry, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionPackaging); err != nil ||
		entry.State != StateKnown || entry.Party != PartyHyAgent {
		t.Fatalf("PACKAGING must resolve to the surviving claim: %+v (%v)", entry, err)
	}
	if entry, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle); err != nil ||
		entry.State != StateKnown || entry.Party != PartyHyAgent {
		t.Fatalf("resolving PACKAGING must not change LIFECYCLE: %+v (%v)", entry, err)
	}
	conflicts, err := reopened.CurrentConflicts(ctx(), res.ResourceID)
	if err != nil || len(conflicts) != 0 {
		t.Fatalf("both conflicts must be resolved: %+v (%v)", conflicts, err)
	}
	// history is preserved for both dimensions
	for _, claimID := range []string{"claim.mc.lifecycle.b", "claim.mc.packaging.d"} {
		claim, err := reopened.CurrentClaim(ctx(), claimID)
		if err != nil {
			t.Fatalf("superseded history %s: %v", claimID, err)
		}
		if !claim.Superseded {
			t.Fatalf("%s must remain auditable as superseded: %+v", claimID, claim)
		}
	}
}

// 11.5 / 11.6 / 11.7 — Explain and the Projection Guard are per dimension.
func TestMultiDimensionalConflictExplainAndProjections(t *testing.T) {
	reg, _ := newRegistry(t)
	res, _ := conflictFixture(t, reg)

	explanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if len(explanation.Conflicts) != 1 ||
		explanation.Conflicts[0].ConflictID != conflictID(res.ResourceID, DimensionLifecycle) {
		t.Fatalf("explain must show exactly this dimension's conflict: %+v", explanation.Conflicts)
	}
	joined := strings.Join(explanation.Reasons, " | ")
	if strings.Contains(joined, string(DimensionPackaging)) ||
		strings.Contains(joined, "claim.mc.packaging") {
		t.Fatalf("explain(LIFECYCLE) must not reference the packaging conflict: %s", joined)
	}
	packagingExplanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionPackaging)
	if err != nil {
		t.Fatalf("explain packaging: %v", err)
	}
	if len(packagingExplanation.Conflicts) != 1 ||
		packagingExplanation.Conflicts[0].ConflictID != conflictID(res.ResourceID, DimensionPackaging) {
		t.Fatalf("explain(PACKAGING) must show its own conflict: %+v", packagingExplanation.Conflicts)
	}
	resourceExplanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionResource)
	if err != nil {
		t.Fatalf("explain resource: %v", err)
	}
	if resourceExplanation.State != StateKnown || len(resourceExplanation.Conflicts) != 0 {
		t.Fatalf("a KNOWN dimension must not inherit another dimension's conflict: %+v", resourceExplanation)
	}

	// PROCESS_TREE depends on LIFECYCLE, which is conflicted here
	decision, err := reg.GuardProjection(ctx(), ProjectionProcessTree, res.ResourceID)
	if !errIs(err, ErrProjectionRefused) || decision.State != StateConflict ||
		decision.Dimension != DimensionLifecycle {
		t.Fatalf("ProcessTree must be refused on the lifecycle conflict: %+v (%v)", decision, err)
	}
	// INSTALLER depends on PACKAGING, which is conflicted as well
	decision, err = reg.GuardProjection(ctx(), ProjectionInstaller, res.ResourceID)
	if !errIs(err, ErrProjectionRefused) || decision.Dimension != DimensionPackaging {
		t.Fatalf("Installer must be refused on the packaging conflict: %+v (%v)", decision, err)
	}
	// RESOURCE_BUDGET depends on RESOURCE, which is KNOWN: an unrelated conflict must not block it
	decision, err = reg.GuardProjection(ctx(), ProjectionResourceBudget, res.ResourceID)
	if err != nil {
		t.Fatalf("ResourceBudget must not be blocked by unrelated conflicts: %v", err)
	}
	if !decision.Allowed || decision.Party != PartyHyAgent || decision.Dimension != DimensionResource {
		t.Fatalf("unexpected resource-budget decision: %+v", decision)
	}

	// now resolve LIFECYCLE only: ProcessTree becomes allowed while Installer stays refused
	if _, err := reg.SupersedeResponsibilityClaim(ctx(), "claim.mc.lifecycle.b", "resolved by authority"); err != nil {
		t.Fatalf("supersede lifecycle: %v", err)
	}
	decision, err = reg.GuardProjection(ctx(), ProjectionProcessTree, res.ResourceID)
	if err != nil {
		t.Fatalf("ProcessTree should be allowed once its own dimension resolves: %v", err)
	}
	if !decision.Allowed || decision.Party != PartyHyAgent || decision.Dimension != DimensionLifecycle {
		t.Fatalf("unexpected process-tree decision: %+v", decision)
	}
	decision, err = reg.GuardProjection(ctx(), ProjectionInstaller, res.ResourceID)
	if !errIs(err, ErrProjectionRefused) || decision.State != StateConflict {
		t.Fatalf("Installer must stay refused while PACKAGING conflicts: %+v (%v)", decision, err)
	}
	// and resolving PACKAGING does not disturb LIFECYCLE's now-allowed projection
	if _, err := reg.SupersedeResponsibilityClaim(ctx(), "claim.mc.packaging.d", "resolved by authority"); err != nil {
		t.Fatalf("supersede packaging: %v", err)
	}
	decision, err = reg.GuardProjection(ctx(), ProjectionInstaller, res.ResourceID)
	if err != nil || !decision.Allowed || decision.Party != PartyHyAgent {
		t.Fatalf("Installer should be allowed once PACKAGING resolves: %+v (%v)", decision, err)
	}
	if decision, err := reg.GuardProjection(ctx(), ProjectionProcessTree, res.ResourceID); err != nil ||
		!decision.Allowed || decision.Party != PartyHyAgent {
		t.Fatalf("LIFECYCLE must stay resolved: %+v (%v)", decision, err)
	}
}

// 11.10 / 12 — a failing conflict mutation in one dimension must not damage another dimension's current
// state, and must not leave a half-projected attribution.
func TestMultiDimensionalConflictFailureIsolation(t *testing.T) {
	reg, dir := newRegistry(t)
	res, _ := conflictFixture(t, reg)

	authorityA := productAuthority(t, reg, "ev.mc.authority.a", "doc#authority-a", "authority says HyAgent")
	authorityB := productAuthority(t, reg, "ev.mc.authority.b", "doc#authority-b", "authority says the user")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.mc.authority.a", ResourceID: res.ResourceID,
		Dimension: DimensionAuthority, Party: PartyHyAgent, EvidenceID: authorityA.EvidenceID,
		Basis: authorityA.Basis})
	assertState(t, reg, res.ResourceID, DimensionAuthority, StateKnown)
	lifecycleBefore, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil || lifecycleBefore == nil {
		t.Fatalf("lifecycle conflict: %+v (%v)", lifecycleBefore, err)
	}
	attributionBefore, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}

	// injecting a failure while a *third* dimension's conflict projection is being written rolls that
	// mutation back and leaves every other dimension exactly as it was
	injectFault(reg, "conflict.project")
	if _, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.mc.authority.b",
		ResourceID: res.ResourceID, Dimension: DimensionAuthority, Party: PartyUser,
		EvidenceID: authorityB.EvidenceID, Basis: authorityB.Basis}); err == nil {
		t.Fatal("injected failure was not surfaced")
	}
	reg.fault = nil
	assertClaimAbsent(t, reg, "claim.mc.authority.b")
	if _, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionAuthority); err != nil {
		t.Fatalf("who: %v", err)
	}
	// the failed mutation left its own dimension on its previous, committed state
	assertState(t, reg, res.ResourceID, DimensionAuthority, StateKnown)
	if conflict, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionAuthority); err != nil || conflict != nil {
		t.Fatalf("half state: an authority conflict was projected by a rolled-back mutation: %+v (%v)", conflict, err)
	}

	lifecycleAfter, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil || lifecycleAfter == nil {
		t.Fatalf("the lifecycle conflict must survive a failed mutation elsewhere: %+v (%v)", lifecycleAfter, err)
	}
	if lifecycleAfter.ConflictID != lifecycleBefore.ConflictID ||
		len(lifecycleAfter.ClaimIDs) != len(lifecycleBefore.ClaimIDs) {
		t.Fatalf("the lifecycle conflict changed: %+v -> %+v", lifecycleBefore, lifecycleAfter)
	}
	packaging, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionPackaging)
	if err != nil || packaging == nil || len(packaging.ClaimIDs) != 2 {
		t.Fatalf("the packaging conflict must be intact: %+v (%v)", packaging, err)
	}
	attributionAfter, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(attributionAfter.Dimensions) != len(attributionBefore.Dimensions) {
		t.Fatalf("attribution changed shape: %+v", attributionAfter.Dimensions)
	}
	for i := range attributionBefore.Dimensions {
		before := attributionBefore.Dimensions[i]
		after := attributionAfter.Dimensions[i]
		if before.Dimension != after.Dimension || before.State != after.State || before.Party != after.Party {
			t.Fatalf("dimension %s changed after a failed mutation: %+v -> %+v", before.Dimension, before, after)
		}
	}

	// restart: both conflicts are still there, and nothing half-written became visible
	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	for _, dimension := range []Dimension{DimensionLifecycle, DimensionPackaging} {
		conflict, err := reopened.CurrentConflict(ctx(), res.ResourceID, dimension)
		if err != nil || conflict == nil {
			t.Fatalf("%s conflict must survive the restart: %+v (%v)", dimension, conflict, err)
		}
	}
	if _, err := reopened.CurrentClaim(ctx(), "claim.mc.authority.b"); err == nil {
		t.Fatal("a rolled-back claim is visible after the restart")
	}
	if entry, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionAuthority); err != nil ||
		entry.State != StateKnown || entry.Party != PartyHyAgent {
		t.Fatalf("the failed dimension must read back its committed state: %+v (%v)", entry, err)
	}
}

// 11.1 / 11.4 — a conflict identity collision would be caught here: the second dimension's conflict must
// not overwrite the first, and CurrentConflicts must expose both.
func TestMultiDimensionalConflictIdentityStability(t *testing.T) {
	reg, _ := newRegistry(t)
	res, _ := conflictFixture(t, reg)
	if conflictSubject(res.ResourceID, DimensionLifecycle) == conflictSubject(res.ResourceID, DimensionPackaging) {
		t.Fatal("conflict subjects must differ per dimension")
	}
	if conflictSubject(res.ResourceID, DimensionLifecycle) == conflictSubject("multi-conflict-service-x", DimensionLifecycle) {
		t.Fatal("conflict subjects must differ per resource")
	}
	if !strings.Contains(conflictSubject(res.ResourceID, DimensionLifecycle), res.ResourceID) {
		t.Fatal("the conflict subject must be derived from the resource identity")
	}
	conflicts, err := reg.CurrentConflicts(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("current conflicts: %v", err)
	}
	if len(conflicts) != 2 {
		t.Fatalf("both dimensions must be reported simultaneously: %+v", conflicts)
	}
	for dimension, conflict := range conflicts {
		if conflict.Dimension != dimension {
			t.Fatalf("conflict %+v is filed under %s", conflict, dimension)
		}
	}
	// an unknown dimension is refused rather than silently answered
	if _, err := reg.CurrentConflict(ctx(), res.ResourceID, "TELEPATHY"); !errIs(err, ErrUnknownDimension) {
		t.Fatalf("expected ErrUnknownDimension, got %v", err)
	}
}
