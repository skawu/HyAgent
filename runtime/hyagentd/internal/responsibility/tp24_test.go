package responsibility

import (
	"strings"
	"testing"
)

// TP-24 minimum proof (packet §22). Each proof starts from a real accepted authority and shows that the
// runtime reaches the same conclusion deterministically, including across a restart.

// Proof A — Relation != Responsibility.
//
//	Taken from TPR-MODEL-005 and Detailed Design V2 §5.3: HyAgent calling a local model runtime does not
//	make the runtime HyAgent's responsibility, and its resources do not enter HyAgent's own budget.
func TestTP24ProofA_RelationIsNotResponsibility(t *testing.T) {
	reg, dir := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "external-local-model-runtime", Kind: "model_runtime",
		DisplayName: "user-started local model runtime", Locator: "http://127.0.0.1:11434", External: true})
	mustRelation(t, reg, "rel.hyagent-calls-runtime", RelationCalls, "hyagent-desktop", res.ResourceID)
	mustRelation(t, reg, "rel.hyagent-connects-runtime", RelationConnectsTo, "hyagent-runtime", res.ResourceID)
	mustRelation(t, reg, "rel.hyagent-observes-runtime", RelationObserves, "hyagent-capability-probe", res.ResourceID)

	for _, dimension := range []Dimension{DimensionLifecycle, DimensionPackaging, DimensionResource} {
		entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, dimension)
		if err != nil {
			t.Fatalf("who is responsible for %s: %v", dimension, err)
		}
		if entry.State != StateUnknown || entry.Party != "" {
			t.Fatalf("%s must stay UNKNOWN with only relation facts: %+v", dimension, entry)
		}
	}
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(attribution.Relations) != 3 {
		t.Fatalf("relations must still be visible as relations: %+v", attribution.Relations)
	}
	if attribution.Classification != ClassUnclassified {
		t.Fatalf("a relation must not classify the resource: %+v", attribution)
	}
	explanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	joined := strings.Join(explanation.Reasons, " | ")
	if !strings.Contains(joined, "a relationship never implies responsibility") {
		t.Fatalf("explain must state the invariant: %s", joined)
	}
	if !strings.Contains(joined, "UNKNOWN because no accepted responsibility evidence exists") {
		t.Fatalf("explain must state why it is UNKNOWN: %s", joined)
	}

	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	after, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who after restart: %v", err)
	}
	if after.State != StateUnknown {
		t.Fatalf("UNKNOWN must survive a restart: %+v", after)
	}
}

// Proof B — Managed child resource: an explicit managed launch contract produces KNOWN responsibility for
// exactly the dimensions it covers, and Explain leads back to the contract.
func TestTP24ProofB_ManagedChildResource(t *testing.T) {
	reg, dir := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "hyagent-helper-indexer", Kind: "helper_process",
		DisplayName: "HyAgent launched indexer helper", Locator: "spawned by hyagent-runtime"})
	contract := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "contract.helper-indexer",
		Kind: EvidenceManagedResourceContract, Locator: "runtime/managed/helper-indexer-contract",
		Basis: "HyAgent launches, supervises and reclaims this helper", ManagedResourceID: res.ResourceID,
		CoveredDimensions: []Dimension{DimensionLifecycle, DimensionResource, DimensionFailure}})

	for _, dimension := range contract.CoveredDimensions {
		claim := mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.helper." + string(dimension),
			ResourceID: res.ResourceID, Dimension: dimension, Party: PartyHyAgent,
			PartyRef: "HyAgent runtime supervisor", EvidenceID: contract.EvidenceID, Basis: contract.Basis})
		entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, dimension)
		if err != nil {
			t.Fatalf("who: %v", err)
		}
		if entry.State != StateKnown || entry.Party != PartyHyAgent || entry.ClaimID != claim.ClaimID {
			t.Fatalf("%s must be KNOWN to HyAgent through the contract: %+v", dimension, entry)
		}
	}
	for _, dimension := range []Dimension{DimensionData, DimensionAuthority, DimensionPackaging} {
		entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, dimension)
		if err != nil {
			t.Fatalf("who: %v", err)
		}
		if entry.State != StateUnknown {
			t.Fatalf("%s is not covered by the contract and must stay UNKNOWN: %+v", dimension, entry)
		}
	}
	explanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	joined := strings.Join(explanation.Reasons, " | ")
	if !strings.Contains(joined, contract.EvidenceID) || !strings.Contains(joined, "MANAGED_RESOURCE_CONTRACT") {
		t.Fatalf("explain must lead back to the managed resource contract: %s", joined)
	}
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if attribution.Classification != ClassHyAgentOwned {
		t.Fatalf("a HyAgent-launched owned helper is HYAGENT_OWNED: %+v", attribution)
	}

	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	after, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who after restart: %v", err)
	}
	if after.State != StateKnown || after.Party != PartyHyAgent {
		t.Fatalf("KNOWN responsibility must survive a restart: %+v", after)
	}
}

// Proof C — Conflict: two current authority claims disagree, the runtime reports CONFLICT, and only an
// accepted supersession resolves it.
func TestTP24ProofC_ConflictAndAcceptedResolution(t *testing.T) {
	reg, dir := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "contested-service", Kind: "service", External: true})
	first := productAuthority(t, reg, "ev.contested.product", "TPR-CORE-008#a",
		"an accepted product decision assigns lifecycle responsibility to HyAgent")
	second := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "ev.contested.human",
		Kind: EvidenceHumanDecision, Locator: humanEvidencePath(t), Basis: "a Human decision assigns it elsewhere",
		HumanEvidenceID: "HRE-20260928-027"})

	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.contested.a", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: first.EvidenceID, Basis: first.Basis})

	contested, err := reg.WriteResponsibilityClaim(ctx(), WriteClaimInput{ClaimID: "claim.contested.b",
		ResourceID: res.ResourceID, Dimension: DimensionLifecycle, Party: PartyProvider,
		EvidenceID: second.EvidenceID, Basis: second.Basis})
	if err != nil {
		t.Fatalf("a disputed claim must be recorded durably, got %v", err)
	}
	if contested.Accepted() || !contested.Conflicting {
		t.Fatalf("the disputed claim must not claim acceptance: %+v", contested)
	}

	entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if entry.State != StateConflict || entry.Party != "" {
		t.Fatalf("the guard must report CONFLICT and no party: %+v", entry)
	}
	conflict, err := reg.CurrentConflict(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil || conflict == nil {
		t.Fatalf("the conflict must be durable and queryable: %+v (%v)", conflict, err)
	}
	if len(conflict.ClaimIDs) != 2 || conflict.Resolved {
		t.Fatalf("unexpected conflict projection: %+v", conflict)
	}
	if conflict.ConflictID != conflictID(res.ResourceID, DimensionLifecycle) {
		t.Fatalf("the conflict identity must be (resource, dimension): %+v", conflict)
	}
	// the conflict is scoped to its own dimension: no other dimension reports one
	conflicts, err := reg.CurrentConflicts(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("current conflicts: %v", err)
	}
	if len(conflicts) != 1 {
		t.Fatalf("only the conflicted dimension may report a conflict: %+v", conflicts)
	}
	if _, ok := conflicts[DimensionLifecycle]; !ok {
		t.Fatalf("the lifecycle conflict is missing: %+v", conflicts)
	}
	decision, err := reg.GuardProjection(ctx(), ProjectionProcessTree, res.ResourceID)
	if !errIs(err, ErrProjectionRefused) || decision.State != StateConflict {
		t.Fatalf("a conflicted dimension must block projection: %+v (%v)", decision, err)
	}

	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	if entry, err := reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle); err != nil ||
		entry.State != StateConflict {
		t.Fatalf("CONFLICT must survive a restart: %+v (%v)", entry, err)
	}

	// resolution requires an accepted supersession; nothing picks a side automatically
	if _, err := reopened.SupersedeResponsibilityClaim(ctx(), "claim.contested.a",
		"superseded by the Human decision HRE-20260928-027"); err != nil {
		t.Fatalf("supersede: %v", err)
	}
	entry, err = reopened.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who after resolution: %v", err)
	}
	if entry.State != StateKnown || entry.Party != PartyProvider {
		t.Fatalf("after accepted supersession the surviving claim must be KNOWN: %+v", entry)
	}
	conflict, err = reopened.CurrentConflict(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil || conflict != nil {
		t.Fatalf("the conflict projection must be resolved: %+v (%v)", conflict, err)
	}
}

// Proof D — restart keeps the whole attribution surface consistent (relations, evidence, claims,
// attribution projection) and nothing degrades into a guess.
func TestTP24ProofD_RestartKeepsAttributionQueryable(t *testing.T) {
	reg, dir := newRegistry(t)
	managed := mustResource(t, reg, Resource{ResourceID: "hyagent-helper-worker", Kind: "helper_process"})
	external := mustResource(t, reg, Resource{ResourceID: "external-database", Kind: "database",
		Locator: "postgres://127.0.0.1:5432", External: true})
	mustRelation(t, reg, "rel.hyagent-uses-db", RelationUses, "hyagent-runtime", external.ResourceID)
	contract := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "contract.worker",
		Kind: EvidenceManagedResourceContract, Locator: "runtime/managed/worker-contract",
		Basis: "managed launch contract", ManagedResourceID: managed.ResourceID,
		CoveredDimensions: []Dimension{DimensionLifecycle, DimensionFailure}})
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.worker.lifecycle", ResourceID: managed.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, EvidenceID: contract.EvidenceID,
		Basis: contract.Basis})

	before, err := reg.QueryResource(ctx(), managed.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	beforeExternal, err := reg.QueryResource(ctx(), external.ResourceID)
	if err != nil {
		t.Fatalf("query external: %v", err)
	}
	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	after, err := reopened.QueryResource(ctx(), managed.ResourceID)
	if err != nil {
		t.Fatalf("query after restart: %v", err)
	}
	if after.Classification != before.Classification || len(after.Dimensions) != len(before.Dimensions) {
		t.Fatalf("attribution changed across restart: %+v -> %+v", before, after)
	}
	for i := range before.Dimensions {
		if before.Dimensions[i].State != after.Dimensions[i].State ||
			before.Dimensions[i].Party != after.Dimensions[i].Party {
			t.Fatalf("dimension %s changed across restart: %+v -> %+v", before.Dimensions[i].Dimension,
				before.Dimensions[i], after.Dimensions[i])
		}
	}
	afterExternal, err := reopened.QueryResource(ctx(), external.ResourceID)
	if err != nil {
		t.Fatalf("query external after restart: %v", err)
	}
	if afterExternal.Classification != ClassUnclassified ||
		afterExternal.Classification != beforeExternal.Classification {
		t.Fatalf("the external database must not become classified across a restart: %+v -> %+v",
			beforeExternal, afterExternal)
	}
	if len(afterExternal.Relations) != 1 {
		t.Fatalf("relations must survive: %+v", afterExternal.Relations)
	}
	if entry, err := reopened.WhoIsResponsible(ctx(), external.ResourceID, DimensionLifecycle); err != nil ||
		entry.State != StateUnknown {
		t.Fatalf("the external database lifecycle must stay UNKNOWN: %+v (%v)", entry, err)
	}
	if v, err := reopened.SchemaVersion(ctx()); err != nil || v != 11 {
		t.Fatalf("schema version changed: %d (%v)", v, err)
	}
}
