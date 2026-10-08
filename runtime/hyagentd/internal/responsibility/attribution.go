package responsibility

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Resource Attribution, Explain and the Projection Guard.
//
// Attribution is derived from responsibility facts only (RB-I4). UNKNOWN stays UNKNOWN and CONFLICT stays
// CONFLICT: nothing here fills a blank with the most likely answer, and nothing lets a projection proceed
// on an unresolved state.

// deriveAttribution computes the attribution of one resource from durable facts.
func (r *Registry) deriveAttribution(ctx context.Context, rd factReader, resource Resource) (Attribution, error) {
	attribution := Attribution{Resource: resource}
	relations, err := r.relationsForResource(ctx, rd, resource)
	if err != nil {
		return Attribution{}, err
	}
	attribution.Relations = relations
	for _, dimension := range AllDimensions() {
		// each dimension is derived independently: its own claims, its own conflict projection, its own
		// basis validity. A conflict in one dimension never collides with, or masks, another.
		conflict, err := r.unresolvedConflict(ctx, rd, resource.ResourceID, dimension)
		if err != nil {
			return Attribution{}, err
		}
		claims, err := r.currentClaimsFor(ctx, rd, resource, dimension)
		if err != nil {
			return Attribution{}, err
		}
		entry := DimensionAttribution{Dimension: dimension, State: StateUnknown}
		var contested []ResponsibilityClaim
		var withdrawn []ResponsibilityClaim
		var accepted []ResponsibilityClaim
		for _, claim := range claims {
			switch {
			case !claim.Accepted():
				contested = append(contested, claim)
			case !r.claimBasisValid(ctx, rd, claim):
				// the basis was withdrawn or changed: a stale basis must not keep producing KNOWN
				// (packet §23.9)
				withdrawn = append(withdrawn, claim)
			default:
				accepted = append(accepted, claim)
			}
		}
		switch {
		case conflict != nil:
			entry.State = StateConflict
			entry.ConflictIDs = []string{conflict.ConflictID}
			entry.Reasons = append(entry.Reasons, conflict.Reason)
		case len(contested) > 0:
			entry.State = StateConflict
			entry.ConflictIDs = []string{conflictID(resource.ResourceID, dimension)}
			entry.Reasons = append(entry.Reasons, contested[0].ConflictReason)
		case len(accepted) == 0:
			if len(withdrawn) > 0 {
				entry.Reasons = append(entry.Reasons, fmt.Sprintf(
					"UNKNOWN: claim %s rests on evidence %s, which is no longer a valid current basis",
					withdrawn[0].ClaimID, withdrawn[0].EvidenceID))
			} else {
				entry.Reasons = append(entry.Reasons,
					"UNKNOWN because no accepted responsibility evidence exists for this dimension")
			}
		default:
			party := accepted[0].Party
			consistent := true
			for _, claim := range accepted[1:] {
				if claim.Party != party {
					consistent = false
				}
			}
			if !consistent {
				entry.State = StateConflict
				entry.Reasons = append(entry.Reasons,
					"multiple current claims disagree and no accepted supersession resolved them")
				break
			}
			entry.State = StateKnown
			entry.Party = party
			entry.PartyRef = accepted[0].PartyRef
			entry.ClaimID = accepted[0].ClaimID
			entry.EvidenceID = accepted[0].EvidenceID
			entry.Basis = accepted[0].Basis
			if len(accepted) > 1 {
				entry.Reasons = append(entry.Reasons,
					fmt.Sprintf("%d compatible current claims agree on %s", len(accepted), party))
			}
		}
		attribution.Dimensions = append(attribution.Dimensions, entry)
	}
	attribution.Classification, attribution.ClassificationBasis = classify(attribution)
	return attribution, nil
}

// claimBasisValid re-checks a claim's basis at read time: the evidence must still be current, must still
// cover the dimension, and a Human basis must still be the artifact it was registered from. Attribution is
// derived on read, so a withdrawn basis flips the projection immediately and no stale cached projection
// survives (packet §23.9).
func (r *Registry) claimBasisValid(ctx context.Context, rd factReader, claim ResponsibilityClaim) bool {
	evidence, err := r.currentResponsibilityEvidence(ctx, rd, claim.EvidenceID)
	if err != nil || evidence.Superseded {
		return false
	}
	if !containsDimension(admissibleDimensions(evidence), claim.Dimension) {
		return false
	}
	return r.reverifyHumanEvidence(evidence) == nil
}

// classify derives the accepted five-way Managed Resource classification (Detailed Design V2 §13) from
// the lifecycle responsibility. It is never asserted by a caller, and it is UNCLASSIFIED whenever the
// lifecycle responsibility is not KNOWN (no deployment-location shortcut).
func classify(attribution Attribution) (ManagementClassification, []string) {
	for _, entry := range attribution.Dimensions {
		if entry.Dimension != DimensionLifecycle {
			continue
		}
		if entry.State != StateKnown {
			return ClassUnclassified, []string{fmt.Sprintf(
				"LIFECYCLE is %s, so the management classification stays UNCLASSIFIED (deployment location does not decide it)",
				entry.State)}
		}
		switch entry.Party {
		case PartyHyAgent:
			if attribution.Resource.External {
				return ClassHyAgentManagedExternal, []string{"LIFECYCLE=HYAGENT for an external resource: " + entry.Basis}
			}
			return ClassHyAgentOwned, []string{"LIFECYCLE=HYAGENT for an owned resource: " + entry.Basis}
		case PartyUser:
			return ClassUserManagedExternal, []string{"LIFECYCLE=USER: " + entry.Basis}
		case PartyProvider:
			return ClassProviderManagedRemote, []string{"LIFECYCLE=PROVIDER: " + entry.Basis}
		case PartyExecutionTarget:
			return ClassExecutionTargetOwned, []string{"LIFECYCLE=EXECUTION_TARGET: " + entry.Basis}
		default:
			return ClassUnclassified, []string{fmt.Sprintf(
				"LIFECYCLE=%s is not one of the accepted management classifications: %s", entry.Party, entry.Basis)}
		}
	}
	return ClassUnclassified, []string{"no lifecycle responsibility recorded"}
}

// projectAttribution persists the current attribution projection inside the caller's transaction, so a
// claim and the attribution it changes become visible together.
func (r *Registry) projectAttribution(ctx context.Context, tx *factstore.Tx, resource Resource) error {
	attribution, err := r.deriveAttribution(ctx, tx, resource)
	if err != nil {
		return err
	}
	prov, err := provenance(KindAttribution, map[string]any{"resource_id": resource.ResourceID,
		"classification": string(attribution.Classification), "dimensions": dimensionSummary(attribution)})
	if err != nil {
		return err
	}
	return tx.ResolveCurrentFact(ctx, KindAttribution, resource.ResourceID, r.scope, factstore.Fact{
		ID: uniqueFactID("resp:attribution:" + resource.ResourceID), Type: KindAttribution,
		Subject: resource.ResourceID, Scope: r.scope, Provenance: prov, Payload: mustJSON(attribution),
		RecordedAt: time.Now().UTC()}, nil)
}

// QueryResource returns the full attribution of one resource: identity, relations and every dimension.
func (r *Registry) QueryResource(ctx context.Context, resourceID string) (Attribution, error) {
	resource, err := r.CurrentResource(ctx, resourceID)
	if err != nil {
		return Attribution{}, err
	}
	return r.deriveAttribution(ctx, r.store, resource)
}

// WhoIsResponsible answers one (resource, dimension) question, with the party, the basis and currentness.
func (r *Registry) WhoIsResponsible(ctx context.Context, resourceID string, dimension Dimension) (DimensionAttribution, error) {
	if !knownDimension(dimension) {
		return DimensionAttribution{}, fmt.Errorf("%w: %s", ErrUnknownDimension, dimension)
	}
	attribution, err := r.QueryResource(ctx, resourceID)
	if err != nil {
		return DimensionAttribution{}, err
	}
	for _, entry := range attribution.Dimensions {
		if entry.Dimension == dimension {
			return entry, nil
		}
	}
	return DimensionAttribution{Dimension: dimension, State: StateUnknown,
		Reasons: []string{"UNKNOWN because no accepted responsibility evidence exists"}}, nil
}

// ExplainResponsibility answers "why is this party responsible?" with the full chain
// Resource → Responsibility Fact → Evidence/Authority → provenance. When the state is UNKNOWN it says so
// explicitly instead of guessing.
func (r *Registry) ExplainResponsibility(ctx context.Context, resourceID string, dimension Dimension) (Explanation, error) {
	if !knownDimension(dimension) {
		return Explanation{}, fmt.Errorf("%w: %s", ErrUnknownDimension, dimension)
	}
	resource, err := r.CurrentResource(ctx, resourceID)
	if err != nil {
		return Explanation{}, err
	}
	entry, err := r.WhoIsResponsible(ctx, resourceID, dimension)
	if err != nil {
		return Explanation{}, err
	}
	explanation := Explanation{ResourceID: resourceID, Dimension: dimension, State: entry.State,
		Party: entry.Party}
	explanation.Reasons = append(explanation.Reasons, fmt.Sprintf("resource %s (kind %s, locator %q)",
		resource.ResourceID, resource.Kind, resource.Locator))
	// the attribution's own reasons carry the precise explanation (which basis was withdrawn, which
	// conflict is unresolved), so they are reported verbatim instead of a generic sentence
	explanation.Reasons = append(explanation.Reasons, entry.Reasons...)
	for _, rel := range attributionOfRelations(ctx, r, resource) {
		explanation.Reasons = append(explanation.Reasons, fmt.Sprintf(
			"relation %s: %s %s -> %s (a relationship never implies responsibility)",
			rel.RelationID, rel.From, rel.Kind, rel.ResourceID))
	}
	constraints, err := r.constraintsForResource(ctx, r.store, resource, dimension)
	if err != nil {
		return Explanation{}, err
	}
	explanation.Constraints = constraints
	for _, c := range constraints {
		explanation.Reasons = append(explanation.Reasons,
			fmt.Sprintf("accepted authority constraint %s forbids %s for this dimension (%s)",
				c.ConstraintID, c.ForbiddenParty, c.Basis))
	}
	// only this dimension's conflict is relevant to this explanation; a conflict in another dimension
	// neither appears here nor turns this dimension into CONFLICT
	conflict, err := r.unresolvedConflict(ctx, r.store, resourceID, dimension)
	if err != nil {
		return Explanation{}, err
	}
	if conflict != nil {
		explanation.Conflicts = []Conflict{*conflict}
	}
	switch entry.State {
	case StateKnown:
		claim, err := r.CurrentClaim(ctx, entry.ClaimID)
		if err != nil {
			return Explanation{}, err
		}
		evidence, err := r.CurrentResponsibilityEvidence(ctx, entry.EvidenceID)
		if err != nil {
			return Explanation{}, err
		}
		explanation.Claim = &claim
		explanation.Evidence = &evidence
		explanation.Reasons = append(explanation.Reasons, fmt.Sprintf(
			"claim %s: %s is responsible for %s/%s", claim.ClaimID, claim.Party, claim.ResourceID, claim.Dimension))
		explanation.Reasons = append(explanation.Reasons, fmt.Sprintf(
			"evidence %s (%s, basis %q, locator %s)", evidence.EvidenceID, evidence.Kind, evidence.Basis,
			evidence.Locator))
	case StateConflict:
		for _, c := range explanation.Conflicts {
			explanation.Reasons = append(explanation.Reasons,
				fmt.Sprintf("conflict %s is unresolved: %s", c.ConflictID, c.Reason))
		}
		explanation.Reasons = append(explanation.Reasons,
			"CONFLICT blocks projection until an accepted supersession resolves it")
	default:
		if len(entry.Reasons) == 0 {
			explanation.Reasons = append(explanation.Reasons,
				"UNKNOWN because no accepted responsibility evidence exists for this dimension")
		}
	}
	return explanation, nil
}

// GuardProjection is the Projection Guard (RB-I4, packet §13). An upper-layer projection may only proceed
// when the responsibility it assumes is KNOWN and held by the party the projection requires. UNKNOWN and
// CONFLICT are returned as themselves.
func (r *Registry) GuardProjection(ctx context.Context, projection ProjectionName, resourceID string) (ProjectionDecision, error) {
	required, dimension, err := projectionRequirement(projection)
	if err != nil {
		return ProjectionDecision{}, err
	}
	entry, err := r.WhoIsResponsible(ctx, resourceID, dimension)
	if err != nil {
		return ProjectionDecision{}, err
	}
	decision := ProjectionDecision{Projection: projection, ResourceID: resourceID, Dimension: dimension,
		State: entry.State, Party: entry.Party, Required: required, EvidenceID: entry.EvidenceID}
	decision.Reasons = append(decision.Reasons, entry.Reasons...)
	switch entry.State {
	case StateKnown:
		if required != "" && entry.Party != required {
			decision.Reasons = append(decision.Reasons, fmt.Sprintf(
				"%s is KNOWN to belong to %s, but this projection requires %s", dimension, entry.Party, required))
			return decision, fmt.Errorf("%w: %s projection requires %s", ErrProjectionRefused, projection, required)
		}
		decision.Allowed = true
		decision.Reasons = append(decision.Reasons, fmt.Sprintf(
			"allowed: %s is KNOWN to %s (claim %s)", dimension, entry.Party, entry.ClaimID))
		return decision, nil
	case StateConflict:
		decision.Reasons = append(decision.Reasons,
			"refused: the responsibility is in CONFLICT and must not be projected as if it were settled")
		return decision, fmt.Errorf("%w: %s is CONFLICT", ErrProjectionRefused, dimension)
	default:
		decision.Reasons = append(decision.Reasons,
			"refused: the responsibility is UNKNOWN and must be shown as UNKNOWN, not assumed")
		return decision, fmt.Errorf("%w: %s is UNKNOWN", ErrProjectionRefused, dimension)
	}
}

// projectionRequirement maps an upper-layer projection to the responsibility it must have evidence for
// (RB-I4: installer needs Packaging ownership, resource budget needs Resource ownership, and so on).
func projectionRequirement(projection ProjectionName) (ResponsibleParty, Dimension, error) {
	switch projection {
	case ProjectionInstaller:
		return PartyHyAgent, DimensionPackaging, nil
	case ProjectionResourceBudget:
		return PartyHyAgent, DimensionResource, nil
	case ProjectionProcessTree:
		return PartyHyAgent, DimensionLifecycle, nil
	case ProjectionFailureAttrib:
		return "", DimensionFailure, nil
	case ProjectionSecurityBound:
		return "", DimensionData, nil
	default:
		return "", "", fmt.Errorf("%w: unknown projection %q", ErrInvalidRequest, projection)
	}
}

// unresolvedConflict returns the current unresolved conflict of one (resource, dimension), if any. The
// projection subject carries the dimension, so this reads exactly one dimension and cannot observe another
// dimension's conflict.
func (r *Registry) unresolvedConflict(ctx context.Context, rd factReader, resourceID string,
	dimension Dimension) (*Conflict, error) {
	fact, err := rd.CurrentFact(ctx, KindConflict, conflictSubject(resourceID, dimension), r.scope)
	if err != nil {
		return nil, nil
	}
	var conflict Conflict
	if err := json.Unmarshal(fact.Payload, &conflict); err != nil {
		return nil, err
	}
	if conflict.Resolved || conflict.Dimension != dimension {
		return nil, nil
	}
	return &conflict, nil
}

// CurrentConflict exposes the conflict projection of exactly one (resource, dimension). There is
// deliberately no resource-level accessor: "the conflict of a resource" does not exist, because the
// dimensions are orthogonal and may be conflicted independently (packet #124 §3/§13).
func (r *Registry) CurrentConflict(ctx context.Context, resourceID string, dimension Dimension) (*Conflict, error) {
	if !knownDimension(dimension) {
		return nil, fmt.Errorf("%w: %s", ErrUnknownDimension, dimension)
	}
	return r.unresolvedConflict(ctx, r.store, resourceID, dimension)
}

// CurrentConflicts returns the conflict projection of every dimension that currently has one, keyed by
// dimension. Unresolved conflicts are reported as they are; resolved or absent ones are omitted.
func (r *Registry) CurrentConflicts(ctx context.Context, resourceID string) (map[Dimension]Conflict, error) {
	if _, err := r.CurrentResource(ctx, resourceID); err != nil {
		return nil, err
	}
	out := map[Dimension]Conflict{}
	for _, dimension := range AllDimensions() {
		conflict, err := r.unresolvedConflict(ctx, r.store, resourceID, dimension)
		if err != nil {
			return nil, err
		}
		if conflict != nil {
			out[dimension] = *conflict
		}
	}
	return out, nil
}

func attributionOfRelations(ctx context.Context, r *Registry, resource Resource) []Relation {
	relations, err := r.relationsForResource(ctx, r.store, resource)
	if err != nil {
		return nil
	}
	return relations
}

func dimensionSummary(attribution Attribution) []string {
	out := make([]string, 0, len(attribution.Dimensions))
	for _, entry := range attribution.Dimensions {
		detail := string(entry.State)
		if entry.State == StateKnown {
			detail += ":" + string(entry.Party)
		}
		out = append(out, string(entry.Dimension)+"="+detail)
	}
	return out
}
