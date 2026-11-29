package repository

import (
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/coding-shenanigans/alchemist-service/internal/exception"
)

type Repositories struct {
	Users    *UserRepository
	Profiles *ProfileRepository
}

type Transactor struct {
	db *sqlx.DB
}

func NewTransactor(db *sqlx.DB) *Transactor {
	return &Transactor{db: db}
}

// Runs fn in a transaction.
//
// It commits if fn returns nil, and rolls back if fn returns an error or
// panics.
func (t *Transactor) InTx(
	fn func(r *Repositories) *exception.ApiError,
) *exception.ApiError {
	tx, err := t.db.Beginx()
	if err != nil {
		// TODO: log error
		return exception.NewApiError(
			http.StatusInternalServerError, "failed to start transaction",
		)
	}

	// No-op if the transaction was already committed.
	defer tx.Rollback()

	repos := &Repositories{
		Users:    NewUserRepository(tx),
		Profiles: NewProfileRepository(tx),
	}

	if apiErr := fn(repos); apiErr != nil {
		return apiErr
	}

	if err := tx.Commit(); err != nil {
		// TODO: log error
		return exception.NewApiError(
			http.StatusInternalServerError, "failed to commit transaction",
		)
	}

	return nil
}
