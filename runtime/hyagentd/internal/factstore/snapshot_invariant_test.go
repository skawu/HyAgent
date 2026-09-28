package factstore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestSnapshotImportRejectsResponsibilityWithoutProvenance(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	snap := Snapshot{
		SchemaVersion: schemaVersion,
		ResponsibilityFacts: []ResponsibilityFact{{
			ComponentID: "external-provider",
			Dimension:   ResponsibilityOwnership,
			Version:     1,
			State:       ResponsibilityKnown,
			Value:       "hyagent",
			Provenance:  json.RawMessage(`{}`),
		}},
		ResponsibilityCurrent: []ResponsibilityCurrentRef{{
			ComponentID: "external-provider",
			Dimension:   ResponsibilityOwnership,
			Version:     1,
		}},
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, &buf); !errors.Is(err, ErrMissingProvenance) {
		t.Fatalf("expected missing provenance rejection, got %v", err)
	}

	history, err := s.ResponsibilityHistory(ctx, "external-provider", ResponsibilityOwnership)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 0 {
		t.Fatalf("invalid responsibility leaked into store: %+v", history)
	}
}
