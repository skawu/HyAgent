// Package trialaccept records a Human's acceptance of a trial goal as a durable fact.
//
// This is deliberately NOT a Goal Guard acceptance, a Requirement Realization acceptance or an
// Engineering Acceptance. None of those exist for a trial goal yet, and inventing one here would be the
// exact "relation fact upgraded to authority fact" mistake the accepted responsibility contract refuses.
// What this package records is narrower and honest: a named Human, at a recorded time, with a recorded
// note, accepted this goal's delivered result. Downstream consumers may read it as evidence of Human
// acceptance; they may not read it as a granted authority.
package trialaccept

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Kind is the fact type of one recorded Human acceptance.
const Kind = "trial.human_acceptance"

// Request is one Human acceptance. Every field is supplied by the caller; nothing is inferred.
type Request struct {
	// GoalID is the goal the Human accepts.
	GoalID string
	// Actor names the Human who accepted, for example "human:skawu".
	Actor string
	// Note is the Human's own words about what they accepted.
	Note string
	// StepOutcomes records the per-step outcome the Human saw when accepting. It is a record of what was
	// shown, not a claim that the steps were correct.
	StepOutcomes map[string]string
}

// Record writes one Human acceptance as a durable current fact and returns its id.
func Record(ctx context.Context, workspaceRoot string, req Request) (string, error) {
	switch {
	case req.GoalID == "":
		return "", fmt.Errorf("trialaccept: a goal id is required")
	case req.Actor == "":
		return "", fmt.Errorf("trialaccept: the accepting Human must be named")
	case req.Note == "":
		return "", fmt.Errorf("trialaccept: an acceptance note is required")
	}
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return "", fmt.Errorf("trialaccept: opening the factstore: %w", err)
	}
	defer func() { _ = store.Close() }()

	now := time.Now().UTC()
	factID := fmt.Sprintf("accept:%s:%d", req.GoalID, now.UnixNano())
	payload, err := json.Marshal(map[string]any{
		"goal_id":       req.GoalID,
		"actor":         req.Actor,
		"note":          req.Note,
		"step_outcomes": req.StepOutcomes,
	})
	if err != nil {
		return "", fmt.Errorf("trialaccept: encoding the acceptance: %w", err)
	}
	provenance, err := json.Marshal(map[string]any{
		"contract":    "mvs-trial-slice-v1",
		"kind":        "human_acceptance",
		"source":      "hyagentctl accept",
		"authority":   "docs/implementation/mvs-trial-slice-v1.md",
		"recorded_at": now.Format(time.RFC3339Nano),
	})
	if err != nil {
		return "", fmt.Errorf("trialaccept: encoding the provenance: %w", err)
	}
	subject := "goal:" + req.GoalID
	fact := factstore.Fact{
		ID:         factID,
		Type:       Kind,
		Subject:    subject,
		Scope:      "trial",
		Principal:  req.Actor,
		OccurredAt: now,
		RecordedAt: now,
		Payload:    payload,
		Provenance: provenance,
	}
	// ResolveCurrentFact both records the fact and projects it as the current acceptance for this subject;
	// it is the single write path, so there is no second insert to keep in step with the first.
	if err := store.ResolveCurrentFact(ctx, Kind, subject, "trial", fact, nil); err != nil {
		return "", fmt.Errorf("trialaccept: recording the acceptance: %w", err)
	}
	return factID, nil
}

// Current returns the acceptance currently recorded for one goal, if any.
func Current(ctx context.Context, workspaceRoot, goalID string) (*factstore.Fact, error) {
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("trialaccept: opening the factstore: %w", err)
	}
	defer func() { _ = store.Close() }()
	fact, err := store.CurrentFact(ctx, Kind, "goal:"+goalID, "trial")
	if err != nil {
		return nil, err
	}
	return &fact, nil
}
