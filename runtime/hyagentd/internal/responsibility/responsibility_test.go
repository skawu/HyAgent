package responsibility

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Shared fixtures. Every fixture drives the real public API: a resource, a relation, an evidence basis and
// a validated claim. No test may write a responsibility fact without going through the write validator.

func newRegistry(t *testing.T) (*Registry, string) {
	t.Helper()
	dir := t.TempDir()
	r, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("open registry: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, dir
}

func ctx() context.Context { return context.Background() }

// repoRoot locates the workspace root from this package directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))
}

func humanEvidencePath(t *testing.T) string {
	t.Helper()
	p := filepath.Join(repoRoot(t), ".agents", "requirements", "evidence",
		"HRE-20260928-027-local-build-test-default-workflow-opt-in.md")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("canonical Human evidence missing: %v", err)
	}
	return p
}

func mustResource(t *testing.T, reg *Registry, res Resource) Resource {
	t.Helper()
	out, err := reg.RegisterResource(ctx(), res)
	if err != nil {
		t.Fatalf("register resource %s: %v", res.ResourceID, err)
	}
	return out
}

func mustRelation(t *testing.T, reg *Registry, id string, kind RelationKind, from, resourceID string) Relation {
	t.Helper()
	out, err := reg.RecordRelation(ctx(), Relation{RelationID: id, Kind: kind, From: from, ResourceID: resourceID})
	if err != nil {
		t.Fatalf("record relation %s: %v", id, err)
	}
	return out
}

func mustEvidence(t *testing.T, reg *Registry, ev ResponsibilityEvidence) ResponsibilityEvidence {
	t.Helper()
	out, err := reg.RegisterResponsibilityEvidence(ctx(), ev)
	if err != nil {
		t.Fatalf("register evidence %s: %v", ev.EvidenceID, err)
	}
	return out
}

func mustClaim(t *testing.T, reg *Registry, in WriteClaimInput) ResponsibilityClaim {
	t.Helper()
	out, err := reg.WriteResponsibilityClaim(ctx(), in)
	if err != nil {
		t.Fatalf("write claim %s: %v", in.ClaimID, err)
	}
	return out
}

// productAuthority returns a product-authority evidence basis, the accepted form of "an accepted Product
// decision says so".
func productAuthority(t *testing.T, reg *Registry, id, locator, basis string) ResponsibilityEvidence {
	t.Helper()
	return mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: id, Kind: EvidenceProductAuthority,
		Locator: locator, Basis: basis})
}

// --- positive scenarios ------------------------------------------------------------------------------

func TestResourceIdentityAndAttributionBasics(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "hyagent-helper-cache-writer", Kind: "helper_process",
		DisplayName: "cache writer helper", Locator: "spawned by HyAgent runtime"})
	if res.Revision != 1 || res.Superseded {
		t.Fatalf("unexpected resource: %+v", res)
	}
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(attribution.Dimensions) != len(AllDimensions()) {
		t.Fatalf("expected every dimension to be reported: %+v", attribution.Dimensions)
	}
	for _, entry := range attribution.Dimensions {
		if entry.State != StateUnknown || entry.Party != "" {
			t.Fatalf("a resource with no claims must be UNKNOWN everywhere: %+v", entry)
		}
	}
	if attribution.Classification != ClassUnclassified {
		t.Fatalf("classification must not be guessed: %+v", attribution)
	}
}

func TestClaimBecomesKnownAndExplainShowsTheChain(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "hyagent-helper-cache-writer", Kind: "helper_process"})
	ev := productAuthority(t, reg, "ev.helper-contract", "TPR-FORM-005", "accepted product decision on Desktop runtime boundary")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.lifecycle", ResourceID: res.ResourceID,
		Dimension: DimensionLifecycle, Party: PartyHyAgent, PartyRef: "HyAgent Desktop runtime",
		EvidenceID: ev.EvidenceID, Basis: ev.Basis, AssertedBy: "executor"})

	entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("who is responsible: %v", err)
	}
	if entry.State != StateKnown || entry.Party != PartyHyAgent || entry.ClaimID != "claim.lifecycle" {
		t.Fatalf("expected KNOWN/HYAGENT: %+v", entry)
	}
	if entry.EvidenceID != ev.EvidenceID {
		t.Fatalf("attribution must carry its evidence basis: %+v", entry)
	}

	explanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.Claim == nil || explanation.Evidence == nil {
		t.Fatalf("explain must return the claim and its evidence: %+v", explanation)
	}
	if explanation.State != StateKnown || explanation.Party != PartyHyAgent {
		t.Fatalf("unexpected explanation state: %+v", explanation)
	}
	if len(explanation.Reasons) < 3 {
		t.Fatalf("explain must describe the chain, not answer with a boolean: %v", explanation.Reasons)
	}
	joined := ""
	for _, r := range explanation.Reasons {
		joined += r + " | "
	}
	for _, want := range []string{"claim.lifecycle", ev.EvidenceID, ev.Basis} {
		if !stringContains(joined, want) {
			t.Fatalf("explanation does not mention %s: %s", want, joined)
		}
	}

	// the classification is derived from the lifecycle claim, never asserted
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if attribution.Classification != ClassHyAgentOwned {
		t.Fatalf("expected HYAGENT_OWNED for an internal resource with LIFECYCLE=HYAGENT: %+v", attribution)
	}
}

func TestUnknownIsExplainedAsUnknown(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "external-local-model-runtime", Kind: "model_runtime",
		Locator: "http://127.0.0.1:11434", External: true})
	explanation, err := reg.ExplainResponsibility(ctx(), res.ResourceID, DimensionLifecycle)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.State != StateUnknown || explanation.Party != "" || explanation.Claim != nil {
		t.Fatalf("UNKNOWN must stay UNKNOWN: %+v", explanation)
	}
	found := false
	for _, reason := range explanation.Reasons {
		if stringContains(reason, "UNKNOWN because no accepted responsibility evidence exists") {
			found = true
		}
	}
	if !found {
		t.Fatalf("explain must state why it is unknown: %v", explanation.Reasons)
	}
}

func TestSupersessionKeepsHistoryAndMovesCurrent(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "external-local-model-runtime", Kind: "model_runtime",
		Locator: "remote", External: true})
	first := productAuthority(t, reg, "ev.first", "doc#1", "first accepted decision")
	second := productAuthority(t, reg, "ev.second", "doc#2", "later accepted decision")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.v1", ResourceID: res.ResourceID,
		Dimension: DimensionPackaging, Party: PartyProvider, EvidenceID: first.EvidenceID, Basis: first.Basis})
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.v2", ResourceID: res.ResourceID,
		Dimension: DimensionPackaging, Party: PartyProvider, EvidenceID: second.EvidenceID, Basis: second.Basis})

	old, err := reg.CurrentClaim(ctx(), "claim.v1")
	if err != nil {
		t.Fatalf("current claim: %v", err)
	}
	if !old.Superseded || old.SupersededBy != "claim.v2" {
		t.Fatalf("a same-party update must supersede the previous claim: %+v", old)
	}
	all, err := reg.CurrentClaims(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("current claims: %v", err)
	}
	if len(all) != 1 || all[0].ClaimID != "claim.v2" {
		t.Fatalf("expected exactly one current claim: %+v", all)
	}
	entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, DimensionPackaging)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if entry.State != StateKnown || entry.Party != PartyProvider || entry.ClaimID != "claim.v2" {
		t.Fatalf("current attribution must follow the current claim: %+v", entry)
	}
	// the superseded claim is still auditable, with its own evidence
	if old.EvidenceID != first.EvidenceID || old.Basis != first.Basis {
		t.Fatalf("superseded history lost its basis: %+v", old)
	}
}

func TestMultipleDimensionsStayOrthogonal(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "managed-helper-indexer", Kind: "helper_process"})
	contract := mustEvidence(t, reg, ResponsibilityEvidence{EvidenceID: "contract.indexer",
		Kind: EvidenceManagedResourceContract, Locator: "runtime/managed/helper-indexer-contract",
		Basis: "managed launch contract with HyAgent runtime", ManagedResourceID: res.ResourceID,
		CoveredDimensions: []Dimension{DimensionLifecycle, DimensionResource, DimensionFailure}})
	for _, dim := range []Dimension{DimensionLifecycle, DimensionResource, DimensionFailure} {
		mustClaim(t, reg, WriteClaimInput{ClaimID: "claim." + string(dim), ResourceID: res.ResourceID,
			Dimension: dim, Party: PartyHyAgent, EvidenceID: contract.EvidenceID, Basis: contract.Basis})
	}
	for _, dim := range []Dimension{DimensionData, DimensionAuthority, DimensionPackaging} {
		entry, err := reg.WhoIsResponsible(ctx(), res.ResourceID, dim)
		if err != nil {
			t.Fatalf("who: %v", err)
		}
		if entry.State != StateUnknown {
			t.Fatalf("%s must stay UNKNOWN: %+v", dim, entry)
		}
	}
	attribution, err := reg.QueryResource(ctx(), res.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if attribution.Classification != ClassHyAgentOwned {
		t.Fatalf("unexpected classification: %+v", attribution)
	}
}

func TestProjectionGuardRefusesUnknownAndAllowsKnown(t *testing.T) {
	reg, _ := newRegistry(t)
	res := mustResource(t, reg, Resource{ResourceID: "hyagent-core-runtime", Kind: "process"})

	decision, err := reg.GuardProjection(ctx(), ProjectionInstaller, res.ResourceID)
	if !errIs(err, ErrProjectionRefused) {
		t.Fatalf("expected the installer projection to be refused without packaging responsibility, got %v", err)
	}
	if decision.Allowed || decision.State != StateUnknown || decision.Dimension != DimensionPackaging {
		t.Fatalf("the guard must report UNKNOWN, not guess: %+v", decision)
	}

	ev := productAuthority(t, reg, "ev.packaging", "TPR-FORM-005#packaging", "HyAgent packages its own runtime")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.packaging", ResourceID: res.ResourceID,
		Dimension: DimensionPackaging, Party: PartyHyAgent, EvidenceID: ev.EvidenceID, Basis: ev.Basis})
	decision, err = reg.GuardProjection(ctx(), ProjectionInstaller, res.ResourceID)
	if err != nil {
		t.Fatalf("installer projection should now be allowed: %v", err)
	}
	if !decision.Allowed || decision.Party != PartyHyAgent || decision.EvidenceID != ev.EvidenceID {
		t.Fatalf("unexpected decision: %+v", decision)
	}

	// a known-but-wrong party is refused: the projection requires HyAgent
	other := mustResource(t, reg, Resource{ResourceID: "user-owned-tool", Kind: "tool", External: true})
	evOther := productAuthority(t, reg, "ev.user-packaging", "doc#user", "the user owns this tool")
	mustClaim(t, reg, WriteClaimInput{ClaimID: "claim.user-packaging", ResourceID: other.ResourceID,
		Dimension: DimensionPackaging, Party: PartyUser, EvidenceID: evOther.EvidenceID, Basis: evOther.Basis})
	decision, err = reg.GuardProjection(ctx(), ProjectionInstaller, other.ResourceID)
	if !errIs(err, ErrProjectionRefused) {
		t.Fatalf("expected refusal for a user-owned tool, got %v", err)
	}
	if decision.Allowed || decision.Party != PartyUser {
		t.Fatalf("the guard must report the actual party: %+v", decision)
	}
}

func containsReason(reasons []string, needle string) bool {
	for _, reason := range reasons {
		if stringContains(reason, needle) {
			return true
		}
	}
	return false
}

func errIs(err error, target error) bool {
	return err != nil && (err == target || stringContains(err.Error(), target.Error()))
}

func stringContains(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
