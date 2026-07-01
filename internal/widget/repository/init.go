package repository

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/piresc/app-template/internal/widget/model"
)

// Repository defines the data-access contract for widgets.
type Repository interface {
	CreateWidget(ctx context.Context, widget *model.Widget) error
	GetWidgetByID(ctx context.Context, id string) (*model.Widget, error)
	GetWidgetByIdempotencyKey(ctx context.Context, key string) (*model.Widget, error)
	ListWidgets(ctx context.Context, ownerID string, limit int) ([]*model.Widget, error)
	UpdateWidget(ctx context.Context, widget *model.Widget) error
}

// NewRepository returns a sqlx-backed Repository.
func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}
