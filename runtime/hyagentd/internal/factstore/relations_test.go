package factstore

import (
	"context"
	"errors"
	"testing"
)

// Regression tests for the relation accessors added for semantic chain traversal: the read accessor must
// see exactly the relations that were written (in a transaction or standalone), and a transaction handle
// must be able to attach an edge to a fact that already exists.

func TestRelationsFromReadsOutgoingEdges(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	if err := s.PutFact(ctx, txFact("rel-a", "subject")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := s.PutFact(ctx, txFact("rel-b", "subject")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	rel := FactRelation{ID: "edge-1", FromFactID: "rel-a", Type: "requires", ToFactID: "rel-b",
		Provenance: prov("relations-test")}
	if err := s.AddFactRelation(ctx, rel); err != nil {
		t.Fatalf("add relation: %v", err)
	}
	rel2 := FactRelation{ID: "edge-2", FromFactID: "rel-a", Type: "validates", ToFactID: "rel-a",
		Provenance: prov("relations-test")}
	if err := s.AddFactRelation(ctx, rel2); err != nil {
		t.Fatalf("add relation: %v", err)
	}
	edges, err := s.RelationsFrom(ctx, "rel-a")
	if err != nil {
		t.Fatalf("relations: %v", err)
	}
	if len(edges) != 2 {
		t.Fatalf("expected 2 outgoing edges, got %d: %+v", len(edges), edges)
	}
	if edges[0].ID != "edge-1" || edges[1].ID != "edge-2" {
		t.Fatalf("edges are not ordered by id: %+v", edges)
	}
	if edges[0].ToFactID != "rel-b" || edges[1].ToFactID != "rel-a" {
		t.Fatalf("edge targets wrong: %+v", edges)
	}
	// a fact with no outgoing edges returns nothing, and so does an empty id
	if edges, err := s.RelationsFrom(ctx, "rel-b"); err != nil || len(edges) != 0 {
		t.Fatalf("unexpected edges for rel-b: %+v (%v)", edges, err)
	}
	if edges, err := s.RelationsFrom(ctx, ""); err != nil || edges != nil {
		t.Fatalf("unexpected edges for empty id: %+v (%v)", edges, err)
	}
}

func TestTxAddsRelationToExistingFact(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	if err := s.PutFact(ctx, txFact("existing", "subject")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.PutFact(ctx, txFact("new", "subject")); err != nil {
			return err
		}
		return tx.AddFactRelation(ctx, FactRelation{ID: "tx-edge", FromFactID: "existing", Type: "accepts",
			ToFactID: "new", Provenance: prov("relations-test")})
	}); err != nil {
		t.Fatalf("with tx: %v", err)
	}
	edges, err := s.RelationsFrom(ctx, "existing")
	if err != nil || len(edges) != 1 || edges[0].ToFactID != "new" {
		t.Fatalf("relation not committed: %+v (%v)", edges, err)
	}
	// a rolled-back transaction leaves no edge
	sentinel := errors.New("abort")
	if err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.PutFact(ctx, txFact("rolled", "subject")); err != nil {
			return err
		}
		if err := tx.AddFactRelation(ctx, FactRelation{ID: "rolled-edge", FromFactID: "existing",
			Type: "accepts", ToFactID: "rolled", Provenance: prov("relations-test")}); err != nil {
			return err
		}
		return sentinel
	}); !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel, got %v", err)
	}
	edges, err = s.RelationsFrom(ctx, "existing")
	if err != nil || len(edges) != 1 {
		t.Fatalf("a rolled-back relation survived: %+v (%v)", edges, err)
	}
	// and the same relation can be written inside a transaction that reads it back
	if err := s.WithTx(ctx, func(tx *Tx) error {
		inner, err := tx.RelationsFrom(ctx, "existing")
		if err != nil {
			return err
		}
		if len(inner) != 1 {
			t.Fatalf("tx read saw %d edges", len(inner))
		}
		return nil
	}); err != nil {
		t.Fatalf("tx read: %v", err)
	}
}

func TestTxRelationRejectsMalformedInput(t *testing.T) {
	ctx := context.Background()
	s := openTxStore(t)
	if err := s.PutFact(ctx, txFact("target", "subject")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	err := s.WithTx(ctx, func(tx *Tx) error {
		if err := tx.AddFactRelation(ctx, FactRelation{ID: "bad", FromFactID: "target", Type: "",
			ToFactID: "target", Provenance: prov("relations-test")}); err == nil {
			t.Error("a relation without a type was accepted")
		}
		if err := tx.AddFactRelation(ctx, FactRelation{ID: "bad2", FromFactID: "target", Type: "accepts",
			ToFactID: "target"}); err == nil {
			t.Error("a relation without provenance was accepted")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("with tx: %v", err)
	}
}
