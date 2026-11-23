package repository

import (
	"net/http"

	"github.com/coding-shenanigans/alchemist-service/internal/exception"
	"github.com/coding-shenanigans/alchemist-service/internal/model"
	"github.com/jmoiron/sqlx"
)

type ProfileRepository struct {
	db *sqlx.DB
}

func NewProfileRepository(db *sqlx.DB) *ProfileRepository {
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

	err := r.db.Get(profile, query, userId)
	if err != nil {
		// TODO: log error
		return nil, exception.NewApiError(
			http.StatusInternalServerError, "failed to create the profile",
		)
	}

	return profile, nil
}
