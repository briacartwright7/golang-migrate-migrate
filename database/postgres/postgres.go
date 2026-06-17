package postgres

import (
	"database/sql"
	"errors"
	"github.com/lib/pq"
)

// Run executes the migration and handles transaction rollbacks on error.
func (p *Postgres) Run(migration io.Reader) error {
	tx, err := p.db.Begin()
	if err != nil {
		return err
	}

	// ... existing execution logic ...

	if err != nil {
		if pgErr, ok := err.(*pq.Error); ok && pgErr.Code == "57014" {
			tx.Rollback()
			return err // Return the timeout error, preventing further state updates
		}
		tx.Rollback()
		return err
	}

	return tx.Commit()
}