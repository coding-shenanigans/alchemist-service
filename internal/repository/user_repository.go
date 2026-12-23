package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/coding-shenanigans/alchemist-service/internal/exception"
	"github.com/coding-shenanigans/alchemist-service/internal/model"
)

type UserRepository struct {
	db sqlx.Ext
}

func NewUserRepository(db sqlx.Ext) *UserRepository {
	return &UserRepository{db: db}
}

// Returns an error if the email already exists.
func (r *UserRepository) EmailExists(email string) *exception.ApiError {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE LOWER(email) = LOWER($1)
		);
	`

	err := sqlx.Get(r.db, &exists, query, email)
	if err != nil {
		// TODO: log error
		return exception.NewApiError(
			http.StatusInternalServerError, "failed to check if email exists",
		)
	}

	if exists {
		return exception.NewApiError(
			http.StatusConflict, fmt.Sprintf("the email %q already exists", email),
		)
	}

	return nil
}

// Returns an error if the username already exists.
func (r *UserRepository) UsernameExists(username string) *exception.ApiError {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE LOWER(username) = LOWER($1)
		);
	`

	err := sqlx.Get(r.db, &exists, query, username)
	if err != nil {
		// TODO: log error
		return exception.NewApiError(
			http.StatusInternalServerError, "failed to check if username exists",
		)
	}

	if exists {
		return exception.NewApiError(
			http.StatusConflict,
			fmt.Sprintf("the username %q already exists", username),
		)
	}

	return nil
}

// Creates a new user.
func (r *UserRepository) CreateUser(
	email string, username string, password string,
) (*model.User, *exception.ApiError) {
	user := new(model.User)
	query := `
		INSERT INTO users (email, username, password)
		VALUES ($1, $2, $3)
		RETURNING *;
	`

	err := sqlx.Get(r.db, user, query, email, username, password)
	if err != nil {
		// TODO: log error
		return nil, exception.NewApiError(
			http.StatusInternalServerError, "failed to create the user",
		)
	}

	return user, nil
}

// Gets a user by id.
func (r *UserRepository) GetUserById(
	id int,
) (*model.User, *exception.ApiError) {
	user := new(model.User)
	query := `
		SELECT *
		FROM users
		WHERE id = $1
		LIMIT 1;
	`

	err := sqlx.Get(r.db, user, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, exception.NewApiError(
				http.StatusNotFound, "the user was not found",
			)
		} else {
			// TODO: log error
			return nil, exception.NewApiError(
				http.StatusInternalServerError, "failed to fetch the user",
			)
		}
	}

	return user, nil
}

// Gets a user by email.
func (r *UserRepository) GetUserByEmail(
	email string,
) (*model.User, *exception.ApiError) {
	user := new(model.User)
	query := `
		SELECT *
		FROM users
		WHERE email = $1
		LIMIT 1;
	`

	err := sqlx.Get(r.db, user, query, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, exception.NewApiError(
				http.StatusNotFound, "the user was not found",
			)
		} else {
			// TODO: log error
			return nil, exception.NewApiError(
				http.StatusInternalServerError, "failed to fetch the user",
			)
		}
	}

	return user, nil
}

// Gets a user by username.
func (r *UserRepository) GetUserByUsername(
	username string,
) (*model.User, *exception.ApiError) {
	user := new(model.User)
	query := `
		SELECT *
		FROM users
		WHERE username = $1
		LIMIT 1;
	`

	err := sqlx.Get(r.db, user, query, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, exception.NewApiError(
				http.StatusNotFound, "the user was not found",
			)
		} else {
			// TODO: log error
			return nil, exception.NewApiError(
				http.StatusInternalServerError, "failed to fetch the user",
			)
		}
	}

	return user, nil
}

func (r *UserRepository) ListUsers(
	q string, pageSize int, lastId int,
) ([]*model.ProfileWithUser, *exception.ApiError) {
	profiles := []*model.ProfileWithUser{}
	usernameFilter := "%" + q + "%"
	query := `
		SELECT
			p.*,
			u.username
		FROM profiles AS p
		LEFT JOIN users AS u
			ON p.user_id = u.id
		WHERE u.username ILIKE $1
			AND u.id > $2
		ORDER BY u.id
		LIMIT $3
	`

	err := sqlx.Select(r.db, &profiles, query, usernameFilter, lastId, pageSize)
	if err != nil {
		// TODO: log error
		return nil, exception.NewApiError(
			http.StatusInternalServerError, "failed to fetch the users",
		)
	}

	return profiles, nil
}
