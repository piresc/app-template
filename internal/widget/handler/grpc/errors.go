package handler

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/piresc/app-template/internal/widget/constants"
	"github.com/piresc/gokit/grpcerror"
)

// mapError translates widget domain errors to gRPC status errors (three-level).
func mapError(err error) error {
	switch {
	case errors.Is(err, constants.ErrWidgetNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, constants.ErrWidgetExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, constants.ErrWidgetLocked):
		// FailedPrecondition is more precise than the generic 409/AlreadyExists
		// that grpcerror.MapError would emit for a Conflict AppError.
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return grpcerror.MapError(err)
	}
}
