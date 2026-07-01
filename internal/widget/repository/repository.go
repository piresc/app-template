package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/piresc/app-template/internal/widget/constants"
	"github.com/piresc/app-template/internal/widget/model"
	"github.com/piresc/gokit/database"
)

type repository struct {
	db *sqlx.DB
}

// CreateWidget inserts a new widget. Maps unique-violation on idempotency_key to ErrWidgetExists.
func (r *repository) CreateWidget(ctx context.Context, widget *model.Widget) error {
	const q = `
		INSERT INTO widgets (id, owner_id, name, quantity, idempotency_key, created_at, updated_at)
		VALUES (:id, :owner_id, :name, :quantity, :idempotency_key, :created_at, :updated_at)`

	now := time.Now().UTC()
	widget.CreatedAt = now
	widget.UpdatedAt = now

	_, err := r.db.NamedExecContext(ctx, q, widget)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return constants.ErrWidgetExists
		}
		return err
	}
	return nil
}

// GetWidgetByID fetches a widget by primary key. Returns ErrWidgetNotFound when missing.
func (r *repository) GetWidgetByID(ctx context.Context, id string) (*model.Widget, error) {
	var w model.Widget
	err := r.db.GetContext(ctx, &w, `SELECT * FROM widgets WHERE id = $1`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, constants.ErrWidgetNotFound
		}
		return nil, err
	}
	return &w, nil
}

// GetWidgetByIdempotencyKey fetches a widget by its idempotency key. Returns ErrWidgetNotFound when missing.
func (r *repository) GetWidgetByIdempotencyKey(ctx context.Context, key string) (*model.Widget, error) {
	var w model.Widget
	err := r.db.GetContext(ctx, &w, `SELECT * FROM widgets WHERE idempotency_key = $1`, key)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, constants.ErrWidgetNotFound
		}
		return nil, err
	}
	return &w, nil
}

// ListWidgets returns up to limit widgets for ownerID.
func (r *repository) ListWidgets(ctx context.Context, ownerID string, limit int) ([]*model.Widget, error) {
	if limit <= 0 {
		limit = 20
	}
	var widgets []*model.Widget
	err := r.db.SelectContext(ctx, &widgets,
		`SELECT * FROM widgets WHERE owner_id = $1 ORDER BY created_at DESC LIMIT $2`,
		ownerID, limit,
	)
	if err != nil {
		return nil, err
	}
	return widgets, nil
}

// UpdateWidget updates name, quantity, and updated_at for an existing widget.
func (r *repository) UpdateWidget(ctx context.Context, widget *model.Widget) error {
	widget.UpdatedAt = time.Now().UTC()
	const q = `
		UPDATE widgets SET name = :name, quantity = :quantity, updated_at = :updated_at
		WHERE id = :id`
	res, err := r.db.NamedExecContext(ctx, q, widget)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return constants.ErrWidgetNotFound
	}
	return nil
}
