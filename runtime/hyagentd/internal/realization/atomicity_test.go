package realization

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Packet §18: one logical realization transition is one factstore transaction, and packet §17 item 16: a
// crash during a multi-fact realization mutation rolls everything back. Rollback is proven by injecting a
// failure at a named persistence stage, never by assuming the driver fails.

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

func statusSnapshot(t *testing.T, reg *Registry, requirementID string) Status {
	t.Helper()
	status, err := reg.Status(ctx(), requirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	return status
}

func chainCounts(t *testing.T, reg *Registry, requirementID string) (int, int, int, int, int) {
	t.Helper()
	chain, err := reg.Chain(ctx(), requirementID, 0)
	if err != nil {
		t.Fatalf("chain: %v", err)
	}
	return len(chain.Mechanisms), len(chain.EvidenceRequirements), len(chain.ProducedEvidence),
		len(chain.Validations), len(chain.Acceptances)
}

// A requirement revision and its current projection commit together.
func TestAtomicityRequirementRevision(t *testing.T) {
	reg, _ := newRegistry(t)
	if _, err := reg.ReviseRequirement(ctx(), RequirementRevision{RequirementID: testRequirementID,
		Statement: "stmt r1", Source: realRequirementSource()}); err != nil {
		t.Fatalf("r1: %v", err)
	}
	injectFault(reg, "requirement.revision")
	if _, err := reg.ReviseRequirement(ctx(), RequirementRevision{RequirementID: testRequirementID,
		Statement: "stmt r2", Source: realRequirementSource()}); err == nil {
		t.Fatal("injected failure was not surfaced")
	}
	reg.fault = nil
	current, err := reg.CurrentRequirement(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	if current.Revision != 1 || current.Statement != "stmt r1" {
		t.Fatalf("a rolled-back revision moved the current projection: %+v", current)
	}
	if _, err := reg.RequirementAt(ctx(), testRequirementID, 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("half-committed r2 is readable: %v", err)
	}
	if _, err := reg.ReviseRequirement(ctx(), RequirementRevision{RequirementID: testRequirementID,
		Statement: "stmt r2", Source: realRequirementSource()}); err != nil {
		t.Fatalf("retry after rollback: %v", err)
	}
}

// Mechanism, evidence requirement, produced evidence, validation and acceptance each roll back entirely.
func TestAtomicityRealizationStages(t *testing.T) {
	t.Run("mechanism.attach", func(t *testing.T) {
		reg, _ := newRegistry(t)
		if _, err := reg.ReviseRequirement(ctx(), RequirementRevision{RequirementID: testRequirementID,
			Statement: "stmt", Source: realRequirementSource()}); err != nil {
			t.Fatalf("requirement: %v", err)
		}
		injectFault(reg, "mechanism.attach")
		if _, err := reg.AttachMechanism(ctx(), Mechanism{MechanismID: "mech.atomic",
			Type: MechanismDeterministicEnforcement, ImplementationRef: "ref",
			RequirementID: testRequirementID}); err == nil {
			t.Fatal("injected failure was not surfaced")
		}
		reg.fault = nil
		if m, e, p, v, a := chainCounts(t, reg, testRequirementID); m != 0 || e != 0 || p != 0 || v != 0 || a != 0 {
			t.Fatalf("a rolled-back mechanism left chain state: %d/%d/%d/%d/%d", m, e, p, v, a)
		}
		if _, err := reg.CurrentMechanism(ctx(), "mech.atomic"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("half-committed mechanism is readable: %v", err)
		}
	})

	t.Run("produced_evidence.record", func(t *testing.T) {
		reg, _ := newRegistry(t)
		f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
		injectFault(reg, "produced_evidence.record")
		if _, err := reg.RecordProducedEvidence(ctx(), ProducedEvidence{
			ProducedEvidenceID: "ev.atomic", EvidenceRequirementID: f.er.EvidenceRequirementID,
			Source: "real run", ExitStatus: 0, ObservedResult: ClassPass, Transport: TransportLocal,
			ExecutedAt: timeNow()}); err == nil {
			t.Fatal("injected failure was not surfaced")
		}
		reg.fault = nil
		if m, e, p, v, a := chainCounts(t, reg, testRequirementID); m != 1 || e != 1 || p != 0 || v != 0 || a != 0 {
			t.Fatalf("a rolled-back evidence record left chain state: %d/%d/%d/%d/%d", m, e, p, v, a)
		}
		if _, err := reg.CurrentProducedEvidence(ctx(), "ev.atomic"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("half-committed evidence is readable: %v", err)
		}
	})

	t.Run("validation.record", func(t *testing.T) {
		reg, _ := newRegistry(t)
		f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
		ev := recordEvidenceRaw(t, reg, f, "ev.val-atomic", timeNow(), ClassPass)
		injectFault(reg, "validation.record")
		if _, err := reg.RecordValidation(ctx(), ValidationInput{
			ValidationID: "val.atomic", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
			EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
			Transport: TransportLocal, TransportAvailable: true,
			EvidenceRefs: []string{ev.ProducedEvidenceID}}); err == nil {
			t.Fatal("injected failure was not surfaced")
		}
		reg.fault = nil
		if m, e, p, v, a := chainCounts(t, reg, testRequirementID); m != 1 || e != 1 || p != 1 || v != 0 || a != 0 {
			t.Fatalf("a rolled-back validation left chain state: %d/%d/%d/%d/%d", m, e, p, v, a)
		}
		if _, err := reg.CurrentValidation(ctx(), "val.atomic"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("half-committed validation is readable: %v", err)
		}
		if status := statusSnapshot(t, reg, testRequirementID); status.Validation != ValidatedNo {
			t.Fatalf("a rolled-back validation changed the status: %+v", status)
		}
	})

	t.Run("acceptance.record", func(t *testing.T) {
		reg, _ := newRegistry(t)
		f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
		ev := recordEvidenceRaw(t, reg, f, "ev.acc-atomic", timeNow(), ClassPass)
		v, err := reg.RecordValidation(ctx(), ValidationInput{
			ValidationID: "val.acc-atomic", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
			EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
			Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
		if err != nil {
			t.Fatalf("validation: %v", err)
		}
		ref := registerMergeAuthority(t, reg, "ref.acc-atomic", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
		injectFault(reg, "acceptance.record")
		if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
			AcceptanceID: "acc.atomic", Authority: AuthorityOwnerEngineering,
			AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: testRequirementID,
			ValidationRefs: []string{v.ValidationID}, Result: AcceptanceAccepted, Actor: "owner"}); err == nil {
			t.Fatal("injected failure was not surfaced")
		}
		reg.fault = nil
		if m, e, p, vc, a := chainCounts(t, reg, testRequirementID); m != 1 || e != 1 || p != 1 || vc != 1 || a != 0 {
			t.Fatalf("a rolled-back acceptance left chain state: %d/%d/%d/%d/%d", m, e, p, vc, a)
		}
		if _, err := reg.CurrentAcceptance(ctx(), "acc.atomic"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("half-committed acceptance is readable: %v", err)
		}
		if status := statusSnapshot(t, reg, testRequirementID); status.Acceptance != AcceptedNo {
			t.Fatalf("a rolled-back acceptance changed the status: %+v", status)
		}
		// the same authority acts again and succeeds
		if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
			AcceptanceID: "acc.atomic", Authority: AuthorityOwnerEngineering,
			AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: testRequirementID,
			ValidationRefs: []string{v.ValidationID}, Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
			t.Fatalf("retry after rollback: %v", err)
		}
	})
}

// Supersession and its invalidation projection are one transaction.
func TestAtomicitySupersessionInvalidation(t *testing.T) {
	t.Run("evidence", func(t *testing.T) {
		reg, _ := newRegistry(t)
		f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
		ev := recordEvidenceRaw(t, reg, f, "ev.sup-atomic", timeNow(), ClassPass)
		v, err := reg.RecordValidation(ctx(), ValidationInput{
			ValidationID: "val.sup-atomic", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
			EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
			Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
		if err != nil {
			t.Fatalf("validation: %v", err)
		}
		ref := registerMergeAuthority(t, reg, "ref.sup-atomic", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
		if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
			AcceptanceID: "acc.sup-atomic", Authority: AuthorityOwnerEngineering,
			AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: testRequirementID,
			ValidationRefs: []string{v.ValidationID}, Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
			t.Fatalf("acceptance: %v", err)
		}
		injectFault(reg, "produced_evidence.supersede")
		if _, err := reg.SupersedeProducedEvidence(ctx(), ev.ProducedEvidenceID, "reason"); err == nil {
			t.Fatal("injected failure was not surfaced")
		}
		reg.fault = nil
		current, err := reg.CurrentProducedEvidence(ctx(), ev.ProducedEvidenceID)
		if err != nil || current.Superseded {
			t.Fatalf("a rolled-back supersession took effect: %+v (%v)", current, err)
		}
		acc, err := reg.CurrentAcceptance(ctx(), "acc.sup-atomic")
		if err != nil || acc.Stale || acc.RevalidationRequired {
			t.Fatalf("a rolled-back supersession invalidated the acceptance: %+v (%v)", acc, err)
		}
		if status := statusSnapshot(t, reg, testRequirementID); status.Acceptance != AcceptedYes {
			t.Fatalf("a rolled-back supersession changed the status: %+v", status)
		}
	})
}

// The invalidation projection is durable and survives a restart, and the whole realization is unchanged
// when the registry is reopened.
func TestAtomicityRestartAndInvalidationDurability(t *testing.T) {
	reg, dir := newRegistry(t)
	f := newFixture(t, reg, testRequirementID, "stmt", MechanismDeterministicEnforcement, "ref", testEvidenceReqID)
	ev := recordEvidenceRaw(t, reg, f, "ev.restart-atomic", timeNow(), ClassPass)
	v, err := reg.RecordValidation(ctx(), ValidationInput{
		ValidationID: "val.restart-atomic", RequirementID: testRequirementID, MechanismID: f.mech.MechanismID,
		EvidenceRequirementID: f.er.EvidenceRequirementID, Rule: RuleAllEvidenceObservedPass,
		Transport: TransportLocal, TransportAvailable: true, EvidenceRefs: []string{ev.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("validation: %v", err)
	}
	ref := registerMergeAuthority(t, reg, "ref.restart-atomic", "https://github.com/skawu/HyAgent/pull/120", "dc21ac0")
	if _, err := reg.RecordAcceptance(ctx(), AcceptanceInput{
		AcceptanceID: "acc.restart-atomic", Authority: AuthorityOwnerEngineering,
		AuthorityReferenceID: ref.AuthorityReferenceID, RequirementID: testRequirementID,
		ValidationRefs: []string{v.ValidationID}, Result: AcceptanceAccepted, Actor: "owner"}); err != nil {
		t.Fatalf("acceptance: %v", err)
	}
	if _, err := reg.SupersedeProducedEvidence(ctx(), ev.ProducedEvidenceID, "environment changed"); err != nil {
		t.Fatalf("supersede: %v", err)
	}
	if err := reg.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	acc, err := reopened.CurrentAcceptance(ctx(), "acc.restart-atomic")
	if err != nil {
		t.Fatalf("acceptance after restart: %v", err)
	}
	if !acc.Stale || !acc.RevalidationRequired {
		t.Fatalf("the invalidation projection was lost across restart: %+v", acc)
	}
	status, err := reopened.Status(ctx(), testRequirementID, 0)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Freshness != FreshnessRevalidationNeeded || status.Acceptance != AcceptedNo {
		t.Fatalf("stale state not restored after restart: %+v", status)
	}
	explanation, err := reopened.Explain(ctx(), testRequirementID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if !strings.Contains(strings.Join(explanation.Reasons, " "), "revalidation") {
		t.Fatalf("explanation does not report the revalidation requirement: %v", explanation.Reasons)
	}
	if v, err := reopened.SchemaVersion(ctx()); err != nil || v != 11 {
		t.Fatalf("schema version changed: %d (%v)", v, err)
	}
}
