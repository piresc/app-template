package usecase

import (
	"context"
	"time"

	"github.com/piresc/app-template/internal/widget/model"
)

// Usecase defines the business-logic contract for the widget service.
type Usecase interface {
	CreateWidget(ctx context.Context, req CreateWidgetRequest) (*model.Widget, error)
	GetWidget(ctx context.Context, id string) (*model.Widget, error)
	ListWidgets(ctx context.Context, ownerID string, limit int) ([]*model.Widget, error)
	UpdateWidget(ctx context.Context, req UpdateWidgetRequest) (*model.Widget, error)
}

// CreateWidgetRequest carries the inputs for widget creation.
type CreateWidgetRequest struct {
	OwnerID        string
	Name           string
	Quantity       int32
	IdempotencyKey string
}

// UpdateWidgetRequest carries the inputs for widget update.
type UpdateWidgetRequest struct {
	ID       string
	Name     string
	Quantity int32
}

// redisClient is the subset of pkgredis.Client used by this package.
type redisClient interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
}

// Locker acquires a distributed lock on key.
type Locker interface {
	Acquire(ctx context.Context, key string) (Lock, error)
}

// Lock represents a held distributed lock.
type Lock interface {
	Release(ctx context.Context) error
}

// UsersClient validates widget owners against the users service.
type UsersClient interface {
	ValidateOwner(ctx context.Context, userID string) error
}

// EventPublisher publishes widget domain events.
type EventPublisher interface {
	PublishWidgetCreated(ctx context.Context, widget *model.Widget) error
	PublishWidgetUpdated(ctx context.Context, widget *model.Widget) error
}

// TaskEnqueuer enqueues async tasks for widget operations.
type TaskEnqueuer interface {
	EnqueueWidgetNotification(ctx context.Context, widgetID, ownerID string) error
}
