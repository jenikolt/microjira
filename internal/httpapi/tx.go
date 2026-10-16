// tx.go is the one place a feature handler opens a write transaction (A-6):
// every multi-row change of a task runs through inTx, so the DSN's
// `_txlock=immediate` gives it one `BEGIN IMMEDIATE` and one commit.
package httpapi

import (
	"context"

	"microjira/internal/db/store"
)

// inTx runs fn inside one transaction of the Instance database: it commits when
// fn answers nil and rolls back otherwise. The error of fn reaches the caller
// unchanged, so a handler can answer with its own *Error.
//
// Every BeginTx takes the write lock (A-6), so a read that does not need one
// stays outside inTx.
func (s *Server) inTx(ctx context.Context, fn func(q *store.Queries) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}

	return tx.Commit()
}
