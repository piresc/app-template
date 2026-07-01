package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/piresc/app-template/internal/widget/constants"
	"github.com/piresc/app-template/internal/widget/model"
)

// --- mock repository ---

type mockRepo struct {
	widgets            map[string]*model.Widget
	widgetsByIdempKey  map[string]*model.Widget

	createErr      error
	getByIDErr     error
	getByIdempErr  error
	updateErr      error
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		widgets:           make(map[string]*model.Widget),
		widgetsByIdempKey: make(map[string]*model.Widget),
	}
}

func (m *mockRepo) CreateWidget(_ context.Context, w *model.Widget) error {
	if m.createErr != nil {
		return m.createErr
	}
	cp := *w
	m.widgets[w.ID] = &cp
	if w.IdempotencyKey != "" {
		m.widgetsByIdempKey[w.IdempotencyKey] = &cp
	}
	return nil
}

func (m *mockRepo) GetWidgetByID(_ context.Context, id string) (*model.Widget, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	w, ok := m.widgets[id]
	if !ok {
		return nil, constants.ErrWidgetNotFound
	}
	cp := *w
	return &cp, nil
}

func (m *mockRepo) GetWidgetByIdempotencyKey(_ context.Context, key string) (*model.Widget, error) {
	if m.getByIdempErr != nil {
		return nil, m.getByIdempErr
	}
	w, ok := m.widgetsByIdempKey[key]
	if !ok {
		return nil, constants.ErrWidgetNotFound
	}
	cp := *w
	return &cp, nil
}

func (m *mockRepo) ListWidgets(_ context.Context, ownerID string, limit int) ([]*model.Widget, error) {
	var result []*model.Widget
	for _, w := range m.widgets {
		if w.OwnerID == ownerID {
			cp := *w
			result = append(result, &cp)
		}
		if len(result) >= limit {
			break
		}
	}
	return result, nil
}

func (m *mockRepo) UpdateWidget(_ context.Context, w *model.Widget) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, ok := m.widgets[w.ID]; !ok {
		return constants.ErrWidgetNotFound
	}
	cp := *w
	m.widgets[w.ID] = &cp
	return nil
}

// --- mock redis ---

type mockRedis struct {
	data   map[string]string
	getErr error
	setErr error
	delErr error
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
	if r.delErr != nil {
		return r.delErr
	}
	delete(r.data, key)
	return nil
}

// --- mock locker ---

type mockLock struct{ released bool }

func (l *mockLock) Release(_ context.Context) error {
	l.released = true
	return nil
}

type mockLocker struct {
	err  error
	lock *mockLock
}

func newMockLocker() *mockLocker {
	return &mockLocker{lock: &mockLock{}}
}

func (l *mockLocker) Acquire(_ context.Context, _ string) (Lock, error) {
	if l.err != nil {
		return nil, l.err
	}
	return l.lock, nil
}

// --- mock users ---

type mockUsers struct{ err error }

func (u *mockUsers) ValidateOwner(_ context.Context, _ string) error { return u.err }

// --- mock publisher ---

type mockPublisher struct {
	createdCalled int
	updatedCalled int
	err           error
}

func (p *mockPublisher) PublishWidgetCreated(_ context.Context, _ *model.Widget) error {
	p.createdCalled++
	return p.err
}

func (p *mockPublisher) PublishWidgetUpdated(_ context.Context, _ *model.Widget) error {
	p.updatedCalled++
	return p.err
}

// --- mock enqueuer ---

type mockEnqueuer struct {
	called int
	err    error
}

func (e *mockEnqueuer) EnqueueWidgetNotification(_ context.Context, _, _ string) error {
	e.called++
	return e.err
}

// --- helpers ---

func buildUsecase(
	repo *mockRepo,
	redis *mockRedis,
	locker Locker,
	users UsersClient,
	pub EventPublisher,
	enq TaskEnqueuer,
) Usecase {
	return NewUsecase(repo, redis, locker, users, pub, enq, WidgetConfig{MaxItems: 100})
}

// --- CreateWidget tests ---

func TestCreateWidget_HappyPath(t *testing.T) {
	repo := newMockRepo()
	redis := newMockRedis()
	pub := &mockPublisher{}
	enq := &mockEnqueuer{}
	uc := buildUsecase(repo, redis, newMockLocker(), &mockUsers{}, pub, enq)

	widget, err := uc.CreateWidget(context.Background(), CreateWidgetRequest{
		OwnerID:        "owner-1",
		Name:           "Gadget",
		Quantity:       5,
		IdempotencyKey: "idem-1",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, widget.ID)
	assert.Equal(t, "Gadget", widget.Name)
	assert.Equal(t, int32(5), widget.Quantity)

	// Cached in redis.
	_, ok := redis.data[cacheKey(widget.ID)]
	assert.True(t, ok)

	// Event published and task enqueued.
	assert.Equal(t, 1, pub.createdCalled)
	assert.Equal(t, 1, enq.called)
}

func TestCreateWidget_IdempotentDuplicate(t *testing.T) {
	repo := newMockRepo()
	existing := &model.Widget{
		ID:             "existing-id",
		OwnerID:        "owner-1",
		Name:           "Old Gadget",
		Quantity:       3,
		IdempotencyKey: "idem-dup",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	repo.widgetsByIdempKey["idem-dup"] = existing

	pub := &mockPublisher{}
	enq := &mockEnqueuer{}
	uc := buildUsecase(repo, newMockRedis(), newMockLocker(), &mockUsers{}, pub, enq)

	widget, err := uc.CreateWidget(context.Background(), CreateWidgetRequest{
		OwnerID:        "owner-1",
		Name:           "New Gadget",
		Quantity:       99,
		IdempotencyKey: "idem-dup",
	})

	require.NoError(t, err)
	// Returns existing widget, not a new one.
	assert.Equal(t, "existing-id", widget.ID)
	assert.Equal(t, "Old Gadget", widget.Name)

	// No event, no task (short-circuited).
	assert.Equal(t, 0, pub.createdCalled)
	assert.Equal(t, 0, enq.called)
}

func TestCreateWidget_OwnerValidationFailure(t *testing.T) {
	uc := buildUsecase(
		newMockRepo(),
		newMockRedis(),
		newMockLocker(),
		&mockUsers{err: errors.New("user not found")},
		&mockPublisher{},
		&mockEnqueuer{},
	)

	_, err := uc.CreateWidget(context.Background(), CreateWidgetRequest{
		OwnerID:  "ghost-owner",
		Name:     "Widget",
		Quantity: 1,
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "validate owner")
}

// --- GetWidget tests ---

func TestGetWidget_CacheHit(t *testing.T) {
	repo := newMockRepo()
	redis := newMockRedis()

	w := &model.Widget{
		ID:        "w-1",
		OwnerID:   "o-1",
		Name:      "Cached",
		Quantity:  7,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	data, _ := json.Marshal(w)
	redis.data[cacheKey("w-1")] = string(data)

	uc := buildUsecase(repo, redis, newMockLocker(), &mockUsers{}, &mockPublisher{}, &mockEnqueuer{})

	got, err := uc.GetWidget(context.Background(), "w-1")
	require.NoError(t, err)
	assert.Equal(t, "Cached", got.Name)

	// DB was NOT hit (widget not in repo).
	_, inRepo := repo.widgets["w-1"]
	assert.False(t, inRepo)
}

func TestGetWidget_CacheMiss_FallsBackToRepo(t *testing.T) {
	repo := newMockRepo()
	redis := newMockRedis()
	// redis returns cache miss (key absent).

	w := &model.Widget{
		ID:        "w-2",
		OwnerID:   "o-1",
		Name:      "DB Widget",
		Quantity:  2,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	repo.widgets["w-2"] = w

	uc := buildUsecase(repo, redis, newMockLocker(), &mockUsers{}, &mockPublisher{}, &mockEnqueuer{})

	got, err := uc.GetWidget(context.Background(), "w-2")
	require.NoError(t, err)
	assert.Equal(t, "DB Widget", got.Name)

	// Widget is now cached.
	_, ok := redis.data[cacheKey("w-2")]
	assert.True(t, ok)
}

func TestGetWidget_NotFound(t *testing.T) {
	uc := buildUsecase(
		newMockRepo(),
		newMockRedis(),
		newMockLocker(),
		&mockUsers{},
		&mockPublisher{},
		&mockEnqueuer{},
	)

	_, err := uc.GetWidget(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, constants.ErrWidgetNotFound)
}

// --- UpdateWidget tests ---

func TestUpdateWidget_HappyPath(t *testing.T) {
	repo := newMockRepo()
	redis := newMockRedis()
	pub := &mockPublisher{}

	w := &model.Widget{ID: "w-3", OwnerID: "o-1", Name: "Old", Quantity: 1}
	repo.widgets["w-3"] = w
	redis.data[cacheKey("w-3")] = "cached"

	uc := buildUsecase(repo, redis, newMockLocker(), &mockUsers{}, pub, &mockEnqueuer{})

	updated, err := uc.UpdateWidget(context.Background(), UpdateWidgetRequest{
		ID:       "w-3",
		Name:     "New Name",
		Quantity: 42,
	})

	require.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
	assert.Equal(t, int32(42), updated.Quantity)

	// Cache invalidated.
	_, ok := redis.data[cacheKey("w-3")]
	assert.False(t, ok)

	// Event published.
	assert.Equal(t, 1, pub.updatedCalled)
}

func TestUpdateWidget_LockFails_ReturnsLocked(t *testing.T) {
	locker := newMockLocker()
	locker.err = errors.New("lock unavailable")

	uc := buildUsecase(
		newMockRepo(),
		newMockRedis(),
		locker,
		&mockUsers{},
		&mockPublisher{},
		&mockEnqueuer{},
	)

	_, err := uc.UpdateWidget(context.Background(), UpdateWidgetRequest{ID: "w-any"})
	assert.ErrorIs(t, err, constants.ErrWidgetLocked)
}
