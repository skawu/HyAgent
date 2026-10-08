package realization

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Acceptance (packet §9, §10). Three layers that must never collapse:
//
//	Machine Validation Result  !=  Owner Engineering Acceptance  !=  Human Acceptance
//
// An acceptance is an explicit authority decision over a validation basis. It cannot be produced by a
// validation result, by a model, or by writing a string: it must name an authority reference that was
// registered separately, and a Human acceptance must rest on a registered Human evidence artifact whose
// source file exists.

// AcceptanceInput is the explicit request to record one authority decision.
type AcceptanceInput struct {
	AcceptanceID         string
	Authority            AcceptanceAuthority
	AuthorityReferenceID string
	RequirementID        string
	ValidationRefs       []string
	Result               AcceptanceResult
	// Actor is who is recording the decision. A machine actor may never record an acceptance; the record
	// is the projection of an authority decision that already happened elsewhere.
	Actor string
}

// RegisterHumanEvidence records the durable projection of a Human evidence artifact. The source file must
// exist and its content digest is recorded, so a Human authority source cannot be invented by writing a
// string (AGENTS.md "Requirement capture order").
func (r *Registry) RegisterHumanEvidence(ctx context.Context, he HumanEvidence) (HumanEvidence, error) {
	if he.HumanEvidenceID == "" || he.SourcePath == "" {
		return HumanEvidence{}, fmt.Errorf("%w: human evidence id and source path are required", ErrInvalidRequest)
	}
	data, err := os.ReadFile(he.SourcePath)
	if err != nil {
		return HumanEvidence{}, fmt.Errorf("%w: human evidence source %s is not readable: %v", ErrAuthorityRequired,
			he.SourcePath, err)
	}
	sum := sha256.Sum256(data)
	he.ContentDigest = hex.EncodeToString(sum[:])
	he.RecordedAt = time.Now().UTC()
	payload, err := json.Marshal(he)
	if err != nil {
		return HumanEvidence{}, err
	}
	prov, err := provenance(KindHumanEvidence, map[string]any{"human_evidence_id": he.HumanEvidenceID,
		"source_path": he.SourcePath, "content_digest": he.ContentDigest})
	if err != nil {
		return HumanEvidence{}, err
	}
	err = r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		previous, prevErr := transactionHumanEvidence(ctx, tx, r.scope, he.HumanEvidenceID)
		factID := uniqueFactID("req:human_evidence:" + he.HumanEvidenceID)
		var relations []factstore.FactRelation
		if prevErr == nil && previous.FactID != "" {
			// append-only supersession: the earlier artifact stays readable, and authority that rested on it
			// remains reachable so it can be invalidated
			relations = append(relations, factstore.FactRelation{
				ID: uniqueFactID("req:rel:human-evidence-supersedes:" + he.HumanEvidenceID), FromFactID: factID,
				Type: RelationSupersedes, ToFactID: previous.FactID, Provenance: prov,
				RecordedAt: time.Now().UTC(),
			})
		}
		if err := tx.ResolveCurrentFact(ctx, KindHumanEvidence, he.HumanEvidenceID, r.scope, factstore.Fact{
			ID: factID, Type: KindHumanEvidence,
			Subject: he.HumanEvidenceID, Scope: r.scope, Provenance: prov, Payload: payload,
			RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("human_evidence.register"); err != nil {
			return err
		}
		// A Human artifact whose content changed is no longer the artifact the authority was verified
		// against: the previously verified authority must not stay usable.
		if prevErr == nil && previous.ContentDigest != "" && previous.ContentDigest != he.ContentDigest {
			return r.invalidateAuthorityForHumanEvidence(ctx, tx, he.HumanEvidenceID,
				"Human evidence content changed after authority verification")
		}
		return nil
	})
	if err != nil {
		return HumanEvidence{}, err
	}
	return he, nil
}

// transactionHumanEvidence reads one Human evidence record through the caller's reader.
func transactionHumanEvidence(ctx context.Context, rd factReader, scope, humanEvidenceID string) (HumanEvidence, error) {
	fact, err := rd.CurrentFact(ctx, KindHumanEvidence, humanEvidenceID, scope)
	if err != nil {
		return HumanEvidence{}, err
	}
	var he HumanEvidence
	if err := json.Unmarshal(fact.Payload, &he); err != nil {
		return HumanEvidence{}, err
	}
	he.FactID = fact.ID
	return he, nil
}

// CurrentHumanEvidence resolves one registered Human evidence projection.
func (r *Registry) CurrentHumanEvidence(ctx context.Context, id string) (HumanEvidence, error) {
	fact, err := r.store.CurrentFact(ctx, KindHumanEvidence, id, r.scope)
	if err != nil {
		return HumanEvidence{}, fmt.Errorf("%w: human evidence %s", ErrNotFound, id)
	}
	var he HumanEvidence
	if err := json.Unmarshal(fact.Payload, &he); err != nil {
		return HumanEvidence{}, err
	}
	he.FactID = fact.ID
	return he, nil
}

// RegisterAuthorityReference registers the artifact an acceptance may consume. It no longer accepts caller
// supplied authority strings: it can only point at an existing VERIFIED authority evidence record, which is
// what makes "the caller says this PR was merged" insufficient on its own.
func (r *Registry) RegisterAuthorityReference(ctx context.Context, ref AuthorityReference) (AuthorityReference, error) {
	if ref.AuthorityReferenceID == "" || ref.AuthorityEvidenceID == "" {
		return AuthorityReference{}, fmt.Errorf("%w: authority reference id and authority evidence id are required",
			ErrInvalidRequest)
	}
	var result AuthorityReference
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		evidence, err := r.currentAuthorityEvidence(ctx, tx, ref.AuthorityEvidenceID)
		if err != nil {
			return err
		}
		if !evidence.Verified() {
			return fmt.Errorf("%w: %s is %s", ErrAuthorityUnverified, ref.AuthorityEvidenceID, evidence.State)
		}
		// the artifact is re-observed at registration too, so a stale source never enters as authority
		if err := r.reverifyAuthority(ctx, tx, evidence); err != nil {
			return err
		}
		registered := AuthorityReference{
			AuthorityReferenceID: ref.AuthorityReferenceID,
			AuthorityEvidenceID:  evidence.AuthorityEvidenceID,
			State:                evidence.State,
			RecordedAt:           time.Now().UTC(),
		}
		prov, err := provenance(KindAuthorityReference, map[string]any{
			"authority_reference_id": registered.AuthorityReferenceID,
			"authority_evidence_id":  registered.AuthorityEvidenceID,
			"authority_type":         string(evidence.Type),
			"locator":                evidence.Locator,
			"state":                  string(evidence.State),
			"verified_by":            evidence.Verifier})
		if err != nil {
			return err
		}
		factID := uniqueFactID("req:authority_reference:" + registered.AuthorityReferenceID)
		relations := []factstore.FactRelation{{
			ID:         uniqueFactID("req:rel:authority_reference:" + registered.AuthorityReferenceID),
			FromFactID: factID, Type: RelationAccepts, ToFactID: evidence.FactID,
			Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
		if err := tx.ResolveCurrentFact(ctx, KindAuthorityReference, registered.AuthorityReferenceID, r.scope,
			factstore.Fact{ID: factID, Type: KindAuthorityReference, Subject: registered.AuthorityReferenceID,
				Scope: r.scope, Provenance: prov, Payload: mustJSON(registered),
				RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("authority_reference.register"); err != nil {
			return err
		}
		result = registered
		return nil
	})
	if err != nil {
		return AuthorityReference{}, err
	}
	return result, nil
}

// CurrentAuthorityReference resolves one registered authority reference.
func (r *Registry) CurrentAuthorityReference(ctx context.Context, id string) (AuthorityReference, error) {
	return r.currentAuthorityReference(ctx, r.store, id)
}

func (r *Registry) currentAuthorityReference(ctx context.Context, rd factReader, id string) (AuthorityReference, error) {
	fact, err := rd.CurrentFact(ctx, KindAuthorityReference, id, r.scope)
	if err != nil {
		return AuthorityReference{}, fmt.Errorf("%w: authority reference %s", ErrNotFound, id)
	}
	var ref AuthorityReference
	if err := json.Unmarshal(fact.Payload, &ref); err != nil {
		return AuthorityReference{}, err
	}
	ref.FactID = fact.ID
	return ref, nil
}

// RecordAcceptance records one explicit authority decision over a validation basis.
//
// It refuses: a machine actor; an acceptance whose authority reference is not registered; a Human
// acceptance whose reference is not a registered Human decision backed by an existing Human evidence
// artifact; and an ACCEPTED result whose validation basis is missing, not current-revision, not PASS, or
// resting on superseded/stale evidence. PASS alone never produces an acceptance: this call is the
// separate, explicit act.
func (r *Registry) RecordAcceptance(ctx context.Context, in AcceptanceInput) (Acceptance, error) {
	if in.AcceptanceID == "" || in.RequirementID == "" || in.AuthorityReferenceID == "" {
		return Acceptance{}, fmt.Errorf("%w: acceptance id, requirement id and authority reference id are required",
			ErrInvalidRequest)
	}
	if in.Result != AcceptanceAccepted && in.Result != AcceptanceRejected {
		return Acceptance{}, fmt.Errorf("%w: unknown acceptance result %q", ErrInvalidRequest, in.Result)
	}
	var result Acceptance
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		rev, err := r.currentRequirement(ctx, tx, in.RequirementID)
		if err != nil {
			return err
		}
		ref, err := r.currentAuthorityReference(ctx, tx, in.AuthorityReferenceID)
		if err != nil {
			return err
		}
		evidence, err := r.currentAuthorityEvidence(ctx, tx, ref.AuthorityEvidenceID)
		if err != nil {
			return err
		}
		// Authenticity: only a verified artifact can be consumed, and it must still verify right now.
		// The caller's Actor string is audit metadata and is never consulted here.
		switch in.Authority {
		case AuthorityOwnerEngineering:
			if evidence.Type == ReferenceHumanDecision {
				return fmt.Errorf("%w: an Owner engineering acceptance cannot consume a Human decision artifact",
					ErrAuthorityMismatch)
			}
		case AuthorityHuman:
			if evidence.Type != ReferenceHumanDecision || evidence.HumanEvidenceID == "" {
				return fmt.Errorf("%w: Human acceptance requires a verified Human decision artifact",
					ErrAuthorityMismatch)
			}
		default:
			return fmt.Errorf("%w: unknown acceptance authority %q", ErrInvalidRequest, in.Authority)
		}
		if err := r.reverifyAuthority(ctx, tx, evidence); err != nil {
			return err
		}

		acceptance := Acceptance{
			AcceptanceID:         in.AcceptanceID,
			Authority:            in.Authority,
			AuthorityReferenceID: in.AuthorityReferenceID,
			RequirementID:        rev.RequirementID,
			RequirementRevision:  rev.Revision,
			ValidationRefs:       append([]string(nil), in.ValidationRefs...),
			Result:               in.Result,
			DecidedAt:            time.Now().UTC(),
		}
		var validationFacts []string
		if len(in.ValidationRefs) == 0 {
			if in.Result == AcceptanceAccepted {
				return fmt.Errorf("%w: acceptance needs a validation basis", ErrValidationNotRun)
			}
		}
		for _, id := range in.ValidationRefs {
			fact, err := tx.CurrentFact(ctx, KindValidation, id, r.scope)
			if err != nil {
				return fmt.Errorf("%w: validation %s", ErrValidationNotRun, id)
			}
			validation, err := decodeValidationFact(fact)
			if err != nil {
				return err
			}
			if validation.RequirementID != rev.RequirementID || validation.RequirementRevision != rev.Revision {
				return fmt.Errorf("%w: validation %s does not belong to %s r%d", ErrStaleRevision, id,
					rev.RequirementID, rev.Revision)
			}
			if in.Result == AcceptanceAccepted {
				if validation.Result != ValidationPass {
					return fmt.Errorf("%w: validation %s is %s", ErrValidationNotRun, id, validation.Result)
				}
				for _, ref := range validation.EvidenceRefs {
					evFact, err := tx.CurrentFact(ctx, KindProducedEvidence, ref, r.scope)
					if err != nil {
						return fmt.Errorf("%w: %s", ErrEvidenceMissing, ref)
					}
					ev, err := decodeProducedEvidenceFact(evFact)
					if err != nil {
						return err
					}
					if ev.Superseded {
						return fmt.Errorf("%w: basis evidence %s was superseded; revalidation is required",
							ErrEvidenceInvalid, ref)
					}
					acceptance.EvidenceRefs = append(acceptance.EvidenceRefs, ref)
				}
			}
			validationFacts = append(validationFacts, fact.ID)
		}

		payload, err := json.Marshal(acceptance)
		if err != nil {
			return err
		}
		prov, err := provenance(KindAcceptance, map[string]any{"acceptance_id": acceptance.AcceptanceID,
			"authority": string(acceptance.Authority), "authority_reference_id": acceptance.AuthorityReferenceID,
			"authority_evidence_id": evidence.AuthorityEvidenceID, "authority_type": string(evidence.Type),
			"authority_state": string(evidence.State), "verified_by": evidence.Verifier,
			"locator": evidence.Locator, "canonical_identity": evidence.CanonicalIdentity,
			"requirement_id": acceptance.RequirementID, "revision": acceptance.RequirementRevision,
			"result": string(acceptance.Result), "actor_metadata": in.Actor})
		if err != nil {
			return err
		}
		acceptanceFactID := uniqueFactID("req:acceptance:" + acceptance.AcceptanceID)
		relations := make([]factstore.FactRelation, 0, len(validationFacts))
		for _, validationFactID := range validationFacts {
			relations = append(relations, factstore.FactRelation{
				ID: uniqueFactID("req:rel:accepts:" + acceptance.AcceptanceID), FromFactID: acceptanceFactID,
				Type: RelationAccepts, ToFactID: validationFactID, Provenance: prov, RecordedAt: time.Now().UTC(),
			})
		}
		if err := tx.ResolveCurrentFact(ctx, KindAcceptance, acceptance.AcceptanceID, r.scope, factstore.Fact{
			ID: acceptanceFactID, Type: KindAcceptance, Subject: acceptance.AcceptanceID, Scope: r.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		// reverse edges, so the chain is traversable from the requirement revision and from the
		// validation it accepts (used by invalidation)
		if err := tx.AddFactRelation(ctx, factstore.FactRelation{
			ID: uniqueFactID("req:rel:rev-accepted_by:" + acceptance.AcceptanceID), FromFactID: rev.FactID,
			Type: RelationAccepts, ToFactID: acceptanceFactID, Provenance: prov, RecordedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
		for _, validationFactID := range validationFacts {
			if err := tx.AddFactRelation(ctx, factstore.FactRelation{
				ID:         uniqueFactID("req:rel:validation-accepted_by:" + acceptance.AcceptanceID),
				FromFactID: validationFactID, Type: RelationAccepts, ToFactID: acceptanceFactID,
				Provenance: prov, RecordedAt: time.Now().UTC(),
			}); err != nil {
				return err
			}
		}
		if err := tx.AddFactRelation(ctx, factstore.FactRelation{
			ID:         uniqueFactID("req:rel:authority-accepted_by:" + acceptance.AcceptanceID),
			FromFactID: evidence.FactID, Type: RelationAccepts, ToFactID: acceptanceFactID,
			Provenance: prov, RecordedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
		if err := r.failAt("acceptance.record"); err != nil {
			return err
		}
		acceptance.FactID = acceptanceFactID
		result = acceptance
		return nil
	})
	if err != nil {
		return Acceptance{}, err
	}
	return result, nil
}

// CurrentAcceptance resolves the current projection of one acceptance identity.
func (r *Registry) CurrentAcceptance(ctx context.Context, acceptanceID string) (Acceptance, error) {
	fact, err := r.store.CurrentFact(ctx, KindAcceptance, acceptanceID, r.scope)
	if err != nil {
		return Acceptance{}, fmt.Errorf("%w: acceptance %s", ErrNotFound, acceptanceID)
	}
	return decodeAcceptanceFact(fact)
}

func decodeAcceptanceFact(fact factstore.Fact) (Acceptance, error) {
	if fact.Type != KindAcceptance {
		return Acceptance{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceForeign, fact.ID, fact.Type)
	}
	var acc Acceptance
	if err := json.Unmarshal(fact.Payload, &acc); err != nil {
		return Acceptance{}, err
	}
	if acc.AcceptanceID == "" {
		return Acceptance{}, fmt.Errorf("%w: fact %s is not an acceptance", ErrInvalidRequest, fact.ID)
	}
	acc.FactID = fact.ID
	return acc, nil
}

// markAcceptanceStale writes the invalidation projection of one acceptance: the basis of the acceptance
// changed, so the current realization must not keep presenting itself as validly accepted.
func (r *Registry) markAcceptanceStale(ctx context.Context, w factWriter, acc Acceptance, reason string) error {
	if acc.RevalidationRequired && acc.Stale {
		return nil
	}
	acc.Stale = true
	acc.RevalidationRequired = true
	acc.Reasons = append(acc.Reasons, reason)
	payload, err := json.Marshal(acc)
	if err != nil {
		return err
	}
	prov, err := provenance(KindAcceptance, map[string]any{"acceptance_id": acc.AcceptanceID,
		"authority": string(acc.Authority), "authority_reference_id": acc.AuthorityReferenceID,
		"requirement_id": acc.RequirementID, "revision": acc.RequirementRevision,
		"result": string(acc.Result), "revalidation_required": true, "reason": reason})
	if err != nil {
		return err
	}
	return w.ResolveCurrentFact(ctx, KindAcceptance, acc.AcceptanceID, r.scope, factstore.Fact{
		ID: uniqueFactID("req:acceptance:" + acc.AcceptanceID + ":stale"), Type: KindAcceptance,
		Subject: acc.AcceptanceID, Scope: r.scope, Provenance: prov, Payload: payload,
		RecordedAt: time.Now().UTC()}, nil)
}

// invalidateAcceptancesForEvidence re-evaluates every acceptance reachable from one produced evidence
// object (via the durable relations) after that evidence was superseded.
func (r *Registry) invalidateAcceptancesForEvidence(ctx context.Context, w factWriter, producedEvidenceID, reason string) error {
	facts, err := r.walkFromObject(ctx, w, KindProducedEvidence, producedEvidenceID, 5)
	if err != nil {
		return err
	}
	for _, fact := range facts {
		if fact.Type != KindAcceptance {
			continue
		}
		acc, err := decodeAcceptanceFact(fact)
		if err != nil {
			continue
		}
		current, err := r.currentAcceptance(ctx, w, acc.AcceptanceID)
		if err != nil {
			continue
		}
		if !contains(current.EvidenceRefs, producedEvidenceID) && !acceptanceDependsOnEvidence(facts, current, producedEvidenceID) {
			continue
		}
		if err := r.markAcceptanceStale(ctx, w, current, reason); err != nil {
			return err
		}
	}
	return nil
}

// acceptanceDependsOnEvidence reports whether one of the acceptances' validations named the evidence.
func acceptanceDependsOnEvidence(facts []factstore.Fact, acc Acceptance, producedEvidenceID string) bool {
	for _, fact := range facts {
		if fact.Type != KindValidation {
			continue
		}
		v, err := decodeValidationFact(fact)
		if err != nil || !contains(acc.ValidationRefs, v.ValidationID) {
			continue
		}
		if contains(v.EvidenceRefs, producedEvidenceID) {
			return true
		}
	}
	return false
}

// invalidateAcceptancesForMechanism re-evaluates every acceptance reachable from one mechanism after that
// mechanism was superseded: an acceptance of the old implementation must not keep proving the new one.
func (r *Registry) invalidateAcceptancesForMechanism(ctx context.Context, w factWriter, mechanismID, reason string) error {
	facts, err := r.walkFromObject(ctx, w, KindMechanism, mechanismID, 5)
	if err != nil {
		return err
	}
	for _, fact := range facts {
		if fact.Type != KindAcceptance {
			continue
		}
		acc, err := decodeAcceptanceFact(fact)
		if err != nil {
			continue
		}
		current, err := r.currentAcceptance(ctx, w, acc.AcceptanceID)
		if err != nil {
			continue
		}
		if err := r.markAcceptanceStale(ctx, w, current, reason); err != nil {
			return err
		}
	}
	return nil
}

func (r *Registry) currentAcceptance(ctx context.Context, rd factReader, acceptanceID string) (Acceptance, error) {
	fact, err := rd.CurrentFact(ctx, KindAcceptance, acceptanceID, r.scope)
	if err != nil {
		return Acceptance{}, fmt.Errorf("%w: acceptance %s", ErrNotFound, acceptanceID)
	}
	return decodeAcceptanceFact(fact)
}
