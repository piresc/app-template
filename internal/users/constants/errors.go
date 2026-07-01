package constants

import "github.com/piresc/gokit/apperror"

// Sentinel errors for the users service.
var (
	ErrInvalidEmail = apperror.New("INVALID_EMAIL", "invalid email format", 400)
	ErrOTPNotFound  = apperror.New("OTP_NOT_FOUND", "otp not found or expired", 404)
	ErrInvalidOTP   = apperror.New("INVALID_OTP", "invalid otp code", 400)
	ErrUserExists   = apperror.New("USER_EXISTS", "user already exists", 409)
	ErrUserNotFound = apperror.NotFound("user not found")
)
