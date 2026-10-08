package realization

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// Validation (packet §8). A validation is an explicit durable object; it is never derived automatically
// from the existence of evidence. PASS requires, at the same time: evidence that is present, current,
// bound to the same requirement revision and mechanism, with valid provenance, produced by a real
// execution, and a validation rule that the evidence actually satisfies.
//
// Transport success is not PASS and a missing transport is not FAIL: an unavailable required transport
// without an authorized equivalent produces INCOMPLETE, which is a distinct, non-PASS result.

// Deterministic validation rules. There is no policy DSL: a rule is a fixed predicate over the produced
// evidence a validation names.
const (
	RuleAllEvidenceObservedPass = "ALL_EVIDENCE_OBSERVED_PASS"
	RuleAllEvidenceExitZero     = "ALL_EVIDENCE_EXIT_ZERO"
)

func knownRule(rule string) bool {
	switch rule {
	case RuleAllEvidenceObservedPass, RuleAllEvidenceExitZero:
		return true
	default:
		return false
	}
}

// ValidationInput is the explicit request to run one validation.
type ValidationInput struct {
	ValidationID          string
	RequirementID         string
	MechanismID           string
	EvidenceRequirementID string
	Rule                  string
	Transport             Transport
	TransportAvailable    bool
	EvidenceRefs          []string
}

// RecordValidation runs one deterministic validation and persists its result together with its
// relations. Result, reasons and the current projection commit in one transaction.
func (r *Registry) RecordValidation(ctx context.Context, in ValidationInput) (Validation, error) {
	if in.ValidationID == "" || in.RequirementID == "" || in.MechanismID == "" || in.EvidenceRequirementID == "" {
		return Validation{}, fmt.Errorf("%w: validation id, requirement, mechanism and evidence requirement are required", ErrInvalidRequest)
	}
	if !knownRule(in.Rule) {
		return Validation{}, fmt.Errorf("%w: unknown validation rule %q", ErrInvalidRequest, in.Rule)
	}
	if in.Transport == "" {
		return Validation{}, fmt.Errorf("%w: validation transport is required", ErrInvalidRequest)
	}
	var result Validation
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		rev, err := r.currentRequirement(ctx, tx, in.RequirementID)
		if err != nil {
			return err
		}
		mechanism, err := r.currentMechanism(ctx, tx, in.MechanismID)
		if err != nil {
			return err
		}
		er, err := r.evidenceRequirementForRevision(ctx, tx, in.EvidenceRequirementID)
		if err != nil {
			return err
		}
		if er.RequirementID != in.RequirementID || er.MechanismID != in.MechanismID ||
			mechanism.RequirementID != in.RequirementID {
			return fmt.Errorf("%w: validation names a foreign requirement/mechanism/evidence requirement",
				ErrEvidenceForeign)
		}

		validation := Validation{
			ValidationID:          in.ValidationID,
			RequirementID:         rev.RequirementID,
			RequirementRevision:   rev.Revision,
			MechanismID:           in.MechanismID,
			EvidenceRequirementID: in.EvidenceRequirementID,
			EvidenceRefs:          append([]string(nil), in.EvidenceRefs...),
			Rule:                  in.Rule,
			ExecutedAt:            time.Now().UTC(),
		}
		now := validation.ExecutedAt

		// Mechanism superseded before the validation ran: the old implementation must not produce a new
		// PASS for the requirement (packet §10 "Mechanism superseded").
		if mechanism.Superseded {
			validation.Result = ValidationInvalid
			validation.Reasons = []string{"mechanism " + mechanism.MechanismID + " is superseded by " + mechanism.SupersededBy}
		} else if outcome, reason, refused := goalguard.ValidateTransportBinding(goalguard.TransportBindingInput{
			ValidationRequirement: er.SemanticAcceptance,
			Transport:             goalguard.Transport(in.Transport),
			RequiredPath:          er.Binding.RequiredPath,
			TransportAuthorized:   er.Binding.Authorized,
			TransportAvailable:    in.TransportAvailable,
			EquivalentAuthorized:  er.Binding.EquivalentAuthorized,
			PipelineDesignPresent: er.Binding.PipelineDesignRef != "",
		}); refused {
			validation.Result = ValidationIncomplete
			validation.Reasons = []string{fmt.Sprintf("transport %s is not an authorized path: %s (%s)",
				in.Transport, outcome, reason)}
		} else {
			validation.Result, validation.Reasons = r.evaluateRule(ctx, tx, er, validation, now)
		}

		payload, err := json.Marshal(validation)
		if err != nil {
			return err
		}
		prov, err := provenance(KindValidation, map[string]any{"validation_id": validation.ValidationID,
			"requirement_id": validation.RequirementID, "revision": validation.RequirementRevision,
			"mechanism_id": validation.MechanismID, "result": string(validation.Result),
			"rule": validation.Rule, "transport": string(in.Transport)})
		if err != nil {
			return err
		}
		factID := uniqueFactID("req:validation:" + validation.ValidationID)
		relations := []factstore.FactRelation{{
			ID: uniqueFactID("req:rel:validated_by:" + validation.ValidationID), FromFactID: er.FactID,
			Type: RelationValidatedBy, ToFactID: factID, Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
		for _, ref := range validation.EvidenceRefs {
			evFact, err := tx.CurrentFact(ctx, KindProducedEvidence, ref, r.scope)
			if err != nil {
				continue
			}
			relations = append(relations, factstore.FactRelation{
				ID:         uniqueFactID("req:rel:validates:" + validation.ValidationID + ":" + ref),
				FromFactID: factID, Type: RelationValidates, ToFactID: evFact.ID,
				Provenance: prov, RecordedAt: time.Now().UTC(),
			})
		}
		if err := tx.ResolveCurrentFact(ctx, KindValidation, validation.ValidationID, r.scope, factstore.Fact{
			ID: factID, Type: KindValidation, Subject: validation.ValidationID, Scope: r.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		// Reverse edges are written after the validation fact exists (the relation table has foreign keys):
		// from each evidence object the validation it took part in becomes reachable, which is what makes
		// invalidation of a superseded evidence object deterministic.
		for _, ref := range validation.EvidenceRefs {
			evFact, err := tx.CurrentFact(ctx, KindProducedEvidence, ref, r.scope)
			if err != nil {
				continue
			}
			if err := tx.AddFactRelation(ctx, factstore.FactRelation{
				ID:         uniqueFactID("req:rel:evidence-validated_by:" + validation.ValidationID + ":" + ref),
				FromFactID: evFact.ID, Type: RelationValidatedBy, ToFactID: factID,
				Provenance: prov, RecordedAt: time.Now().UTC(),
			}); err != nil {
				return err
			}
		}
		if err := r.failAt("validation.record"); err != nil {
			return err
		}
		validation.FactID = factID
		result = validation
		return nil
	})
	if err != nil {
		return Validation{}, err
	}
	return result, nil
}

// evaluateRule is the deterministic rule evaluation. Only evidence that is present, current, correctly
// bound and provenance-valid participates; anything else keeps the result away from PASS.
func (r *Registry) evaluateRule(ctx context.Context, tx *factstore.Tx, er EvidenceRequirement,
	validation Validation, now time.Time) (ValidationResult, []string) {
	if len(validation.EvidenceRefs) == 0 {
		return ValidationIncomplete, []string{EvidenceMissing + ": no produced evidence was named"}
	}
	var reasons []string
	usable := 0
	result := ValidationPass
	for _, ref := range validation.EvidenceRefs {
		fact, err := tx.CurrentFact(ctx, KindProducedEvidence, ref, r.scope)
		if err != nil {
			result = worseResult(result, ValidationIncomplete)
			reasons = append(reasons, EvidenceMissing+": "+ref)
			continue
		}
		ev, err := decodeProducedEvidenceFact(fact)
		if err != nil {
			result = worseResult(result, ValidationInvalid)
			reasons = append(reasons, EvidenceProvenance+": "+ref)
			continue
		}
		if code, detail := r.evidenceValidity(er, ev, now); code != "" {
			switch code {
			case EvidenceStaleCode:
				result = worseResult(result, ValidationStale)
			case EvidenceMissing, EvidenceNotRun:
				result = worseResult(result, ValidationIncomplete)
			default:
				result = worseResult(result, ValidationInvalid)
			}
			reasons = append(reasons, code+": "+ref+" ("+detail[0]+")")
			continue
		}
		usable++
		switch validation.Rule {
		case RuleAllEvidenceObservedPass:
			if ev.ObservedResult != "PASS" {
				result = worseResult(result, ValidationFail)
				reasons = append(reasons, fmt.Sprintf("RULE_NOT_SATISFIED: %s observed %q", ref, ev.ObservedResult))
			}
		case RuleAllEvidenceExitZero:
			if ev.ExitStatus != 0 {
				result = worseResult(result, ValidationFail)
				reasons = append(reasons, fmt.Sprintf("RULE_NOT_SATISFIED: %s exited %d", ref, ev.ExitStatus))
			}
		}
	}
	if usable == 0 && result == ValidationPass {
		result = ValidationIncomplete
	}
	if result == ValidationPass {
		reasons = append(reasons, fmt.Sprintf("rule %s satisfied by %d evidence object(s)", validation.Rule, usable))
	}
	return result, reasons
}

// worseResult keeps the most severe non-PASS classification (PASS < INCOMPLETE < FAIL < STALE < INVALID)
// so a validation never reports PASS while any part of its basis is unusable.
func worseResult(current, candidate ValidationResult) ValidationResult {
	rank := map[ValidationResult]int{ValidationPass: 0, ValidationIncomplete: 1, ValidationFail: 2,
		ValidationStale: 3, ValidationInvalid: 4}
	if rank[candidate] > rank[current] {
		return candidate
	}
	return current
}

// CurrentValidation resolves the current projection of one validation identity.
func (r *Registry) CurrentValidation(ctx context.Context, validationID string) (Validation, error) {
	fact, err := r.store.CurrentFact(ctx, KindValidation, validationID, r.scope)
	if err != nil {
		return Validation{}, fmt.Errorf("%w: validation %s", ErrNotFound, validationID)
	}
	return decodeValidationFact(fact)
}

func decodeValidationFact(fact factstore.Fact) (Validation, error) {
	if fact.Type != KindValidation {
		return Validation{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceForeign, fact.ID, fact.Type)
	}
	var v Validation
	if err := json.Unmarshal(fact.Payload, &v); err != nil {
		return Validation{}, err
	}
	if v.ValidationID == "" {
		return Validation{}, fmt.Errorf("%w: fact %s is not a validation", ErrInvalidRequest, fact.ID)
	}
	v.FactID = fact.ID
	return v, nil
}
