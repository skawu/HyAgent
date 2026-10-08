package realization

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Packet §17 negative controls. Every refusal must leave no wrong current acceptance projection, so each
// test also asserts the status of the requirement after the refusal.

func assertNotAccepted(t *testing.T, reg *Registry, requirementID string) {
	t.Helper()
	status, err := reg.Status(ctx(), requirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Acceptance != AcceptedNo {
		t.Fatalf("a refused path still produced an acceptance projection: %+v", status)
	}
}

func shortFreshnessFixture(t *testing.T, reg *Registry, freshnessSeconds int64) fixture {
	t.Helper()
	f := newFixture(t, reg, testRequirementID, "提出动作不等于获得扩大范围的授权", MechanismDeterministicEnforcement,
		"runtime/hyagentd/internal/goalguard", testEvidenceReqID)
	updated := f.er
	updated.FreshnessSeconds = freshnessSeconds
	er, err := reg.DefineEvidenceRequirement(ctx(), updated)
	if err != nil {
		t.Fatalf("redefine evidence requirement: %v", err)
	}
	f.er = er
	return f
}

func recordEvidenceRaw(t *testing.T, reg *Registry, f fixture, id string, executedAt time.Time, observed string) ProducedEvidence {
	t.Helper()
	ev, err := reg.RecordProducedEvidence(ctx(), ProducedEvidence{
		ProducedEvidenceID: id, EvidenceRequirementID: f.er.EvidenceRequirementID,
		Source: "test harness " + id, ExitStatus: 0, ObservedResult: observed,
		Transport: TransportLocal, ExecutedAt: executedAt})
	if err != nil {
		t.Fatalf("record evidence: %v", err)
	}
	return ev
}

// 1. Missing evidence must not PASS.
func TestNegative01MissingEvidenceDoesNotPass(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n01", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceExitZero,
		Transport: TransportLocal, TransportAvailable: true})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if v.Result != ValidationIncomplete || v.Result == ValidationPass {
		t.Fatalf("missing evidence must not pass: %+v", v)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 2. An execution that did not run must not PASS.
func TestNegative02NotRunDoesNotPass(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.n02", timeNow(), string(ValidationNotRun))
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n02", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if v.Result == ValidationPass {
		t.Fatalf("a not-run execution must not pass: %+v", v)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 3. Stale evidence must not PASS.
func TestNegative03StaleEvidenceDoesNotPass(t *testing.T) {
	reg, _ := newRegistry(t)
	f := shortFreshnessFixture(t, reg, 1)
	ev := recordEvidenceRaw(t, reg, f, "ev.n03", timeNow().Add(-10*time.Second), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n03", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if v.Result != ValidationStale {
		t.Fatalf("expected STALE, got %s %v", v.Result, v.Reasons)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 4. Evidence with invalid provenance must not PASS.
func TestNegative04InvalidProvenanceDoesNotPass(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	payload, err := json.Marshal(ProducedEvidence{ProducedEvidenceID: "ev.n04", EvidenceRequirementID: f.er.EvidenceRequirementID,
		RequirementID: testRequirementID, RequirementRevision: 1, MechanismID: f.mech.MechanismID,
		Source: "hand-written", ObservedResult: ClassPass, Transport: TransportLocal, ExecutedAt: timeNow()})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := reg.store.ResolveCurrentFact(ctx(), KindProducedEvidence, "ev.n04", reg.scope, factstore.Fact{
		ID: "req:forged-evidence", Type: KindProducedEvidence, Subject: "ev.n04", Scope: reg.scope,
		Provenance: json.RawMessage(`{"kind":"manual"}`), Payload: payload, RecordedAt: timeNow()}, nil); err != nil {
		t.Fatalf("seed foreign evidence: %v", err)
	}
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n04", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{"ev.n04"}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if v.Result != ValidationInvalid {
		t.Fatalf("expected INVALID for foreign provenance, got %s %v", v.Result, v.Reasons)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 5. Evidence bound to another requirement revision must not PASS.
func TestNegative05WrongRevisionEvidenceDoesNotPass(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	// a foreign write that claims revision 1 while the current revision is 2
	if _, err := reg.ReviseRequirement(ctx(), RequirementRevision{RequirementID: testRequirementID,
		Statement: "stmt r2", Source: realRequirementSource()}); err != nil {
		t.Fatalf("revise: %v", err)
	}
	mechanism2, err := reg.AttachMechanism(ctx(), Mechanism{MechanismID: "mech.r2", Type: MechanismDeterministicEnforcement,
		ImplementationRef: "ref", RequirementID: testRequirementID})
	if err != nil {
		t.Fatalf("attach mechanism r2: %v", err)
	}
	er2, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.r2", RequirementID: testRequirementID, MechanismID: mechanism2.MechanismID,
		ProvesWhat: "proves", Target: "target", SemanticAcceptance: "acceptance", FreshnessSeconds: 3600,
		RequiredProvenance: f.er.RequiredProvenance, Binding: TransportBinding{Transport: TransportLocal}})
	if err != nil {
		t.Fatalf("evidence requirement r2: %v", err)
	}
	payload, err := json.Marshal(ProducedEvidence{ProducedEvidenceID: "ev.n05", EvidenceRequirementID: er2.EvidenceRequirementID,
		RequirementID: testRequirementID, RequirementRevision: 1, MechanismID: mechanism2.MechanismID,
		Source: "old revision run", ObservedResult: ClassPass, Transport: TransportLocal, ExecutedAt: timeNow()})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	prov, err := provenance(KindProducedEvidence, map[string]any{"produced_evidence_id": "ev.n05",
		"evidence_requirement_id": er2.EvidenceRequirementID, "requirement_id": testRequirementID,
		"revision": int64(1), "mechanism_id": mechanism2.MechanismID, "transport": string(TransportLocal),
		"source": "old revision run"})
	if err != nil {
		t.Fatalf("provenance: %v", err)
	}
	if err := reg.store.ResolveCurrentFact(ctx(), KindProducedEvidence, "ev.n05", reg.scope, factstore.Fact{
		ID: "req:forged-evidence-r1", Type: KindProducedEvidence, Subject: "ev.n05", Scope: reg.scope,
		Provenance: prov, Payload: payload, RecordedAt: timeNow()}, nil); err != nil {
		t.Fatalf("seed wrong-revision evidence: %v", err)
	}
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n05", RequirementID: testRequirementID, MechanismID: mechanism2.MechanismID,
		EvidenceRequirementID: er2.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{"ev.n05"}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if v.Result == ValidationPass {
		t.Fatalf("evidence from another revision must not pass: %+v", v)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 6 + 7. Validation PASS without acceptance stays NOT_ACCEPTED, and no caller name can create one.
func TestNegative06And07PassAloneIsNotAcceptance(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.n06", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n06", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil || v.Result != ValidationPass {
		t.Fatalf("validation: %+v (%v)", v, err)
	}
	assertNotAccepted(t, reg, testRequirementID)

	// no authority reference at all: refused regardless of the actor name
	for _, actor := range []string{"machine", "agent", "LLM", "owner", "human", "admin", "cto"} {
		if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
			AcceptanceID: "acc.n06." + actor, Authority: AuthorityOwnerEngineering,
			AuthorityReferenceID: "does-not-exist", RequirementID: testRequirementID,
			ValidationRefs: []string{v.ValidationID}, Result: AcceptanceAccepted, Actor: actor}); err == nil {
			t.Fatalf("actor %q created an acceptance without authority", actor)
		}
	}
	assertNotAccepted(t, reg, testRequirementID)

	// with a verified artifact the decision is recorded, and the actor string is audit metadata only:
	// it neither grants nor withholds authority
	ref := registerMergeAuthority(t, reg, "ref.n06", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	acc, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.n06.verified", Authority: AuthorityOwnerEngineering,
		AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: testRequirementID,
		ValidationRefs: []string{v.ValidationID}, Result: AcceptanceAccepted, Actor: "machine"})
	if err != nil {
		t.Fatalf("a verified artifact should authorize the decision regardless of the actor name: %v", err)
	}
	if acc.AuthorityReferenceID != ref.AuthorityReferenceID || acc.Result != AcceptanceAccepted {
		t.Fatalf("unexpected acceptance: %+v", acc)
	}
}

// 8. An Agent cannot create Human acceptance: the decision must rest on a verified Human artifact.
func TestNegative08AgentCannotCreateHumanAcceptance(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.n08", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n08", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	hrePath := filepath.Join(repoRoot(t), ".agents", "requirements", "evidence",
		"HRE-20260928-027-local-build-test-default-workflow-opt-in.md")

	// an Owner-review artifact cannot authorize a Human acceptance
	ownerRef := registerMergeAuthority(t, reg, "ref.n08", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.n08", Authority: AuthorityHuman, AuthorityReferenceID: ownerRef.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{v.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"}); !errors.Is(err, ErrAuthorityMismatch) {
		t.Fatalf("expected ErrAuthorityMismatch, got %v", err)
	}
	// a Human decision cannot be verified against an unregistered Human artifact
	if _, err := reg.VerifyAuthority(ctx(), ExternalObservation{Type: ReferenceHumanDecision, Locator: hrePath,
		Subject: "policy", HumanEvidenceID: "HRE-DOES-NOT-EXIST"}); !errors.Is(err, ErrAuthorityRequired) {
		t.Fatalf("expected ErrAuthorityRequired for an unregistered Human artifact, got %v", err)
	}
	// nor can a Human evidence artifact that does not exist be registered
	if _, err := reg.RegisterHumanEvidence(ctx(), HumanEvidence{HumanEvidenceID: "HRE-DOES-NOT-EXIST",
		SourcePath: filepath.Join(repoRoot(t), "does-not-exist.md")}); err == nil {
		t.Fatal("a Human evidence artifact that does not exist was registered")
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 9. A new revision is not accepted until it is revalidated (no silent inheritance).
func TestNegative09NewRevisionIsNotInherited(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.n09", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n09", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	ref := registerMergeAuthority(t, reg, "ref.n09", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.n09", Authority: AuthorityOwnerEngineering, AuthorityReferenceID: ref.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{v.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if _, err := reg.ReviseRequirement(ctx(), RequirementRevision{RequirementID: testRequirementID,
		Statement: "stmt r2", Source: realRequirementSource()}); err != nil {
		t.Fatalf("revise: %v", err)
	}
	status, err := reg.Status(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Acceptance != AcceptedNo {
		t.Fatalf("r2 inherited acceptance: %+v", status)
	}
	if status.Freshness != FreshnessRevalidationNeeded {
		t.Fatalf("r2 must explicitly require revalidation: %+v", status)
	}
}

// 10. A superseded mechanism requires revalidation and cannot produce a new PASS.
func TestNegative10SupersededMechanismRequiresRevalidation(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.n10", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n10", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	ref := registerMergeAuthority(t, reg, "ref.n10", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.n10", Authority: AuthorityOwnerEngineering, AuthorityReferenceID: ref.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{v.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	successor, err := reg.AttachMechanism(ctx(), Mechanism{MechanismID: "mech.successor",
		Type: MechanismRuntimeEvidenceValidation, ImplementationRef: "ref-v2", RequirementID: testRequirementID})
	if err != nil {
		t.Fatalf("attach successor: %v", err)
	}
	if _, err := reg.SupersedeMechanism(ctx(), f.mech.MechanismID, successor.MechanismID, "implementation changed"); err != nil {
		t.Fatalf("supersede mechanism: %v", err)
	}
	acc, err := reg.CurrentAcceptance(ctx(), "acc.n10")
	if err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if !acc.Stale || !acc.RevalidationRequired {
		t.Fatalf("old acceptance still presents itself as valid: %+v", acc)
	}
	// a validation against the superseded mechanism cannot pass
	blocked, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n10b", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if blocked.Result != ValidationInvalid {
		t.Fatalf("superseded mechanism produced %s", blocked.Result)
	}
}

// 11. Superseded evidence requires revalidation and cannot be accepted again.
func TestNegative11SupersededEvidenceRequiresRevalidation(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.n11", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n11", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	ref := registerMergeAuthority(t, reg, "ref.n11", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.n11", Authority: AuthorityOwnerEngineering, AuthorityReferenceID: ref.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{v.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if _, err := reg.SupersedeProducedEvidence(ctx(), ev.ProducedEvidenceID, "environment changed"); err != nil {
		t.Fatalf("supersede evidence: %v", err)
	}
	acc, err := reg.CurrentAcceptance(ctx(), "acc.n11")
	if err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if !acc.Stale || !acc.RevalidationRequired {
		t.Fatalf("acceptance resting on superseded evidence is still valid: %+v", acc)
	}
	status, err := reg.Status(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Freshness != FreshnessRevalidationNeeded {
		t.Fatalf("expected REVALIDATION_REQUIRED, got %+v", status)
	}
	// re-accepting over the same (now invalid) basis is refused
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.n11b", Authority: AuthorityOwnerEngineering, AuthorityReferenceID: ref.AuthorityReferenceID,
		RequirementID: testRequirementID, ValidationRefs: []string{v.ValidationID},
		Result: AcceptanceAccepted, Actor: "owner"}); !errors.Is(err, ErrEvidenceInvalid) {
		t.Fatalf("expected ErrEvidenceInvalid, got %v", err)
	}
}

// 12 + 13. Transport rules: an unavailable workflow with an authorized local equivalent is not a blocker,
// and a workflow without Human authority never becomes a required path.
func TestNegative12And13TransportRules(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)

	if _, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.n13", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		ProvesWhat: "p", Target: "t", SemanticAcceptance: "s", FreshnessSeconds: 60,
		RequiredProvenance: []string{"kind"}, Binding: TransportBinding{Transport: TransportWorkflow, RequiredPath: true}}); !errors.Is(err, ErrTransportRefused) {
		t.Fatalf("an unauthorized WORKFLOW required path was accepted: %v", err)
	}

	er, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.n12", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		ProvesWhat: "p", Target: "t", SemanticAcceptance: "s", FreshnessSeconds: 3600,
		RequiredProvenance: f.er.RequiredProvenance,
		Binding: TransportBinding{Transport: TransportWorkflow, RequiredPath: true, Authorized: true,
			HumanAuthorityRef: "HRE-20260928-027", PipelineDesignRef: "design", EquivalentAuthorized: true}})
	if err != nil {
		t.Fatalf("authorized binding: %v", err)
	}
	ev, err := reg.RecordProducedEvidence(ctx(), ProducedEvidence{
		ProducedEvidenceID: "ev.n12", EvidenceRequirementID: er.EvidenceRequirementID,
		Source: "local equivalent run", ExitStatus: 0, ObservedResult: ClassPass, Transport: TransportLocal,
		ExecutedAt: timeNow()})
	if err != nil {
		t.Fatalf("evidence: %v", err)
	}
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n12", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportWorkflow, TransportAvailable: false, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if v.Result != ValidationPass {
		t.Fatalf("an unavailable workflow with an authorized local equivalent must not block: %+v", v)
	}
}

// 14. A successful transport does not turn invalid evidence into a PASS.
func TestNegative14TransportSuccessWithInvalidEvidence(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.n14", timeNow(), ClassPass)
	if _, err := reg.SupersedeProducedEvidence(ctx(), ev.ProducedEvidenceID, "replaced"); err != nil {
		t.Fatalf("supersede: %v", err)
	}
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n14", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	if v.Result == ValidationPass {
		t.Fatalf("a successful transport with invalid evidence passed: %+v", v)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// 15. Foreign requirement/mechanism/evidence-requirement relations fail closed.
func TestNegative15ForeignRelationsFailClosed(t *testing.T) {
	reg, _ := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	other, err := reg.ReviseRequirement(ctx(), RequirementRevision{RequirementID: "TPR-ACC-001",
		Statement: "other requirement", Source: realRequirementSource()})
	if err != nil {
		t.Fatalf("other requirement: %v", err)
	}
	otherMechanism, err := reg.AttachMechanism(ctx(), Mechanism{MechanismID: "mech.other",
		Type: MechanismOwnerReview, ImplementationRef: "ref", RequirementID: other.RequirementID})
	if err != nil {
		t.Fatalf("other mechanism: %v", err)
	}
	// a validation naming a foreign mechanism
	if _, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.n15", RequirementID: testRequirementID, MechanismID: otherMechanism.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true}); !errors.Is(err, ErrEvidenceForeign) {
		t.Fatalf("expected ErrEvidenceForeign, got %v", err)
	}
	// an evidence requirement bound to a foreign mechanism
	if _, err := reg.DefineEvidenceRequirement(ctx(), EvidenceRequirement{
		EvidenceRequirementID: "er.n15", RequirementID: testRequirementID, MechanismID: otherMechanism.MechanismID,
		ProvesWhat: "p", Target: "t", SemanticAcceptance: "s", FreshnessSeconds: 60,
		RequiredProvenance: []string{"kind"}, Binding: TransportBinding{Transport: TransportLocal}}); !errors.Is(err, ErrUnknownMechanism) {
		t.Fatalf("expected ErrUnknownMechanism, got %v", err)
	}
	// a mechanism bound to a stale revision
	if _, err := reg.AttachMechanism(ctx(), Mechanism{MechanismID: "mech.stale", Type: MechanismOwnerReview,
		ImplementationRef: "ref", RequirementID: testRequirementID, RequirementRevision: 7}); !errors.Is(err, ErrStaleRevision) {
		t.Fatalf("expected ErrStaleRevision, got %v", err)
	}
	assertNotAccepted(t, reg, testRequirementID)
}

// Acceptance cannot be manufactured for a requirement revision that has no validation basis.
func TestNegativeAcceptanceWithoutBasis(t *testing.T) {
	reg, _ := newRegistry(t)
	newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ref := registerMergeAuthority(t, reg, "ref.no-basis", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.no-basis", Authority: AuthorityOwnerEngineering,
		AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: testRequirementID,
		Result: AcceptanceAccepted, Actor: "owner"}); !errors.Is(err, ErrValidationNotRun) {
		t.Fatalf("expected ErrValidationNotRun, got %v", err)
	}
	assertNotAccepted(t, reg, testRequirementID)
}
