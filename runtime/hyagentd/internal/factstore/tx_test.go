package factstore

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
)

func openTxStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func txFact(id, subject string) Fact {
	return Fact{ID: id, Type: "goal.revision", Subject: subject, Scope: "goal-guard",
		Payload: json.RawMessage(`{"n":1}`), Provenance: prov("tx-test")}
}

// WithTx commits every write of the batch together.
func TestWithTxCommitsAllWrites(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.PutFact(ctx, txFact("tx-a", "goal-a")); err != nil {
			return err
		}
		if err := tx.PutFact(ctx, txFact("tx-b", "goal-b")); err != nil {
			return err
		}
		return tx.ResolveCurrentFact(ctx, "goal.revision", "goal-a", "goal-guard", txFact("tx-c", "goal-a"), nil)
	})
	if err != nil {
		t.Fatalf("with tx: %v", err)
	}
	for _, id := range []string{"tx-a", "tx-b", "tx-c"} {
		if _, err := s.GetFact(ctx, id); err != nil {
			t.Fatalf("fact %s not committed: %v", id, err)
		}
	}
	current, err := s.CurrentFact(ctx, "goal.revision", "goal-a", "goal-guard")
	if err != nil {
		t.Fatalf("current pointer not committed: %v", err)
	}
	if current.ID != "tx-c" {
		t.Fatalf("current pointer points at %s", current.ID)
	}
}

// A batch that returns an error commits nothing, including writes made before the failure.
func TestWithTxRollsBackAllWrites(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	sentinel := errors.New("caller aborted")
	err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.PutFact(ctx, txFact("rollback-a", "goal-a")); err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, "goal.revision", "goal-a", "goal-guard", txFact("rollback-b", "goal-a"), nil); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected the caller's error, got %v", err)
	}
	for _, id := range []string{"rollback-a", "rollback-b"} {
		if _, err := s.GetFact(ctx, id); err == nil {
			t.Fatalf("fact %s survived a rolled-back transaction", id)
		}
	}
	if _, err := s.CurrentFact(ctx, "goal.revision", "goal-a", "goal-guard"); err == nil {
		t.Fatal("current pointer survived a rolled-back transaction")
	}
	assertNoRows(t, s, "facts", "id IN ('rollback-a','rollback-b')")
	assertNoRows(t, s, "current_facts", "subject_key='goal-a'")
}

// A persistence failure inside the batch (here: a duplicate primary key) rolls the earlier writes back,
// which is the failure-injection proof at the storage layer rather than "the driver would probably fail".
func TestWithTxFailureInjectionRollsBackEarlierWrites(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	if err := s.PutFact(ctx, txFact("dup", "goal-a")); err != nil {
		t.Fatalf("seed fact: %v", err)
	}
	err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.PutFact(ctx, txFact("injected-a", "goal-a")); err != nil {
			return err
		}
		return tx.PutFact(ctx, txFact("dup", "goal-a"))
	})
	if err == nil {
		t.Fatal("expected the duplicate primary key to fail the batch")
	}
	if _, err := s.GetFact(ctx, "injected-a"); err == nil {
		t.Fatal("a fact written before the failure survived the rollback")
	}
	if _, err := s.GetFact(ctx, "dup"); err != nil {
		t.Fatalf("the pre-existing fact was lost: %v", err)
	}
	assertNoRows(t, s, "facts", "id='injected-a'")
}

// Relation rows and the current pointer are part of the same transaction as the fact they describe.
func TestWithTxRelationAndPointerRollbackTogether(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	if err := s.PutFact(ctx, txFact("rel-prev", "goal-a")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	sentinel := errors.New("abort after relation")
	fact := txFact("rel-next", "goal-a")
	relation := FactRelation{ID: "rel-1", FromFactID: "rel-next", Type: "supersedes", ToFactID: "rel-prev",
		Provenance: prov("tx-test")}
	err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.ResolveCurrentFact(ctx, "goal.revision", "goal-a", "goal-guard", fact, []FactRelation{relation}); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel, got %v", err)
	}
	if _, err := s.GetFact(ctx, "rel-next"); err == nil {
		t.Fatal("fact survived rollback")
	}
	if _, err := s.CurrentFact(ctx, "goal.revision", "goal-a", "goal-guard"); err == nil {
		t.Fatal("current pointer survived rollback")
	}
	assertNoRows(t, s, "fact_relations", "id='rel-1'")
	assertNoRows(t, s, "fact_search", "fact_id='rel-next'")

	// the same batch commits everything when it is allowed to finish
	if err := s.WithTx(ctx, func(tx *Tx) error {
		return tx.ResolveCurrentFact(ctx, "goal.revision", "goal-a", "goal-guard", fact, []FactRelation{relation})
	}); err != nil {
		t.Fatalf("commit batch: %v", err)
	}
	current, err := s.CurrentFact(ctx, "goal.revision", "goal-a", "goal-guard")
	if err != nil || current.ID != "rel-next" {
		t.Fatalf("committed pointer inconsistent: %+v (%v)", current, err)
	}
	assertRowCount(t, s, "fact_relations", "id='rel-1'", 1)
}

// The transaction-scoped reads observe uncommitted writes of the same transaction, which is what lets a
// caller read back exactly what it wrote.
func TestTxReadsSeeOwnWrites(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.ResolveCurrentFact(ctx, "goal.revision", "goal-a", "goal-guard", txFact("own-a", "goal-a"), nil); err != nil {
			return err
		}
		fact, err := tx.GetFact(ctx, "own-a")
		if err != nil {
			return err
		}
		if fact.ID != "own-a" {
			t.Fatalf("tx read returned %s", fact.ID)
		}
		current, err := tx.CurrentFact(ctx, "goal.revision", "goal-a", "goal-guard")
		if err != nil {
			return err
		}
		if current.ID != "own-a" {
			t.Fatalf("tx pointer read returned %s", current.ID)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("with tx: %v", err)
	}
}

// A finished handle is rejected instead of silently writing outside a transaction.
func TestTxRejectsUseAfterFinish(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	var handle *Tx
	if err := s.WithTx(ctx, func(tx *Tx) error {
		handle = tx
		return nil
	}); err != nil {
		t.Fatalf("with tx: %v", err)
	}
	if err := handle.PutFact(ctx, txFact("after-commit", "goal-a")); !errors.Is(err, ErrTxClosed) {
		t.Fatalf("expected ErrTxClosed after commit, got %v", err)
	}
	if _, err := handle.GetFact(ctx, "after-commit"); !errors.Is(err, ErrTxClosed) {
		t.Fatalf("expected ErrTxClosed on read after commit, got %v", err)
	}
	if _, err := s.GetFact(ctx, "after-commit"); err == nil {
		t.Fatal("a finished handle still wrote a fact")
	}
}

// WithTx must not change the single-fact semantics of the accepted API: the same validation errors are
// produced inside a transaction as outside one.
func TestTxPreservesSingleFactSemantics(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	err := s.WithTx(ctx, func(tx *Tx) error {
		// kind must equal the fact type: the same projection rule applies inside a transaction
		if err := tx.ResolveCurrentFact(ctx, "goal.guard_state", "goal-a", "goal-guard", txFact("mismatch", "goal-a"), nil); !errors.Is(err, ErrCurrentProjectionMismatch) {
			t.Errorf("expected ErrCurrentProjectionMismatch inside a transaction, got %v", err)
		}
		// and a scope mismatch is rejected the same way
		if err := tx.ResolveCurrentFact(ctx, "goal.revision", "goal-a", "other-scope", txFact("scope-mismatch", "goal-a"), nil); !errors.Is(err, ErrCurrentProjectionMismatch) {
			t.Errorf("expected ErrCurrentProjectionMismatch for a scope mismatch, got %v", err)
		}
		if err := tx.PutFact(ctx, Fact{ID: "no-prov", Type: "goal.revision", Subject: "goal-a"}); !errors.Is(err, ErrMissingProvenance) {
			t.Errorf("expected ErrMissingProvenance inside a transaction, got %v", err)
		}
		if err := tx.ResolveCurrentFact(ctx, "", "goal-a", "goal-guard", txFact("no-kind", "goal-a"), nil); err == nil {
			t.Error("expected a missing kind to be rejected inside a transaction")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("with tx: %v", err)
	}
	for _, id := range []string{"mismatch", "scope-mismatch", "no-prov", "no-kind"} {
		if _, err := s.GetFact(ctx, id); err == nil {
			t.Fatalf("a rejected fact (%s) was committed", id)
		}
	}
}

// Restarting the process (reopening the same database) observes only committed transactions.
func TestTxRollbackSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.PutFact(ctx, txFact("kept", "goal-a")); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("commit: %v", err)
	}
	sentinel := errors.New("abort")
	if err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.PutFact(ctx, txFact("dropped", "goal-a")); err != nil {
			return err
		}
		return sentinel
	}); !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel, got %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	reopened, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	if _, err := reopened.GetFact(ctx, "kept"); err != nil {
		t.Fatalf("committed fact lost: %v", err)
	}
	if _, err := reopened.GetFact(ctx, "dropped"); err == nil {
		t.Fatal("rolled-back fact visible after reopen")
	}
	if v, err := reopened.SchemaVersion(ctx); err != nil || v != 11 {
		t.Fatalf("schema version changed: %d (%v)", v, err)
	}
	if filepath.Base(reopened.DBPath()) != "hyagent.db" {
		t.Fatalf("unexpected store path %s", reopened.DBPath())
	}
}

func assertRowCount(t *testing.T, s *Store, table, where string, want int) {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM "+table+" WHERE "+where).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if n != want {
		t.Fatalf("%s where %s: got %d rows, want %d", table, where, n, want)
	}
}

func assertNoRows(t *testing.T, s *Store, table, where string) {
	t.Helper()
	assertRowCount(t, s, table, where, 0)
}
