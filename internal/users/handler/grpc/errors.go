package handler

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/piresc/app-template/internal/users/constants"
	"github.com/piresc/gokit/grpcerror"
)

// mapError translates domain errors to gRPC status errors.
func mapError(err error) error {
	switch {
	case errors.Is(err, constants.ErrOTPNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, constants.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, constants.ErrUserExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, constants.ErrInvalidEmail), errors.Is(err, constants.ErrInvalidOTP):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return grpcerror.MapError(err)
	}
}
