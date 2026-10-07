package goalguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Slice 2 (#121 D): revision-bound evidence records and the deterministic Evidence Delta of the drift
// assessment (Detailed Design V2 §8, "当前证据是否仍足以支撑已采用的判断，是否出现反证/缺口/stale").
//
// Evidence is a durable fact, not a claim: an action may say "this required evidence is already
// satisfied", but the guard only accepts that when a current, provenance-valid record bound to the same
// Goal revision exists. Nothing here is model-judged.

var (
	ErrUnknownEvidence       = errors.New("goalguard: evidence is not declared by the current Goal")
	ErrEvidenceProvenance    = errors.New("goalguard: evidence fact has no valid guard evidence provenance")
	ErrEvidenceStale         = errors.New("goalguard: evidence fact is not the current evidence for its identity")
	ErrEvidenceWrongRevision = errors.New("goalguard: evidence is bound to a different Goal revision")
)

// EvidenceRef names the evidence fact an action relies on. The fact id is part of the request so the
// guard compares durable facts rather than trusting a label.
type EvidenceRef struct {
	EvidenceID string `json:"evidence_id"`
	FactID     string `json:"fact_id"`
}

// EvidenceRecord is the persisted body of one revision-bound evidence fact.
type EvidenceRecord struct {
	EvidenceID string    `json:"evidence_id"`
	GoalID     string    `json:"goal_id"`
	Revision   int64     `json:"revision"`
	Source     string    `json:"source"`
	Detail     string    `json:"detail,omitempty"`
	FactID     string    `json:"-"`
	RecordedAt time.Time `json:"recorded_at"`
}

// evidenceFactID is deterministic per (goal, evidence identity, revision): re-recording the same
// evidence for the same revision rewrites the same identity, so the current projection always names the
// fact the guard validated.
func evidenceFactID(goalID, evidenceID string, revision int64) string {
	return fmt.Sprintf("goal:%s:evidence:%s:rev:%d", goalID, evidenceID, revision)
}

// RecordEvidence persists one evidence record for the current revision. It is a governed mutation: an
// action must be admitted (ALLOW + Grant) before it may add durable evidence, so evidence cannot be
// conjured outside admission.
func (g *Guard) RecordEvidence(ctx context.Context, grant *Grant, record EvidenceRecord) (EvidenceRecord, error) {
	if record.EvidenceID == "" || record.Source == "" {
		return EvidenceRecord{}, fmt.Errorf("%w: evidence id and source are required", ErrInvalidRequest)
	}
	var result EvidenceRecord
	err := g.withGovernedMutation(ctx, grant, MutationEvidence, func(tx factWriter, current CurrentGoal) error {
		if !contains(current.Contract.RequiredEvidence, record.EvidenceID) {
			return fmt.Errorf("%w: %s (required: %v)", ErrUnknownEvidence, record.EvidenceID,
				current.Contract.RequiredEvidence)
		}
		record.GoalID = current.GoalID
		record.Revision = current.Revision
		payload, err := json.Marshal(record)
		if err != nil {
			return err
		}
		prov, err := provenance(KindEvidence, map[string]any{"goal_id": current.GoalID,
			"evidence_id": record.EvidenceID, "revision": current.Revision, "source": record.Source})
		if err != nil {
			return err
		}
		factID := evidenceFactID(current.GoalID, record.EvidenceID, current.Revision)
		if err := tx.ResolveCurrentFact(ctx, KindEvidence, record.EvidenceID, g.scope, factstore.Fact{
			ID: factID, Type: KindEvidence, Subject: current.GoalID, Scope: g.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, nil); err != nil {
			return err
		}
		record.FactID = factID
		result = record
		return nil
	})
	if err != nil {
		return EvidenceRecord{}, err
	}
	return result, nil
}

// CurrentEvidence returns the current evidence record for one identity, if any.
func (g *Guard) CurrentEvidence(ctx context.Context, evidenceID string) (*EvidenceRecord, error) {
	return currentEvidence(ctx, g.store, evidenceID, g.scope)
}

func currentEvidence(ctx context.Context, r factReader, evidenceID, scope string) (*EvidenceRecord, error) {
	fact, err := r.CurrentFact(ctx, KindEvidence, evidenceID, scope)
	if err != nil {
		return nil, nil
	}
	record, err := decodeEvidenceFact(fact)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// decodeEvidenceFact validates that a durable fact really is a guard evidence record with valid
// provenance, and returns its body. A fact that merely looks like evidence (wrong kind, hand-written or
// foreign provenance, missing source/goal/revision) is refused: evidence validity is part of drift
// assessment, so it cannot be assumed.
func decodeEvidenceFact(fact factstore.Fact) (EvidenceRecord, error) {
	if fact.Type != KindEvidence {
		return EvidenceRecord{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceProvenance, fact.ID, fact.Type)
	}
	var record EvidenceRecord
	if err := json.Unmarshal(fact.Payload, &record); err != nil {
		return EvidenceRecord{}, fmt.Errorf("%w: %v", ErrEvidenceProvenance, err)
	}
	var prov struct {
		Contract string `json:"contract"`
		Kind     string `json:"kind"`
		GoalID   string `json:"goal_id"`
		Source   string `json:"source"`
		Revision int64  `json:"revision"`
	}
	if err := json.Unmarshal(fact.Provenance, &prov); err != nil {
		return EvidenceRecord{}, fmt.Errorf("%w: %v", ErrEvidenceProvenance, err)
	}
	if prov.Kind != KindEvidence || prov.GoalID == "" || prov.Source == "" || prov.Contract == "" {
		return EvidenceRecord{}, fmt.Errorf("%w: fact %s", ErrEvidenceProvenance, fact.ID)
	}
	if record.EvidenceID == "" || record.GoalID == "" || record.Source == "" || record.Revision <= 0 {
		return EvidenceRecord{}, fmt.Errorf("%w: fact %s body is incomplete", ErrEvidenceProvenance, fact.ID)
	}
	if prov.GoalID != record.GoalID || prov.Revision != record.Revision {
		return EvidenceRecord{}, fmt.Errorf("%w: fact %s provenance disagrees with its body", ErrEvidenceProvenance, fact.ID)
	}
	record.FactID = fact.ID
	return record, nil
}

// evidenceValidity checks one evidence identity against the current Goal facts and the evidence a
// request names. It returns "" when the evidence is usable, otherwise the deterministic criterion code.
//
// It reads exclusively through the caller's reader: the guard holds a single writer connection, so a
// pool read from inside an open transaction would block until the transaction ends (and the transaction
// would be waiting for that read).
func (g *Guard) evidenceValidity(ctx context.Context, r factReader, current CurrentGoal, evidenceID string, ref *EvidenceRef) (string, error) {
	if !contains(current.Contract.RequiredEvidence, evidenceID) {
		return EvidenceClaimUndeclared, nil
	}
	factID := ""
	if ref != nil {
		if ref.EvidenceID != evidenceID {
			return EvidenceIdentityMismatch, nil
		}
		factID = ref.FactID
	}
	if factID != "" {
		// The action named a concrete durable fact: validate that fact itself.
		fact, err := r.GetFact(ctx, factID)
		if err != nil {
			return EvidenceClaimUnsatisfied, nil
		}
		record, err := decodeEvidenceFact(fact)
		if err != nil {
			return EvidenceProvenanceInvalid, nil
		}
		if record.EvidenceID != evidenceID {
			return EvidenceIdentityMismatch, nil
		}
		if record.GoalID != current.GoalID {
			return EvidenceIdentityMismatch, nil
		}
		if record.Revision != current.Revision {
			return EvidenceWrongGoalRevision, nil
		}
		latest, err := currentEvidence(ctx, r, evidenceID, g.scope)
		if err != nil {
			// the current record for this identity is not a valid guard evidence record
			return EvidenceProvenanceInvalid, nil
		}
		if latest == nil || latest.FactID != fact.ID {
			return EvidenceStale, nil
		}
		return "", nil
	}
	// No explicit fact: the evidence must still exist as a current, valid, revision-matching record.
	latest, err := currentEvidence(ctx, r, evidenceID, g.scope)
	if err != nil {
		// An invalid durable record is drift evidence, not an internal error: admission must still
		// produce a decision (and freeze), never abort without one.
		return EvidenceProvenanceInvalid, nil
	}
	if latest == nil {
		return EvidenceClaimUnsatisfied, nil
	}
	if latest.GoalID != current.GoalID {
		return EvidenceIdentityMismatch, nil
	}
	if latest.Revision != current.Revision {
		return EvidenceWrongGoalRevision, nil
	}
	return "", nil
}

// evidenceCriteria returns the deterministic evidence-drift criteria for a mutating request (Slice 2:
// ED1–ED6). A read-only action relies on no new evidence; a governed mutation intent is guard
// machinery rather than product work and makes no product-evidence claim.
func (g *Guard) evidenceCriteria(ctx context.Context, r factReader, current CurrentGoal, req AdmissionRequest) ([]string, error) {
	if req.ReadOnly || req.MutationClass != "" {
		return nil, nil
	}
	var criteria []string
	seen := map[string]bool{}
	add := func(code string) {
		if code != "" && !seen[code] {
			seen[code] = true
			criteria = append(criteria, code)
		}
	}
	// ED5: advancing or claiming evidence the current Goal does not declare.
	for _, id := range req.AdvancesEvidence {
		if !contains(current.Contract.RequiredEvidence, id) {
			add(EvidenceClaimUndeclared)
		}
	}
	// ED1/ED2/ED3/ED4/ED6: every claimed-satisfied evidence and every explicit evidence reference must
	// be backed by a current, provenance-valid record bound to this Goal revision.
	refs := map[string]*EvidenceRef{}
	for i := range req.EvidenceRefs {
		ref := req.EvidenceRefs[i]
		if ref.EvidenceID == "" {
			add(EvidenceIdentityMismatch)
			continue
		}
		refs[ref.EvidenceID] = &ref
	}
	claimed := map[string]bool{}
	for _, id := range req.ClaimsEvidenceSatisfied {
		claimed[id] = true
	}
	for _, id := range req.ClaimsEvidenceSatisfied {
		code, err := g.evidenceValidity(ctx, r, current, id, refs[id])
		if err != nil {
			return nil, err
		}
		add(code)
	}
	for _, ref := range req.EvidenceRefs {
		if claimed[ref.EvidenceID] {
			continue
		}
		code, err := g.evidenceValidity(ctx, r, current, ref.EvidenceID, &ref)
		if err != nil {
			return nil, err
		}
		add(code)
	}
	return criteria, nil
}
