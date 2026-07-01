package usecase

import (
	"context"

	"github.com/piresc/app-template/internal/users/model"
)

// Usecase defines the business-logic contract for the users service.
type Usecase interface {
	RequestOTP(ctx context.Context, email string) error
	VerifyOTP(ctx context.Context, email, code string) (token, userID, role string, err error)
	GetUser(ctx context.Context, id string) (*model.User, error)
	UpdateUser(ctx context.Context, id, name, role string) (*model.User, error)
}
