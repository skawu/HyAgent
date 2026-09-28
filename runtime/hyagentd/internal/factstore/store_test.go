package factstore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func prov(source string) json.RawMessage {
	basisKind := "structured_fact"
	switch source {
	case "human":
		basisKind = "human_evidence"
	case "accepted-architecture":
		basisKind = "accepted_fact"
	case "human-decision":
		basisKind = "accepted_decision"
	case "llm-guess", "unresolved":
		basisKind = "candidate"
	}
	b, _ := json.Marshal(map[string]string{"source": source, "basis_kind": basisKind})
	return b
}

func TestStoreWALFTSSnapshotAndObjectIntegrity(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	s, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if v, err := s.SchemaVersion(ctx); err != nil || v != 5 {
		t.Fatalf("schema=%d err=%v", v, err)
	}
	if mode, err := s.JournalMode(ctx); err != nil || mode != "wal" {
		t.Fatalf("journal_mode=%q err=%v", mode, err)
	}

	f := Fact{
		ID:         "hre-1",
		Type:       "requirement_evidence",
		Subject:    "camera recovery",
		Payload:    json.RawMessage(`{"text":"camera recovery must preserve evidence"}`),
		Provenance: prov("human"),
	}
	if err := s.PutFact(ctx, f); err != nil {
		t.Fatal(err)
	}
	hits, err := s.SearchFacts(ctx, "camera", 10)
	if err != nil || len(hits) != 1 || hits[0].FactID != f.ID {
		t.Fatalf("fts hits=%v err=%v", hits, err)
	}

	digest, err := s.PutObject([]byte("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyObject(digest); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.objectPath(digest), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(s.VerifyObject(digest), ErrObjectDigestMismatch) {
		t.Fatal("tampered object was not rejected")
	}

	var snapshot bytes.Buffer
	if err := s.ExportSnapshot(ctx, &snapshot); err != nil {
		t.Fatal(err)
	}

	root2 := t.TempDir()
	s2, err := Open(ctx, root2)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	if err := s2.ImportSnapshot(ctx, bytes.NewReader(snapshot.Bytes())); err != nil {
		t.Fatal(err)
	}
	got, err := s2.GetFact(ctx, f.ID)
	if err != nil || got.Subject != f.Subject || got.PayloadDigest == "" {
		t.Fatalf("roundtrip got=%+v err=%v", got, err)
	}
}

func TestFactRequiresProvenance(t *testing.T) {
	s, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.PutFact(context.Background(), Fact{ID: "no-prov", Type: "test", Subject: "no provenance"}); !errors.Is(err, ErrMissingProvenance) {
		t.Fatalf("expected ErrMissingProvenance, got %v", err)
	}
}

func TestResponsibilityInvariants(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	component := "local-model-provider"
	current, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: component,
		Dimension:   ResponsibilityOwnership,
		State:       ResponsibilityKnown,
		Value:       "enterprise",
		Provenance:  prov("accepted-architecture"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if current.Value != "enterprise" {
		t.Fatalf("ownership=%q", current.Value)
	}

	for i, location := range []string{"remote", "localhost"} {
		value, _ := json.Marshal(map[string]string{"location": location})
		if err := s.PutRelationFact(ctx, RelationFact{
			ID:          "location-" + string(rune('0'+i)),
			ComponentID: component,
			Type:        "deployed_at",
			Value:       value,
			Provenance:  prov("runtime-observation"),
		}); err != nil {
			t.Fatal(err)
		}
	}
	current, err = s.CurrentResponsibility(ctx, component, ResponsibilityOwnership)
	if err != nil || current.Value != "enterprise" || current.Version != 1 {
		t.Fatalf("INV-RB-02 violated: %+v err=%v", current, err)
	}

	if _, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: component,
		Dimension:   ResponsibilityResourceOwner,
		State:       ResponsibilityUnknown,
		Provenance:  prov("unresolved"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.PutRelationFact(ctx, RelationFact{
		ID:          "available-1",
		ComponentID: component,
		Type:        "available",
		Value:       json.RawMessage(`{"available":true}`),
		Provenance:  prov("probe"),
	}); err != nil {
		t.Fatal(err)
	}
	resource, err := s.CurrentResponsibility(ctx, component, ResponsibilityResourceOwner)
	if err != nil || resource.State != ResponsibilityUnknown {
		t.Fatalf("INV-RB-06 violated: %+v err=%v", resource, err)
	}

	candidate := ResponsibilityFact{
		ComponentID: component,
		Dimension:   ResponsibilityOwnership,
		State:       ResponsibilityKnown,
		Value:       "hyagent",
		Provenance:  prov("llm-guess"),
	}
	_, err = s.SetResponsibility(ctx, candidate)
	if !errors.Is(err, ErrSupersessionNotExplicit) {
		t.Fatalf("expected explicit supersession error, got %v", err)
	}
	current, _ = s.CurrentResponsibility(ctx, component, ResponsibilityOwnership)
	if current.Value != "enterprise" || current.Version != 1 {
		t.Fatalf("conflict changed current truth: %+v", current)
	}
	history, err := s.ResponsibilityHistory(ctx, component, ResponsibilityOwnership)
	if err != nil || len(history) != 2 || history[1].State != ResponsibilityConflict {
		t.Fatalf("conflict history=%+v err=%v", history, err)
	}

	_, err = s.SetResponsibility(ctx, candidate)
	if !errors.Is(err, ErrSupersessionNotExplicit) {
		t.Fatalf("expected retry to remain rejected, got %v", err)
	}
	history, err = s.ResponsibilityHistory(ctx, component, ResponsibilityOwnership)
	if err != nil || len(history) != 2 {
		t.Fatalf("retry manufactured history: %+v err=%v", history, err)
	}

	v := current.Version
	changed, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID:       component,
		Dimension:         ResponsibilityOwnership,
		State:             ResponsibilityKnown,
		Value:             "hyagent",
		Provenance:        prov("human-decision"),
		DerivationRuleID:  "accepted-decision",
		SupersedesVersion: &v,
	})
	if err != nil || changed.Value != "hyagent" || changed.Version != 3 {
		t.Fatalf("controlled supersession=%+v err=%v", changed, err)
	}
	finalHistory, err := s.ResponsibilityHistory(ctx, component, ResponsibilityOwnership)
	if err != nil || len(finalHistory) != 3 || finalHistory[2].State != ResponsibilityKnown {
		t.Fatalf("history after supersession=%+v err=%v", finalHistory, err)
	}
}

func TestResponsibilityRequiresProvenance(t *testing.T) {
	s, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.SetResponsibility(context.Background(), ResponsibilityFact{
		ComponentID: "ide",
		Dimension:   ResponsibilityLifecycleOwner,
		State:       ResponsibilityKnown,
		Value:       "user",
	})
	if !errors.Is(err, ErrMissingProvenance) {
		t.Fatalf("expected ErrMissingProvenance, got %v", err)
	}
}

func TestUntrustedCandidateCannotSeedKnownResponsibility(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	_, err = s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "new-provider",
		Dimension:   ResponsibilityOwnership,
		State:       ResponsibilityKnown,
		Value:       "hyagent",
		Provenance:  prov("llm-guess"),
	})
	if !errors.Is(err, ErrUnqualifiedResponsibilityBasis) {
		t.Fatalf("expected unqualified responsibility basis rejection, got %v", err)
	}
	if _, err := s.CurrentResponsibility(ctx, "new-provider", ResponsibilityOwnership); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("untrusted candidate created current responsibility: %v", err)
	}
	history, err := s.ResponsibilityHistory(ctx, "new-provider", ResponsibilityOwnership)
	if err != nil || len(history) != 0 {
		t.Fatalf("untrusted first-write candidate leaked into responsibility history: %+v err=%v", history, err)
	}
}

func TestTransactionRollback(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO facts(id,fact_type,subject,recorded_at,payload_json,payload_digest,provenance_json) VALUES(?,?,?,?,?,?,?)`,
		"rollback", "test", "rollback", nowText(), []byte(`{}`), digestBytes([]byte(`{}`)), []byte(prov("test")))
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetFact(ctx, "rollback"); err == nil {
		t.Fatal("rolled back fact unexpectedly exists")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM facts WHERE id='rollback'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rollback count=%d err=%v", count, err)
	}
}

func TestCrashRecoveryCommittedFactSurvives(t *testing.T) {
	if os.Getenv("HYAGENT_CRASH_HELPER") == "1" {
		ctx := context.Background()
		s, err := Open(ctx, os.Getenv("HYAGENT_CRASH_ROOT"))
		if err != nil {
			os.Exit(2)
		}
		if err := s.PutFact(ctx, Fact{
			ID:         "crash-fact",
			Type:       "evidence",
			Subject:    "committed before abrupt exit",
			Payload:    json.RawMessage(`{"ok":true}`),
			Provenance: prov("test"),
		}); err != nil {
			os.Exit(3)
		}
		os.Exit(0)
	}

	root := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=TestCrashRecoveryCommittedFactSurvives")
	cmd.Env = append(os.Environ(), "HYAGENT_CRASH_HELPER=1", "HYAGENT_CRASH_ROOT="+root)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("helper failed: %v output=%s", err, out)
	}
	s, err := Open(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.GetFact(context.Background(), "crash-fact"); err != nil {
		t.Fatalf("committed fact lost after abrupt exit: %v (db=%s)", err, filepath.Join(root, ".agents", "state", "hyagent.db"))
	}
}
