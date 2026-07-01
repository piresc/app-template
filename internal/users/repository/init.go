package repository

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/piresc/app-template/internal/users/model"
)

// Repository defines the data-access contract for users.
type Repository interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByID(ctx context.Context, id string) (*model.User, error)
	UpdateUser(ctx context.Context, user *model.User) error
}

// NewRepository returns a sqlx-backed Repository.
func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}
