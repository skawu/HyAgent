package responsibility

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

// Responsibility Evidence and the prohibited-inference rules (RB-I2, packet §10/§16).
//
// A responsibility claim is only as good as its basis. The admissible bases are exactly the accepted ones
// (Human confirmation, an accepted Product/Architecture/Technology decision, a verifiable
// product/install/config/deployment fact, or an official contract/licence). A relation fact is not among
// them: `calls`, `localhost`, a PID, a port, a socket or API reachability prove a relationship or a
// locator, never ownership.

// nonAuthorityObservations are the observation kinds that may not support any responsibility claim. They
// are Resource/Relation evidence at most (packet §16).
func nonAuthorityObservations() []ObservationKind {
	return []ObservationKind{ObservationHostname, ObservationPID, ObservationPort, ObservationSocket,
		ObservationAPIAvailable}
}

// RegisterResponsibilityEvidence records one accepted basis. It refuses evidence that could only prove a
// relationship or a locator, and it refuses a managed-resource contract that tries to claim more than the
// contract may cover.
func (r *Registry) RegisterResponsibilityEvidence(ctx context.Context, ev ResponsibilityEvidence) (ResponsibilityEvidence, error) {
	if ev.EvidenceID == "" || ev.Locator == "" || ev.Basis == "" {
		return ResponsibilityEvidence{}, fmt.Errorf("%w: evidence id, locator and basis are required",
			ErrInvalidRequest)
	}
	switch ev.Kind {
	case EvidenceProductAuthority, EvidenceArchitectureAuthority, EvidenceHumanDecision:
	case EvidenceVerifiedRuntimeObservation:
		if ev.Observation == "" {
			return ResponsibilityEvidence{}, fmt.Errorf("%w: a runtime observation must declare what was observed",
				ErrEvidenceInadmissible)
		}
		if !admissibleObservation(ev.Observation) {
			return ResponsibilityEvidence{}, fmt.Errorf("%w: %s proves a relation or a locator, not responsibility",
				ErrEvidenceInadmissible, ev.Observation)
		}
		for _, bad := range nonAuthorityObservations() {
			if ev.Observation == bad {
				return ResponsibilityEvidence{}, fmt.Errorf("%w: %s", ErrEvidenceInadmissible, bad)
			}
		}
	case EvidenceManagedResourceContract:
		if ev.ManagedResourceID == "" || len(ev.CoveredDimensions) == 0 {
			return ResponsibilityEvidence{}, fmt.Errorf(
				"%w: a managed resource contract must name its resource and the dimensions it covers",
				ErrEvidenceInadmissible)
		}
		for _, d := range ev.CoveredDimensions {
			if !knownDimension(d) {
				return ResponsibilityEvidence{}, fmt.Errorf("%w: %s", ErrUnknownDimension, d)
			}
			// A managed launch contract covers lifecycle/resource/failure by design. It may never silently
			// extend to DATA / AUTHORITY / PACKAGING (packet §10, negative proof 18).
			if d != DimensionLifecycle && d != DimensionResource && d != DimensionFailure {
				return ResponsibilityEvidence{}, fmt.Errorf(
					"%w: a managed resource contract cannot cover %s; that needs its own accepted authority",
					ErrEvidenceInadmissible, d)
			}
		}
	default:
		return ResponsibilityEvidence{}, fmt.Errorf("%w: unknown evidence kind %q", ErrEvidenceInadmissible, ev.Kind)
	}

	if ev.Kind == EvidenceHumanDecision {
		if ev.HumanEvidenceID == "" {
			return ResponsibilityEvidence{}, fmt.Errorf("%w: a Human decision must name its Human evidence",
				ErrInvalidRequest)
		}
	}
	var humanDigest string
	if ev.Kind == EvidenceHumanDecision {
		data, err := os.ReadFile(ev.Locator)
		if err != nil {
			return ResponsibilityEvidence{}, fmt.Errorf("%w: Human evidence %s is not readable: %v",
				ErrEvidenceInadmissible, ev.Locator, err)
		}
		sum := sha256.Sum256(data)
		humanDigest = hex.EncodeToString(sum[:])
	}

	var result ResponsibilityEvidence
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		if ev.Kind == EvidenceManagedResourceContract {
			if _, err := r.currentResource(ctx, tx, ev.ManagedResourceID); err != nil {
				return err
			}
		}
		ev.Superseded = false
		ev.SupersededReason = ""
		ev.ContentDigest = humanDigest
		ev.RecordedAt = time.Now().UTC()
		prov, err := provenance(KindResponsibilityEvidence, map[string]any{
			"evidence_id": ev.EvidenceID, "evidence_kind": string(ev.Kind), "locator": ev.Locator,
			"basis": ev.Basis, "observation": string(ev.Observation),
			"human_evidence_id": ev.HumanEvidenceID, "content_digest": humanDigest,
			"managed_resource_id": ev.ManagedResourceID, "covered_dimensions": dimensionsToStrings(ev.CoveredDimensions)})
		if err != nil {
			return err
		}
		factID := uniqueFactID("resp:evidence:" + ev.EvidenceID)
		if err := tx.ResolveCurrentFact(ctx, KindResponsibilityEvidence, ev.EvidenceID, r.scope, factstore.Fact{
			ID: factID, Type: KindResponsibilityEvidence, Subject: ev.EvidenceID, Scope: r.scope,
			Provenance: prov, Payload: mustJSON(ev), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		if err := r.failAt("evidence.register"); err != nil {
			return err
		}
		ev.FactID = factID
		result = ev
		return nil
	})
	if err != nil {
		return ResponsibilityEvidence{}, err
	}
	return result, nil
}

// CurrentResponsibilityEvidence resolves one evidence projection.
func (r *Registry) CurrentResponsibilityEvidence(ctx context.Context, evidenceID string) (ResponsibilityEvidence, error) {
	return r.currentResponsibilityEvidence(ctx, r.store, evidenceID)
}

func (r *Registry) currentResponsibilityEvidence(ctx context.Context, rd factReader, evidenceID string) (ResponsibilityEvidence, error) {
	fact, err := rd.CurrentFact(ctx, KindResponsibilityEvidence, evidenceID, r.scope)
	if err != nil {
		return ResponsibilityEvidence{}, fmt.Errorf("%w: evidence %s", ErrEvidenceRequired, evidenceID)
	}
	var ev ResponsibilityEvidence
	if err := json.Unmarshal(fact.Payload, &ev); err != nil {
		return ResponsibilityEvidence{}, err
	}
	if ev.EvidenceID == "" || ev.Kind == "" {
		return ResponsibilityEvidence{}, fmt.Errorf("%w: fact %s is not responsibility evidence",
			ErrEvidenceForeign, fact.ID)
	}
	ev.FactID = fact.ID
	return ev, nil
}

// SupersedeResponsibilityEvidence invalidates a basis. A claim resting on superseded evidence can no longer
// be KNOWN (packet §19; negative proof 9).
func (r *Registry) SupersedeResponsibilityEvidence(ctx context.Context, evidenceID, reason string) (ResponsibilityEvidence, error) {
	if evidenceID == "" {
		return ResponsibilityEvidence{}, fmt.Errorf("%w: evidence id is required", ErrInvalidRequest)
	}
	var result ResponsibilityEvidence
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		ev, err := r.currentResponsibilityEvidence(ctx, tx, evidenceID)
		if err != nil {
			return err
		}
		if ev.Superseded {
			return fmt.Errorf("%w: evidence %s", ErrAlreadySuperseded, evidenceID)
		}
		ev.Superseded = true
		ev.SupersededReason = reason
		prov, err := provenance(KindResponsibilityEvidence, map[string]any{
			"evidence_id": ev.EvidenceID, "evidence_kind": string(ev.Kind), "locator": ev.Locator,
			"basis": ev.Basis, "superseded": true, "reason": reason})
		if err != nil {
			return err
		}
		staleFactID := uniqueFactID("resp:evidence:" + evidenceID + ":superseded")
		relations := []factstore.FactRelation{{
			ID: uniqueFactID("resp:rel:evidence-supersedes:" + evidenceID), FromFactID: staleFactID,
			Type: RelationClaimSupersedes, ToFactID: ev.FactID, Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
		if err := tx.ResolveCurrentFact(ctx, KindResponsibilityEvidence, evidenceID, r.scope,
			factstore.Fact{ID: staleFactID, Type: KindResponsibilityEvidence, Subject: evidenceID, Scope: r.scope,
				Provenance: prov, Payload: mustJSON(ev), RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("evidence.supersede"); err != nil {
			return err
		}
		ev.FactID = staleFactID
		result = ev
		return nil
	})
	if err != nil {
		return ResponsibilityEvidence{}, err
	}
	return result, nil
}

// admissibleDimensions reports which dimensions one evidence basis may support.
func admissibleDimensions(ev ResponsibilityEvidence) []Dimension {
	switch ev.Kind {
	case EvidenceProductAuthority, EvidenceArchitectureAuthority, EvidenceHumanDecision:
		return AllDimensions()
	case EvidenceManagedResourceContract:
		return ev.CoveredDimensions
	case EvidenceVerifiedRuntimeObservation:
		// An observation of a launch can support operational responsibility; it can never prove data
		// ownership, authority or packaging (packet §14/§16).
		return []Dimension{DimensionLifecycle, DimensionResource, DimensionFailure}
	default:
		return nil
	}
}

// RegisterAuthorityConstraint records an accepted statement that forbids a party from being responsible
// for one (resource, dimension). This is the mechanical form of cross-artifact consistency: accepted
// product/architecture authority can make a runtime claim invalid instead of silently preferred.
func (r *Registry) RegisterAuthorityConstraint(ctx context.Context, c AuthorityConstraint) (AuthorityConstraint, error) {
	if c.ConstraintID == "" || c.Basis == "" || c.SourceEvidenceID == "" {
		return AuthorityConstraint{}, fmt.Errorf("%w: constraint id, basis and source evidence are required",
			ErrInvalidRequest)
	}
	if !knownDimension(c.Dimension) {
		return AuthorityConstraint{}, fmt.Errorf("%w: %s", ErrUnknownDimension, c.Dimension)
	}
	if !knownParty(c.ForbiddenParty) {
		return AuthorityConstraint{}, fmt.Errorf("%w: %s", ErrUnknownParty, c.ForbiddenParty)
	}
	var result AuthorityConstraint
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		if _, err := r.currentResource(ctx, tx, c.ResourceID); err != nil {
			return err
		}
		evidence, err := r.currentResponsibilityEvidence(ctx, tx, c.SourceEvidenceID)
		if err != nil {
			return err
		}
		if evidence.Superseded {
			return fmt.Errorf("%w: %s", ErrEvidenceStale, c.SourceEvidenceID)
		}
		switch evidence.Kind {
		case EvidenceProductAuthority, EvidenceArchitectureAuthority, EvidenceHumanDecision:
		default:
			return fmt.Errorf("%w: only accepted product/architecture/Human authority can constrain responsibility",
				ErrEvidenceInadmissible)
		}
		c.Superseded = false
		c.RecordedAt = time.Now().UTC()
		prov, err := provenance(KindAuthorityConstraint, map[string]any{"constraint_id": c.ConstraintID,
			"resource_id": c.ResourceID, "dimension": string(c.Dimension),
			"forbidden_party": string(c.ForbiddenParty), "basis": c.Basis,
			"source_evidence_id": c.SourceEvidenceID})
		if err != nil {
			return err
		}
		factID := uniqueFactID("resp:constraint:" + c.ConstraintID)
		res, err := r.currentResource(ctx, tx, c.ResourceID)
		if err != nil {
			return err
		}
		relations := []factstore.FactRelation{
			{
				ID: uniqueFactID("resp:rel:constraint-evidence:" + c.ConstraintID), FromFactID: factID,
				Type: RelationClaimEvidencedBy, ToFactID: evidence.FactID, Provenance: prov,
				RecordedAt: time.Now().UTC(),
			},
			{
				ID: uniqueFactID("resp:rel:constraint-resource:" + c.ConstraintID), FromFactID: res.FactID,
				Type: RelationConstrains, ToFactID: factID, Provenance: prov, RecordedAt: time.Now().UTC(),
			},
		}
		if err := tx.ResolveCurrentFact(ctx, KindAuthorityConstraint, c.ConstraintID, r.scope, factstore.Fact{
			ID: factID, Type: KindAuthorityConstraint, Subject: c.ConstraintID, Scope: r.scope,
			Provenance: prov, Payload: mustJSON(c), RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("constraint.register"); err != nil {
			return err
		}
		c.FactID = factID
		result = c
		return nil
	})
	if err != nil {
		return AuthorityConstraint{}, err
	}
	return result, nil
}

// CurrentAuthorityConstraint resolves one constraint projection.
func (r *Registry) CurrentAuthorityConstraint(ctx context.Context, constraintID string) (AuthorityConstraint, error) {
	fact, err := r.store.CurrentFact(ctx, KindAuthorityConstraint, constraintID, r.scope)
	if err != nil {
		return AuthorityConstraint{}, fmt.Errorf("%w: constraint %s", ErrNotFound, constraintID)
	}
	var c AuthorityConstraint
	if err := json.Unmarshal(fact.Payload, &c); err != nil {
		return AuthorityConstraint{}, err
	}
	c.FactID = fact.ID
	return c, nil
}

// constraintsForResource returns the current constraints of one resource, optionally filtered by
// dimension. Constraints are located through the durable `constrains` edge from the resource fact.
func (r *Registry) constraintsForResource(ctx context.Context, rd factReader, resource Resource,
	dimension Dimension) ([]AuthorityConstraint, error) {
	facts, err := r.walkFactsFromID(ctx, rd, resource.FactID, 3)
	if err != nil {
		return nil, err
	}
	var out []AuthorityConstraint
	seen := map[string]bool{}
	for _, fact := range facts {
		if fact.Type != KindAuthorityConstraint {
			continue
		}
		var c AuthorityConstraint
		if err := json.Unmarshal(fact.Payload, &c); err != nil {
			continue
		}
		current, err := r.currentAuthorityConstraint(ctx, rd, c.ConstraintID)
		if err != nil || current.Superseded || seen[current.ConstraintID] {
			continue
		}
		if dimension != "" && current.Dimension != dimension {
			continue
		}
		seen[current.ConstraintID] = true
		out = append(out, current)
	}
	return out, nil
}

// AllConstraints lists every current constraint of one resource.
func (r *Registry) AllConstraints(ctx context.Context, resourceID string) ([]AuthorityConstraint, error) {
	res, err := r.CurrentResource(ctx, resourceID)
	if err != nil {
		return nil, err
	}
	return r.constraintsForResource(ctx, r.store, res, "")
}

func (r *Registry) currentAuthorityConstraint(ctx context.Context, rd factReader, constraintID string) (AuthorityConstraint, error) {
	fact, err := rd.CurrentFact(ctx, KindAuthorityConstraint, constraintID, r.scope)
	if err != nil {
		return AuthorityConstraint{}, fmt.Errorf("%w: constraint %s", ErrNotFound, constraintID)
	}
	var c AuthorityConstraint
	if err := json.Unmarshal(fact.Payload, &c); err != nil {
		return AuthorityConstraint{}, err
	}
	c.FactID = fact.ID
	return c, nil
}

func dimensionsToStrings(dims []Dimension) []string {
	out := make([]string, 0, len(dims))
	for _, d := range dims {
		out = append(out, string(d))
	}
	return out
}
