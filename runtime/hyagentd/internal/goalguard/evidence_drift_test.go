package goalguard

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Slice 2 (#121 D): deterministic Evidence Delta of the drift assessment (ED1–ED6).

func evidenceContract() GoalContract {
	c := baseContract()
	c.RequiredEvidence = []string{"ev.setup-time", "ev.cache-hit"}
	return c
}

func currentAssessment(t *testing.T, g *Guard) *DriftAssessment {
	t.Helper()
	current := mustCurrentGoal(t, g)
	fact, err := g.store.CurrentFact(ctx(), KindDriftAssessment, current.GoalID, g.Scope())
	if err != nil {
		return nil
	}
	var assessment DriftAssessment
	if err := json.Unmarshal(fact.Payload, &assessment); err != nil {
		t.Fatalf("assessment payload: %v", err)
	}
	return &assessment
}

func currentDecision(t *testing.T, g *Guard, actionID string) *AdmissionDecision {
	t.Helper()
	current := mustCurrentGoal(t, g)
	fact, err := g.store.CurrentFact(ctx(), KindAdmissionDecision, current.GoalID, g.Scope())
	if err != nil {
		return nil
	}
	var payload admissionPayload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		t.Fatalf("decision payload: %v", err)
	}
	if payload.Request.ActionID != actionID {
		t.Fatalf("current decision is for %s, not %s", payload.Request.ActionID, actionID)
	}
	return &AdmissionDecision{ActionID: payload.Request.ActionID, GoalID: current.GoalID,
		Revision: payload.Revision, GuardState: payload.GuardState, Outcome: payload.Decision,
		Reasons: payload.Reasons, FactID: fact.ID}
}

// 14 + 17. Required evidence claimed as satisfied but missing drifts, freezes, and is recorded as one
// logical outcome; the action never runs and the Goal is not touched.
func TestEvidenceDrift14MissingRequiredEvidenceClaim(t *testing.T) {
	g := bootstrappedWith(t, evidenceContract())
	before := snap(t, g)
	executed := false
	req := AdmissionRequest{ActionID: "act-ed1", GoalID: slice2GoalID, ExpectedRevision: 1,
		ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
		ClaimsEvidenceSatisfied: []string{"ev.setup-time"}, MutatesWorkspace: true}
	decision, err := g.Execute(ctx(), req, func() error { executed = true; return nil })
	if !errors.Is(err, ErrNotAdmitted) {
		t.Fatalf("expected ErrNotAdmitted on drift, got %v", err)
	}
	if executed {
		t.Fatal("the action executed although the evidence claim was drift")
	}
	if decision.Outcome != RequireReplan {
		t.Fatalf("expected REQUIRE_REPLAN, got %s", decision.Outcome)
	}
	assessment := currentAssessment(t, g)
	if assessment == nil {
		t.Fatal("no drift assessment was recorded")
	}
	if assessment.EvidenceDelta != DeltaDetected || !assessment.Drift ||
		!contains(assessment.Criteria, EvidenceClaimUnsatisfied) {
		t.Fatalf("evidence delta not recorded: %+v", assessment)
	}
	if state, err := g.GuardState(ctx()); err != nil || state != GuardFrozenReplanRequired {
		t.Fatalf("guard not frozen after evidence drift: %q (%v)", state, err)
	}
	stored := currentDecision(t, g, "act-ed1")
	if stored == nil || stored.GuardState != GuardFrozenReplanRequired || stored.Revision != 1 {
		t.Fatalf("decision does not describe the state it produced: %+v", stored)
	}
	// the goal revision is unchanged: the drift changed guard state, never the Goal
	current := mustCurrentGoal(t, g)
	if current.Revision != before.revision || current.Contract.BlockingBoundary != baseContract().BlockingBoundary {
		t.Fatalf("evidence drift mutated the goal: %+v", current)
	}
}

// 15. Claiming evidence the Goal does not declare is drift.
func TestEvidenceDrift15UndeclaredEvidenceClaim(t *testing.T) {
	g := bootstrappedWith(t, evidenceContract())
	before := snap(t, g)
	req := AdmissionRequest{ActionID: "act-ed5", GoalID: slice2GoalID, ExpectedRevision: 1,
		ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{"ev.undeclared"}, MutatesWorkspace: true}
	decision := admitOutcome(t, g, req)
	if decision.Outcome != RequireReplan {
		t.Fatalf("undeclared evidence claim was admitted: %+v", decision)
	}
	assessment := currentAssessment(t, g)
	if assessment == nil || !contains(assessment.Criteria, EvidenceClaimUndeclared) {
		t.Fatalf("ED5 not recorded: %+v", assessment)
	}
	if assessment.EvidenceDelta != DeltaDetected {
		t.Fatalf("evidence delta not detected: %+v", assessment)
	}
	// drift legitimately changes the guard state (that is the freeze); the Goal itself must not move
	current := mustCurrentGoal(t, g)
	if current.Revision != before.revision || current.FactID != before.factID ||
		current.Contract.BlockingBoundary != baseContract().BlockingBoundary {
		t.Fatalf("undeclared evidence claim mutated the goal: %+v", current)
	}
}

// 16. Evidence bound to another Goal revision is drift.
func TestEvidenceDrift16WrongGoalRevisionEvidence(t *testing.T) {
	g := bootstrappedWith(t, evidenceContract())
	recordEvidence(t, g, "ev.setup-time", "measuring harness")
	if _, err := g.ReviseGoal(ctx(), mutationGrant(t, g, "act-rev-ed6", MutationGoalRevision), nextContract()); err != nil {
		t.Fatalf("revise: %v", err)
	}
	req := AdmissionRequest{ActionID: "act-ed6", GoalID: slice2GoalID, ExpectedRevision: 2,
		ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
		ClaimsEvidenceSatisfied: []string{"ev.setup-time"}, MutatesWorkspace: true}
	decision := admitOutcome(t, g, req)
	if decision.Outcome != RequireReplan {
		t.Fatalf("evidence from another revision was accepted: %+v", decision)
	}
	assessment := currentAssessment(t, g)
	if assessment == nil || !contains(assessment.Criteria, EvidenceWrongGoalRevision) {
		t.Fatalf("ED6 not recorded: %+v", assessment)
	}
}

// Evidence identity mismatch, invalid provenance and a superseded reference are drift too.
func TestEvidenceDriftIdentityProvenanceAndStaleness(t *testing.T) {
	t.Run("identity mismatch", func(t *testing.T) {
		g := bootstrappedWith(t, evidenceContract())
		other := recordEvidence(t, g, "ev.cache-hit", "cache probe")
		req := AdmissionRequest{ActionID: "act-ed2", GoalID: slice2GoalID, ExpectedRevision: 1,
			ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
			EvidenceRefs:     []EvidenceRef{{EvidenceID: "ev.setup-time", FactID: other.FactID}},
			MutatesWorkspace: true}
		if decision := admitOutcome(t, g, req); decision.Outcome != RequireReplan {
			t.Fatalf("evidence identity mismatch was admitted: %+v", decision)
		}
		assessment := currentAssessment(t, g)
		if assessment == nil || !contains(assessment.Criteria, EvidenceIdentityMismatch) {
			t.Fatalf("ED2 not recorded: %+v", assessment)
		}
	})

	t.Run("invalid provenance", func(t *testing.T) {
		g := bootstrappedWith(t, evidenceContract())
		payload, err := json.Marshal(EvidenceRecord{EvidenceID: "ev.setup-time", GoalID: slice2GoalID,
			Revision: 1, Source: "hand-written"})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if err := g.store.ResolveCurrentFact(ctx(), KindEvidence, "ev.setup-time", g.Scope(), factstore.Fact{
			ID: "goal:evidence:forged", Type: KindEvidence, Subject: slice2GoalID, Scope: g.Scope(),
			Provenance: json.RawMessage(`{"kind":"manual"}`), Payload: payload, RecordedAt: time.Now().UTC(),
		}, nil); err != nil {
			t.Fatalf("seed foreign evidence: %v", err)
		}
		req := AdmissionRequest{ActionID: "act-ed3", GoalID: slice2GoalID, ExpectedRevision: 1,
			ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
			ClaimsEvidenceSatisfied: []string{"ev.setup-time"}, MutatesWorkspace: true}
		if decision := admitOutcome(t, g, req); decision.Outcome != RequireReplan {
			t.Fatalf("invalid provenance was admitted: %+v", decision)
		}
		assessment := currentAssessment(t, g)
		if assessment == nil || !contains(assessment.Criteria, EvidenceProvenanceInvalid) {
			t.Fatalf("ED3 not recorded: %+v", assessment)
		}
	})

	t.Run("superseded reference", func(t *testing.T) {
		g := bootstrappedWith(t, evidenceContract())
		valid := recordEvidence(t, g, "ev.setup-time", "measuring harness")
		payload, err := json.Marshal(EvidenceRecord{EvidenceID: "ev.setup-time", GoalID: slice2GoalID,
			Revision: 1, Source: "later harness"})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		prov, err := provenance(KindEvidence, map[string]any{"goal_id": slice2GoalID,
			"evidence_id": "ev.setup-time", "revision": 1, "source": "later harness"})
		if err != nil {
			t.Fatalf("provenance: %v", err)
		}
		if err := g.store.ResolveCurrentFact(ctx(), KindEvidence, "ev.setup-time", g.Scope(), factstore.Fact{
			ID: "goal:evidence:newer", Type: KindEvidence, Subject: slice2GoalID, Scope: g.Scope(),
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, nil); err != nil {
			t.Fatalf("seed newer evidence: %v", err)
		}
		req := AdmissionRequest{ActionID: "act-ed4", GoalID: slice2GoalID, ExpectedRevision: 1,
			ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
			EvidenceRefs:     []EvidenceRef{{EvidenceID: "ev.setup-time", FactID: valid.FactID}},
			MutatesWorkspace: true}
		if decision := admitOutcome(t, g, req); decision.Outcome != RequireReplan {
			t.Fatalf("a superseded evidence reference was admitted: %+v", decision)
		}
		assessment := currentAssessment(t, g)
		if assessment == nil || !contains(assessment.Criteria, EvidenceStale) {
			t.Fatalf("ED4 not recorded: %+v", assessment)
		}
	})
}

// 18. An evidence-drift transaction rolls back assessment, freeze and decision together.
func TestEvidenceDrift18DriftTransactionRollsBackEntirely(t *testing.T) {
	for _, stage := range []string{"drift.assessment", "drift.freeze", "decision.write"} {
		t.Run(stage, func(t *testing.T) {
			g := bootstrappedWith(t, evidenceContract())
			before := snap(t, g)
			executed := false
			injectFault(g, stage)
			req := AdmissionRequest{ActionID: "act-ed-rollback", GoalID: slice2GoalID, ExpectedRevision: 1,
				ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
				ClaimsEvidenceSatisfied: []string{"ev.setup-time"}, MutatesWorkspace: true}
			if _, err := g.Execute(ctx(), req, func() error { executed = true; return nil }); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			}
			if executed {
				t.Fatal("the action executed although the drift transaction failed")
			}
			assertGoalUntouched(t, g, before, "failed evidence drift")
			if currentAssessment(t, g) != nil {
				t.Fatal("half state: drift assessment visible without its decision")
			}
			if currentDecision(t, g, "act-ed-rollback") != nil {
				t.Fatal("half state: decision visible")
			}
			if state, err := g.GuardState(ctx()); err != nil || state != GuardActive {
				t.Fatalf("guard froze without a committed drift outcome: %q (%v)", state, err)
			}
		})
	}
}

// A valid, current, revision-bound claim is admitted: the evidence dimension is a real check, not a
// blanket refusal.
func TestEvidenceValidClaimIsAdmitted(t *testing.T) {
	g := bootstrappedWith(t, evidenceContract())
	record := recordEvidence(t, g, "ev.setup-time", "measuring harness")
	req := AdmissionRequest{ActionID: "act-ed-ok", GoalID: slice2GoalID, ExpectedRevision: 1,
		ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
		ClaimsEvidenceSatisfied: []string{"ev.setup-time"},
		EvidenceRefs:            []EvidenceRef{{EvidenceID: "ev.setup-time", FactID: record.FactID}},
		MutatesWorkspace:        true}
	decision := admitOutcome(t, g, req)
	if decision.Outcome != Allow {
		t.Fatalf("a valid evidence claim was refused: %+v", decision)
	}
	if currentAssessment(t, g) != nil {
		t.Fatal("an admitted action wrote a drift assessment")
	}
	if state, err := g.GuardState(ctx()); err != nil || state != GuardActive {
		t.Fatalf("admitted action changed the guard state: %q (%v)", state, err)
	}
}

// Evidence recording itself is governed, and only declared requirements may be recorded.
func TestEvidenceRecordingRequiresAdmissionAndDeclaration(t *testing.T) {
	g := bootstrappedWith(t, evidenceContract())
	before := snap(t, g)
	if _, err := g.RecordEvidence(ctx(), nil, EvidenceRecord{EvidenceID: "ev.setup-time", Source: "harness"}); !errors.Is(err, ErrAdmissionRequired) {
		t.Fatalf("expected ErrAdmissionRequired, got %v", err)
	}
	if _, err := g.RecordEvidence(ctx(), mutationGrant(t, g, "act-ev-undeclared", MutationEvidence),
		EvidenceRecord{EvidenceID: "ev.undeclared", Source: "harness"}); !errors.Is(err, ErrUnknownEvidence) {
		t.Fatalf("expected ErrUnknownEvidence, got %v", err)
	}
	if _, err := g.RecordEvidence(ctx(), mutationGrant(t, g, "act-ev-nosource", MutationEvidence),
		EvidenceRecord{EvidenceID: "ev.setup-time"}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest without a source, got %v", err)
	}
	assertGoalUntouched(t, g, before, "refused evidence recording")
	if record, err := g.CurrentEvidence(ctx(), "ev.setup-time"); err != nil || record != nil {
		t.Fatalf("refused evidence was persisted: %+v (%v)", record, err)
	}
	// a recorded fact is bound to the current revision and carries guard provenance
	record, err := g.RecordEvidence(ctx(), mutationGrant(t, g, "act-ev-ok", MutationEvidence),
		EvidenceRecord{EvidenceID: "ev.setup-time", Source: "harness"})
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if record.Revision != 1 || record.GoalID != slice2GoalID || record.FactID == "" {
		t.Fatalf("unexpected record: %+v", record)
	}
	fact, err := g.store.GetFact(ctx(), record.FactID)
	if err != nil {
		t.Fatalf("evidence fact: %v", err)
	}
	if _, err := decodeEvidenceFact(fact); err != nil {
		t.Fatalf("recorded evidence does not validate: %v", err)
	}
}

// A read-only diagnosis makes no product-evidence claim, so it is not turned into drift by one.
func TestEvidenceClaimOnReadOnlyDiagnosisIsNotDrift(t *testing.T) {
	g := blockedGuard(t, nil)
	req := AdmissionRequest{ActionID: "act-ed-ro", GoalID: slice2GoalID, ExpectedRevision: 1,
		ActionClass: unrelatedClass, ReadOnly: true, ClaimsEvidenceSatisfied: []string{"ev.setup-time"}}
	decision := admitOutcome(t, g, req)
	if decision.Outcome != Allow {
		t.Fatalf("read-only diagnosis was refused: %+v", decision)
	}
	if currentAssessment(t, g) != nil {
		t.Fatal("read-only diagnosis produced a drift assessment")
	}
}
