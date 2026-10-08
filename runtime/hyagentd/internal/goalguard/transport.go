package goalguard

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// transportDecision implements the accepted contract's "Validation Transport Rule"
// (docs/implementation/p0a-goal-guard-contract-v1.md, HRE-20260928-027) and its PASS cases 11-13:
//
//   - the validation requirement is declared separately from the transport binding;
//   - LOCAL is the default transport, so an unavailable workflow must not become a false global
//     blocker when an authorized equivalent transport exists (PASS 11);
//   - a WORKFLOW binding requires explicit Human authority, otherwise it is not admitted as the
//     required validation path (PASS 12);
//   - when Human requests the workflow, the Human-facing pipeline design is a prerequisite before
//     the binding is activated (PASS 13).
func transportDecision(req AdmissionRequest) (AdmissionOutcome, string, bool) {
	if req.RequiresEvidence && req.ValidationRequirement == "" {
		return Block, "validation requirement missing while evidence is required (fail-closed)", true
	}
	switch req.ExecutionTransport {
	case TransportWorkflow:
		if !req.TransportAuthorized {
			return Block, "WORKFLOW binding requires explicit Human authority; LOCAL remains the default transport", true
		}
		if !req.WorkflowPipelineDesign {
			return HumanAuthorityRequired,
				"Human-facing pipeline design is a prerequisite before WORKFLOW binding activation", true
		}
	case TransportRemoteRunner:
		if !req.TransportAuthorized {
			return Block, "REMOTE_RUNNER binding requires explicit authority", true
		}
	}
	if req.RequiresEvidence && !req.TransportAvailable && !req.EquivalentAuthorized {
		return Block, "required-evidence transport unavailable and no authorized equivalent exists", true
	}
	return "", "", false
}

// TransportBindingInput describes a validation-transport binding to be evaluated by the accepted rule.
// It exists so other semantic layers (for example Requirement Realization) can reuse the single
// implementation of the Validation Transport Rule instead of carrying a second copy of the policy.
type TransportBindingInput struct {
	ValidationRequirement string
	Transport             Transport
	RequiredPath          bool
	TransportAuthorized   bool
	TransportAvailable    bool
	EquivalentAuthorized  bool
	PipelineDesignPresent bool
}

// ValidateTransportBinding evaluates a binding with the accepted Validation Transport Rule. A required
// path outside LOCAL needs explicit authority; a WORKFLOW binding also needs a Human-facing pipeline
// design; an unavailable required transport is only refused when no authorized equivalent exists.
// The returned outcome is the canonical admission vocabulary, and refused=false means the binding is
// admissible.
func ValidateTransportBinding(in TransportBindingInput) (AdmissionOutcome, string, bool) {
	return transportDecision(AdmissionRequest{
		RequiresEvidence:       true,
		ValidationRequirement:  in.ValidationRequirement,
		ExecutionTransport:     in.Transport,
		TransportAuthorized:    in.TransportAuthorized,
		TransportAvailable:     in.TransportAvailable,
		EquivalentAuthorized:   in.EquivalentAuthorized,
		WorkflowPipelineDesign: in.PipelineDesignPresent,
		ActionID:               "transport-binding",
		GoalID:                 "transport-binding",
	})
}

// DeferredWorkCandidate is a valuable finding that is deliberately kept out of the current goal
// (accepted contract Scope item 7; TPR-GOAL-007 future work pool).
type DeferredWorkCandidate struct {
	GoalID        string    `json:"goal_id"`
	ActionID      string    `json:"action_id"`
	ActionClass   string    `json:"action_class"`
	ServesOutcome string    `json:"serves_outcome"`
	Reason        string    `json:"reason"`
	RecordedAt    time.Time `json:"recorded_at"`
}

type deferredWorkPayload = DeferredWorkCandidate

// recordDeferredWork persists a deferred work candidate (accepted contract Scope item 7). It never
// expands the current goal (TPR-GOAL-007). It writes through the caller's transaction so it becomes
// visible together with the decision that produced it.
func (g *Guard) recordDeferredWork(ctx context.Context, w factWriter, current CurrentGoal, req AdmissionRequest) error {
	payload, err := json.Marshal(deferredWorkPayload{
		GoalID: current.GoalID, ActionID: req.ActionID, ActionClass: req.ActionClass,
		ServesOutcome: req.ServesOutcome,
		Reason:        "valuable but outside the current goal; kept for the future work pool",
		RecordedAt:    time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	prov, err := provenance(KindDeferredWork, map[string]any{"goal_id": current.GoalID,
		"action_id": req.ActionID})
	if err != nil {
		return err
	}
	return w.ResolveCurrentFact(ctx, KindDeferredWork, current.GoalID, g.scope, factstore.Fact{
		ID:   fmt.Sprintf("goal:%s:deferred:%s:%d", current.GoalID, req.ActionID, time.Now().UnixNano()),
		Type: KindDeferredWork, Subject: current.GoalID, Scope: g.scope, Provenance: prov,
		Payload: payload, RecordedAt: time.Now().UTC(),
	}, nil)
}

// CurrentDeferredWork returns the current deferred-work projection entry for the goal. Older entries
// remain in the store as immutable facts (the current pointer holds only the latest).
func (g *Guard) CurrentDeferredWork(ctx context.Context) (*DeferredWorkCandidate, error) {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return nil, err
	}
	fact, err := g.store.CurrentFact(ctx, KindDeferredWork, current.GoalID, g.scope)
	if err != nil {
		return nil, nil
	}
	var payload DeferredWorkCandidate
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}
