package handler

import (
	"context"

	"google.golang.org/grpc"

	usersv1 "github.com/piresc/app-template/proto/users/v1"
	"github.com/piresc/app-template/internal/users/usecase"
)

// Handler implements usersv1.UsersServiceServer.
type Handler struct {
	usersv1.UnimplementedUsersServiceServer
	uc usecase.Usecase
}

// NewHandler constructs a Handler.
func NewHandler(uc usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

// Register wires the handler into a gRPC server.
func (h *Handler) Register(s *grpc.Server) {
	usersv1.RegisterUsersServiceServer(s, h)
}

// RequestOTP sends a one-time password to the given email.
func (h *Handler) RequestOTP(ctx context.Context, req *usersv1.RequestOTPRequest) (*usersv1.RequestOTPResponse, error) {
	if err := h.uc.RequestOTP(ctx, req.GetEmail()); err != nil {
		return nil, mapError(err)
	}
	return &usersv1.RequestOTPResponse{Sent: true}, nil
}

// VerifyOTP validates the OTP and returns a JWT + user info.
func (h *Handler) VerifyOTP(ctx context.Context, req *usersv1.VerifyOTPRequest) (*usersv1.VerifyOTPResponse, error) {
	token, userID, role, err := h.uc.VerifyOTP(ctx, req.GetEmail(), req.GetCode())
	if err != nil {
		return nil, mapError(err)
	}
	return &usersv1.VerifyOTPResponse{
		Token:  token,
		UserId: userID,
		Role:   role,
	}, nil
}

// GetUser returns a user by ID.
func (h *Handler) GetUser(ctx context.Context, req *usersv1.GetUserRequest) (*usersv1.GetUserResponse, error) {
	user, err := h.uc.GetUser(ctx, req.GetUserId())
	if err != nil {
		return nil, mapError(err)
	}
	return &usersv1.GetUserResponse{
		User: &usersv1.User{
			Id:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	}, nil
}

// UpdateUser updates the user's name and role.
func (h *Handler) UpdateUser(ctx context.Context, req *usersv1.UpdateUserRequest) (*usersv1.UpdateUserResponse, error) {
	user, err := h.uc.UpdateUser(ctx, req.GetUserId(), req.GetName(), req.GetRole())
	if err != nil {
		return nil, mapError(err)
	}
	return &usersv1.UpdateUserResponse{
		User: &usersv1.User{
			Id:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	}, nil
}
