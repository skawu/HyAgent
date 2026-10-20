package trialaccept

import (
	"context"
	"encoding/json"
	"testing"
)

func TestRecordRequiresTheHumanToBeNamed(t *testing.T) {
	root := t.TempDir()
	cases := map[string]Request{
		"no goal":  {Actor: "human:tester", Note: "accepted"},
		"no actor": {GoalID: "goal.x", Note: "accepted"},
		"no note":  {GoalID: "goal.x", Actor: "human:tester"},
	}
	for name, req := range cases {
		if _, err := Record(context.Background(), root, req); err == nil {
			t.Fatalf("%s: the acceptance must be refused", name)
		}
	}
}

func TestRecordAndReadBackOneAcceptance(t *testing.T) {
	root := t.TempDir()
	req := Request{
		GoalID: "goal.mvs-trial",
		Actor:  "human:local-owner",
		Note:   "the slice ran end to end and the evidence is readable",
		StepOutcomes: map[string]string{
			"w.write": "SUCCEEDED",
			"w.read":  "SUCCEEDED",
		},
	}
	factID, err := Record(context.Background(), root, req)
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if factID == "" {
		t.Fatal("a recorded acceptance must have an id")
	}
	current, err := Current(context.Background(), root, req.GoalID)
	if err != nil {
		t.Fatalf("Current: %v", err)
	}
	if current.ID != factID {
		t.Fatalf("the current acceptance is %q, expected %q", current.ID, factID)
	}
	if current.Principal != req.Actor {
		t.Fatalf("the acceptance principal is %q, expected %q", current.Principal, req.Actor)
	}
	var payload map[string]any
	if err := json.Unmarshal(current.Payload, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload["note"] != req.Note {
		t.Fatalf("the note did not survive: %v", payload["note"])
	}
}

func TestCurrentReportsNoAcceptanceForAnUnknownGoal(t *testing.T) {
	if _, err := Current(context.Background(), t.TempDir(), "goal.never-accepted"); err == nil {
		t.Fatal("an unrecorded acceptance must be reported as absent, not invented")
	}
}
