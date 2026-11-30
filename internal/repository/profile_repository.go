package repository

import (
	"database/sql"
	"errors"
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
) (*model.ProfileWithUser, *exception.ApiError) {
	profile := new(model.ProfileWithUser)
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

	return r.GetProfile(profile.UserId)
}

// Gets a profile.
func (r *ProfileRepository) GetProfile(
	userId int,
) (*model.ProfileWithUser, *exception.ApiError) {
	profile := new(model.ProfileWithUser)
	query := `
		SELECT
			p.*,
			u.username
		FROM profiles AS p
		LEFT JOIN users AS u
			ON p.user_id = u.id
		WHERE user_id = $1
		LIMIT 1;
	`

	err := sqlx.Get(r.db, profile, query, userId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, exception.NewApiError(
				http.StatusNotFound, "the profile was not found",
			)
		} else {
			// TODO: log error
			return nil, exception.NewApiError(
				http.StatusInternalServerError, "failed to fetch the profile",
			)
		}
	}

	return profile, nil
}
