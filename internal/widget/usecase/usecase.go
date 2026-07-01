package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/piresc/app-template/internal/widget/constants"
	"github.com/piresc/app-template/internal/widget/model"
	"github.com/piresc/app-template/internal/widget/repository"
	"github.com/piresc/gokit/idempotency"
)

const (
	cacheKeyPrefix = "widget:"
	cacheTTL       = 10 * time.Minute
)

// WidgetConfig holds widget-service-specific configuration.
type WidgetConfig struct {
	MaxItems int `mapstructure:"max_items"`
}

type usecase struct {
	repo      repository.Repository
	redis     redisClient
	locker    Locker
	users     UsersClient
	publisher EventPublisher
	enqueuer  TaskEnqueuer
	cfg       WidgetConfig
}

// NewUsecase constructs a Usecase with all dependencies injected.
func NewUsecase(
	repo repository.Repository,
	redis redisClient,
	locker Locker,
	users UsersClient,
	publisher EventPublisher,
	enqueuer TaskEnqueuer,
	cfg WidgetConfig,
) Usecase {
	return &usecase{
		repo:      repo,
		redis:     redis,
		locker:    locker,
		users:     users,
		publisher: publisher,
		enqueuer:  enqueuer,
		cfg:       cfg,
	}
}

// CreateWidget creates a new widget. It checks idempotency, validates the owner,
// inserts into the DB, caches in Redis, publishes a NATS event, and enqueues an async task.
func (u *usecase) CreateWidget(ctx context.Context, req CreateWidgetRequest) (*model.Widget, error) {
	// Idempotency check: return existing widget if same key was used before.
	if req.IdempotencyKey != "" {
		result, err := idempotency.Check(ctx, req.IdempotencyKey,
			func(ctx context.Context, key string) (*model.Widget, error) {
				return u.repo.GetWidgetByIdempotencyKey(ctx, key)
			},
			constants.ErrWidgetNotFound,
			"create_widget",
		)
		if err != nil {
			return nil, fmt.Errorf("idempotency check: %w", err)
		}
		if result.Found {
			return result.Record, nil
		}
	}

	// Validate owner exists in the users service (circuit breaker + retry inside gateway).
	if err := u.users.ValidateOwner(ctx, req.OwnerID); err != nil {
		return nil, fmt.Errorf("validate owner: %w", err)
	}

	widget := &model.Widget{
		ID:             uuid.New().String(),
		OwnerID:        req.OwnerID,
		Name:           req.Name,
		Quantity:       req.Quantity,
		IdempotencyKey: req.IdempotencyKey,
	}

	if err := u.repo.CreateWidget(ctx, widget); err != nil {
		return nil, fmt.Errorf("create widget: %w", err)
	}

	// Cache the new widget (non-fatal).
	_ = u.cacheWidget(ctx, widget)

	// Publish widget.created event (non-fatal).
	_ = u.publisher.PublishWidgetCreated(ctx, widget)

	// Enqueue async notification task (non-fatal).
	_ = u.enqueuer.EnqueueWidgetNotification(ctx, widget.ID, widget.OwnerID)

	return widget, nil
}

// GetWidget returns a widget by ID, checking the Redis cache first.
func (u *usecase) GetWidget(ctx context.Context, id string) (*model.Widget, error) {
	// Cache lookup.
	if w, err := u.getCachedWidget(ctx, id); err == nil {
		return w, nil
	}

	// Fallback to DB.
	widget, err := u.repo.GetWidgetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Populate cache (non-fatal).
	_ = u.cacheWidget(ctx, widget)

	return widget, nil
}

// ListWidgets returns widgets owned by ownerID, up to limit results.
func (u *usecase) ListWidgets(ctx context.Context, ownerID string, limit int) ([]*model.Widget, error) {
	maxItems := u.cfg.MaxItems
	if maxItems <= 0 {
		maxItems = 100
	}
	if limit <= 0 || limit > maxItems {
		limit = maxItems
	}
	return u.repo.ListWidgets(ctx, ownerID, limit)
}

// UpdateWidget acquires a distributed lock, updates the widget, invalidates cache, and publishes an event.
func (u *usecase) UpdateWidget(ctx context.Context, req UpdateWidgetRequest) (*model.Widget, error) {
	lock, err := u.locker.Acquire(ctx, "widget:"+req.ID)
	if err != nil {
		return nil, constants.ErrWidgetLocked
	}
	defer func() { _ = lock.Release(ctx) }()

	widget, err := u.repo.GetWidgetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	widget.Name = req.Name
	widget.Quantity = req.Quantity

	if err := u.repo.UpdateWidget(ctx, widget); err != nil {
		return nil, fmt.Errorf("update widget: %w", err)
	}

	// Invalidate cache (non-fatal).
	_ = u.redis.Delete(ctx, cacheKey(req.ID))

	// Publish widget.updated event (non-fatal).
	_ = u.publisher.PublishWidgetUpdated(ctx, widget)

	return widget, nil
}

// cacheWidget serialises widget to JSON and stores it in Redis.
func (u *usecase) cacheWidget(ctx context.Context, widget *model.Widget) error {
	data, err := json.Marshal(widget)
	if err != nil {
		return fmt.Errorf("marshal widget: %w", err)
	}
	return u.redis.Set(ctx, cacheKey(widget.ID), string(data), cacheTTL)
}

// getCachedWidget deserialises a widget from Redis.
func (u *usecase) getCachedWidget(ctx context.Context, id string) (*model.Widget, error) {
	data, err := u.redis.Get(ctx, cacheKey(id))
	if err != nil {
		return nil, err
	}
	var w model.Widget
	if err := json.Unmarshal([]byte(data), &w); err != nil {
		return nil, fmt.Errorf("unmarshal cached widget: %w", err)
	}
	return &w, nil
}

func cacheKey(id string) string {
	return cacheKeyPrefix + id
}
