package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/piresc/app-template/internal/users/constants"
	"github.com/piresc/app-template/internal/users/model"
	"github.com/piresc/gokit/config"
	"github.com/piresc/gokit/mail"
)

// --- mock repository ---

type mockRepo struct {
	users        map[string]*model.User // keyed by id
	usersByEmail map[string]*model.User

	createErr      error
	getByEmailErr  error
	getByIDErr     error
	updateErr      error
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		users:        make(map[string]*model.User),
		usersByEmail: make(map[string]*model.User),
	}
}

func (m *mockRepo) CreateUser(_ context.Context, u *model.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	cp := *u
	m.users[u.ID] = &cp
	m.usersByEmail[u.Email] = &cp
	return nil
}

func (m *mockRepo) GetUserByEmail(_ context.Context, email string) (*model.User, error) {
	if m.getByEmailErr != nil {
		return nil, m.getByEmailErr
	}
	u, ok := m.usersByEmail[email]
	if !ok {
		return nil, constants.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockRepo) GetUserByID(_ context.Context, id string) (*model.User, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	u, ok := m.users[id]
	if !ok {
		return nil, constants.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockRepo) UpdateUser(_ context.Context, u *model.User) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, ok := m.users[u.ID]; !ok {
		return constants.ErrUserNotFound
	}
	cp := *u
	m.users[u.ID] = &cp
	m.usersByEmail[u.Email] = &cp
	return nil
}

// --- mock redis ---

type mockRedis struct {
	data    map[string]string
	getErr  error
	setErr  error
}

func newMockRedis() *mockRedis {
	return &mockRedis{data: make(map[string]string)}
}

func (r *mockRedis) Get(_ context.Context, key string) (string, error) {
	if r.getErr != nil {
		return "", r.getErr
	}
	v, ok := r.data[key]
	if !ok {
		return "", errors.New("redis: nil")
	}
	return v, nil
}

func (r *mockRedis) Set(_ context.Context, key string, value interface{}, _ time.Duration) error {
	if r.setErr != nil {
		return r.setErr
	}
	r.data[key] = value.(string)
	return nil
}

func (r *mockRedis) Delete(_ context.Context, key string) error {
	delete(r.data, key)
	return nil
}

// --- helpers ---

func testJWTCfg() config.JWTConfig {
	return config.JWTConfig{
		Secret:     "test-secret-must-be-long-enough-32chars!",
		Expiration: 3600,
		Issuer:     "test",
	}
}

func buildUsecase(repo *mockRepo, redis *mockRedis, mailer mail.Sender) Usecase {
	return &usecase{
		repo:   repo,
		redis:  redis,
		mailer: mailer,
		jwtCfg: testJWTCfg(),
	}
}

// --- tests ---

func TestRequestOTP_InvalidEmail(t *testing.T) {
	uc := buildUsecase(newMockRepo(), newMockRedis(), &mail.InMemorySender{})
	err := uc.RequestOTP(context.Background(), "not-an-email")
	assert.ErrorIs(t, err, constants.ErrInvalidEmail)
}

func TestRequestOTP_Success(t *testing.T) {
	redis := newMockRedis()
	mailer := &mail.InMemorySender{}
	uc := buildUsecase(newMockRepo(), redis, mailer)

	err := uc.RequestOTP(context.Background(), "user@example.com")
	require.NoError(t, err)

	// OTP stored in redis
	code, ok := redis.data[otpKey("user@example.com")]
	assert.True(t, ok)
	assert.Len(t, code, 6)

	// Email sent
	require.Len(t, mailer.Messages, 1)
	assert.Equal(t, "user@example.com", mailer.Messages[0].To)
	assert.Contains(t, mailer.Messages[0].Body, code)
}

func TestRequestOTP_RedisError(t *testing.T) {
	redis := newMockRedis()
	redis.setErr = errors.New("redis down")
	uc := buildUsecase(newMockRepo(), redis, &mail.InMemorySender{})

	err := uc.RequestOTP(context.Background(), "user@example.com")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "store otp")
}

func TestVerifyOTP_InvalidEmail(t *testing.T) {
	uc := buildUsecase(newMockRepo(), newMockRedis(), &mail.InMemorySender{})
	_, _, _, err := uc.VerifyOTP(context.Background(), "bad", "123456")
	assert.ErrorIs(t, err, constants.ErrInvalidEmail)
}

func TestVerifyOTP_OTPNotFound(t *testing.T) {
	uc := buildUsecase(newMockRepo(), newMockRedis(), &mail.InMemorySender{})
	_, _, _, err := uc.VerifyOTP(context.Background(), "user@example.com", "123456")
	assert.ErrorIs(t, err, constants.ErrOTPNotFound)
}

func TestVerifyOTP_WrongCode(t *testing.T) {
	redis := newMockRedis()
	redis.data[otpKey("user@example.com")] = "111111"

	uc := buildUsecase(newMockRepo(), redis, &mail.InMemorySender{})
	_, _, _, err := uc.VerifyOTP(context.Background(), "user@example.com", "999999")
	assert.ErrorIs(t, err, constants.ErrInvalidOTP)
}

func TestVerifyOTP_NewUser(t *testing.T) {
	redis := newMockRedis()
	redis.data[otpKey("new@example.com")] = "123456"

	repo := newMockRepo()
	uc := buildUsecase(repo, redis, &mail.InMemorySender{})

	token, userID, role, err := uc.VerifyOTP(context.Background(), "new@example.com", "123456")
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.NotEmpty(t, userID)
	assert.Equal(t, "user", role)

	// User created in repo
	u, ok := repo.usersByEmail["new@example.com"]
	require.True(t, ok)
	assert.Equal(t, "user", u.Role)

	// OTP deleted
	_, inRedis := redis.data[otpKey("new@example.com")]
	assert.False(t, inRedis)
}

func TestVerifyOTP_ExistingUser(t *testing.T) {
	redis := newMockRedis()
	redis.data[otpKey("existing@example.com")] = "654321"

	repo := newMockRepo()
	existing := &model.User{
		ID:    "user-1",
		Email: "existing@example.com",
		Name:  "Alice",
		Role:  "admin",
	}
	repo.users["user-1"] = existing
	repo.usersByEmail["existing@example.com"] = existing

	uc := buildUsecase(repo, redis, &mail.InMemorySender{})

	token, userID, role, err := uc.VerifyOTP(context.Background(), "existing@example.com", "654321")
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, "user-1", userID)
	assert.Equal(t, "admin", role)
}

func TestGetUser_NotFound(t *testing.T) {
	uc := buildUsecase(newMockRepo(), newMockRedis(), &mail.InMemorySender{})
	_, err := uc.GetUser(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, constants.ErrUserNotFound)
}

func TestGetUser_Found(t *testing.T) {
	repo := newMockRepo()
	u := &model.User{ID: "u1", Email: "a@b.com", Name: "Bob", Role: "user"}
	repo.users["u1"] = u
	repo.usersByEmail["a@b.com"] = u

	uc := buildUsecase(repo, newMockRedis(), &mail.InMemorySender{})
	got, err := uc.GetUser(context.Background(), "u1")
	require.NoError(t, err)
	assert.Equal(t, "u1", got.ID)
}

func TestUpdateUser_Success(t *testing.T) {
	repo := newMockRepo()
	u := &model.User{ID: "u1", Email: "a@b.com", Name: "Old", Role: "user"}
	repo.users["u1"] = u
	repo.usersByEmail["a@b.com"] = u

	uc := buildUsecase(repo, newMockRedis(), &mail.InMemorySender{})
	updated, err := uc.UpdateUser(context.Background(), "u1", "New Name", "admin")
	require.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
	assert.Equal(t, "admin", updated.Role)
}

func TestUpdateUser_NotFound(t *testing.T) {
	uc := buildUsecase(newMockRepo(), newMockRedis(), &mail.InMemorySender{})
	_, err := uc.UpdateUser(context.Background(), "ghost", "X", "y")
	assert.ErrorIs(t, err, constants.ErrUserNotFound)
}
