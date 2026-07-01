package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/piresc/app-template/internal/users/constants"
	"github.com/piresc/app-template/internal/users/model"
	"github.com/piresc/gokit/database"
)

type repository struct {
	db *sqlx.DB
}

// CreateUser inserts a new user row. Maps unique-violation to ErrUserExists.
func (r *repository) CreateUser(ctx context.Context, user *model.User) error {
	const q = `
		INSERT INTO users (id, email, name, role, created_at, updated_at)
		VALUES (:id, :email, :name, :role, :created_at, :updated_at)`

	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.db.NamedExecContext(ctx, q, user)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return constants.ErrUserExists
		}
		return err
	}
	return nil
}

// GetUserByEmail fetches a user by email. Returns ErrUserNotFound when missing.
func (r *repository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	err := r.db.GetContext(ctx, &u, `SELECT * FROM users WHERE email = $1`, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, constants.ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// GetUserByID fetches a user by primary key. Returns ErrUserNotFound when missing.
func (r *repository) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	var u model.User
	err := r.db.GetContext(ctx, &u, `SELECT * FROM users WHERE id = $1`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, constants.ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// UpdateUser updates name, role, and updated_at for an existing user.
func (r *repository) UpdateUser(ctx context.Context, user *model.User) error {
	user.UpdatedAt = time.Now().UTC()
	const q = `
		UPDATE users SET name = :name, role = :role, updated_at = :updated_at
		WHERE id = :id`
	res, err := r.db.NamedExecContext(ctx, q, user)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return constants.ErrUserNotFound
	}
	return nil
}
