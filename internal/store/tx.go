package store

import (
	"context"
	"database/sql"
)

// WithTx executes fn inside a transaction backed by a repo that shares the same
// data-access methods as the top-level DB store. Any error rolls back the tx.
func (s *DB) WithTx(ctx context.Context, fn func(ctx context.Context, tx Store) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	t := &DB{db: s.db, repo: repo{ex: tx}}
	if err := fn(ctx, t); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// ensure *DB and its transaction wrapper both satisfy the Store interface.
var (
	_ Store = (*DB)(nil)
	_       = (*sql.Tx)(nil)
)
