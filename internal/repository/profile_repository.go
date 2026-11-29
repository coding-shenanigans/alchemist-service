package repository

import (
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/coding-shenanigans/alchemist-service/internal/exception"
	"github.com/coding-shenanigans/alchemist-service/internal/model"
)

type ProfileRepository struct {
	db sqlx.Ext
}

func NewProfileRepository(db sqlx.Ext) *ProfileRepository {
	return &ProfileRepository{db: db}
}

// Creates a new profile.
func (r *ProfileRepository) CreateProfile(
	userId int,
) (*model.Profile, *exception.ApiError) {
	profile := new(model.Profile)
	query := `
		INSERT INTO profiles (user_id)
		VALUES ($1)
		RETURNING *;
	`

	err := sqlx.Get(r.db, profile, query, userId)
	if err != nil {
		// TODO: log error
		return nil, exception.NewApiError(
			http.StatusInternalServerError, "failed to create the profile",
		)
	}

	return profile, nil
}
