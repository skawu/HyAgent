package realization

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// Evidence Requirement and Produced Evidence (packet §6, §7).
//
// Evidence Requirement != Produced Evidence. A requirement states what must be proven, for which target,
// under which semantic acceptance requirement, how fresh it must be and which provenance it needs. A
// produced evidence object records one real execution. "A test file exists", "a command exists" and "a
// workflow is green" are none of them evidence, and none of them produce acceptance.

// Reason codes reported by evidence validation (deterministic, no model judgement).
const (
	EvidenceMissing        = "EVIDENCE_MISSING"
	EvidenceWrongRevision  = "EVIDENCE_WRONG_REVISION"
	EvidenceWrongMechanism = "EVIDENCE_WRONG_MECHANISM"
	EvidenceSupersededCode = "EVIDENCE_SUPERSEDED"
	EvidenceStaleCode      = "EVIDENCE_STALE"
	EvidenceProvenance     = "EVIDENCE_PROVENANCE_INVALID"
	EvidenceNotRun         = "EVIDENCE_NOT_RUN"
)

// DefineEvidenceRequirement binds an evidence requirement to a mechanism of the current requirement
// revision.
func (r *Registry) DefineEvidenceRequirement(ctx context.Context, er EvidenceRequirement) (EvidenceRequirement, error) {
	if er.EvidenceRequirementID == "" || er.MechanismID == "" || er.RequirementID == "" {
		return EvidenceRequirement{}, fmt.Errorf("%w: evidence requirement id, requirement id and mechanism id are required", ErrInvalidRequest)
	}
	if er.ProvesWhat == "" || er.Target == "" || er.SemanticAcceptance == "" || len(er.RequiredProvenance) == 0 || er.FreshnessSeconds <= 0 {
		return EvidenceRequirement{}, fmt.Errorf("%w: proves-what, target, semantic acceptance, freshness and required provenance are all required",
			ErrInvalidRequest)
	}
	var result EvidenceRequirement
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		rev, err := r.currentRequirement(ctx, tx, er.RequirementID)
		if err != nil {
			return err
		}
		if er.RequirementRevision == 0 {
			er.RequirementRevision = rev.Revision
		}
		if er.RequirementRevision != rev.Revision {
			return fmt.Errorf("%w: evidence requirement binds r%d, current is r%d", ErrStaleRevision,
				er.RequirementRevision, rev.Revision)
		}
		mechanism, err := r.currentMechanism(ctx, tx, er.MechanismID)
		if err != nil {
			return err
		}
		if mechanism.RequirementID != er.RequirementID || mechanism.RequirementRevision != rev.Revision {
			return fmt.Errorf("%w: mechanism %s does not belong to %s r%d", ErrUnknownMechanism,
				er.MechanismID, er.RequirementID, rev.Revision)
		}
		if err := validateTransportBinding(er); err != nil {
			return err
		}
		er.Superseded = false
		er.RecordedAt = time.Now().UTC()
		payload, err := json.Marshal(er)
		if err != nil {
			return err
		}
		prov, err := provenance(KindEvidenceRequirement, map[string]any{
			"evidence_requirement_id": er.EvidenceRequirementID, "requirement_id": er.RequirementID,
			"requirement_revision": er.RequirementRevision, "mechanism_id": er.MechanismID,
			"transport": string(er.Binding.Transport), "transport_required_path": er.Binding.RequiredPath})
		if err != nil {
			return err
		}
		factID := uniqueFactID("req:evidence_requirement:" + er.EvidenceRequirementID)
		relations := []factstore.FactRelation{{
			ID: uniqueFactID("req:rel:requires_evidence:" + er.EvidenceRequirementID), FromFactID: mechanism.FactID,
			Type: RelationRequiresEvidence, ToFactID: factID, Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
		if err := tx.ResolveCurrentFact(ctx, KindEvidenceRequirement, er.EvidenceRequirementID, r.scope,
			factstore.Fact{ID: factID, Type: KindEvidenceRequirement, Subject: er.EvidenceRequirementID,
				Scope: r.scope, Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("evidence_requirement.define"); err != nil {
			return err
		}
		er.FactID = factID
		result = er
		return nil
	})
	if err != nil {
		return EvidenceRequirement{}, err
	}
	return result, nil
}

// CurrentEvidenceRequirement resolves the current projection of one evidence requirement.
func (r *Registry) CurrentEvidenceRequirement(ctx context.Context, id string) (EvidenceRequirement, error) {
	fact, err := r.store.CurrentFact(ctx, KindEvidenceRequirement, id, r.scope)
	if err != nil {
		return EvidenceRequirement{}, fmt.Errorf("%w: evidence requirement %s", ErrNotFound, id)
	}
	return decodeEvidenceRequirementFact(fact)
}

func decodeEvidenceRequirementFact(fact factstore.Fact) (EvidenceRequirement, error) {
	if fact.Type != KindEvidenceRequirement {
		return EvidenceRequirement{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceForeign, fact.ID, fact.Type)
	}
	var er EvidenceRequirement
	if err := json.Unmarshal(fact.Payload, &er); err != nil {
		return EvidenceRequirement{}, err
	}
	if er.EvidenceRequirementID == "" || er.RequirementID == "" {
		return EvidenceRequirement{}, fmt.Errorf("%w: fact %s is not an evidence requirement", ErrInvalidRequest, fact.ID)
	}
	er.FactID = fact.ID
	return er, nil
}

// validateTransportBinding evaluates a binding with the accepted validation-transport rule (Goal Guard,
// HRE-20260928-027). This package does not carry a second copy of that policy.
func validateTransportBinding(er EvidenceRequirement) error {
	outcome, reason, refused := goalguard.ValidateTransportBinding(goalguard.TransportBindingInput{
		ValidationRequirement: er.SemanticAcceptance,
		Transport:             goalguard.Transport(er.Binding.Transport),
		RequiredPath:          er.Binding.RequiredPath,
		TransportAuthorized:   er.Binding.Authorized,
		TransportAvailable:    true,
		EquivalentAuthorized:  er.Binding.EquivalentAuthorized,
		PipelineDesignPresent: er.Binding.PipelineDesignRef != "",
	})
	if !refused {
		return nil
	}
	return fmt.Errorf("%w: %s -> %s (%s)", ErrTransportRefused, er.Binding.Transport, outcome, reason)
}

// RecordProducedEvidence records one real execution. It must name an evidence requirement bound to the
// current requirement revision, and it records what actually ran, with which exit status, which observed
// result and which transport.
func (r *Registry) RecordProducedEvidence(ctx context.Context, ev ProducedEvidence) (ProducedEvidence, error) {
	if ev.ProducedEvidenceID == "" || ev.EvidenceRequirementID == "" {
		return ProducedEvidence{}, fmt.Errorf("%w: produced evidence id and evidence requirement id are required", ErrInvalidRequest)
	}
	if ev.Source == "" {
		return ProducedEvidence{}, fmt.Errorf("%w: produced evidence needs a real source", ErrInvalidRequest)
	}
	if ev.ObservedResult == "" {
		return ProducedEvidence{}, fmt.Errorf("%w: produced evidence needs an observed result", ErrInvalidRequest)
	}
	if ev.ExecutedAt.IsZero() {
		return ProducedEvidence{}, fmt.Errorf("%w: produced evidence needs an execution time", ErrInvalidRequest)
	}
	var result ProducedEvidence
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		er, err := r.evidenceRequirementForRevision(ctx, tx, ev.EvidenceRequirementID)
		if err != nil {
			return err
		}
		if ev.Transport == "" {
			ev.Transport = er.Binding.Transport
		}
		ev.RequirementID = er.RequirementID
		ev.RequirementRevision = er.RequirementRevision
		ev.MechanismID = er.MechanismID
		ev.Superseded = false
		ev.SupersededReason = ""
		payload, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		prov, err := provenance(KindProducedEvidence, map[string]any{
			"produced_evidence_id": ev.ProducedEvidenceID, "evidence_requirement_id": ev.EvidenceRequirementID,
			"requirement_id": ev.RequirementID, "revision": ev.RequirementRevision, "mechanism_id": ev.MechanismID,
			"transport": string(ev.Transport), "source": ev.Source})
		if err != nil {
			return err
		}
		factID := uniqueFactID("req:produced_evidence:" + ev.ProducedEvidenceID)
		relations := []factstore.FactRelation{{
			ID: uniqueFactID("req:rel:satisfied_by:" + ev.ProducedEvidenceID), FromFactID: er.FactID,
			Type: RelationSatisfies, ToFactID: factID, Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
		if err := tx.ResolveCurrentFact(ctx, KindProducedEvidence, ev.ProducedEvidenceID, r.scope,
			factstore.Fact{ID: factID, Type: KindProducedEvidence, Subject: ev.ProducedEvidenceID, Scope: r.scope,
				Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("produced_evidence.record"); err != nil {
			return err
		}
		ev.FactID = factID
		result = ev
		return nil
	})
	if err != nil {
		return ProducedEvidence{}, err
	}
	return result, nil
}

// CurrentProducedEvidence resolves the current projection of one produced evidence identity.
func (r *Registry) CurrentProducedEvidence(ctx context.Context, id string) (ProducedEvidence, error) {
	fact, err := r.store.CurrentFact(ctx, KindProducedEvidence, id, r.scope)
	if err != nil {
		return ProducedEvidence{}, fmt.Errorf("%w: produced evidence %s", ErrNotFound, id)
	}
	return decodeProducedEvidenceFact(fact)
}

func (r *Registry) evidenceRequirementForRevision(ctx context.Context, rd factReader, id string) (EvidenceRequirement, error) {
	fact, err := rd.CurrentFact(ctx, KindEvidenceRequirement, id, r.scope)
	if err != nil {
		return EvidenceRequirement{}, fmt.Errorf("%w: evidence requirement %s", ErrUnknownEvidenceRequirement, id)
	}
	er, err := decodeEvidenceRequirementFact(fact)
	if err != nil {
		return EvidenceRequirement{}, err
	}
	rev, err := r.currentRequirement(ctx, rd, er.RequirementID)
	if err != nil {
		return EvidenceRequirement{}, err
	}
	if er.RequirementRevision != rev.Revision {
		return EvidenceRequirement{}, fmt.Errorf("%w: evidence requirement binds r%d, current is r%d",
			ErrStaleRevision, er.RequirementRevision, rev.Revision)
	}
	return er, nil
}

// decodeProducedEvidenceFact validates that a durable fact really is a registry-produced evidence record
// with the provenance the contract requires. A hand-written or foreign fact is refused: provenance
// validity is part of validation, so it can never be assumed.
func decodeProducedEvidenceFact(fact factstore.Fact) (ProducedEvidence, error) {
	if fact.Type != KindProducedEvidence {
		return ProducedEvidence{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceForeign, fact.ID, fact.Type)
	}
	var ev ProducedEvidence
	if err := json.Unmarshal(fact.Payload, &ev); err != nil {
		return ProducedEvidence{}, fmt.Errorf("%w: %v", ErrEvidenceForeign, err)
	}
	var prov struct {
		Contract              string `json:"contract"`
		Kind                  string `json:"kind"`
		Source                string `json:"source"`
		RequirementID         string `json:"requirement_id"`
		Revision              int64  `json:"revision"`
		MechanismID           string `json:"mechanism_id"`
		EvidenceRequirementID string `json:"evidence_requirement_id"`
	}
	if err := json.Unmarshal(fact.Provenance, &prov); err != nil {
		return ProducedEvidence{}, fmt.Errorf("%w: %v", ErrProvenanceInvalid, err)
	}
	if prov.Kind != KindProducedEvidence || prov.Contract == "" || prov.Source == "" || prov.RequirementID == "" ||
		prov.Revision <= 0 || prov.MechanismID == "" || prov.EvidenceRequirementID == "" {
		return ProducedEvidence{}, fmt.Errorf("%w: fact %s", ErrProvenanceInvalid, fact.ID)
	}
	if prov.RequirementID != ev.RequirementID || prov.Revision != ev.RequirementRevision ||
		prov.Source != ev.Source || prov.MechanismID != ev.MechanismID ||
		prov.EvidenceRequirementID != ev.EvidenceRequirementID {
		return ProducedEvidence{}, fmt.Errorf("%w: fact %s provenance disagrees with its body", ErrProvenanceInvalid, fact.ID)
	}
	if ev.ProducedEvidenceID == "" || ev.ObservedResult == "" || ev.Source == "" {
		return ProducedEvidence{}, fmt.Errorf("%w: fact %s body is incomplete", ErrProvenanceInvalid, fact.ID)
	}
	ev.FactID = fact.ID
	return ev, nil
}

// evidenceValidity decides whether one produced evidence object is usable as the basis of a validation
// for the requirement revision bound to the evidence requirement. It returns "" when usable, otherwise a
// deterministic reason code plus an explanation.
func (r *Registry) evidenceValidity(er EvidenceRequirement, ev ProducedEvidence, now time.Time) (string, []string) {
	if ev.Superseded {
		return EvidenceSupersededCode, []string{"produced evidence was superseded"}
	}
	if ev.RequirementID != er.RequirementID || ev.MechanismID != er.MechanismID {
		return EvidenceWrongMechanism, []string{fmt.Sprintf(
			"produced evidence belongs to requirement %s mechanism %s, expected %s/%s",
			ev.RequirementID, ev.MechanismID, er.RequirementID, er.MechanismID)}
	}
	if ev.RequirementRevision != er.RequirementRevision {
		return EvidenceWrongRevision, []string{fmt.Sprintf(
			"produced evidence is bound to r%d, the evidence requirement is bound to r%d",
			ev.RequirementRevision, er.RequirementRevision)}
	}
	if ev.EvidenceRequirementID != er.EvidenceRequirementID {
		return EvidenceWrongMechanism, []string{"produced evidence belongs to a different evidence requirement"}
	}
	if ev.ObservedResult == string(ValidationNotRun) || ev.ObservedResult == "" {
		return EvidenceNotRun, []string{"the recorded execution did not run"}
	}
	if er.FreshnessSeconds > 0 {
		age := now.Sub(ev.ExecutedAt)
		if age > time.Duration(er.FreshnessSeconds)*time.Second {
			return EvidenceStaleCode, []string{fmt.Sprintf("produced evidence is %s old, freshness allows %ds",
				age.Round(time.Second), er.FreshnessSeconds)}
		}
	}
	return "", nil
}

// SupersedeProducedEvidence marks produced evidence as superseded (packet §10 "Evidence superseded") and,
// in the same transaction, re-evaluates every acceptance whose basis included it.
func (r *Registry) SupersedeProducedEvidence(ctx context.Context, producedEvidenceID, reason string) (ProducedEvidence, error) {
	if producedEvidenceID == "" {
		return ProducedEvidence{}, fmt.Errorf("%w: produced evidence id is required", ErrInvalidRequest)
	}
	var result ProducedEvidence
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		fact, err := tx.CurrentFact(ctx, KindProducedEvidence, producedEvidenceID, r.scope)
		if err != nil {
			return fmt.Errorf("%w: produced evidence %s", ErrNotFound, producedEvidenceID)
		}
		ev, err := decodeProducedEvidenceFact(fact)
		if err != nil {
			return err
		}
		if ev.Superseded {
			return fmt.Errorf("%w: produced evidence %s", ErrAlreadySuperseded, producedEvidenceID)
		}
		ev.Superseded = true
		ev.SupersededReason = reason
		payload, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		prov, err := provenance(KindProducedEvidence, map[string]any{
			"produced_evidence_id": ev.ProducedEvidenceID, "evidence_requirement_id": ev.EvidenceRequirementID,
			"requirement_id": ev.RequirementID, "revision": ev.RequirementRevision, "mechanism_id": ev.MechanismID,
			"transport": string(ev.Transport), "source": ev.Source, "reason": reason})
		if err != nil {
			return err
		}
		factID := uniqueFactID("req:produced_evidence:" + producedEvidenceID + ":superseded")
		relations := []factstore.FactRelation{{
			ID: uniqueFactID("req:rel:evidence-supersedes:" + producedEvidenceID), FromFactID: factID,
			Type: RelationSupersedes, ToFactID: fact.ID, Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
		if err := tx.ResolveCurrentFact(ctx, KindProducedEvidence, producedEvidenceID, r.scope, factstore.Fact{
			ID: factID, Type: KindProducedEvidence, Subject: producedEvidenceID, Scope: r.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("produced_evidence.supersede"); err != nil {
			return err
		}
		if err := r.invalidateAcceptancesForEvidence(ctx, tx, producedEvidenceID,
			"evidence superseded: "+reason); err != nil {
			return err
		}
		ev.FactID = factID
		result = ev
		return nil
	})
	if err != nil {
		return ProducedEvidence{}, err
	}
	return result, nil
}
