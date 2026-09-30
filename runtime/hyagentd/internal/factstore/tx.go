package factstore

import (
	"context"
	"database/sql"
	"errors"
)

// ErrTxClosed is returned when a transaction handle is used after it has been committed or rolled back.
var ErrTxClosed = errors.New("factstore: transaction is already finished")

// rowQuerier is the read surface shared by *sql.DB and *sql.Tx.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Tx is a transaction-scoped handle over the same store. It exposes the same single-fact semantics as
// *Store (identical validation, identical projection rules); the only difference is that the caller
// decides where the transaction boundary is, so several facts and current-truth pointers can become
// visible together or not at all.
//
// There is no second persistence path: a Tx is the accepted #87 SQLite transaction, and *Store's own
// methods are implemented as a single-statement transaction over the very same helpers.
type Tx struct {
	tx     *sql.Tx
	closed bool
}

// WithTx runs fn inside one SQLite transaction. If fn returns an error (or panics) the transaction is
// rolled back and none of its writes become visible; if it returns nil the writes are committed
// together. The handle is invalid after WithTx returns.
func (s *Store) WithTx(ctx context.Context, fn func(*Tx) error) error {
	sqlTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	handle := &Tx{tx: sqlTx}
	defer func() {
		handle.closed = true
		_ = sqlTx.Rollback()
	}()
	if err := fn(handle); err != nil {
		return err
	}
	if err := sqlTx.Commit(); err != nil {
		return err
	}
	return nil
}

func (t *Tx) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if t.closed {
		return nil, ErrTxClosed
	}
	return t.tx.ExecContext(ctx, query, args...)
}

func (t *Tx) queryRow(ctx context.Context, query string, args ...any) (*sql.Row, error) {
	if t.closed {
		return nil, ErrTxClosed
	}
	return t.tx.QueryRowContext(ctx, query, args...), nil
}

// PutFact appends one fact and its search index entry inside the transaction.
func (t *Tx) PutFact(ctx context.Context, f Fact) error {
	if t.closed {
		return ErrTxClosed
	}
	return putFactTx(ctx, t.tx, f)
}

// ResolveCurrentFact appends a fact, its relations and its current-truth pointer inside the transaction.
func (t *Tx) ResolveCurrentFact(ctx context.Context, kind, subjectKey, scope string, f Fact, relations []FactRelation) error {
	if t.closed {
		return ErrTxClosed
	}
	return resolveCurrentFactTx(ctx, t.tx, kind, subjectKey, scope, f, relations)
}

// GetFact reads a fact inside the transaction, so a caller can read back what it just wrote.
func (t *Tx) GetFact(ctx context.Context, id string) (Fact, error) {
	if t.closed {
		return Fact{}, ErrTxClosed
	}
	return getFactRow(ctx, t.tx, id)
}

// CurrentFact reads a current-truth projection inside the transaction.
func (t *Tx) CurrentFact(ctx context.Context, kind, subjectKey, scope string) (Fact, error) {
	if t.closed {
		return Fact{}, ErrTxClosed
	}
	return currentFactRow(ctx, t.tx, kind, subjectKey, scope)
}
