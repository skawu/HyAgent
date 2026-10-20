package runtimeclient

import (
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
)

// TestStatusViewMapping guards the public projection view models: they must faithfully carry the
// accepted Goal/Work/Attention projection and the allowed-work set from the gRPC response.
func TestStatusViewMapping(t *testing.T) {
	resp := &hyagentv1.StatusResponse{
		WorkspaceId:       "ws1",
		RuntimeInstanceId: "ri1",
		Sequence:          7,
		AllowedWork:       []string{"aw1"},
		Goal: &hyagentv1.GoalProjection{
			GoalId:           "g1",
			GuardState:       "ADMITTED",
			RequiredEvidence: []string{"e1", "e2"},
		},
		Work: &hyagentv1.WorkProjection{
			Present:          true,
			WorkId:           "w1",
			MutatesWorkspace: true,
		},
		Attention: &hyagentv1.HumanAttentionProjection{
			Required: true,
			Blockers: []string{"b1"},
		},
	}
	v := statusView(resp)
	if v == nil || v.WorkspaceID != "ws1" || v.RuntimeInstanceID != "ri1" || v.Sequence != 7 {
		t.Fatalf("top-level mapping wrong: %+v", v)
	}
	if len(v.AllowedWork) != 1 || v.AllowedWork[0] != "aw1" {
		t.Fatalf("allowed_work mapping wrong: %+v", v.AllowedWork)
	}
	if v.Goal == nil || v.Goal.GoalID != "g1" || v.Goal.GuardState != "ADMITTED" {
		t.Fatalf("goal mapping wrong: %+v", v.Goal)
	}
	if len(v.Goal.RequiredEvidence) != 2 {
		t.Fatalf("goal required_evidence mapping wrong: %+v", v.Goal.RequiredEvidence)
	}
	if v.Work == nil || !v.Work.Present || !v.Work.MutatesWorkspace {
		t.Fatalf("work mapping wrong: %+v", v.Work)
	}
	if v.Attention == nil || !v.Attention.Required || len(v.Attention.Blockers) != 1 {
		t.Fatalf("attention mapping wrong: %+v", v.Attention)
	}
}
