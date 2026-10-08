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

// Responsibility Write Validator (packet §9).
//
// A responsibility claim is a first-class fact, and the only source an ownership/responsibility projection
// may use. A caller cannot assert `owner=HyAgent`: every claim must name an admissible, current evidence
// basis, must stay inside the dimensions that basis can support, and must not contradict accepted
// authority. Everything below is deterministic — no model judgement, no last-write-wins, no silent
// overwrite.

// WriteClaimInput is a candidate responsibility claim. Note what is absent: there is no field for
// "derived from relation", no field for an inferred party and no field that lets a caller mark a claim
// verified. Those are exactly the escapes the accepted invariant forbids.
type WriteClaimInput struct {
	ClaimID    string
	ResourceID string
	Dimension  Dimension
	Party      ResponsibleParty
	PartyRef   string
	EvidenceID string
	Basis      string
	AssertedBy string // audit metadata only
}

// WriteResponsibilityClaim validates and records one responsibility claim, together with the attribution
// projection it changes and (when the claim contradicts another current claim or accepted authority) the
// conflict projection that blocks every downstream projection. All of it is one factstore transaction.
func (r *Registry) WriteResponsibilityClaim(ctx context.Context, in WriteClaimInput) (ResponsibilityClaim, error) {
	if in.ClaimID == "" || in.ResourceID == "" || in.EvidenceID == "" || in.Basis == "" {
		return ResponsibilityClaim{}, fmt.Errorf("%w: claim id, resource id, evidence id and basis are required",
			ErrInvalidRequest)
	}
	if !knownDimension(in.Dimension) {
		return ResponsibilityClaim{}, fmt.Errorf("%w: %s", ErrUnknownDimension, in.Dimension)
	}
	if !knownParty(in.Party) {
		return ResponsibilityClaim{}, fmt.Errorf("%w: %q", ErrUnknownParty, in.Party)
	}

	var result ResponsibilityClaim
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		resource, err := r.currentResource(ctx, tx, in.ResourceID)
		if err != nil {
			return err
		}
		// A relation fact is not evidence. This is checked explicitly, both by fact id and by relation
		// identity, so the refusal names the invariant instead of looking like a missing record.
		if fact, err := tx.GetFact(ctx, in.EvidenceID); err == nil && fact.Type == KindRelation {
			return fmt.Errorf("%w: %s is a relation fact (%s), and relationship does not imply responsibility",
				ErrRelationNotEvidence, in.EvidenceID, fact.Type)
		}
		if relation, err := r.currentRelation(ctx, tx, in.EvidenceID); err == nil {
			return fmt.Errorf("%w: %s is a %s relation, and relationship does not imply responsibility",
				ErrRelationNotEvidence, in.EvidenceID, relation.Kind)
		}
		evidence, err := r.currentResponsibilityEvidence(ctx, tx, in.EvidenceID)
		if err != nil {
			return err
		}
		if evidence.Superseded {
			return fmt.Errorf("%w: %s (%s)", ErrEvidenceStale, evidence.EvidenceID, evidence.SupersededReason)
		}
		if err := r.reverifyHumanEvidence(evidence); err != nil {
			return err
		}
		if !containsDimension(admissibleDimensions(evidence), in.Dimension) {
			return fmt.Errorf("%w: %s (%s) cannot support %s", ErrDimensionNotCovered, evidence.EvidenceID,
				evidence.Kind, in.Dimension)
		}

		claim := ResponsibilityClaim{
			ClaimID: in.ClaimID, ResourceID: resource.ResourceID, Dimension: in.Dimension,
			Party: in.Party, PartyRef: in.PartyRef, EvidenceID: evidence.EvidenceID, Basis: in.Basis,
			AssertedBy: in.AssertedBy, Revision: 1, RecordedAt: time.Now().UTC(),
		}

		// Accepted authority may forbid a party outright (cross-artifact consistency).
		constraints, err := r.constraintsForResource(ctx, tx, resource, in.Dimension)
		if err != nil {
			return err
		}
		for _, c := range constraints {
			if c.ForbiddenParty != in.Party {
				continue
			}
			// The claim contradicts accepted authority. It is recorded as disputed (durable, queryable,
			// blocking) instead of being silently accepted or silently dropped: dropping it would hide the
			// contradiction, and accepting it would violate authority. The call reports success because the
			// contested record *is* the state change; the claim is explicitly not accepted.
			claim.Conflicting = true
			claim.ConflictReason = fmt.Sprintf("%s forbids %s for %s/%s", c.Basis, c.ForbiddenParty,
				resource.ResourceID, in.Dimension)
			if err := r.writeClaimAndProjections(ctx, tx, resource, claim, []AuthorityConstraint{c}); err != nil {
				return err
			}
			result = claim
			return nil
		}

		existing, err := r.currentClaimsFor(ctx, tx, resource, in.Dimension)
		if err != nil {
			return err
		}
		var conflicting []ResponsibilityClaim
		for _, other := range existing {
			if other.ClaimID == claim.ClaimID {
				continue
			}
			if other.Party != claim.Party {
				conflicting = append(conflicting, other)
			}
		}
		if len(conflicting) > 0 {
			// Two current claims for the same resource+dimension disagree. The guard never picks one: the
			// conflict is durable and queryable, blocks every projection, and is resolved only by an
			// accepted supersession (RB-I5, packet §18). The call reports success because the contested
			// record is the state change, and the returned claim states that it is not accepted.
			claim.Conflicting = true
			claim.ConflictReason = fmt.Sprintf("conflicting current claim(s) for %s/%s: %s",
				resource.ResourceID, in.Dimension, partiesOf(conflicting))
			if err := r.writeClaimAndProjections(ctx, tx, resource, claim, nil, conflicting...); err != nil {
				return err
			}
			result = claim
			return nil
		}

		// Compatible with the current claims (same party or none): deterministic, no conflict.
		for _, other := range existing {
			if other.Party == claim.Party && other.ClaimID != claim.ClaimID {
				claim.Revision = other.Revision + 1
			}
		}
		if err := r.writeClaimAndProjections(ctx, tx, resource, claim, nil); err != nil {
			return err
		}
		result = claim
		return nil
	})
	if err != nil {
		return ResponsibilityClaim{}, err
	}
	return result, nil
}

// writeClaimAndProjections persists the claim, the (optional) authority constraints it contradicts, the
// conflict projection when it disagrees with other current claims, and the re-derived attribution — all in
// the caller's transaction.
func (r *Registry) writeClaimAndProjections(ctx context.Context, tx *factstore.Tx, resource Resource,
	claim ResponsibilityClaim, constraints []AuthorityConstraint, conflicting ...ResponsibilityClaim) error {
	prov, err := provenance(KindResponsibilityClaim, map[string]any{
		"claim_id": claim.ClaimID, "resource_id": claim.ResourceID, "dimension": string(claim.Dimension),
		"party": string(claim.Party), "evidence_id": claim.EvidenceID, "basis": claim.Basis,
		"asserted_by": claim.AssertedBy, "conflicting": claim.Conflicting})
	if err != nil {
		return err
	}
	evidence, err := r.currentResponsibilityEvidence(ctx, tx, claim.EvidenceID)
	if err != nil {
		return err
	}
	factID := uniqueFactID("resp:claim:" + claim.ClaimID)
	relations := []factstore.FactRelation{
		{
			ID: uniqueFactID("resp:rel:claim-resource:" + claim.ClaimID), FromFactID: factID,
			Type: RelationClaimAboutResource, ToFactID: resource.FactID, Provenance: prov,
			RecordedAt: time.Now().UTC(),
		},
		{
			ID: uniqueFactID("resp:rel:claim-evidence:" + claim.ClaimID), FromFactID: factID,
			Type: RelationClaimEvidencedBy, ToFactID: evidence.FactID, Provenance: prov,
			RecordedAt: time.Now().UTC(),
		},
	}
	previous, err := r.currentClaimsFor(ctx, tx, resource, claim.Dimension)
	if err != nil {
		return err
	}
	if err := tx.ResolveCurrentFact(ctx, KindResponsibilityClaim, claim.ClaimID, r.scope, factstore.Fact{
		ID: factID, Type: KindResponsibilityClaim, Subject: claim.ClaimID, Scope: r.scope,
		Provenance: prov, Payload: mustJSON(claim), RecordedAt: time.Now().UTC()}, relations); err != nil {
		return err
	}
	// reverse edge (resource -> claim) so the claims of a resource are reachable by walking from the
	// resource fact; relations are the durable edges the attribution query traverses
	if err := tx.AddFactRelation(ctx, factstore.FactRelation{
		ID: uniqueFactID("resp:rel:resource-claims:" + claim.ClaimID), FromFactID: resource.FactID,
		Type: RelationClaimAboutResource, ToFactID: factID, Provenance: prov,
		RecordedAt: time.Now().UTC()}); err != nil {
		return err
	}
	// supersede this party's previous claim for the same dimension (history is preserved). This runs
	// after the new claim fact exists so the supersession edge satisfies the relation foreign key.
	for _, other := range previous {
		if other.Party != claim.Party || other.ClaimID == claim.ClaimID || other.Superseded {
			continue
		}
		superseded := other
		superseded.Superseded = true
		superseded.SupersededBy = claim.ClaimID
		supersededProv, err := provenance(KindResponsibilityClaim, map[string]any{
			"claim_id": superseded.ClaimID, "resource_id": superseded.ResourceID,
			"dimension": string(superseded.Dimension), "party": string(superseded.Party),
			"evidence_id": superseded.EvidenceID, "basis": superseded.Basis, "superseded_by": claim.ClaimID})
		if err != nil {
			return err
		}
		supersededFactID := uniqueFactID("resp:claim:" + superseded.ClaimID + ":superseded")
		if err := tx.ResolveCurrentFact(ctx, KindResponsibilityClaim, superseded.ClaimID, r.scope, factstore.Fact{
			ID: supersededFactID, Type: KindResponsibilityClaim, Subject: superseded.ClaimID, Scope: r.scope,
			Provenance: supersededProv, Payload: mustJSON(superseded), RecordedAt: time.Now().UTC()},
			[]factstore.FactRelation{{
				ID: uniqueFactID("resp:rel:claim-supersedes:" + superseded.ClaimID), FromFactID: factID,
				Type: RelationClaimSupersedes, ToFactID: supersededFactID, Provenance: prov,
				RecordedAt: time.Now().UTC(),
			}}); err != nil {
			return err
		}
	}
	if err := r.failAt("responsibility.claim"); err != nil {
		return err
	}

	// conflict projection: durable, queryable and part of the same transaction
	if claim.Conflicting {
		conflict := Conflict{
			ConflictID: conflictID(resource.ResourceID, claim.Dimension),
			ResourceID: resource.ResourceID, Dimension: claim.Dimension,
			ClaimIDs: append(claimIDsOf(conflicting), claim.ClaimID),
			Parties:  append(partyListOf(conflicting), string(claim.Party)),
			Reason:   claim.ConflictReason, RecordedAt: time.Now().UTC(),
		}
		for _, c := range constraints {
			conflict.Reason += fmt.Sprintf(" [constraint %s: %s]", c.ConstraintID, c.Basis)
		}
		conflictProv, err := provenance(KindConflict, map[string]any{
			"conflict_id": conflict.ConflictID, "resource_id": conflict.ResourceID,
			"dimension": string(conflict.Dimension), "claims": conflict.ClaimIDs, "parties": conflict.Parties,
			"reason": conflict.Reason})
		if err != nil {
			return err
		}
		conflictFactID := uniqueFactID("resp:conflict:" + conflict.ConflictID)
		// one current conflict per (resource, dimension): the subject key carries the dimension, so a
		// conflict in one dimension can never displace the current conflict of another
		subject := conflictSubject(resource.ResourceID, claim.Dimension)
		if err := tx.ResolveCurrentFact(ctx, KindConflict, subject, r.scope, factstore.Fact{
			ID: conflictFactID, Type: KindConflict, Subject: subject, Scope: r.scope,
			Provenance: conflictProv, Payload: mustJSON(conflict), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		if err := r.failAt("conflict.project"); err != nil {
			return err
		}
	}

	// attribution projection: current Attribution moves with the claim in the same transaction
	if err := r.projectAttribution(ctx, tx, resource); err != nil {
		return err
	}
	return r.failAt("attribution.project")
}

// reverifyHumanEvidence re-checks that a Human decision basis is still the artifact it was registered
// from, so a re-issued statement cannot keep supporting responsibility.
func (r *Registry) reverifyHumanEvidence(evidence ResponsibilityEvidence) error {
	if evidence.Kind != EvidenceHumanDecision {
		return nil
	}
	if evidence.ContentDigest == "" {
		return fmt.Errorf("%w: %s has no recorded Human content digest", ErrEvidenceInadmissible, evidence.EvidenceID)
	}
	data, err := os.ReadFile(evidence.Locator)
	if err != nil {
		return fmt.Errorf("%w: Human evidence %s is not readable any more: %v", ErrEvidenceStale,
			evidence.Locator, err)
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != evidence.ContentDigest {
		return fmt.Errorf("%w: Human evidence %s changed after registration", ErrEvidenceStale, evidence.Locator)
	}
	return nil
}

// Accepted reports whether a claim is an accepted responsibility fact: a contested claim (a conflict or
// a claim that contradicts accepted authority) and a superseded claim are never accepted.
func (c ResponsibilityClaim) Accepted() bool { return !c.Conflicting && !c.Superseded }

// CurrentClaim resolves the current projection of one claim identity.
func (r *Registry) CurrentClaim(ctx context.Context, claimID string) (ResponsibilityClaim, error) {
	return r.currentClaim(ctx, r.store, claimID)
}

func (r *Registry) currentClaim(ctx context.Context, rd factReader, claimID string) (ResponsibilityClaim, error) {
	fact, err := rd.CurrentFact(ctx, KindResponsibilityClaim, claimID, r.scope)
	if err != nil {
		return ResponsibilityClaim{}, fmt.Errorf("%w: claim %s", ErrNotFound, claimID)
	}
	var claim ResponsibilityClaim
	if err := json.Unmarshal(fact.Payload, &claim); err != nil {
		return ResponsibilityClaim{}, err
	}
	if claim.ClaimID == "" {
		return ResponsibilityClaim{}, fmt.Errorf("%w: fact %s is not a responsibility claim", ErrInvalidRequest, fact.ID)
	}
	claim.FactID = fact.ID
	return claim, nil
}

// currentClaimsFor lists the current, non-superseded claims of one (resource, dimension), located through
// the durable claim→resource edges.
func (r *Registry) currentClaimsFor(ctx context.Context, rd factReader, resource Resource,
	dimension Dimension) ([]ResponsibilityClaim, error) {
	facts, err := r.walkFactsFromID(ctx, rd, resource.FactID, 3)
	if err != nil {
		return nil, err
	}
	var out []ResponsibilityClaim
	seen := map[string]bool{}
	for _, fact := range facts {
		if fact.Type != KindResponsibilityClaim {
			continue
		}
		var candidate ResponsibilityClaim
		if err := json.Unmarshal(fact.Payload, &candidate); err != nil || candidate.ClaimID == "" {
			continue
		}
		current, err := r.currentClaim(ctx, rd, candidate.ClaimID)
		if err != nil || seen[current.ClaimID] || current.Superseded {
			continue
		}
		if dimension != "" && current.Dimension != dimension {
			continue
		}
		seen[current.ClaimID] = true
		out = append(out, current)
	}
	return out, nil
}

// CurrentClaims lists every current claim of one resource, across dimensions.
func (r *Registry) CurrentClaims(ctx context.Context, resourceID string) ([]ResponsibilityClaim, error) {
	res, err := r.CurrentResource(ctx, resourceID)
	if err != nil {
		return nil, err
	}
	return r.currentClaimsFor(ctx, r.store, res, "")
}

// SupersedeResponsibilityClaim invalidates one claim. History stays readable, the current projection
// moves, and the replacement claim (if any) must carry its own evidence — a new claim never inherits the
// old authority (packet §19).
func (r *Registry) SupersedeResponsibilityClaim(ctx context.Context, claimID, reason string) (ResponsibilityClaim, error) {
	if claimID == "" {
		return ResponsibilityClaim{}, fmt.Errorf("%w: claim id is required", ErrInvalidRequest)
	}
	var result ResponsibilityClaim
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		claim, err := r.currentClaim(ctx, tx, claimID)
		if err != nil {
			return err
		}
		if claim.Superseded {
			return fmt.Errorf("%w: claim %s", ErrAlreadySuperseded, claimID)
		}
		resource, err := r.currentResource(ctx, tx, claim.ResourceID)
		if err != nil {
			return err
		}
		claim.Superseded = true
		claim.SupersededBy = ""
		prov, err := provenance(KindResponsibilityClaim, map[string]any{"claim_id": claim.ClaimID,
			"resource_id": claim.ResourceID, "dimension": string(claim.Dimension), "party": string(claim.Party),
			"evidence_id": claim.EvidenceID, "basis": claim.Basis, "superseded": true, "reason": reason})
		if err != nil {
			return err
		}
		staleFactID := uniqueFactID("resp:claim:" + claimID + ":superseded")
		if err := tx.ResolveCurrentFact(ctx, KindResponsibilityClaim, claimID, r.scope, factstore.Fact{
			ID: staleFactID, Type: KindResponsibilityClaim, Subject: claimID, Scope: r.scope,
			Provenance: prov, Payload: mustJSON(claim), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		if err := r.failAt("claim.supersede"); err != nil {
			return err
		}
		if err := r.reconcileConflict(ctx, tx, resource, claim.Dimension, reason); err != nil {
			return err
		}
		claim.FactID = staleFactID
		result = claim
		return nil
	})
	if err != nil {
		return ResponsibilityClaim{}, err
	}
	return result, nil
}

// reconcileConflict re-derives the conflict state of one (resource, dimension) and moves the attribution.
func (r *Registry) reconcileConflict(ctx context.Context, tx *factstore.Tx, resource Resource,
	dimension Dimension, reason string) error {
	claims, err := r.currentClaimsFor(ctx, tx, resource, dimension)
	if err != nil {
		return err
	}
	parties := map[string]bool{}
	for _, claim := range claims {
		parties[string(claim.Party)] = true
	}
	// only this dimension's conflict is read and written; the subject key encodes the dimension
	conflictFact, conflictErr := tx.CurrentFact(ctx, KindConflict, conflictSubject(resource.ResourceID, dimension), r.scope)
	if conflictErr == nil {
		var conflict Conflict
		if err := json.Unmarshal(conflictFact.Payload, &conflict); err != nil {
			return err
		}
		if conflict.Dimension == dimension {
			if len(parties) <= 1 {
				// resolved by supersession, and only then may the projection move on
				conflict.Resolved = true
				conflict.Resolution = reason
				prov, err := provenance(KindConflict, map[string]any{"conflict_id": conflict.ConflictID,
					"resource_id": conflict.ResourceID, "dimension": string(conflict.Dimension),
					"resolved": true, "resolution": reason})
				if err != nil {
					return err
				}
				if err := tx.ResolveCurrentFact(ctx, KindConflict, conflictSubject(resource.ResourceID, dimension),
					r.scope, factstore.Fact{
						ID: uniqueFactID("resp:conflict:" + conflict.ConflictID + ":resolved"), Type: KindConflict,
						Subject: conflictSubject(resource.ResourceID, dimension), Scope: r.scope,
						Provenance: prov, Payload: mustJSON(conflict),
						RecordedAt: time.Now().UTC()}, nil); err != nil {
					return err
				}
				// the surviving claims are no longer disputed: the conflict marker is cleared as part of
				// the same accepted supersession, so the projection can move off CONFLICT
				for _, claim := range claims {
					if !claim.Conflicting {
						continue
					}
					claim.Conflicting = false
					claim.ConflictReason = "resolved by accepted supersession: " + reason
					claimProv, err := provenance(KindResponsibilityClaim, map[string]any{
						"claim_id": claim.ClaimID, "resource_id": claim.ResourceID,
						"dimension": string(claim.Dimension), "party": string(claim.Party),
						"evidence_id": claim.EvidenceID, "basis": claim.Basis, "conflict_resolved": true})
					if err != nil {
						return err
					}
					if err := tx.ResolveCurrentFact(ctx, KindResponsibilityClaim, claim.ClaimID, r.scope,
						factstore.Fact{ID: uniqueFactID("resp:claim:" + claim.ClaimID + ":resolved"),
							Type: KindResponsibilityClaim, Subject: claim.ClaimID, Scope: r.scope,
							Provenance: claimProv, Payload: mustJSON(claim),
							RecordedAt: time.Now().UTC()}, nil); err != nil {
						return err
					}
				}
			}
		}
	}
	return r.projectAttribution(ctx, tx, resource)
}

// conflictSubject is the current-projection subject key of one (resource, dimension) conflict. It is
// deterministic, collision-free (the resource id may not contain "::", see RegisterResource) and carries
// no display text, so restart resolves the same subject.
func conflictSubject(resourceID string, dimension Dimension) string {
	return resourceID + "::" + string(dimension)
}

// conflictID is the stable identity of one (resource, dimension) conflict; it matches the current
// projection subject, so ids and projections cannot drift apart.
func conflictID(resourceID string, dimension Dimension) string {
	return conflictSubject(resourceID, dimension)
}

func claimIDsOf(claims []ResponsibilityClaim) []string {
	out := make([]string, 0, len(claims))
	for _, c := range claims {
		out = append(out, c.ClaimID)
	}
	return out
}

func partyListOf(claims []ResponsibilityClaim) []string {
	seen := map[string]bool{}
	var out []string
	for _, c := range claims {
		if seen[string(c.Party)] {
			continue
		}
		seen[string(c.Party)] = true
		out = append(out, string(c.Party))
	}
	return out
}

func partiesOf(claims []ResponsibilityClaim) string {
	return fmt.Sprint(partyListOf(claims))
}
