package usecase

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/mail"
	"time"

	"github.com/piresc/app-template/internal/users/constants"
	"github.com/piresc/app-template/internal/users/model"
	"github.com/piresc/app-template/internal/users/repository"
	"github.com/piresc/gokit/auth"
	"github.com/piresc/gokit/config"
	pkgmail "github.com/piresc/gokit/mail"
	pkgredis "github.com/piresc/gokit/redis"

	"github.com/google/uuid"
)

const (
	otpKeyPrefix = "users:otp:"
	otpTTL       = 5 * time.Minute
)

// redisClient is the subset of pkgredis.Client used by this package,
// defined as an interface so tests can inject a fake.
type redisClient interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
}

type usecase struct {
	repo   repository.Repository
	redis  redisClient
	mailer pkgmail.Sender
	jwtCfg config.JWTConfig
}

// NewUsecase constructs a Usecase with all dependencies injected.
func NewUsecase(
	repo repository.Repository,
	redis *pkgredis.Client,
	mailer pkgmail.Sender,
	jwtCfg config.JWTConfig,
) Usecase {
	return &usecase{
		repo:   repo,
		redis:  redis,
		mailer: mailer,
		jwtCfg: jwtCfg,
	}
}

// RequestOTP validates the email, generates a 6-digit OTP, stores it in Redis, and emails it.
func (u *usecase) RequestOTP(ctx context.Context, email string) error {
	if !validEmail(email) {
		return constants.ErrInvalidEmail
	}

	code := fmt.Sprintf("%06d", rand.IntN(1_000_000))

	if err := u.redis.Set(ctx, otpKey(email), code, otpTTL); err != nil {
		return fmt.Errorf("store otp: %w", err)
	}

	body := fmt.Sprintf("Your OTP code is: %s\nIt expires in 5 minutes.", code)
	if err := u.mailer.Send(ctx, email, "Your OTP Code", body); err != nil {
		return fmt.Errorf("send otp email: %w", err)
	}

	return nil
}

// VerifyOTP checks the OTP, upserts the user, and returns a JWT + user info.
func (u *usecase) VerifyOTP(ctx context.Context, email, code string) (token, userID, role string, err error) {
	if !validEmail(email) {
		return "", "", "", constants.ErrInvalidEmail
	}

	stored, err := u.redis.Get(ctx, otpKey(email))
	if err != nil {
		// any Get error (including redis.Nil for missing key) means OTP absent/expired
		return "", "", "", constants.ErrOTPNotFound
	}

	if stored != code {
		return "", "", "", constants.ErrInvalidOTP
	}

	// Delete OTP after successful verify (best-effort)
	_ = u.redis.Delete(ctx, otpKey(email))

	// Get-or-create user
	user, err := u.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if err != constants.ErrUserNotFound {
			return "", "", "", err
		}
		user = &model.User{
			ID:    uuid.New().String(),
			Email: email,
			Name:  "",
			Role:  "user",
		}
		if createErr := u.repo.CreateUser(ctx, user); createErr != nil {
			return "", "", "", createErr
		}
	}

	tokenStr, _, err := auth.GenerateToken(user.ID, user.Role, u.jwtCfg)
	if err != nil {
		return "", "", "", fmt.Errorf("generate token: %w", err)
	}

	return tokenStr, user.ID, user.Role, nil
}

// GetUser returns a user by ID.
func (u *usecase) GetUser(ctx context.Context, id string) (*model.User, error) {
	return u.repo.GetUserByID(ctx, id)
}

// UpdateUser updates the user's name and role, then returns the updated record.
func (u *usecase) UpdateUser(ctx context.Context, id, name, role string) (*model.User, error) {
	user, err := u.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	user.Name = name
	user.Role = role
	if err := u.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// validEmail returns true if addr parses as a valid RFC 5322 address.
func validEmail(addr string) bool {
	_, err := mail.ParseAddress(addr)
	return err == nil
}

func otpKey(email string) string {
	return otpKeyPrefix + email
}
