package realization

import (
	"context"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Query API (packet §11). The chain is rebuilt from durable facts and relations, never from in-process
// state, so it survives a restart. Every answer explains itself: the query returns the requirement, the
// mechanism, the evidence requirements, the produced evidence, the validations, the acceptances and the
// relations between them, plus per-link reasons — never a bare boolean.

// walkFactsFromID follows durable relations breadth-first from one fact, cycle-safe and depth-bounded.
//
// includeSupersedes selects whether supersession edges are followed. The forward realization chain of a
// requirement revision must NOT follow them: a newer revision supersedes an older one, and walking that
// edge would silently pull the older revision's realizations into the new revision's chain, which is
// exactly the inheritance the contract forbids. Invalidation walks do follow them, because reaching the
// predecessor is how a re-written fact's earlier relations are discovered.
func (r *Registry) walkFactsFromID(ctx context.Context, rd factReader, startFactID string, maxDepth int,
	includeSupersedes bool) ([]factstore.Fact, error) {
	if startFactID == "" {
		return nil, nil
	}
	visited := map[string]bool{startFactID: true}
	frontier := []string{startFactID}
	var out []factstore.Fact
	for depth := 0; depth < maxDepth && len(frontier) > 0; depth++ {
		var next []string
		for _, id := range frontier {
			relations, err := rd.RelationsFrom(ctx, id)
			if err != nil {
				return nil, err
			}
			for _, rel := range relations {
				if rel.Type == RelationSupersedes && !includeSupersedes {
					continue
				}
				if visited[rel.ToFactID] {
					continue
				}
				visited[rel.ToFactID] = true
				fact, err := rd.GetFact(ctx, rel.ToFactID)
				if err != nil {
					continue
				}
				out = append(out, fact)
				next = append(next, rel.ToFactID)
			}
		}
		frontier = next
	}
	return out, nil
}

// walkFromObject resolves the current projection of one object and walks from it. When the object was
// re-written (supersession), the walk still reaches the earlier fact because the newer fact is linked to
// its predecessor.
func (r *Registry) walkFromObject(ctx context.Context, rd factReader, kind, objectID string, maxDepth int) ([]factstore.Fact, error) {
	fact, err := rd.CurrentFact(ctx, kind, objectID, r.scope)
	if err != nil {
		return nil, fmt.Errorf("%w: %s %s", ErrNotFound, kind, objectID)
	}
	extra, err := r.walkFactsFromID(ctx, rd, fact.ID, maxDepth, true)
	if err != nil {
		return nil, err
	}
	return append([]factstore.Fact{fact}, extra...), nil
}

// Chain rebuilds the full realization chain of one requirement revision (0 means current).
func (r *Registry) Chain(ctx context.Context, requirementID string, revision int64) (Chain, error) {
	rev, err := r.RequirementAt(ctx, requirementID, revision)
	if err != nil {
		return Chain{}, err
	}
	// the forward chain never follows supersession: nothing is inherited across revisions
	facts, err := r.walkFactsFromID(ctx, r.store, rev.FactID, 6, false)
	if err != nil {
		return Chain{}, err
	}
	chain := Chain{Requirement: rev}
	relations, err := r.relationEdges(ctx, rev.FactID, facts)
	if err != nil {
		return Chain{}, err
	}
	chain.Relations = relations

	seen := map[string]bool{}
	for _, fact := range facts {
		switch fact.Type {
		case KindMechanism:
			m, err := decodeMechanismFact(fact)
			if err != nil || seen["m:"+m.MechanismID] {
				continue
			}
			seen["m:"+m.MechanismID] = true
			if current, err := r.currentMechanism(ctx, r.store, m.MechanismID); err == nil {
				m = current
			}
			chain.Mechanisms = append(chain.Mechanisms, m)
		case KindEvidenceRequirement:
			er, err := decodeEvidenceRequirementFact(fact)
			if err != nil || seen["er:"+er.EvidenceRequirementID] {
				continue
			}
			seen["er:"+er.EvidenceRequirementID] = true
			chain.EvidenceRequirements = append(chain.EvidenceRequirements, er)
		case KindProducedEvidence:
			ev, err := decodeProducedEvidenceFact(fact)
			if err != nil || seen["ev:"+ev.ProducedEvidenceID] {
				continue
			}
			seen["ev:"+ev.ProducedEvidenceID] = true
			if current, err := r.CurrentProducedEvidence(ctx, ev.ProducedEvidenceID); err == nil {
				ev = current
			}
			chain.ProducedEvidence = append(chain.ProducedEvidence, ev)
		case KindValidation:
			v, err := decodeValidationFact(fact)
			if err != nil || seen["v:"+v.ValidationID] {
				continue
			}
			seen["v:"+v.ValidationID] = true
			if current, err := r.CurrentValidation(ctx, v.ValidationID); err == nil {
				v = current
			}
			chain.Validations = append(chain.Validations, v)
		case KindAcceptance:
			acc, err := decodeAcceptanceFact(fact)
			if err != nil || seen["a:"+acc.AcceptanceID] {
				continue
			}
			seen["a:"+acc.AcceptanceID] = true
			if current, err := r.currentAcceptance(ctx, r.store, acc.AcceptanceID); err == nil {
				acc = current
			}
			chain.Acceptances = append(chain.Acceptances, acc)
		}
	}
	return chain, nil
}

// relationEdges reports the durable relations between the facts of a chain, so the query explains how the
// links were established rather than asserting them.
func (r *Registry) relationEdges(ctx context.Context, startFactID string, facts []factstore.Fact) ([]ChainRelation, error) {
	ids := []string{startFactID}
	for _, fact := range facts {
		ids = append(ids, fact.ID)
	}
	var out []ChainRelation
	for _, id := range ids {
		relations, err := r.store.RelationsFrom(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, rel := range relations {
			out = append(out, ChainRelation{FromFactID: rel.FromFactID, Type: rel.Type, ToFactID: rel.ToFactID})
		}
	}
	return out, nil
}

// Status answers the deterministic status of one requirement revision (0 means current).
func (r *Registry) Status(ctx context.Context, requirementID string, revision int64) (Status, error) {
	chain, err := r.Chain(ctx, requirementID, revision)
	if err != nil {
		return Status{}, err
	}
	current, err := r.CurrentRequirement(ctx, requirementID)
	if err != nil {
		return Status{}, err
	}
	st := Status{RequirementID: chain.Requirement.RequirementID, Revision: chain.Requirement.Revision,
		Current:     chain.Requirement.Revision == current.Revision,
		Realization: RealizedNo, Validation: ValidatedNo, Acceptance: AcceptedNo, Freshness: FreshnessCurrent}

	activeMechanisms := 0
	for _, m := range chain.Mechanisms {
		if !m.Superseded {
			activeMechanisms++
		}
	}
	if activeMechanisms > 0 && len(chain.EvidenceRequirements) > 0 {
		st.Realization = RealizedYes
	}
	now := time.Now().UTC()
	var staleEvidence bool
	for _, ev := range chain.ProducedEvidence {
		if ev.Superseded {
			staleEvidence = true
			continue
		}
		er, err := r.findEvidenceRequirement(chain, ev.EvidenceRequirementID)
		if err != nil {
			continue
		}
		if code, _ := r.evidenceValidity(er, ev, now); code == EvidenceStaleCode {
			staleEvidence = true
		}
	}
	validationPass := false
	for _, v := range chain.Validations {
		if v.Result == ValidationPass {
			validationPass = true
		}
	}
	if validationPass && !staleEvidence {
		st.Validation = ValidatedYes
	} else if validationPass && staleEvidence {
		st.Reasons = append(st.Reasons, "a validation passed, but its evidence is no longer current")
	}
	for _, v := range chain.Validations {
		st.Reasons = append(st.Reasons, fmt.Sprintf("validation %s: %s (%s)", v.ValidationID, v.Result, v.Rule))
	}
	for _, acc := range chain.Acceptances {
		switch {
		case acc.Result != AcceptanceAccepted:
			st.Reasons = append(st.Reasons, fmt.Sprintf("acceptance %s is %s", acc.AcceptanceID, acc.Result))
		case acc.Stale || acc.RevalidationRequired:
			st.Freshness = FreshnessRevalidationNeeded
			st.Reasons = append(st.Reasons, fmt.Sprintf("acceptance %s requires revalidation: %v",
				acc.AcceptanceID, acc.Reasons))
		default:
			st.Acceptance = AcceptedYes
			st.Reasons = append(st.Reasons, fmt.Sprintf("acceptance %s by %s (%s) over %v",
				acc.AcceptanceID, acc.Authority, acc.AuthorityReferenceID, acc.ValidationRefs))
		}
	}
	if st.Acceptance == AcceptedNo && st.Freshness != FreshnessRevalidationNeeded {
		// fail closed: an earlier revision that was accepted is never inherited silently
		if previousAccepted, err := r.previousRevisionAccepted(ctx, requirementID, chain.Requirement.Revision); err == nil && previousAccepted {
			st.Freshness = FreshnessRevalidationNeeded
			st.Reasons = append(st.Reasons,
				"the previous revision was accepted; this revision is not accepted until it is revalidated")
		}
	}
	if staleEvidence && st.Freshness == FreshnessCurrent {
		st.Freshness = FreshnessStale
		st.Reasons = append(st.Reasons, "produced evidence was superseded")
	}
	if len(st.Reasons) == 0 {
		st.Reasons = append(st.Reasons, "no realization recorded for this revision")
	}
	return st, nil
}

// previousRevisionAccepted reports whether any earlier revision of the requirement carries an accepted,
// non-invalidated acceptance.
func (r *Registry) previousRevisionAccepted(ctx context.Context, requirementID string, revision int64) (bool, error) {
	if revision <= 1 {
		return false, nil
	}
	for rev := revision - 1; rev >= 1; rev-- {
		chain, err := r.Chain(ctx, requirementID, rev)
		if err != nil {
			return false, err
		}
		for _, acc := range chain.Acceptances {
			if acc.Result == AcceptanceAccepted && !acc.Stale && !acc.RevalidationRequired {
				return true, nil
			}
		}
	}
	return false, nil
}

// Explain answers "why is this requirement currently considered accepted?" with the chain and per-link
// reasons. When it is not accepted it says exactly which link is missing.
func (r *Registry) Explain(ctx context.Context, requirementID string) (Explanation, error) {
	status, err := r.Status(ctx, requirementID, 0)
	if err != nil {
		return Explanation{}, err
	}
	chain, err := r.Chain(ctx, requirementID, status.Revision)
	if err != nil {
		return Explanation{}, err
	}
	reasons := []string{fmt.Sprintf("requirement %s r%d (%s)", chain.Requirement.RequirementID,
		chain.Requirement.Revision, chain.Requirement.Title)}
	reasons = append(reasons, fmt.Sprintf("source: %s", chain.Requirement.Source.Document))
	if status.Realization == RealizedNo {
		reasons = append(reasons, "no active mechanism with an evidence requirement is attached")
	}
	for _, m := range chain.Mechanisms {
		state := "active"
		if m.Superseded {
			state = "superseded by " + m.SupersededBy
		}
		reasons = append(reasons, fmt.Sprintf("mechanism %s (%s) %s -> %s", m.MechanismID, m.Type, state,
			m.ImplementationRef))
	}
	for _, er := range chain.EvidenceRequirements {
		reasons = append(reasons, fmt.Sprintf("evidence requirement %s proves %q on %s; freshness %ds; transport %s (required=%v)",
			er.EvidenceRequirementID, er.ProvesWhat, er.Target, er.FreshnessSeconds, er.Binding.Transport,
			er.Binding.RequiredPath))
	}
	now := time.Now().UTC()
	for _, ev := range chain.ProducedEvidence {
		code, detail := "", []string{"usable"}
		if er, err := r.findEvidenceRequirement(chain, ev.EvidenceRequirementID); err == nil {
			code, detail = r.evidenceValidity(er, ev, now)
		}
		state := "valid"
		if code != "" {
			state = code + ": " + detail[0]
		}
		reasons = append(reasons, fmt.Sprintf("produced evidence %s from %q (%s, exit %d, observed %q) -> %s",
			ev.ProducedEvidenceID, ev.Source, ev.Transport, ev.ExitStatus, ev.ObservedResult, state))
	}
	for _, v := range chain.Validations {
		reasons = append(reasons, fmt.Sprintf("validation %s rule %s -> %s %v", v.ValidationID, v.Rule,
			v.Result, v.Reasons))
	}
	for _, acc := range chain.Acceptances {
		line := fmt.Sprintf("acceptance %s by %s via %s -> %s (stale=%v revalidation_required=%v)",
			acc.AcceptanceID, acc.Authority, acc.AuthorityReferenceID, acc.Result, acc.Stale, acc.RevalidationRequired)
		// name the verified artifact behind the decision, so "why accepted" points at something real
		// instead of at a caller supplied string
		if ref, err := r.CurrentAuthorityReference(ctx, acc.AuthorityReferenceID); err == nil {
			line += fmt.Sprintf(" authority_reference=%s state=%s", ref.AuthorityReferenceID, ref.State)
			if evidence, err := r.CurrentAuthorityEvidence(ctx, ref.AuthorityEvidenceID); err == nil {
				line += fmt.Sprintf(" authority_evidence=%s type=%s locator=%s canonical=%s verifier=%s verified_at=%s",
					evidence.AuthorityEvidenceID, evidence.Type, evidence.Locator,
					evidence.CanonicalIdentity, evidence.Verifier, evidence.VerifiedAt.Format(time.RFC3339))
			}
		}
		if len(acc.Reasons) > 0 {
			line += fmt.Sprintf(" reasons=%v", acc.Reasons)
		}
		reasons = append(reasons, line)
	}
	reasons = append(reasons, "status: "+status.Realization+"/"+status.Validation+"/"+status.Acceptance+
		" freshness="+status.Freshness)
	return Explanation{Status: status, Chain: chain, Reasons: reasons}, nil
}

func (r *Registry) findEvidenceRequirement(chain Chain, id string) (EvidenceRequirement, error) {
	for _, er := range chain.EvidenceRequirements {
		if er.EvidenceRequirementID == id {
			return er, nil
		}
	}
	return EvidenceRequirement{}, fmt.Errorf("%w: evidence requirement %s", ErrNotFound, id)
}
